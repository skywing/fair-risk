# FAIR TUI verification map

This directory is the maintained source for verifying user-facing behavior. Read this index, then use the matching feature file as the recipe.

## Baseline preconditions

- `FV` and `RUN` are set as in [SKILL.md](../SKILL.md), and `$FV start $RUN` printed `ready:` for a new run name.
- `$FV doctor $RUN` passes.
- The store holds only the seeded scenario `Insider data exfiltration` (file `insider-exfil-2026.json`), and the Register tab is showing.

## Driving conventions

- Each recipe starts from the baseline and runs top to bottom in one run. Use a separate run per feature file; they can run in parallel.
- Commands are literal. Keep quotes and key names unchanged.
- A tab key (`1`-`8`) also resets field selection to the first field, so start field navigation with it.
- Find things by on-screen text, not by row or column.

## Proof and skip reporting

- Name shots after the feature ID, such as `input-edit-after`.
- Report an entry point you did not drive as skipped, with the reason. Do not count it as verified through another path.

## Feature entry contract

Each file has an H1, one paragraph, then `Sub-features`, `How to get to it (user POV)`, `Driving it with fv`, and `Gotchas`. Describe what the user sees, not the implementation.

## Features

- [Register](./register.md): create, search, open, rename, and delete scenarios.
- [Scenario form](./scenario-form.md): edit text, the review date, picked lists, tags, the narrative, and readiness.
- [Inputs](./inputs.md): edit and step the PERT estimates.
- [Future state](./future-state.md): plan a control and compare it with the current state.
- [Simulation and results](./simulation.md): run Monte Carlo and read Simulate and Results.
- [Briefings and export](./briefings-export.md): role briefs, the decision and risk limits, copy and save, Export, and Heatmap.
- [App shell](./app-shell.md): tab switching, themes, help, quit, relaunch.
