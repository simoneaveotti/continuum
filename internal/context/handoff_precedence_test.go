package context

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"continuum/internal/setup"
)

// Regression coverage for docs/reliability-review.md (P0): resuming a task
// after a handoff must surface the handoff's objective, state and next step
// in both views, with a single precedence rule based on the timestamps
// embedded in artifact filenames.

const (
	olderSnapshotName = "snapshot.20260101T100000Z.aaaaaa.md"
	newerHandoffName  = "handoff.20260101T110000Z.bbbbbb.md"
	newerSnapshotName = "snapshot.20260101T120000Z.cccccc.md"
	sameSecondHandoff = "handoff.20260101T100000Z.ffffff.md"
)

const capturedSnapshot = `# TASK SNAPSHOT

## Current State
- Missing header

## Next Step
Add test
`

const fullHandoff = `# TASK HANDOFF

## Task
export-csv

## Objective
Export CSV

## What Was Done
- Added header test

## Current State
- Test fails

## Decisions Confirmed
-

## Relevant Files
-

## Risks / Caveats
-

## Next Recommended Step
- Fix header

## Agent Notes
-

# SURVEY FOR NEXT AGENT

## Unresolved Questions
-
`

const partialHandoff = `# TASK HANDOFF

## Task
export-csv

## Objective


## What Was Done
- Added header test

## Current State
-

## Next Recommended Step
- Fix header
`

func taskData(snapshot, snapshotName, handoff, handoffName string) *ContextData {
	return &ContextData{
		Profile:      "# Profile\n",
		Project:      "# PROJECT\n\n## Summary\nmy project\n",
		Snapshot:     snapshot,
		SnapshotName: snapshotName,
		Handoff:      handoff,
		HandoffName:  handoffName,
	}
}

func assertContains(t *testing.T, output string, expected ...string) {
	t.Helper()
	for _, want := range expected {
		if !strings.Contains(output, want) {
			t.Errorf("output missing %q\noutput:\n%s", want, output)
		}
	}
}

func assertNotContains(t *testing.T, output string, unexpected ...string) {
	t.Helper()
	for _, bad := range unexpected {
		if strings.Contains(output, bad) {
			t.Errorf("output unexpectedly contains %q\noutput:\n%s", bad, output)
		}
	}
}

func TestSnapshotThenHandoffShowsHandoffProgress(t *testing.T) {
	data := taskData(capturedSnapshot, olderSnapshotName, fullHandoff, newerHandoffName)

	full := BuildContextPackage(data, "export-csv", "demo")
	assertContains(t, full,
		"OBJECTIVE: Export CSV (from handoff)",
		"CURRENT STATE: Test fails (from handoff)",
		"NEXT STEP: Fix header (from handoff)",
		"source snapshot: "+olderSnapshotName,
		"source handoff: "+newerHandoffName,
	)
	assertNotContains(t, full, "Add test", "Missing header", "not yet defined")

	compact := BuildCompactContextPackage(data, "export-csv", "demo")
	assertContains(t, compact,
		"OBJ:Export CSV",
		"STATE:Test fails",
		"NEXT:Fix header",
		"LAST:Added header test",
		"SRC:"+olderSnapshotName,
		"FROM_HANDOFF:OBJ,STATE,NEXT ("+newerHandoffName+")",
	)
	assertNotContains(t, compact, "NEXT:Add test", "STATE:Missing header")
}

func TestHandoffOnlyRecoversAllFields(t *testing.T) {
	data := taskData("", "", fullHandoff, newerHandoffName)

	full := BuildContextPackage(data, "export-csv", "demo")
	assertContains(t, full,
		"OBJECTIVE: Export CSV (from handoff)",
		"CURRENT STATE: Test fails (from handoff)",
		"NEXT STEP: Fix header (from handoff)",
		"source handoff: "+newerHandoffName,
	)
	assertNotContains(t, full, "not yet defined", "source snapshot:")

	compact := BuildCompactContextPackage(data, "export-csv", "demo")
	assertContains(t, compact,
		"OBJ:Export CSV",
		"STATE:Test fails",
		"NEXT:Fix header",
		"LAST:Added header test",
		"FROM_HANDOFF:OBJ,STATE,NEXT ("+newerHandoffName+")",
	)
	assertNotContains(t, compact, "no snapshot yet", "capture initial state")
}

