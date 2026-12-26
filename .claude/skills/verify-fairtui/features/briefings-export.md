# Briefings and export

Communication turns the latest run into audience briefings, Export previews Markdown, JSON, and CSV, and Heatmap places the saved scenarios by frequency and loss.

## Sub-features

- `comms-cards` shows the foundation statement and one briefing per audience.
- `export-preview` shows the three export formats.
- `example-label` marks results that rest on the untouched example inputs.
- `heatmap-grid` shows the 4x4 grid and its table.

## How to get to it (user POV)

- Press `7` for Communication, `8` for Export, `6` for Heatmap. Scroll with Up/Down or PageUp/PageDown.

## Driving it with fv

Preconditions: baseline.

- **Foundation.** `$FV keys $RUN 7`, `$FV wait $RUN "foundation risk statement"`, `$FV wait $RUN "CEO"`, `$FV shot $RUN comms-top`. The ALE in the text equals the footer `ALE=`.
- **Scroll to the end.** `$FV keys $RUN PageDown PageDown PageDown`, `$FV gone $RUN "foundation risk statement"`, `$FV wait $RUN "Control Owner"`, `$FV shot $RUN comms-end`.
- **Export.** `$FV keys $RUN 8`, `$FV wait $RUN "# FAIR risk report"`, `$FV wait $RUN "iter,annual_loss"`, `$FV wait $RUN '"generated"'`, `$FV shot $RUN export`.
- **Export follows edits.** `$FV keys $RUN 2 Down Enter C-u`, `$FV type $RUN "Renamed risk"`, `$FV keys $RUN Enter 8`, `$FV wait $RUN "## Renamed risk"`.
- **Horizon does not relabel yearly figures.** `$FV keys $RUN 2 Down Down Right Right 7`, `$FV wait $RUN "In an average year"`, `$FV gone $RUN "36 months"`, `$FV shot $RUN comms-36-months`.
- **Example label.** `$FV wait $RUN "Example estimates"`, `$FV keys $RUN 3 Right`, `$FV gone $RUN "Example estimates"`, `$FV keys $RUN 8`, `$FV gone $RUN "Example estimates"`. Any input change removes the label on every tab.
- **Heatmap.** `$FV keys $RUN 6`, `$FV wait $RUN "Severe"`, `$FV wait $RUN "Insider data exfiltration"`, `$FV shot $RUN heatmap`.

## Gotchas

- Export is a preview only. There is no key that writes a file.
- Heatmap ALE is exact, so it differs slightly from the simulated ALE on the Register tab.
- The CSV preview is the 12 smallest losses, so it is normally all `0.00`.
