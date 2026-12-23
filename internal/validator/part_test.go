package validator

import (
	"testing"

	"github.com/hashicorp/hcl/v2"

	"github.com/event-modeling-hcl/eventmodeling-hcl/internal/syntax"
)

// partChapters declares three workflows and one chapter for each, for
// the part tests.
const partChapters = `state_change "first" { title = "First" }
state_change "second" { title = "Second" }
state_view "third" { title = "Third" }
chapter "one" {
  workflows = [workflow.first]
}
chapter "two" {
  workflows = [workflow.second]
}
chapter "three" {
  workflows = [workflow.third]
}
`

func TestValidateFiles_AcceptsPartsInSeveralFiles(t *testing.T) {
	files := []syntax.File{
		modelFile("a.em.hcl", partChapters),
		modelFile("b.em.hcl", `part "intake" {
  title       = "Intake"
  description = "The pet arrives."
  chapters    = [chapter.two, chapter.one]
}
`),
		modelFile("c.em.hcl", `part "care" {
  chapters = [chapter.three]
}
`),
	}
	for _, profile := range []Profile{Workshop, Valid, Strict} {
		t.Run(profile.String(), func(t *testing.T) {
			if diagnostics := validateFiles(t, profile, files...); len(diagnostics) != 0 {
				t.Fatalf("diagnostics = %s, want none", diagnostics.Error())
			}
		})
	}
}

func TestValidateFiles_ChaptersInNoPartHaveNoDiagnosticInAnyProfile(t *testing.T) {
	files := []syntax.File{
		modelFile("a.em.hcl", partChapters),
		modelFile("b.em.hcl", `part "intake" {
  chapters = [chapter.one]
}
`),
	}
	for _, profile := range []Profile{Workshop, Valid, Strict} {
		t.Run(profile.String(), func(t *testing.T) {
			if diagnostics := validateFiles(t, profile, files...); len(diagnostics) != 0 {
				t.Fatalf("diagnostics = %s, want none", diagnostics.Error())
			}
		})
	}
}

