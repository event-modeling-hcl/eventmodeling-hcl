// Package renderer turns a validated Event Modeling IR into a self-contained
// interactive HTML canvas.
//
// Every label in the ViewModel is the construct's stated title, or its raw ID
// when the source states none; no label is derived from an ID.
package renderer

import (
	"encoding/json"
)

// ViewModel is the browser data. Slices are the board workflows in board
// order: the story sequence. OffBoard holds the off-board workflows in ID
// order; they belong to no story position and the viewer lists them apart.
type ViewModel struct {
	Title      string             `json:"title"`
	Version    string             `json:"version"`
	Actors     map[string]Actor   `json:"actors"`
	Contexts   map[string]Context `json:"contexts"`
	ContextMap ContextMap         `json:"contextMap"`
	Chapters   []Chapter          `json:"chapters"`
	Storylines []Storyline        `json:"storylines"`
	Hotspots   []Hotspot          `json:"hotspots"`
	Slices     []Slice            `json:"slices"`
	OffBoard   []Slice            `json:"offBoard"`
	Edges      []Edge             `json:"edges"`
}

type Actor struct {
	Title        string `json:"title"`
	AuthRequired bool   `json:"authRequired"`
}

type Context struct {
	Title    string `json:"title"`
	External bool   `json:"external"`
}

type ContextMap struct {
	Nodes []ContextNode `json:"nodes"`
	Edges []ContextEdge `json:"edges"`
}

type ContextNode struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	External   bool   `json:"external,omitempty"`
	Team       string `json:"team,omitempty"`
	Events     int    `json:"events"`
	Aggregates int    `json:"aggregates"`
}

type ContextEdge struct {
	Upstream   string   `json:"upstream"`
	Downstream string   `json:"downstream"`
	Pattern    string   `json:"pattern"`
	Via        []string `json:"via,omitempty"`
}

// Chapter lists its board workflows in board order. Off-board members appear
// only in the off-board collection.
type Chapter struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Slices []string `json:"slices"`
}

// Storyline lists the IDs of its chapters in the order of its chapters list.
// The viewer shows the chapters of one storyline under its title.
type Storyline struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Chapters []string `json:"chapters"`
}

type Hotspot struct {
	ID       string `json:"id"`
	OnID     string `json:"onId,omitempty"`
	Target   string `json:"target,omitempty"`
	Status   string `json:"status"`
	Question string `json:"question"`
}

// Slice is one workflow. Type is the view pattern: the workflow kind, or
// "translation" for an automation that consumes an external event.
type Slice struct {
	ID          string     `json:"id"`
	Type        string     `json:"type"`
	Title       string     `json:"title"`
	Status      string     `json:"status,omitempty"`
	Owner       string     `json:"owner,omitempty"`
	Description string     `json:"description,omitempty"`
	StageCount  int        `json:"stageCount"`
	Elements    []Element  `json:"elements"`
	Scenarios   []Scenario `json:"scenarios"`
}

type Element struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	Title    string `json:"title"`
	Stage    int    `json:"stage"`
	Actor    string `json:"actor,omitempty"`
	ImageURL string `json:"imageUrl,omitempty"`
	Agg      string `json:"agg,omitempty"`
	AggTitle string `json:"aggTitle,omitempty"`
	Ctx      string `json:"ctx,omitempty"`
	External bool   `json:"external,omitempty"`
	Given    bool   `json:"given,omitempty"`
	API      string `json:"api,omitempty"`
	// ScreenKind is "ui" or "api" for a screen; an API screen draws its route
	// in place of a wireframe.
	ScreenKind string   `json:"screenKind,omitempty"`
	Question   string   `json:"question,omitempty"`
	Tags       []string `json:"tags,omitempty"`
	Fields     []Field  `json:"fields,omitempty"`
}

type Field struct {
	Name string `json:"name"`
	Type string `json:"type"`
	ID   bool   `json:"id,omitempty"`
	PII  bool   `json:"pii,omitempty"`
}

type Scenario struct {
	Title    string   `json:"title"`
	Given    []Step   `json:"given,omitempty"`
	When     *Step    `json:"when,omitempty"`
	Then     []Step   `json:"then,omitempty"`
	Comments []string `json:"comments,omitempty"`
}

type Step struct {
	Title      string          `json:"title"`
	RefKind    string          `json:"refKind,omitempty"`
	Ref        string          `json:"ref,omitempty"`
	RefID      string          `json:"refId,omitempty"`
	Examples   json.RawMessage `json:"examples,omitempty"`
	Fields     []string        `json:"fields,omitempty"`
	Error      string          `json:"error,omitempty"`
	ErrorKind  string          `json:"errorKind,omitempty"`
	EmptyList  bool            `json:"emptyList,omitempty"`
	NoDispatch bool            `json:"noDispatch,omitempty"`
}

type Edge struct {
	From string `json:"from"`
	To   string `json:"to"`
}
