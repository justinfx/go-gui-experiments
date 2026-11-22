import { describe, expect, it } from "vitest";
import * as g from "./geom";

const L: g.Layout = { nodeWidth: 180, nodeHeaderH: 28, portRowH: 22, nodePadding: 8, portRadius: 5 };

describe("geometry", () => {
  it("portY matches graph.PortY", () => {
    expect(g.portY(L, 0)).toBe(39);
    expect(g.portY(L, 2)).toBe(83);
  });
  it("curveOffset matches graph.CurveOffset", () => {
    expect(g.curveOffset(0, 50)).toBe(60);
    expect(g.curveOffset(0, 400)).toBe(200);
    expect(g.curveOffset(400, 0)).toBe(200);
  });
  it("bezier control points go right out of the output and left into the input", () => {
    expect(g.linkControls(100, 10, 500, 90)).toEqual([300, 10, 300, 90]);
    expect(g.linkPath(0, 0, 100, 0)).toBe("M0,0 C60,0 40,0 100,0");
  });
  it("screen and graph coordinates round trip", () => {
    const v = { x: 100, y: -50, zoom: 2 };
    expect(g.screenToGraph(v, 300, 150)).toEqual([100, 100]);
    expect(g.graphToScreen(v, 100, 100)).toEqual([300, 150]);
  });
  it("culls by visible rect", () => {
    const r = g.visibleRect({ x: 0, y: 0, zoom: 0.5 }, 800, 600);
    expect(r).toEqual({ x: 0, y: 0, width: 1600, height: 1200 });
    expect(g.intersects(r, { x: 1500, y: 1100, width: 180, height: 80 })).toBe(true);
    expect(g.intersects(r, { x: 1700, y: 0, width: 180, height: 80 })).toBe(false);
  });
  it("hit tests a node box", () => {
    expect(g.hitNode({ x: 10, y: 10 }, L, 80, 100, 50)).toBe(true);
    expect(g.hitNode({ x: 10, y: 10 }, L, 80, 200, 50)).toBe(false);
  });
  it("fits with a margin and clamps zoom", () => {
    const v = g.fitViewport({ x: 0, y: 0, width: 1000, height: 500 }, 1080, 580, 40);
    expect(v.zoom).toBe(1);
    expect(v.x).toBe(40);
    expect(v.y).toBe(40);
    expect(g.fitViewport({ x: 0, y: 0, width: 1e6, height: 1e6 }, 100, 100, 0).zoom).toBe(0.02);
  });
  it("level of detail thresholds", () => {
    expect(g.lod(1)).toBe(0);
    expect(g.lod(0.39)).toBe(1);
    expect(g.lod(0.19)).toBe(2);
  });
  it("find is case-insensitive and first-match", () => {
    const ns = [{ title: "Read plate" }, { title: "Blur soft" }, { title: "blur hard" }];
    expect(g.findNode(ns, "BLUR")).toBe(ns[1]);
    expect(g.findNode(ns, "  ")).toBeUndefined();
  });
  it("status line", () => {
    expect(g.statusLine(40, 48, 1, null, null)).toBe("40 nodes · 48 links · zoom 100% · nothing selected · last fetch - ms");
    expect(g.statusLine(40, 48, 0.456, "Blur 3", 51.4)).toBe("40 nodes · 48 links · zoom 46% · Blur 3 · last fetch 51 ms");
  });
  it("slider text", () => {
    expect(g.sliderText(0.30000000000000004)).toBe("0.3");
    expect(g.floatStep(0, 4)).toBe(0.004);
  });
});