func TestValidateSource_ReportsInvalidParts(t *testing.T) {
	// partChapters has 12 lines, so each part starts on line 13.
	tests := []struct {
		name    string
		part    string
		code    string
		summary string
		detail  string
		line    int
		column  int
	}{
		{
			name: "empty chapters",
			part: "part \"intake\" {\n  chapters = []\n}\n",
			code: "EM005", summary: "Invalid part", detail: "part must contain at least one chapter.",
			line: 14, column: 14,
		},
		{
			name: "repeated chapter",
			part: "part \"intake\" {\n  chapters = [chapter.one, chapter.one]\n}\n",
			code: "EM002", summary: "Duplicate part chapter", detail: "chapter.one is listed more than once in part.intake.",
			line: 14, column: 28,
		},
		{
			name: "chapter in two parts",
			part: "part \"intake\" {\n  chapters = [chapter.one]\n}\npart \"care\" {\n  chapters = [chapter.two, chapter.one]\n}\n",
			code: "EM019", summary: "Chapter in several parts", detail: "chapter.one is already in part.intake.",
			line: 17, column: 28,
		},
		{
			name: "wrong kind",
			part: "part \"intake\" {\n  chapters = [workflow.first]\n}\n",
			code: "EM101", summary: "Invalid reference", detail: "reference must target chapter.<id>.",
			line: 14, column: 15,
		},
		{
			name: "part in a part",
			part: "part \"intake\" {\n  chapters = [chapter.one]\n}\npart \"care\" {\n  chapters = [part.intake]\n}\n",
			code: "EM101", summary: "Invalid reference", detail: "reference must target chapter.<id>.",
			line: 17, column: 15,
		},
		{
			name: "record on a part",
			part: "part \"intake\" {\n  chapters = [chapter.one]\n}\nhotspot \"open\" {\n  question = \"Which pets?\"\n  status   = \"resolved\"\n  on       = part.intake\n}\n",
			code: "EM101",
			line: 19, column: 14,
		},
		{
			name: "record on a chapter",
			part: "part \"intake\" {\n  chapters = [chapter.one]\n}\nhotspot \"open\" {\n  question = \"Which pets?\"\n  status   = \"resolved\"\n  on       = chapter.one\n}\n",
			code: "EM101",
			line: 19, column: 14,
		},
		{
			name: "unknown chapter",
			part: "part \"intake\" {\n  chapters = [chapter.missing]\n}\n",
			code: "EM102", summary: "Unresolved reference", detail: "chapter.missing is not declared in the model.",
			line: 14, column: 15,
		},
		{
			name: "duplicate part",
			part: "part \"intake\" {\n  chapters = [chapter.one]\n}\npart \"intake\" {\n  chapters = [chapter.two]\n}\n",
			code: "EM002", summary: "Duplicate part id", detail: `part "intake" is declared more than once in its namespace. First declared at model.em.hcl:13:1.`,
			line: 16, column: 1,
		},
		{
			name: "label",
			part: "part \"Intake\" {\n  chapters = [chapter.one]\n}\n",
			code: "EM003",
			line: 13, column: 1,
		},
		{
			name: "title kind",
			part: "part \"intake\" {\n  title    = 3\n  chapters = [chapter.one]\n}\n",
			code: "EM007", summary: "Invalid attribute value", detail: "title must be a string.",
			line: 14, column: 14,
		},
		{
			name: "missing chapters",
			part: "part \"intake\" {\n  title = \"Intake\"\n}\n",
			code: "EM000", summary: "Missing required argument",
			line: 13, column: 15,
		},
		{
			name: "unknown attribute",
			part: "part \"intake\" {\n  chapters  = [chapter.one]\n  workflows = [workflow.first]\n}\n",
			code: "EM000", summary: "Unsupported argument",
			line: 15, column: 3,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			diagnostics := validateModel(t, partChapters+test.part)

			found := requireOneDiagnostic(t, diagnostics, test.code, hcl.DiagError, "model.em.hcl")
			if test.summary != "" && found.Summary != test.summary {
				t.Fatalf("%s summary = %q, want %q", test.code, found.Summary, test.summary)
			}
			if test.detail != "" && found.Detail != test.detail {
				t.Fatalf("%s detail = %q, want %q", test.code, found.Detail, test.detail)
			}
			if start := found.Subject.Start; start.Line != test.line || start.Column != test.column {
				t.Fatalf("%s subject = %d:%d, want %d:%d", test.code, start.Line, start.Column, test.line, test.column)
			}
		})
	}
}

func TestValidateFiles_ReportsChapterInSeveralPartsAcrossFiles(t *testing.T) {
	diagnostics := validateFiles(t, Valid,
		modelFile("a.em.hcl", partChapters+`part "intake" {
  chapters = [chapter.one]
}
`),
		modelFile("b.em.hcl", `part "care" {
  chapters = [chapter.one]
}
`),
	)

	several := requireOneDiagnostic(t, diagnostics, "EM019", hcl.DiagError, "b.em.hcl")
	if want := "chapter.one is already in part.intake."; several.Detail != want {
		t.Fatalf("EM019 detail = %q, want %q", several.Detail, want)
	}
}

func TestValidateSource_UnresolvedPartEntryDoesNotPlaceAChapter(t *testing.T) {
	diagnostics := validateModel(t, partChapters+`part "intake" {
  chapters = [chapter.missing, chapter.one]
}
part "care" {
  chapters = [chapter.missing]
}
`)

	if matches := diagnosticsWithCode(diagnostics, "EM102"); len(matches) != 2 {
		t.Fatalf("EM102 diagnostics = %#v, want one per unresolved entry", matches)
	}
	requireNoDiagnosticWithCode(t, diagnostics, "EM019")
}
