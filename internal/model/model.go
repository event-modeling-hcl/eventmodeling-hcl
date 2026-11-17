// Package model lowers validated Event Modeling source into a canonical model.
//
// The model is independent of file layout: the story sequence comes only from
// the board, and every other collection is sorted by its qualified ID in byte
// order. Field order, scenario step order, and the order of explicit reference
// lists (from, to, the board, and the chapters of a storyline) keep their
// source order. TitlePresent records
// whether the source states a title, including a literal empty string.
package model

import (
	"bytes"
	"cmp"
	"encoding/json"
	"slices"
	"strings"

	sourcepkg "github.com/event-modeling-hcl/eventmodeling-hcl/internal/source"
	"github.com/event-modeling-hcl/eventmodeling-hcl/internal/syntax"
	"github.com/event-modeling-hcl/eventmodeling-hcl/internal/validator"
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/convert"
	ctyjson "github.com/zclconf/go-cty/cty/json"
)

type WorkflowKind string

const (
	StateChange WorkflowKind = "state_change"
	StateView   WorkflowKind = "state_view"
	Automation  WorkflowKind = "automation"
)

type ElementKind string

const (
	Command     ElementKind = "command"
	ReadModel   ElementKind = "readmodel"
	Screen      ElementKind = "screen"
	Processor   ElementKind = "processor"
	ScreenImage ElementKind = "screen_image"
	Table       ElementKind = "table"
)

type StepKind string

const (
	Given StepKind = "given"
	When  StepKind = "when"
	Then  StepKind = "then"
)

// Model is the canonical model. Workflows holds the board workflows in board
// order, then the off-board workflows in ID byte order. Board and OffBoard name
// the same workflows by ID.
type Model struct {
	Actors          []Actor          `json:"actors,omitempty"`
	Owners          []Owner          `json:"owners,omitempty"`
	Contexts        []Context        `json:"contexts,omitempty"`
	Board           []string         `json:"board,omitempty"`
	OffBoard        []string         `json:"off_board,omitempty"`
	Workflows       []Workflow       `json:"workflows,omitempty"`
	Chapters        []Chapter        `json:"chapters,omitempty"`
	Storylines      []Storyline      `json:"storylines,omitempty"`
	Hotspots        []Hotspot        `json:"hotspots,omitempty"`
	Lifecycles      []Lifecycle      `json:"lifecycles,omitempty"`
	EvidenceSources []EvidenceSource `json:"evidence_sources,omitempty"`
	Evidence        []Evidence       `json:"evidence,omitempty"`
	Decisions       []Decision       `json:"decisions,omitempty"`
	Edges           []Edge           `json:"edges,omitempty"`
}

type Actor struct {
	ID           string `json:"id"`
	Title        string `json:"title,omitempty"`
	TitlePresent bool   `json:"title_present,omitempty"`
	AuthRequired bool   `json:"auth_required"`
	Description  string `json:"description,omitempty"`
}

type Owner struct {
	Kind         string `json:"kind"`
	ID           string `json:"id"`
	Title        string `json:"title,omitempty"`
	TitlePresent bool   `json:"title_present,omitempty"`
	Description  string `json:"description,omitempty"`
	External     bool   `json:"external,omitempty"`
}

type Context struct {
	ID           string      `json:"id"`
	Title        string      `json:"title,omitempty"`
	TitlePresent bool        `json:"title_present,omitempty"`
	Description  string      `json:"description,omitempty"`
	External     bool        `json:"external,omitempty"`
	Owner        string      `json:"owner,omitempty"`
	Aggregates   []Aggregate `json:"aggregates,omitempty"`
	FieldTypes   []FieldType `json:"field_types,omitempty"`
	Events       []Event     `json:"events,omitempty"`
}

type Aggregate struct {
	ID           string `json:"id"`
	Title        string `json:"title,omitempty"`
	TitlePresent bool   `json:"title_present,omitempty"`
	Description  string `json:"description,omitempty"`
	// Identity is the qualified field_type.<context>.<id> that names one
	// stream of the aggregate, or empty when the aggregate states none.
	Identity string `json:"identity,omitempty"`
}

type FieldType struct {
	ID                 string          `json:"id"`
	Type               string          `json:"type"`
	Cardinality        string          `json:"cardinality,omitempty"`
	Mapping            string          `json:"mapping,omitempty"`
	Optional           bool            `json:"optional,omitempty"`
	TechnicalAttribute bool            `json:"technical_attribute,omitempty"`
	Generated          bool            `json:"generated,omitempty"`
	IDAttribute        bool            `json:"id_attribute,omitempty"`
	PII                bool            `json:"pii,omitempty"`
	Schema             string          `json:"schema,omitempty"`
	Example            json.RawMessage `json:"example,omitempty"`
	Fields             []Field         `json:"fields,omitempty"`
}

type Event struct {
	ID           string       `json:"id"`
	Title        string       `json:"title,omitempty"`
	TitlePresent bool         `json:"title_present,omitempty"`
	Semantic     Semantic     `json:"semantic"`
	Presentation Presentation `json:"presentation"`
	Fields       []Field      `json:"fields,omitempty"`
}

type Workflow struct {
	Kind         WorkflowKind  `json:"kind"`
	ID           string        `json:"id"`
	Title        string        `json:"title,omitempty"`
	TitlePresent bool          `json:"title_present,omitempty"`
	Status       string        `json:"status,omitempty"`
	Owner        string        `json:"owner,omitempty"`
	Description  string        `json:"description,omitempty"`
	Elements     []Element     `json:"elements,omitempty"`
	Scenarios    []Scenario    `json:"scenarios,omitempty"`
	FieldSources []FieldSource `json:"field_sources,omitempty"`
}

// FieldSource states that the value of the target field comes from the input
// fields along the canonical edges of its workflow. Description holds the
// rule of a derived value as prose. The model never executes it.
type FieldSource struct {
	Description string           `json:"description,omitempty"`
	Inputs      []FieldReference `json:"inputs"`
	Target      FieldReference   `json:"target"`
}

