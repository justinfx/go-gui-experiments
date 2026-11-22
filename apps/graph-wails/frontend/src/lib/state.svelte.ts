// App state: graph data, viewport, selection and the properties form.
import { tick } from "svelte";
import { setMode, mode } from "mode-watcher";
import type { Node as FlowNode, Edge as FlowEdge } from "@xyflow/svelte";
import { api, type GNode, type GEdge, type DetailView, type models, type Palette } from "./api";
import { lod, fitViewport, findNode, inHandle, outHandle, portY, screenToGraph, type Layout, type Viewport } from "./geom";

export type Theme = "system" | "light" | "dark";
export type Size = "small" | "large";
export type NodeData = { n: GNode; h: number; sel?: boolean };
export type EdgeData = { e: GEdge; sel?: boolean };

/** The subset of useSvelteFlow() the app drives. */
export type FlowApi = {
  setViewport(v: Viewport): Promise<boolean>;
  getViewport(): Viewport;
};

type Form = { title: string; status: string; notes: string; params: Record<string, string> };

const raf = () => new Promise<void>((r) => requestAnimationFrame(() => r()));

class AppState {
  info = $state<models.AppInfo | null>(null);
  palettes = $state<models.PaletteSet | null>(null);
  layout = $state<Layout>({ nodeWidth: 180, nodeHeaderH: 28, portRowH: 22, nodePadding: 8, portRadius: 5 });
  statuses = $state<string[]>([]);
  ready = $state(false);
  bench = false;

  theme = $state<Theme>("system");
  size = $state<Size>("large");

  // graph
  nodes = $state.raw<FlowNode<NodeData>[]>([]);
  edges = $state.raw<FlowEdge<EdgeData>[]>([]);
  nodeCount = $state(0);
  linkCount = $state(0);
  bounds = { x: 0, y: 0, width: 1, height: 1 };
  loading = $state(false);
  graphSeq = 0;
  zoom = $state(1);
  /** Level of detail (geom.lod), changed only when the threshold is crossed. */
  lodLevel = $state<0 | 1 | 2>(0);
  flow: FlowApi | null = null;
  pane: HTMLElement | null = null;

