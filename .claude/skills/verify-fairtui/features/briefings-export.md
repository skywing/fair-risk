# Briefings and export

Communication turns the latest run into a five-part brief for each of eight roles, which can be copied or saved, Export previews Markdown, JSON, and CSV, and Heatmap places the saved scenarios by frequency and loss.

## Sub-features

- `brief-role` lists the roles and shows the brief of the selected one.
- `brief-all` shows the foundation statement and every brief on one page.
- `brief-decision` records the decision, its owner and due date, and the risk limits.
- `brief-outdated` warns when the estimates changed after the last run.
- `brief-copy-save` copies the brief as Markdown, or saves it in `~/.fairtui/briefings/`.
- `export-preview` shows the three export formats.
- `example-label` marks results that rest on the untouched example inputs.
- `heatmap-grid` shows the 4x4 grid and its table.

## How to get to it (user POV)

- Press `7` for Communication, `8` for Export, `6` for Heatmap. Scroll with Up/Down or PageUp/PageDown. On Communication, Up/Down choose the role unless all roles are shown.

## Driving it with fv

Preconditions: baseline.

- **One role.** `$FV keys $RUN 7`, `$FV wait $RUN "▸ CEO"`, `$FV wait $RUN "decision needed"`, `$FV wait $RUN "not set"`, `$FV shot $RUN brief-ceo`. The average yearly loss equals the footer `ALE=`.
- **Another role.** `$FV keys $RUN Down`, `$FV wait $RUN "▸ CFO"`, `$FV wait $RUN "Check reserves and insurance"`, `$FV shot $RUN brief-cfo`, `$FV keys $RUN Up`, `$FV wait $RUN "▸ CEO"`.
- **Decision and limit.** `$FV keys $RUN e`, `$FV wait $RUN "limit, every scenario"`, `$FV type $RUN "Fund keys"`, `$FV keys $RUN Tab`, `$FV type $RUN "Kim"`, `$FV keys $RUN Tab`, `$FV type $RUN "2027-02-30"`, `$FV keys $RUN Enter`, `$FV wait $RUN "Not saved"`, `$FV shot $RUN brief-form`, `$FV keys $RUN C-u`, `$FV type $RUN "2027-02-28"`, `$FV keys $RUN Tab Tab`, `$FV type $RUN "1k"`, `$FV keys $RUN Enter`, `$FV wait $RUN "Fund keys"`, `$FV wait $RUN '$1.0k'`. The scenario file has the decision (`$FV waitstore $RUN insider-exfil-2026 "2027-02-28"`), and the settings file has the limit (`$FV waitfile $RUN home/.fairtui/settings.yaml "risk_limit: 1000"`).
- **A limit for this scenario comes first.** `$FV keys $RUN e Tab Tab Tab`, `$FV type $RUN "2k"`, `$FV keys $RUN Enter`, `$FV wait $RUN '$2.0k'`, `$FV waitstore $RUN insider-exfil-2026 '"risk_limit": 2000'`, `$FV waitfile $RUN home/.fairtui/settings.yaml "risk_limit: 1000"`.
- **Copy and save.** `$FV keys $RUN c`, `$FV wait $RUN "copied the CEO brief"`, `$FV keys $RUN s`, `$FV wait $RUN "saved ~/.fairtui/briefings/"`, `$FV shot $RUN brief-saved`. The files have the brief: `$FV waitfile $RUN evidence/clipboard.txt "Risk brief for CEO"`, `$FV waitfile $RUN "home/.fairtui/briefings/*-ceo-*.md" "Risk brief for CEO"`. A second save makes a second file: `$FV keys $RUN s`, `$FV wait $RUN "-2.md"`.
- **All roles.** `$FV keys $RUN a`, `$FV wait $RUN "foundation risk statement"`, `$FV shot $RUN brief-all-top`, `$FV keys $RUN PageDown PageDown PageDown PageDown PageDown PageDown PageDown PageDown PageDown PageDown`, `$FV gone $RUN "foundation risk statement"`, `$FV wait $RUN "Show that the controls work"`, `$FV shot $RUN brief-all-end`, `$FV keys $RUN c`, `$FV wait $RUN "copied all 8 briefs"`, `$FV waitfile $RUN evidence/clipboard.txt "Risk brief for Risk Analyst · Control Owner"`.
- **Export.** `$FV keys $RUN 8`, `$FV wait $RUN "# FAIR risk report"`, `$FV wait $RUN "iter,annual_loss"`, `$FV wait $RUN '"generated"'`, `$FV shot $RUN export`.
- **Export follows edits.** `$FV keys $RUN 2 Down Enter C-u`, `$FV type $RUN "Renamed risk"`, `$FV keys $RUN Enter 8`, `$FV wait $RUN "## Renamed risk"`.
- **Horizon does not relabel yearly figures.** `$FV keys $RUN 2 Down Down Right Right 7`, `$FV wait $RUN "In an average year"`, `$FV gone $RUN "36 months"`, `$FV shot $RUN comms-36-months`.
- **Example label.** `$FV wait $RUN "Example estimates"`, `$FV keys $RUN 3 Right`, `$FV gone $RUN "Example estimates"`, `$FV keys $RUN 8`, `$FV gone $RUN "Example estimates"`. Any input change removes the label on every tab.
- **Out of date.** The estimate changed after the last run. `$FV keys $RUN 7`, `$FV wait $RUN "these figures are out of date"`, `$FV shot $RUN brief-outdated`, `$FV keys $RUN C-r`, `$FV wait $RUN "loss exceedance curve"`, `$FV keys $RUN 7`, `$FV gone $RUN "these figures are out of date"`.
- **Heatmap.** `$FV keys $RUN 6`, `$FV wait $RUN "Severe"`, `$FV wait $RUN "1 │ Renamed risk"`, `$FV shot $RUN heatmap`.
- **Relaunch.** The decision and both limits are saved. `$FV stop $RUN`, `$FV start $RUN`, `$FV keys $RUN 7`, `$FV wait $RUN "Fund keys"`, `$FV wait $RUN '$2.0k'`.
- **Damaged settings.** Write the damage by hand while the app is stopped. `$FV stop $RUN`, `printf 'risk_limit: [' >"${FV_ROOT:-/tmp/fairtui-verify}/$RUN/home/.fairtui/settings.yaml"`, `$FV start $RUN`, `$FV keys $RUN 7`, `$FV wait $RUN "could not be read from settings.yaml"`, `$FV keys $RUN e BTab`, `$FV type $RUN "5k"`, `$FV keys $RUN Enter`, `$FV wait $RUN "Not saved"`, `$FV shot $RUN brief-damaged-settings`, `$FV keys $RUN Escape`, `$FV waitfile $RUN home/.fairtui/settings.yaml "risk_limit: ["`.

## Gotchas

- Export is a preview only. Only Communication writes files, and a repeated save makes a new file with a number.
- Heatmap ALE is exact, so it differs slightly from the simulated ALE on the Register tab.
- The CSV preview is the 12 smallest losses, so it is normally all `0.00`.