func TestHandoffThenNewerSnapshotKeepsSnapshotAuthoritative(t *testing.T) {
	snapshot := `# TASK SNAPSHOT

## Current State
- Header fixed

## Next Step
Open PR
`
	data := taskData(snapshot, newerSnapshotName, fullHandoff, newerHandoffName)

	full := BuildContextPackage(data, "export-csv", "demo")
	assertContains(t, full,
		"OBJECTIVE: Export CSV (from handoff)", // snapshot lacks it: filled, labelled
		"CURRENT STATE: Header fixed\n",
		"NEXT STEP: Open PR\n",
	)
	assertNotContains(t, full, "Fix header", "Test fails")

	compact := BuildCompactContextPackage(data, "export-csv", "demo")
	assertContains(t, compact,
		"OBJ:Export CSV",
		"STATE:Header fixed",
		"NEXT:Open PR",
		"FROM_HANDOFF:OBJ ("+newerHandoffName+")",
	)
	assertNotContains(t, compact, "NEXT:Fix header")
}

func TestPartialNewerHandoffOverridesOnlyDefinedFields(t *testing.T) {
	data := taskData(capturedSnapshot, olderSnapshotName, partialHandoff, newerHandoffName)

	full := BuildContextPackage(data, "export-csv", "demo")
	assertContains(t, full,
		"OBJECTIVE: not yet defined",
		"CURRENT STATE: Missing header\n",
		"NEXT STEP: Fix header (from handoff)",
	)

	compact := BuildCompactContextPackage(data, "export-csv", "demo")
	assertContains(t, compact,
		"STATE:Missing header",
		"NEXT:Fix header",
		"LAST:Added header test",
		"FROM_HANDOFF:NEXT ("+newerHandoffName+")",
	)
	assertNotContains(t, compact, "OBJ:", "NEXT:Add test")
}

func TestSameSecondArtifactsPreferSnapshot(t *testing.T) {
	data := taskData(capturedSnapshot, olderSnapshotName, fullHandoff, sameSecondHandoff)

	full := BuildContextPackage(data, "export-csv", "demo")
	assertContains(t, full,
		"CURRENT STATE: Missing header\n",
		"NEXT STEP: Add test\n",
		"OBJECTIVE: Export CSV (from handoff)",
	)

	compact := BuildCompactContextPackage(data, "export-csv", "demo")
	assertContains(t, compact, "NEXT:Add test", "STATE:Missing header")
}

func TestUnnamedHandoffNeverOverridesSnapshot(t *testing.T) {
	data := taskData(capturedSnapshot, olderSnapshotName, fullHandoff, "")

	full := BuildContextPackage(data, "export-csv", "demo")
	assertContains(t, full, "NEXT STEP: Add test\n", "CURRENT STATE: Missing header\n")
}

func TestEmptyTaskStaysUndefined(t *testing.T) {
	data := taskData("", "", "", "")

	full := BuildContextPackage(data, "export-csv", "demo")
	assertContains(t, full,
		"OBJECTIVE: not yet defined",
		"CURRENT STATE: not yet defined",
		"NEXT STEP: not yet defined",
	)
	assertNotContains(t, full, "from handoff", "source handoff:")

	compact := BuildCompactContextPackage(data, "export-csv", "demo")
	assertContains(t, compact, "STATE:no snapshot yet", "NEXT:capture initial state")
	assertNotContains(t, compact, "FROM_HANDOFF")
}

func TestImplicitSingleTaskUsesHandoff(t *testing.T) {
	data := &ContextData{
		Profile: "# Profile\n",
		Project: "# PROJECT\n\n## Summary\nmy project\n",
		TaskContexts: map[string]*ContextData{
			"export-csv": taskData(capturedSnapshot, olderSnapshotName, fullHandoff, newerHandoffName),
		},
	}

	full := BuildContextPackage(data, "", "demo")
	assertContains(t, full,
		"CURRENT FOCUS: export-csv",
		"OBJECTIVE: Export CSV (from handoff)",
		"NEXT STEP: Fix header (from handoff)",
	)

	compact := BuildCompactContextPackage(data, "", "demo")
	assertContains(t, compact, "FOCUS:export-csv", "NEXT:Fix header")
}

