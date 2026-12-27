# FAIR TUI

A terminal application for **FAIR** (Factor Analysis of Information Risk)
cyber-risk quantification. Define a loss scenario, calibrate your estimates,
run a Monte Carlo simulation, and read the results as live Unicode charts —
loss-exceedance curve, annual-loss histogram, sensitivity tornado, and a 4×4
risk heat-map — entirely in your terminal. Then hand each stakeholder a brief
written for their role.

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

**Scenario.** The asset, the threat, the controls in place, and the story behind the numbers.

![Scenario tab with asset, threat, narrative and readiness checklist](docs/screenshots/scenario.png)

**Inputs.** Min, most likely and max estimates, here for a planned future state.

![Inputs tab showing a future state with a new control and its yearly cost](docs/screenshots/inputs.png)

**Results.** Headline figures, the current state against the future one, and what drives the loss.

![Results tab comparing the current and future state](docs/screenshots/results.png)

**Heatmap.** All saved scenarios by frequency and impact.

![Heatmap tab with a frequency and impact grid and a table of scenarios](docs/screenshots/heatmap.png)

**Communication.** A brief for each role, with the decision needed, options and your risk limit.

![Communication tab showing the CEO brief beside the list of eight roles](docs/screenshots/communication.png)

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
- All four factors are **PERT** (modified-Beta) distributions defined by a
  min / most-likely / max estimate and a concentration parameter λ.

It then reports Annualized Loss Expectancy (ALE), Value-at-Risk (VaR95), the
probability of any loss in a year, a percentile ladder, and a Spearman
rank-correlation sensitivity tornado.

To weigh up a new control, add a planned **future state** with its own estimates
and yearly cost. The app compares it with the current state and shows the net
benefit.

To act on the result, set a **risk limit**, the average yearly loss you accept,
and record the decision needed. The app then writes a brief for each of eight
roles, from the CEO to the control owner.

---

## Download

Get the file for your computer from the
[latest release](https://github.com/skywing/fair-risk/releases/latest). There are
files for macOS (Apple Silicon and Intel), Linux (AMD64 and ARM64) and Windows
(AMD64). You don't need Go.

On macOS or Linux, unpack the file and start the app in a terminal. For example,
on a Mac with Apple Silicon:

```bash
tar xzf fairtui-*-macos-arm64.tar.gz
./fairtui-*-macos-arm64/fairtui
```

On Windows, unzip the file and run `fairtui.exe` in Windows Terminal.

The files are not signed, so macOS or Windows may block the first start. The
release page explains how to allow it.

---

## Requirements

- **Go 1.26+**, only to build the app yourself.
- A modern terminal to run. iTerm2 with a Nerd Font renders the braille/block
  charts most crisply.
- On Linux, copying a brief needs `wl-copy`, `xclip` or `xsel`. Saving one works
  without them.

---

## Run from source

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
2. Double-click **`run.command`** (builds the current code, then runs).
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

Everything you create stays in `~/.fairtui/` on your computer:

| Path | Contents |
| --- | --- |
| `scenarios/` | your scenarios, one JSON file each |
| `reference-data/` | your own values for the lookup lists |
| `settings.yaml` | the risk limit for every scenario |
| `briefings/` | the briefs you saved as Markdown |

### Tabs

| Tab | What it's for |
| --- | --- |
| **Register** | Landing screen — a searchable list of saved scenarios with their ALE. Create, rename, open, and delete scenarios here. |
| **Scenario** | Asset, threat community, horizon, owner, review date, narrative, and a readiness checklist. Press `enter` on the review date for a calendar, from three years back to one year ahead, or on the asset kind or threat community for a list to pick from (`/` searches its categories; for the threat community you can also type your own). On the regulated, motive and controls tags, enter opens a list to tick; type to filter it or to add your own tag. Your own values open a form for their type, description and reference; `ctrl+e` edits one and `ctrl+d` deletes it. They are kept in `~/.fairtui/reference-data/`. In the narrative, `shift+enter` starts a new line and `enter` saves; if your terminal sends the same key for both, use `ctrl+j`. |
| **Inputs** | PERT min/mode/max for TEF, Vulnerability, Primary & Secondary loss, plus `P(secondary)` and PERT concentration λ. Press `f` to plan a future state with a new control and its yearly cost. |
| **Simulate** | Run the Monte Carlo; read the annual-loss histogram and the loss-exceedance curve (LEC) with P10/P50/Mean/P95 markers. |
| **Results** | Headline ALE / VaR95 / P(zero-loss), a percentile ladder, and a Spearman-ρ sensitivity tornado. With a future state: ALE, VaR95 and P(any loss) for both states, the control's yearly cost, and the net benefit. |
| **Heatmap** | Your saved scenarios on a 4×4 frequency × impact grid, plus a table with min / most-likely / max loss per event and ALE. Positions come from each scenario's current estimates. |
| **Communication** | A brief for each of eight roles: CEO, CFO, COO, CIO, Director, Manager, Risk Analyst, and Control Owner. Each has the decision needed, the risk, key numbers, options, and confidence. Record the decision, its owner and due date, and a risk limit for this scenario or for every scenario, then copy the brief or save it as Markdown in `~/.fairtui/briefings/`. |
| **Export** | A preview of the results as a Markdown report, a JSON payload, and a CSV sample of the loss draws. |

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
| `pgup` / `pgdn` | scroll a page |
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

### Changing the wording of the briefs

Each role's brief is a YAML file in `fairtui-go/content/roles/`, and the text they
share is in `common.tmpl`. Edit a file to change its wording, or add a file to add
a role. The files are built into the app, so build it again afterwards.

---

## Testing

The project ships with a regression test suite covering the engine, data
defaults, persistence store, UI logic, and content/export builders.

```bash
cd fairtui-go
make sample          # open 100 made-up scenarios (see below)
make test            # go test ./...
make test-verbose    # go test -v ./...
```

### Sample data

`make sample` opens the app with 100 made-up scenarios for a bank with cards,
wealth, trading and insurance. They cover fraud, cyber attacks, outages, data
leaks, insiders, suppliers, AI, models and physical events, and 54 of them have
a planned control to compare. The figures are invented for practice and are not
industry benchmarks.

The downloads from v1.0.2 on include the same scenarios in a `sample` folder. On
macOS or Linux, open them from the unpacked folder with `HOME="$PWD/sample" ./fairtui`.

With `make sample`, the sample is kept in `fairtui-go/sample-data/home/`, apart from your own
scenarios. Delete that folder to start again. The scenarios come from
`fairtui-go/sample-data/financial.txt`.

---

## Project layout

```
fair-tui/
  README.md            this file
  docs/screenshots/    images used above
  LICENSE              MIT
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
    sample-data/       100 made-up scenarios and the program that writes them
    store/             scenarios, own lookup values, settings and saved briefs (~/.fairtui)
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

FAIR TUI is released under the [MIT License](LICENSE).

The asset kinds and motives in `fairtui-go/reference-data/asset-kind.yaml` and
`motive.yaml` are the exception. They are adapted from
[VERIS](https://github.com/vz-risk/veris) and stay under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).
