// Package syntax is the single owner of the HCL grammar for the native
// Event Modeling language. Every hcl.BodySchema describing which blocks and
// attributes the language allows lives here, and ParseFiles performs exactly
// one HCL parse of each file of a model's source. Later stages decode the same
// parsed content through Content/PartialContent instead of re-declaring the
// grammar.
package syntax

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclparse"
	"github.com/hashicorp/hcl/v2/hclsyntax"
)

// File is one named source file of a model.
type File struct {
	Name   string
	Source []byte
}

// Document is one native HCL Event Modeling model: one or more source files,
// each parsed exactly once. It carries no interpretation of the content —
// callers decode bodies (the root body from Body, or a nested block's Body)
// against the schema functions below via Content/PartialContent.
type Document struct {
	files []*hcl.File
	bytes map[string][]byte
}

// Parse parses filename's source as a one-file model. It is ParseFiles of a
// single File.
func Parse(filename string, source []byte) (*Document, hcl.Diagnostics) {
	return ParseFiles([]File{{Name: filename, Source: source}})
}

// ParseFiles parses every file as HCL, in byte order of file names, whatever
// the order of files. File names must be unique, because the HCL parser caches
// by name and would silently reuse the first file's content. When a name
// repeats, ParseFiles parses nothing and returns a nil Document with one error
// diagnostic per repeated name. The diagnostic has the summary "Duplicate file
// name" and no source range. Otherwise every file is parsed even after an
// error, so the diagnostics report the syntax errors of all files. On any
// syntax error it returns a nil Document along with the diagnostics; callers
// must not call methods on a nil Document. On success it returns a Document
// wrapping the parsed files and no error diagnostics.
func ParseFiles(files []File) (*Document, hcl.Diagnostics) {
	if diagnostics := duplicateNames(files); len(diagnostics) > 0 {
		return nil, diagnostics
	}
	sorted := slices.SortedFunc(slices.Values(files), func(a, b File) int { return cmp.Compare(a.Name, b.Name) })
	parser := hclparse.NewParser()
	document := &Document{files: make([]*hcl.File, 0, len(sorted)), bytes: make(map[string][]byte, len(sorted))}
	var diagnostics hcl.Diagnostics
	for _, file := range sorted {
		parsed, fileDiagnostics := parser.ParseHCL(file.Source, file.Name)
		diagnostics = append(diagnostics, fileDiagnostics...)
		document.files = append(document.files, parsed)
		document.bytes[file.Name] = file.Source
	}
	if diagnostics.HasErrors() {
		return nil, diagnostics
	}
	return document, diagnostics
}

// duplicateNames returns one error per file name that appears more than once,
// in the order each name first repeats.
func duplicateNames(files []File) hcl.Diagnostics {
	seen := make(map[string]bool, len(files))
	reported := make(map[string]bool)
	var diagnostics hcl.Diagnostics
	for _, file := range files {
		if seen[file.Name] && !reported[file.Name] {
			reported[file.Name] = true
			diagnostics = append(diagnostics, &hcl.Diagnostic{
				Severity: hcl.DiagError,
				Summary:  "Duplicate file name",
				Detail:   fmt.Sprintf("the model has two files named %s.", file.Name),
			})
		}
		seen[file.Name] = true
	}
	return diagnostics
}

// Body returns the document's root HCL body — the body decoded against
// ModelSchema. For several files it is their merged body: blocks come back
// file by file, in byte order of file names.
func (d *Document) Body() hcl.Body {
	if len(d.files) == 1 {
		return d.files[0].Body
	}
	return hcl.MergeFiles(d.files)
}

// Start returns the empty range at the start of the byte-first member file,
// the subject of diagnostics about something the model lacks as a whole. A
// document of no files has no start and returns the zero range.
func (d *Document) Start() hcl.Range {
	if len(d.files) == 0 {
		return hcl.Range{}
	}
	start := hcl.Pos{Line: 1, Column: 1}
	return hcl.Range{Filename: d.files[0].Body.MissingItemRange().Filename, Start: start, End: start}
}

// SourceOf returns the exact bytes of the file named by rng.Filename, or nil
// when no file has that name. Callers use it to recover literal spelling that
// HCL's evaluated values normalize, such as the Unicode form of an object key.
func (d *Document) SourceOf(rng hcl.Range) []byte {
	return d.bytes[rng.Filename]
}

