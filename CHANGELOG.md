# Changelog

This repository records implementation releases of the validator, formatter,
and typed IR. The authoritative Event Modeling HCL language history is in the
[specification changelog](https://github.com/event-modeling-hcl/spec/blob/main/CHANGELOG.md).

## [Unreleased]

## [v0.22.0] - 2026-12-23

This release implements Event Modeling HCL Specification v0.10.0 ([spec RFC 0010](https://github.com/event-modeling-hcl/spec/blob/main/rfcs/0010-parts.md), Parts).
Every valid v0.9.0 model stays valid with the same codes and the same severities, and `emhcl fmt` gives the same text for it.
The diagrams of models without parts do not change. `version.Spec` is `v0.10.0`.

Vincent Vermersch ([@Vinceveve](https://github.com/Vinceveve)) proposed parts and wrote their implementation
([#9](https://github.com/event-modeling-hcl/eventmodeling-hcl/pull/9)).

### Added

- A top-level `part` block groups chapters. It has an optional `title` and `description` and a required `chapters` list of `chapter.<id>` references.
  The list is a set: its order has no meaning.
  An empty list is `EM005`. A chapter listed twice in one part is `EM002`. A chapter in two parts is `EM019`, a new code.
  An entry of another kind is `EM101`, and an unknown chapter is `EM102`. A chapter in no part gets no diagnostic in any profile.
- The typed IR holds `parts` in ID order, and the chapters of each part in ID order.
  `emhcl diff` reports added, removed, and changed parts.
- The HTML Chapter picker, the All chapters overview, and the Index show the chapters under the titles of their parts.
  The board sets the order of the parts and of the chapters in each part.
  Chapters in no part come last, under "Not in a part". The ‹ › arrows and the slides follow the same order.
  Chapter URL fragments do not change.
- `emhcl fmt` writes the `chapters` list of a part after `title` and `description`.
- `emhcl export` warns that `part` blocks have no interchange equivalent and drops them.
- `examples/parts.em.hcl` has two parts whose ID order differs from the board order.

## [v0.21.0] - 2026-12-23

This release implements Event Modeling HCL Specification v0.9.0 ([spec RFC 0011](https://github.com/event-modeling-hcl/spec/blob/main/rfcs/0011-error-kinds.md), Error Kinds), and with it v0.8.1. Every valid v0.8.0 model stays valid with the same codes and the same severities, and `emhcl fmt` gives the same text for it. `version.Spec` is `v0.9.0`.

### Added

- Error kinds. An optional `error_kind` on a step whose target is `error` gives the refusal a stable name for software, next to the reason that a person reads. A value that is not lower snake case is `EM003`. `error_kind` on a step with another legal target is `EM304`.
- The typed IR of a scenario step has `error_kind`. `emhcl diff` reports a change of it as a change of the scenario.
- Diagrams show the error kind below the reason in the scenario steps, and slides show it as "Error kind".
- `examples/error-kinds.em.hcl` shows two refusals of one command.

### Changed

- The typed IR holds the effective `status` of each hotspot: `"open"` when the source omits it (Specification v0.8.1). `emhcl diff` reports no change when an author only writes `status = "open"`.
- `emhcl export` warns and drops `error_kind`, because the interchange format has no field for it.

### Fixed

- Hotspot pins in the diagram show `[open]` for a hotspot without a `status`. They showed `[]`.

## [v0.20.0] - 2026-12-18

This release adds a Scenarios row to the HTML diagram and fixes a standard-library vulnerability.
The Event Modeling HCL language stays at Specification v0.8.0.
Existing models need no changes.

### Added

- Each release attaches `emhcl.wasm`, the WebAssembly build that the playground runs,
  and the `wasm_exec.js` of the Go toolchain that built it.
  `checksums.txt` lists both files, and both have GitHub build provenance.
  Tools that run emhcl in a browser can pin a release instead of building Go.
- The Model and Compact views show a Scenarios row below the events of each slice.
  The row shows the Given, When, and Then steps of each scenario.
  Select a scenario to open the slice details with examples.
  To hide the row, open **Filters** and clear **Scenarios row**.

### Changed

- `make build-wasm` builds with `-trimpath`, so `emhcl.wasm` does not depend on the checkout path.

### Fixed

- The toolchain, CI verification, and release builds select Go 1.26.12. This version fixes standard-library vulnerability GO-2026-7052 in `net/http`, which `emhcl` reaches.

## [v0.19.0] - 2026-12-05

### Added

- The HTML diagram navigates large boards. A chapter of 20 slices draws a board about
  12,600 px wide, and the zoom stopped at 25%, a third of its width.
  - The zoom goes down to 5%. **All** (key `1`) fits the whole board, in width and height.
  - Drag the canvas to move; Space + drag, or the middle button, moves over the cards.
    A drag never opens a card.
  - A minimap (key `M`) shows one stripe for each slice and the visible part of the board.
    Click or drag it to move.
  - Below 70%, the cards hide their fields, question, tags, previews and hotspot stickies,
    and their names stay at least 8px on screen; an open hotspot shows as a `?` badge. Below 20%, the cards keep
    only their color. The cards keep their size, so nothing moves when the level changes.
  - While the slice titles are hidden, a bar above the canvas names each slice at a constant
    size. A click on a label opens the slice at 100%.

### Fixed

- The toolchain, CI verification, and release builds select Go 1.26.11. This version fixes standard-library vulnerability GO-2026-6859 in `net/http`, which `emhcl serve` reaches.

## [v0.18.0] - 2026-11-10

This release adds an Index view to the HTML diagram.
The Event Modeling HCL language stays at Specification v0.8.0.
Existing models need no changes.

### Added

- The HTML Index view lists slice titles vertically under each chapter.
  Each chapter starts its numbered list at 1. Slices follow board order within each chapter.
  Select a title to open its scenarios, or a chapter name to open its Model view.
- Show flows adds small previews of screens, commands, events, read models, and automations to the Index.
  The previews include source events from other slices. Off-board workflows stay outside the Index.

### Changed

- The agent skills separate business modeling from HCL operations.
  `event-modeling` handles discovery, workshop drafts, and business review.
  `event-modeling-hcl` v3.0.0 handles HCL encoding and CLI checks.
  Both use one edit policy that protects shared contracts consumed by locked workflows.
  The skills live in [emhcl-plugin](https://github.com/event-modeling-hcl/emhcl-plugin), not this repository.
  See [Agent skills](README.md#agent-skills) for installation.
- Skill evaluations include concrete existing-model fixtures, business-only
  requests, syntax-only repair, and shared-contract lock checks. Folder
  formatting expectations match the supported CLI, and migration expectations
  distinguish meaningful titles from redundant ID-derived titles.

## [v0.17.1] - 2026-11-10

### Fixed

- HTML scenarios use the referenced element type for colors in the detail drawer and Slides.
  Read models are green, commands are blue, and events are orange.
- Automation slices show read model → processor → command → event, including flows with feedback arrows.
  Compact keeps input and output events in separate boxes when they share a bounded context.
- Chapter views show source events from other chapters and keep their arrows to local read models and processors.
  The source workflows stay in their own chapters.

## [v0.17.0] - 2026-11-06

This release implements Event Modeling HCL Specification v0.8.0 ([spec RFC 0007](https://github.com/event-modeling-hcl/spec/blob/main/rfcs/0007-method-facts.md), Method Facts in the Model). The model can now state facts that earlier versions kept in descriptions, comments, or hotspots. Every v0.7.0 model stays valid with the same codes and the same severities, and `emhcl fmt` gives the same text for it. Each new rule applies only to new syntax. `version.Spec` is `v0.8.0`.

### Added

- Scenario facts. An optional `case` on a scenario names the pattern of the scenario, for example `"happy_path"` or `"appear"`. An unknown value is `EM008`, and a value from the wrong group for the scenario form is `EM304`. `empty_history = true` on a view scenario states the read model before any event. A `given` step in such a scenario is `EM301`, and `empty_history` on another scenario is `EM304`.
- Dispatch assertions. A `then` step can target a command in an `automation` action form scenario whose one `when` step targets a processor. `expect_no_dispatch = true` on that step states that the processor does not issue the command. `expect_no_dispatch` on another step, or with fields, is `EM304`. A scenario that states both outcomes for one command is `EM305`. A `then` command step in another scenario is `EM303`. A command of another workflow is `EM101`.
- Aggregate identity. `identity = field_type.<id>` on an `aggregate` names the field type of one stream. An event of that aggregate without a top-level field of the identity type is `EM018`.
- Lifecycles. A top-level `lifecycle` with `state`, `transition`, and `invalid_transition` blocks states the states of the streams of one aggregate. An invalid lifecycle is `EM017`. `state.<id>` outside a lifecycle is `EM101`.
- Evidence. A top-level `evidence_source` names a place that evidence comes from. An `evidence` record states that the source supports one attach target, with a `certainty` of `"stated"`, `"implied"`, or `"assumed"`. A `"stated"` or `"implied"` record without `source` is `EM000`.
- Decisions. A top-level `decision` states one choice and its reason. `kind = "accepted_debt"` can name a judgment code in `signal`. A decision never changes a diagnostic.
- Hotspot kinds. A hotspot accepts `kind`, `category`, `options`, and `concerns`. A request without `concerns` is `EM000`.
- Field sources. A `field_source` block in a workflow states that one field takes its value from other fields. It uses field references such as `command.open_booking.field.guest_name`. An invalid field source is `EM202`. A field name that the lookup does not find is `EM102`, and an index step in a field reference is `EM101`.
- Key flags. `correlation_key` and `deduplication_key` on a `field` or `subfield` mark outside values. On a `field_type` they are `EM000`.
- Records (`hotspot`, `evidence`, `decision`) attach to lifecycles, states, transitions, field references, and other records as the specification lists. A target kind that the record does not accept is `EM101`.
- The typed IR stores the new facts. The model has `lifecycles`, `evidence_sources`, `evidence`, and `decisions`. Workflows have `field_sources`. Scenarios have `case` and `empty_history`, and steps have `expect_no_dispatch`.
- `examples/method-facts.em.hcl` uses every new construct.

### Changed

- `emhcl fmt` writes the new attributes in the order of RFC 0007 section 4.2. `on` sorts last only in `evidence` and `decision`. Every v0.7.0 file formats to the same text.
- `emhcl export` warns and drops facts that have no interchange equivalent: `identity`, lifecycles, evidence sources, evidence, decisions, `field_source` blocks, key flags, and scenario `case`. It omits an `empty_history` scenario, because the import rejects a view specification without given steps. It omits a no-dispatch `then` step. When that leaves no `then` step, it omits the scenario.
- `emhcl import` accepts a `then` command in an automation specification whose one `when` step is a processor.
- `emhcl diff` compares lifecycles, evidence sources, evidence, and decisions. It reports a hotspot with the address `hotspot.<id>`. A diagnostic inside a hotspot, a decision, an evidence source, or a lifecycle now carries an address. A state has the address `state.<lifecycle>.<id>`.
- Diagrams show a no-dispatch step with the flag `expect_no_dispatch` in the Model view. Slides show "Expects that the command is not issued".
- The agent skill `event-modeling-hcl` (v3.1.0) targets Specification v0.8.0. Its language reference is now `references/language-v0.8.md`. The `event-modeling` skill names the HCL forms for field sources, lifecycles, evidence, decisions, and no-dispatch facts.

## [v0.16.0] - 2026-11-03

This release implements Event Modeling HCL Specification v0.7.0 ([spec RFC 0006](https://github.com/event-modeling-hcl/spec/blob/main/rfcs/0006-api-screens.md), API Screens). Core validity does not change. One judgment signal changes: a command whose only reason is `api_endpoint` now gets `EM404`, a warning in the `valid` profile and an error in the `strict` profile. Add an API screen that names the actor and flows to the command.

### Added

- An optional `kind` attribute on `screen`, `"ui"` or `"api"`. Another string is `EM008`, a value that is not a string is `EM007`, and `kind` on another block is `EM000`. `version.Spec` is `v0.7.0`.
- The typed IR stores the effective kind of each screen in the semantic field `screen_kind` (`"ui"` when omitted). `emhcl diff` reports a change of the kind as a changed screen.
- `emhcl export` writes an API screen as a `SCREEN` with `apiEndpoint`, and warns that `kind = "api"` has no interchange equivalent.
- Diagrams label an API screen "API" and show its route instead of a wireframe, in the Model, Compact, and Event Storming views.
- `examples/api-screens.em.hcl` has an API request screen and an API response screen. The screen of `complete.em.hcl` and `pet-clinic` states `kind = "ui"`.

### Changed

- `EM404` reads only the incoming flow edges and `external_trigger`. `api_endpoint` on a command is no longer a reason. Every model in `examples/` keeps its diagnostics.
- `emhcl fmt` sorts a screen `kind` first in the semantic configuration group. It never adds or removes `kind`.
- The agent skill (v2.5.0) targets Specification v0.7.0. Its language reference is now `references/language-v0.7.md`. A command sent through an API gets an API screen instead of `api_endpoint` alone.

## [v0.15.0] - 2026-11-03

This release implements [RFC 0001](rfcs/0001-machine-readable-tool-contracts.md) (Machine-Readable Tool Contracts). Programs can now read the results of `emhcl` as data. The Event Modeling HCL language is unchanged (Specification v0.6.0). Text output and exit codes stay the same, except as "Changed" lists.

### Added

- `emhcl validate --format json` writes one JSON object with `path`, `profile`, `has_errors`, `has_core_errors`, and `diagnostics`. Each diagnostic has `code`, `severity`, `summary`, `detail`, `line`, `column`, `judgment`, and `file`. A diagnostic inside a declaration also has `address`, the reference form of the innermost declaration with one, for example `command.place_order.submit`.
- `emhcl diff [--format text|json] <base> <head>` lists the declarations that a change added, removed, or changed. It compares the typed models, so a block that moves to another member file, or a new layout, gives no entry. It exits 0 when both models load and 1 when a model has a core error.
- `emhcl fmt` accepts a folder and formats each member file. `emhcl fmt --check` writes no file, prints each member file whose layout differs, and exits 1 when one differs. A syntax error in any member changes no file.
- `emhcl diagram --title <text>` sets the diagram title in the page header and the browser tab.
- `emhcl version --format json` prints the tool version and the specification version, for example `{"tool": "v0.15.0", "spec": "v0.6.0"}`.
- The agent skill (v2.4.0) states `metadata.spec_version` and `metadata.emhcl_min` in its front matter. `make skill-version-check` fails when `spec_version` differs from the specification that `emhcl` implements. `make verify` runs it.

### Changed

- `emhcl fmt` now rejects a path that is neither a `.em.hcl` file nor a folder with the same message as the other commands. The message is "model path must be a .em.hcl file or a folder".
- `emhcl validate` accepts `--profile` and `--format` in any order. A repeated option is still a usage error.
- The Makefile targets `model-fmt-check` and `examples-fmt-check` run `emhcl fmt --check`. They no longer select member files in shell.
- The playground receives each diagnostic in the JSON form of `validate --format json`, so it also gets `address`.
- The architecture guide adds the requirements FR2.1, FR6.1 to FR6.5, and FR10.8 with their matrices, and change rules 22 and 23.

## [v0.14.0] - 2026-11-02

### Added

- Specification v0.6.0 (RFC 0005, View Scenarios in Automations). An `automation` scenario without a `when` step is a view form scenario: one or more `given` events, then a read model of the same automation or an error. A missing `given` is `EM301`, a target that the view form does not allow is `EM303`, and a `then` read model of another workflow is `EM101`. Every v0.5.0 model stays valid. `version.Spec` is `v0.6.0`.
- `emhcl import` keeps a JSON automation specification without a `when` step as a view form scenario, and `emhcl export` writes it with an empty `when` list. A view form step that targets a read model of another slice is omitted with a warning.
- `examples/pet-clinic` has a view form scenario on the `notify_owner` to-do list, so the round-trip test covers the form.
- Makefile targets `model-fmt-check`, `model-valid`, and `model-ready` check one model that `MODEL=<model.em.hcl | folder>` names. Each target runs the one before it: formatting, then the default profile, then the strict profile.
- Makefile target `examples-fmt-check` fails when a file in `examples/` differs from `emhcl fmt` output. `make verify` and CI run it.

### Changed

- The `event-modeling-hcl` agent skill (v2.1.0) states the scenario rules as EBNF productions, its gates as a Makefile dependency graph, the status locks as a state table, the field-provenance rules as contracts, and a retry limit for the repair loop. The final report is a `Key: Value` header block.
- The agent skill (v2.3.0) targets Specification v0.6.0. Its language reference is now `references/language-v0.6.md` with the view form productions. A to-do read model of an `automation` gets view form scenarios: when a row enters the list, and when the completion event removes it.
- The agent skill says that a `field` block has no `description` attribute, and that a field derivation goes in the description of the element that owns the field.
- The agent skill (v2.2.0) writes its own review findings as `Review:` lines, with no EM code. Only lines that `emhcl` printed use `Error` or `Warning`. In an A/B run of the six evals, v2.1.0 made the agent's findings look like `emhcl` output in three of six runs.

## [v0.13.0] - 2026-10-30

This release updates hotspot styling. The Event Modeling HCL language is
unchanged (Specification v0.5.0).

### Changed

- Resolved hotspots use neutral gray sticky notes and show a visible **Resolved**
  label in Model, Compact, and Event Storming views. Open hotspots retain their
  red styling, so resolved questions no longer look like open issues.

## [v0.12.0] - 2026-10-30

This release implements Event Modeling HCL Specification v0.5.0 (RFC 0004, Uncoupled Authoring Controls). The [specification changelog](https://github.com/event-modeling-hcl/spec/blob/main/CHANGELOG.md) says: "v0.5.0 is a breaking revision … A v0.4.0 model does not load under v0.5.0 rules; `migrate` converts it without changing its meaning." Run `emhcl migrate -w <model>` on each v0.4.0 model.

### Added

- `emhcl migrate [-w] <model.em.hcl | folder>` converts a v0.4.0 model. It inserts a `board` that lists every workflow in the v0.4.0 effective order, writes each resolved field type as a qualified `field_type.<context>.<id>`, writes each derived title as an explicit `title`, and rewrites `translation` as `automation`. Without `-w` it prints the result; with `-w` it rewrites only the changed files. A report on stderr lists the board placement, the number of types and titles written, and each rewritten translation. It writes nothing when the input does not parse, already has a board, has an unresolvable typeless field, breaks the v0.4.0 translation rules, or fails the v0.5.0 core rules.
- The required top-level `board { workflows = [...] }` block sets the story order. A missing or repeated board is `EM015`; a workflow listed twice is `EM016`. Workflows that the board omits are off-board: valid, with no diagnostic in any profile.
- Typed IR: `Model.Board` (workflow IDs in board order), `Model.OffBoard` (unlisted workflow IDs in byte order), and `Edge.External` (the edge starts at an event of an external bounded context).
- `app.Diagnostic.Judgment` marks the judgment signals EM401–EM406, and `Diagnostics.HasCoreErrors` reports core errors only.
- The HTML diagram lists off-board workflows separately from the story. Board workflows outside every chapter appear in a "Not in a chapter" group, which is not a chapter.

### Changed

- **Breaking:** a v0.4.0 model no longer validates. Every model needs a `board`, and every `field` and `subfield` needs `type` (`EM009` otherwise). Field types are never inferred from field names.
- **Breaking:** titles are never derived. An omitted title has `TitlePresent == false` in the IR; views show the ID instead. An explicit empty title has `TitlePresent == true` and `Title == ""`. The title-casing helper is removed.
- **Breaking:** chapters are membership sets. List order has no meaning, chapter blocks may live in any member file, a repeated entry is `EM002`, and `EM014` applies to one-file and folder models alike.
- **Breaking:** the IR no longer depends on file layout. `Model.Workflows` is the board sequence, then off-board workflows in ID order. Catalog items, chapters, chapter members, hotspots, workflow elements, tables, screen images, and scenarios are sorted by ID. Field order, scenario steps, and explicit reference lists keep source order.
- An `automation` may consume internal and external events. Export writes slice type `TRANSLATION` for an automation with at least one external edge and `AUTOMATION` otherwise; import maps `TRANSLATION` to `automation` and writes a `board` in slice order. Export warns about off-board workflows and writes them after the board.
- The profile sets only the severity of judgment signals. A model without core errors always yields the typed IR, HTML, and JSON: `diagram`, `serve`, and `export` are no longer gated by policy. A `strict` error still makes `validate` exit 1; `serve --profile strict` shows the diagram with a banner that lists the policy errors.
- The examples are migrated to v0.5.0.

### Removed

- The `translation` workflow keyword and the IR `Translation` workflow kind.
- Diagnostics `EM006`, `EM011`, `EM012`, `EM013`, and `EM407`, and every rule that depended on the number of member files.

### Fixed

- Migration rejects v0.4.0-invalid one-file chapter ranges and chapters spread across several files before rewriting.
- The IR records `TitlePresent` separately from literal title text, so `title = ""` is not confused with omission. Rendering and export preserve literal empty titles.
- The toolchain, CI verification, and release builds select Go 1.26.10, which fixes standard-library vulnerability GO-2026-6809 in `crypto/x509` (reachable from `emhcl serve`).

## [v0.11.0] - 2026-10-09

This release adds a slideshow to the standalone HTML diagram. The Event Modeling HCL language is unchanged (Specification v0.4.0).

### Added

- A Slides view in the HTML diagram for readers who do not know Event Modeling. It shows one slice per slide: the screenshot or a wireframe of the screen first, then the Given / When / Then examples, then the event model steps and their fields. Arrow keys, buttons, a slide list, and swipes move between slides and continue into the next chapter.
- Slide navigation includes Home/End and PageUp/PageDown keys, a progress bar, bookmarkable slide links, and full-screen presentation where the browser permits it.

### Changed

- Opening the Storming or Compact view no longer renders the Model board first. The status and context filters belong to the page, and each board applies them on its own.

## [v0.10.0] - 2026-10-09

This release reorganizes the standalone HTML diagram around chapters. The Event Modeling HCL language is unchanged (Specification v0.4.0).

### Added

- Chapters as the top-level navigation of the standalone HTML diagram: a chapter picker with previous/next arrows that keep the current view, bookmarkable fragment links, and browser Back navigation.
- An All chapters overview with one card per chapter, previewing its first and last slice and the number of slices between them.

### Changed

- Model, Compact, and Storming diagrams show only the selected chapter instead of dimming other chapters, and no longer repeat the chapter title as a band. Context Map covers the whole model. Single-chapter models open their chapter directly; models without chapters keep whole-model diagrams.
- The diagram toolbar stays on one row on desktop: status, bounded-context, and field-detail options moved into a **Filters** popover with an active-filter count, and only statuses and contexts present on the current board are offered.
- Header counts describe the current chapter on chapter pages and the whole model on the overview and Context Map.
- Storming rows within a flow run in causal order from top left, so a board no longer opens on empty space.

### Fixed

- CI verification, cross-platform builds, and release builds explicitly select Go 1.26.9 rather than allowing a cached vulnerable Go 1.26 patch.

## [v0.9.0] - 2026-10-07

This release implements Event Modeling HCL Specification v0.4.0. A model can be one `.em.hcl` file or a folder of `.em.hcl` files.

### Added

- Folder models, as Specification v0.4.0 and RFC 0002 define them. A folder is one model. Every `.em.hcl` file directly in the folder joins the model, in file name order.
- The new diagnostics EM013 (chapters in several files), EM014 (workflow in several chapters), and EM407 (workflow outside every chapter).
- The example folder `examples/pet-clinic/`.
- `emhcl serve` reloads the page when a member file of the model folder is added, removed, renamed, or edited. A member file is a `.em.hcl` file directly in the folder with a name that does not start with a dot. An empty folder shows error EM001 in `serve`.
- The browser playground has file tabs when the host page has a `#files` element. You can add, rename, and remove files. The playground renders all tabs as one folder model, and a click on a diagnostic opens its file.
- `eventModelingRender` in the WebAssembly module accepts an array of `{name, source}` files as well as one string. Each diagnostic has a `file` field.

### Changed

- `emhcl validate`, `emhcl diagram`, `emhcl serve`, and `emhcl export` accept a `.em.hcl` file or a folder.
- The detail of EM002 names the first declaration as `file:line:column`. This applies only to duplicate top-level declarations: catalog blocks, chapters, hotspots, workflows, and the events, aggregates, and field types that a bounded context owns. It does not apply to workflow children or fields.
- Each diagnostic names the member file that it points at.
- `emhcl fmt` refuses a folder and formats one `.em.hcl` file at a time.
- The diagram states Specification v0.4.0 as its language version.

## [v0.8.0] - 2026-10-07

### Added

- The command `emhcl export <model.em.hcl> [-o file.json]` converts a valid model to slice-based Event Modeling JSON. Without `-o`, it writes the JSON to stdout.
- The command `emhcl import <file.json> [-o model.em.hcl]` converts Event Modeling JSON to formatted `.em.hcl` and validates the result. Without `-o`, it writes the source to stdout.
- Import accepts a document only if the published Event Modeling JSON schema accepts it, the same result as `ajv`. Export applies the same rules to its output. An error names the JSON path of the fault.
- Import keeps the `sliceType` that the document declares. It omits a child that the workflow kind does not allow, and it writes a warning.
- Import and export keep these items: the order of each `to` and `from` list, bounded-context identity, prototype objects, field examples, specification examples, and specification tags.
- Object keys in prototypes and examples keep their text and their order. Import writes a key such as `for` or `a-b` in quotes. Keys that differ only by Unicode normalization stay separate.
- Both commands write a warning at each place where data has no equivalent on the other side. Examples are canvas IDs, layout, catalog metadata, hotspots, and error-step titles that differ from the error text.
- The typed model has the new fields `example` on fields and field types. Field types also have `mapping`, `optional`, `technical_attribute`, `generated`, and `schema`.
- Import and export fail when a slice has more than one actor. JSON slices list actors without a link to screens, and Specification v0.3.0 has no actor attribute on a workflow, so no correct native form exists. Import fails for a slice that lists two or more actors, even when it has no screens. Export fails for a workflow whose screens name two or more actors. Import and export do not choose an actor for you.
- `emhcl export` refuses an `-o` target that ends in `.em.hcl` or that is the source file, and it exits with code 2. Thus it cannot overwrite the model.

### Changed

- `examples/course_subscriptions.em.hcl` has separate workflows for the student catalog view and the course-manager catalog view.

### Limits

- Conversion is a projection, not a lossless copy of a canvas. Warnings list the losses.
- Export, then import, then a second export gives the same JSON for each file in `examples/` and `testdata/valid/`. This is not true for all JSON from other tools, because import changes IDs, names, and types to native labels.
- Unicode normalization can change the text of a string value, but not the text of an object key.
- The two Cart fixtures give different `aggregate` metadata to two read models. No evidence shows which value is correct.

## [v0.7.3]

### Added

- `Compact` diagram view: one events row, each bounded context drawn as a dashed rounded box with an auto-assigned colour (pink reserved for external systems). Within a slice a box sits right of the command that emits its events and left of the read model they feed, so automation and translation slices show the upstream (given) event's box first, then the produced event's. Arrows run command → event (solid) → read model. The aggregate (cube icon) is a sticky on top of its event, without arrows; external events carry a pink external-system sticky (globe icon) instead.

## [v0.7.2] - 2026-10-02

### Added

- Zoom for the `Model` and `Storming` diagram views: toolbar controls
  (−, reset to 100%, +, Fit width), Ctrl/⌘ + scroll or trackpad pinch anchored
  at the cursor, and `+`/`-`/`0`/`F` keys. Range 25%–200%; each view keeps its
  own zoom level.

### Changed

- Hotspots in the `Model` view render as large red sticky notes (~60% of the
  pinned card) showing the question, instead of a small `?` badge. Slice
  hotspots sit in the slice's Screens row, under the slice title and above
  its actors and screens.

## [v0.7.1] - 2026-09-22

This release updates the styling of Event Modeling diagrams - it's now consistent
with the presentation of the `Storming` view.

### Changed

- Event Modeling and Context map diagrams now use a style similar to that of the Storming
view.

## [v0.7.0] - 2026-09-21

This release adds two new rendered views to the diagram canvas and completes
the `eventmodeling-hcl` removal scheduled in v0.6.0. The Event Modeling HCL
language is unchanged and still implements Specification v0.3.0.

### Added

- `Storming` view: renders the model as tactical Event Storming, one row per
  workflow with sticky notes for screens, commands, aggregates, events,
  automations/translations, and read models. An actor card renders beside
  every screen that has one (to the screen's left when the screen precedes a
  command, to its right when the screen follows a read model). A workflow
  connected to another by an edge is placed to the right of the workflow it
  depends on; independent workflows run in parallel rows. Hotspots render as
  a bigger sticky that also shows its question once field details are
  enabled. A reading-note banner clarifies how tactical Event Storming and
  Event Modeling differ as methodologies.
- `Context Map` view **(experimental)**: derives a DDD bounded-context map
  from cross-context event consumption — one node per bounded context, with
  upstream → downstream edges labeled customer/supplier, or anti-corruption
  when the consumer is a `translation` workflow. The heuristic derivation and
  the layout may still change in a future release.
- An in-page `Model` / `Storming` / `Context Map` view switcher in the
  masthead. `diagram`, `serve`, and the WebAssembly playground all render
  every view from the same generated document; no CLI flags changed.

### Removed

- The deprecated `eventmodeling-hcl` executable and its
  `github.com/event-modeling-hcl/eventmodeling-hcl/cmd/eventmodeling-hcl`
  install path, as scheduled in v0.6.0. Use `emhcl`.

## [v0.6.0] - 2026-09-14

This release renames the command-line tool to `emhcl` and adds reproducible,
versioned installation through `go install`. The Event Modeling HCL language is
unchanged and still implements Specification v0.3.0.

### Added

- Install the canonical command for the current user with
  `go install github.com/event-modeling-hcl/eventmodeling-hcl/cmd/emhcl@v0.6.0`.
  Versioned Go installs report `emhcl v0.6.0`.
- Release archives include both the canonical `emhcl` executable and the
  v0.6-only compatibility executable.

### Changed

- Renamed the command, release archives, rendered-diagram attribution, and
  playground branding from `eventmodeling-hcl` to `emhcl`.

### Deprecated

- The `eventmodeling-hcl` executable and
  `github.com/event-modeling-hcl/eventmodeling-hcl/cmd/eventmodeling-hcl`
  install path remain functional for v0.6.0 and will be removed in v0.7.0.

## [v0.5.0] - 2026-09-10

This release adds interactive ways to author and preview models, improves the
diagram's domain layout, and reorganizes the implementation around explicit
application and validation boundaries. The Event Modeling HCL language is
unchanged — it still implements Specification v0.3.0.

### Added

- `serve <model.em.hcl> [--addr H] [--port N] [--profile P]` command: a local
  edit-and-render loop that watches one model and live-reloads the rendered
  diagram in the browser. It binds `127.0.0.1:8080` by default; `--port 0`
  requests an available port and the actual URL is printed after binding.
- In-browser playground: the real parse, validate, format, and render core
  compiled to WebAssembly (`cmd/wasm`), driven by a dependency-free editor under
  `web/playground/`. Everything runs client-side — nothing typed leaves the
  browser.
- Playground integration hooks for a host-supplied editor and initial source,
  plus `eventmodeling:status`, `eventmodeling:diagnostics`, and
  `eventmodeling:rendered` events.
- `cmd/playground-seed` (with `internal/playground`) generates the playground's
  seed model from `examples/minimal.em.hcl`.
- `build-wasm` and `wasm-check` Makefile targets; `wasm-check` runs as part of
  `make verify`.
- `architecture-guide.md` documents the repository's Axiomatic Design
  requirements, influence matrix, module contracts, and change rules.

### Changed

- Rendered diagrams now group domain events into one lane per aggregate under a
  bounded-context header, replacing the single flat Events swimlane. The
  Screens, Processors, and Model rows are unchanged, and all wiring, filtering,
  drawer, and theme behavior is preserved.
- CLI, WebAssembly, and live-server use cases now share `internal/app`; source
  interpretation is centralized in `internal/source`, grammar lives in
  `internal/syntax`, and canonical model construction requires a
  validator-issued typed document.
- The Go toolchain is pinned to patched Go 1.26.6 for release and verification
  builds.


## [v0.4.0] - 2026-09-07

This release implements Event Modeling HCL Specification v0.3.0: a `field` block
may omit a redundant `type`, and a `fields` list declares several typed fields
at once.

### Added

- Field shorthand: a `field` block may omit `type` and infer the same-named
  `field_type` — resolved in the owning `bounded_context` for event and subfield
  fields, and by unique document-wide name for workflow-element fields.
- `fields = [field_type.<...>]` list attribute on events, workflow elements,
  tables, and scenario steps, synthesizing one field per entry.
- Screen `field` blocks and `fields` lists are now exercised by the shipped
  examples and covered by tests.

### Changed

- A `field_type` declaration must still set an explicit built-in `type`; only
  plain `field` blocks may use the shorthand.
- The formatter ranks the `fields` attribute with the semantic group, before
  `from` and `to`.
- The rendered HTML diagram reports Event Modeling HCL Specification v0.3.0.

## [v0.3.1] - 2026-09-07

This release polishes the diagram canvas introduced in v0.3.0.

### Changed

- Actor cards render directly beside their associated screen card instead of
  in a dedicated actor swimlane.
- Backward-pointing flow arrows (whose target sits left of their source in
  the left-to-right layout) render with a dashed stroke, reverting to solid
  only while hovered.

## [v0.3.0] - 2026-09-06

This release adds rendering tooling while retaining full compatibility with the
v0.2.0 Event Modeling HCL language specification.

### Added

- `diagram <model.em.hcl> [-o <file>]` command for generating a self-contained,
  interactive HTML Event Model canvas from the validated typed IR.
- Workflow-level `screen_image` previews, canonical flow arrows, slice filters,
  scenario details, field metadata, chapters, and hotspots in rendered diagrams.
- Content-adaptive left-to-right slice layouts with dedicated actor and processor
  swimlanes, horizontally grouped events, and actor-to-screen highlighting.
- Event Storming pink styling for events owned by external bounded contexts,
  while domain events retain their orange styling.

### Changed

- The typed IR retains field-type ID/PII metadata and scenario examples needed
  by downstream renderers.

## [v0.2.0] - 2026-09-05

Implements the v0.2.0 native HCL language surface. See the
[specification changelog](https://github.com/event-modeling-hcl/spec/blob/main/CHANGELOG.md)
for the normative language history.

### Added

- `fmt` command that canonicalizes whitespace and attribute order idempotently
  while preserving semantic block and scenario order.
- Validation profiles `--profile workshop|valid|strict`, with `valid` as the
  default and `strict` escalating unreasoned commands and open hotspots to errors.
- Stable `EMxxx` diagnostic codes, reported as
  `file:line:column: Severity EMxxx: message`.
- Typed IR via `internal/model.Load`: a validation-gated model with effective
  titles, normalized source-to-target edges, and semantic/presentation separation.
- Invalid fixtures for reverse-flow and State-View `when` scenarios.

### Changed

- Moves the public Go module to
  `github.com/event-modeling-hcl/eventmodeling-hcl`.
- Enforces one canonical flow spelling per edge; reverse forms now fail validation.
- State View scenarios take one or more event `given` steps and `then` read-model
  steps, with no `when`.
- Titles are optional and derived from labels when absent.

### Removed

- The `query` scenario target and reverse flow spellings.

## [v0.1.0] - 2026-09-02

- Initial native HCL validator release.
