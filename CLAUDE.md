# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

FAIR TUI is a Bubble Tea terminal app for FAIR (Factor Analysis of Information Risk) cyber-risk quantification: define a scenario, enter PERT estimates, run a Monte Carlo simulation, read the results as Unicode charts.

## Commands

The Go module (named `fairtui`) lives in `fairtui-go/`, not the repo root. Run everything from there:

```bash
cd fairtui-go
make run            # go run . (needs a real TTY)
make build          # → ./fairtui
make test           # go test ./...
go test ./ui -run TestParseNum -v     # single test
go vet ./...
go test -race ./...  # before committing
```

- `build.sh` builds a stripped static binary. `run.command` rebuilds, then starts the app.
- Testing is local only. Do not add GitHub workflows or other hosted CI. Before committing, run `gofmt -l .` (it must print nothing), `go vet ./...` and `go test -race ./...`.

## Architecture

Packages depend in one direction: `data` ← `engine` ← `store`, `charts`, `content` ← `ui` ← `main`. `reference-data` (package `refdata`) is used by `store` and `ui`.

- `data`: shared types, default scenario/inputs, themes. `engine`: sampling, Monte Carlo, Spearman sensitivity, and money formatting. Both are stdlib-only and usable headless; keep them that way.
- `store`: one JSON file per scenario in `~/.fairtui/scenarios/`, and the user's own lookup values in `~/.fairtui/reference-data/` (`store/lists.go`), one YAML file per list. `store/briefs.go` has `~/.fairtui/settings.yaml` (the risk limit for every scenario) and the briefs saved in `~/.fairtui/briefings/`.
- `charts` (uses Lip Gloss) and `content` (briefings, export text) return strings.
- `content/roles`: the wording of the role briefs, one YAML file per role, in file name order. Values are `text/template` texts over the `facts` struct in `content/briefs.go`; shared wording is in `common.tmpl`. To add a role, add a file and its ID in `TestRoles`. A bad template stops the app at launch.
- `reference-data`: lookup lists, one YAML file each, embedded in the binary. To add one, add the file and a `mustLoad` line in `refdata.go`; a bad file stops the app at launch, and the tests catch it.
- `sample-data`: a separate program that turns `financial.txt` (format in its header) into records through `store`. `make sample` runs it once and opens the app with `HOME` set to `sample-data/home/`, which is git-ignored.
- `ui`: `model.go` has all state and key handling; `view.go` has all rendering.

### UI flow

- Tab content is rendered into a viewport by `syncViewport()`, not in `View()`. Any state change that affects a tab body must call `syncViewport()` or the screen stays stale.
- Slow work and most store writes run as `tea.Cmd`s that return `simDoneMsg`, `savedMsg` or `deletedMsg`. Edits autosave by returning `m.persistCmd()`, which snapshots the active scenario; finishing a simulation also persists.
- Write and delete scenario files only through `m.saves` (`ui/saver.go`). Commands run in no fixed order; it writes the latest version last. `main` calls `Model.Flush()` on exit.
- A key that needs a second press sets `m.armed`; `handleKey` clears it on any other key. Act on the remembered ID (`armedID`, `renameID`), not on `regSel`, because the list can re-sort in between.
- `handleKey` dispatches in priority order: help overlay → popup (`m.popup`: the calendar in `ui/calendar.go`, the reference-data list in `ui/lookup.go`, the tag box for regulated, motive and controls in `ui/tags.go`, the form for the user's own values in `ui/own.go`, the decision form in `ui/briefs.go`; both forms use `ui/form.go`) → field editing → register text entry (search/name prompt) → global shortcuts → per-tab handler → viewport. A new text-entry mode must be intercepted before the global shortcuts, or typing `q` or a digit will quit or switch tabs.
- The narrative is edited in `m.narrative` (a textarea, `ui/narrative.go`), every other field in `m.input`. Bubble Tea v1 has no shift+enter, so `namedKey` turns it into `alt+enter`.
- Tabs are positional: `tabs`, `tabGlyphs`, the `tab*` constants, the `"1"`–`"8"` key case, and the `renderTab()` switch must stay aligned.
- `m.sel` indexes into field lists. The Inputs view hardcodes positions from `inputFields()` (groups of 3 per factor, then 12 = P(secondary), 13 = λ), so reordering that list means updating `viewInputs`/`factorBlock`. A new Scenario field needs entries in `scenarioFields`, `getScenStr`/`setScenStr`, and `viewScenario`.
- Colors come from `m.pal()` by key; every theme in `data.Themes` must define the same keys.

### Non-obvious behavior

- `store.readRecord` is the one place file contents enter the app. It sets the ID, refuses values the simulation cannot run and strips control characters, so other code can trust a `Record`. New limits belong in `data.Inputs.Validate`.
- `Record.ID` is the filename stem, whatever the file says, and never changes. It is separate from the user-editable `Scenario.ID`; renaming only changes `Name`.
- An empty `activeID` means no scenario is loaded and makes `persistCmd` a no-op, so a deleted scenario isn't recreated by a later edit.
- Editing inputs does not rerun the simulation. Results, and the ALE saved with the record, reflect the last run until `ctrl+r`.
- `simDoneMsg` carries the scenario ID and the inputs that were run. Results for a scenario that is no longer active are dropped.
- A scenario can hold one planned future state (`Record.Future`, UI code in `ui/future.go`). On the Inputs tab, field access goes through `editedInputs()`, which returns the state being shown.
- Take comparison figures only from `Model.comparison()`; exports and briefings get it through `Model.plan()`, which also reports a plan that is out of date. It is nil when either state's inputs have changed since the run. Its ALE is exact (`engine.ExactALE`), so it differs slightly from the simulated ALE elsewhere.
- The Heatmap tab is computed from `m.records`' estimates, not from saved results, so its ALE is exact and differs slightly from the Register tab's simulated ALE. The band edges are in `charts/tables.go`, and `bandKey` repeats them as text.
- `Scenario.Decision.Limit` overrides the risk limit in `Settings`; 0 means not set in both. Briefs compare it with the simulated ALE and say so when none is set.
- Text in a brief gets copied and sent, so it must not mention keys or tabs of the app.
- `ModifiedAt` means last edited. `store.Save` keeps it when only the results changed.
- `store.List` returns the names of files it could not use, with the reason. New IDs are checked against the files on disk, so nothing may write a new record under an ID that did not come from `NewRecord` or `SeedFromDefault`.
- `Scenario.Horizon` is display text only (the engine always simulates one year), and `Drivers` is persisted but never used in calculations.
- Years with more than `maxDraws` losses of one kind draw their total from a normal distribution instead of loss by loss (`lossTotal`), so run time does not grow with event frequency.
- `RunResult.Losses` is sorted ascending; `Percentile` and `Exceedance` rely on that. `Sample` and `Running` keep simulation order. The engine uses the global, unseeded `math/rand`, so tests must assert ranges or tolerances rather than exact values.

## Tests

`ui.New()` and all `store` functions touch the real `~/.fairtui`. Store tests redirect it with `useTempHome` (sets `HOME` to a temp dir); UI tests avoid it by constructing `Model{...}` directly. Such a model has no `listDir`, so set it to a temp dir to test the user's own values.
