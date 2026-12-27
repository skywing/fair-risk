package charts

import (
	"sort"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/charmbracelet/x/ansi"

	"fairtui/data"
	"fairtui/engine"
)

// Risk is one saved scenario as the heatmap tab shows it.
type Risk struct {
	Name, Owner string
	Inputs      data.Inputs
}

// Each band starts at its edge: a value equal to an edge is in the higher band.
var (
	freqBands   = []string{"Rare", "Unlikely", "Possible", "Likely"}
	freqEdges   = []float64{0.1, 1, 10} // loss events a year
	impactBands = []string{"Minor", "Moderate", "Major", "Severe"}
	impactEdges = []float64{100e3, 1e6, 10e6} // average loss per event
)

const bandKey = "events/yr  Rare <0.1 · Unlikely 0.1–1 · Possible 1–10 · Likely 10+\n" +
	"$/event    Minor <100k · Moderate 100k–1M · Major 1M–10M · Severe 10M+"

func band(v float64, edges []float64) int {
	v *= 1 + 1e-9 // averaging estimates of 0.1 gives slightly less than 0.1
	b := 0
	for b < len(edges) && v >= edges[b] {
		b++
	}
	return b
}

// byALE orders risks by ALE, highest first. A risk's position here is its
// number in both the grid and the table.
func byALE(risks []Risk) []Risk {
	out := append([]Risk(nil), risks...)
	sort.SliceStable(out, func(a, b int) bool {
		return engine.ExactALE(out[a].Inputs) > engine.ExactALE(out[b].Inputs)
	})
	return out
}

// Heatmap renders the 4×4 frequency × impact grid, width columns wide. Cells
// hold risk numbers.
func Heatmap(risks []Risk, width int, pal map[string]string) string {
	bandColors := []string{pal["green"], pal["yellow"], pal["peach"], pal["red"]}
	cellColor := func(f, i int) string {
		score := f + i
		switch {
		case score <= 1:
			return bandColors[0]
		case score <= 3:
			return bandColors[1]
		case score <= 4:
			return bandColors[2]
		default:
			return bandColors[3]
		}
	}
	// grid[row][col]; row 0 = Severe (top), col 0 = Rare (left)
	grid := make([][]string, 4)
	for r := range grid {
		grid[r] = make([]string, 4)
	}
	var count [4][4]int
	for i, rk := range byALE(risks) {
		f := band(engine.LossEventFrequency(rk.Inputs), freqEdges)
		row := 3 - band(engine.LossPerEvent(rk.Inputs), impactEdges)
		if n := count[row][f]; n > 0 {
			sep := " "
			if n%3 == 0 { // three numbers to a line
				sep = "\n"
			}
			grid[row][f] += sep
		}
		grid[row][f] += strconv.Itoa(i + 1)
		count[row][f]++
	}

	headers := append([]string{"impact ╲ freq"}, freqBands...)
	var rows [][]string
	for r := 0; r < 4; r++ {
		row := []string{impactBands[3-r]}
		for c := 0; c < 4; c++ {
			v := grid[r][c]
			if v == "" {
				v = "·"
			}
			row = append(row, v)
		}
		rows = append(rows, row)
	}

	labelW := lipgloss.Width(headers[0]) + 2
	free := width - labelW - 6 // six border lines; the frequency bands share the rest
	colW := func(c int) int {
		if c == 0 {
			return labelW
		}
		w := free / 4
		if c <= free%4 {
			w++
		}
		return max(w, 10) // room for "Unlikely"
	}

	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color(pal["surface2"]))).
		Headers(headers...).
		Rows(rows...).
		StyleFunc(func(row, c int) lipgloss.Style {
			st := lipgloss.NewStyle().Padding(0, 1).Width(colW(c)).Align(lipgloss.Center)
			if row == table.HeaderRow {
				return st.Foreground(lipgloss.Color(pal["subtext"])).Bold(true)
			}
			if c == 0 {
				return st.Foreground(lipgloss.Color(pal["subtext"])).Bold(true).Align(lipgloss.Right)
			}
			impact := 3 - row
			freq := c - 1
			if grid[row][freq] == "" {
				return st.Foreground(lipgloss.Color(pal["overlay"]))
			}
			return st.Foreground(lipgloss.Color(cellColor(freq, impact))).Bold(true)
		})

	legend := strings.Join([]string{
		col(pal["green"], "● low"), col(pal["yellow"], "● mod"),
		col(pal["peach"], "● high"), col(pal["red"], "● critical"),
	}, "  ")
	return t.Render() + "\n" + col(pal["subtext"], "risk: ") + legend + "\n" + col(pal["overlay"], bandKey)
}

