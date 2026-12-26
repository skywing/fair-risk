# Future State Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Let a user record what a control would change and cost, and see the loss it would avoid.

**Architecture:** An optional `FutureState` is stored in the scenario record. `content.Compare` turns both states and their runs into one `Comparison` value, which Results, the exports, and the Director briefing all read. New UI code goes in `ui/future.go`.

**Tech Stack:** Go 1.21, Bubble Tea, Lip Gloss. No new dependencies.

**Spec:** `docs/superpowers/specs/2026-12-26-future-state-design.md`

## Global Constraints

- Run commands from `fairtui-go/`. `data` and `engine` stay stdlib-only.
- ALE in the comparison is exact, from input means. VaR95 and P(any loss) are simulated.
- A comparison is shown only when both states' inputs equal the inputs that were run.
- Scenarios without a future state look and save as they do now. Existing files open unchanged. `schemaVersion` stays 1.
- Existing files are not gofmt-clean: do not reformat them. New files are gofmt-clean.
- Tests never call `ui.New()` or `store` functions without a temporary `HOME`.
- End commit messages with `Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>`.

## Review Focus

1. Vulnerability typed as `55` instead of `55%`: limited to 1, so exact and simulated ALE agree (Task 2).
2. Opening another scenario while a run is in progress: the late results are dropped, not shown or saved under the new one (Task 3).
3. A cost such as `52,500`, `-5`, or `abc`: kept exactly, limited to 0, and ignored, respectively (Task 2).
4. A control that costs more than it saves, or a current ALE of $0: shown as a net cost, and no percentage (Tasks 1 and 4).
5. Editing while an autosave is in progress: the saved record does not share memory with the live one (Task 2).

---

### Task 1: Comparison calculation

**Files:**
- Modify: `data/data.go`, `engine/engine.go`
- Create: `content/compare.go`
- Test: `engine/engine_test.go`, `content/compare_test.go`

**Interfaces:**
- Produces:
  - `data.FutureState{Control string; AnnualCost float64; Inputs Inputs}`, JSON keys `control`, `annual_cost`, `inputs`
  - `engine.ExactALE(in data.Inputs) float64`
  - `content.Side{ALE, P95, PAny float64}`, JSON `ale`, `p95`, `p_any`; `PAny` is a fraction
  - `content.Comparison{Control string; Current, Future Side; AnnualCost, ALEReduction, NetBenefit float64}`, JSON `control`, `current`, `future`, `annual_cost`, `ale_reduction`, `net_benefit`
  - `content.Compare(cur data.Inputs, curRun *engine.RunResult, f *data.FutureState, futRun *engine.RunResult) *Comparison`; nil if any pointer is nil
  - `(Comparison) CutPercent() (pct float64, ok bool)`; ok is false when current ALE is 0

- [ ] **Step 1: Write failing tests**
  - `TestExactALE_Default`: `ExactALE(data.DefaultInputs())` is within 1 of `342938.80`.
  - `TestExactALE_MatchesSimulation`: within 3% of `RunMonteCarlo(data.DefaultInputs(), 200000).Stats.Mean`.
  - `TestCompare_Values`: future is the default with `Vuln.Mode = 0.35` and cost 50000. `ALEReduction` within 1 of `81895.83`, `NetBenefit` within 1 of `31895.83`, `CutPercent` within 0.1 of `23.9`. P95 and PAny come from the supplied runs.
  - `TestCompare_NetCost`: same with cost 100000; `NetBenefit` within 1 of `-18104.17`.
  - `TestCompare_ZeroCurrentALE`: current `TEF` all 0; `CutPercent` returns ok false.
  - `TestCompare_MissingParts`: nil future or nil run returns nil.
- [ ] **Step 2: Run** `go test ./engine ./content`. Expected: build failure, undefined names.
- [ ] **Step 3: Implement.** `ExactALE` is mean TEF × mean Vuln × (mean Primary + PSE × mean Secondary), using `PertMean`. `PAny` is `1 - Zeros/N`.
- [ ] **Step 4: Run** the same command. Expected: PASS.
- [ ] **Step 5: Commit** `Add current and future state comparison`.

