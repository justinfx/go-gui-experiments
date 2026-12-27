# Wails FluidUI

> An addendum to [One Go App, Served Five Ways](https://justinfx.com/2026/11/10/go-gui-five-ways/).
> Same spec, same shared core, same harness. Other addenda: [index](README.md).

**Stack** [Wails](https://github.com/wailsapp/wails) v3.2.0 with its FluidUI experiment, plus a [startup patch](../results/wails-fluid-startup.patch) ·
**Compared with** Fyne, Cogent, MyGo native UI (v0.9.0), Wails (webview, v3.1.0) · **Measured** 2026-12-24, same machine as the article; comparators measured 2026-11-09 (MyGo 2026-11-14) and spot-checked on 2026-12-24

Wails 3.2.0 added FluidUI, an experimental way to draw a window's UI in Go
with no HTML, JavaScript or webview. It has no browser target. The question
here is whether Wails can be the one choice for any Go UI: a shared web
frontend when an app needs desktop and web, and FluidUI when it needs only
the desktop. For that second case, is it as good as Fyne or Cogent, and how close
does it get to [MyGo native UI](mygo.md), one of the strongest desktop options tested so far?

## At a glance

> **Verdict:** on macOS, yes against Fyne and Cogent. FluidUI matched or beat
> them on most of what was measured, looks better by default, and has native
> menus, file dialogs and notifications. It is not the best desktop option
> tested, though: MyGo native UI beat or tied it on every row below, and builds
> for the browser from the same code. The other reservations are its age (first
> released the day before this test, and its API may change) and Linux.
>
> **Update, 2026-12-27:** a Wails nightly includes the startup fix and a round of
> performance work, and is now about as fast as MyGo. See
> [Nightly update](#nightly-update-2026-12-27). Everything else on this page is about 3.2.0.
>
> **Stronger than Fyne and Cogent at:** time to ready (394 ms, with a startup
> patch); peak memory (282 MB, against 513 MB for Cogent and 1,412 MB for
> Fyne); default look (4 of 5 in the blind style pass, 5 from the author);
> idle CPU; custom-cell code (202 lines, against 581 and 550). Scrolling was
> smoother than Fyne's and level with Cogent's.
>
> **Weaker than MyGo native UI at:** time to ready, switching views, loading rows,
> peak memory, build time, idle CPU, amount of code, and browser support. Jumps and
> scrolling were level.
>
> **Weaker at:** no browser target, so a later web version needs a second
> frontend; no stock table for large outside data; more loading rows than
> Fyne or Cogent in the scroll test. On Linux, the author's main work platform, it
> refuses software rendering unless told to allow it (as in a VM with no GPU),
> the default build needs WebKitGTK although it shows no web content, and on
> X11 typing is lost after the menu bar is used until the window is clicked.
>
> | | |
> |---|---|
> | **A lot of data?** | Yes: smooth to row 1,000,000, with loading rows on fast scrolls. |
> | **Need cgo?** | No, with a build tag. The default macOS and Linux builds use it. |
> | **Web, native, or both?** | Desktop only, self-drawn, with native menus, dialogs and notifications. |

The rest of this page is the evidence for the box above.

## What it is

FluidUI is a widget toolkit inside Wails v3. The UI is a tree of Go objects
built once and bound to properties, as in Fyne, and it is drawn on the GPU. The
window around it is an ordinary Wails window, so menus, dialogs, tray and
notifications are the ones Wails apps already use. One app can have web and
FluidUI windows side by side.

It is opt-in, and its docs say the API may change between releases.

Built from the spec by an agent, like the article's apps. No fixes were needed
after the author's hands-on check. A prediction for every number was written
first ([`results/wails-fluid-prediction.md`](../results/wails-fluid-prediction.md)):
11 of 16 scored calls were right, with 1 near miss.

## Results

Desktop, median of 5 runs unless noted. Cold build and style are from one run each.
Bold marks a lead larger than the run-to-run spread, so single runs have none.
`mygoui` is MyGo in native UI mode.

| | FluidUI | mygoui | fyne | cogent | wails |
|---|---|---|---|---|---|
| Ready (ms) | 394 (patched) | **236** | 572 | 555 | 623 |
| Window on screen (ms) | 455 (patched) | 290 | 656 | 326 | 479 |
| Jump to row 500k (ms) | 71 | 69 | 146 | 113 | 90 |
| Table scroll, max frame gap (ms) | 12 | 13 | 40 | 19 | 91 |
| Scroll steps showing loading rows (of 200) | 40 | 23 | **0** | 24 | 64 |
| Switch to cards (ms) | 126 | **51** | 104 | 112 | 194 |
| Sort (ms) | 263 | 241 | 254 | 262 | 280 |
| Peak memory (MB) | 282 | **219** | 1,412 | 513 | 824 |
| Idle CPU (% of one core, median of 3) | 0.4 | 0.2 | 1.6 | 3.9 | 0.8 |
| Cold build (s) | 21.7 | 13.7 | 19.1 | 23.5 | 39.2 |
| Style, blind (1 to 5, one pass) | 4 | 5 | 2.5 | 1.5 | 3.5 |

"Ready" is reported by each app when its first rows are ready. FluidUI's check
waits until rows are painted; MyGo's, Fyne's and Cogent's check the loaded data. So
"window on screen" was also timed from outside, the same way for every app, from
process start until macOS lists a visible window. Cogent's window appears
well before its data is ready.

**Spot-check.** Three more runs of each app on the same day gave FluidUI 78 to 93 ms
for the jump and 14 to 22 ms for the scroll gap, and Cogent 59 to 80 ms and 18
to 20 ms. Treat FluidUI and Cogent as tied on both. Fyne stayed behind on both (106 to 111 ms, 33
to 44 ms). FluidUI's ready time was 425 to 450 ms, still ahead of Fyne, Cogent and Wails.
MyGo was run in turn with FluidUI, three times each: ready 241 to 325 ms against 381 to
405 ms, cards 57 to 59 against 126 to 128 ms, loading rows 23 to 25 steps against 40 to 46.
The two tied on the jump (60 to 99 against 74 to 91 ms) and the scroll gap (13 to 17 ms for both).

**Idle CPU** is CPU time over 30 s with no input, and for Wails it includes
WebKit's helper processes. FluidUI ranged from 0.4 to 0.9% and Wails from 0.3 to
0.9%, so they tie. Both were lower than Fyne (1.3 to 1.6%) and Cogent (3.6 to 5.9%).
MyGo was the lowest, at 0.2% in all three runs.

**The startup patch.** Stock 3.2.0 takes about 950 ms to be ready when the
program is started from a shell, which is how the harness starts every app.
FluidUI holds its window back for up to 500 ms, waiting for macOS to make the
app active, and macOS did not do that until there was a window. Opened as an
app bundle, stock 3.2.0 started without that delay, except the first time a new
bundle was opened (about 700 ms in a small test app, which the patch did not
change). Because its impact is narrow, the numbers above use a
[small patch](../results/wails-fluid-startup.patch) that shows the window
transparent first, so the wait ends quickly. It is reported to Wails, with the
patch, as [wailsapp/wails#6790](https://github.com/wailsapp/wails/issues/6790), and has
since been fixed (see the nightly update below).

The style row is from the seventh blind pass (sixteen apps), where only MyGo
native UI (5) placed above FluidUI, and NSGo tied it. All scores in the row are
from that pass. Single-pass scores vary by up to about a point, so they can
differ from other pages, and the gap between MyGo and FluidUI is within that.

How much code the desktop app took (lines, tests excluded). Code used only by
the other apps' browser builds is left out:

| | FluidUI | mygoui | fyne | cogent | wails |
|---|---|---|---|---|---|
| Desktop app | 2,294 | **1,635** | 2,651 | 2,819 | 4,115 |
| Of that, custom cells (stock bar, status, stars) | 202 | 128 | 581 | 550 | **100** |

**Hands-on (macOS).** The author reported no problems on the checklist, and wrote:
"Very snappy - better default look out of the box than fyne. Everything is
responsive and pleasing." On style, 5 of 5: "purple accents are nice. good
spacing and margins. all painted elements look clean. flawless scrolling and
switching."

Two small flaws remain: the horizontal scrollbar covers part of the last
visible row, and the "Unsaved changes" text sits under the form buttons.

## Nightly update (2026-12-27)

The startup fix reported from this test was merged into Wails, along with a large
set of FluidUI performance changes ([wailsapp/wails#6810](https://github.com/wailsapp/wails/pull/6810)).
The same app was built on `v3.3.0-nightly.20261226` with no code changes and no patch, and
all 12 tests passed. macOS, median of five rounds, with the three apps taking turns:

| | FluidUI 3.2.0 (patched) | FluidUI nightly | mygoui |
|---|---|---|---|
| Ready (ms) | 425 | 356 | **273** |
| Jump to row 500k (ms) | 83 | 68 | 63 |
| Table scroll, max frame gap (ms) | 12 | **8** | 12 |
| Table scroll steps showing loading rows (of 200) | 45 | 25 | 25 |
| Cards scroll steps showing loading rows (of 200) | 9 | 0 | 0 |
| Switch to cards (ms) | 127 | 102 | **58** |
| Sort (ms) | 263 | 254 | 253 |
| Peak memory (MB) | 284 | **207** | 222 |

**The big change is from 3.2.0 to the nightly.** Started from a terminal, 3.2.0 as released
took about 950 ms to be ready (the patched column leaves that delay out), and the nightly
takes about 360 ms. It also shows fewer loading rows while scrolling and uses less memory.

**FluidUI and MyGo native UI are now about the same speed.** MyGo still starts and switches
views slightly faster, by less than 100 ms, which is hard to notice.

The nightly's first launch was slower (875 ms), and idle CPU showed no clear change.

Linux was not retested. The pull request says that typing is still lost after the View menu
is dismissed, and that builds without cgo no longer load WebKitGTK until a webview is
needed. A nightly can still change, so the tables above stay on 3.2.0
([raw data](../results/wails-fluid/nightly-20261226.json)).

## The three questions

**A lot of data?** Yes, with some work. The stock tables hold every row in
memory, so the agent built the table on the virtual list, which asks only for
the rows on screen. The header, click to sort, column resize, sideways scrolling and
row keys are app code. It scrolled more smoothly than Fyne and the Wails webview, and level
with Cogent and MyGo. In the scroll test, which moves 25 rows every 16 ms, loading rows
showed in 40 of 200 steps, against 23 for MyGo, 24 for Cogent and none for Fyne.

**Need cgo?** No. `CGO_ENABLED=0` with `-tags purego` builds and runs on macOS
and Linux, at about the same size (32 MB). Without cgo, Windows and Linux
builds were made from the Mac with no extra tools, but neither was run. The
default Linux cross build failed, because it needs a Docker image that could
not be pulled.

**Web, native, or both?** Desktop only. The widgets are drawn by FluidUI, but
the menu bar, file dialogs, message dialogs and notifications are the
system's. Fyne draws its own file dialogs, and Cogent has no native menu bar,
file dialogs or notifications.

## Linux

Checked in the article's container (X11 and sway, no GPU). With
`WAILS_FLUIDUI_SOFTWARE=1` set it ran on both, and native GTK 4 menus and
dialogs, notifications, clipboard and live dark mode worked. The app's 12 tests
also passed there; they do not open a window.

- It refuses software rendering by default. This is about the graphics driver,
  not how powerful the GPU is: it reads the OpenGL renderer's name at startup
  and stops if it is a software one such as Mesa's llvmpipe. Going by its
  source, any hardware driver with OpenGL 3 support should pass, integrated
  graphics included. Its docs name a virtual machine with no GPU as the case to
  expect, and the test container was in the same position. Remote desktop sessions that fall back to
  llvmpipe would be refused as well, though none was tested.
- When it refuses, it prints the reason and exits. Its docs say that when
  started from a file manager it instead offers a "Use software rendering"
  button and remembers the choice (not tested here). Setting
  `WAILS_FLUIDUI_SOFTWARE=1` allows it for one run.
- The default build does not start without WebKitGTK 6.0. The build without
  cgo ran with WebKitGTK removed; it needs GTK 4.
- On X11, after the menu bar is used, typing goes nowhere until the window is
  clicked. No fix was found. This was not tested on Wayland.
- Radio items in menus lose their shortcuts (worked around in the app). The bug
  is in Wails' GTK 4 menu code, so it is probably not specific to FluidUI.

In the same container, MyGo native UI fell back to CPU drawing by itself and needed GTK 3
but not WebKitGTK.

Not tested: a real GPU on Linux, GNOME or KDE, fractional scaling and input
methods. Windows was built but never run.

## Can Wails be the one choice?

**Desktop and web:** use Wails with a web frontend, as in the article. FluidUI
does not help there.

**Desktop only:** on macOS, FluidUI is as good a choice as Fyne or Cogent on
these results: clearly ahead on memory, looks and ready time, level or close on
most other timings, and behind on loading rows. Fyne and Cogent have been around
longer, and both can add a browser build from the same UI code.

**Against MyGo native UI,** the 3.2.0 numbers favor MyGo: faster to start and to switch
views, less memory, less code, and one UI for desktop and browser. MyGo is also
young (v0.9.0 when tested, with no stated stability policy). What Wails has that MyGo does not is a
web frontend that can be served to a browser, next to FluidUI, in one library.

**What the two halves share** is Go: services, menus, dialogs and packaging,
but no UI code. Moving an app from one to the other means writing the UI again,
so it pays to know early whether a web version will be needed.

**On Linux,** the software rendering rule and the lost typing are worth checking
against your own setup first.

---

Code: [`apps/wails-fluid/`](../apps/wails-fluid/) · Full results: [`results/wails-fluid/`](../results/wails-fluid/) ·
Method: `results/HARNESS_CHANGES.md` (E11), style pass `results/judge-addenda7/`