// RegisterTable lists the risks by ALE, highest first, in a table width columns
// wide. Min, most likely and max are the loss per event, with secondary loss
// weighted by its probability.
func RegisterTable(risks []Risk, width int, pal map[string]string) string {
	headers := []string{"#", "risk", "min", "most likely", "max", "ALE", "owner"}
	var rows [][]string
	for i, r := range byALE(risks) {
		in := r.Inputs
		rows = append(rows, []string{
			strconv.Itoa(i + 1), r.Name,
			engine.FmtMoney(in.Primary.Min + in.PSE*in.Secondary.Min),
			engine.FmtMoney(in.Primary.Mode + in.PSE*in.Secondary.Mode),
			engine.FmtMoney(in.Primary.Max + in.PSE*in.Secondary.Max),
			engine.FmtMoney(engine.ExactALE(in)),
			r.Owner,
		})
	}
	widths := registerWidths(headers, rows, width)
	headers = headers[:len(widths)]
	for i, row := range rows {
		row = row[:len(widths)]
		for _, c := range []int{1, 6} { // the risk and its owner
			if c < len(row) {
				row[c] = ansi.Truncate(row[c], widths[c]-2, "…")
			}
		}
		rows[i] = row
	}
	colColor := []string{
		pal["mauve"], pal["text"], pal["green"], pal["blue"],
		pal["maroon"], pal["peach"], pal["subtext"],
	}
	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color(pal["surface1"]))).
		Headers(headers...).
		Rows(rows...).
		StyleFunc(func(row, c int) lipgloss.Style {
			st := lipgloss.NewStyle().Padding(0, 1).Width(widths[c])
			if c >= 2 && c <= 5 {
				st = st.Align(lipgloss.Right)
			}
			if row == table.HeaderRow {
				return st.Foreground(lipgloss.Color(pal["overlay"])).Bold(true)
			}
			color := pal["text"]
			if c < len(colColor) {
				color = colColor[c]
			}
			st = st.Foreground(lipgloss.Color(color))
			if c == 5 {
				st = st.Bold(true)
			}
			return st
		})
	return t.Render()
}

// registerWidths fits the columns, with their padding, into width. The risk and
// the owner get the room their text needs if there is enough, and what is left is
// shared by all columns but the number. There is no owner column when the risk
// would get too little.
func registerWidths(headers []string, rows [][]string, width int) []int {
	const risk, owner = 1, 6
	const minRisk, minOwner = 20, 14
	w := make([]int, len(headers))
	for c, h := range headers {
		w[c] = ansi.StringWidth(h) + 2
		for _, row := range rows {
			w[c] = max(w[c], ansi.StringWidth(row[c])+2)
		}
	}
	free := func() int { // what the other columns and the border lines leave
		n := width - len(w) - 1
		for c, cw := range w {
			if c != risk && c != owner {
				n -= cw
			}
		}
		return n
	}
	if free() < minRisk+minOwner+4 {
		w = w[:owner]
		w[risk] = max(min(w[risk], free()), 14)
	} else {
		w[owner] = min(w[owner], max(minOwner+2, free()-w[risk]))
		w[risk] = min(w[risk], free()-w[owner])
	}
	extra := width - len(w) - 1
	for _, cw := range w {
		extra -= cw
	}
	for c := 1; extra > 0; c = c%(len(w)-1) + 1 {
		w[c]++
		extra--
	}
	return w
}