// FieldReference names one field definition. Reference is the source text.
// Element is the qualified element ID (event.<context>.<id> or
// <kind>.<workflow>.<id>). Path lists the field names from the top-level
// field to the last subfield. A list ancestor names the field definition
// inside each item, not a row.
type FieldReference struct {
	Reference string   `json:"reference"`
	Element   string   `json:"element"`
	Path      []string `json:"path"`
}

type Element struct {
	Kind         ElementKind  `json:"kind"`
	ID           string       `json:"id"`
	Title        string       `json:"title,omitempty"`
	TitlePresent bool         `json:"title_present,omitempty"`
	Semantic     Semantic     `json:"semantic"`
	Presentation Presentation `json:"presentation"`
	Fields       []Field      `json:"fields,omitempty"`
	From         []string     `json:"from,omitempty"`
	To           []string     `json:"to,omitempty"`
}

type Semantic struct {
	Description           string   `json:"description,omitempty"`
	Aggregate             string   `json:"aggregate,omitempty"`
	AggregateDependencies []string `json:"aggregate_dependencies,omitempty"`
	APIEndpoint           string   `json:"api_endpoint,omitempty"`
	Service               string   `json:"service,omitempty"`
	CreatesAggregate      bool     `json:"creates_aggregate,omitempty"`
	ExternalTrigger       bool     `json:"external_trigger,omitempty"`
	Triggers              []string `json:"triggers,omitempty"`
	Question              string   `json:"question,omitempty"`
	Actor                 string   `json:"actor,omitempty"`
	// ScreenKind is the effective kind of a screen, "ui" or "api"; other
	// elements leave it empty.
	ScreenKind string `json:"screen_kind,omitempty"`
}

type Presentation struct {
	GroupID   string   `json:"group_id,omitempty"`
	Tags      []string `json:"tags,omitempty"`
	Sketched  bool     `json:"sketched,omitempty"`
	Prototype bool     `json:"prototype,omitempty"`
	// PrototypeData retains the object; Prototype remains the presence flag.
	PrototypeData json.RawMessage `json:"prototype_data,omitempty"`
	ListElement   bool            `json:"list_element,omitempty"`
	URL           string          `json:"url,omitempty"`
}

type Field struct {
	Name               string          `json:"name"`
	Type               string          `json:"type"`
	Cardinality        string          `json:"cardinality,omitempty"`
	Mapping            string          `json:"mapping,omitempty"`
	Optional           bool            `json:"optional,omitempty"`
	TechnicalAttribute bool            `json:"technical_attribute,omitempty"`
	Generated          bool            `json:"generated,omitempty"`
	IDAttribute        bool            `json:"id_attribute,omitempty"`
	CorrelationKey     bool            `json:"correlation_key,omitempty"`
	DeduplicationKey   bool            `json:"deduplication_key,omitempty"`
	PII                bool            `json:"pii,omitempty"`
	Schema             string          `json:"schema,omitempty"`
	Example            json.RawMessage `json:"example,omitempty"`
	Fields             []Field         `json:"fields,omitempty"`
	// Overrides records explicitly supplied metadata on a reusable-type field,
	// including false and empty values that otherwise look like omission.
	Overrides []string `json:"-"`
}

// Scenario holds Case, the stated scenario case, empty when omitted, and
// EmptyHistory, which states the read model before any event.
type Scenario struct {
	ID           string   `json:"id"`
	Title        string   `json:"title,omitempty"`
	TitlePresent bool     `json:"title_present,omitempty"`
	Description  string   `json:"description,omitempty"`
	Case         string   `json:"case,omitempty"`
	EmptyHistory bool     `json:"empty_history,omitempty"`
	Steps        []Step   `json:"steps,omitempty"`
	Comments     []string `json:"comments,omitempty"`
}

// Step is one given, when, or then step. A then step with Target "command"
// states that the processor issues the command, or with ExpectNoDispatch
// that it does not issue it. ErrorKind is the stable name of the refusal that
// an error step states. It is empty when the source omits it.
type Step struct {
	Kind             StepKind        `json:"kind"`
	Title            string          `json:"title,omitempty"`
	TitlePresent     bool            `json:"title_present,omitempty"`
	Tags             []string        `json:"tags,omitempty"`
	Target           string          `json:"target"`
	Ref              string          `json:"ref,omitempty"`
	Error            string          `json:"error,omitempty"`
	ErrorKind        string          `json:"error_kind,omitempty"`
	Examples         json.RawMessage `json:"examples,omitempty"`
	ExpectEmptyList  bool            `json:"expect_empty_list,omitempty"`
	ExpectNoDispatch bool            `json:"expect_no_dispatch,omitempty"`
	Fields           []Field         `json:"fields,omitempty"`
}

// Chapter is a membership set: Workflows lists workflow.<id> references sorted
// by ID and sets no board order.
type Chapter struct {
	ID           string   `json:"id"`
	Title        string   `json:"title,omitempty"`
	TitlePresent bool     `json:"title_present,omitempty"`
	Description  string   `json:"description,omitempty"`
	Workflows    []string `json:"workflows,omitempty"`
}

// Storyline groups chapters. Chapters lists chapter.<id> references in the
// order of the source list, which is the reading order of the chapters. A
// storyline sets no board order.
type Storyline struct {
	ID           string   `json:"id"`
	Title        string   `json:"title,omitempty"`
	TitlePresent bool     `json:"title_present,omitempty"`
	Description  string   `json:"description,omitempty"`
	Chapters     []string `json:"chapters,omitempty"`
}

// Hotspot is a workshop record. Status and HotspotKind are effective values:
// "open" when the source omits status, and "question" when it omits kind.
type Hotspot struct {
	ID          string   `json:"id"`
	Question    string   `json:"question"`
	Description string   `json:"description,omitempty"`
	On          string   `json:"on,omitempty"`
	Status      string   `json:"status"`
	HotspotKind string   `json:"hotspot_kind"`
	Category    string   `json:"category,omitempty"`
	Options     []string `json:"options,omitempty"`
	Concerns    string   `json:"concerns,omitempty"`
}

