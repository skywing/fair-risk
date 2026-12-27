---
name: verify-fairtui
description: Drive the real FAIR TUI (fairtui-go, Bubble Tea terminal app) in an isolated tmux session to prove a change works for a user. Use after changing any package in fairtui-go/, or when asked to run, screenshot, or verify fairtui behavior. Covers what go test does not - rendering, key handling, and autosave.
---

# Verify FAIR TUI

`scripts/fv` builds the current source, runs it in a private tmux server with a throwaway `HOME`, sends real keystrokes, and saves screens as evidence. It needs `tmux` and Go.

**Never run the app or `fv`-style experiments with the real `HOME`.** Launching the app writes to `~/.fairtui` (it seeds, simulates, then saves), which is the user's own data: scenarios, lookup values, settings and saved briefs. `fv` sandboxes this for you.

Run from the repo root. Shell variables may not survive between tool calls, so set these in each one:

```bash
FV=.claude/skills/verify-fairtui/scripts/fv; RUN=my-change
```

Each run name has its own tmux server, binary, and store, so runs with different names can go in parallel. Use a fresh name for each proof.

## Launch

```bash
$FV start $RUN
```

It prints `ready:` once the footer shows `ALE=` and the register shows `saved ·`, meaning the initial simulation finished and was persisted. An empty store is seeded with one scenario, `insider-exfil-2026`. The terminal is 160x60; set `FV_COLS` / `FV_ROWS` on `start` to test other sizes.

`$FV stop $RUN` then `$FV start $RUN` rebuilds and relaunches with the same store. Do this after every source edit and to prove persistence.

## Doctor

```bash
$FV doctor $RUN
```

Read-only; exits non-zero on any `FAIL`. Checks that the app is alive, is our sandboxed binary, is newer than the source, and is drawn. Run it first when anything looks off. The "UI header" check also fails while the help overlay is open.

## Drive

```bash
$FV keys $RUN 3 Down Enter C-u     # tmux key names, sent one at a time
$FV type $RUN "60%"                # literal text
$FV wait $RUN "tornado"            # block until text is on screen; use instead of sleep
$FV screen $RUN                    # look at the screen
$FV help                           # all commands
```

- Read [features/README.md](features/README.md), then the file for the feature you changed, for exact recipes.
- Editors open pre-filled: send `C-u` before typing a replacement value.
- `wait` matches text already on screen, so wait for something that only the new state shows.
- Keys sent while a text field is open are typed into it, including `q` and digits.

## Evidence

```bash
$FV shot $RUN 01-before            # 01-before.txt (plain) and 01-before.ansi (colour)
$FV waitstore $RUN insider-exfil-2026 '"mode": 0.6'
$FV waitfile $RUN home/.fairtui/settings.yaml 'risk_limit: 500000'   # any other file of the run
$FV snapstore $RUN store-after     # copy of the scenario JSON files
```

A run's folder is `/tmp/fairtui-verify/<run>/`, or under `FV_ROOT` if set. Its `home/.fairtui/` is the app's data. Evidence goes to its `evidence/`, with every key and check in `actions.log`. A proof needs:

- Real keystrokes through `fv`. Never edit the store files to reach a state you claim the UI can reach.
- A shot before and after the action, not only the final screen.
- For anything that saves: the JSON on disk as well as the screen. Saves are asynchronous, so use `waitstore`.
- For persistence claims: `stop`, `start`, then look again.
- No exact simulation numbers. The engine is unseeded, so compare structure, iteration count, or agreement between the screen and the JSON.
- For a copy: `evidence/clipboard.txt`. On macOS `fv` puts a stand-in `pbcopy` on the app's PATH. It has none for Linux, where copying would reach the real clipboard.
- `.ansi` captures for colour, theme, or selection-highlight changes; `.txt` drops them.

## Cleanup

```bash
$FV cleanup $RUN
```

Ends this run's tmux server and deletes its binary and store. Evidence stays. Do this after failed runs too. Never `pkill fairtui`: the user may have their own copy open.
