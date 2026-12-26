# App shell

The header, tab bar, footer, themes, help overlay, and quitting work the same from every tab.

## Sub-features

- `shell-tabs` switches tabs by number or by cycling.
- `shell-theme` cycles four color themes.
- `shell-help` shows and hides the key list.
- `shell-quit` exits cleanly.
- `shell-relaunch` restores saved scenarios.

## How to get to it (user POV)

- `1`-`8`, `Tab`, `Shift+Tab`, `Ctrl+T`, `?`, and `q` or `Ctrl+C`.

## Driving it with fv

Preconditions: baseline.

- **Cycle tabs.** `$FV keys $RUN Tab`, `$FV wait $RUN "◇ asset"`, `$FV keys $RUN BTab BTab`, `$FV wait $RUN "# FAIR risk report"`. Going back from the first tab wraps to Export.
- **Theme.** `$FV shot $RUN shell-mocha`, `$FV keys $RUN C-t`, `$FV wait $RUN "Frappé"`, `$FV shot $RUN shell-frappe`. The `.ansi` files differ in color. `$FV keys $RUN C-t C-t`, `$FV wait $RUN "Latte"`, `$FV keys $RUN C-t`, `$FV wait $RUN "Mocha"`.
- **Help.** `$FV keys $RUN ?`, `$FV wait $RUN "keybindings"`, `$FV shot $RUN shell-help`, `$FV keys $RUN q`, `$FV gone $RUN "keybindings"`. Here `q` closes help and does not quit.
- **Typing is not a shortcut.** `$FV keys $RUN 1 n`, `$FV type $RUN "q3"`, `$FV wait $RUN "name ▸ q3"`, `$FV keys $RUN Escape`, `$FV gone $RUN "New scenario name"`.
- **Quit.** `$FV keys $RUN q`, `$FV exited $RUN`. It prints `exit status 0`.
- **Relaunch.** `$FV stop $RUN`, `$FV start $RUN`, `$FV wait $RUN "● Insider data exfiltration"`.

## Gotchas

- The theme is not saved. Every launch starts in Mocha.
- `Ctrl+C` does not quit while a text field or the help overlay is open. Press Escape first.
- At 110 columns the tab bar and footer fit. At 80 both are cut off, which is existing behavior and not a regression.