// BlockRange returns the source range of block, from its type keyword to its
// closing brace. A body that the native HCL parser did not produce has no
// known end, so its range is the block header.
func BlockRange(block *hcl.Block) hcl.Range {
	body, ok := block.Body.(*hclsyntax.Body)
	if !ok {
		return block.DefRange
	}
	return hcl.RangeBetween(block.DefRange, body.SrcRange)
}

// Content decodes body against schema, exactly like body.Content(&schema):
// every block or attribute outside the schema, and every missing Required
// attribute, is reported as a diagnostic. The returned blocks' and
// attributes' ranges point back into the original source.
func Content(body hcl.Body, schema hcl.BodySchema) (*hcl.BodyContent, hcl.Diagnostics) {
	return body.Content(&schema)
}

// PartialContent decodes body against schema, exactly like
// body.PartialContent(&schema): blocks and attributes outside the schema
// are silently omitted from the returned content (and left in the returned
// remainder body) rather than reported as diagnostics. Used where a caller
// needs to read a subset of a body's content without yet committing to
// full validation of that body.
func PartialContent(body hcl.Body, schema hcl.BodySchema) (*hcl.BodyContent, hcl.Body, hcl.Diagnostics) {
	return body.PartialContent(&schema)
}

// ModelSchema is the root schema of an Event Modeling document.
func ModelSchema() hcl.BodySchema {
	return hcl.BodySchema{Blocks: []hcl.BlockHeaderSchema{
		{Type: "board"},
		{Type: "bounded_context", LabelNames: []string{"id"}},
		{Type: "actor", LabelNames: []string{"id"}},
		{Type: "team", LabelNames: []string{"id"}},
		{Type: "system", LabelNames: []string{"id"}},
		{Type: "chapter", LabelNames: []string{"id"}},
		{Type: "storyline", LabelNames: []string{"id"}},
		{Type: "hotspot", LabelNames: []string{"id"}},
		{Type: "lifecycle", LabelNames: []string{"id"}},
		{Type: "evidence_source", LabelNames: []string{"id"}},
		{Type: "evidence", LabelNames: []string{"id"}},
		{Type: "decision", LabelNames: []string{"id"}},
		{Type: "state_change", LabelNames: []string{"id"}},
		{Type: "state_view", LabelNames: []string{"id"}},
		{Type: "automation", LabelNames: []string{"id"}},
	}}
}

// BoardSchema is the schema of the board block's body.
func BoardSchema() hcl.BodySchema {
	return hcl.BodySchema{Attributes: []hcl.AttributeSchema{{Name: "workflows", Required: true}}}
}

// BoundedContextSchema is the schema of a bounded_context block's body.
func BoundedContextSchema() hcl.BodySchema {
	return hcl.BodySchema{
		Attributes: []hcl.AttributeSchema{{Name: "title"}, {Name: "description"}, {Name: "external"}, {Name: "owner"}},
		Blocks: []hcl.BlockHeaderSchema{
			{Type: "aggregate", LabelNames: []string{"name"}},
			{Type: "field_type", LabelNames: []string{"name"}},
			{Type: "event", LabelNames: []string{"id"}},
		},
	}
}

// AggregateSchema is the schema of an aggregate block's body.
func AggregateSchema() hcl.BodySchema {
	return hcl.BodySchema{Attributes: []hcl.AttributeSchema{{Name: "title"}, {Name: "description"}, {Name: "identity"}}}
}

// EventSchema is the schema of an event block's body.
func EventSchema() hcl.BodySchema {
	return hcl.BodySchema{
		Attributes: []hcl.AttributeSchema{
			{Name: "group_id"}, {Name: "tags"}, {Name: "title"}, {Name: "description"},
			{Name: "aggregate"}, {Name: "aggregate_dependencies"}, {Name: "service"}, {Name: "sketched"},
			{Name: "prototype"}, {Name: "list_element"}, {Name: "fields"},
		},
		Blocks: []hcl.BlockHeaderSchema{{Type: "field", LabelNames: []string{"name"}}},
	}
}

// WorkflowSchema is the schema of a state_change/state_view/automation
// block's body.
func WorkflowSchema() hcl.BodySchema {
	return hcl.BodySchema{
		Attributes: []hcl.AttributeSchema{{Name: "title"}, {Name: "status"}, {Name: "description"}, {Name: "owner"}},
		Blocks: []hcl.BlockHeaderSchema{
			{Type: "command", LabelNames: []string{"id"}}, {Type: "readmodel", LabelNames: []string{"id"}},
			{Type: "screen", LabelNames: []string{"id"}}, {Type: "screen_image", LabelNames: []string{"id"}},
			{Type: "processor", LabelNames: []string{"id"}}, {Type: "table", LabelNames: []string{"id"}},
			{Type: "scenario", LabelNames: []string{"id"}}, {Type: "field_source"},
		},
	}
}

