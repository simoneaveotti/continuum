package context

import (
	"path/filepath"

	"continuum/internal/filestore"
	"continuum/internal/setup"
)

// TaskSummary is a task's resolved objective, state and next step.
type TaskSummary struct {
	Objective string
	State     string
	Next      string
}

// SummarizeTask reads a task's latest snapshot and handoff from local storage
// only (no pull, no git) and applies the same precedence rule as ctx context.
func SummarizeTask(project, taskName string) (TaskSummary, error) {
	if err := setup.ValidateProjectName(project); err != nil {
		return TaskSummary{}, err
	}
	if err := setup.ValidateTaskName(taskName); err != nil {
		return TaskSummary{}, err
	}
	taskDir := filepath.Join(setup.ContinuumPath(), "projects", project, "tasks", taskName)
	data := &ContextData{}
	if path, name, err := filestore.LatestSnapshot(taskDir); err == nil && path != "" {
		if content, err := readFile(path); err == nil {
			data.Snapshot, data.SnapshotName = content, name
		}
	}
	if path, name, err := filestore.LatestHandoff(taskDir); err == nil && path != "" {
		if content, err := readFile(path); err == nil {
			data.Handoff, data.HandoffName = content, name
		}
	}
	st := resolveTaskState(data)
	return TaskSummary{Objective: st.Objective.Value, State: st.State.Value, Next: st.Next.Value}, nil
}
