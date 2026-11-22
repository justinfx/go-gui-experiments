import { test } from "node:test";
import assert from "node:assert/strict";
import { createRequire } from "node:module";
const M = createRequire(import.meta.url)("../static/geom.js");

test("screen and graph round trip", () => {
  const g = M.screenToGraph(300, 200, 2, [10, -5]);
  assert.deepEqual(M.graphToScreen(g[0], g[1], 2, [10, -5]), [300, 200]);
});
test("zoom about pointer keeps the point fixed and clamps", () => {
  const v = M.zoomAbout(1, [0, 0], 2, 100, 50, 0.1, 4);
  assert.deepEqual(M.screenToGraph(100, 50, v.scale, v.offset), [100, 50]);
  assert.equal(M.zoomAbout(1, [0, 0], 99, 0, 0, 0.1, 4).scale, 4);
});
test("fit uses a 40 px margin", () => {
  const v = M.fit([0, 0, 1000, 500], 1080, 1000, 40, 0.1, 4);
  assert.equal(v.scale, 1);
  assert.deepEqual(M.graphToScreen(0, 0, v.scale, v.offset), [40, 250]);
});
test("link control points follow CurveOffset", () => {
  const c = M.linkControls(0, 0, 50, 10, { min: 60, k: 0.5 });
  assert.deepEqual(c, [0, 0, 60, 0, -10, 10, 50, 10]);
  assert.equal(M.curveOffset(0, 400, { min: 60, k: 0.5 }), 200);
});
test("culling and hit testing", () => {
  const nodes = [{ x: 0, y: 0, w: 10, h: 10 }, { x: 100, y: 100, w: 10, h: 10 }, { x: 5, y: 5, w: 10, h: 10 }];
  assert.deepEqual(M.cullNodes(nodes, [0, 0, 50, 50]), [0, 2]);
  assert.equal(M.hitTest(nodes, 7, 7), 2);
  assert.equal(M.hitTest(nodes, 50, 50), -1);
});
test("find is case-insensitive, first in order", () => {
  assert.equal(M.findNode([{ ti: "Read1" }, { ti: "Keyer3" }, { ti: "keyer30" }], "KEYER3"), 1);
  assert.equal(M.findNode([{ ti: "a" }], ""), -1);
});
test("level of detail", () => {
  assert.equal(M.detail(0.1), 0); assert.equal(M.detail(0.3), 1); assert.equal(M.detail(1), 2);
});
