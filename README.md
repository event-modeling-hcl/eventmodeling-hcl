# Event Modeling HCL Specification

[![CI](https://github.com/event-modeling-hcl/eventmodeling-hcl/actions/workflows/ci.yml/badge.svg)](https://github.com/event-modeling-hcl/eventmodeling-hcl/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/event-modeling-hcl/eventmodeling-hcl.svg)](https://pkg.go.dev/github.com/event-modeling-hcl/eventmodeling-hcl)
[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)

`emhcl` v0.21.0 implements Event Modeling HCL Specification v0.9.0. Releases v0.17.0 to v0.20.0 implement v0.8.0. Release v0.16.0
implements v0.7.0. Releases v0.14.0 and v0.15.0 implement v0.6.0. Releases v0.12.0 and v0.13.0 implement v0.5.0. A model can
be one `.em.hcl` file or a folder of `.em.hcl` files.
This repository provides a strict validator, canonical formatter, typed semantic model,
normative language documentation, and executable examples. The domain reference is the upstream [Event Modeling
Specification](https://github.com/dilgerma/event-modeling-spec); the HCL
specification and validator in this repository define its native port. The
native language is not a JSON embedding. The `import` and `export` commands
convert between native models and slice-based Event Modeling JSON.

The language is designed for hand authoring: bounded contexts own canonical
events, reusable field types, and aggregates; workflow kind is the top-level
block keyword; typed HCL traversals express canonical relationships; and
derivable bookkeeping is not written. Native scenarios and workshop blocks
preserve the rules and durable artifacts of an Event Modeling session.

## Requirements and Installation

Install the tagged command with Go 1.25 or newer:

```bash
go install github.com/event-modeling-hcl/eventmodeling-hcl/cmd/emhcl@v0.21.0
```

Go writes the executable to `GOBIN`, or to `$(go env GOPATH)/bin` when
`GOBIN` is unset. Add that directory to `PATH`, then verify the installation:

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
emhcl version
```

To build from this checkout instead:

```bash
go build -o bin/emhcl ./cmd/emhcl
```

Published release archives for Linux, macOS, and Windows are available from
the [GitHub Releases page](https://github.com/event-modeling-hcl/eventmodeling-hcl/releases).
Verify a downloaded archive with that release's `checksums.txt`:

```bash
archive=emhcl_0.21.0_linux_amd64.tar.gz
grep " ${archive}$" checksums.txt | sha256sum -c -
# macOS: grep " ${archive}$" checksums.txt | shasum -a 256 -c -
```

Stable release archives and `checksums.txt` also have GitHub build provenance.
With GitHub CLI 2.49.0 or newer, verify the downloaded archive was produced by
this repository's release workflow:

```bash
gh attestation verify emhcl_0.21.0_linux_amd64.tar.gz \
  --repo event-modeling-hcl/eventmodeling-hcl
```

Each release also attaches `emhcl.wasm`, the WebAssembly build that the
[playground](web/playground) runs, and the `wasm_exec.js` of the Go toolchain
that built it. Load both in a page to run emhcl in a browser. `checksums.txt`
lists both files, and they have the same build provenance as the archives.

Validate one complete model per invocation:

```bash
emhcl validate examples/minimal.em.hcl
emhcl validate examples/complete.em.hcl
emhcl validate examples/pet-management-detailed.em.hcl
emhcl validate examples/method-facts.em.hcl
emhcl validate examples/error-kinds.em.hcl
emhcl validate --profile strict examples/complete.em.hcl
emhcl fmt -w examples/complete.em.hcl
```

A valid document prints `<path> valid`. Diagnostics use the form
`file:line:column: Severity EMxxx: message`. Core rules are errors in every
profile. The profile sets only the severity of modeling judgment (EM401–EM406):
the default `valid` profile reports it as warnings, `workshop` as information,
and `strict` makes unreasoned commands (EM404) and open hotspots (EM406)
errors. A command's reason is an incoming flow or `external_trigger = true`;
`api_endpoint` on a command is not a reason. A profile never hides the model:
when there are no core errors, the typed model is built in every profile. A
`strict` error still makes `validate`
exit 1.

Model files must use the `.em.hcl` extension. HCL is the language; the suffix
identifies a complete Event Modeling document to this validator. Check the
installed binary version with `emhcl version`.

Render a valid model as a self-contained, interactive HTML canvas with chapter
pages, six views, and a shared detail drawer for each slice's scenarios:

```bash
emhcl diagram examples/complete.em.hcl -o complete.html
emhcl diagram examples/complete.em.hcl > complete.html
```

The `diagram` command validates with the default `valid` profile before
rendering. Core errors prevent output; modeling judgment never blocks the
diagram. The generated file embeds its CSS, JavaScript, and model
data; nothing loads over the network except a user-supplied `screen_image`
URL, if present. `serve --profile strict` shows the diagram with a banner that
lists the policy errors; core errors show the diagnostics page.

The `board` block sets the story order. The Model, Compact, Storming, and Slides
views follow the board. Off-board workflows (workflows that the board does not
list) never enter the story; the canvas lists them separately under
**Off-board workflows**. A construct without a `title` is shown by its ID; the
tool never derives a title from the label.

Select Index to browse a numbered list of slices under each chapter.
Chapters appear in model order, or by storyline when the model has storylines.
Slices within each chapter follow board order.
Numbering starts at 1 in each chapter. The Index shows only slice titles at first.
Select Show flows to add small previews of screens, commands, events, read models, and automations.
The previews include source events from other slices.
Arrows show the order of stages within a slice, not connections between slices.
Select a slice title to open its scenarios, or a chapter label to open that chapter.
The Index covers the whole board and excludes off-board workflows.
You can bookmark it with the `#index` URL fragment.

Chapters are the top-level navigation. The **Chapter** picker in the toolbar
lists every chapter in ID order, or by storyline when the model has storylines, and the ‹ › arrows step to the previous or next chapter
while keeping the current view. Model, Compact, Storming, and Slides always show only the
selected chapter's slices, in board order; **Context Map** always covers the whole model. Status,
bounded-context, and field-detail options live behind **Filters**, which shows how
many filters are active.

When a model has several chapters, the canvas opens an **All chapters** overview.
Each card previews the chapter's first and last slice in board order, with the
number of slices in between. Select a card to open that chapter. On the overview
and the Context Map, **Model**, **Compact**, **Storming**, and **Slides** open the
chapter you came from, or the first chapter.

Chapter pages stay inside the same HTML file. Their URL fragments can be
bookmarked or shared with the file, and browser Back works between them. A model
with one chapter opens that chapter directly. Board workflows outside every
chapter appear on the overview in a **Not in a chapter** group; this is a UI
label, not a chapter. Models without chapters show the whole board in every
view. Overview previews show board order, not causal connections between
chapters.

Chapter views show source events from other chapters when a local slice consumes them.
The source workflows stay in their own chapters.
The event arrows still connect to the local read models and processors.

In Model and Compact, a **Scenarios** row shows the Given, When, and Then steps of each slice.
The row is below the events of the slice. Select a scenario to open the slice details with examples.
To hide the row, open **Filters** and clear **Scenarios row**.

When a model has storylines (see [Storylines](#storylines)), the **Chapter**
picker, the **All chapters** overview, and the Index show the chapters under
the title of their storyline. The storylines follow the board: a storyline
comes at the board position of the first slice of its chapters. A storyline
without a board workflow comes last, in ID order. The chapters of a storyline
follow its `chapters` list. Chapters in no storyline come last, in ID order,
under **Not in a storyline**; this is a UI label, not a storyline. The ‹ ›
arrows and the slides follow the same order. Storylines do not change the URL
fragments of the chapters.

Scenario colors identify the referenced element, not the Given, When, or Then label.
Read models are green, commands are blue, and events are orange.
The detail drawer, the Scenarios row, and Slides use these same colors.

Automation slices place the read model before the processor, followed by the command and its output event.
Feedback arrows do not change this order.

- **Model** — content-adaptive slices, left-to-right flow stages, dedicated
  screen, processor, model, and event swimlanes, and typed flow arrows. Domain
  events use Event Storming orange; events owned by external bounded contexts
  use pink. Each actor card renders directly beside its associated screen
  card, and flow arrows that point backward in the left-to-right layout
  (their target sits left of their source) use a dashed stroke, turning solid
  only while hovered.
- **Storming** — the same model laid out as tactical Event Storming: one row
  per workflow with sticky notes for screens, commands, aggregates, events,
  automations, and read models, plus an actor card beside every
  screen that has one. A workflow connected to another by an edge starts to
  the right of the workflow it depends on; independent workflows run in
  parallel rows.
- **Context Map** *(experimental)* — a bounded-context map derived from
  cross-context event consumption: one node per bounded context, with
  upstream → downstream edges labeled customer/supplier, or anti-corruption
  when the consumer is an automation that consumes an external event (a
  translation). The derivation is heuristic
  and both the relationship labels and the layout may change in a future
  release.
- Compact uses the same slices and cards as Model, with one events row instead of a lane per aggregate.
  Each bounded context has a dashed box with its title, or its ID when it has no title.
  Input and output events use separate boxes, even when they share a bounded context.
  Input events appear before the read model. Output events appear after their command.
  Feedback arrows point back to the read model without changing this order.
  Colors follow context ID order and are not part of the HCL specification.
  External bounded contexts are pink.
  Arrows connect commands to events and events to read models, as in Model.
  Each event has an aggregate note above it, or an external-system note for an external event.
- **Slides** — one slice per slide, for readers who do not know Event Modeling.
  Each slide shows the slice's screen first: the `screen_image` screenshot,
  with the fields of the screen at the same stage, or a wireframe made from the
  screen's fields. Next to it are the slice's scenarios as Given / When / Then
  examples, with example data as name and value rows. Below them are the open
  hotspot questions, the slice's event model in time order, and every command,
  event, read model, table, and processor with its fields. Use ← and →, Page Up
  and Page Down, Home and End, the buttons at the bottom, the slide list, or a
  swipe on a touch screen. The last slide of a chapter leads to the first slide
  of the next chapter. Slide links replace the current history entry, so browser
  Back leaves the slides. **Full screen** hides the toolbar where the browser
  allows full screen.

In **Model**, **Compact**, and **Storming** (Event Storming), open hotspots use
red sticky notes. Hotspots with `status = "resolved"` use neutral gray notes
and show a visible **Resolved** label, so status does not depend on color alone.

For a local edit-and-render loop, serve one model and keep the browser open
while the file changes:

```bash
emhcl serve examples/minimal.em.hcl
```

`serve` binds to `127.0.0.1:8080` by default. Use `--port 0` to request an
available port; the actual browser URL is printed after binding.

## Board, chapters, and multi-file models

A model can be one `.em.hcl` file or a folder of `.em.hcl` files. A folder
model is one model that you write in several files. One-file and folder models
use the same rules: file names and the position of blocks never change the
meaning of a model. Use a folder when one file becomes too large to read, or
when different people own different bounded contexts or slices.

### The board

Every model has exactly one `board` block. Its `workflows` list is the story
order:

```hcl
board {
  workflows = [
    workflow.register_pet,
    workflow.pet_directory,
  ]
}
```

A missing or repeated `board` is error EM015, and a workflow listed twice is
error EM016. The list may omit workflows. An omitted workflow is off-board: it
is valid, gets no diagnostic in any profile, and appears in the typed model
after the board workflows, in ID order. Add a workflow to the board when it
belongs in the story.

### Chapters

A chapter is a named set of workflows. The order of its list has no meaning,
and `chapter` blocks may live in any member file. A workflow in two chapters is
error EM014; a workflow listed twice in one chapter is error EM002. Chapters
never change the board, and the board never changes chapters.

### Storylines

A storyline groups chapters, for example the chapters of one part of the
product. `storyline` blocks may live in any member file:

```hcl
storyline "care" {
  title       = "Care"
  description = "The pet comes to the clinic for a visit."
  chapters    = [chapter.booking, chapter.treatment]
}
```

`title` and `description` are optional. The `chapters` list is required and
names at least one chapter (error EM005). Each entry is a `chapter.<id>`
reference to a declared chapter (EM101, EM102). A chapter listed twice in one
storyline is error EM002, and a chapter in two storylines is error EM019. A
chapter in no storyline is valid and gets no diagnostic in any profile.

The order of the `chapters` list is the reading order of the chapters in the
diagram. Storylines never change the board or the chapters. The diagram orders
the storylines by the board. `examples/storylines.em.hcl` shows two
storylines.

The `storyline` block is not in Specification v0.8.0 yet. The Event Modeling
JSON has slice `storylines`, which are a different concept: `export` drops the
`storyline` blocks with a warning.

### Split a file into a folder

1. Make a new folder for the model.
2. Move the `board` and the catalog blocks (`bounded_context`, `actor`, `team`, `system`) into one file, for example `00-catalog.em.hcl`.
3. Move the `chapter` and `storyline` blocks into any file, for example `01-chapters.em.hcl`.
4. Move each workflow block into its own file, for example `10-register-pet.em.hcl`.
5. Move the other blocks, such as `hotspot`, into any file, for example `90-hotspots.em.hcl`.
6. Move each block whole. Do not split one block over two files.
7. Run `emhcl validate <folder>` and fix each error that it prints.

The folder `examples/pet-clinic` is `examples/complete.em.hcl` split this way:

```text
examples/pet-clinic/
  00-catalog.em.hcl
  01-chapters.em.hcl
  10-register-pet.em.hcl
  11-pet-directory.em.hcl
  12-notify-owner.em.hcl
  13-import-partner-pet.em.hcl
  90-hotspots.em.hcl
```

The number prefix is not part of the language. It only keeps the files in
reading order for people.

### How the files join

Every `.em.hcl` file directly in the folder is a member of the model. The tool
ignores subfolders, other files, and files with a name that starts with a dot.
It reads the member files in byte order of their names; this order only fixes
which location a diagnostic reports first. The typed model orders catalog
items, chapters, storylines, hotspots, workflow elements, and scenarios by
ID, and workflows by the board.

The model contains all top-level blocks of all member files. A reference in
one file can point to a block in any other member file. IDs are global across
files, within the same ID space as in a one-file model. Each block kind has its
own ID space: actors, teams, systems, bounded contexts, chapters, storylines,
and hotspots each have a separate space, and all workflow kinds share one space. The same ID
twice in one space is error EM002, in one file or in two. The detail of that
error gives the location of the first declaration as `file:line:column`.

### Commands

The `validate`, `diagram`, `serve`, `export`, `migrate`, `fmt`, and `diff`
commands accept a file or a folder. Each diagnostic gives the member file that
it points to. The `serve` command reloads the page when you add, remove,
rename, or edit a member file. If no member file is left, the page shows error
EM001 until a member file returns. The `fmt` command formats each member file
of a folder. The `import` command writes one file.

```bash
emhcl validate examples/pet-clinic
emhcl serve examples/pet-clinic
```

A folder with exactly one member file gives the same result as that file. A
folder with no member file gives error EM001.

## Results for programs

Scripts, CI jobs, and agents can read the results of `emhcl` as data. Text
output and exit codes stay the same as before: 0 for success, 1 when a model
has problems, and 2 for a command line that the tool cannot read.

```bash
emhcl validate --profile strict --format json examples/pet-clinic
emhcl diff base/model head/model
emhcl diff --format json base/model head/model
emhcl fmt --check examples/pet-clinic
emhcl diagram --title "shop main @ 1a2b3c4" -o model.html examples/pet-clinic
emhcl version --format json
```

`validate --format json` writes one object to stdout with the keys `path`,
`profile`, `has_errors`, `has_core_errors`, and `diagnostics`. Each diagnostic
has `code`, `severity`, `summary`, `detail`, `line`, `column`, `judgment`, and
`file`. `judgment` is true for EM401–EM406. A diagnostic inside a declaration
also has `address`, the reference form of the innermost declaration with one,
for example `command.place_order.submit` or `event.clinic.pet_registered`.

`diff <base> <head>` lists the declarations that a change added, removed, or
changed, one on each line, for example `changed workflow.register_pet`. A
changed workflow lists its changed elements and scenarios below it. `diff`
compares the typed models, so a block that moves to another member file, or a
new layout, gives no line. A change to a field type marks only that field type.
If either model has a core error, `diff` prints the diagnostics and exits 1.

`fmt --check` writes no file. It prints each member file whose layout differs
from `emhcl fmt` output and exits 1 when there is at least one. `fmt -w`
rewrites only the files that change, and a syntax error in any member changes
no file.

`diagram --title` sets the title in the page header and the browser tab. Without
it, the title is the name of the file or folder. `version --format json`
prints `{"tool": ..., "spec": ...}`, where `spec` is the specification version
that the tool implements.

## Migrate a v0.4.0 model

Specification v0.5.0 is a breaking revision. A v0.4.0 model does not validate
under v0.5.0 or later rules. `emhcl migrate` converts it without changing its
meaning:

```bash
emhcl migrate old.em.hcl          # print the migrated source
emhcl migrate -w old.em.hcl       # rewrite the file
emhcl migrate -w old-folder       # rewrite the changed member files
```

`migrate` adds a `board` that lists every workflow in the v0.4.0 effective
order, at the start of the file (or of the byte-first member file of a folder).
It writes the v0.4.0 resolved type of every typeless `field` and `subfield` as
a qualified `field_type.<context>.<id>` traversal, writes each v0.4.0 derived
title as an explicit `title`, keeps chapter lists as written, and rewrites each
`translation` block as `automation`. Without `-w`, it prints the result; for a
folder, a `# ==> <path> <==` line precedes each member. With `-w`, it rewrites
only the files that change. A report on stderr gives the board placement, the
number of types and titles written, and each rewritten translation.

`migrate` validates its output under the current rules. It stops with exit code 1,
and writes nothing, when the input does not parse, already has a `board`, has
a typeless field that v0.4.0 could not resolve to exactly one field type, or
breaks the v0.4.0 translation rules. The derived titles that it writes are
ordinary titles; delete the ones that you do not want.

## Import and export JSON

Convert slice-based Event Modeling JSON to and from native HCL:

```bash
emhcl import testdata/valid/axoniq-vsa-sample-news.json -o news.em.hcl
emhcl export news.em.hcl -o news.json
```

Import validates input against the
[published JSON schema](https://github.com/dilgerma/event-modeling-spec/blob/main/eventmodeling.schema.json),
and export checks its output against the same rules before writing it.
Schema conformance is separate from semantic convertibility: a schema-valid
slice with more than one actor is a hard import error, even if it has no
screens. The document root contains only `slices`; actor declarations and
aggregate titles belong to individual slices. Unknown properties, missing
required properties (such as `sliceType`, element `fields`/`dependencies` or
specification `linkedId`), values outside an enum, mistyped values and trailing
content are import errors that name the offending JSON path.

The native language is Specification **v0.9.0**. Actors are declared at
the top level and referenced by screens; workflows have no actor attribute
or actor inheritance.

Import writes a `board` that lists every slice in document order. Slice type
`TRANSLATION` imports as an `automation`. Export writes the board workflows in
board order, then off-board workflows in ID order, with a warning that names
them. An `automation` exports as `TRANSLATION` when at least one of its edges
comes from an event of an external bounded context; otherwise as `AUTOMATION`.

`import` writes formatted `.em.hcl` and validates it. Without `-o`, it writes
to stdout and labels diagnostics `<stdout>`. A schema-valid document with no
slices imports as an empty model and exits 0. Qualified IDs retain native labels; foreign IDs and field names
map to valid, collision-safe HCL labels. **Original canvas IDs and field-name
spellings are not retained.** Distinct event IDs remain distinct, even when
their titles match. Event copies resolve through `linkedId`; workflow-local
copies become local snapshots because HCL has no copy-lineage construct.
An external context whose name an internal context also uses imports with an
`_external` label suffix, so internal and external events stay in separate
native contexts. Events without a context never fall into an external context,
and a canonical event ID such as `event.billing.paid` shares its context with
foreign-ID events that name the same context. Events without an `id` keep
their own flows; an empty `linkedId` never binds to another event.

The declared `sliceType` is authoritative. Unrepresentable children and
dependencies are omitted with warnings. A cross-slice
`state_view` read model → processor flow, for example, has no legal canonical
HCL spelling without changing the workflow structure. Missing targets are
not invented. Specifications retain typed targets, repeated step instances,
tags, fields, object examples and comments; step `index` determines order.
Unknown/incorrect targets are warned about, and a specification that cannot
form a legal native scenario is omitted with a warning.

Prototype objects and object examples keep their complete JSON values,
including nested data, code strings, empty objects and nested `null`;
conversion does not execute prototype code. Object keys keep their source
order and exact text. Keys that are HCL keywords (`for`, `in`, `if`, `true`,
`false`, `null`) or not identifiers (`a-b`) are written quoted. Keys that
differ only by Unicode normalization (`é` and `e\u0301`) stay distinct.
Numeric/boolean/list field examples encoded as JSON strings become native
values. A singleton object sample for a `Custom`/`List` field becomes a
one-item list, with a warning. Incompatible typed samples are omitted with
warnings, not converted into invented values. JSON-text `null` examples
decode to native `null` for non-textual or `List` fields.

`export` validates HCL and writes one slice per workflow, without document-level
catalogs. It refuses an `-o` target with the `.em.hcl` extension or one that
is the source file (exit 2), so it cannot overwrite the model.
Actors are exported only in slices where screens reference them;
aggregate references are exported as titles. IDs are qualified native
references, such as `command.register_pet.register_pet_command`. A bounded
context is exported by its title when importing that title restores its
label, otherwise by its label. A workflow owned by an external context is
exported with that context's label, because a slice `context` cannot say
"external"; the flag returns on import only through the context's `EXTERNAL`
events, and export warns when there are none. Dependencies come from canonical
flows and keep the author order of each `to`/`from` list. Export-import-export
stability is covered for tested, representable inputs; it is not a guarantee
of equality with arbitrary original tool JSON. Conversion normalizes IDs,
field names, reusable types and example encodings, and discloses losses
through warnings. Reusable field types are flattened; explicit field
overrides, including `false`, empty strings and `null`, win. A field type that
contains itself is expanded one level, with a warning.
The schema permits only string or object field examples. Other values,
including numbers, booleans, lists and `null`, are carried as JSON text strings
and decoded on import for non-textual or `List` fields.

Conversion is **not a lossless canvas archive**. Warnings disclose omitted
slice storylines, assignments/tickets, actor roles/tags and specification
attachment/layout bookkeeping. Properties outside the schema are rejected
rather than omitted.
The JSON actor list cannot associate different actors with individual screens.
Import maps a single slice actor to its screens. Export supports per-screen
references to a single actor only; more than one distinct actor in a workflow
is a hard export error, not a choice of the first actor or a warning-only loss.
If only some screens reference the sole actor, export omits slice associations
with a warning instead of assigning that actor to previously unassigned screens.
Chapters, `storyline` blocks, hotspots, teams/systems, aggregate catalog identities, unused actor
declarations, context/aggregate/actor descriptions, non-context workflow
owners, read-model questions, `external_trigger`, screen `kind = "api"`, error-step titles that differ
from the error text, explicit context titles equal to their label, bounded
contexts no slice exposes and events no workflow references also have no
equivalent and produce warnings. An event is exported as a copy only when
another workflow produces it; an event nothing produces stays an original.
A read model's question is derived from its description or title on import.

The method facts of v0.8.0 have no interchange equivalent. Export warns and
drops aggregate `identity`, lifecycles, evidence sources, evidence, decisions,
`field_source` blocks, key flags, and scenario `case`. It omits an
`empty_history` scenario, because import rejects a view specification without
given steps. It omits a `then` step with `expect_no_dispatch`. When that
leaves no `then` step, it omits the scenario. Import accepts a `then` command
in an automation specification whose one `when` step is a processor.

The `error_kind` of v0.9.0 has no interchange equivalent either. Export writes
the reason text of the error step, warns, and drops the kind.

Warnings do not change the exit code. If native validation still reports
errors, `import` writes the generated source for repair and exits with code 1;
decode or semantic conversion failures leave an existing output file unchanged.
The schema-conformant Martin Dilger fixtures in `testdata/valid/*.json`
exercise interchange shapes; they are not examples of every native HCL
language rule.

## Authoring

Top-level `bounded_context` blocks define domain contracts. Top-level
`state_change`, `state_view`, and `automation` blocks define the three
workflow patterns. An `automation` may consume internal and external events;
an automation that consumes an event of an external bounded context is a
translation, which tools derive from the edges rather than from a keyword.
Labels carry identity and use lower snake_case. Events
are declared only inside bounded contexts and participate in workflows through
typed flow or scenario references. Each model has one `board` block that
sets the story order.

```hcl
board {
  workflows = [workflow.add_pet]
}

bounded_context "pet_management" {
  title = "Pet Management"

  aggregate "pet" {}

  field_type "pet_id" {
    type         = "Int"
    id_attribute = true
  }

  event "pet_added" {
    title     = "Pet Added"
    aggregate = aggregate.pet

    field "pet_id" { type = field_type.pet_id }
  }
}

actor "clinic_staff" {
  title         = "Clinic staff"
  auth_required = true
}

state_change "add_pet" {
  title = "Add Pet"

  screen "add_pet_form" {
    title = "Add pet form"
    actor = actor.clinic_staff
    to    = [command.add_pet]
  }

  command "add_pet" {
    title     = "Add Pet"
    aggregate = aggregate.pet_management.pet
    to        = [event.pet_management.pet_added]

    field "pet_id" { type = field_type.pet_management.pet_id }
  }
}
```

A screen is the interface of the system at one step. `kind = "api"` marks a
request that a client program sends, or a response that it reads; omitted,
the kind is `"ui"`. An API screen uses the same edges and names the actor that
decides:

```hcl
state_change "register_pet" {
  screen "register_pet_request" {
    kind         = "api"
    api_endpoint = "POST /pets"
    actor        = actor.clinic_staff
    to           = [command.register_pet]
  }

  command "register_pet" {
    to = [event.clinic.pet_registered]
  }
}
```

The typed model stores the effective kind as `screen_kind`. Diagrams draw an
API screen with its route instead of a wireframe. JSON export keeps
`apiEndpoint` and warns that the kind has no equivalent, so import yields a
`"ui"` screen.

Every `field` and `subfield` needs a `type`: a built-in type string, or a
`field_type` traversal. Inside a bounded context, `field_type.<id>` names that
context's own field type; elsewhere, write `field_type.<context>.<id>`. A field
without a type is error EM009. The tool never infers a type from a field name.
`fields = [field_type.pet_management.pet_id]` adds several typed fields at
once. Screens and other workflow elements carry fields the same way events do.

`title` is literal text. When you omit it, the title is absent; the tool never
derives one from the label, and views show the ID instead.

Workflow order comes from the board; the order of other blocks has no meaning. A flow edge has one canonical spelling: the
source element uses `to`, except catalog events flow through the receiver's
`from`. References are unquoted traversals and are checked for scope, kind, and
existence. Ordinary values are native HCL literals; variables, functions, and
interpolation are rejected.

Read models state the question they answer, and scenarios use typed targets:

```hcl
state_view "pet_directory" {
  readmodel "pets" {
    question = "Which pets are registered?"
    from     = [event.pet_management.pet_added]
  }

  scenario "pets_are_listed" {
    given { event = event.pet_management.pet_added }
    then  { readmodel = readmodel.pets }
  }
}
```

An `automation` scenario has two forms. With one `when` step, it states what
the processor or the command does. Without a `when` step, it states the
content of a read model of the same automation, for example a to-do list:

```hcl
automation "remind_owners" {
  readmodel "pets_to_remind" {
    question = "Which added pets still need a reminder?"
    from     = [event.pet_management.pet_added, event.pet_management.reminder_requested]
    to       = [processor.reminder]
  }

  processor "reminder" {
    to = [command.request_reminder]
  }

  command "request_reminder" {
    to = [event.pet_management.reminder_requested]
  }

  scenario "reminded_pet_leaves_the_list" {
    given { event = event.pet_management.pet_added }
    given { event = event.pet_management.reminder_requested }
    then {
      expect_empty_list = true
      readmodel         = readmodel.pets_to_remind
    }
  }
}
```

The completion event `reminder_requested` is in `readmodel.from`, so it can
remove the pet from the list. The `pet_management` context declares both
events.

### Method facts

Specification v0.8.0 adds facts that a modeling method finds. Each fact is
optional. A model without them keeps its meaning and its diagnostics.

- Scenario `case` names the pattern of a scenario, for example
  `"happy_path"`, `"state_violation"`, or `"appear"`. A case from the wrong
  group is error EM304.
- `empty_history = true` states a read model before any event, in a scenario
  without `given` steps.
- A dispatch assertion is a `then` command step in an automation scenario
  whose `when` step is a processor. `expect_no_dispatch = true` states that
  the processor does not issue the command. A misplaced flag is error EM304,
  and a scenario that states both outcomes is error EM305.
- Aggregate `identity` names the field type of one stream. An event of the
  aggregate without that field is error EM018.
- A top-level `lifecycle` states the states and transitions of one aggregate.
  An invalid lifecycle is error EM017.
- `evidence_source` and `evidence` record where a fact comes from and how
  certain it is.
- `decision` records one choice and its reason.
- A hotspot can state its `kind`, `category`, `options`, and `concerns`.
- A `field_source` block in a workflow states which fields give the value of
  one field. It uses field references such as
  `command.open_booking.field.guest_name`. An invalid field source is error
  EM202.
- `correlation_key` and `deduplication_key` mark key fields of an outside fact.

```hcl
state_change "open_booking" {
  command "open_booking" {
    fields = [field_type.booking.booking_id, field_type.booking.guest_name]
    to     = [event.booking.booking_opened]
  }

  field_source {
    inputs = [command.open_booking.field.guest_name]
    target = event.booking.booking_opened.field.guest_name
  }

  scenario "booking_is_opened" {
    case = "happy_path"

    when {
      command = command.open_booking
    }

    then {
      event = event.booking.booking_opened
    }
  }
}
```

[`examples/method-facts.em.hcl`](examples/method-facts.em.hcl) uses every
method fact in one valid model.

### Error kinds

An error step holds the reason that a person reads. Specification v0.9.0 adds
an optional `error_kind`, a stable name for the refusal. API clients, tests, and
generated code can use the name, and it stays the same when the wording changes:

```hcl
then {
  error      = "The withdrawal exceeds the balance."
  error_kind = "insufficient_funds"
}
```

The name is lower snake case, or it is error EM003. `error_kind` on a step with
another target is error EM304. The validator does not compare the names of two
steps. [`examples/error-kinds.em.hcl`](examples/error-kinds.em.hcl) shows two
refusals of one command.

Use native values for field examples:

```hcl
field "pets" {
  type        = "Custom"
  cardinality = "List"
  example = [{
    id   = 5
    name = "Mochi"
  }]
}
```

## Documentation and Examples

- [Authoritative language specification](https://github.com/event-modeling-hcl/spec):
  normative grammar, references, canonical flow, scenarios, and compatibility.
- [Specification examples](https://github.com/event-modeling-hcl/spec/tree/main/examples):
  complete, independently valid examples for each Event Modeling pattern.
- [Learning guide](https://github.com/event-modeling-hcl/spec/blob/main/guides/learning-event-modeling-hcl.md):
  practice-first Event Modeling and `.em.hcl` instruction.
- [Minimal example](examples/minimal.em.hcl): smallest useful model.
- [Complete reference](examples/complete.em.hcl): every HCL construct of v0.7.0.
- [Method facts](examples/method-facts.em.hcl): every construct that v0.8.0 adds.
- [Error kinds](examples/error-kinds.em.hcl): the `error_kind` of v0.9.0.
- [Storylines](examples/storylines.em.hcl): chapters grouped by storyline.
- [Pet-management port](examples/pet-management-detailed.em.hcl): the supplied
  five-workflow golden model in native HCL.
- [Language decisions and migration guidance](https://github.com/event-modeling-hcl/spec):
  authoritative ADRs, migration material, examples, and RFCs.
- [Architecture guide](architecture-guide.md): package responsibilities,
  pipeline contracts, and the repository's Axiomatic Design rationale.

### Agent skills

The agent skills for emhcl live in the plugin `emhcl-skills` of
[emhcl-plugin](https://github.com/event-modeling-hcl/emhcl-plugin). It holds `event-modeling`, `event-modeling-hcl`, and
the Event Modeling method skills. Install it with
`claude plugin install emhcl-skills@event-modeling-hcl` after
`claude plugin marketplace add event-modeling-hcl/emhcl-plugin`.

## Verification

Run the complete local verification suite before submitting a change:

```bash
make verify
```

`make help` lists individual commands. The most commonly used are `make build`,
`make test`, and `make validate-examples`.

The test suite validates every `.em.hcl` file in `examples/` and asserts every
fixture in `testdata/invalid/` fails validation.

Three targets check one model, a file or a folder, that you name with `MODEL`.
Each target runs the target before it first, and stops at the first failure:

```bash
make model-fmt-check MODEL=examples/pet-clinic   # every member file is formatted
make model-valid     MODEL=examples/pet-clinic   # and it passes the default profile
make model-ready     MODEL=examples/pet-clinic   # and it passes the strict profile
```

`make model-ready` is the gate for an implementation-ready model. It fails while
the model has an open hotspot. The agent skill `event-modeling-hcl` in
emhcl-plugin uses the same order.

### Pre-commit Hooks

Install [pre-commit](https://pre-commit.com/), then install the repository hook
after cloning:

```bash
make pre-commit-install
```

The hook checks common repository hygiene, formats changed Go files, checks
module consistency when `go.mod` or `go.sum` changes, and runs `go vet ./...`
and `go test ./...`. Run the same hooks against the whole checkout with:

```bash
make pre-commit-run
```

`make verify` remains the full local quality gate; it also runs race, static,
exhaustiveness, vulnerability, example-validation, and release checks.

## Boundaries

The supported HCL Specification v0.9.0 resolves references within one model,
one file or one folder, and enforces scoped identity, the board, canonical
typed flows, scenario shape, explicit field types, field examples, and workflow
patterns, as the
[Board, chapters, and multi-file models](#board-chapters-and-multi-file-models)
section describes. `emhcl migrate` reads v0.4.0 models; no other command
does. `internal/app`
exposes the shared application operations, and `internal/model.Build`
constructs a typed IR only from a validator-issued `ValidatedDocument`. The
tool does not support event groups, include or import blocks, subfolders as
part of a model, or editor integration. JSON conversion is a warned
projection, not canvas persistence; the Context Map view is an experimental
rendering heuristic.

## License

Licensed under the [Apache License, Version 2.0](LICENSE).