### Task 2: Edit and save the future state

**Files:**
- Modify: `store/store.go`, `ui/model.go`, `ui/view.go`
- Create: `ui/future.go`
- Test: `store/store_test.go`, `ui/future_test.go`

**Interfaces:**
- Consumes: `data.FutureState`
- Produces:
  - `store.Record.Future *data.FutureState`, JSON `future,omitempty`
  - `Model` fields `future *data.FutureState`, `editFuture bool`, `futureDeleteArmed bool`
  - `(m *Model) editedInputs() *data.Inputs`: the future inputs when `editFuture`, else `&m.inputs`. `factor`, `getField`, and `setField` use it.
  - `(m Model) fields() []fieldRef`: `inputFields()`, plus in Future index 14 `{"control", "", "control", "text", 0}` and index 15 `{"cost", "", "yearly cost", "dollars", 5000}`. It replaces direct `inputFields()` calls in key handling and `commitEdit`.

- [ ] **Step 1: Write failing tests** (keys sent through `handleKey` on the Inputs tab)
  - `TestFuture_FirstSwitchCopiesCurrent`: `f` sets `editFuture`; future inputs equal current; a second `f` returns to Current and keeps the future.
  - `TestFuture_EditsLeaveCurrentAlone`, and the reverse: Right on TEF min changes only the state being edited.
  - `TestFuture_CostEntry`: typing `52,500` gives 52500 and displays `$52,500`; `-5` gives 0; `abc` keeps the old value.
  - `TestFuture_ControlName`: typing `hardware keys` sets `Control`. Left and Right do nothing on that field.
  - `TestFuture_LeavingClampsSelection`: with `sel` 15, `f` leaves `sel` at 13 or lower.
  - `TestFuture_Reset`: on Inputs in Future, `ctrl+e` restores a copy of Current and clears name and cost. On any other tab `ctrl+e` resets Current.
  - `TestFuture_RemoveNeedsSecondX`: `x` arms, `x` again sets `future` nil and `editFuture` false. `x`, `down`, `x` does not remove. `x` in Current does nothing.
  - `TestFuture_RecordIsACopy`: changing `m.future` after `activeRecord()` does not change the returned record, and the same after `loadRecord`.
  - `TestSetField_VulnLimitedToOne`: setting Vuln max to 55 gives 1. `loadRecord` limits stored Vuln values the same way.
  - `TestFuture_ViewMarksChanges`: in Future with TEF mode changed, the view contains `[0.30]*` and `* differs from Current`; in Current it contains no `*`.
  - `TestRecord_FutureRoundTrip`: saves and loads with a future; without one the file has no `future` key.
- [ ] **Step 2: Run** `go test ./store ./ui`. Expected: FAIL.
- [ ] **Step 3: Implement.** Every change returns `persistCmd()`. `loadRecord` sets `editFuture` false. The Inputs tab gets a first line `state: Current · f plan a future state`, or in Future `state: Future · f back to Current · x remove`, and when armed `press x again to remove the future state`. The control and cost rows sit under λ. The cost editor is pre-filled with the exact dollars.
- [ ] **Step 4: Run** `go vet ./... && go test -race ./...`. Expected: PASS.
- [ ] **Step 5: Commit** `Edit and save a future state on the Inputs tab`.

### Task 3: Run both states and show the comparison

**Files:**
- Modify: `ui/model.go`, `ui/view.go`, `ui/future.go`
- Test: `ui/future_test.go`

**Interfaces:**
- Consumes: `content.Compare`, `Model.future`
- Produces:
  - `simDoneMsg` gains `id string`, `inputs data.Inputs`, `futureInputs *data.Inputs`, `futureRun *engine.RunResult`
  - `(m Model) simCmd(n int) tea.Cmd`: replaces `runSimCmd`, and snapshots the ID and both states before returning
  - `Model` fields `futureRun`, `runInputs`, `runFutureInputs` (types as in the message)
  - `(m Model) comparison() *content.Comparison`: nil unless both states equal the inputs that were run

