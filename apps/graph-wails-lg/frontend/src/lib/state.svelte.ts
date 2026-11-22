// App state: selection, the properties form, prefs and theme. The canvas is the
// GoTTH app's LiteGraph code (public/lg/graph.js), reached through window.GGUIX.
import { setMode, mode } from "mode-watcher";
import { api, type DetailView, type models, type Palette } from "./api";
import { portY, type Layout } from "./geom";

export type Theme = "system" | "light" | "dark";
export type Size = "small" | "large";

/** The window.GGUIX API that graph.js provides, plus the hooks it calls. */
export type LG = {
  load(size: string): Promise<void>;
  fit(): void;
  centerBounds(): void;
  select(id: number, opts?: { center?: boolean; scale?: number; noGuard?: boolean }): boolean;
  clearSelection(): void;
  find(q: string): boolean;
  updateNode(id: number, title: string, status: string): void;
  nodeTitle(id: number): string | null;
  setTheme(dark: boolean): void;
  panBy(dx: number, dy: number): void;
  zoomCenter(s: number): void;
  visibleNodes(): number;
  nextDraw(): Promise<void>;
  selectedNodeId(): number;
  // hooks
  fetchGraph?: (size: string) => Promise<unknown>;
  guard?: (go: () => void) => void;
  onSelect?: (n: { id: number; kind: string; title: string } | null) => void;
  onZoom?: (z: number) => void;
  onGraph?: (n: number, m: number) => void;
};

type Form = { title: string; status: string; notes: string; params: Record<string, string> };

class AppState {
  info = $state<models.AppInfo | null>(null);
  palettes = $state<models.PaletteSet | null>(null);
  layout = $state<Layout>({ nodeWidth: 180, nodeHeaderH: 28, portRowH: 22, nodePadding: 8, portRadius: 5 });
  curve: models.Curve = { min: 60, k: 0.5 };
  statuses = $state<string[]>([]);
  ready = $state(false);
  bench = false;

  theme = $state<Theme>("system");
  size = $state<Size>("large");

  nodeCount = $state(0);
  linkCount = $state(0);
  zoom = $state(1);
  loading = $state(false);
  lg: LG | null = null;

  selectedId = $state<number | null>(null);
  /** Bumped when a canvas title changes, so the status bar re-reads it. */
  titleVersion = $state(0);
  header = $state<{ kind: string; id: number } | null>(null);
  detail = $state<DetailView | null>(null);
  form = $state<Form>({ title: "", status: "", notes: "", params: {} });
  errors = $state<Record<string, string>>({});
  saving = $state(false);
  lastFetchMs = $state<number | null>(null);
  private detailSeq = 0;

  confirm = $state<{ resolve: (ok: boolean) => void } | null>(null);

  get dark(): boolean {
    return mode.current === "dark";
  }
  get palette(): Palette | null {
    if (!this.palettes) return null;
    return this.dark ? this.palettes.dark : this.palettes.light;
  }
  get isDesktop(): boolean {
    return this.info?.target === "desktop";
  }
  get selectedTitle(): string | null {
    void this.titleVersion;
    if (this.selectedId == null || !this.lg) return null;
    return this.lg.nodeTitle(this.selectedId);
  }
  get dirty(): boolean {
    const d = this.detail?.detail;
    if (!d) return false;
    const f = this.form;
    if (f.title !== d.title || f.status !== d.status || f.notes !== d.notes) return true;
    return d.params!.some((p) => f.params[p.name] !== p.value);
  }

  async init(): Promise<void> {
    this.info = await api.AppInfo();
    this.bench = this.info.bench || (this.info.target === "web" && new URLSearchParams(location.search).get("bench") === "1");
    const [prefs, pal, layout, statuses, curve] = await Promise.all([api.LoadPrefs(), api.Palette(), api.Layout(), api.Statuses(), api.Curve()]);
    this.palettes = pal;
    this.layout = layout;
    this.statuses = statuses;
    this.curve = curve;
    this.theme = (["system", "light", "dark"].includes(prefs.theme) ? prefs.theme : "system") as Theme;
    this.size = this.bench ? "large" : prefs.size === "small" ? "small" : "large";
    setMode(this.theme);
    this.ready = true;
  }

  /** Wires graph.js hooks to this state. Called once graph.js has loaded. */
  attach(lg: LG): void {
    this.lg = lg;
    lg.fetchGraph = (size) => this.fetchGraph(size);
    lg.guard = (go) => void this.okToLeave().then((ok) => ok && go());
    lg.onSelect = (n) => this.onCanvasSelect(n);
    lg.onZoom = (z) => (this.zoom = z / 100);
    lg.onGraph = (n, m) => {
      this.nodeCount = n;
      this.linkCount = m;
    };
  }