// Lifecycle holds the states of the streams of one aggregate and the moves
// between them. States, Transitions, and InvalidTransitions are in ID byte
// order. A lifecycle adds no flow edge.
type Lifecycle struct {
	ID                 string              `json:"id"`
	Title              string              `json:"title,omitempty"`
	TitlePresent       bool                `json:"title_present,omitempty"`
	Description        string              `json:"description,omitempty"`
	Aggregate          string              `json:"aggregate"`
	States             []State             `json:"states,omitempty"`
	Transitions        []Transition        `json:"transitions,omitempty"`
	InvalidTransitions []InvalidTransition `json:"invalid_transitions,omitempty"`
}

type State struct {
	ID           string `json:"id"`
	Title        string `json:"title,omitempty"`
	TitlePresent bool   `json:"title_present,omitempty"`
	Description  string `json:"description,omitempty"`
	End          bool   `json:"end,omitempty"`
	Path         string `json:"path,omitempty"`
}

// Transition is a valid move. An empty Before states that the transition
// starts the stream. Before and Events keep source order.
type Transition struct {
	ID           string   `json:"id"`
	Title        string   `json:"title,omitempty"`
	TitlePresent bool     `json:"title_present,omitempty"`
	Description  string   `json:"description,omitempty"`
	Command      string   `json:"command"`
	Events       []string `json:"events"`
	Before       []string `json:"before"`
	After        string   `json:"after"`
}

type InvalidTransition struct {
	ID           string   `json:"id"`
	Title        string   `json:"title,omitempty"`
	TitlePresent bool     `json:"title_present,omitempty"`
	Description  string   `json:"description,omitempty"`
	Command      string   `json:"command"`
	Reason       string   `json:"reason"`
	Before       []string `json:"before"`
}

type EvidenceSource struct {
	ID           string `json:"id"`
	Title        string `json:"title,omitempty"`
	TitlePresent bool   `json:"title_present,omitempty"`
	Description  string `json:"description,omitempty"`
	SourceKind   string `json:"source_kind"`
	Location     string `json:"location,omitempty"`
}

type Evidence struct {
	ID           string `json:"id"`
	Title        string `json:"title,omitempty"`
	TitlePresent bool   `json:"title_present,omitempty"`
	Description  string `json:"description,omitempty"`
	Certainty    string `json:"certainty"`
	Location     string `json:"location,omitempty"`
	Source       string `json:"source,omitempty"`
	On           string `json:"on"`
}

// Decision is one choice that shapes the model. DecisionKind is the effective
// kind: "choice" when the source omits kind. A decision never changes a
// diagnostic.
type Decision struct {
	ID           string `json:"id"`
	Title        string `json:"title,omitempty"`
	TitlePresent bool   `json:"title_present,omitempty"`
	Description  string `json:"description,omitempty"`
	DecisionKind string `json:"decision_kind"`
	Signal       string `json:"signal,omitempty"`
	Statement    string `json:"statement"`
	Reason       string `json:"reason"`
	On           string `json:"on,omitempty"`
}

// Edge is one canonical flow edge of a workflow. External is true iff From is
// a catalog event whose owning bounded_context sets external = true.
type Edge struct {
	WorkflowID string `json:"workflow_id"`
	From       string `json:"from"`
	To         string `json:"to"`
	External   bool   `json:"external,omitempty"`
}

// Build lowers a validated source document into the canonical Model. It is a
// pure transformation: parsing and core validation have already succeeded.
func Build(doc *validator.ValidatedDocument) *Model {
	sourceDocument := doc.Source()
	content, _ := syntax.Content(sourceDocument.Parsed().Body(), syntax.ModelSchema())
	model := &Model{}
	var workflows []Workflow
	for _, block := range content.Blocks {
		if block.Type == "board" {
			model.Board = decodeBoard(block)
			continue
		}
		if len(block.Labels) == 0 {
			continue
		}
		switch block.Type {
		case "actor":
			model.Actors = append(model.Actors, decodeActor(block))
		case "team", "system":
			model.Owners = append(model.Owners, decodeOwner(block))
		case "bounded_context":
			model.Contexts = append(model.Contexts, decodeContext(block, sourceDocument))
		case "chapter":
			model.Chapters = append(model.Chapters, decodeChapter(block))
		case "storyline":
			model.Storylines = append(model.Storylines, decodeStoryline(block))
		case "hotspot":
			model.Hotspots = append(model.Hotspots, decodeHotspot(block))
		case "lifecycle":
			model.Lifecycles = append(model.Lifecycles, decodeLifecycle(block))
		case "evidence_source":
			model.EvidenceSources = append(model.EvidenceSources, decodeEvidenceSource(block))
		case "evidence":
			model.Evidence = append(model.Evidence, decodeEvidence(block))
		case "decision":
			model.Decisions = append(model.Decisions, decodeDecision(block))
		case "state_change", "state_view", "automation":
			workflows = append(workflows, decodeWorkflow(block, sourceDocument))
		}
	}
	slices.SortFunc(model.Actors, func(a, b Actor) int { return cmp.Compare(a.ID, b.ID) })
	slices.SortFunc(model.Owners, func(a, b Owner) int { return cmp.Compare(a.Kind+"."+a.ID, b.Kind+"."+b.ID) })
	slices.SortFunc(model.Contexts, func(a, b Context) int { return cmp.Compare(a.ID, b.ID) })
	slices.SortFunc(model.Chapters, func(a, b Chapter) int { return cmp.Compare(a.ID, b.ID) })
	slices.SortFunc(model.Storylines, func(a, b Storyline) int { return cmp.Compare(a.ID, b.ID) })
	slices.SortFunc(model.Hotspots, func(a, b Hotspot) int { return cmp.Compare(a.ID, b.ID) })
	slices.SortFunc(model.Lifecycles, func(a, b Lifecycle) int { return cmp.Compare(a.ID, b.ID) })
	slices.SortFunc(model.EvidenceSources, func(a, b EvidenceSource) int { return cmp.Compare(a.ID, b.ID) })
	slices.SortFunc(model.Evidence, func(a, b Evidence) int { return cmp.Compare(a.ID, b.ID) })
	slices.SortFunc(model.Decisions, func(a, b Decision) int { return cmp.Compare(a.ID, b.ID) })
	model.Workflows, model.OffBoard = orderWorkflows(workflows, model.Board)
	model.Edges = buildEdges(model.Workflows, externalContexts(model.Contexts))
	return model
}

