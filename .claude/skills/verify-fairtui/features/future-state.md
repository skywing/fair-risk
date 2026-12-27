# Future state

A scenario can hold one planned future state: its own estimates, a control name, and a yearly cost. Results, Export, and the briefs compare it with the current state.

## Sub-features

- `future-create` opens a copy of the current estimates.
- `future-edit` changes estimates, the control name, and the cost, and marks changed values.
- `future-compare` shows both states, the change, and the net benefit.
- `future-stale` replaces the comparison after an edit until the next run.
- `future-report` adds the comparison to the exports, and the planned control to the options of every brief except the Risk Analyst's.
- `future-reset` and `future-remove` undo the plan.

## How to get to it (user POV)

- On Inputs (`3`), press `f` to switch between Current and Future. Future adds the fields control and yearly cost after λ.
- Press `Ctrl+R`, then `5` for the comparison.

## Driving it with fv

Preconditions: baseline.

- **Create.** `$FV keys $RUN 3`, `$FV wait $RUN "state: Current"`, `$FV keys $RUN f`, `$FV wait $RUN "state: Future"`, `$FV waitstore $RUN insider-exfil-2026 '"future"'`.
- **Edit an estimate.** Vulnerability mode. `$FV keys $RUN Down Down Down Down Enter C-u`, `$FV type $RUN "35%"`, `$FV keys $RUN Enter`, `$FV wait $RUN "mode [0.35]*"`.
- **Name and cost.** `$FV keys $RUN Down Down Down Down Down Down Down Down Down Down Enter C-u`, `$FV type $RUN "hardware keys"`, `$FV keys $RUN Enter Down Enter C-u`, `$FV type $RUN "52,500"`, `$FV keys $RUN Enter`, `$FV wait $RUN "[hardware keys]"`, `$FV wait $RUN '[$52,500]'`, `$FV waitstore $RUN insider-exfil-2026 '"annual_cost": 52500'`, `$FV shot $RUN future-inputs`.
- **Current is unchanged.** `$FV keys $RUN f`, `$FV wait $RUN "state: Current"`, `$FV wait $RUN "mode [0.55]"`, `$FV gone $RUN "hardware keys"`.
- **Not run yet.** `$FV keys $RUN 5`, `$FV wait $RUN "Inputs changed since the last run"`.
- **Run and compare.** `$FV keys $RUN C-r`, `$FV wait $RUN "iterations   20,000" 20`, `$FV keys $RUN 5`, `$FV wait $RUN "current vs future · hardware keys"`, `$FV wait $RUN '-$81.9k (-24%)'`, `$FV wait $RUN '$29.4k / yr'`, `$FV shot $RUN future-results`. ALE here is exact, so these values do not vary between runs.
- **Exports.** `$FV keys $RUN 8`, `$FV wait $RUN "## current vs future"`, `$FV wait $RUN 'net benefit : $29.4k'`, `$FV shot $RUN future-export`.
- **Briefs.** The Director's also shows the loss before and after. `$FV keys $RUN 7 Down Down Down Down`, `$FV wait $RUN "▸ Director"`, `$FV wait $RUN "Add the planned control (hardware keys)"`, `$FV shot $RUN future-director`.
- **Stale after an edit.** `$FV keys $RUN 3 Right 5`, `$FV wait $RUN "Inputs changed since the last run"`, `$FV gone $RUN "net benefit"`, `$FV keys $RUN 8`, `$FV wait $RUN "Inputs changed since the last run"`, `$FV gone $RUN "net benefit"`, `$FV keys $RUN 7`, `$FV wait $RUN "its effect is not known yet"`.
- **Relaunch.** `$FV stop $RUN`, `$FV start $RUN`, `$FV keys $RUN 5`, `$FV wait $RUN "current vs future · hardware keys"`.
- **Reset.** `$FV keys $RUN 3 f`, `$FV wait $RUN "[hardware keys]"`, `$FV keys $RUN C-e C-e`, `$FV gone $RUN "[hardware keys]"`, `$FV gone $RUN "]*"`.
- **Remove.** `$FV keys $RUN x`, `$FV wait $RUN "press x again to remove the future state"`, `$FV keys $RUN Down x`, `$FV wait $RUN "press x again"`, `$FV keys $RUN x`, `$FV wait $RUN "state: Current"`, `$FV keys $RUN 5`, `$FV gone $RUN "current vs future"`.

## Gotchas

- The tab stays on Future when you leave and return. Check the `state:` line before editing.
- `C-e` pressed twice resets the state being shown. It works only on the Inputs tab.
- VaR95 and P(any loss) are simulated and vary by run. Only ALE, cost, and net benefit are fixed.
