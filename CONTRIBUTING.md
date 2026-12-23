# Contributing

Thanks for considering a contribution to `event-modeling-hcl`.

## Development setup

Install Go 1.25 or newer, then build and test from a checkout:

```bash
go build ./...
make verify
```

- `make help` lists individual commands.
- `make verify` runs the same checks as CI (Run it before opening a pull request):
  - `gofmt` formatting,
  - `go mod tidy` drift,
  - `go vet`,
  - unit tests,
  - race tests,
  - `staticcheck`,
  - `govulncheck`,
  - validation of every example in `examples/`,
  - and a check that every example file is `emhcl fmt` formatted (`emhcl fmt --check`).

## Code conventions

- Follow the responsibilities and change sequence in
  [architecture-guide.md](architecture-guide.md). In particular, entry points
  delegate to `internal/app`, grammar belongs to `internal/syntax`, shared
  source interpretation belongs to `internal/source`, and validation policy
  belongs to `internal/validator`.
- Prefer table-driven tests with `t.Run` subtests, matching the existing style
  in `internal/validator/validator_test.go` and
  `internal/cli/cli_test.go`.
- Diagnostics use `hcl.Diagnostics`: a short, no-period `Summary` and a full
  sentence `Detail`, matching the existing HCL/Terraform ecosystem
  convention.
- Exported identifiers need a doc comment starting with the identifier name.

## Changing the language grammar

The language is defined in the
[specification repository](https://github.com/event-modeling-hcl/spec), not
here. This repository implements it. A change is a language change if it affects
valid source, validation, a diagnostic code, canonical formatting, or the typed
IR. Examples are a new block, a new attribute, or a new `EMxxx` code.

Do the steps of a language change in this order:

1. Open an RFC in the specification repository. Its
   [RFC process](https://github.com/event-modeling-hcl/spec/blob/main/rfcs/README.md)
   gives the sections. State the need, the requirement, and the control of the
   new feature, and its effect on the board, the chapters, and the other
   controls.
2. Wait until the RFC is accepted and the specification has the change.
3. Implement it here. Set `Spec` in `internal/version/version.go` to the
   specification version, and update `architecture-guide.md` and `CHANGELOG.md`.

A pull request that adds language behavior without an accepted RFC cannot be
merged. If you already have code, open the RFC and link your branch. A bug fix,
a new view of the diagram, or a new command needs no RFC.

## Pull requests

- Keep changes focused; unrelated cleanup belongs in a separate PR.
- Update `CHANGELOG.md` for user-visible changes.
- Make sure `make verify` passes before requesting review.

## Preparing a release

Record every user-visible change under `## [Unreleased]` in `CHANGELOG.md`,
then run:

```bash
make prepare-release version=vX.Y.Z
```

The command rejects a version that is not a stable `vMAJOR.MINOR.PATCH`
newer than the latest tag, and an empty `[Unreleased]` section. It dates the
`[Unreleased]` notes as `vX.Y.Z`, moves the release references in `Makefile`,
`README.md`, and `architecture-guide.md` to `vX.Y.Z`, and runs `make verify`.
If the release changes the specification version, update the specification
sentence at the top of `README.md` first. Review the diff, commit it, and push
an annotated `vX.Y.Z` tag to publish the release.
