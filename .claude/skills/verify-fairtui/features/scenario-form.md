# Scenario form

The Scenario tab edits the scenario's description, asset, threat, and readiness checklist, and saves each change automatically.

## Sub-features

- `scenario-text` edits a text or number field, or cancels the edit.
- `scenario-horizon` cycles a fixed list of horizons.
- `scenario-tags` adds and removes regulated-framework tags.
- `scenario-ready` toggles readiness items and shows progress.

## How to get to it (user POV)

- Press `2`, or open a scenario from the Register.
- Move with Up/Down (`k`/`j`). Field order: id, name, horizon, owner, reviewed, narrative, asset name, kind, records, regulated, threat community, motive, access, controls, then the readiness items.

## Driving it with fv

Preconditions: baseline.

- **Horizon.** `$FV keys $RUN 2`, `$FV wait $RUN "4/5 complete"`, `$FV shot $RUN scenario-before`, `$FV keys $RUN Down Down Right`, `$FV wait $RUN "‹ 24 months ›"`, `$FV waitstore $RUN insider-exfil-2026 '"horizon": "24 months"'`.
- **Edit text.** `$FV keys $RUN Down Enter C-u`, `$FV type $RUN "Q. Owner"`, `$FV keys $RUN Enter`, `$FV wait $RUN "·  Q. Owner"`, `$FV waitstore $RUN insider-exfil-2026 '"owner": "Q. Owner"'`. The page header shows the new owner too.
- **Cancel edit.** `$FV keys $RUN Enter C-u`, `$FV type $RUN "discard me"`, `$FV wait $RUN "discard me"`, `$FV keys $RUN Escape`, `$FV gone $RUN "discard me"`, `$FV wait $RUN "[Q. Owner]"`.
- **Records shorthand.** `$FV keys $RUN 2 Down Down Down Down Down Down Down Down Enter C-u`, `$FV type $RUN "1.5M"`, `$FV keys $RUN Enter`, `$FV wait $RUN "[1,500,000]"`.
- **Add tag.** `$FV keys $RUN Down Enter`, `$FV type $RUN "SOX"`, `$FV keys $RUN Enter`, `$FV wait $RUN "[SOX]"`, `$FV waitstore $RUN insider-exfil-2026 '"SOX"'`.
- **Remove tag.** The tag editor is still open and empty. `$FV keys $RUN BSpace`, `$FV gone $RUN "[SOX]"`, `$FV keys $RUN Escape`.
- **Readiness.** `$FV keys $RUN Down Down Down Down Down Down Down Down Space`, `$FV wait $RUN "[x] independent review"`, `$FV wait $RUN "READY · proceed to inputs"`, `$FV shot $RUN scenario-after`, `$FV snapstore $RUN scenario-store`.

## Gotchas

- The tag editor stays open after Enter so several tags can be added. Backspace on the empty editor deletes an existing tag, so press Escape before moving on.
- The field labelled `id` is a label only. Changing it does not rename the file.
- Long values are cut with `…` when not being edited. Check the full value in the JSON.
