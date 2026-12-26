// Package charts renders ASCII/Unicode charts as styled strings using Lip Gloss.
package charts

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"fairtui/engine"
)

var (
	vBlocks = []string{" ", "▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"}
	hBlocks = []string{" ", "▏", "▎", "▍", "▌", "▋", "▊", "▉", "█"}
	spark   = []string{"▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"}
)

func col(hex, s string) string {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(hex)).Render(s)
}

func boldCol(hex, s string) string {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(hex)).Bold(true).Render(s)
}

// CPoint is an (x, y) coordinate for the braille plotter.
type CPoint struct{ X, Y float64 }

// Marker is a labeled vertical guide on the LEC.
type Marker struct {
	X            float64
	Label, Color string
}

// Histogram renders a vertical eighth-block bar chart.
func Histogram(data []int, height int, color string) string {
	mx := 1
	for _, v := range data {
		if v > mx {
			mx = v
		}
	}
	var b strings.Builder
	for r := 0; r < height; r++ {
		var line strings.Builder
		for c := 0; c < len(data); c++ {
			eighths := int(float64(data[c]) / float64(mx) * float64(height) * 8)
			fromBottom := (height - 1 - r) * 8
			here := eighths - fromBottom
			if here < 0 {
				here = 0
			}
			if here > 8 {
				here = 8
			}
			line.WriteString(vBlocks[here])
		}
		b.WriteString(col(color, line.String()))
		if r < height-1 {
			b.WriteString("\n")
		}
	}
	return b.String()
}

// HBar renders a single horizontal bar over a faint track.
func HBar(value, mx float64, width int, color, track string) string {
	eighths := 0
	if mx > 0 {
		eighths = int(value / mx * float64(width) * 8)
	}
	var s strings.Builder
	filled := 0
	for i := 0; i < width; i++ {
		here := eighths - i*8
		if here < 0 {
			here = 0
		}
		if here > 8 {
			here = 8
		}
		if here > 0 {
			filled++
		}
		s.WriteString(hBlocks[here])
	}
	full := []rune(s.String())
	return col(color, string(full[:filled])) + col(track, strings.Repeat("░", width-filled))
}

// Tornado renders centered sensitivity bars.
func Tornado(rows []engine.SensRow, width int, color, alt, track string) string {
	maxAbs := 0.01
	for _, r := range rows {
		if a := abs(r.Corr); a > maxAbs {
			maxAbs = a
		}
	}
	half := width / 2
	bar := func(c float64) string {
		length := int(abs(c) / maxAbs * float64(half) * 8)
		var sb strings.Builder
		for i := 0; i < half; i++ {
			here := length - i*8
			if here < 0 {
				here = 0
			}
			if here > 8 {
				here = 8
			}
			sb.WriteString(hBlocks[here])
		}
		return sb.String()
	}
	var b strings.Builder
	for _, r := range rows {
		positive := r.Corr >= 0
		c := color
		if !positive {
			c = alt
		}
		bs := bar(r.Corr)
		b.WriteString(boldCol("#cdd6f4", pad(r.Name, 16)))
		if positive {
			b.WriteString(col(track, strings.Repeat(" ", half)))
			b.WriteString(col("#888888", "┃"))
			b.WriteString(col(c, padRight(bs, half)))
		} else {
			b.WriteString(col(c, padLeft(reverse(bs), half)))
			b.WriteString(col("#888888", "┃"))
			b.WriteString(col(track, strings.Repeat(" ", half)))
		}
		sign := "+"
		if r.Corr < 0 {
			sign = ""
		}
		b.WriteString(col(c, fmt.Sprintf(" %s%.2f", sign, r.Corr)))
		b.WriteString("\n")
	}
	return b.String()
}

// Sparkline renders a single-row trend.
func Sparkline(data []float64, width int, color string) string {
	if len(data) == 0 {
		return ""
	}
	mx := 1.0
	for _, v := range data {
		if v > mx {
			mx = v
		}
	}
	step := float64(len(data)) / float64(width)
	var s strings.Builder
	for i := 0; i < width; i++ {
		idx := int(float64(i) * step)
		if idx >= len(data) {
			idx = len(data) - 1
		}
		j := int(data[idx] / mx * 7)
		if j < 0 {
			j = 0
		}
		if j > 7 {
			j = 7
		}
		s.WriteString(spark[j])
	}
	return col(color, s.String())
}