// decodeBoard returns the IDs of the board's workflows in list order.
func decodeBoard(block *hcl.Block) []string {
	content, _ := syntax.Content(block.Body, syntax.BoardSchema())
	references := traversalList(content.Attributes["workflows"])
	ids := make([]string, 0, len(references))
	for _, reference := range references {
		ids = append(ids, strings.TrimPrefix(reference, "workflow."))
	}
	return ids
}

// orderWorkflows returns the workflows in story order — board workflows in
// board order, then the off-board workflows in ID byte order — and the IDs of
// the off-board workflows.
func orderWorkflows(workflows []Workflow, board []string) ([]Workflow, []string) {
	byID := make(map[string]Workflow, len(workflows))
	for _, workflow := range workflows {
		byID[workflow.ID] = workflow
	}
	ordered := make([]Workflow, 0, len(workflows))
	for _, id := range board {
		ordered = append(ordered, byID[id])
		delete(byID, id)
	}
	var offBoard []string
	for _, workflow := range workflows {
		if _, unlisted := byID[workflow.ID]; unlisted {
			offBoard = append(offBoard, workflow.ID)
		}
	}
	slices.Sort(offBoard)
	for _, id := range offBoard {
		ordered = append(ordered, byID[id])
	}
	return ordered, offBoard
}

// externalContexts returns the IDs of the bounded contexts that set
// external = true.
func externalContexts(contexts []Context) map[string]bool {
	external := map[string]bool{}
	for _, context := range contexts {
		if context.External {
			external[context.ID] = true
		}
	}
	return external
}

// buildEdges lists the canonical edges of every workflow: workflows in story
// order, each workflow's elements in their order, and each element's to
// targets, then its from sources, in list order. An edge from a catalog event
// of an external context is marked External.
func buildEdges(workflows []Workflow, external map[string]bool) []Edge {
	var edges []Edge
	for _, workflow := range workflows {
		for _, element := range workflow.Elements {
			owner := string(element.Kind) + "." + element.ID
			for _, target := range element.To {
				edges = append(edges, Edge{WorkflowID: workflow.ID, From: owner, To: target})
			}
			for _, source := range element.From {
				edges = append(edges, Edge{WorkflowID: workflow.ID, From: source, To: owner, External: fromExternalContext(source, external)})
			}
		}
	}
	return edges
}

// fromExternalContext reports whether reference is event.<context>.<id> of a
// context in external.
func fromExternalContext(reference string, external map[string]bool) bool {
	parts := strings.Split(reference, ".")
	return len(parts) == 3 && parts[0] == "event" && external[parts[1]]
}

func decodeActor(block *hcl.Block) Actor {
	content, _ := syntax.Content(block.Body, syntax.ActorSchema())
	authRequired, _ := boolValue(content.Attributes["auth_required"])
	return Actor{ID: block.Labels[0], Title: stringValue(content.Attributes["title"]), TitlePresent: content.Attributes["title"] != nil, AuthRequired: authRequired, Description: stringValue(content.Attributes["description"])}
}

func decodeOwner(block *hcl.Block) Owner {
	content, _ := syntax.Content(block.Body, syntax.OwnerSchema(block.Type))
	external, _ := boolValue(content.Attributes["external"])
	return Owner{Kind: block.Type, ID: block.Labels[0], Title: stringValue(content.Attributes["title"]), TitlePresent: content.Attributes["title"] != nil, Description: stringValue(content.Attributes["description"]), External: external}
}

func decodeContext(block *hcl.Block, document *sourcepkg.Document) Context {
	content, _ := syntax.Content(block.Body, syntax.BoundedContextSchema())
	external, _ := boolValue(content.Attributes["external"])
	context := Context{ID: block.Labels[0], Title: stringValue(content.Attributes["title"]), TitlePresent: content.Attributes["title"] != nil, Description: stringValue(content.Attributes["description"]), External: external, Owner: traversalValue(content.Attributes["owner"])}
	fc := fieldContext{contextID: block.Labels[0], document: document}
	for _, child := range content.Blocks {
		switch child.Type {
		case "aggregate":
			context.Aggregates = append(context.Aggregates, decodeAggregate(child, block.Labels[0]))
		case "field_type":
			context.FieldTypes = append(context.FieldTypes, decodeFieldType(child, fc))
		case "event":
			context.Events = append(context.Events, decodeEvent(child, fc))
		}
	}
	slices.SortFunc(context.Aggregates, func(a, b Aggregate) int { return cmp.Compare(a.ID, b.ID) })
	slices.SortFunc(context.FieldTypes, func(a, b FieldType) int { return cmp.Compare(a.ID, b.ID) })
	slices.SortFunc(context.Events, func(a, b Event) int { return cmp.Compare(a.ID, b.ID) })
	return context
}

func decodeAggregate(block *hcl.Block, contextID string) Aggregate {
	content, _ := syntax.Content(block.Body, syntax.AggregateSchema())
	return Aggregate{ID: block.Labels[0], Title: stringValue(content.Attributes["title"]), TitlePresent: content.Attributes["title"] != nil, Description: stringValue(content.Attributes["description"]), Identity: sourcepkg.CanonicalFieldTypeReference(contextID, traversalValue(content.Attributes["identity"]))}
}

func decodeFieldType(block *hcl.Block, fc fieldContext) FieldType {
	content, _ := syntax.Content(block.Body, syntax.FieldTypeSchema())
	idAttribute, _ := boolValue(content.Attributes["id_attribute"])
	pii, _ := boolValue(content.Attributes["pii"])
	optional, _ := boolValue(content.Attributes["optional"])
	technical, _ := boolValue(content.Attributes["technical_attribute"])
	generated, _ := boolValue(content.Attributes["generated"])
	return FieldType{ID: block.Labels[0], Type: stringValue(content.Attributes["type"]), Cardinality: stringValue(content.Attributes["cardinality"]), Mapping: stringValue(content.Attributes["mapping"]), Optional: optional, TechnicalAttribute: technical, Generated: generated, IDAttribute: idAttribute, PII: pii, Schema: stringValue(content.Attributes["schema"]), Example: jsonValue(content.Attributes["example"], fc.document.Parsed()), Fields: decodeFields(content.Blocks, fc)}
}

