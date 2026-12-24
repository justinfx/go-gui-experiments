# Issue for wailsapp/wails

Filed 2026-12-24: https://github.com/wailsapp/wails/issues/6790

Title: FluidUI: window opens 500 ms late on macOS when started from a terminal

---

### Wails version family

v3

### Exact Wails version

v3.2.0

### Operating System

macOS

### Description

A FluidUI window shows up about 500 ms late on macOS when the binary is started from a terminal.

`showWhenActive` in `v3/pkg/application/native_content_darwin.go` holds the first window back until the application is active, for up to `activationWait` (500 ms). But when the app is started from a shell, macOS doesn't seem to activate it until it has a window on screen, so it waits out the full 500 ms. And the window still sometimes appears inactive first, which is what the wait is there to prevent.

### To Reproduce

1. Build this with v3.2.0:

```go
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	app := application.New(application.Options{Name: "hello"})
	var built time.Time
	w := app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "hello", Width: 420, Height: 220,
		Content: window.Content(func() fluidui.Element {
			built = time.Now()
			return fluidui.Text("Hello")
		}),
	})
	go func() {
		for !w.IsVisible() {
			time.Sleep(5 * time.Millisecond)
		}
		fmt.Println("content built to window visible:", time.Since(built).Round(time.Millisecond))
		time.Sleep(time.Second)
		app.Quit()
	}()
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

2. Run the binary from a terminal. It prints about 700 ms.
3. Put the same binary in an app bundle and `open` it twice. The second time it prints about 150 ms.

### Expected behaviour

The window should show up about as quickly from a terminal as it does when the bundle is opened.

### Screenshots

_No response_

### Attempted Fixes

This patch against v3.2.0 orders the window in with an alpha of 0, waits for the application to become active the same way as now, and then restores the alpha. The app has a window, so macOS activates it, and you only see the window once it is active.

```diff
diff --git a/v3/pkg/application/native_content_darwin.go b/v3/pkg/application/native_content_darwin.go
index accd734b..611375bb 100644
--- a/v3/pkg/application/native_content_darwin.go
+++ b/v3/pkg/application/native_content_darwin.go
@@ -29,13 +29,18 @@ func (w *macosWebviewWindow) setContentSize(width, height int) {
 	objc.Send[struct{}](window, objc.RegisterName("setContentSize:"), nativeContentSize{float64(width), float64(height)})
 }
 
-// activationWait is how long a first window waits for the application to become active.
+// activationWait is how long a first window stays transparent, waiting for the
+// application to become active.
 const activationWait = 500 * time.Millisecond
 
 // showWhenActive orders a window in once the application is frontmost. A window of
 // native content is ready long before a web page has loaded, so it can arrive while the
 // application is still starting. It would then appear inactive, and change as it takes
 // the keyboard: a different shadow and title bar, a moment after it opened.
+//
+// Waiting without a window does not work for an application started from a shell, as
+// macOS may not activate it until it has one. So the window is ordered in transparent,
+// and revealed once the application is active.
 func (w *macosWebviewWindow) showWhenActive() {
 	show := func() {
 		// It may have gone, or been hidden, in the meantime.
@@ -48,12 +53,29 @@ func (w *macosWebviewWindow) showWhenActive() {
 		return
 	}
 	go func() {
+		var alpha float64
+		if !InvokeSyncWithResult(func() bool {
+			if w.parent.isDestroyed() || w.parent.options.Hidden {
+				return false
+			}
+			window := objc.ID(uintptr(w.parent.NativeWindow()))
+			alpha = objc.Send[float64](window, objc.RegisterName("alphaValue"))
+			objc.Send[struct{}](window, objc.RegisterName("setAlphaValue:"), 0.0)
+			show()
+			return true
+		}) {
+			return
+		}
 		for start := time.Now(); time.Since(start) < activationWait; time.Sleep(5 * time.Millisecond) {
 			if InvokeSyncWithResult(applicationActive) {
 				break
 			}
 		}
-		show()
+		InvokeSync(func() {
+			if !w.parent.isDestroyed() {
+				objc.Send[struct{}](objc.ID(uintptr(w.parent.NativeWindow())), objc.RegisterName("setAlphaValue:"), alpha)
+			}
+		})
 	}()
 }
```

Time from the content being built until the window can be seen (visible, with an alpha above 0), 5 launches each from a terminal:

| | v3.2.0 | Patched |
|---|---|---|
| Time | 614 to 718 ms | 199 to 216 ms |
| First seen while inactive | 3 of 5 | 0 of 5 |

The tests in `pkg/application` and `pkg/fluidui/window` pass with the patch, with and without cgo. I can open a PR if this approach looks ok.

### System Details

```shell
Wails CLI     v3.2.0
Go            go1.27.3
CGO_ENABLED   1
macOS         26.6.2 (25G83)
Architecture  arm64
CPU           Apple M1 Max
Memory        64GB
Xcode cli tools 2416
```

### Additional context

- With the patch, `IsVisible` is true while the window is still transparent, so the example above can't be used to time it. I checked the alpha value for the numbers in the table.
- The first `open` of a newly created bundle also takes about 700 ms, with or without the patch. I haven't looked into why.
- I have only tested this on one machine and macOS version, with a single window.