// ProgressBar renders a filled bar.
func ProgressBar(value float64, width int, color string) string {
	fill := int(value * float64(width))
	if fill > width {
		fill = width
	}
	return col("#888888", "[") + col(color, strings.Repeat("█", fill)) +
		col("#45475a", strings.Repeat("░", width-fill)) +
		col("#888888", fmt.Sprintf("] %.0f%%", value*100))
}

// PertTrack renders a 2-line mini-distribution with a mode caret.
func PertTrack(mn, mode, mx float64, color string, width int) string {
	blocks := []string{"░", "▒", "▓", "█"}
	safeMax := mx
	if safeMax <= mn {
		safeMax = mn + 1e-9
	}
	rangeBefore := (mode - mn) / (safeMax - mn) * float64(width)
	rangeAfter := float64(width) - rangeBefore
	var track strings.Builder
	for i := 0; i < width; i++ {
		var pos float64
		if float64(i) < rangeBefore {
			pos = float64(i) / max(0.0001, rangeBefore)
		} else {
			pos = 1 - (float64(i)-rangeBefore)/max(0.0001, rangeAfter)
		}
		idx := int(pos*3 + 0.5)
		if idx < 0 {
			idx = 0
		}
		if idx > 3 {
			idx = 3
		}
		track.WriteString(blocks[idx])
	}
	modePos := int(rangeBefore + 0.5)
	if modePos < 0 {
		modePos = 0
	}
	if modePos > width-1 {
		modePos = width - 1
	}
	caret := strings.Repeat(" ", modePos) + "▲" + strings.Repeat(" ", width-modePos-1)
	return col(color, track.String()) + "\n" + col(color, caret)
}

// ── braille line plot (LEC) ──────────────────────────────────────────────────

var dot = [4][2]int{{0x01, 0x08}, {0x02, 0x10}, {0x04, 0x20}, {0x40, 0x80}}

