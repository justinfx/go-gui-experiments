// The graph canvas island: LiteGraph (@comfyorg/litegraph) does the view
// transform, pointer handling, node hit testing, selection and node dragging;
// the node and link drawing is replaced to follow the GGUIX layout and
// palette. The topology comes from the Go side as JSON (/graph.json).
(function () {
  "use strict";
  var LG = window.litegraph.js;
  var LiteGraph = LG.LiteGraph, LGraph = LG.LGraph, LGraphCanvas = LG.LGraphCanvas, LGraphNode = LG.LGraphNode;
  var M = window.GGeom;
  var G = (window.GGUIX = window.GGUIX || {});

  var wrap = document.getElementById("canvas-wrap");
  var el = document.getElementById("graph");
  var palettes = JSON.parse(document.getElementById("palettes").textContent);
  var pal = palettes.light;

  // Library settings: drag on empty canvas pans ("legacy" mode); the wheel
  // is handled below. No search box, context menu, slots or link editing.
  LiteGraph.canvasNavigationMode = "legacy";
  LiteGraph.MAX_NUMBER_OF_NODES = 100000;

  class OpNode extends LGraphNode {
    constructor() { super(""); this.resizable = false; }
    isPointInCollapse() { return false; }
  }

  var data = null;       // the GraphDTO
  var byId = new Map();  // id -> OpNode
  var edges = [];        // [{a: OpNode, ap, b: OpNode, bp, t}]
  var headerH = 28, portR = 5, curve = { min: 60, k: 0.5 };
  var lastVisibleNodes = 0;

  var graph = new LGraph();
  var canvas = new LGraphCanvas(el, graph, { skip_render: true });
  canvas.allow_searchbox = false;
  canvas.render_canvas_border = false;
  canvas.background_image = null;
  canvas.clear_background_color = null;
  canvas.show_info = false;
  canvas.multi_select = false;
  canvas.allow_reconnect_links = false;
  canvas.processContextMenu = function () {};
  canvas.ds.min_scale = M.MIN_SCALE;
  canvas.ds.max_scale = M.MAX_SCALE;

  // DragAndScale reads the element size for the visible area; give it CSS
  // pixels so culling matches what is on screen on a Retina display.
  canvas.ds.element = {
    get width() { return el.clientWidth; },
    get height() { return el.clientHeight; },
    getBoundingClientRect: function () { return el.getBoundingClientRect(); }
  };

  // ------------------------------------------------------------ size

  var dpr = 1;
  function resize() {
    var w = wrap.clientWidth, h = wrap.clientHeight;
    dpr = window.devicePixelRatio || 1;
    el.style.width = w + "px";
    el.style.height = h + "px";
    el.width = Math.max(1, Math.round(w * dpr));
    el.height = Math.max(1, Math.round(h * dpr));
    canvas.ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    canvas.setDirty(true, true);
  }
  new ResizeObserver(function () { resize(); }).observe(wrap);
  resize();

  // ------------------------------------------------------------ drawing

  function font(px, bold) { return (bold ? "600 " : "") + px + "px -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif"; }

  // Background: Canvas fill and a line grid that moves with the graph
  // (hidden below 30%).
  canvas.onDrawBackground = function (ctx, area) {
    ctx.fillStyle = pal.Canvas;
    ctx.fillRect(area[0], area[1], area[2], area[3]);
    var s = canvas.ds.scale;
    if (s < 0.3) return;
    var step = 20;
    var x0 = Math.floor(area[0] / step) * step, y0 = Math.floor(area[1] / step) * step;
    var x1 = area[0] + area[2], y1 = area[1] + area[3];
    ctx.beginPath();
    for (var x = x0; x <= x1; x += step) { ctx.moveTo(x, area[1]); ctx.lineTo(x, y1); }
    for (var y = y0; y <= y1; y += step) { ctx.moveTo(area[0], y); ctx.lineTo(x1, y); }
    ctx.strokeStyle = pal.Grid;
    ctx.lineWidth = 1 / s;
    ctx.stroke();
  };

  function selectedNode() {
    var it = canvas.selected_nodes && Object.values(canvas.selected_nodes)[0];
    return it || null;
  }

  // Links, batched into one path per color; the selected node's links last,
  // in Selected, on top of the others.
  canvas.drawConnections = function (ctx) {
    if (!data) return;
    var s = canvas.ds.scale;
    var vr = M.visibleRect(el.clientWidth, el.clientHeight, s, canvas.ds.offset);
    var sel = selectedNode();
    var paths = {};
    var selPath = null;
    for (var i = 0; i < edges.length; i++) {
      var e = edges[i];
      var a = e.a, b = e.b;
      var x1 = a.pos[0] + a.gw, y1 = a.pos[1] - headerH + a.gout[e.ap];
      var x2 = b.pos[0], y2 = b.pos[1] - headerH + b.gin[e.bp];
      var c = M.linkControls(x1, y1, x2, y2, curve);
      if (!M.overlaps(vr, M.controlsBounds(c))) continue;
      var p;
      if (sel && (a === sel || b === sel)) p = selPath || (selPath = new Path2D());
      else p = paths[e.t] || (paths[e.t] = new Path2D());
      p.moveTo(c[0], c[1]);
      p.bezierCurveTo(c[2], c[3], c[4], c[5], c[6], c[7]);
    }
    ctx.lineWidth = 2;
    for (var t in paths) {
      ctx.strokeStyle = pal.Link[t] || pal.Link.image;
      ctx.stroke(paths[t]);
    }
    if (selPath) {
      ctx.strokeStyle = pal.Selected;
      ctx.stroke(selPath);
    }
  };

  function roundRect(ctx, x, y, w, h, r) {
    ctx.beginPath();
    ctx.roundRect(x, y, w, h, r);
  }

  // One node, drawn with the context translated to node.pos (the top of the
  // body, under the title bar, as LiteGraph lays it out).
  canvas.drawNode = function (node, ctx) {
    var s = canvas.ds.scale;
    var lod = M.detail(s);
    var w = node.gw, h = node.gh, top = -headerH;
    var kind = pal.Kind[node.kind] || "#666";
    if (lod === 0) {
      ctx.fillStyle = pal.NodeBody;
      ctx.fillRect(0, top, w, h);
      ctx.fillStyle = kind;
      ctx.fillRect(0, top, w, headerH);
    } else {
      roundRect(ctx, 0, top, w, h, 6);
      ctx.fillStyle = pal.NodeBody;
      ctx.fill();
      ctx.lineWidth = 1;
      ctx.strokeStyle = pal.NodeBorder;
      ctx.stroke();
      ctx.beginPath();
      ctx.roundRect(0, top, w, headerH, [6, 6, 0, 0]);
      ctx.fillStyle = kind;
      ctx.fill();
      // Title and status dot.
      ctx.fillStyle = pal.KindText;
      ctx.font = font(13, true);
      ctx.textAlign = "left";
      ctx.textBaseline = "middle";
      ctx.fillText(node.title, 8, top + headerH / 2, w - 30);
      ctx.beginPath();
      ctx.arc(w - 12, top + headerH / 2, 4, 0, Math.PI * 2);
      ctx.fillStyle = pal.Status[node.status] || pal.Status.ok;
      ctx.fill();
      // Ports.
      var i, p, y;
      ctx.font = font(12, false);
      for (i = 0; i < node.gins.length; i++) {
        p = node.gins[i]; y = top + p.dy;
        ctx.beginPath();
        ctx.arc(0, y, portR, 0, Math.PI * 2);
        ctx.fillStyle = pal.Port[p.t] || pal.Port.image;
        ctx.fill();
        if (lod === 2) {
          ctx.fillStyle = pal.NodeText;
          ctx.textAlign = "left";
          ctx.fillText(p.n, portR + 6, y);
        }
      }
      for (i = 0; i < node.gouts.length; i++) {
        p = node.gouts[i]; y = top + p.dy;
        ctx.beginPath();
        ctx.arc(w, y, portR, 0, Math.PI * 2);
        ctx.fillStyle = pal.Port[p.t] || pal.Port.image;
        ctx.fill();
        if (lod === 2) {
          ctx.fillStyle = pal.NodeText;
          ctx.textAlign = "right";
          ctx.fillText(p.n, w - portR - 6, y);
        }
      }
    }
    if (node.selected) {
      roundRect(ctx, 0, top, w, h, 6);
      ctx.lineWidth = 2;
      ctx.strokeStyle = pal.Selected;
      ctx.stroke();
    }
  };

  // Every front redraw also redraws the background canvas (grid and links),
  // so links follow a dragged node live and the selection colors update.
  var drawWaiters = [];
  var origDraw = canvas.draw;
  canvas.draw = function (fc, fb) {
    var dirty = canvas.dirty_canvas || fc;
    if (dirty) canvas.dirty_bgcanvas = true;
    origDraw.call(canvas, fc, fb);
    if (dirty) {
      lastVisibleNodes = canvas.visible_nodes.length;
      updateZoom();
      var ws = drawWaiters; drawWaiters = [];
      for (var i = 0; i < ws.length; i++) ws[i]();
    }
  };
  // Render loop: draw only when something is dirty.
  (function frame() {
    canvas.draw();
    requestAnimationFrame(frame);
  })();

  // Resolves after the next frame that redrew the canvas.
  G.nextDraw = function () {
    canvas.setDirty(true, true);
    return new Promise(function (r) { drawWaiters.push(r); });
  };

  // ------------------------------------------------------------ input

  // Wheel and two-finger scroll pan; Cmd/Ctrl + wheel (and a Chrome pinch,
  // which arrives as ctrl + wheel) zooms about the pointer.
  wrap.addEventListener("wheel", function (e) {
    e.preventDefault();
    e.stopPropagation();
    var ds = canvas.ds;
    var dy = e.deltaMode === 1 ? e.deltaY * 16 : e.deltaY, dx = e.deltaMode === 1 ? e.deltaX * 16 : e.deltaX;
    if (e.ctrlKey || e.metaKey) {
      var r = el.getBoundingClientRect();
      var f = Math.exp(-dy * (e.ctrlKey && !e.metaKey ? 0.01 : 0.002));
      setView(M.zoomAbout(ds.scale, ds.offset, ds.scale * f, e.clientX - r.left, e.clientY - r.top, M.MIN_SCALE, M.MAX_SCALE));
    } else {
      ds.offset[0] -= dx / ds.scale;
      ds.offset[1] -= dy / ds.scale;
      canvas.setDirty(true, true);
    }
  }, { capture: true, passive: false });

  // Safari / WKWebView pinch arrives as gesture events.
  var gestureStart = 1;
  wrap.addEventListener("gesturestart", function (e) { e.preventDefault(); gestureStart = canvas.ds.scale; });
  wrap.addEventListener("gesturechange", function (e) {
    e.preventDefault();
    var r = el.getBoundingClientRect(), ds = canvas.ds;
    setView(M.zoomAbout(ds.scale, ds.offset, gestureStart * e.scale, e.clientX - r.left, e.clientY - r.top, M.MIN_SCALE, M.MAX_SCALE));
  });
  wrap.addEventListener("gestureend", function (e) { e.preventDefault(); });

  // Selection goes through the panel's dirty guard; Cancel keeps the old one.
  var origSelect = canvas.processSelect;
  canvas.processSelect = function (item, e, sticky) {
    var cur = selectedNode();
    if (item === cur || (item && !(item instanceof OpNode))) return;
    var go = function () {
      if (item) origSelect.call(canvas, item, e, sticky);
      else canvas.deselectAll();
      canvas.setDirty(true, true);
      notifySelection();
    };
    if (G.guard) G.guard(go); else go();
  };
  function notifySelection() {
    var n = selectedNode();
    if (G.onSelect) G.onSelect(n ? { id: n.id, kind: n.kind, title: n.title } : null);
  }

  // ------------------------------------------------------------ view

  function setView(v) {
    canvas.ds.scale = v.scale;
    canvas.ds.offset[0] = v.offset[0];
    canvas.ds.offset[1] = v.offset[1];
    canvas.setDirty(true, true);
    updateZoom();
  }

  var lastZoom = -1;
  function updateZoom() {
    var z = Math.round(canvas.ds.scale * 100);
    if (z === lastZoom) return;
    lastZoom = z;
    if (G.onZoom) G.onZoom(z);
  }

  function fit() {
    if (!data) return;
    setView(M.fit(data.bounds, el.clientWidth, el.clientHeight, M.FIT_MARGIN, M.MIN_SCALE, M.MAX_SCALE));
  }

  function center(node, scale) {
    setView(M.centerOn(node.pos[0] + node.gw / 2, node.pos[1] - headerH + node.gh / 2, el.clientWidth, el.clientHeight, scale || canvas.ds.scale));
  }

  // ------------------------------------------------------------ data

  function build(d) {
    data = d;
    headerH = d.headerH; portR = d.portR; curve = d.curve;
    LiteGraph.NODE_TITLE_HEIGHT = headerH;
    graph = new LGraph();
    byId = new Map();
    for (var i = 0; i < d.nodes.length; i++) {
      var n = d.nodes[i];
      var node = new OpNode();
      node.id = n.id;
      node.title = n.ti;
      node.kind = n.k;
      node.status = n.s;
      node.gw = n.w; node.gh = n.h;
      node.gins = n.in; node.gouts = n.out;
      node.gin = n.in.map(function (p) { return p.dy; });
      node.gout = n.out.map(function (p) { return p.dy; });
      node.pos = [n.x, n.y + headerH];
      node.size = [n.w, n.h - headerH];
      graph.add(node, true);
      byId.set(n.id, node);
    }
    edges = [];
    for (var j = 0; j < d.edges.length; j++) {
      var e = d.edges[j];
      var a = byId.get(e.f), b = byId.get(e.to);
      if (a && b) edges.push({ a: a, ap: e.fp, b: b, bp: e.tp, t: e.t });
    }
    canvas.setGraph(graph);
    if (G.onGraph) G.onGraph(d.nodes.length, d.edges.length);
  }

  var loadSeq = 0;
  // Loads a size (with the latency), clears the selection and fits.
  G.load = function (size) {
    var seq = ++loadSeq;
    canvas.deselectAll && canvas.deselectAll();
    notifySelection();
    // GGUIX Wails LiteGraph: the host may supply the topology (Wails bindings).
    var got = G.fetchGraph ? G.fetchGraph(size) : fetch("/graph.json?size=" + encodeURIComponent(size)).then(function (r) { return r.json(); });
    return got.then(function (d) {
      if (seq !== loadSeq) return;
      build(d);
      fit();
      return G.nextDraw();
    });
  };

  G.fit = fit;
  G.centerBounds = function () {
    var b = data.bounds;
    setView(M.centerOn((b[0] + b[2]) / 2, (b[1] + b[3]) / 2, el.clientWidth, el.clientHeight, 1));
  };
  G.select = function (id, opts) {
    var n = byId.get(id);
    if (!n) return false;
    var go = function () {
      canvas.deselectAll();
      canvas.select(n);
      canvas.bringToFront(n);
      if (opts && opts.center) center(n, opts.scale);
      canvas.setDirty(true, true);
      notifySelection();
    };
    if (opts && opts.noGuard) go(); else G.guard(go);
    return true;
  };
  G.clearSelection = function () {
    if (!selectedNode()) return;
    G.guard(function () { canvas.deselectAll(); canvas.setDirty(true, true); notifySelection(); });
  };
  G.find = function (q) {
    if (!data) return false;
    var i = M.findNode(data.nodes, q);
    if (i < 0) return false;
    return G.select(data.nodes[i].id, { center: true });
  };
  G.updateNode = function (id, title, status) {
    var n = byId.get(id);
    if (!n) return;
    n.title = title; n.status = status;
    canvas.setDirty(true, true);
  };
  G.nodeTitle = function (id) { var n = byId.get(id); return n ? n.title : null; };
  G.setTheme = function (dark) { pal = dark ? palettes.dark : palettes.light; canvas.setDirty(true, true); };
  G.view = function () { return { scale: canvas.ds.scale, offset: [canvas.ds.offset[0], canvas.ds.offset[1]] }; };
  G.setView = setView;
  G.panBy = function (dx, dy) { canvas.ds.offset[0] -= dx; canvas.ds.offset[1] -= dy; canvas.setDirty(true, true); };
  G.zoomCenter = function (s) {
    var ds = canvas.ds;
    setView(M.zoomAbout(ds.scale, ds.offset, s, el.clientWidth / 2, el.clientHeight / 2, M.MIN_SCALE, M.MAX_SCALE));
  };
  G.visibleNodes = function () { return lastVisibleNodes; };
  G.canvasEl = el;
  // Page coordinates of a node's title bar center (for UI tests).
  G.nodeScreen = function (id) {
    var n = byId.get(id);
    if (!n) return null;
    var r = el.getBoundingClientRect(), ds = canvas.ds;
    var p = M.graphToScreen(n.pos[0] + n.gw / 2, n.pos[1] - headerH / 2, ds.scale, ds.offset);
    return { x: r.left + p[0], y: r.top + p[1], gx: n.pos[0], gy: n.pos[1] - headerH };
  };
  G.selectedNodeId = function () { var n = selectedNode(); return n ? n.id : 0; };
})();
