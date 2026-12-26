# Compare current and future state

**Why:** decide whether a control is worth paying for, and show that to whoever approves the budget.

## Approaches

- **One future state inside the scenario (picked).** Shares the asset, threat, and baseline with the current state and keeps the register uncluttered. Comparing two controls means overwriting one.
- **Several named options per scenario.** Allows ranking, but needs a list to manage. One future state can grow into this later.
- **A linked copy of the scenario.** Little new UI, but duplicates the shared details, which can drift apart, and fills the register with near-duplicates.

## Behavior

- On Inputs, `f` switches between Current and Future. The first switch creates Future as a copy of Current. Future values that differ from Current are highlighted.
- Future adds two fields: the control's name and its yearly cost in dollars.
- Editing Current later does not change Future.
- `ctrl+r` runs both states. Results shows ALE, VaR95, and P(any loss) for both, the change, the control cost, and the net benefit (ALE reduction minus yearly cost).
- The Markdown and JSON exports include the comparison. The Director briefing uses the plan in place of its generic 20-point example.
- Scenarios without a future state look and save as they do now, and existing files open unchanged.

## Rules

- The ALE row must not show an improvement or a loss that is only simulation noise. ALE for both states in the comparison is calculated exactly from the input means. VaR95 and P(any loss) come from simulation.
- Results from an earlier run must not appear beside inputs they were not run with.

## Builder's calls

- `ctrl+e` resets only the state being edited. In Future, that means back to a copy of Current, with the name and cost cleared.
- `x` on Inputs in Future removes the future state, with a second `x` to confirm, like delete in the register.
- The rest of the app (register ALE, other briefings, tornado) keeps describing Current.

## Out of scope

One-off costs, multi-year payback, control libraries, more than one future state.