- [ ] **Step 1: Write failing tests**
  - `TestSim_RunsBothStates`: the message from `simCmd(1000)()` has both runs with `N` 1000; without a future, `futureRun` is nil.
  - `TestSim_IdenticalStatesShowNoChange`: with Future equal to Current, the comparison's two sides are equal. Reuse the current run.
  - `TestSim_LateResultForAnotherScenarioIsDropped`: a message with another ID leaves `run` unchanged and returns no command, but still sets `running` false.
  - `TestComparison_HiddenAfterEdit`: non-nil after a run; nil after changing either state's inputs; still non-nil after changing only name or cost.
  - `TestResults_ComparisonPanel`: contains `current vs future`, the control name, `net benefit`, and `$31.9k / yr` for the Task 1 values. With cost 100000 it contains `net cost` and `$18.1k / yr`.
  - `TestResults_StaleComparison`: contains `Inputs changed since the last run. Press ctrl+R to compare.`
  - `TestResults_NoFuture`: does not contain `current vs future`.
- [ ] **Step 2: Run** `go test ./ui`. Expected: FAIL.
- [ ] **Step 3: Implement.** The panel goes below the three headline figures, laid out as in the design's approved sketch: rows ALE, VaR95, P(any loss), control cost, net benefit or net cost. Changes carry a sign; P(any loss) changes are in `pts`. A last line reads `ALE here is calculated exactly, so it can differ slightly from the simulated ALE above.` A blank control name reads `planned control`.
- [ ] **Step 4: Run** `go vet ./... && go test -race ./...`. Expected: PASS.
- [ ] **Step 5: Commit** `Compare current and future state on Results`.

### Task 4: Exports, Director briefing, and docs

**Files:**
- Modify: `content/content.go`, `ui/view.go`, `README.md`, `../README.md`, `../CLAUDE.md`
- Modify: `../.claude/skills/verify-fairtui/features/README.md`
- Create: `../.claude/skills/verify-fairtui/features/future-state.md`
- Test: `content/compare_test.go`

**Interfaces:**
- Consumes: `content.Comparison`, `Model.comparison()`
- Produces: `Cards`, `ExportMarkdown`, and `ExportJSON` each gain a last parameter `cmp *Comparison`

- [ ] **Step 1: Write failing tests**
  - `TestMarkdown_Comparison`: has `## current vs future`, the control, both ALEs, cost, and net benefit; with nil it has no such heading.
  - `TestJSON_Comparison`: `comparison.net_benefit` is present; with nil the key is absent.
  - `TestDirector_UsesPlan`: names the control, `24%`, `$50.0k`, and `net benefit of $31.9k`; the 20-point example is absent. With nil, the existing Director tests still pass.
  - `TestDirector_PlanThatCostsMore`: contains `net cost of $18.1k`. A plan that raises ALE says `raise`, not `cut`.
- [ ] **Step 2: Run** `go test ./content`. Expected: FAIL.
- [ ] **Step 3: Implement**, and pass `m.comparison()` from the views.
- [ ] **Step 4: Update docs.** Both READMEs: the `f` and `x` keys, and what Results shows. Help overlay: the same keys. `CLAUDE.md`: the future state's place in the record, `comparison()` as the only source for comparison output, and remove the note that `simDoneMsg` has no scenario ID.
- [ ] **Step 5: Add the recipe** `future-state.md` in the feature map's format: create, edit, name, cost, run, compare, stale notice, exports, relaunch, reset, remove.
- [ ] **Step 6: Verify.** `go vet ./... && go test -race ./...` passes. Every command in every feature file passes in the real app, and Results is read at 80 and 160 columns with no wrapped rows.
- [ ] **Step 7: Commit** `Report the future state in exports and briefings`.
