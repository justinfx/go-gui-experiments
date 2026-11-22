// Pure viewport and drawing math for the canvas, shared by graph.js and the
// Node tests (tests/geom.test.mjs). The view follows LiteGraph's
// DragAndScale convention: screen = (graph + offset) * scale.
(function (root) {
  "use strict";

  function screenToGraph(sx, sy, scale, offset) {
    return [sx / scale - offset[0], sy / scale - offset[1]];
  }

  function graphToScreen(gx, gy, scale, offset) {
    return [(gx + offset[0]) * scale, (gy + offset[1]) * scale];
  }

  function clamp(v, lo, hi) { return v < lo ? lo : v > hi ? hi : v; }

  // Zoom to newScale keeping the graph point under screen point (px, py) fixed.
  function zoomAbout(scale, offset, newScale, px, py, minS, maxS) {
    newScale = clamp(newScale, minS, maxS);
    var g = screenToGraph(px, py, scale, offset);
    return { scale: newScale, offset: [px / newScale - g[0], py / newScale - g[1]] };
  }

  // Fit bounds [minX, minY, maxX, maxY] into a w x h view with a margin in
  // screen pixels, clamped to the zoom range.
  function fit(bounds, w, h, margin, minS, maxS) {
    var bw = Math.max(1, bounds[2] - bounds[0]), bh = Math.max(1, bounds[3] - bounds[1]);
    var s = Math.min((w - 2 * margin) / bw, (h - 2 * margin) / bh);
    s = clamp(s, minS, maxS);
    var cx = (bounds[0] + bounds[2]) / 2, cy = (bounds[1] + bounds[3]) / 2;
    return { scale: s, offset: [w / 2 / s - cx, h / 2 / s - cy] };
  }

  // Center graph point (gx, gy) in a w x h view at the given scale.
  function centerOn(gx, gy, w, h, scale) {
    return { scale: scale, offset: [w / 2 / scale - gx, h / 2 / scale - gy] };
  }

  // Visible graph rect [x, y, w, h] for a w x h view.
  function visibleRect(w, h, scale, offset) {
    return [-offset[0], -offset[1], w / scale, h / scale];
  }

  // graph.CurveOffset as max(curve.min, |x2 - x1| * curve.k): the values come
  // from the Go side, which measures the core function.
  function curveOffset(x1, x2, curve) {
    return Math.max(curve.min, Math.abs(x2 - x1) * curve.k);
  }

  // Cubic bezier control points for a link: out of the output to the right,
  // into the input from the left.
  function linkControls(x1, y1, x2, y2, curve) {
    var d = curveOffset(x1, x2, curve);
    return [x1, y1, x1 + d, y1, x2 - d, y2, x2, y2];
  }

  // Bounding box of a cubic bezier's control polygon (contains the curve).
  function controlsBounds(c) {
    var minX = Math.min(c[0], c[2], c[4], c[6]), maxX = Math.max(c[0], c[2], c[4], c[6]);
    var minY = Math.min(c[1], c[3], c[5], c[7]), maxY = Math.max(c[1], c[3], c[5], c[7]);
    return [minX, minY, maxX - minX, maxY - minY];
  }

  function overlaps(a, b) {
    return a[0] <= b[0] + b[2] && b[0] <= a[0] + a[2] && a[1] <= b[1] + b[3] && b[1] <= a[1] + a[3];
  }

  // Indexes of the nodes ({x, y, w, h}) that overlap the rect.
  function cullNodes(nodes, rect) {
    var out = [];
    for (var i = 0; i < nodes.length; i++) {
      var n = nodes[i];
      if (overlaps(rect, [n.x, n.y, n.w, n.h])) out.push(i);
    }
    return out;
  }

  // Topmost node (last in draw order) containing the graph point, or -1.
  function hitTest(nodes, gx, gy) {
    for (var i = nodes.length - 1; i >= 0; i--) {
      var n = nodes[i];
      if (gx >= n.x && gx <= n.x + n.w && gy >= n.y && gy <= n.y + n.h) return i;
    }
    return -1;
  }

  // Level of detail for a zoom: full, no port names, or title bars only.
  function detail(scale) {
    if (scale < 0.2) return 0;
    if (scale < 0.4) return 1;
    return 2;
  }

  // First node (in data order) whose title contains q, case-insensitively.
  function findNode(nodes, q) {
    q = String(q || "").trim().toLowerCase();
    if (!q) return -1;
    for (var i = 0; i < nodes.length; i++) {
      if (String(nodes[i].ti).toLowerCase().indexOf(q) >= 0) return i;
    }
    return -1;
  }

  var api = {
    screenToGraph: screenToGraph, graphToScreen: graphToScreen, zoomAbout: zoomAbout, fit: fit,
    centerOn: centerOn, visibleRect: visibleRect, curveOffset: curveOffset, linkControls: linkControls,
    controlsBounds: controlsBounds, overlaps: overlaps, cullNodes: cullNodes, hitTest: hitTest,
    detail: detail, findNode: findNode, clamp: clamp,
    MIN_SCALE: 0.02, MAX_SCALE: 4, FIT_MARGIN: 40
  };
  if (typeof module === "object" && module.exports) module.exports = api;
  else root.GGeom = api;
})(this);
