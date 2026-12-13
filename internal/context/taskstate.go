package context

import (
	"strings"
	"time"

	"continuum/internal/filestore"
	"continuum/internal/parse"
)

// artifactTimeLayout is the UTC timestamp embedded in capture and handoff
// filenames (see filestore.NewSnapshotName / NewHandoffName).
const artifactTimeLayout = "20060102T150405Z"

// taskField is one operational field together with its provenance.
type taskField struct {
	Value       string
	FromHandoff bool
}

// taskState is the single resolved view of a task used by every context
// renderer, so the full and compact outputs cannot disagree.
type taskState struct {
	Objective taskField
	State     taskField
	Next      taskField
	Issues    taskField // compact view only
	Last      string    // "what was done" from the latest handoff
	// HandoffDecision is "Decisions Confirmed" from the handoff. Decisions
	// accumulate, so it is merged with the snapshot's instead of competing.
	HandoffDecision string
	SnapshotName    string
	HandoffName     string
}

// fullViewHandoffFields lists the full-view fields taken from the handoff.
func (s taskState) fullViewHandoffFields() []string {
	return handoffLabels([]labelledField{
		{"OBJECTIVE", s.Objective}, {"CURRENT STATE", s.State}, {"NEXT STEP", s.Next},
	})
}

type labelledField struct {
	label string
	field taskField
}

func handoffLabels(fields []labelledField) []string {
	var out []string
	for _, f := range fields {
		if f.field.FromHandoff && f.field.Value != "" {
			out = append(out, f.label)
		}
	}
	return out
}

// resolveTaskState merges the latest snapshot and handoff of a task.
//
// Precedence rule (one rule for all views):
//   - artifacts are ordered by the UTC timestamp in their filename, never by
//     filesystem modification time;
//   - for each field, the strictly newer artifact wins when it defines the
//     field; otherwise the other artifact fills it in;
//   - within the same second, the sub-second order encoded in the filename id
//     decides; when either name lacks it (legacy names) or a timestamp cannot
//     be read, the snapshot stays authoritative and the handoff only fills
//     fields it lacks.
//
// Fields taken from the handoff are flagged so renderers can show provenance.
func resolveTaskState(data *ContextData) taskState {
	st := taskState{}
	if data == nil {
		return st
	}
	st.SnapshotName = data.SnapshotName
	st.HandoffName = data.HandoffName

	handoffNewer := handoffIsNewer(data.SnapshotName, data.HandoffName)

	st.Objective = pickField(
		parse.ExtractField(data.Snapshot, "objective"),
		parse.ExtractField(data.Handoff, "objective"),
		handoffNewer,
	)
	st.State = pickField(
		extractStateSimple(data.Snapshot),
		extractStateSimple(data.Handoff),
		handoffNewer,
	)
	st.Next = pickField(
		parse.ExtractField(data.Snapshot, "next step"),
		parse.ExtractField(data.Handoff, "next recommended step"),
		handoffNewer,
	)
	st.Issues = pickField(
		parse.ExtractField(data.Snapshot, "active issues"),
		handoffIssues(data.Handoff),
		handoffNewer,
	)
	st.Last = parse.ExtractField(data.Handoff, "what was done")
	st.HandoffDecision = definedValue(parse.ExtractField(data.Handoff, "decisions confirmed"))
	return st
}

// handoffIssues maps the handoff onto "active issues": risks and caveats
// first, then unresolved questions, which are still things to settle before
// proceeding.
func handoffIssues(handoff string) string {
	if risks := definedValue(parse.ExtractField(handoff, "risks")); risks != "" {
		return risks
	}
	return parse.ExtractField(handoff, "unresolved questions")
}

func pickField(fromSnapshot, fromHandoff string, handoffNewer bool) taskField {
	fromSnapshot = definedValue(fromSnapshot)
	fromHandoff = definedValue(fromHandoff)
	switch {
	case handoffNewer && fromHandoff != "":
		return taskField{Value: fromHandoff, FromHandoff: true}
	case fromSnapshot != "":
		return taskField{Value: fromSnapshot}
	case fromHandoff != "":
		return taskField{Value: fromHandoff, FromHandoff: true}
	default:
		return taskField{}
	}
}

func definedValue(value string) string {
	value = strings.TrimSpace(value)
	switch strings.ToLower(value) {
	case "", "...", "none", "not yet defined":
		return ""
	}
	return value
}

func handoffIsNewer(snapshotName, handoffName string) bool {
	handoffTime, ok := artifactTime(handoffName)
	if !ok {
		return false
	}
	if snapshotName == "" {
		return true
	}
	snapshotTime, ok := artifactTime(snapshotName)
	if !ok {
		return false
	}
	if !handoffTime.Equal(snapshotTime) {
		return handoffTime.After(snapshotTime)
	}
	// Same second: newer names carry sub-second order in their id. Without it
	// on both sides the order is unknown and the snapshot stays authoritative.
	handoffNs, okH := filestore.SubSecondOrder(handoffName)
	snapshotNs, okS := filestore.SubSecondOrder(snapshotName)
	return okH && okS && handoffNs > snapshotNs
}

// artifactTime reads the timestamp from names like
// "handoff.20060102T150405Z.a3f2c1.md".
func artifactTime(name string) (time.Time, bool) {
	parts := strings.Split(name, ".")
	if len(parts) < 3 {
		return time.Time{}, false
	}
	t, err := time.Parse(artifactTimeLayout, parts[1])
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}
