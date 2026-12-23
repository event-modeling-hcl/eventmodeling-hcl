package model

import (
	"reflect"
	"testing"

	"github.com/event-modeling-hcl/eventmodeling-hcl/internal/syntax"
)

// partModel declares its parts out of ID order. The chapters list of
// "intake" is out of ID order and out of board order.
var partModel = []string{
	`state_change "register" {}
state_change "check_in" {}
state_change "treat" {}
board {
  workflows = [workflow.register, workflow.check_in, workflow.treat]
}
`,
	`chapter "registration" {
  workflows = [workflow.register]
}
chapter "arrival" {
  workflows = [workflow.check_in]
}
chapter "treatment" {
  workflows = [workflow.treat]
}
`,
	`part "intake" {
  title       = "Intake"
  description = "The pet arrives."
  chapters    = [chapter.registration, chapter.arrival]
}
part "care" {
  chapters = [chapter.treatment]
}
`,
}

func TestBuild_SortsPartsByIDAndKeepsTheirChapterOrder(t *testing.T) {
	built := buildFiles(t, []syntax.File{{Name: "model.em.hcl", Source: []byte(partModel[0] + partModel[1] + partModel[2])}})

	want := []Part{
		{ID: "care", Chapters: []string{"chapter.treatment"}},
		{ID: "intake", Title: "Intake", TitlePresent: true, Description: "The pet arrives.", Chapters: []string{"chapter.registration", "chapter.arrival"}},
	}
	if !reflect.DeepEqual(built.Parts, want) {
		t.Fatalf("parts = %#v, want %#v", built.Parts, want)
	}
}

func TestBuild_PartsAreIndependentOfFileLayout(t *testing.T) {
	oneFile := buildFiles(t, []syntax.File{{Name: "model.em.hcl", Source: []byte(partModel[0] + partModel[1] + partModel[2])}})
	split := buildFiles(t, []syntax.File{
		{Name: "folder/a.em.hcl", Source: []byte(partModel[2])},
		{Name: "folder/b.em.hcl", Source: []byte(partModel[1])},
		{Name: "folder/c.em.hcl", Source: []byte(partModel[0])},
	})

	if !reflect.DeepEqual(oneFile, split) {
		t.Fatalf("split model = %+v, want the one-file model %+v", split, oneFile)
	}
}

func TestBuild_ModelWithoutPartsHasNone(t *testing.T) {
	built := buildFiles(t, []syntax.File{{Name: "model.em.hcl", Source: []byte(partModel[0] + partModel[1])}})

	if built.Parts != nil {
		t.Fatalf("parts = %#v, want nil", built.Parts)
	}
}
