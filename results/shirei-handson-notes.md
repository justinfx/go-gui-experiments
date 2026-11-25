# Shirei: author hands-on notes (macOS)

## Check 1: table
- Scrolling very impressive: smooth all the time (slow, fast, scrollbar drag).
- Sorting smooth; search smooth.
- Stars look smaller than in the other apps.
- No scrollbars, vertical or horizontal: annoying. Right-hand columns are cut off with no way to reach them.

## Check 2: cards
- Looks great; scrolling fast.
- Bug: switching back to Table after selecting a card around row 200,000 lags a few seconds with placeholders, then shows row 1. The selection holds, but the table does not scroll to the selected row.

## Check 3: form (partial)
- Big bug: with the form panel narrow (so the table gets more room), clicking in a field makes the panel realign and cut off the form. Dragging the divider to widen it keeps it cut off until it is wide enough; then it holds in place when shrunk again.
- Light theme works but looks ugly: hot white buttons on a bluish background.

## Export
- Export CSV shows the progress bar, but its width pops at the start, probably when the percentage goes from one digit to two.
- Everything else works (form save, validation, revert, discard prompt; menus and shortcuts, Copy Row, Import Notes, Reveal, Host dialog, restore).

## Recheck after fix pass 1
- Fixed and fast: scrollbars (vertical, horizontal strip), stars, cards to table jump, export progress, light theme.
- Still a form bug: every time the panel is widened, the text inputs grow horizontally and never shrink back when it is narrowed.

## Recheck after fix pass 2
- Form inputs now shrink back with the panel: fixed.

## Style score (author, after fix pass 2)
- 3.5, "or almost 4".

## Blind style (pass 6, results/judge-addenda6)
- Shirei 3.5, tied with NSGo and Wails, below MyGo native UI (4.5), Gophics and MyGo webview (4).

## Code reading (author)
- "Ah I hate it. I don't like the globals. I'm used to operating on widget methods that have clear context. I had the mixture of defining a widget while checking it's use at that moment (button clicks). I'm the type of gui developer that would lay out the whole custom widget first and then do the wire ups lower down or in another method. I hate the idea of magic global state."
