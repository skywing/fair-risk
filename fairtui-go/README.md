# FAIR TUI · Go edition

A terminal user interface for **FAIR** (Factor Analysis of Information Risk)
cyber-risk quantification, built with [Bubble Tea](https://github.com/charmbracelet/bubbletea),
[Lip Gloss](https://github.com/charmbracelet/lipgloss), and
[Bubbles](https://github.com/charmbracelet/bubbles).

Define a loss scenario, calibrate PERT estimates, run a Monte Carlo simulation,
and read the results as Unicode charts — a loss-exceedance curve, annual-loss
histogram, sensitivity tornado, and a 4×4 risk heat-map — all in your terminal.

This is a Go port of the original HTML/React FAIR TUI. The Monte Carlo engine
depends only on the standard library; the charts and the UI use the Charm
libraries. **It compiles to a single static binary** — hand someone
one file and it runs, no runtime to install.

```
 ◆ FAIR   cyber risk quant   insider-exfil-2026  ·  CISO · L. Park   ● live
 ◆ scenario  ◇ inputs  ◈ simulate  ✦ results  ▦ heatmap  ✉ communication  ↗
╭─ ◆ run monte carlo ──────╮ ╭─ ◇ annual loss distribution ───────────────────╮
│ iterations   20,000      │ │ histogram · annual loss (truncated p99)        │
│ p95 tail     $4.80M      │ │ ▁▂▃▅▆▇█▇▆▅▄▃▂▂▁                                 │
│ p10  $0   p50  $0.78M    │ │ loss exceedance curve · P(loss > x)            │
│ mean $1.42M  p95 $4.80M  │ │ 100%⡏⠉⠒⠤⣀                                       │
╰──────────────────────────╯ ╰────────────────────────────────────────────────╯
```

---

## Run it

### Easiest on macOS: double-click

1. Open the `fairtui-go` folder in Finder.
2. Double-click **`run.command`** (builds the current code, then runs).
   - If macOS blocks it: right-click → **Open** → confirm.
   - If double-click does nothing: `chmod +x run.command` once in Terminal.

### From a terminal

```bash
cd fairtui-go
go run .
```

### Build a standalone binary

```bash
cd fairtui-go
./build.sh          # → ./fairtui  (no Go runtime needed afterwards)
./fairtui
```

Cross-compile for any platform without changing anything else:

```bash
GOOS=darwin  GOARCH=arm64 go build -o fairtui-mac-arm64 .   # Apple Silicon
GOOS=darwin  GOARCH=amd64 go build -o fairtui-mac-intel .   # Intel Mac
GOOS=linux   GOARCH=amd64 go build -o fairtui-linux .
GOOS=windows GOARCH=amd64 go build -o fairtui.exe .
```

**Requirements:** Go 1.26+ to build. A modern terminal to run; iTerm2 with a
Nerd Font renders the braille/block charts most crisply.

---

## Keys

| Key | Action |
| --- | --- |
| `1`–`8` | jump to tab |
| `tab` / `shift+tab` | next / previous tab |
| `ctrl+r` | run Monte Carlo simulation |
| `ctrl+t` | cycle color theme (Mocha · Frappé · Tokyo Night · Latte) |
| `ctrl+e` | (Inputs tab) reset the estimates to the examples, or a future state to a copy of the current one; press twice to confirm |
| `f` | (Inputs tab) switch between the current state and a planned future state |
| `x` | (Inputs tab, future state) remove the future state; press twice to confirm |
| `↑` / `↓` | (Inputs tab) select a field · scroll elsewhere |
| `←` / `→` | (Inputs tab) step the selected value |
| `enter` | (Inputs tab) type an exact value |
| `?` | help overlay |
| `q` / `ctrl+c` | quit |

On the **Inputs** tab, when typing a value you can use decimals or percentages
for frequency/vulnerability (`0.55` or `55%`) and money shorthand for loss
magnitudes (`280k`, `1.4M`).

---

## Tabs

- **Register** — saved scenarios with their ALE; create, search, open, rename, delete.
- **Scenario** — asset, threat community, horizon, readiness checklist.
- **Inputs** — PERT min/mode/max for TEF, Vulnerability, Primary & Secondary loss, plus `P(secondary)` and PERT concentration λ, each with a live mini-distribution.
- **Simulate** — run the Monte Carlo; watch convergence, then read the annual-loss histogram and the loss-exceedance curve (LEC) with P10/P50/Mean/P95 markers.
- **Results** — headline ALE / VaR95 / P(zero-loss), a percentile ladder, and a Spearman-ρ sensitivity tornado. With a future state: ALE, VaR95 and P(any loss) for both states, the control's yearly cost, and the net benefit.
- **Heatmap** — your saved scenarios on a 4×4 frequency × impact grid + a table with min / most-likely / max loss per event and ALE. Positions come from each scenario's current estimates.
- **Communication** — a foundation risk statement plus tailored briefings for CEO, CFO, COO, CIO, Director, Middle Management, Risk Analyst, and Control Owners.
- **Export** — Markdown report, JSON payload, CSV sample.

---

## Layout

```
fairtui-go/
  main.go              entry point (tea.NewProgram)
  go.mod
  engine/engine.go     PERT/Beta sampling, Monte Carlo, Spearman (stdlib)
  data/data.go         scenario, inputs, themes, shared types
  charts/charts.go     histogram, braille LEC, tornado, sparkline, PERT track
  charts/tables.go     heatmap grid + register table (lipgloss/table)
  content/content.go   communication cards + export builders
  ui/model.go          Bubble Tea model, update loop, input handling
  store/store.go       one JSON file per scenario (~/.fairtui/scenarios)
  ui/saver.go          background saves, in order
  ui/view.go           all tab views + chrome
  run.command          macOS double-click launcher
  build.sh             standalone-binary builder
```

The engine is import-clean and usable headless:

```go
import "fairtui/engine"
import "fairtui/data"

res := engine.RunMonteCarlo(data.DefaultInputs(), 20000)
fmt.Println(engine.FmtMoney(res.Stats.Mean))
```
