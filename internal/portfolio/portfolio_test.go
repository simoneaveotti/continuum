package portfolio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"continuum/internal/setup"
)

type fixtureTask struct {
	status    string // "active" or "closed"
	artifacts map[string]string
}

// newStorage builds a throwaway Continuum storage with the given projects.
func newStorage(t *testing.T, projects map[string]map[string]fixtureTask) string {
	t.Helper()
	base := t.TempDir()
	t.Setenv("CONTINUUM_PATH", base)
	for project, tasks := range projects {
		projectDir := filepath.Join(base, "projects", project)
		if err := os.MkdirAll(projectDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(projectDir, "project.md"), []byte("# Project\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		for name, task := range tasks {
			taskDir := filepath.Join(projectDir, "tasks", name)
			if err := os.MkdirAll(taskDir, 0o755); err != nil {
				t.Fatal(err)
			}
			meta := `{"status":"` + task.status + `"}`
			if err := os.WriteFile(filepath.Join(taskDir, "task.json"), []byte(meta), 0o644); err != nil {
				t.Fatal(err)
			}
			for file, content := range task.artifacts {
				if err := os.WriteFile(filepath.Join(taskDir, file), []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	return base
}

const exportSnapshot = `# TASK SNAPSHOT

## Objective
Export CSV

## Next Step
Add test
`

const exportHandoff = `# TASK HANDOFF

## Objective
Export CSV reports

## What Was Done
- Added header test

## Next Recommended Step
- Fix header
`

func fixture(t *testing.T) {
	newStorage(t, map[string]map[string]fixtureTask{
		"alpha": {
			"export-csv": {status: "active", artifacts: map[string]string{
				"snapshot.20261201T090000Z.000000001aaaaaa.md": exportSnapshot,
				"handoff.20261205T100000Z.000000001bbbbbb.md":  exportHandoff,
				"request.20261204T100000Z.000000001cccccc.md":  "# TASK REQUEST\n\n## Request\nReview the parser\n",
			}},
			"old-work": {status: "closed", artifacts: map[string]string{
				"snapshot.20261210T080000Z.000000001dddddd.md": "# TASK SNAPSHOT\n\n## Objective\nDone\n",
			}},
		},
		"beta": {
			"api": {status: "active", artifacts: map[string]string{
				"snapshot.20261212T120000Z.000000001eeeeee.md": "# TASK SNAPSHOT\n\n## Objective\nShip API\n",
				"proposal.20261212T130000Z.000000001ffffff.md": "# TASK PROPOSAL\n\n## Proposal\nUse REST\n",
			}},
			"ui":   {status: "active", artifacts: map[string]string{}},
			"docs": {status: "active", artifacts: map[string]string{}},
		},
		"gamma": {
			"finished": {status: "closed", artifacts: map[string]string{
				"snapshot.20261101T080000Z.000000001aaaaaa.md": "# TASK SNAPSHOT\n",
			}},
		},
		"delta": {},
	})
}

func TestCollectSummarizesEveryProject(t *testing.T) {
	fixture(t)

	p, err := Collect()
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}

	var names []string
	for _, s := range p.Projects {
		names = append(names, s.Name)
	}
	// Active projects first, most recent activity first; then idle ones.
	if got := strings.Join(names, ","); got != "beta,alpha,gamma,delta" {
		t.Fatalf("project order = %s, want beta,alpha,gamma,delta", got)
	}

	alpha := p.Projects[1]
	if strings.Join(alpha.OpenTasks, ",") != "export-csv" {
		t.Errorf("alpha open tasks = %v", alpha.OpenTasks)
	}
	if alpha.OpenRequests != 1 || alpha.OpenProposals != 0 {
		t.Errorf("alpha requests/proposals = %d/%d, want 1/0", alpha.OpenRequests, alpha.OpenProposals)
	}
	// Closed tasks still count as activity.
	if want := time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC); !alpha.LastActivity.Equal(want) {
		t.Errorf("alpha last activity = %v, want %v", alpha.LastActivity, want)
	}
	// Single open task: objective and next step follow the snapshot/handoff rule.
	if alpha.Objective != "Export CSV reports" || alpha.Next != "Fix header" {
		t.Errorf("alpha objective/next = %q/%q", alpha.Objective, alpha.Next)
	}

	beta := p.Projects[0]
	if strings.Join(beta.OpenTasks, ",") != "api,docs,ui" {
		t.Errorf("beta open tasks = %v, want sorted api,docs,ui", beta.OpenTasks)
	}
	if beta.OpenProposals != 1 {
		t.Errorf("beta proposals = %d, want 1", beta.OpenProposals)
	}
	if beta.Objective != "" {
		t.Errorf("objective must only be shown for a single open task, got %q", beta.Objective)
	}

	if p.OpenTaskCount() != 4 || len(p.Active()) != 2 || len(p.Idle()) != 2 {
		t.Errorf("totals: open=%d active=%d idle=%d", p.OpenTaskCount(), len(p.Active()), len(p.Idle()))
	}
	if !p.Projects[3].LastActivity.IsZero() {
		t.Errorf("delta has no artifacts, last activity should be zero")
	}
}

func TestCollectDoesNotWriteToStorage(t *testing.T) {
	base := newStorage(t, map[string]map[string]fixtureTask{
		"alpha": {"t": {status: "active", artifacts: map[string]string{
			"snapshot.20261201T090000Z.000000001aaaaaa.md": exportSnapshot,
		}}},
	})
	before := treeListing(t, base)
	if _, err := Collect(); err != nil {
		t.Fatalf("Collect: %v", err)
	}
	if after := treeListing(t, base); after != before {
		t.Fatalf("storage changed:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

func treeListing(t *testing.T, base string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.Walk(base, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		b.WriteString(path + " " + info.ModTime().String() + "\n")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestCollectEmptyStorage(t *testing.T) {
	t.Setenv("CONTINUUM_PATH", t.TempDir())
	p, err := Collect()
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}
	if len(p.Projects) != 0 {
		t.Fatalf("expected no projects, got %d", len(p.Projects))
	}
	if out := RenderCompact(p); out != "PORTFOLIO:0 projects | 0 active | 0 open tasks" {
		t.Errorf("compact output = %q", out)
	}
}

func TestRenderCompact(t *testing.T) {
	fixture(t)
	p, err := Collect()
	if err != nil {
		t.Fatal(err)
	}
	out := RenderCompact(p)
	for _, want := range []string{
		"PORTFOLIO:4 projects | 2 active | 4 open tasks",
		"PRJ:beta TASKS:3 LAST:" + localStamp(2026, 12, 12, 13) + " OPEN:proposals=1 FOCUS:api | docs | ui",
		"PRJ:alpha TASKS:1 LAST:" + localStamp(2026, 12, 10, 8) + " OPEN:requests=1 FOCUS:export-csv OBJ:Export CSV reports NEXT:Fix header",
		"IDLE:gamma | delta",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("compact output missing %q\n%s", want, out)
		}
	}
}

func TestRenderTable(t *testing.T) {
	fixture(t)
	p, err := Collect()
	if err != nil {
		t.Fatal(err)
	}
	out := Render(p)
	for _, want := range []string{
		"Portfolio: 4 projects, 2 active, 4 open tasks",
		"PROJECT",
		"beta",
		"api, docs, ui",
		"1 proposal",
		"export-csv: Export CSV reports",
		"1 request",
		"Idle (no open tasks): gamma, delta",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("table output missing %q\n%s", want, out)
		}
	}
	// beta (most recent) is listed before alpha.
	if strings.Index(out, "beta") > strings.Index(out, "alpha") {
		t.Errorf("beta should precede alpha\n%s", out)
	}
}

func localStamp(year int, month time.Month, day, hour int) string {
	return time.Date(year, month, day, hour, 0, 0, 0, time.UTC).Local().Format("2006-01-02T15:04")
}

// Guard against fixtures drifting from the real task metadata format.
func TestFixtureMatchesTaskMetadata(t *testing.T) {
	newStorage(t, map[string]map[string]fixtureTask{"alpha": {"t": {status: "active"}}})
	projects, err := setup.ListProjects()
	if err != nil || len(projects) != 1 {
		t.Fatalf("ListProjects = %v, %v", projects, err)
	}
}

func TestClearedNextStepIsOmitted(t *testing.T) {
	newStorage(t, map[string]map[string]fixtureTask{
		"alpha": {"t": {status: "active", artifacts: map[string]string{
			"handoff.20261201T090000Z.000000001aaaaaa.md":  "# TASK HANDOFF\n\n## Objective\nExport CSV\n\n## Next Recommended Step\n- Fix header\n",
			"snapshot.20261202T090000Z.000000001bbbbbb.md": "# TASK SNAPSHOT\n\n## Next Step\nNone\n",
		}}},
	})
	p, err := Collect()
	if err != nil {
		t.Fatal(err)
	}
	if s := p.Projects[0]; s.Next != "" || s.Objective != "Export CSV" {
		t.Fatalf("objective/next = %q/%q, want Export CSV and no next step", s.Objective, s.Next)
	}
	if out := RenderCompact(p); strings.Contains(out, "NEXT:") {
		t.Fatalf("cleared next step rendered:\n%s", out)
	}
}