  // selection and panel
  selectedId = $state<number | null>(null);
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
    if (this.selectedId == null) return null;
    const n = this.nodes.find((x) => x.data.n.id === this.selectedId);
    return n ? n.data.n.title : null;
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
    const [prefs, pal, layout, statuses] = await Promise.all([api.LoadPrefs(), api.Palette(), api.Layout(), api.Statuses()]);
    this.palettes = pal;
    this.layout = layout;
    this.statuses = statuses;
    this.theme = (["system", "light", "dark"].includes(prefs.theme) ? prefs.theme : "system") as Theme;
    this.size = this.bench ? "large" : prefs.size === "small" ? "small" : "large";
    setMode(this.theme);
    this.ready = true;
  }

  setTheme(t: Theme): void {
    this.theme = t;
    setMode(t);
    void api.SavePrefs(this.size, this.theme);
  }

  async setSize(s: Size): Promise<void> {
    if (s === this.size && this.nodes.length) return;
    if (!(await this.okToLeave())) return;
    this.size = s;
    void api.SavePrefs(this.size, this.theme);
    await this.loadGraph();
  }

  // ---- graph ----

  async loadGraph(): Promise<void> {
    const seq = ++this.graphSeq;
    this.loading = true;
    this.clearSelectionNow();
    const v = await api.Graph(this.size);
    if (seq !== this.graphSeq) return;
    const g = v.graph;
    // Go nil slices arrive as null.
    g.nodes ??= [];
    g.edges ??= [];
    for (const n of g.nodes) {
      n.inputs ??= [];
      n.outputs ??= [];
    }
    const L = this.layout;
    this.selectedId = null;
    this.nodes = g.nodes.map((n, i) => toFlowNode(n, v.heights![i], L));
    this.edges = g.edges.map(toFlowEdge);
    this.nodeCount = g.nodes.length;
    this.linkCount = g.edges.length;
    this.bounds = { x: g.MinX, y: g.MinY, width: Math.max(1, g.MaxX - g.MinX), height: Math.max(1, g.MaxY - g.MinY) };
    this.loading = false;
    await tick();
    await this.fit();
  }

  paneSize(): [number, number] {
    const el = this.pane;
    return el ? [el.clientWidth, el.clientHeight] : [800, 600];
  }

  async fit(): Promise<void> {
    const [w, h] = this.paneSize();
    await this.setViewport(fitViewport(this.bounds, w, h, 40));
  }

  async setViewport(v: Viewport): Promise<void> {
    if (!this.flow) return;
    await this.flow.setViewport(v);
    this.noteZoom(v.zoom);
  }

  noteZoom(z: number): void {
    this.zoom = z;
    const l = lod(z);
    if (l !== this.lodLevel) this.lodLevel = l;
  }

  viewport(): Viewport {
    return this.flow ? this.flow.getViewport() : { x: 0, y: 0, zoom: 1 };
  }

  /** Center graph point (gx, gy) at the given zoom (default: current). */
  async centerOn(gx: number, gy: number, zoom = this.viewport().zoom): Promise<void> {
    const [w, h] = this.paneSize();
    await this.setViewport({ x: w / 2 - gx * zoom, y: h / 2 - gy * zoom, zoom });
  }

  /** Zoom to z (clamped 2%..400%) about pane point (sx, sy). */
  async zoomAt(sx: number, sy: number, z: number): Promise<void> {
    z = Math.min(4, Math.max(0.02, z));
    const v = this.viewport();
    const [gx, gy] = screenToGraph(v, sx, sy);
    await this.setViewport({ x: sx - gx * z, y: sy - gy * z, zoom: z });
  }

  /** Zoom to z about the view center. */
  async zoomAboutCenter(z: number): Promise<void> {
    const [w, h] = this.paneSize();
    const v = this.viewport();
    const [cx, cy] = screenToGraph(v, w / 2, h / 2);
    await this.setViewport({ x: w / 2 - cx * z, y: h / 2 - cy * z, zoom: z });
  }

  async centerNode(id: number, zoom?: number): Promise<void> {
    const n = this.nodes.find((x) => x.data.n.id === id);
    if (!n) return;
    await this.centerOn(n.position.x + this.layout.nodeWidth / 2, n.position.y + n.data.h / 2, zoom);
  }

  /** Resolves after the next frame has been rendered. */
  async drawn(): Promise<void> {
    await tick();
    await raf();
    await raf();
  }

  async find(q: string): Promise<void> {
    const n = findNode(
      this.nodes.map((x) => x.data.n),
      q,
    );
    if (!n) return;
    if (await this.select(n.id)) await this.centerNode(n.id);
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

  /** Select a node (null clears). Returns false if the user kept their edits. */
  async select(id: number | null): Promise<boolean> {
    if (id === this.selectedId) return true;
    if (!(await this.okToLeave())) return false;
    if (id == null) {
      this.clearSelectionNow();
      return true;
    }
    const fn = this.nodes.find((x) => x.data.n.id === id);
    if (!fn) return false;
    this.setSelected(id);
    this.header = { kind: fn.data.n.kind, id };
    this.detail = null;
    this.errors = {};
    void this.loadDetail(id);
    return true;
  }

  private clearSelectionNow(): void {
    this.detailSeq++;
    if (this.selectedId != null) this.setSelected(null);
    this.header = null;
    this.detail = null;
    this.errors = {};
  }

  /**
   * Marks the selected node and its links through their data, replacing only
   * the affected node and edge objects: Svelte Flow reuses every unchanged
   * object, and only the touched components re-render. Selected links get
   * zIndex 1 so they draw on top.
   */
  private setSelected(id: number | null): void {
    const prev = this.selectedId;
    this.selectedId = id;
    if (prev === id) return;
    const hit = (x: number) => x === prev || x === id;
    this.nodes = this.nodes.map((n) => (hit(n.data.n.id) ? { ...n, data: { ...n.data, sel: n.data.n.id === id } } : n));
    this.edges = this.edges.map((e) => {
      const d = e.data!;
      if (!hit(d.e.from) && !hit(d.e.to)) return e;
      const sel = id != null && (d.e.from === id || d.e.to === id);
      return { ...e, zIndex: sel ? 1 : 0, data: { ...d, sel } };
    });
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
      this.nodes = this.nodes.map((x) => (x.data.n.id === id ? { ...x, data: { ...x.data, n: { ...x.data.n, title: nd.title, status: nd.status } } } : x));
    } catch (err) {
      this.errors = { _: String(err) };
    } finally {
      this.saving = false;
    }
  }
}

export function toFlowNode(n: GNode, h: number, L: Layout): FlowNode<NodeData> {
  const handles = [
    ...n.inputs!.map((_, i) => ({ id: inHandle(i), type: "target" as const, position: "left" as never, x: 0, y: portY(L, i), width: 0, height: 0 })),
    ...n.outputs!.map((_, i) => ({ id: outHandle(i), type: "source" as const, position: "right" as never, x: L.nodeWidth, y: portY(L, i), width: 0, height: 0 })),
  ];
  return {
    id: String(n.id),
    type: "g",
    position: { x: n.x, y: n.y },
    width: L.nodeWidth,
    height: h,
    measured: { width: L.nodeWidth, height: h },
    handles,
    data: { n, h },
    connectable: false,
  };
}

export function toFlowEdge(e: GEdge): FlowEdge<EdgeData> {
  return {
    id: String(e.id),
    type: "g",
    source: String(e.from),
    target: String(e.to),
    sourceHandle: outHandle(e.fromPort),
    targetHandle: inHandle(e.toPort),
    data: { e },
  };
}

export const app = new AppState();
