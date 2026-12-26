package ui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// A review date can be this far from today.
const (
	yearsBack  = 3
	yearsAhead = 1
)

// calendar is the open date picker. Dates are midnight UTC, so adding days
// never meets a clock change.
type calendar struct {
	today, first, last time.Time
	day                time.Time // selected, always from first to last
}

// newCalendar starts on value, or on today when value is not a date.
func newCalendar(value string, today time.Time) *calendar {
	y, mo, d := today.Date()
	today = time.Date(y, mo, d, 0, 0, 0, 0, time.UTC)
	c := calendar{today: today, first: addMonths(today, -12*yearsBack), last: addMonths(today, 12*yearsAhead)}
	day, err := time.Parse(time.DateOnly, strings.TrimSpace(value))
	if err != nil {
		day = today
	}
	return c.on(day)
}

// on returns the calendar with day selected, or the nearest day allowed. It is
// a copy because older Models still point at c.
func (c calendar) on(day time.Time) *calendar {
	if day.Before(c.first) {
		day = c.first
	}
	if day.After(c.last) {
		day = c.last
	}
	c.day = day
	return &c
}

// addMonths keeps the day of the month, or uses the last day of a shorter month.
func addMonths(d time.Time, n int) time.Time {
	first := time.Date(d.Year(), d.Month()+time.Month(n), 1, 0, 0, 0, 0, time.UTC)
	return first.AddDate(0, 0, min(d.Day(), first.AddDate(0, 1, -1).Day())-1)
}

func (m Model) handleCalendarKey(k string) (tea.Model, tea.Cmd) {
	c := m.calendar
	switch k {
	case "left", "h":
		m.calendar = c.on(c.day.AddDate(0, 0, -1))
	case "right", "l":
		m.calendar = c.on(c.day.AddDate(0, 0, 1))
	case "up", "k":
		m.calendar = c.on(c.day.AddDate(0, 0, -7))
	case "down", "j":
		m.calendar = c.on(c.day.AddDate(0, 0, 7))
	case "[", "pgup":
		m.calendar = c.on(addMonths(c.day, -1))
	case "]", "pgdown":
		m.calendar = c.on(addMonths(c.day, 1))
	case "{":
		m.calendar = c.on(addMonths(c.day, -12))
	case "}":
		m.calendar = c.on(addMonths(c.day, 12))
	case "t":
		m.calendar = c.on(c.today)
	case "enter":
		return m.closeCalendar(c.day.Format(time.DateOnly))
	case "backspace":
		return m.closeCalendar("")
	case "esc":
		m.calendar = nil
	}
	return m, nil
}

func (m Model) closeCalendar(reviewed string) (tea.Model, tea.Cmd) {
	m.calendar = nil
	m.scenario.Reviewed = reviewed
	m.syncViewport()
	return m, m.persistCmd()
}

func (m Model) calendarView() string {
	pal, c := m.pal(), m.calendar
	lines := []string{
		m.fgb(pal["mauve"], c.day.Format("January 2006")),
		m.fg(pal["subtext"], "Su Mo Tu We Th Fr Sa"),
	}
	start := c.day.AddDate(0, 0, 1-c.day.Day())
	d := start.AddDate(0, 0, -int(start.Weekday()))
	for range 6 { // always six weeks, so the box does not change size
		var week []string
		for range 7 {
			s := fmt.Sprintf("%2d", d.Day())
			switch {
			case d.Month() != c.day.Month():
				s = "  "
			case d.Equal(c.day):
				s = m.selCell(s, true, "")
			case d.Before(c.first) || d.After(c.last):
				s = m.fg(pal["surface2"], s)
			case d.Equal(c.today):
				s = m.fgb(pal["green"], s)
			default:
				s = m.fg(pal["text"], s)
			}
			week = append(week, s)
			d = d.AddDate(0, 0, 1)
		}
		lines = append(lines, strings.Join(week, " "))
	}
	lines = append(lines,
		m.fg(pal["subtext"], c.first.Format(time.DateOnly)+" to "+c.last.Format(time.DateOnly)),
		m.fg(pal["overlay"], "←→ day · ↑↓ week · [ ] month · { } year"),
		m.fg(pal["overlay"], "t today · bksp clear · enter pick · esc cancel"))
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(pal["mauve"])).Padding(0, 1).
		Render(lipgloss.JoinVertical(lipgloss.Center, lines...))
}

// popup centers box over body, which is dimmed.
func (m Model) popup(body, box string) string {
	lines, boxLines := strings.Split(ansi.Strip(body), "\n"), strings.Split(box, "\n")
	w := lipgloss.Width(box)
	x, y := max(0, (m.width-w)/2), max(0, (len(lines)-len(boxLines))/2)
	dim := m.pal()["surface2"]
	for i, line := range lines {
		if i < y || i >= y+len(boxLines) {
			lines[i] = m.fg(dim, line)
			continue
		}
		left := ansi.Truncate(line, x, "")
		room := max(0, ansi.StringWidth(line)-x-w)
		right := []rune(strings.TrimPrefix(line, ansi.Truncate(line, x+w, "")))
		for ansi.StringWidth(string(right)) > room { // a wide character half under the box
			right = right[1:]
		}
		lines[i] = m.fg(dim, padR(left, x)) + boxLines[i-y] + m.fg(dim, padL(string(right), room))
	}
	return strings.Join(lines, "\n")
}
