// Page glue: toolbar, status bar, the dirty guard, and the htmx-driven
// properties panel (templ fragments from /panel/{id}).
(function () {
  "use strict";
  var G = (window.GGUIX = window.GGUIX || {});
  var $ = function (s, r) { return (r || document).querySelector(s); };
  var post = function (url, obj) {
    return fetch(url, { method: "POST", headers: { "Content-Type": "application/x-www-form-urlencoded" }, body: new URLSearchParams(obj).toString() }).catch(function () {});
  };

  var desktop = document.body.dataset.desktop === "true";
  var selected = null; // {id, kind, title}
  var counts = "0 nodes · 0 links";
  G.swaps = 0;

  // ------------------------------------------------------------ status bar

  G.onGraph = function (n, m) {
    counts = n.toLocaleString("en-US") + " nodes · " + m.toLocaleString("en-US") + " links";
    $("#sb-counts").textContent = counts;
  };
  G.onZoom = function (z) {
    $("#zoom-label").textContent = z + "%";
    $("#sb-zoom").textContent = "zoom " + z + "%";
  };
  function showSelected() {
    var t = selected ? (G.nodeTitle(selected.id) || selected.title) : "nothing selected";
    $("#sb-sel").textContent = t;
  }
  function showFetch(ms) { $("#sb-fetch").textContent = "last fetch " + Math.round(ms) + " ms"; }

  // ------------------------------------------------------------ dirty guard

  var initial = null, forced = false, pending = null;
  function form() { return $("#props"); }
  function snapshot(f) { return new URLSearchParams(new FormData(f)).toString(); }
  function isDirty() {
    var f = form();
    return !!f && (forced || (initial !== null && snapshot(f) !== initial));
  }
  G.isDirty = isDirty;
  function refreshDirty() {
    var f = form();
    if (!f) return;
    var d = isDirty();
    ["#save", "#revert"].forEach(function (sel) {
      var b = $(sel, f);
      b.disabled = !d;
      b.toggleAttribute("data-disabled", !d);
    });
    $("#dirty", f).classList.toggle("hidden", !d);
  }

  function openDialog() { var t = $("#confirm-trigger"); if (t) t.click(); }
  // Runs fn now, or after Discard when the panel has unsaved changes.
  G.guard = function (fn) {
    if (isDirty()) { pending = fn; openDialog(); } else fn();
  };
  document.addEventListener("click", function (e) {
    if (e.target.closest("#confirm-discard")) {
      var fn = pending; pending = null;
      forced = false; initial = null;
      if (fn) fn();
    } else if (e.target.closest("#confirm-cancel")) {
      pending = null;
    }
  });

  // ------------------------------------------------------------ panel

  function esc(s) { var d = document.createElement("div"); d.textContent = s; return d.innerHTML; }

  // Called by graph.js whenever the canvas selection changes.
  G.onSelect = function (n) {
    selected = n;
    initial = null; forced = false;
    showSelected();
    var panel = $("#panel");
    if (!n) {
      panel.innerHTML = '<div id="panel-empty" class="p-4 text-sm text-muted-foreground">Select a node.</div>';
      return;
    }
    panel.innerHTML = '<div class="p-4"><div class="text-sm font-semibold">' + esc(n.kind) + " · " + n.id +
      '</div><div class="mt-2 text-sm text-muted-foreground" id="panel-loading">Loading…</div></div>';
    G.loadPanel(n.id);
  };
  G.loadPanel = function (id) {
    return htmx.ajax("GET", "/panel/" + id, { target: "#panel", swap: "innerHTML" });
  };
  G.selectedId = function () { return selected ? selected.id : 0; };
  // The id of the node whose details are on the panel, or 0.
  G.shownId = function () { var f = form(); return f ? Number(f.dataset.id) : 0; };

  // A reply for a node that is no longer selected is dropped (B may be
  // selected while A's Detail is still in flight). A save reply still updates
  // the canvas.
  document.body.addEventListener("htmx:beforeSwap", function (e) {
    var xhr = e.detail.xhr;
    var id = Number(xhr.getResponseHeader("X-Node-Id") || 0);
    var t = xhr.getResponseHeader("X-Node-Title");
    if (t !== null) {
      G.updateNode(id, decodeURIComponent(t), xhr.getResponseHeader("X-Node-Status"));
      showSelected();
    }
    if (!id || id !== G.selectedId()) e.detail.shouldSwap = false;
  });
  document.body.addEventListener("htmx:afterSwap", function (e) {
    var f = form();
    if (!f || e.detail.target.id !== "panel") return;
    G.swaps++;
    showFetch(Number(f.dataset.ms));
    forced = f.dataset.dirty === "true";
    initial = snapshot(f);
    refreshDirty();
  });

  ["input", "change"].forEach(function (t) {
    document.addEventListener(t, function (e) {
      var f = form();
      if (!f || !f.contains(e.target)) return;
      // A float param: the slider and the text field show the same value.
      var row = e.target.closest("[data-float]");
      if (row) {
        var slider = $('input[type="range"]', row), text = $('input:not([type="range"])', row);
        if (e.target === slider) text.value = slider.value;
        else if (text.value.trim() !== "" && !isNaN(Number(text.value))) slider.value = text.value;
      }
      refreshDirty();
    });
  });

  // Save posts the form through htmx (the reply is the re-rendered panel).
  var saving = false;
  document.addEventListener("submit", function (e) {
    var f = e.target;
    if (f.id !== "props") return;
    e.preventDefault();
    if (saving || !isDirty()) return;
    saving = true;
    htmx.ajax("POST", "/panel/" + f.dataset.id, { source: f, target: "#panel", swap: "innerHTML" })
      .finally(function () { saving = false; });
  });

  document.addEventListener("click", function (e) {
    if (e.target.closest("#revert")) {
      e.preventDefault();
      var id = G.shownId();
      G.guard(function () { G.loadPanel(id); });
    }
  });

  // ------------------------------------------------------------ toolbar

  document.addEventListener("toggle-change", function (e) {
    if (!e.target.closest("#size")) return;
    e.preventDefault();
    var size = e.detail.value;
    if (!e.detail.pressed || size === document.body.dataset.size) return;
    G.guard(function () { setSize(size); });
  });
  function setSize(size) {
    document.body.dataset.size = size;
    document.querySelectorAll("#size [data-slot=toggle-group-item]").forEach(function (b) {
      var on = b.getAttribute("data-templ-value") === size;
      b.toggleAttribute("data-pressed", on);
      b.setAttribute("aria-pressed", on ? "true" : "false");
    });
    return G.load(size);
  }
  G.setSize = setSize;

  $("#fit").addEventListener("click", function () { G.fit(); });

  $("#find").addEventListener("keydown", function (e) {
    if (e.key !== "Enter") return;
    e.preventDefault();
    G.find(e.target.value);
  });

  $("#theme").addEventListener("change", function (e) {
    document.documentElement.dataset.theme = e.target.value;
    window.__applyTheme();
    post("/prefs", { theme: e.target.value });
  });
  function syncTheme() { if (G.setTheme) G.setTheme(document.documentElement.classList.contains("dark")); }
  document.addEventListener("gguix-theme", syncTheme);

  document.addEventListener("keydown", function (e) {
    var t = e.target;
    if (t && (t.closest("input, textarea, select, [role=alertdialog], dialog"))) return;
    if ($("[data-slot=alert-dialog-content][data-open], dialog[open]")) return;
    if (e.key === "Escape") { G.clearSelection(); }
    else if ((e.key === "f" || e.key === "F") && !e.metaKey && !e.ctrlKey && !e.altKey) { e.preventDefault(); G.fit(); }
  });

  // Desktop: remember the window size.
  if (desktop) {
    var rt = 0;
    window.addEventListener("resize", function () {
      clearTimeout(rt);
      rt = setTimeout(function () { post("/prefs", { w: window.outerWidth || window.innerWidth, h: window.outerHeight || window.innerHeight }); }, 400);
    });
  }

  // ------------------------------------------------------------ launch

  syncTheme();
  G.ready = G.load(document.body.dataset.size);
  // ?select=<id> selects a node after launch (used for screenshots).
  var qs = new URLSearchParams(location.search);
  var pre = Number(qs.get("select") || 0), zoom = Number(qs.get("zoom") || 0);
  if (pre) G.ready.then(function () { G.select(pre, zoom ? { noGuard: true, center: true, scale: zoom } : { noGuard: true }); });
})();