// BrailleLine renders a 2×4 sub-resolution line chart with axis labels + markers.
func BrailleLine(points []CPoint, width, height int, color string,
	xTicks, yTicks []string, xLabel, yLabel string, markers []Marker,
	textColor, muted string) string {

	if len(points) < 2 {
		return col(muted, "no data")
	}
	xMin, xMax := points[0].X, points[0].X
	yMin, yMax := points[0].Y, points[0].Y
	for _, p := range points {
		xMin = min(xMin, p.X)
		xMax = max(xMax, p.X)
		yMin = min(yMin, p.Y)
		yMax = max(yMax, p.Y)
	}
	subW := width * 2
	subH := height * 4
	cells := make([][]int, height)
	for i := range cells {
		cells[i] = make([]int, width)
	}
	plot := func(x, y int) {
		if x < 0 || x >= subW || y < 0 || y >= subH {
			return
		}
		cells[y/4][x/2] |= dot[y%4][x%2]
	}
	toSub := func(p CPoint) (float64, float64) {
		dx := xMax - xMin
		if dx == 0 {
			dx = 1
		}
		dy := yMax - yMin
		if dy == 0 {
			dy = 1
		}
		sx := (p.X - xMin) / dx * float64(subW-1)
		sy := float64(subH-1) - (p.Y-yMin)/dy*float64(subH-1)
		return sx, sy
	}
	for i := 0; i < len(points)-1; i++ {
		x0f, y0f := toSub(points[i])
		x1f, y1f := toSub(points[i+1])
		X0, Y0 := int(x0f+0.5), int(y0f+0.5)
		X1, Y1 := int(x1f+0.5), int(y1f+0.5)
		dx := absi(X1 - X0)
		sx := -1
		if X0 < X1 {
			sx = 1
		}
		dy := -absi(Y1 - Y0)
		sy := -1
		if Y0 < Y1 {
			sy = 1
		}
		err := dx + dy
		for {
			plot(X0, Y0)
			if X0 == X1 && Y0 == Y1 {
				break
			}
			e2 := 2 * err
			if e2 >= dy {
				err += dy
				X0 += sx
			}
			if e2 <= dx {
				err += dx
				Y0 += sy
			}
		}
	}
	glyphRows := make([]string, height)
	for r := 0; r < height; r++ {
		var sb strings.Builder
		for c := 0; c < width; c++ {
			sb.WriteRune(rune(0x2800 + cells[r][c]))
		}
		glyphRows[r] = sb.String()
	}

	yLabW := 0
	for _, t := range yTicks {
		if len(t) > yLabW {
			yLabW = len(t)
		}
	}
	yForRow := map[int]string{}
	if len(yTicks) > 1 {
		for i, t := range yTicks {
			row := int(float64(i) / float64(len(yTicks)-1) * float64(height-1))
			yForRow[row] = t
		}
	} else if len(yTicks) == 1 {
		yForRow[0] = yTicks[0]
	}

	pad := strings.Repeat(" ", yLabW+1)
	var b strings.Builder
	for r := 0; r < height; r++ {
		lab := yForRow[r]
		b.WriteString(col(muted, padLeft(lab, yLabW)+" "))
		b.WriteString(col(color, glyphRows[r]))
		b.WriteString("\n")
	}
	if len(xTicks) > 0 {
		b.WriteString(pad)
		b.WriteString(col(muted, spread(xTicks, width)))
		b.WriteString("\n")
	}
	if len(markers) > 0 {
		xSpan := xMax - xMin
		if xSpan == 0 {
			xSpan = 1
		}
		type pm struct {
			col          int
			label, color string
		}
		var ms []pm
		for _, m := range markers {
			if m.X < xMin || m.X > xMax {
				continue
			}
			c := int((m.X - xMin) / xSpan * float64(width-1))
			ms = append(ms, pm{c, m.Label, m.Color})
		}
		// pip row
		pip := make([]rune, width)
		for i := range pip {
			pip[i] = ' '
		}
		for _, m := range ms {
			if m.col >= 0 && m.col < width {
				pip[m.col] = '│'
			}
		}
		b.WriteString(pad)
		b.WriteString(col(muted, string(pip)))
		b.WriteString("\n")
		// labels
		b.WriteString(pad)
		cursor := 0
		for _, m := range ms {
			c := m.col
			if c < cursor {
				c = cursor
			}
			if c > width-len(m.label) {
				c = width - len(m.label)
				if c < cursor {
					c = cursor
				}
			}
			b.WriteString(strings.Repeat(" ", c-cursor))
			b.WriteString(boldCol(m.color, m.label))
			cursor = c + len(m.label) + 1
		}
		b.WriteString("\n")
	}
	if xLabel != "" {
		b.WriteString(pad)
		b.WriteString(col(textColor, center(xLabel, width)))
		b.WriteString("\n")
	}
	if yLabel != "" {
		b.WriteString(col(muted, "↕ "+yLabel))
	}
	return b.String()
}

// ── small helpers ────────────────────────────────────────────────────────────

func spread(ticks []string, width int) string {
	if len(ticks) == 0 {
		return ""
	}
	if len(ticks) == 1 {
		return ticks[0]
	}
	total := width
	for _, t := range ticks {
		total += len(t)
	}
	line := make([]rune, total)
	for i := range line {
		line[i] = ' '
	}
	for i, t := range ticks {
		var pos int
		switch i {
		case 0:
			pos = 0
		case len(ticks) - 1:
			pos = width - len(t)
		default:
			pos = int(float64(i)/float64(len(ticks)-1)*float64(width)) - len(t)/2
		}
		if pos < 0 {
			pos = 0
		}
		if pos > len(line)-len(t) {
			pos = len(line) - len(t)
		}
		for j, r := range t {
			if pos+j < len(line) {
				line[pos+j] = r
			}
		}
	}
	return strings.TrimRight(string(line), " ")
}

func reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

func pad(s string, n int) string { return padRight(s, n) }

// padRight and padLeft count characters, not bytes: block glyphs are 3 bytes each.
func padRight(s string, n int) string {
	r := []rune(s)
	if len(r) >= n {
		return string(r[:n])
	}
	return s + strings.Repeat(" ", n-len(r))
}
func padLeft(s string, n int) string {
	w := len([]rune(s))
	if w >= n {
		return s
	}
	return strings.Repeat(" ", n-w) + s
}
func center(s string, n int) string {
	if len(s) >= n {
		return s
	}
	left := (n - len(s)) / 2
	return strings.Repeat(" ", left) + s
}
func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
func absi(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
