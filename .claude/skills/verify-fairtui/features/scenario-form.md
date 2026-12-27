# Scenario form

The Scenario tab edits the scenario's description, asset, threat, and readiness checklist, and saves each change automatically.

## Sub-features

- `scenario-text` edits a text or number field, or cancels the edit.
- `scenario-horizon` cycles a fixed list of horizons.
- `scenario-reviewed` picks the review date from a calendar, from three years back to one year ahead, or clears it.
- `scenario-kind` picks the asset kind from the list in `reference-data/asset-kind.yaml`.
- `scenario-kind-search` filters that list by category as the user types.
- `scenario-community` picks one threat community from `reference-data/threat-community.yaml` or takes typed text.
- `scenario-narrative` edits the narrative on several lines, in a box as tall as the right column.
- `scenario-own-tag` opens a form for the type, description and reference of a new tag, and edits or deletes it later.
- `scenario-controls` ticks control tags from `reference-data/control.yaml` and adds typed ones.
- `scenario-motive` ticks motive tags from `reference-data/motive.yaml` and adds typed ones.
- `scenario-tags` ticks regulated tags in the list from `reference-data/regulation.yaml` and adds typed ones.
- `scenario-ready` toggles readiness items and shows progress.

## How to get to it (user POV)

- Press `2`, or open a scenario from the Register.
- Move with Up/Down (`k`/`j`). Field order: id, name, horizon, owner, reviewed, narrative, asset name, kind, records, regulated, threat community, motive, access, controls, then the readiness items.

## Driving it with fv

Preconditions: baseline.

