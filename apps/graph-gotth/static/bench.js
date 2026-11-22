// GGUIX Graph bench (brief section 5). Loaded only in bench mode. Each step
// logs one `GGUIX_METRIC {json}` line; in the desktop shell the line is also
// POSTed to /bench/metric so Go writes it to stdout (and quits on "done").
(function () {
  "use strict";
  var G = window.GGUIX;
  var desktop = document.body.dataset.desktop === "true";
  var now = function () { return performance.now(); };
  var sleep = function (ms) { return new Promise(function (r) { setTimeout(r, ms); }); };
  var r1 = function (x) { return Math.round(x * 10) / 10; };

  function emit(event, fields) {
    var line = "GGUIX_METRIC " + JSON.stringify(Object.assign({ event: event }, fields || {}));
    console.log(line);
    if (desktop) return fetch("/bench/metric", { method: "POST", body: line, keepalive: true }).catch(function () {});
    return Promise.resolve();
  }
  window.addEventListener("error", function (e) { emit("error", { message: String(e.message) }); });

  function until(pred, timeoutMs) {
    var t0 = now();
    return new Promise(function (resolve, reject) {
      (function poll() {
        if (pred()) return resolve();
        if (now() - t0 > (timeoutMs || 30000)) return reject(new Error("timeout"));
        setTimeout(poll, 1);
      })();
    });
  }

  // UI tick probe: a 16 ms setInterval; the drift is how late each tick ran.
  function probe() {
    var gaps = [], last = now();
    var h = setInterval(function () { var t = now(); gaps.push(Math.max(0, t - last - 16)); last = t; }, 16);
    return function () {
      clearInterval(h);
      var s = gaps.slice().sort(function (a, b) { return a - b; });
      return {
        max_gap_ms: r1(s.length ? s[s.length - 1] : 0),
        p95_gap_ms: r1(s.length ? s[Math.min(s.length - 1, Math.floor(s.length * 0.95))] : 0)
      };
    };
  }

  // n steps, one every 16 ms, then wait for the frame that shows the last one.
  function steps(n, fn) {
    return new Promise(function (resolve) {
      var i = 0;
      (function step() {
        fn(i);
        i++;
        if (i < n) setTimeout(step, 16);
        else resolve();
      })();
    }).then(function () { return G.nextDraw(); });
  }

  function shown(id) { return function () { return G.shownId() === id && !document.getElementById("panel-loading"); }; }

  async function run() {
    await G.ready;
    var start = desktop && window.GGUIX_START_MS ? window.GGUIX_START_MS : performance.timeOrigin;
    await emit("ready", { ms: r1(performance.timeOrigin + now() - start) });

    // center
    var t0 = now();
    G.select(102500, { center: true, scale: 1, noGuard: true });
    await Promise.all([G.nextDraw(), until(shown(102500))]);
    await emit("center", { ms: r1(now() - t0) });

    // pan
    var stop = probe();
    t0 = now();
    await steps(200, function () { G.panBy(40, 15); });
    var p = stop();
    await emit("pan", { total_ms: r1(now() - t0), max_gap_ms: p.max_gap_ms, p95_gap_ms: p.p95_gap_ms });

    // zoom_out: first center on the graph bounds at 100% (untimed).
    G.centerBounds();
    await G.nextDraw();
    stop = probe();
    t0 = now();
    await steps(60, function (i) { G.zoomCenter(Math.pow(0.05, (i + 1) / 60)); });
    p = stop();
    await emit("zoom_out", { total_ms: r1(now() - t0), max_gap_ms: p.max_gap_ms, p95_gap_ms: p.p95_gap_ms, visible_nodes: G.visibleNodes() });

    // select
    var times = [];
    for (var id = 100100; id <= 102000; id += 100) {
      t0 = now();
      G.select(id, { noGuard: true });
      await until(shown(id));
      times.push(now() - t0);
    }
    times.sort(function (a, b) { return a - b; });
    await emit("select", { median_ms: r1((times[9] + times[10]) / 2), max_ms: r1(times[times.length - 1]) });

    // save
    var sel = G.selectedId();
    var title = document.getElementById("f-title");
    t0 = now();
    title.value = "Bench edit";
    title.dispatchEvent(new Event("input", { bubbles: true }));
    document.getElementById("props").requestSubmit();
    var swaps = G.swaps;
    await until(function () { return G.swaps > swaps && G.nodeTitle(sel) === "Bench edit"; });
    await G.nextDraw();
    await emit("save", { ms: r1(now() - t0) });

    await emit("done");
  }

  run().catch(function (e) { emit("error", { message: String(e && e.message || e) }).then(function () { emit("done"); }); });
})();
