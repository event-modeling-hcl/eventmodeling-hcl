package renderer

import (
	"encoding/json"
	"os/exec"
	"reflect"
	"strings"
	"testing"
)

// partSource has parts whose ID order differs from the board order.
// The chapters list of "intake" differs from the board order too, and it has no
// effect. "aside" has
// only an off-board workflow, and "billing" is in no part.
const partSource = `bounded_context "clinic" {}

state_change "register" {}
state_change "check_in" {}
state_change "treat" {}
state_change "pay" {}
state_change "archive" {}

board {
  workflows = [workflow.register, workflow.check_in, workflow.treat, workflow.pay]
}

chapter "registration" {
  title     = "Registration"
  workflows = [workflow.register]
}

chapter "arrival" {
  title     = "Arrival"
  workflows = [workflow.check_in]
}

chapter "treatment" {
  title     = "Treatment"
  workflows = [workflow.treat]
}

chapter "billing" {
  title     = "Billing"
  workflows = [workflow.pay]
}

chapter "archives" {
  workflows = [workflow.archive]
}

part "zz_intake" {
  title    = "Intake"
  chapters = [chapter.arrival, chapter.registration]
}

part "care" {
  title    = "Care"
  chapters = [chapter.treatment]
}

part "aside" {
  chapters = [chapter.archives]
}
`

func TestBuildViewModel_OrdersPartsAndTheirChaptersByTheBoard(t *testing.T) {
	loaded, diagnostics := loadTestModel(t, "parts.em.hcl", []byte(partSource))
	if diagnostics.HasErrors() {
		t.Fatalf("load model: %s", diagnostics.Error())
	}

	view := BuildViewModel("parts.em.hcl", loaded)

	wantParts := []Part{
		{ID: "zz_intake", Title: "Intake", Chapters: []string{"registration", "arrival"}},
		{ID: "care", Title: "Care", Chapters: []string{"treatment"}},
		{ID: "aside", Title: "aside", Chapters: []string{"archives"}},
	}
	if !reflect.DeepEqual(view.Parts, wantParts) {
		t.Fatalf("parts = %#v, want board order, then the parts without a board workflow %#v", view.Parts, wantParts)
	}
	var chapters []string
	for _, chapter := range view.Chapters {
		chapters = append(chapters, chapter.ID)
	}
	if want := []string{"registration", "arrival", "treatment", "archives", "billing"}; !reflect.DeepEqual(chapters, want) {
		t.Fatalf("chapters = %v, want the chapters of each part in board order, then the others %v", chapters, want)
	}
}

// The board is the only source of story order: the order of a chapters list has
// no effect on the view, and a reversed board reverses the parts.
func TestBuildViewModel_TakesTheOrderOfPartsOnlyFromTheBoard(t *testing.T) {
	const list, board = "[chapter.arrival, chapter.registration]", "[workflow.register, workflow.check_in, workflow.treat, workflow.pay]"
	build := func(replacements ...string) *ViewModel {
		t.Helper()
		loaded, diagnostics := loadTestModel(t, "parts.em.hcl", []byte(strings.NewReplacer(replacements...).Replace(partSource)))
		if diagnostics.HasErrors() {
			t.Fatalf("load model: %s", diagnostics.Error())
		}
		return BuildViewModel("parts.em.hcl", loaded)
	}

	original := build()
	if reversedList := build(list, "[chapter.registration, chapter.arrival]"); !reflect.DeepEqual(reversedList, original) {
		t.Errorf("a reversed chapters list changes the view: %#v, want %#v", reversedList.Parts, original.Parts)
	}
	reversedBoard := build(board, "[workflow.pay, workflow.treat, workflow.check_in, workflow.register]")
	want := []Part{
		{ID: "care", Title: "Care", Chapters: []string{"treatment"}},
		{ID: "zz_intake", Title: "Intake", Chapters: []string{"arrival", "registration"}},
		{ID: "aside", Title: "aside", Chapters: []string{"archives"}},
	}
	if !reflect.DeepEqual(reversedBoard.Parts, want) {
		t.Errorf("parts of the reversed board = %#v, want %#v", reversedBoard.Parts, want)
	}
}

