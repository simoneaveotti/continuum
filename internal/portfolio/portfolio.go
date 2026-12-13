// Package portfolio summarizes every project in a Continuum storage in one
// read-only view: open tasks, last activity, open review items and, for a
// project with a single open task, its objective and next step.
//
// It reads local storage only: no git pull, no writes. Run `ctx sync` first
// to include remote changes.
package portfolio

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	ctxpkg "continuum/internal/context"
	"continuum/internal/setup"
	"continuum/internal/task"
)

// ProjectSummary is one project's line in the portfolio.
type ProjectSummary struct {
	Name          string
	OpenTasks     []string  // sorted
	LastActivity  time.Time // newest artifact timestamp in any task; zero if none
	OpenProposals int
	OpenRequests  int
	// Objective and Next are filled only when the project has exactly one
	// open task, so the portfolio never invents a focus.
	Objective string
	Next      string
}

// Portfolio lists projects with open tasks first, then idle ones; each group
// is ordered by most recent activity.
type Portfolio struct {
	Projects []ProjectSummary
}

// Active returns the projects with at least one open task.
func (p *Portfolio) Active() []ProjectSummary {
	var out []ProjectSummary
	for _, s := range p.Projects {
		if len(s.OpenTasks) > 0 {
			out = append(out, s)
		}
	}
	return out
}

// Idle returns the projects without open tasks.
func (p *Portfolio) Idle() []ProjectSummary {
	var out []ProjectSummary
	for _, s := range p.Projects {
		if len(s.OpenTasks) == 0 {
			out = append(out, s)
		}
	}
	return out
}

// OpenTaskCount is the number of open tasks across all projects.
func (p *Portfolio) OpenTaskCount() int {
	n := 0
	for _, s := range p.Projects {
		n += len(s.OpenTasks)
	}
	return n
}

// Collect builds the portfolio from local storage.
func Collect() (*Portfolio, error) {
	projects, err := setup.ListProjects()
	if err != nil {
		return nil, err
	}
	p := &Portfolio{}
	for _, name := range projects {
		summary, err := summarizeProject(name)
		if err != nil {
			return nil, fmt.Errorf("project %q: %w", name, err)
		}
		p.Projects = append(p.Projects, summary)
	}
	sort.SliceStable(p.Projects, func(i, j int) bool {
		a, b := p.Projects[i], p.Projects[j]
		if (len(a.OpenTasks) > 0) != (len(b.OpenTasks) > 0) {
			return len(a.OpenTasks) > 0
		}
		if !a.LastActivity.Equal(b.LastActivity) {
			return a.LastActivity.After(b.LastActivity)
		}
		return a.Name < b.Name
	})
	return p, nil
}

func summarizeProject(project string) (ProjectSummary, error) {
	summary := ProjectSummary{Name: project}
	tasksDir := filepath.Join(setup.ContinuumPath(), "projects", project, "tasks")
	if _, err := os.Stat(tasksDir); os.IsNotExist(err) {
		return summary, nil
	}

	tasks, err := task.ListWithStatus(project, "all")
	if err != nil {
		return summary, err
	}
	for _, info := range tasks {
		taskDir := filepath.Join(tasksDir, info.Name)
		if last := latestArtifactTime(taskDir); last.After(summary.LastActivity) {
			summary.LastActivity = last
		}
		if info.Status != task.StatusActive {
			continue
		}
		summary.OpenTasks = append(summary.OpenTasks, info.Name)
		if artifacts, err := ctxpkg.LoadCollaborationArtifacts(info.Name, project); err == nil {
			summary.OpenProposals += artifacts.ProposalCount
			summary.OpenRequests += artifacts.RequestCount
		}
	}
	sort.Strings(summary.OpenTasks)

	if len(summary.OpenTasks) == 1 {
		if ts, err := ctxpkg.SummarizeTask(project, summary.OpenTasks[0]); err == nil {
			summary.Objective, summary.Next = ts.Objective, ts.Next
		}
	}
	return summary, nil
}

// latestArtifactTime returns the newest timestamp among the task's artifact
// filenames ("<kind>.<YYYYMMDDTHHMMSSZ>.<id>.md"); filesystem times are not used.
func latestArtifactTime(taskDir string) time.Time {
	entries, err := os.ReadDir(taskDir)
	if err != nil {
		return time.Time{}
	}
	var latest time.Time
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		parts := strings.Split(e.Name(), ".")
		if len(parts) < 4 {
			continue
		}
		ts, err := time.Parse("20060102T150405Z", parts[1])
		if err == nil && ts.After(latest) {
			latest = ts
		}
	}
	return latest
}
