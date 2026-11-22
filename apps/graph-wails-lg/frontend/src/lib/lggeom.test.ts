// The shared GoTTH canvas math (public/lg/geom.js), checked against core values.
import { describe, expect, it } from "vitest";
// @ts-expect-error node builtin, no @types/node in this project
import { readFileSync } from "node:fs";
// Load the classic script unchanged, through its CommonJS branch.
const mod = { exports: {} as any };
new Function("module", readFileSync("public/lg/geom.js", "utf8"))(mod);
const M = mod.exports;

describe("shared geom.js", () => {
  it("curve matches graph.CurveOffset with the Go-measured params", () => {
    const c = { min: 60, k: 0.5 };
    expect(M.curveOffset(0, 50, c)).toBe(60);
    expect(M.linkControls(100, 10, 500, 90, c)).toEqual([100, 10, 300, 10, 300, 90, 500, 90]);
  });
  it("screen/graph round trip and fit margin", () => {
    expect(M.graphToScreen(...M.screenToGraph(300, 150, 2, [10, 5]), 2, [10, 5])).toEqual([300, 150]);
    const v = M.fit([0, 0, 1000, 500], 1080, 580, 40, 0.02, 4);
    expect(v.scale).toBe(1);
    expect(M.fit([0, 0, 1e6, 1e6], 100, 100, 0, 0.02, 4).scale).toBe(0.02);
  });
  it("culls, hit tests and finds", () => {
    const ns = [{ x: 0, y: 0, w: 10, h: 10, ti: "Read" }, { x: 100, y: 0, w: 10, h: 10, ti: "Blur" }];
    expect(M.cullNodes(ns, [0, 0, 50, 50])).toEqual([0]);
    expect(M.hitTest(ns, 105, 5)).toBe(1);
    expect(M.findNode(ns, "blu")).toBe(1);
  });
});
