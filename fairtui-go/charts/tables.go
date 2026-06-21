package charts

import (
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"

	"fairtui/data"
	"fairtui/engine"
)

var (
	freqBands   = []string{"Rare", "Unlikely", "Possible", "Likely"}
	impactBands = []string{"Minor", "Moderate", "Major", "Severe"}
)

// Heatmap renders the 4×4 frequency × impact register grid.
func Heatmap(register []data.RiskRow, pal map[string]string) string {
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
	for _, rk := range register {
		f := clampi(rk.Freq, 0, 3)
		im := clampi(rk.Impact, 0, 3)
		row := 3 - im
		if grid[row][f] == "" {
			grid[row][f] = rk.ID
		} else {
			grid[row][f] += "\n" + rk.ID
		}
	}

	headers := []string{"impact ╲ freq", "Rare", "Unlikely", "Possible", "Likely"}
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

	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color(pal["surface2"]))).
		Headers(headers...).
		Rows(rows...).
		StyleFunc(func(row, c int) lipgloss.Style {
			st := lipgloss.NewStyle().Padding(0, 1).Align(lipgloss.Center)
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
	return t.Render() + "\n" + col(pal["subtext"], "risk: ") + legend
}

// RegisterTable renders the risk register sorted by ALE descending.
func RegisterTable(register []data.RiskRow, pal map[string]string) string {
	rows := make([]data.RiskRow, len(register))
	copy(rows, register)
	sort.Slice(rows, func(a, b int) bool { return rows[a].ALE > rows[b].ALE })

	var data2 [][]string
	for _, r := range rows {
		data2 = append(data2, []string{
			r.ID, r.Name,
			engine.FmtMoney(r.Min), engine.FmtMoney(r.MostLikely),
			engine.FmtMoney(r.Max), engine.FmtMoney(r.ALE), r.Owner,
		})
	}
	colColor := []string{
		pal["mauve"], pal["text"], pal["green"], pal["blue"],
		pal["maroon"], pal["peach"], pal["subtext"],
	}
	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color(pal["surface1"]))).
		Headers("id", "risk", "min", "most likely", "max", "ALE", "owner").
		Rows(data2...).
		StyleFunc(func(row, c int) lipgloss.Style {
			st := lipgloss.NewStyle().Padding(0, 1)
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

func clampi(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
