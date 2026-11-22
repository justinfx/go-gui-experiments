// Drives the web target in headless Chrome and checks the section 4
// behaviors. Usage: node tests/browser/ui.mjs http://localhost:8090 [shotdir]
import { launch } from "./cdp.mjs";

const base = process.argv[2] || "http://localhost:8090";
const shots = process.argv[3];
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
let pass = 0, fail = 0;
function check(name, ok, info = "") {
  if (ok) pass++; else fail++;
  console.log((ok ? "PASS " : "FAIL ") + name + (info ? "  (" + info + ")" : ""));
}

const b = await launch(base + "/");
const ev = (e) => b.eval(e);
const sb = () => ev("document.getElementById('statusbar').textContent.replace(/\\s+/g,' ').trim()");
const panelText = () => ev("document.getElementById('panel').innerText");
try {
  await b.until("window.GGUIX && GGUIX.ready && document.getElementById('sb-counts').textContent !== '0 nodes · 0 links'", 20000);
  await ev("GGUIX.ready");
  check("title", (await ev("document.title")) === "GGUIX Graph - GoTTH");

  // Size: switch to Small via the toolbar.
  await b.eval("document.getElementById('size-small').click()");
  await b.until("document.getElementById('sb-counts').textContent.startsWith('40 nodes')");
  check("small size loads", (await sb()).startsWith("40 nodes · 48 links"), await sb());
  check("fitted on load", Math.abs((await ev("GGUIX.view().scale")) - 0.3756) < 0.05, await ev("GGUIX.view().scale"));
  check("empty panel", (await panelText()).trim() === "Select a node.");

  // Zoom to 100% around node 1 and click it.
  await ev("GGUIX.select(1, {center:true, scale:1, noGuard:true})");
  await ev("GGUIX.clearSelection()");
  await sleep(50);
  let p = await ev("GGUIX.nodeScreen(1)");
  await b.click(p.x, p.y);
  await b.until("/Loading…/.test(document.getElementById('panel').innerText) || GGUIX.shownId() === 1", 3000);
  const loadingSeen = await ev("/Loading…/.test(document.getElementById('panel').innerText)");
  check("click selects, Loading shown first", loadingSeen && (await ev("GGUIX.selectedNodeId()")) === 1);
  await b.until("GGUIX.shownId() === 1");
  check("details shown", /Title[\s\S]*Status[\s\S]*Upstream[\s\S]*Cook time[\s\S]*Updated[\s\S]*Notes/.test(await panelText()));
  check("status bar selection and fetch", /Read1 · last fetch \d+ ms/.test(await sb()), await sb());
  if (shots) await b.shot(shots + "/ui-selected.png");

  // Late reply ignored: select 2 then quickly 3.
  await ev("GGUIX.select(2, {noGuard:true}); GGUIX.select(3, {noGuard:true})");
  await sleep(300);
  check("late reply ignored", (await ev("GGUIX.shownId()")) === 3 && (await ev("GGUIX.selectedNodeId()")) === 3, "shown " + (await ev("GGUIX.shownId()")));

  // Click empty canvas clears; Esc clears.
  await b.click(5, 5 + 48);
  await sleep(50);
  check("click empty clears", (await ev("GGUIX.selectedNodeId()")) === 0 && (await panelText()).trim() === "Select a node.");
  await ev("GGUIX.select(1, {noGuard:true})");
  await b.until("GGUIX.shownId() === 1");
  await ev("document.getElementById('graph').focus()");
  await b.key("Escape", "Escape", 27);
  await sleep(50);
  check("Esc clears", (await ev("GGUIX.selectedNodeId()")) === 0);

  // Drag a node: it moves, the view does not.
  p = await ev("GGUIX.nodeScreen(1)");
  const v0 = await ev("JSON.stringify(GGUIX.view())");
  await b.drag(p.x, p.y, p.x + 60, p.y + 40);
  await sleep(50);
  const p2 = await ev("GGUIX.nodeScreen(1)");
  check("drag node moves it", Math.abs(p2.gx - p.gx - 60) < 2 && Math.abs(p2.gy - p.gy - 40) < 2 && v0 === (await ev("JSON.stringify(GGUIX.view())")), `${p2.gx - p.gx},${p2.gy - p.gy}`);

  // Drag empty canvas pans.
  await ev("GGUIX.clearSelection()");
  let v = await ev("GGUIX.view()");
  await b.drag(600, 700, 500, 650);
  let v2 = await ev("GGUIX.view()");
  check("drag empty pans", Math.abs(v2.offset[0] - v.offset[0] + 100 / v.scale) < 2 && Math.abs(v2.offset[1] - v.offset[1] + 50 / v.scale) < 2);

  // Wheel pans, Ctrl+wheel zooms about the pointer.
  v = await ev("GGUIX.view()");
  await b.wheel(400, 400, 30, 60);
  await sleep(50);
  v2 = await ev("GGUIX.view()");
  check("wheel pans", v2.scale === v.scale && Math.abs(v2.offset[1] - v.offset[1] + 60 / v.scale) < 1, JSON.stringify([v, v2]));
  const gBefore = await ev("(function(){var r=GGUIX.canvasEl.getBoundingClientRect(),w=GGUIX.view();return [ (400-r.left)/w.scale - w.offset[0], (400-r.top)/w.scale - w.offset[1] ];})()");
  await b.wheel(400, 400, 0, -100, 2); // ctrl
  await sleep(50);
  v2 = await ev("GGUIX.view()");
  const gAfter = await ev("(function(){var r=GGUIX.canvasEl.getBoundingClientRect(),w=GGUIX.view();return [ (400-r.left)/w.scale - w.offset[0], (400-r.top)/w.scale - w.offset[1] ];})()");
  check("ctrl+wheel zooms about pointer", v2.scale > v.scale && Math.abs(gBefore[0] - gAfter[0]) < 0.5 && Math.abs(gBefore[1] - gAfter[1]) < 0.5);
  for (let i = 0; i < 40; i++) await b.wheel(400, 400, 0, -200, 4); // meta
  check("zoom max 400%", Math.abs((await ev("GGUIX.view().scale")) - 4) < 1e-9);
  check("zoom label", (await ev("document.getElementById('zoom-label').textContent")) === "400%");
  for (let i = 0; i < 100; i++) await b.wheel(400, 400, 0, 200, 4);
  check("zoom min 2%", Math.abs((await ev("GGUIX.view().scale")) - 0.02) < 1e-9);

  // F fits.
  await ev("document.activeElement && document.activeElement.blur()");
  await b.key("f", "KeyF", 70);
  await sleep(50);
  check("F fits", Math.abs((await ev("GGUIX.view().scale")) - 0.3756) < 0.05);

  // Find.
  await ev("document.getElementById('find').focus()");
  await b.type("keyer3");
  await b.key("Enter", "Enter", 13);
  await b.until("GGUIX.shownId() > 0");
  const sel = await ev("GGUIX.selectedNodeId()");
  const title = await ev("GGUIX.nodeTitle(" + sel + ")");
  p = await ev("GGUIX.nodeScreen(" + sel + ")");
  const r = await ev("JSON.stringify(GGUIX.canvasEl.getBoundingClientRect())").then(JSON.parse);
  check("find selects and centers", /^Keyer3/.test(title) && Math.abs(p.x - (r.left + r.width / 2)) < 2, title);

  // Dirty, Discard dialog, Cancel keeps edits.
  await ev("document.getElementById('graph').focus()");
  await ev("(function(){var t=document.getElementById('f-title');t.value='Keyer3 edited';t.dispatchEvent(new Event('input',{bubbles:true}));})()");
  check("dirty shows Unsaved changes", (await ev("!document.getElementById('dirty').classList.contains('hidden') && !document.getElementById('save').disabled")));
  await ev("GGUIX.select(1)");
  await sleep(200);
  const dlg = await ev("document.body.innerText.includes('Discard unsaved changes?')");
  check("select while dirty asks", dlg);
  await ev("document.getElementById('confirm-cancel').click()");
  await sleep(200);
  check("Cancel keeps selection and edits", (await ev("GGUIX.selectedNodeId()")) === sel && (await ev("document.getElementById('f-title').value")) === "Keyer3 edited");
  if (shots) await b.shot(shots + "/ui-dirty.png");

  // Validation error: empty title.
  await ev("(function(){var t=document.getElementById('f-title');t.value='';t.dispatchEvent(new Event('input',{bubbles:true}));})()");
  await ev("document.getElementById('save').click()");
  await b.until("document.querySelector('[data-slot=field-error]')");
  const err = await ev("document.querySelector('[data-slot=field-error]').textContent");
  check("validation error shown, stays dirty", !!err && (await ev("!document.getElementById('save').disabled")), err);
  if (shots) await b.shot(shots + "/ui-error.png");

  // Save.
  await ev("(function(){var t=document.getElementById('f-title');t.value='Keyer3 saved';t.dispatchEvent(new Event('input',{bubbles:true}));})()");
  await ev("document.getElementById('save').click()");
  await b.until("GGUIX.nodeTitle(" + sel + ") === 'Keyer3 saved'");
  await b.until("document.getElementById('save').disabled");
  check("save updates canvas and panel", (await ev("document.getElementById('f-title').value")) === "Keyer3 saved" && (await sb()).includes("Keyer3 saved"));

  // Status change updates the dot (node status on canvas).
  await ev("(function(){var s=document.getElementById('f-status');s.value='error';s.dispatchEvent(new Event('change',{bubbles:true}));})()");
  await ev("document.getElementById('save').click()");
  await b.until("document.getElementById('save').disabled && document.getElementById('props').dataset.status === 'error'");
  check("status saved", true);

  // Float param: slider and text stay in sync.
  await ev("GGUIX.select(4, {noGuard:true})");
  await b.until("GGUIX.shownId() === 4");
  const fl = await ev("(function(){var r=document.querySelector('[data-float]');if(!r)return null;var s=r.querySelector('input[type=range]');s.value=s.min;s.dispatchEvent(new Event('input',{bubbles:true}));return r.querySelector('input:not([type=range])').value===s.value;})()");
  check("float slider syncs text", fl === true || fl === null, String(fl));

  // Revert asks, Discard restores.
  await ev("(function(){var t=document.getElementById('f-title');t.value='to revert';t.dispatchEvent(new Event('input',{bubbles:true}));})()");
  await ev("document.getElementById('revert').click()");
  await sleep(150);
  await ev("document.getElementById('confirm-discard').click()");
  await b.until("GGUIX.shownId() === 4 && document.getElementById('save').disabled && document.getElementById('f-title').value !== 'to revert'");
  check("revert discards", true);

  // Theme switch to dark redraws with the dark palette.
  await ev("(function(){var s=document.getElementById('theme');s.value='dark';s.dispatchEvent(new Event('change',{bubbles:true}));})()");
  check("theme dark", await ev("document.documentElement.classList.contains('dark')"));
  await ev("(function(){var s=document.getElementById('theme');s.value='light';s.dispatchEvent(new Event('change',{bubbles:true}));})()");
  check("theme light", !(await ev("document.documentElement.classList.contains('dark')")));

  // Large graph.
  await ev("document.getElementById('size-large').click()");
  await b.until("document.getElementById('sb-counts').textContent.startsWith('5,000 nodes')", 20000);
  check("large loads, selection cleared", (await ev("GGUIX.selectedNodeId()")) === 0 && (await sb()).includes("nothing selected"), await sb());
  check("large culls at 100%", await ev("(function(){GGUIX.select(102500,{center:true,scale:1,noGuard:true});return true;})()") && (await ev("GGUIX.nextDraw().then(()=>GGUIX.visibleNodes())")) < 100, String(await ev("GGUIX.visibleNodes()")));
} catch (e) {
  check("scenario", false, e.message);
}
const errs = b.logs.filter((l) => l.startsWith("EXCEPTION"));
check("no page exceptions", errs.length === 0, errs.join(" | "));
console.log(`UI passed=${pass} failed=${fail}`);
await b.close();
process.exit(fail ? 1 : 0);