  /** The GoTTH GraphDTO shape, built from the Wails bindings. */
  private async fetchGraph(size: string): Promise<unknown> {
    const v = await api.Graph(size);
    const g = v.graph;
    const L = this.layout;
    const ports = (ps: { name: string; type: string }[] | null) => (ps ?? []).map((p, i) => ({ n: p.name, t: p.type, dy: portY(L, i) }));
    const dto = {
      nodes: (g.nodes ?? []).map((n, i) => ({ id: n.id, k: n.kind, ti: n.title, s: n.status, x: n.x, y: n.y, w: L.nodeWidth, h: v.heights![i], in: ports(n.inputs), out: ports(n.outputs) })),
      edges: (g.edges ?? []).map((e) => ({ f: e.from, fp: e.fromPort, to: e.to, tp: e.toPort, t: e.type })),
      bounds: [g.MinX, g.MinY, g.MaxX, g.MaxY],
      headerH: L.nodeHeaderH,
      portR: L.portRadius,
      curve: this.curve,
    };
    this.dto = dto;
    return dto;
  }
  /** The DTO graph.js holds; Find searches its titles, so saves update them too. */
  private dto: { nodes: { id: number; ti: string }[] } | null = null;

  setTheme(t: Theme): void {
    this.theme = t;
    setMode(t);
    void api.SavePrefs(this.size, this.theme);
  }

  async setSize(s: Size): Promise<void> {
    if (s === this.size && this.nodeCount) return;
    if (!(await this.okToLeave())) return;
    this.size = s;
    void api.SavePrefs(this.size, this.theme);
    await this.loadGraph();
  }

  async loadGraph(): Promise<void> {
    this.loading = true;
    this.clearSelectionNow();
    await this.lg!.load(this.size); // clears selection, fits, waits for the draw
    this.loading = false;
  }

  fit(): void {
    this.lg?.fit();
  }

  async drawn(): Promise<void> {
    await this.lg!.nextDraw();
  }

  find(q: string): void {
    this.lg?.find(q); // guarded and centered by graph.js
  }

  // ---- selection ----

  private async okToLeave(): Promise<boolean> {
    if (!this.dirty || this.bench) return true; // the bench never edits before its last step
    return new Promise<boolean>((resolve) => (this.confirm = { resolve }));
  }

  answerConfirm(ok: boolean): void {
    const c = this.confirm;
    this.confirm = null;
    c?.resolve(ok);
  }

  /** Select a node (null clears), through the canvas and its guard. */
  select(id: number | null, opts?: { center?: boolean; scale?: number }): void {
    if (id == null) this.lg?.clearSelection();
    else this.lg?.select(id, opts);
  }

  private onCanvasSelect(n: { id: number; kind: string; title: string } | null): void {
    if (!n) {
      this.clearSelectionNow();
      return;
    }
    if (n.id === this.selectedId) return;
    this.selectedId = n.id;
    this.header = { kind: n.kind, id: n.id };
    this.detail = null;
    this.errors = {};
    void this.loadDetail(n.id);
  }

  private clearSelectionNow(): void {
    this.detailSeq++;
    this.selectedId = null;
    this.header = null;
    this.detail = null;
    this.errors = {};
  }

  private async loadDetail(id: number): Promise<void> {
    const seq = ++this.detailSeq;
    const t0 = performance.now();
    try {
      const d = await api.Detail(id);
      if (seq !== this.detailSeq || this.selectedId !== id) return; // late reply
      this.lastFetchMs = performance.now() - t0;
      this.applyDetail(d);
    } catch (err) {
      if (seq === this.detailSeq) this.errors = { _: String(err) };
    }
  }

  private applyDetail(d: DetailView): void {
    d.detail.params ??= [];
    this.detail = d;
    const x = d.detail;
    const params: Record<string, string> = {};
    for (const p of x.params!) params[p.name] = p.value;
    this.form = { title: x.title, status: x.status, notes: x.notes, params };
    this.errors = {};
  }

  async revert(): Promise<void> {
    if (!this.detail || !(await this.okToLeave())) return;
    this.applyDetail(this.detail);
  }

  async save(): Promise<void> {
    const d = this.detail?.detail;
    if (!d || this.saving) return;
    const id = d.id;
    const seq = this.detailSeq;
    this.saving = true;
    const t0 = performance.now();
    try {
      const r = await api.Update({ id, title: this.form.title, status: this.form.status as never, notes: this.form.notes, params: { ...this.form.params } });
      this.lastFetchMs = performance.now() - t0;
      if (seq !== this.detailSeq || this.selectedId !== id) return;
      if (!r.ok) {
        const e: Record<string, string> = {};
        for (const fe of r.errors ?? []) e[fe.field] = fe.message;
        this.errors = e;
        return;
      }
      this.applyDetail(r.detail);
      const nd = r.detail.detail;
      this.lg?.updateNode(id, nd.title, nd.status);
      const dn = this.dto?.nodes.find((x) => x.id === id);
      if (dn) dn.ti = nd.title;
      this.titleVersion++;
    } catch (err) {
      this.errors = { _: String(err) };
    } finally {
      this.saving = false;
    }
  }
}

export const app = new AppState();