func TestBuildViewModel_KeepsChapterOrderWithoutParts(t *testing.T) {
	source := partSource[:strings.Index(partSource, `part "zz_intake"`)]
	loaded, diagnostics := loadTestModel(t, "chapters.em.hcl", []byte(source))
	if diagnostics.HasErrors() {
		t.Fatalf("load model: %s", diagnostics.Error())
	}

	view := BuildViewModel("chapters.em.hcl", loaded)

	var chapters []string
	for _, chapter := range view.Chapters {
		chapters = append(chapters, chapter.ID)
	}
	if want := []string{"archives", "arrival", "billing", "registration", "treatment"}; !reflect.DeepEqual(chapters, want) {
		t.Fatalf("chapters = %v, want ID order %v", chapters, want)
	}
	encoded, err := json.Marshal(view)
	if err != nil {
		t.Fatalf("marshal view: %v", err)
	}
	if !strings.Contains(string(encoded), `"parts":[]`) {
		t.Fatalf("JSON missing an empty parts list: %s", encoded)
	}
}

func TestRenderHTML_GroupsChaptersByPart(t *testing.T) {
	loaded, diagnostics := loadTestModel(t, "parts.em.hcl", []byte(partSource))
	if diagnostics.HasErrors() {
		t.Fatalf("load model: %s", diagnostics.Error())
	}

	html, err := RenderHTML(BuildViewModel("parts.em.hcl", loaded))
	if err != nil {
		t.Fatalf("render HTML: %v", err)
	}
	for _, expected := range []string{
		`"parts":[{"id":"zz_intake","title":"Intake","chapters":["registration","arrival"]}`,
		`chapter-menu-part`,
		`part-group`,
		`index-part-group`,
		`Not in a part`,
	} {
		if !strings.Contains(html, expected) {
			t.Errorf("HTML missing part hook %q", expected)
		}
	}
}

// TestChapterGroupsFollowTheParts runs the top of viewer.js, which builds
// the chapter groups of the picker, the overview, and the Index.
func TestChapterGroupsFollowTheParts(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is required to exercise chapter grouping")
	}
	prefix, _, found := strings.Cut(viewerJS, "/* --------------------------- constants")
	if !found {
		t.Fatal("viewer initialization boundary not found")
	}
	slices := `[{"id":"register","elements":[]},{"id":"check_in","elements":[]},{"id":"treat","elements":[]},{"id":"pay","elements":[]},{"id":"loose","elements":[]}]`
	chapters := `[{"id":"arrival","title":"Arrival","slices":["check_in"]},{"id":"registration","title":"Registration","slices":["register"]},` +
		`{"id":"treatment","title":"Treatment","slices":["treat"]},{"id":"billing","title":"Billing","slices":["pay"]}]`
	cases := []struct {
		name       string
		model      string
		assertions string
	}{
		{
			name:  "parts",
			model: `{"slices":` + slices + `,"chapters":` + chapters + `,"parts":[{"id":"intake","title":"Intake","chapters":["arrival","registration"]},{"id":"care","title":"Care","chapters":["treatment"]}]}`,
			assertions: `
assert.deepStrictEqual(chapters.map(c=>c.id), ["arrival","registration","treatment","billing","__unchaptered"]);
assert.deepStrictEqual(chapterGroups.map(g=>[g.title, g.ui, g.chapters.map(c=>c.id)]), [
  ["Intake", false, ["arrival","registration"]],
  ["Care", false, ["treatment"]],
  ["Not in a part", true, ["billing","__unchaptered"]],
]);
assert.strictEqual(chapterGroups[0].part.id, "intake");
assert.strictEqual(chapterGroups[2].part, null);
assert.deepStrictEqual(chapterGroups.flatMap(g=>g.chapters), chapters);`,
		},
		{
			name:  "no parts",
			model: `{"slices":` + slices + `,"chapters":` + chapters + `,"parts":[]}`,
			assertions: `
assert.strictEqual(PARTS.length, 0);
assert.strictEqual(chapterGroups.length, 1);
assert.deepStrictEqual(chapterGroups[0].chapters, chapters);`,
		},
		{
			name:  "no chapters",
			model: `{"slices":` + slices + `}`,
			assertions: `
assert.deepStrictEqual(chapterGroups, []);`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			script := "const assert = require('node:assert/strict');\nconst location = {hash:\"\"};\n" + strings.Replace(prefix, modelMarker, tc.model, 1) + tc.assertions
			cmd := exec.Command(node, "-")
			cmd.Stdin = strings.NewReader(script)
			if output, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("chapter grouping: %v\n%s", err, output)
			}
		})
	}
}
