# FAIR TUI

A terminal application for **FAIR** (Factor Analysis of Information Risk)
cyber-risk quantification. Define a loss scenario, calibrate your estimates,
run a Monte Carlo simulation, and read the results as live Unicode charts —
loss-exceedance curve, annual-loss histogram, sensitivity tornado, and a 4×4
risk heat-map — entirely in your terminal.

The current implementation is the **Go edition** in [`fairtui-go/`](fairtui-go),
built with [Bubble Tea](https://github.com/charmbracelet/bubbletea),
[Lip Gloss](https://github.com/charmbracelet/lipgloss), and
[Bubbles](https://github.com/charmbracelet/bubbles). The Monte Carlo engine
depends only on the Go standard library; the charts and the UI use the Charm
libraries. It compiles to a **single static binary** — hand someone
one file and it runs, with no runtime to install.

![Simulate tab: annual loss histogram and loss exceedance curve](docs/screenshots/simulate.png)

---

## Screenshots

All figures are made-up examples.

**Register.** Every saved scenario with its annualized loss expectancy (ALE).

![Register tab listing five example scenarios](docs/screenshots/register.png)

**Inputs.** Min, most likely and max estimates, here for a planned future state.

![Inputs tab showing a future state with a new control and its yearly cost](docs/screenshots/inputs.png)

**Results.** Headline figures, the current state against the future one, and what drives the loss.

![Results tab comparing the current and future state](docs/screenshots/results.png)

**Heatmap.** All saved scenarios by frequency and impact.

![Heatmap tab with a frequency and impact grid and a table of scenarios](docs/screenshots/heatmap.png)

---

## What it does

FAIR is an open international standard for quantifying information risk in
financial terms. Instead of "high / medium / low" heat colors, it asks you to
estimate the **frequency** of loss events and the **magnitude** of loss when
they occur, then propagates the uncertainty through a Monte Carlo simulation to
produce a defensible distribution of annual loss.

This tool models a scenario as:

- **Threat Event Frequency (TEF)** and **Vulnerability** — combined into a
  Poisson loss-event count per year.
- **Primary Loss** per event, plus a **Secondary Loss** that fires with
  probability `P(secondary)` (regulatory penalties, notification, reputation).
- All four magnitudes are **PERT** (modified-Beta) distributions defined by a
  min / most-likely / max estimate and a concentration parameter λ.

It then reports Annualized Loss Expectancy (ALE), Value-at-Risk (VaR95), the
probability of any loss in the horizon, a percentile ladder, and a Spearman
rank-correlation sensitivity tornado — and turns those numbers into
audience-tailored briefings for executives and practitioners.

---

## Requirements

- **Go 1.26+** to build.
- A modern terminal to run. iTerm2 with a Nerd Font renders the braille/block
  charts most crisply.

---

## Quick start

```bash
cd fairtui-go
go run .
```

### Build a standalone binary

```bash
cd fairtui-go
make build       # → ./fairtui  (no Go runtime needed afterwards)
./fairtui
```

or use the bundled script:

```bash
cd fairtui-go
./build.sh
./fairtui
```

### macOS: double-click to launch

1. Open the `fairtui-go` folder in Finder.
2. Double-click **`run.command`** (builds on first launch, then runs).
   - If macOS blocks it: right-click → **Open** → confirm.
   - If double-click does nothing: run `chmod +x run.command` once in Terminal.

### Cross-compile for any platform

```bash
cd fairtui-go
GOOS=darwin  GOARCH=arm64 go build -o fairtui-mac-arm64 .   # Apple Silicon
GOOS=darwin  GOARCH=amd64 go build -o fairtui-mac-intel .   # Intel Mac
GOOS=linux   GOARCH=amd64 go build -o fairtui-linux .
GOOS=windows GOARCH=amd64 go build -o fairtui.exe .
```

---

## Using the application

The interface is organized into tabs. Your scenarios are saved automatically as
JSON files under `~/.fairtui/scenarios/` — one reloadable file per scenario, so
your work persists between sessions and you can keep a register of many risks.
The file name identifies the scenario, so a copied file is a separate one. Files
with values the simulation cannot run are listed on the Register tab with the
reason and are left unchanged.

### Tabs

| Tab | What it's for |
| --- | --- |
| **Register** | Landing screen — a searchable list of saved scenarios with their ALE. Create, rename, open, and delete scenarios here. |
| **Scenario** | Asset, threat community, horizon, owner, review date, narrative, and a readiness checklist. Press `enter` on the review date for a calendar, from three years back to one year ahead, or on the asset kind or threat community for a list to pick from (`/` searches its categories; for the threat community you can also type your own). On the regulated, motive and controls tags, enter opens a list to tick; type to filter it or to add your own tag. Your own values open a form for their type, description and reference; `ctrl+e` edits one and `ctrl+d` deletes it. They are kept in `~/.fairtui/reference-data/`. In the narrative, `shift+enter` starts a new line and `enter` saves; if your terminal sends the same key for both, use `ctrl+j`. |
| **Inputs** | PERT min/mode/max for TEF, Vulnerability, Primary & Secondary loss, plus `P(secondary)` and PERT concentration λ. |
| **Simulate** | Run the Monte Carlo; read the annual-loss histogram and the loss-exceedance curve (LEC) with P10/P50/Mean/P95 markers. |
| **Results** | Headline ALE / VaR95 / P(zero-loss), a percentile ladder, and a Spearman-ρ sensitivity tornado. With a future state: ALE, VaR95 and P(any loss) for both states, the control's yearly cost, and the net benefit. |
| **Heatmap** | Your saved scenarios on a 4×4 frequency × impact grid, plus a table with min / most-likely / max loss per event and ALE. Positions come from each scenario's current estimates. |
| **Communication** | A brief for each of eight roles: CEO, CFO, COO, CIO, Director, Manager, Risk Analyst, and Control Owner. Each has the decision needed, the risk, key numbers, options, and confidence. Record the decision, its owner and due date, and your risk limit, then copy the brief or save it as Markdown in `~/.fairtui/briefings/`. |
| **Export** | Markdown report, JSON payload, and a CSV sample of the loss draws. |

### Keys

| Key | Action |
| --- | --- |
| `1`–`8` | jump to tab |
| `tab` / `shift+tab` | next / previous tab |
| `ctrl+r` | run Monte Carlo simulation |
| `ctrl+t` | cycle color theme (Mocha · Frappé · Tokyo Night · Latte) |
| `ctrl+e` | (Inputs tab) reset the estimates to the examples, or a future state to a copy of the current one; press twice to confirm |
| `f` | (Inputs tab) switch between the current state and a planned future state |
| `x` | (Inputs tab, future state) remove the future state; press twice to confirm |
| `↑` / `↓` | select a field (Inputs / Scenario tabs) or a role (Communication tab) · scroll elsewhere |
| `←` / `→` | step the selected value / cycle a choice |
| `enter` | edit / type an exact value · open a scenario (Register) |
| `space` | toggle a readiness checkbox (Scenario tab) |
| `a` / `e` / `c` / `s` | all roles or one · edit the decision and risk limits · copy · save (Communication tab) |
| `/` | search the register |
| `n` / `r` / `d` | new · rename · delete (Register tab; press `d` twice to confirm) |
| `?` | help overlay |
| `q` / `ctrl+c` | quit |

When typing a value on the **Inputs** tab you can use decimals or percentages
for frequency/vulnerability (`0.55` or `55%`) and money shorthand for loss
magnitudes (`280k`, `1.4M`).

---

## Testing

The project ships with a regression test suite covering the engine, data
defaults, persistence store, UI logic, and content/export builders.

```bash
cd fairtui-go
make test            # go test ./...
make test-verbose    # go test -v ./...
```

---

## Project layout

```
fair-tui/
  README.md            this file
  docs/screenshots/    images used above
  .gitignore
  fairtui-go/          the Go edition
    main.go            entry point (tea.NewProgram)
    go.mod
    Makefile           run · build · test targets
    engine/            PERT/Beta sampling, Monte Carlo, Spearman (stdlib only)
    data/              scenario, inputs, register, themes, shared types
    charts/            histogram, braille LEC, tornado, sparkline, PERT track
    content/           role briefs + export builders
      roles/           the wording of each role's brief, one YAML file per role
    reference-data/    lookup lists in YAML, built into the binary
    store/             JSON scenario persistence (~/.fairtui/scenarios)
    ui/                Bubble Tea model, update loop, and the tab views
    run.command        macOS double-click launcher
    build.sh           standalone-binary builder
```

The engine is import-clean and usable headless:

```go
import (
    "fmt"

    "fairtui/data"
    "fairtui/engine"
)

res := engine.RunMonteCarlo(data.DefaultInputs(), 20000)
fmt.Println(engine.FmtMoney(res.Stats.Mean))
```

---

## License

The asset kinds and motives in `fairtui-go/reference-data/asset-kind.yaml` and
`motive.yaml` are adapted from [VERIS](https://github.com/vz-risk/veris) and are licensed
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).

This project is provided as-is for risk-quantification and educational use.