// ElementSchema is the schema of a command/readmodel/screen/processor
// block's body. kind selects the block type so readmodel can require
// question and screen can accept actor and kind.
func ElementSchema(kind string) hcl.BodySchema {
	attributes := []hcl.AttributeSchema{
		{Name: "group_id"}, {Name: "tags"}, {Name: "title"}, {Name: "description"},
		{Name: "aggregate"}, {Name: "aggregate_dependencies"}, {Name: "api_endpoint"}, {Name: "service"},
		{Name: "creates_aggregate"}, {Name: "external_trigger"}, {Name: "triggers"}, {Name: "sketched"}, {Name: "prototype"},
		{Name: "list_element"}, {Name: "from"}, {Name: "to"}, {Name: "fields"},
	}
	if kind == "readmodel" {
		attributes = append(attributes, hcl.AttributeSchema{Name: "question", Required: true})
	}
	if kind == "screen" {
		attributes = append(attributes, hcl.AttributeSchema{Name: "actor"}, hcl.AttributeSchema{Name: "kind"})
	}
	return hcl.BodySchema{Attributes: attributes, Blocks: []hcl.BlockHeaderSchema{{Type: "field", LabelNames: []string{"name"}}}}
}

// FieldSchema is the schema of a field/subfield block's body.
func FieldSchema() hcl.BodySchema {
	schema := FieldTypeSchema()
	schema.Attributes = append(schema.Attributes, hcl.AttributeSchema{Name: "correlation_key"}, hcl.AttributeSchema{Name: "deduplication_key"})
	return schema
}

// FieldTypeSchema is the schema of a field_type block's body. It is the field
// schema without the key flags, which state a role of one field.
func FieldTypeSchema() hcl.BodySchema {
	return hcl.BodySchema{
		Attributes: []hcl.AttributeSchema{
			{Name: "type"}, {Name: "example"}, {Name: "mapping"}, {Name: "optional"},
			{Name: "technical_attribute"}, {Name: "generated"}, {Name: "id_attribute"}, {Name: "pii"},
			{Name: "schema"}, {Name: "cardinality"},
		},
		Blocks: []hcl.BlockHeaderSchema{{Type: "subfield", LabelNames: []string{"name"}}},
	}
}

// FieldSourceSchema is the schema of a workflow field_source block's body.
func FieldSourceSchema() hcl.BodySchema {
	return hcl.BodySchema{Attributes: []hcl.AttributeSchema{{Name: "description"}, {Name: "inputs", Required: true}, {Name: "target", Required: true}}}
}

// TableSchema is the schema of a table block's body.
func TableSchema() hcl.BodySchema {
	return hcl.BodySchema{Attributes: []hcl.AttributeSchema{{Name: "title"}, {Name: "fields"}}, Blocks: []hcl.BlockHeaderSchema{{Type: "field", LabelNames: []string{"name"}}}}
}

// ScenarioSchema is the schema of a scenario block's body.
func ScenarioSchema() hcl.BodySchema {
	return hcl.BodySchema{
		Attributes: []hcl.AttributeSchema{{Name: "title"}, {Name: "description"}, {Name: "case"}, {Name: "empty_history"}},
		Blocks:     []hcl.BlockHeaderSchema{{Type: "given"}, {Type: "when"}, {Type: "then"}, {Type: "comment"}},
	}
}

// ScenarioStepSchema is the schema of a given/when/then block's body.
func ScenarioStepSchema() hcl.BodySchema {
	return hcl.BodySchema{
		Attributes: []hcl.AttributeSchema{
			{Name: "title"}, {Name: "tags"}, {Name: "examples"}, {Name: "event"}, {Name: "command"},
			{Name: "readmodel"}, {Name: "processor"}, {Name: "error"}, {Name: "error_kind"}, {Name: "expect_empty_list"}, {Name: "expect_no_dispatch"}, {Name: "fields"},
		},
		Blocks: []hcl.BlockHeaderSchema{{Type: "field", LabelNames: []string{"name"}}},
	}
}

// ActorSchema is the schema of an actor block's body.
func ActorSchema() hcl.BodySchema {
	return hcl.BodySchema{Attributes: []hcl.AttributeSchema{{Name: "title"}, {Name: "auth_required", Required: true}, {Name: "description"}}}
}

