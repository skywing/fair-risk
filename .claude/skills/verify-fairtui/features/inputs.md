# Inputs

The Inputs tab sets min, most-likely, and max for the four FAIR factors, plus P(secondary) and λ, and saves each change automatically.

## Sub-features

- `input-edit` types an exact value, including `60%`, `280k`, and `1.4M` forms.
- `input-step` nudges a value with Left/Right.
- `input-reset` restores the example estimates and keeps the scenario details.
- `input-clamp` keeps min ≤ mode ≤ max and limits P(secondary) and λ.

## How to get to it (user POV)

- Press `3`. Move with Up/Down (`k`/`j`), step with Left/Right (`h`/`l`), type with Enter.
- Field order: TEF min/mode/max, Vulnerability min/mode/max, Primary min/mode/max, Secondary min/mode/max, P(secondary), λ.

## Driving it with fv

Preconditions: baseline.

- **Type a percentage.** `$FV keys $RUN 3`, `$FV wait $RUN "mode [0.25]"`, `$FV shot $RUN input-before`, `$FV keys $RUN Down Enter C-u`, `$FV type $RUN "60%"`, `$FV keys $RUN Enter`, `$FV wait $RUN "mode [0.60]"`, `$FV waitstore $RUN insider-exfil-2026 '"mode": 0.6,'`.
- **Clamp.** Set TEF min above its mode. `$FV keys $RUN Up Enter C-u`, `$FV type $RUN "5"`, `$FV keys $RUN Enter`, `$FV wait $RUN "min [0.60]"`. It stops at the mode.
- **Step.** `$FV keys $RUN Left`, `$FV wait $RUN "min [0.55]"`.
- **Type money.** Primary mode. `$FV keys $RUN 3 Down Down Down Down Down Down Down Enter C-u`, `$FV type $RUN "0.5M"`, `$FV keys $RUN Enter`, `$FV wait $RUN "mode [500k]"`, `$FV waitstore $RUN insider-exfil-2026 '"mode": 500000,'`.
- **Limit λ.** `$FV keys $RUN Down Down Down Down Down Down Enter C-u`, `$FV type $RUN "99"`, `$FV keys $RUN Enter`, `$FV wait $RUN "λ  [10]"`.
- **Reject junk.** `$FV keys $RUN Enter C-u`, `$FV type $RUN "abc"`, `$FV keys $RUN Enter`, `$FV wait $RUN "λ  [10]"`, `$FV wait $RUN "is not a number"`. The old value stays and the footer says why. `$FV shot $RUN input-after`
- **Reset.** `$FV keys $RUN 2 Down Down Down Down Down Down Enter C-u`, `$FV type $RUN "Billing API"`, `$FV keys $RUN Enter 3 C-e`, `$FV wait $RUN "press ctrl+e again"`, `$FV keys $RUN C-e`, `$FV waitstore $RUN insider-exfil-2026 '"mode": 280000,'`, `$FV keys $RUN 2`, `$FV wait $RUN "[Billing API]"`, `$FV shot $RUN input-reset`. Inputs return to the example; the asset stays.
- **Persistence.** `$FV stop $RUN`, `$FV start $RUN`, `$FV keys $RUN 3`, `$FV wait $RUN "mode [280k]"`, `$FV keys $RUN 2`, `$FV wait $RUN "[Billing API]"`.

## Gotchas

- Editing does not rerun the simulation. The footer ALE is from the last run until `C-r`.
- Displayed values are rounded (small ones to three significant digits); the editor opens with the exact value, and the JSON can hold values like `0.5499999999999999` after stepping.
- `C-e` works only on the Inputs tab and needs a second press. Any other key cancels it.
