# Register

The landing tab lists saved scenarios with their ALE and lets the user create, search, open, rename, and delete them.

## Sub-features

- `register-create` adds a scenario with a unique file and opens it.
- `register-search` filters the list as the user types.
- `register-rename` changes the name but not the file name.
- `register-delete` removes a scenario after a second `d`.
- `register-open` loads the selected scenario.
- `register-unreadable` names damaged files and never overwrites them.

## How to get to it (user POV)

- Launch the app, or press `1`, or cycle with `Tab` / `Shift+Tab`.
- Then `n`, `/`, `r`, `d`, or `Enter`.

## Driving it with fv

Preconditions: baseline.

- **Create.** Press `n`, name it, press Enter. `$FV keys $RUN n`, `$FV wait $RUN "New scenario name"`, `$FV type $RUN "Vendor breach"`, `$FV keys $RUN Enter`, `$FV wait $RUN "[Vendor breach]"`. The Scenario tab opens. `$FV waitstore $RUN vendor-breach '"name": "Vendor breach"'` proves the file exists. The new scenario is blank with nothing ticked: `$FV wait $RUN "0/5 complete"`, `$FV gone $RUN "Privileged insider"`, `$FV shot $RUN register-new`. Its inputs are labelled examples: `$FV keys $RUN 3`, `$FV wait $RUN "Example estimates"`, `$FV keys $RUN 7 Down Down Down`, `$FV wait $RUN "an unspecified asset"`, `$FV shot $RUN register-new-comms`.
- **Search, match.** `$FV keys $RUN 1 /`, `$FV type $RUN "vendor"`, `$FV gone $RUN "Insider data exfiltration"`, `$FV wait $RUN "● Vendor breach"`. Only the match is listed. `$FV shot $RUN register-search`
- **Search, no match.** `$FV type $RUN "zzz"`, `$FV wait $RUN "no scenarios match this search"`.
- **Clear search.** `$FV keys $RUN C-u Escape`, `$FV wait $RUN "Insider data exfiltration"`.
- **Rename.** The newest scenario is on top and selected. `$FV keys $RUN r`, `$FV wait $RUN "Rename to"`, `$FV keys $RUN C-u`, `$FV type $RUN "Vendor SaaS"`, `$FV keys $RUN Enter`, `$FV waitstore $RUN vendor-breach '"name": "Vendor SaaS"'`. The file is still `vendor-breach.json`.
- **Delete is guarded.** `$FV keys $RUN d`, `$FV wait $RUN "press d again to delete 'Vendor SaaS'"`, `$FV shot $RUN register-delete-armed`. Moving away disarms it: `$FV keys $RUN Down d`, `$FV wait $RUN "press d again to delete 'Insider data exfiltration'"`.
- **Delete.** `$FV keys $RUN Up d d`, `$FV gone $RUN "Vendor SaaS"`, `$FV wait $RUN "1 scenarios"`. `$FV store $RUN` lists only `insider-exfil-2026.json`.
- **Open.** `$FV keys $RUN Enter`, `$FV wait $RUN "[Insider data exfiltration]"`, `$FV shot $RUN register-open`.
- **Damaged file.** Damage comes from outside the app, so write the file by hand while it is stopped. `$FV stop $RUN`, `printf '{"name":"cut' >"${FV_ROOT:-/tmp/fairtui-verify}/$RUN/home/.fairtui/scenarios/test-1.json"`, `$FV start $RUN`, `$FV wait $RUN "could not read, left unchanged: test-1.json"`, `$FV shot $RUN register-damaged`. A new scenario does not take its name: `$FV keys $RUN n`, `$FV type $RUN "test 1"`, `$FV keys $RUN Enter`, `$FV waitstore $RUN test-1-2 '"name": "test 1"'`, `$FV waitfile $RUN home/.fairtui/scenarios/test-1.json '{"name":"cut'`.

## Gotchas

- The list sorts by last edited, so an edit moves a scenario to the top. The selection stays on the same scenario.
- Escape leaves the search box but keeps the filter. Clear it with `/` then `C-u`.
- After the active scenario is deleted, no scenario is active and edits are not saved until one is opened.