// OwnerSchema is the schema of a team/system block's body. kind selects the
// block type so system can accept external.
func OwnerSchema(kind string) hcl.BodySchema {
	attributes := []hcl.AttributeSchema{{Name: "title"}, {Name: "description"}}
	if kind == "system" {
		attributes = append(attributes, hcl.AttributeSchema{Name: "external"})
	}
	return hcl.BodySchema{Attributes: attributes}
}

// ChapterSchema is the schema of a chapter block's body.
func ChapterSchema() hcl.BodySchema {
	return hcl.BodySchema{Attributes: []hcl.AttributeSchema{{Name: "title"}, {Name: "description"}, {Name: "workflows", Required: true}}}
}

// StorylineSchema is the schema of a storyline block's body.
func StorylineSchema() hcl.BodySchema {
	return hcl.BodySchema{Attributes: []hcl.AttributeSchema{{Name: "title"}, {Name: "description"}, {Name: "chapters", Required: true}}}
}

// HotspotSchema is the schema of a hotspot block's body.
func HotspotSchema() hcl.BodySchema {
	return hcl.BodySchema{Attributes: []hcl.AttributeSchema{
		{Name: "question", Required: true}, {Name: "description"}, {Name: "on"}, {Name: "status"},
		{Name: "kind"}, {Name: "category"}, {Name: "options"}, {Name: "concerns"},
	}}
}

// LifecycleSchema is the schema of a lifecycle block's body.
func LifecycleSchema() hcl.BodySchema {
	return hcl.BodySchema{
		Attributes: []hcl.AttributeSchema{{Name: "title"}, {Name: "description"}, {Name: "aggregate", Required: true}},
		Blocks: []hcl.BlockHeaderSchema{
			{Type: "state", LabelNames: []string{"id"}},
			{Type: "transition", LabelNames: []string{"id"}},
			{Type: "invalid_transition", LabelNames: []string{"id"}},
		},
	}
}

// StateSchema is the schema of a lifecycle state block's body.
func StateSchema() hcl.BodySchema {
	return hcl.BodySchema{Attributes: []hcl.AttributeSchema{{Name: "title"}, {Name: "description"}, {Name: "end"}, {Name: "path"}}}
}

// TransitionSchema is the schema of a lifecycle transition block's body.
func TransitionSchema() hcl.BodySchema {
	return hcl.BodySchema{Attributes: []hcl.AttributeSchema{
		{Name: "title"}, {Name: "description"},
		{Name: "before", Required: true}, {Name: "after", Required: true}, {Name: "command", Required: true}, {Name: "events", Required: true},
	}}
}

// InvalidTransitionSchema is the schema of a lifecycle invalid_transition
// block's body.
func InvalidTransitionSchema() hcl.BodySchema {
	return hcl.BodySchema{Attributes: []hcl.AttributeSchema{
		{Name: "title"}, {Name: "description"},
		{Name: "before", Required: true}, {Name: "command", Required: true}, {Name: "reason", Required: true},
	}}
}

// EvidenceSourceSchema is the schema of an evidence_source block's body.
func EvidenceSourceSchema() hcl.BodySchema {
	return hcl.BodySchema{Attributes: []hcl.AttributeSchema{{Name: "title"}, {Name: "description"}, {Name: "kind", Required: true}, {Name: "location"}}}
}

// EvidenceSchema is the schema of an evidence block's body.
func EvidenceSchema() hcl.BodySchema {
	return hcl.BodySchema{Attributes: []hcl.AttributeSchema{
		{Name: "title"}, {Name: "description"},
		{Name: "on", Required: true}, {Name: "source"}, {Name: "certainty", Required: true}, {Name: "location"},
	}}
}

// DecisionSchema is the schema of a decision block's body.
func DecisionSchema() hcl.BodySchema {
	return hcl.BodySchema{Attributes: []hcl.AttributeSchema{
		{Name: "title"}, {Name: "description"},
		{Name: "statement", Required: true}, {Name: "reason", Required: true}, {Name: "kind"}, {Name: "signal"}, {Name: "on"},
	}}
}

// ScreenImageSchema is the schema of a screen_image block's body.
func ScreenImageSchema() hcl.BodySchema {
	return hcl.BodySchema{Attributes: []hcl.AttributeSchema{{Name: "title"}, {Name: "url"}}}
}

// CommentSchema is the schema of a comment block's body.
func CommentSchema() hcl.BodySchema {
	return hcl.BodySchema{Attributes: []hcl.AttributeSchema{{Name: "description", Required: true}}}
}
