package portfolio

import (
	"fmt"
	"strings"
	"text/tabwriter"
	"unicode/utf8"
)

const (
	maxFocusTasks   = 5
	maxFocusRunes   = 70
	compactTimeForm = "2006-01-02T15:04"
	tableTimeForm   = "2006-01-02 15:04"
)

// RenderCompact returns one key:value line per project, for agents.
func RenderCompact(p *Portfolio) string {
	lines := []string{fmt.Sprintf("PORTFOLIO:%d projects | %d active | %d open tasks",
		len(p.Projects), len(p.Active()), p.OpenTaskCount())}

	for _, s := range p.Active() {
		fields := []string{
			"PRJ:" + s.Name,
			fmt.Sprintf("TASKS:%d", len(s.OpenTasks)),
		}
		if !s.LastActivity.IsZero() {
			fields = append(fields, "LAST:"+s.LastActivity.Local().Format(compactTimeForm))
		}
		var open []string
		if s.OpenProposals > 0 {
			open = append(open, fmt.Sprintf("proposals=%d", s.OpenProposals))
		}
		if s.OpenRequests > 0 {
			open = append(open, fmt.Sprintf("requests=%d", s.OpenRequests))
		}
		if len(open) > 0 {
			fields = append(fields, "OPEN:"+strings.Join(open, ","))
		}
		fields = append(fields, "FOCUS:"+taskList(s.OpenTasks, " | "))
		if s.Objective != "" {
			fields = append(fields, "OBJ:"+oneLine(s.Objective))
		}
		if s.Next != "" {
			fields = append(fields, "NEXT:"+oneLine(s.Next))
		}
		lines = append(lines, strings.Join(fields, " "))
	}

	if idle := p.Idle(); len(idle) > 0 {
		lines = append(lines, "IDLE:"+strings.Join(names(idle), " | "))
	}
	return strings.Join(lines, "\n")
}

// Render returns a table for people.
func Render(p *Portfolio) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Portfolio: %d projects, %d active, %d open tasks\n",
		len(p.Projects), len(p.Active()), p.OpenTaskCount())

	if active := p.Active(); len(active) > 0 {
		b.WriteString("\n")
		w := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "PROJECT\tOPEN\tLAST ACTIVITY\tREVIEW\tFOCUS")
		for _, s := range active {
			last := "-"
			if !s.LastActivity.IsZero() {
				last = s.LastActivity.Local().Format(tableTimeForm)
			}
			fmt.Fprintf(w, "%s\t%d\t%s\t%s\t%s\n", s.Name, len(s.OpenTasks), last, reviewLabel(s), focusLabel(s))
		}
		w.Flush()
	}

	if idle := p.Idle(); len(idle) > 0 {
		fmt.Fprintf(&b, "\nIdle (no open tasks): %s\n", strings.Join(names(idle), ", "))
	}
	b.WriteString("\nLocal storage only; run `ctx sync` to include remote changes.")
	return b.String()
}

func reviewLabel(s ProjectSummary) string {
	var parts []string
	if s.OpenRequests > 0 {
		parts = append(parts, plural(s.OpenRequests, "request"))
	}
	if s.OpenProposals > 0 {
		parts = append(parts, plural(s.OpenProposals, "proposal"))
	}
	if len(parts) == 0 {
		return "-"
	}
	return strings.Join(parts, ", ")
}

func focusLabel(s ProjectSummary) string {
	if len(s.OpenTasks) == 1 && s.Objective != "" {
		return truncate(s.OpenTasks[0] + ": " + oneLine(s.Objective))
	}
	return truncate(taskList(s.OpenTasks, ", "))
}

func taskList(tasks []string, sep string) string {
	if len(tasks) <= maxFocusTasks {
		return strings.Join(tasks, sep)
	}
	return strings.Join(tasks[:maxFocusTasks], sep) + fmt.Sprintf("%s+%d more", sep, len(tasks)-maxFocusTasks)
}

func names(projects []ProjectSummary) []string {
	out := make([]string, 0, len(projects))
	for _, s := range projects {
		out = append(out, s.Name)
	}
	return out
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func truncate(s string) string {
	if utf8.RuneCountInString(s) <= maxFocusRunes {
		return s
	}
	r := []rune(s)
	return string(r[:maxFocusRunes-1]) + "…"
}
