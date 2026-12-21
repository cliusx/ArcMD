package app

import "testing"

// Opening a document must not change the sidebar's row items. A changed item
// makes ui.For rebuild its row, which replays the nested row's Enter
// transition (a slide and fade) each time a document is clicked.
func TestSidebarSnapshotStableAcrossDocumentSwitch(t *testing.T) {
	a, _ := newTestApp(t)
	sp := a.state.ActiveSpace()
	if !sp.IsExpanded("Journal") {
		sp.SetExpanded("Journal", true)
	}
	before := a.buildSidebarSnapshot(sp, false, nil)
	a.open("Journal/Ideas.md")
	after := a.buildSidebarSnapshot(sp, false, nil)
	if !before.equal(after) {
		t.Fatalf("opening a nested document changed the sidebar snapshot")
	}
	a.open("Welcome.md")
	back := a.buildSidebarSnapshot(sp, false, nil)
	if !after.equal(back) {
		t.Fatalf("switching back changed the sidebar snapshot")
	}
}