func TestLoadRecordsHandoffName(t *testing.T) {
	base := t.TempDir()
	t.Setenv("CONTINUUM_PATH", base)

	if err := setup.InitSession(false); err != nil {
		t.Fatalf("InitSession: %v", err)
	}
	if err := setup.Init("demo", false); err != nil {
		t.Fatalf("Init project: %v", err)
	}
	taskDir := filepath.Join(base, "projects", "demo", "tasks", "export-csv")
	if err := os.MkdirAll(taskDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(taskDir, newerHandoffName), []byte(fullHandoff), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	data, err := Load("export-csv", "demo")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if data.HandoffName != newerHandoffName {
		t.Fatalf("HandoffName = %q, want %q", data.HandoffName, newerHandoffName)
	}
}

func handoffWith(sections map[string]string) string {
	var b strings.Builder
	b.WriteString("# TASK HANDOFF\n\n")
	for _, title := range []string{"Objective", "What Was Done", "Current State", "Decisions Confirmed", "Risks / Caveats", "Next Recommended Step"} {
		b.WriteString("## " + title + "\n- " + sections[title] + "\n\n")
	}
	b.WriteString("# SURVEY FOR NEXT AGENT\n\n## Unresolved Questions\n- " + sections["Unresolved Questions"] + "\n")
	return b.String()
}

const snapshotWithIssues = `# TASK SNAPSHOT

## Current State
- Missing header

## Decisions (Locked)
- Keep stdlib csv

## Next Step
Add test

## Active Issues
Header row missing
`

func TestNewerHandoffRisksReplaceSnapshotIssues(t *testing.T) {
	handoff := handoffWith(map[string]string{
		"Risks / Caveats":      "Excel BOM handling",
		"Unresolved Questions": "Quote all fields?",
	})
	data := taskData(snapshotWithIssues, olderSnapshotName, handoff, newerHandoffName)

	compact := BuildCompactContextPackage(data, "export-csv", "demo")
	assertContains(t, compact,
		"ISSUES:Excel BOM handling",
		"FROM_HANDOFF:ISSUES ("+newerHandoffName+")",
	)
	assertNotContains(t, compact, "Header row missing", "Quote all fields?")
}

func TestHandoffUnresolvedQuestionsFillIssuesWhenNoRisks(t *testing.T) {
	handoff := handoffWith(map[string]string{"Unresolved Questions": "Quote all fields?"})
	data := taskData(snapshotWithIssues, olderSnapshotName, handoff, newerHandoffName)

	compact := BuildCompactContextPackage(data, "export-csv", "demo")
	assertContains(t, compact, "ISSUES:Quote all fields?", "FROM_HANDOFF:ISSUES (")
}

func TestNewerSnapshotIssuesBeatOlderHandoffRisks(t *testing.T) {
	handoff := handoffWith(map[string]string{"Risks / Caveats": "Excel BOM handling"})
	data := taskData(snapshotWithIssues, newerSnapshotName, handoff, newerHandoffName)

	compact := BuildCompactContextPackage(data, "export-csv", "demo")
	assertContains(t, compact, "ISSUES:Header row missing")
	assertNotContains(t, compact, "Excel BOM handling", "FROM_HANDOFF")
}

func TestOlderHandoffRisksFillMissingSnapshotIssues(t *testing.T) {
	handoff := handoffWith(map[string]string{"Risks / Caveats": "Excel BOM handling"})
	data := taskData(capturedSnapshot, newerSnapshotName, handoff, newerHandoffName)

	compact := BuildCompactContextPackage(data, "export-csv", "demo")
	assertContains(t, compact, "ISSUES:Excel BOM handling", "FROM_HANDOFF:ISSUES (")
}

func TestHandoffDecisionsAreMergedWithSnapshotDecisions(t *testing.T) {
	handoff := handoffWith(map[string]string{"Decisions Confirmed": "Use RFC 4180 quoting"})
	data := taskData(snapshotWithIssues, newerSnapshotName, handoff, newerHandoffName)

	compact := BuildCompactContextPackage(data, "export-csv", "demo")
	assertContains(t, compact,
		"DECIDED:Keep stdlib csv | Use RFC 4180 quoting",
		"FROM_HANDOFF:DECIDED (",
	)
}

func TestDuplicateHandoffDecisionIsNotRepeated(t *testing.T) {
	handoff := handoffWith(map[string]string{"Decisions Confirmed": "keep stdlib CSV"})
	data := taskData(snapshotWithIssues, olderSnapshotName, handoff, newerHandoffName)

	compact := BuildCompactContextPackage(data, "export-csv", "demo")
	assertContains(t, compact, "DECIDED:Keep stdlib csv")
	assertNotContains(t, compact, "keep stdlib CSV", "DECIDED (")
}

func TestSameSecondUsesSubSecondOrderWhenAvailable(t *testing.T) {
	const (
		snap    = "snapshot.20260101T100000Z.000000100aaaaaa.md"
		later   = "handoff.20260101T100000Z.000000200bbbbbb.md"
		earlier = "handoff.20260101T100000Z.000000050cccccc.md"
	)

	newer := BuildCompactContextPackage(taskData(capturedSnapshot, snap, fullHandoff, later), "export-csv", "demo")
	assertContains(t, newer, "NEXT:Fix header", "STATE:Test fails")

	older := BuildCompactContextPackage(taskData(capturedSnapshot, snap, fullHandoff, earlier), "export-csv", "demo")
	assertContains(t, older, "NEXT:Add test", "STATE:Missing header")
}
