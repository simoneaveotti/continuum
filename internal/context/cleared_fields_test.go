package context

import "testing"

// A field explicitly set to "None" or "[clear]" in the newer artifact means
// "nothing here any more": it must not fall back to the older artifact.
// "..." and "not yet defined" stay undefined and still fall back.

const handoffWithNextAndQuestion = `# TASK HANDOFF

## Next Recommended Step
- Fix header

## Unresolved Questions
- Encoding?
`

func snapshotClearing(marker string) string {
	return "# TASK SNAPSHOT\n\n## Current State\n- All done\n\n## Next Step\n" + marker + "\n\n## Active Issues\n" + marker + "\n"
}

func TestNewerSnapshotClearsHandoffFields(t *testing.T) {
	for _, marker := range []string{"None", "none", "[clear]", "[CLEAR]", "- None"} {
		t.Run(marker, func(t *testing.T) {
			data := taskData(snapshotClearing(marker), newerSnapshotName, handoffWithNextAndQuestion, newerHandoffName)

			compact := BuildCompactContextPackage(data, "export-csv", "demo")
			assertContains(t, compact, "STATE:All done")
			assertNotContains(t, compact, "NEXT:", "ISSUES:", "Fix header", "Encoding?", "FROM_HANDOFF")

			full := BuildContextPackage(data, "export-csv", "demo")
			assertContains(t, full, "CURRENT STATE: All done", "NEXT STEP: none\n")
			assertNotContains(t, full, "Fix header", "not yet defined\nsource", "source handoff:")
		})
	}
}

func TestNewerHandoffClearsSnapshotFields(t *testing.T) {
	handoff := "# TASK HANDOFF\n\n## Current State\n- Shipped\n\n## Next Recommended Step\n- [clear]\n\n## Risks / Caveats\n- None\n"
	snapshot := "# TASK SNAPSHOT\n\n## Next Step\nAdd test\n\n## Active Issues\nHeader row missing\n"
	data := taskData(snapshot, olderSnapshotName, handoff, newerHandoffName)

	compact := BuildCompactContextPackage(data, "export-csv", "demo")
	assertContains(t, compact, "STATE:Shipped")
	assertNotContains(t, compact, "NEXT:", "ISSUES:", "Add test", "Header row missing")

	full := BuildContextPackage(data, "export-csv", "demo")
	assertContains(t, full, "NEXT STEP: none (from handoff)")
}

func TestPlaceholdersStillFallBack(t *testing.T) {
	for _, placeholder := range []string{"...", "not yet defined"} {
		t.Run(placeholder, func(t *testing.T) {
			data := taskData(snapshotClearing(placeholder), newerSnapshotName, handoffWithNextAndQuestion, newerHandoffName)
			compact := BuildCompactContextPackage(data, "export-csv", "demo")
			assertContains(t, compact, "NEXT:Fix header", "ISSUES:Encoding?")
		})
	}
}

func TestOlderClearHoldsWhenNewerIsUndefined(t *testing.T) {
	// The snapshot cleared NEXT; the newer handoff does not mention it.
	snapshot := "# TASK SNAPSHOT\n\n## Next Step\nNone\n"
	handoff := "# TASK HANDOFF\n\n## What Was Done\n- Wrote docs\n"
	data := taskData(snapshot, olderSnapshotName, handoff, newerHandoffName)

	compact := BuildCompactContextPackage(data, "export-csv", "demo")
	assertNotContains(t, compact, "NEXT:")
	assertContains(t, compact, "LAST:Wrote docs")
}

func TestNewerDefinedBeatsOlderClear(t *testing.T) {
	snapshot := "# TASK SNAPSHOT\n\n## Next Step\nNone\n"
	data := taskData(snapshot, olderSnapshotName, handoffWithNextAndQuestion, newerHandoffName)

	compact := BuildCompactContextPackage(data, "export-csv", "demo")
	assertContains(t, compact, "NEXT:Fix header", "ISSUES:Encoding?")
}

func TestHandoffRisksNoneFallsBackToQuestionsInSameArtifact(t *testing.T) {
	handoff := "# TASK HANDOFF\n\n## Risks / Caveats\n- None\n\n## Unresolved Questions\n- Quote all fields?\n"
	data := taskData("", "", handoff, newerHandoffName)

	compact := BuildCompactContextPackage(data, "export-csv", "demo")
	assertContains(t, compact, "ISSUES:Quote all fields?")
}

func TestClearedFieldInSummarizedTask(t *testing.T) {
	st := resolveTaskState(taskData(snapshotClearing("None"), newerSnapshotName, handoffWithNextAndQuestion, newerHandoffName))
	if st.Next.Value != "" || !st.Next.Cleared {
		t.Fatalf("Next = %+v, want cleared with empty value", st.Next)
	}
	if st.Issues.Value != "" || !st.Issues.Cleared {
		t.Fatalf("Issues = %+v, want cleared with empty value", st.Issues)
	}
}