- **Horizon.** `$FV keys $RUN 2`, `$FV wait $RUN "4/5 complete"`, `$FV shot $RUN scenario-before`, `$FV keys $RUN Down Down Right`, `$FV wait $RUN "‹ 24 months ›"`, `$FV waitstore $RUN insider-exfil-2026 '"horizon": "24 months"'`.
- **Edit text.** `$FV keys $RUN Down Enter C-u`, `$FV type $RUN "Q. Owner"`, `$FV keys $RUN Enter`, `$FV wait $RUN "·  Q. Owner"`, `$FV waitstore $RUN insider-exfil-2026 '"owner": "Q. Owner"'`. The page header shows the new owner too.
- **Cancel edit.** `$FV keys $RUN Enter C-u`, `$FV type $RUN "discard me"`, `$FV wait $RUN "discard me"`, `$FV keys $RUN Escape`, `$FV gone $RUN "discard me"`, `$FV wait $RUN "[Q. Owner]"`.
- **Review date.** `$FV keys $RUN Down Enter`, `$FV wait $RUN "April 2026"`, `$FV shot $RUN scenario-calendar`, `$FV keys $RUN Right Down ]`, `$FV wait $RUN "May 2026"`, `$FV keys $RUN Enter`, `$FV wait $RUN "[2026-05-30]"`, `$FV waitstore $RUN insider-exfil-2026 '"reviewed": "2026-05-30"'`.
- **Cancel the calendar.** `$FV keys $RUN Enter t Escape`, `$FV gone $RUN "Su Mo Tu"`, `$FV wait $RUN "[2026-05-30]"`.
- **Calendar limits.** `$FV keys $RUN Enter { { { { {`, `$FV shot $RUN calendar-first`, `$FV keys $RUN } } } } } }`, `$FV shot $RUN calendar-last`, `$FV keys $RUN Escape`. The selected day stops at the first and last date shown under the month.
- **Clear the date.** `$FV keys $RUN Enter BSpace`, `$FV wait $RUN "reviewed    []"`, `$FV waitstore $RUN insider-exfil-2026 '"reviewed": ""'`.
- **Asset kind.** `$FV keys $RUN 2 Down Down Down Down Down Down Down Enter`, `$FV wait $RUN "Asset kind · 56 of 100"`, `$FV shot $RUN scenario-kind`, `$FV keys $RUN Right Down`, `$FV shot $RUN scenario-kind-moved`, `$FV keys $RUN Enter`, `$FV wait $RUN "[Gas terminal / Public Terminal]"`, `$FV waitstore $RUN insider-exfil-2026 '"kind": "Gas terminal / Public Terminal"'`.
- **Cancel the list.** `$FV keys $RUN Enter Down Down Escape`, `$FV gone $RUN "of 100"`, `$FV wait $RUN "[Gas terminal / Public Terminal]"`.
- **Search the list.** `$FV keys $RUN Enter /`, `$FV type $RUN "data"`, `$FV gone $RUN "Gas terminal  "`, `$FV shot $RUN scenario-kind-search`, `$FV type $RUN "zzz"`, `$FV wait $RUN "no category matches this search"`, `$FV keys $RUN C-u`, `$FV type $RUN "mail"`, `$FV wait $RUN "1 of 1"`, `$FV keys $RUN Enter`, `$FV wait $RUN "[Mail / Server]"`, `$FV waitstore $RUN insider-exfil-2026 '"kind": "Mail / Server"'`.
- **Leave the search.** `$FV keys $RUN Enter /`, `$FV type $RUN "vpn"`, `$FV keys $RUN Escape`, `$FV wait $RUN "of 100"`, `$FV keys $RUN Escape`, `$FV gone $RUN "of 100"`, `$FV wait $RUN "[Mail / Server]"`.
- **Records shorthand.** `$FV keys $RUN 2 Down Down Down Down Down Down Down Down Enter C-u`, `$FV type $RUN "1.5M"`, `$FV keys $RUN Enter`, `$FV wait $RUN "[1,500,000]"`.
- **Add tag.** `$FV keys $RUN Down Enter`, `$FV type $RUN "SOX"`, `$FV keys $RUN Enter`, `$FV wait $RUN "[SOX]"`, `$FV waitstore $RUN insider-exfil-2026 '"SOX"'`.
- **Add your own tag.** `$FV type $RUN "Client contract"`, `$FV wait $RUN "Add this as your own tag"`, `$FV shot $RUN scenario-tag-new`, `$FV keys $RUN Enter`, `$FV wait $RUN "Regulated · new"`, `$FV keys $RUN Enter`, `$FV waitstore $RUN insider-exfil-2026 '"Client contract"'`, `$FV shot $RUN scenario-tags`, `$FV keys $RUN BSpace`, `$FV gone $RUN "[Client contract]"`.
- **Remove tag.** The tag editor is still open and empty. `$FV keys $RUN BSpace`, `$FV gone $RUN "[SOX]"`, `$FV keys $RUN Escape`.
- **Threat community.** `$FV keys $RUN Down Enter`, `$FV wait $RUN "Threat community · 8 of 13"`, `$FV shot $RUN scenario-community`, `$FV keys $RUN /`, `$FV type $RUN "nation"`, `$FV wait $RUN "1 of 2"`, `$FV keys $RUN Enter`, `$FV waitstore $RUN insider-exfil-2026 '"community": "Nation-state actor"'`.
- **Your own community.** `$FV keys $RUN Enter /`, `$FV type $RUN "Fraud ring"`, `$FV wait $RUN "Use this as your own value"`, `$FV keys $RUN Enter`, `$FV wait $RUN "Threat community · new"`, `$FV keys $RUN Enter`, `$FV wait $RUN "[Fraud ring]"`, `$FV waitstore $RUN insider-exfil-2026 '"community": "Fraud ring"'`, `$FV keys $RUN Up`.
- **Motive tags.** `$FV keys $RUN Down Down Enter`, `$FV wait $RUN "Motive · 2 tags"`, `$FV type $RUN "fun"`, `$FV keys $RUN Enter`, `$FV waitstore $RUN insider-exfil-2026 '"motive": "Financial gain · Grudge or revenge · Fun, curiosity or pride"'`, `$FV shot $RUN scenario-motive`, `$FV type $RUN "Boredom"`, `$FV keys $RUN Enter Enter`, `$FV wait $RUN "[Boredom]"`, `$FV keys $RUN BSpace`, `$FV gone $RUN "[Boredom]"`, `$FV keys $RUN Escape Up Up`.
- **Control tags.** `$FV keys $RUN Down Down Down Down Enter`, `$FV wait $RUN "Controls · 4 tags"`, `$FV type $RUN "siem"`, `$FV keys $RUN Enter`, `$FV type $RUN "EDR (Windows, Mac)"`, `$FV keys $RUN Enter Enter`, `$FV waitstore $RUN insider-exfil-2026 '"controls": "DLP (partial), UEBA (alerting), MFA, RBAC, SIEM, EDR (Windows, Mac)"'`, `$FV wait $RUN "Controls · 6 tags"`, `$FV shot $RUN scenario-controls`.
- **Details of your own tag.** The controls box is still open. `$FV type $RUN "Badge check"`, `$FV keys $RUN Enter`, `$FV type $RUN "Protect"`, `$FV keys $RUN Tab`, `$FV type $RUN "Staff show a badge at the door"`, `$FV keys $RUN Tab`, `$FV type $RUN "Policy 4.2"`, `$FV shot $RUN scenario-own-form`, `$FV keys $RUN Enter`, `$FV wait $RUN "Policy 4.2"`, `$FV waitfile $RUN home/.fairtui/reference-data/control.yaml "Policy 4.2"`, `$FV shot $RUN scenario-own-tag`.
- **Edit and delete your own tag.** `$FV keys $RUN C-e`, `$FV wait $RUN "Controls · edit"`, `$FV keys $RUN C-u`, `$FV type $RUN "Detect"`, `$FV keys $RUN Enter`, `$FV wait $RUN "✓ Detect"`, `$FV keys $RUN C-d`, `$FV wait $RUN "1 scenario uses it"`, `$FV keys $RUN Enter C-d`, `$FV wait $RUN "again to delete"`, `$FV keys $RUN C-d`, `$FV gone $RUN "Badge check"`, `$FV keys $RUN Escape Up Up Up Up`.
- **Narrative on several lines.** `$FV keys $RUN Up Up Up Up Enter`, `$FV wait $RUN "shift+enter new line"`, `$FV type $RUN $'\e[27;2;13~'` (what a terminal sends for shift+enter; tmux cannot send it by name), `$FV type $RUN "Second line."`, `$FV keys $RUN C-j C-j`, `$FV type $RUN "After a blank line."`, `$FV shot $RUN scenario-narrative-edit`, `$FV keys $RUN Enter`, `$FV gone $RUN "shift+enter new line"`, `$FV wait $RUN "After a blank line."`, `$FV shot $RUN scenario-narrative`, `$FV keys $RUN Down Down Down Down`. The scenario box ends on the same row as the readiness box in both shots.
- **Readiness.** `$FV keys $RUN Down Down Down Down Down Down Down Down Space`, `$FV wait $RUN "[x] independent review"`, `$FV wait $RUN "READY · proceed to inputs"`, `$FV shot $RUN scenario-after`, `$FV snapstore $RUN scenario-store`.

## Gotchas

- The tag editor stays open after Enter so several tags can be added. Backspace on the empty editor deletes an existing tag, so press Escape before moving on.
- The field labelled `id` is a label only. Changing it does not rename the file.
- Long values are cut with `…` when not being edited. Check the full value in the JSON.