func decodeEvent(block *hcl.Block, fc fieldContext) Event {
	content, _ := syntax.Content(block.Body, syntax.EventSchema())
	return Event{ID: block.Labels[0], Title: stringValue(content.Attributes["title"]), TitlePresent: content.Attributes["title"] != nil, Semantic: semanticFrom(content.Attributes), Presentation: presentationFrom(content.Attributes, fc.document.Parsed()), Fields: decodeElementFields(content, fc)}
}

func decodeWorkflow(block *hcl.Block, document *sourcepkg.Document) Workflow {
	content, _ := syntax.Content(block.Body, syntax.WorkflowSchema())
	workflow := Workflow{Kind: mustWorkflowKind(block.Type), ID: block.Labels[0], Title: stringValue(content.Attributes["title"]), TitlePresent: content.Attributes["title"] != nil, Status: stringValue(content.Attributes["status"]), Owner: traversalValue(content.Attributes["owner"]), Description: stringValue(content.Attributes["description"])}
	for _, child := range content.Blocks {
		switch child.Type {
		case "command", "readmodel", "screen", "processor", "screen_image", "table":
			workflow.Elements = append(workflow.Elements, decodeElement(child, document))
		case "scenario":
			workflow.Scenarios = append(workflow.Scenarios, decodeScenario(child, document))
		case "field_source":
			workflow.FieldSources = append(workflow.FieldSources, decodeFieldSource(child, block.Labels[0]))
		}
	}
	slices.SortFunc(workflow.FieldSources, func(a, b FieldSource) int { return cmp.Compare(a.Target.Reference, b.Target.Reference) })
	slices.SortFunc(workflow.Elements, func(a, b Element) int {
		return cmp.Compare(string(a.Kind)+"."+a.ID, string(b.Kind)+"."+b.ID)
	})
	slices.SortFunc(workflow.Scenarios, func(a, b Scenario) int { return cmp.Compare(a.ID, b.ID) })
	return workflow
}

func decodeElement(block *hcl.Block, document *sourcepkg.Document) Element {
	content, _ := syntax.Content(block.Body, elementSchemaFor(block.Type))
	semantic := semanticFrom(content.Attributes)
	if block.Type == "screen" {
		semantic.ScreenKind = cmp.Or(stringValue(content.Attributes["kind"]), "ui")
	}
	return Element{Kind: mustElementKind(block.Type), ID: block.Labels[0], Title: stringValue(content.Attributes["title"]), TitlePresent: content.Attributes["title"] != nil, Semantic: semantic, Presentation: presentationFrom(content.Attributes, document.Parsed()), Fields: decodeElementFields(content, fieldContext{document: document}), From: traversalList(content.Attributes["from"]), To: traversalList(content.Attributes["to"])}
}

func decodeScenario(block *hcl.Block, document *sourcepkg.Document) Scenario {
	content, _ := syntax.Content(block.Body, syntax.ScenarioSchema())
	emptyHistory, _ := boolValue(content.Attributes["empty_history"])
	scenario := Scenario{ID: block.Labels[0], Title: stringValue(content.Attributes["title"]), TitlePresent: content.Attributes["title"] != nil, Description: stringValue(content.Attributes["description"]), Case: stringValue(content.Attributes["case"]), EmptyHistory: emptyHistory}
	for _, child := range content.Blocks {
		if child.Type == "comment" {
			comment, _ := syntax.Content(child.Body, syntax.CommentSchema())
			scenario.Comments = append(scenario.Comments, stringValue(comment.Attributes["description"]))
			continue
		}
		step := decodeStep(child, document)
		scenario.Steps = append(scenario.Steps, step)
	}
	return scenario
}

func decodeStep(block *hcl.Block, document *sourcepkg.Document) Step {
	content, _ := syntax.Content(block.Body, syntax.ScenarioStepSchema())
	step := Step{Kind: mustStepKind(block.Type), Title: stringValue(content.Attributes["title"]), TitlePresent: content.Attributes["title"] != nil, Tags: stringList(content.Attributes["tags"]), Examples: jsonValue(content.Attributes["examples"], document.Parsed()), ExpectEmptyList: boolValueOrFalse(content.Attributes["expect_empty_list"]), ExpectNoDispatch: boolValueOrFalse(content.Attributes["expect_no_dispatch"]), Fields: decodeElementFields(content, fieldContext{document: document})}
	for _, target := range []string{"event", "command", "readmodel", "processor", "error"} {
		attribute := content.Attributes[target]
		if attribute == nil {
			continue
		}
		step.Target = target
		if target == "error" {
			step.Error = stringValue(attribute)
			step.ErrorKind = stringValue(content.Attributes["error_kind"])
		} else {
			step.Ref = traversalValue(attribute)
		}
		break
	}
	return step
}

// jsonValue rebuilds the JSON that a literal HCL expression denotes from its
// syntax tree. Object keys keep their exact source spelling and order, which
// evaluating to a cty value would normalize and could merge. The spelling is
// read from the parsed file that contains the expression. Expressions that
// are not literals yield nil.
func jsonValue(attribute *hcl.Attribute, parsed *syntax.Document) json.RawMessage {
	if attribute == nil {
		return nil
	}
	var buffer bytes.Buffer
	if !writeLiteralJSON(&buffer, attribute.Expr, parsed) {
		return nil
	}
	return buffer.Bytes()
}

