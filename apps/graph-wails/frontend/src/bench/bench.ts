// Bench script (BRIEF section 5). Runs in the page: the desktop webview
// (GGUIX_BENCH=1) or a browser opened with ?bench=1.
import { tick } from "svelte";
import { app } from "$lib/state.svelte";
import { api } from "$lib/api";

const sleep = (ms: number) => new Promise<void>((r) => setTimeout(r, ms));
const now = () => performance.now();
const round = (x: number) => Math.round(x * 100) / 100;

function emit(event: string, fields: Record<string, unknown>): void {
  console.log("GGUIX_METRIC " + JSON.stringify({ event, ...fields }));
  if (app.isDesktop) void api.EmitMetric(event, JSON.stringify(fields));
}

async function until(cond: () => boolean, timeout = 60_000): Promise<void> {
  const t0 = now();
  while (!cond()) {
    if (now() - t0 > timeout) throw new Error("bench timeout");
    await sleep(2);
  }
}

/** Details for id are shown in the panel. */
function detailShown(id: number): boolean {
  return document.querySelector(`[data-testid=panel-form][data-detail-id="${id}"]`) != null;
}

class Probe {
  gaps: number[] = [];
  private id = 0;
  start(): void {
    this.gaps = [];
    let last = now();
    this.id = window.setInterval(() => {
      const t = now();
      this.gaps.push(Math.max(0, t - last - 16));
      last = t;
    }, 16);
  }
  stop(): { max_gap_ms: number; p95_gap_ms: number } {
    clearInterval(this.id);
    const g = [...this.gaps].sort((a, b) => a - b);
    const p95 = g.length ? g[Math.min(g.length - 1, Math.floor(g.length * 0.95))] : 0;
    return { max_gap_ms: round(g.length ? g[g.length - 1] : 0), p95_gap_ms: round(p95) };
  }
}

/** Runs n steps on a 16 ms absolute schedule. */
async function steps(n: number, fn: (k: number) => Promise<void>): Promise<void> {
  const t0 = now();
  for (let k = 0; k < n; k++) {
    await fn(k);
    const wait = t0 + (k + 1) * 16 - now();
    if (wait > 0) await sleep(wait);
    else await tick();
  }
}

export async function runBench(): Promise<void> {
  try {
    await app.loadGraph();
    await app.drawn();
    const info = app.info!;
    emit("ready", { ms: round(info.target === "desktop" ? Date.now() - info.processStartMs : now()) });

    let t0 = now();
    await app.select(102500);
    await app.centerNode(102500, 1);
    await app.drawn();
    await until(() => detailShown(102500));
    emit("center", { ms: round(now() - t0) });

    const probe = new Probe();
    probe.start();
    t0 = now();
    await steps(200, async () => {
      const v = app.viewport();
      await app.setViewport({ x: v.x - 40 * v.zoom, y: v.y - 15 * v.zoom, zoom: v.zoom });
    });
    await app.drawn();
    emit("pan", { total_ms: round(now() - t0), ...probe.stop() });

    const b = app.bounds;
    await app.centerOn(b.x + b.width / 2, b.y + b.height / 2, 1);
    await app.drawn();
    probe.start();
    t0 = now();
    const z0 = 1, z1 = 0.05;
    await steps(60, async (k) => {
      await app.zoomAboutCenter(z0 * Math.pow(z1 / z0, (k + 1) / 60));
    });
    await app.drawn();
    const visible = document.querySelectorAll(".svelte-flow__node").length;
    emit("zoom_out", { total_ms: round(now() - t0), ...probe.stop(), visible_nodes: visible });

    const times: number[] = [];
    for (let id = 100100; id <= 102000; id += 100) {
      t0 = now();
      await app.select(id);
      await until(() => detailShown(id));
      await app.drawn();
      times.push(now() - t0);
    }
    const s = [...times].sort((a, b) => a - b);
    emit("select", { median_ms: round((s[9] + s[10]) / 2), max_ms: round(s[s.length - 1]) });

    const id = app.selectedId!;
    t0 = now();
    app.form.title = "Bench edit";
    await app.save();
    await until(() => document.querySelector(`[data-node-id="${id}"] .gtitle`)?.textContent === "Bench edit" || app.nodes.find((n) => n.data.n.id === id)?.data.n.title === "Bench edit");
    await app.drawn();
    emit("save", { ms: round(now() - t0) });
  } catch (err) {
    emit("error", { message: String(err) });
  }
  emit("done", {});
  if (app.isDesktop) {
    await sleep(200);
    await api.Quit();
  }
}
