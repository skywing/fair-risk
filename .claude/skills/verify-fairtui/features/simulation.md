# Simulation and results

Running the Monte Carlo draws the loss histogram and exceedance curve on Simulate, and the headline figures, percentiles, and sensitivity tornado on Results.

## Sub-features

- `sim-run` runs 20,000 iterations and switches to Simulate.
- `sim-charts` draws the histogram and the loss exceedance curve.
- `sim-results` shows ALE, VaR95, P(zero loss), percentiles, and the tornado.
- `sim-persist` saves the summary and shows ALE in the register.

## How to get to it (user POV)

- Press `Ctrl+R` from any tab. Press `4` for Simulate and `5` for Results.

## Driving it with fv

Preconditions: baseline. The launch run used 20,000 iterations.

- **Before.** `$FV keys $RUN 4`, `$FV wait $RUN "iterations   20,000"`, `$FV shot $RUN sim-before`.
- **Run.** `$FV keys $RUN 1 C-r`, `$FV wait $RUN "iterations   20,000" 20`. The app switches to Simulate itself.
- **Charts.** `$FV wait $RUN "loss exceedance curve"`, `$FV wait $RUN "Loss Exceeded"`, `$FV shot $RUN sim-after`. Read the shot: histogram bars, a falling curve, and P10/P50/Mean/P95 markers.
- **Results.** `$FV keys $RUN 5`, `$FV wait $RUN "of 20,000"`, `$FV wait $RUN "Vulnerability"`, `$FV shot $RUN sim-results`. Percentiles run from max at the top down to min, and all four factors are in the tornado.
- **Saved.** `$FV waitstore $RUN insider-exfil-2026 '"n": 20000'`, `$FV snapstore $RUN sim-store`. The stored `mean` and `p95` match the footer `ALE=` and `VaR95=`.
- **Register.** `$FV keys $RUN 1`, `$FV wait $RUN "saved ·"`, `$FV shot $RUN sim-register`. The ALE column equals the footer ALE.

## Gotchas

- Numbers differ on every run. With the seeded inputs most years have zero loss, so P10 and P50 are normally `$0`.
- Launching and opening a scenario rerun the simulation and overwrite the saved summary, so its numbers move slightly. The modified time does not change.
- In a short terminal the curve is below the fold. Scroll with Down or PageDown.