func writeLiteralJSON(buffer *bytes.Buffer, expression hcl.Expression, parsed *syntax.Document) bool {
	switch expression := expression.(type) {
	case *hclsyntax.ParenthesesExpr:
		return writeLiteralJSON(buffer, expression.Expression, parsed)
	case *hclsyntax.TupleConsExpr:
		buffer.WriteByte('[')
		for index, item := range expression.Exprs {
			if index > 0 {
				buffer.WriteByte(',')
			}
			if !writeLiteralJSON(buffer, item, parsed) {
				return false
			}
		}
		buffer.WriteByte(']')
		return true
	case *hclsyntax.ObjectConsExpr:
		var keys []string
		var values []json.RawMessage
		positions := map[string]int{}
		for _, item := range expression.Items {
			key, ok := literalObjectKey(item.KeyExpr, parsed)
			if !ok {
				return false
			}
			var value bytes.Buffer
			if !writeLiteralJSON(&value, item.ValueExpr, parsed) {
				return false
			}
			if position, seen := positions[key]; seen {
				values[position] = value.Bytes()
				continue
			}
			positions[key] = len(keys)
			keys = append(keys, key)
			values = append(values, value.Bytes())
		}
		buffer.WriteByte('{')
		for index, key := range keys {
			if index > 0 {
				buffer.WriteByte(',')
			}
			encodedKey, err := json.Marshal(key)
			if err != nil {
				return false
			}
			buffer.Write(encodedKey)
			buffer.WriteByte(':')
			buffer.Write(values[index])
		}
		buffer.WriteByte('}')
		return true
	}
	value, diagnostics := expression.Value(nil)
	if diagnostics.HasErrors() || !value.IsWhollyKnown() {
		return false
	}
	if value.IsNull() {
		buffer.WriteString("null")
		return true
	}
	encoded, err := ctyjson.Marshal(value, value.Type())
	if err != nil {
		return false
	}
	buffer.Write(encoded)
	return true
}

// literalObjectKey returns an object constructor key's literal text. A bare
// identifier or quoted string without interpolation is read from the source
// bytes so its Unicode form is not normalized; any other key must evaluate
// without variables or functions.
func literalObjectKey(key hclsyntax.Expression, parsed *syntax.Document) (string, bool) {
	if keyword := hcl.ExprAsKeyword(key); keyword != "" {
		return keyword, true
	}
	if wrapper, ok := key.(*hclsyntax.ObjectConsKeyExpr); ok {
		if template, ok := wrapper.Wrapped.(*hclsyntax.TemplateExpr); ok {
			if text, ok := literalTemplateText(template, parsed); ok {
				return text, true
			}
		}
	}
	value, diagnostics := key.Value(nil)
	if diagnostics.HasErrors() || value.IsNull() || !value.IsWhollyKnown() {
		return "", false
	}
	converted, err := convert.Convert(value, cty.String)
	if err != nil {
		return "", false
	}
	return converted.AsString(), true
}

// literalTemplateText decodes a quoted template made only of literal text from
// the bytes of the file that contains it, resolving escape sequences without
// Unicode normalization.
func literalTemplateText(template *hclsyntax.TemplateExpr, parsed *syntax.Document) (string, bool) {
	for _, part := range template.Parts {
		if _, ok := part.(*hclsyntax.LiteralValueExpr); !ok {
			return "", false
		}
	}
	rng := template.Range()
	source := parsed.SourceOf(rng)
	if rng.Start.Byte < 0 || rng.End.Byte > len(source) || rng.Start.Byte >= rng.End.Byte {
		return "", false
	}
	tokens, diagnostics := hclsyntax.LexExpression(source[rng.Start.Byte:rng.End.Byte], rng.Filename, rng.Start)
	if diagnostics.HasErrors() || len(tokens) == 0 || tokens[0].Type != hclsyntax.TokenOQuote {
		return "", false
	}
	var text strings.Builder
	for _, token := range tokens {
		if token.Type == hclsyntax.TokenOQuote || token.Type == hclsyntax.TokenCQuote || token.Type == hclsyntax.TokenEOF {
			continue
		}
		if token.Type != hclsyntax.TokenQuotedLit {
			return "", false
		}
		literal, diagnostics := hclsyntax.ParseStringLiteralToken(token)
		if diagnostics.HasErrors() {
			return "", false
		}
		text.WriteString(literal)
	}
	return text.String(), true
}

func decodeChapter(block *hcl.Block) Chapter {
	content, _ := syntax.Content(block.Body, syntax.ChapterSchema())
	workflows := traversalList(content.Attributes["workflows"])
	slices.Sort(workflows)
	return Chapter{ID: block.Labels[0], Title: stringValue(content.Attributes["title"]), TitlePresent: content.Attributes["title"] != nil, Description: stringValue(content.Attributes["description"]), Workflows: workflows}
}

// decodeStoryline keeps the chapters list in source order.
func decodeStoryline(block *hcl.Block) Storyline {
	content, _ := syntax.Content(block.Body, syntax.StorylineSchema())
	return Storyline{ID: block.Labels[0], Title: stringValue(content.Attributes["title"]), TitlePresent: content.Attributes["title"] != nil, Description: stringValue(content.Attributes["description"]), Chapters: traversalList(content.Attributes["chapters"])}
}

func decodeHotspot(block *hcl.Block) Hotspot {
	content, _ := syntax.Content(block.Body, syntax.HotspotSchema())
	return Hotspot{ID: block.Labels[0], Question: stringValue(content.Attributes["question"]), Description: stringValue(content.Attributes["description"]), On: traversalValue(content.Attributes["on"]), Status: cmp.Or(stringValue(content.Attributes["status"]), "open"), HotspotKind: cmp.Or(stringValue(content.Attributes["kind"]), "question"), Category: stringValue(content.Attributes["category"]), Options: stringList(content.Attributes["options"]), Concerns: stringValue(content.Attributes["concerns"])}
}

