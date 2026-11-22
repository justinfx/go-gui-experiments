// Pure graph geometry and data mapping (unit tested in geom.test.ts).
// The layout itself comes from Go: node X/Y, each node's Height(), and the
// layout constants from graph.*. Two one-liners from core/graph are mirrored
// here because they run per frame while a node is dragged: PortY and
// CurveOffset (see capabilities.md).

export type Layout = { nodeWidth: number; nodeHeaderH: number; portRowH: number; nodePadding: number; portRadius: number };
export type Viewport = { x: number; y: number; zoom: number };
export type Rect = { x: number; y: number; width: number; height: number };

/** graph.PortY: y offset of port row i from the node's top edge. */
export function portY(L: Layout, i: number): number {
  return L.nodeHeaderH + (i + 0.5) * L.portRowH;
}

/** graph.CurveOffset: horizontal control-point offset of a link. */
export function curveOffset(x1: number, x2: number): number {
  return Math.max(60, Math.abs(x2 - x1) * 0.5);
}

/** SVG path of a link from an output port to an input port. */
export function linkPath(x1: number, y1: number, x2: number, y2: number): string {
  const o = curveOffset(x1, x2);
  return `M${x1},${y1} C${x1 + o},${y1} ${x2 - o},${y2} ${x2},${y2}`;
}

/** Control points of the link bezier. */
export function linkControls(x1: number, y1: number, x2: number, y2: number): [number, number, number, number] {
  const o = curveOffset(x1, x2);
  return [x1 + o, y1, x2 - o, y2];
}

/** Screen (pane-relative) to graph coordinates. */
export function screenToGraph(v: Viewport, sx: number, sy: number): [number, number] {
  return [(sx - v.x) / v.zoom, (sy - v.y) / v.zoom];
}

export function graphToScreen(v: Viewport, gx: number, gy: number): [number, number] {
  return [gx * v.zoom + v.x, gy * v.zoom + v.y];
}

/** The graph-space rectangle visible in a pane of w x h pixels. */
export function visibleRect(v: Viewport, w: number, h: number): Rect {
  const [x, y] = screenToGraph(v, 0, 0);
  return { x, y, width: w / v.zoom, height: h / v.zoom };
}

export function intersects(a: Rect, b: Rect): boolean {
  return a.x < b.x + b.width && b.x < a.x + a.width && a.y < b.y + b.height && b.y < a.y + a.height;
}

/** Hit test: is graph point (gx, gy) inside the node box? */
export function hitNode(n: { x: number; y: number }, L: Layout, h: number, gx: number, gy: number): boolean {
  return gx >= n.x && gx <= n.x + L.nodeWidth && gy >= n.y && gy <= n.y + h;
}

/** Viewport that fits bounds into w x h with a pixel margin, clamped to zoom limits. */
export function fitViewport(b: Rect, w: number, h: number, margin: number, minZoom = 0.02, maxZoom = 4): Viewport {
  const zx = (w - 2 * margin) / b.width;
  const zy = (h - 2 * margin) / b.height;
  const zoom = Math.min(maxZoom, Math.max(minZoom, Math.min(zx, zy)));
  return { x: w / 2 - (b.x + b.width / 2) * zoom, y: h / 2 - (b.y + b.height / 2) * zoom, zoom };
}

/** Level of detail for a zoom: 0 full, 1 no port names (<40%), 2 title bars only, no text (<20%). */
export function lod(zoom: number): 0 | 1 | 2 {
  return zoom < 0.2 ? 2 : zoom < 0.4 ? 1 : 0;
}

/** Find: first node whose title contains q, case-insensitive. */
export function findNode<T extends { title: string }>(nodes: T[], q: string): T | undefined {
  const s = q.trim().toLowerCase();
  if (!s) return undefined;
  return nodes.find((n) => n.title.toLowerCase().includes(s));
}

/** Handle ids for Svelte Flow. */
export const inHandle = (i: number) => "i" + i;
export const outHandle = (i: number) => "o" + i;

/** Status bar text. */
export function statusLine(nodes: number, links: number, zoom: number, selected: string | null, fetchMs: number | null): string {
  return `${nodes} nodes · ${links} links · zoom ${Math.round(zoom * 100)}% · ${selected ?? "nothing selected"} · last fetch ${fetchMs == null ? "-" : Math.round(fetchMs)} ms`;
}

/** Slider step for a float param range, and the value text for a slider position. */
export function floatStep(min: number, max: number): number {
  const r = max - min;
  return r > 0 ? r / 1000 : 0.001;
}
export function sliderText(v: number): string {
  // Round off float noise from the slider step; String() matches graph.FormatFloat
  // ('f', -1) for these magnitudes.
  return String(Number(v.toPrecision(6)));
}