func decodeLifecycle(block *hcl.Block) Lifecycle {
	content, _ := syntax.Content(block.Body, syntax.LifecycleSchema())
	lifecycle := Lifecycle{ID: block.Labels[0], Title: stringValue(content.Attributes["title"]), TitlePresent: content.Attributes["title"] != nil, Description: stringValue(content.Attributes["description"]), Aggregate: traversalValue(content.Attributes["aggregate"])}
	for _, child := range content.Blocks {
		switch child.Type {
		case "state":
			state, _ := syntax.Content(child.Body, syntax.StateSchema())
			lifecycle.States = append(lifecycle.States, State{ID: child.Labels[0], Title: stringValue(state.Attributes["title"]), TitlePresent: state.Attributes["title"] != nil, Description: stringValue(state.Attributes["description"]), End: boolValueOrFalse(state.Attributes["end"]), Path: stringValue(state.Attributes["path"])})
		case "transition":
			transition, _ := syntax.Content(child.Body, syntax.TransitionSchema())
			lifecycle.Transitions = append(lifecycle.Transitions, Transition{ID: child.Labels[0], Title: stringValue(transition.Attributes["title"]), TitlePresent: transition.Attributes["title"] != nil, Description: stringValue(transition.Attributes["description"]), Command: traversalValue(transition.Attributes["command"]), Events: nonNil(traversalList(transition.Attributes["events"])), Before: nonNil(traversalList(transition.Attributes["before"])), After: traversalValue(transition.Attributes["after"])})
		case "invalid_transition":
			invalid, _ := syntax.Content(child.Body, syntax.InvalidTransitionSchema())
			lifecycle.InvalidTransitions = append(lifecycle.InvalidTransitions, InvalidTransition{ID: child.Labels[0], Title: stringValue(invalid.Attributes["title"]), TitlePresent: invalid.Attributes["title"] != nil, Description: stringValue(invalid.Attributes["description"]), Command: traversalValue(invalid.Attributes["command"]), Reason: stringValue(invalid.Attributes["reason"]), Before: nonNil(traversalList(invalid.Attributes["before"]))})
		}
	}
	slices.SortFunc(lifecycle.States, func(a, b State) int { return cmp.Compare(a.ID, b.ID) })
	slices.SortFunc(lifecycle.Transitions, func(a, b Transition) int { return cmp.Compare(a.ID, b.ID) })
	slices.SortFunc(lifecycle.InvalidTransitions, func(a, b InvalidTransition) int { return cmp.Compare(a.ID, b.ID) })
	return lifecycle
}

// nonNil returns an empty list for nil, so that an empty before list (the
// start of a stream) stays a stated empty list in the JSON IR.
func nonNil(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

func decodeEvidenceSource(block *hcl.Block) EvidenceSource {
	content, _ := syntax.Content(block.Body, syntax.EvidenceSourceSchema())
	return EvidenceSource{ID: block.Labels[0], Title: stringValue(content.Attributes["title"]), TitlePresent: content.Attributes["title"] != nil, Description: stringValue(content.Attributes["description"]), SourceKind: stringValue(content.Attributes["kind"]), Location: stringValue(content.Attributes["location"])}
}

func decodeEvidence(block *hcl.Block) Evidence {
	content, _ := syntax.Content(block.Body, syntax.EvidenceSchema())
	return Evidence{ID: block.Labels[0], Title: stringValue(content.Attributes["title"]), TitlePresent: content.Attributes["title"] != nil, Description: stringValue(content.Attributes["description"]), Certainty: stringValue(content.Attributes["certainty"]), Location: stringValue(content.Attributes["location"]), Source: traversalValue(content.Attributes["source"]), On: traversalValue(content.Attributes["on"])}
}

func decodeDecision(block *hcl.Block) Decision {
	content, _ := syntax.Content(block.Body, syntax.DecisionSchema())
	return Decision{ID: block.Labels[0], Title: stringValue(content.Attributes["title"]), TitlePresent: content.Attributes["title"] != nil, Description: stringValue(content.Attributes["description"]), DecisionKind: cmp.Or(stringValue(content.Attributes["kind"]), "choice"), Signal: stringValue(content.Attributes["signal"]), Statement: stringValue(content.Attributes["statement"]), Reason: stringValue(content.Attributes["reason"]), On: traversalValue(content.Attributes["on"])}
}

// decodeFieldSource decodes one field_source of the workflow workflowID. Each
// reference keeps its source text and its qualified element and field path.
func decodeFieldSource(block *hcl.Block, workflowID string) FieldSource {
	content, _ := syntax.Content(block.Body, syntax.FieldSourceSchema())
	fieldSource := FieldSource{Description: stringValue(content.Attributes["description"]), Inputs: []FieldReference{}}
	for _, input := range traversalList(content.Attributes["inputs"]) {
		fieldSource.Inputs = append(fieldSource.Inputs, fieldReference(input, workflowID))
	}
	fieldSource.Target = fieldReference(traversalValue(content.Attributes["target"]), workflowID)
	return fieldSource
}

func fieldReference(reference, workflowID string) FieldReference {
	element, path, _ := sourcepkg.SplitFieldReference(strings.Split(reference, "."))
	return FieldReference{Reference: reference, Element: sourcepkg.QualifiedElement(element, workflowID), Path: path}
}

func semanticFrom(attributes hcl.Attributes) Semantic {
	createsAggregate, _ := boolValue(attributes["creates_aggregate"])
	externalTrigger, _ := boolValue(attributes["external_trigger"])
	return Semantic{Description: stringValue(attributes["description"]), Aggregate: traversalValue(attributes["aggregate"]), AggregateDependencies: traversalList(attributes["aggregate_dependencies"]), APIEndpoint: stringValue(attributes["api_endpoint"]), Service: stringValue(attributes["service"]), CreatesAggregate: createsAggregate, ExternalTrigger: externalTrigger, Triggers: stringList(attributes["triggers"]), Question: stringValue(attributes["question"]), Actor: traversalValue(attributes["actor"])}
}

func presentationFrom(attributes hcl.Attributes, parsed *syntax.Document) Presentation {
	sketch, _ := boolValue(attributes["sketched"])
	listElement, _ := boolValue(attributes["list_element"])
	return Presentation{GroupID: stringValue(attributes["group_id"]), Tags: stringList(attributes["tags"]), Sketched: sketch, Prototype: attributes["prototype"] != nil, PrototypeData: jsonValue(attributes["prototype"], parsed), ListElement: listElement, URL: stringValue(attributes["url"])}
}

// fieldContext carries what field decoding needs: contextID is the owning
// bounded_context for event and subfield fields, which may use context-local
// field_type references, and empty for workflow-element fields.
type fieldContext struct {
	contextID string
	document  *sourcepkg.Document
}

// canonicalRef expands a two-part context-local field_type reference used in a
// fields = [...] entry into its fully qualified form.
func (fc fieldContext) canonicalRef(reference string) string {
	return sourcepkg.CanonicalFieldTypeReference(fc.contextID, reference)
}

// decodeElementFields merges the shorthand fields = [...] list attribute with
// the field blocks that share its namespace, list entries first.
func decodeElementFields(content *hcl.BodyContent, fc fieldContext) []Field {
	fields := decodeFieldList(content.Attributes["fields"], fc)
	return append(fields, decodeFields(content.Blocks, fc)...)
}

func decodeFieldList(attribute *hcl.Attribute, fc fieldContext) []Field {
	references := traversalList(attribute)
	fields := make([]Field, 0, len(references))
	for _, reference := range references {
		canonical := fc.canonicalRef(reference)
		fields = append(fields, Field{Name: canonical[strings.LastIndex(canonical, ".")+1:], Type: canonical})
	}
	return fields
}

func decodeFields(blocks hcl.Blocks, fc fieldContext) []Field {
	fields := make([]Field, 0, len(blocks))
	for _, block := range blocks {
		if block.Type != "field" && block.Type != "subfield" {
			continue
		}
		content, _ := syntax.Content(block.Body, syntax.FieldSchema())
		optional, _ := boolValue(content.Attributes["optional"])
		technical, _ := boolValue(content.Attributes["technical_attribute"])
		generated, _ := boolValue(content.Attributes["generated"])
		idAttribute, _ := boolValue(content.Attributes["id_attribute"])
		pii, _ := boolValue(content.Attributes["pii"])
		correlationKey, _ := boolValue(content.Attributes["correlation_key"])
		deduplicationKey, _ := boolValue(content.Attributes["deduplication_key"])
		fieldType := typeValue(content.Attributes["type"])
		var overrides []string
		if strings.HasPrefix(fieldType, "field_type.") {
			for _, name := range []string{"mapping", "schema", "optional", "technical_attribute", "generated", "id_attribute", "pii"} {
				if content.Attributes[name] != nil {
					overrides = append(overrides, name)
				}
			}
		}
		fields = append(fields, Field{Name: block.Labels[0], Type: fieldType, Cardinality: stringValue(content.Attributes["cardinality"]), Mapping: stringValue(content.Attributes["mapping"]), Optional: optional, TechnicalAttribute: technical, Generated: generated, IDAttribute: idAttribute, CorrelationKey: correlationKey, DeduplicationKey: deduplicationKey, PII: pii, Schema: stringValue(content.Attributes["schema"]), Example: jsonValue(content.Attributes["example"], fc.document.Parsed()), Fields: decodeFields(content.Blocks, fc), Overrides: overrides})
	}
	return fields
}

func stringValue(attribute *hcl.Attribute) string {
	value, _ := stringValueOK(attribute)
	return value
}

func stringValueOK(attribute *hcl.Attribute) (string, bool) {
	if attribute == nil {
		return "", false
	}
	value, diagnostics := attribute.Expr.Value(nil)
	if diagnostics.HasErrors() || value.IsNull() || !value.Type().Equals(cty.String) {
		return "", false
	}
	return value.AsString(), true
}

func boolValue(attribute *hcl.Attribute) (bool, bool) {
	if attribute == nil {
		return false, false
	}
	value, diagnostics := attribute.Expr.Value(nil)
	if diagnostics.HasErrors() || value.IsNull() || !value.Type().Equals(cty.Bool) {
		return false, false
	}
	return value.True(), true
}

func boolValueOrFalse(attribute *hcl.Attribute) bool {
	value, _ := boolValue(attribute)
	return value
}

func typeValue(attribute *hcl.Attribute) string {
	if value, ok := stringValueOK(attribute); ok {
		return value
	}
	return traversalValue(attribute)
}

func traversalValue(attribute *hcl.Attribute) string {
	if attribute == nil {
		return ""
	}
	return sourcepkg.ReferenceString(attribute.Expr)
}

func traversalList(attribute *hcl.Attribute) []string {
	if attribute == nil {
		return nil
	}
	return sourcepkg.ReferenceList(attribute.Expr)
}

func stringList(attribute *hcl.Attribute) []string {
	if attribute == nil {
		return nil
	}
	value, diagnostics := attribute.Expr.Value(nil)
	if diagnostics.HasErrors() || value.IsNull() || !(value.Type().IsTupleType() || value.Type().IsListType() || value.Type().IsSetType()) {
		return nil
	}
	values := make([]string, 0, value.LengthInt())
	iterator := value.ElementIterator()
	for iterator.Next() {
		_, item := iterator.Element()
		if !item.IsNull() && item.Type().Equals(cty.String) {
			values = append(values, item.AsString())
		}
	}
	return values
}

func mustWorkflowKind(value string) WorkflowKind {
	switch value {
	case "state_change":
		return StateChange
	case "state_view":
		return StateView
	case "automation":
		return Automation
	}
	return ""
}

func mustElementKind(value string) ElementKind {
	switch value {
	case "command":
		return Command
	case "readmodel":
		return ReadModel
	case "screen":
		return Screen
	case "processor":
		return Processor
	case "screen_image":
		return ScreenImage
	case "table":
		return Table
	}
	return ""
}

func mustStepKind(value string) StepKind {
	switch value {
	case "given":
		return Given
	case "when":
		return When
	case "then":
		return Then
	}
	return ""
}

// elementSchemaFor selects the syntax package schema for a workflow child
// block kind. screen_image and table each have their own dedicated grammar
// (no shared element attributes), matching how the validator dispatches the
// same block types onto syntax.ScreenImageSchema/syntax.TableSchema.
func elementSchemaFor(kind string) hcl.BodySchema {
	switch kind {
	case "screen_image":
		return syntax.ScreenImageSchema()
	case "table":
		return syntax.TableSchema()
	default:
		return syntax.ElementSchema(kind)
	}
}
