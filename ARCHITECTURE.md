# tree-sitter-mulesoft architecture

This repository holds two tree-sitter grammars for MuleSoft file formats, DataWeave (`.dwl`) and RAML (`.raml`). Each grammar is a self-contained package with its own `grammar.js`, generated C parser, highlight queries, tests, and Rust, Node.js, Python, and Go bindings. The root ties them together as a Cargo workspace and an npm workspace, and releases them as one unit under a single version.

The design choice that shapes the rest is that the generated parser files are committed. Consumers install a crate or package that already contains `src/parser.c`, so nobody needs the tree-sitter CLI to use a grammar. CI fails when a committed parser differs from what `tree-sitter generate` produces from the current `grammar.js`.

The repository owns syntax only: each grammar turns source text into a syntax tree, and interpreting that tree (validating a RAML API, linting a DataWeave script) is up to the consuming tool. DataWeave and RAML share no rules and change independently, even though they are versioned and released together. Only the two grammar packages go to a registry; the workspace root is private.

## Major components

### [dataweave](dataweave/)

The DataWeave grammar, written from scratch in JavaScript (`grammar.js`) with no external scanner. It owns the generated parser in `src/`, highlight queries in `queries/`, corpus tests and sample `.dwl` fixtures in `test/`, and the Rust, Node.js, Python, and Go bindings under `bindings/`, with `pyproject.toml` and `setup.py` for the Python package. It publishes as the `tree-sitter-dataweave` crate, npm package, and Python package.

### [raml](raml/)

The RAML grammar, built on YAML syntax. In addition to the generated parser it carries a hand-maintained C external scanner (`src/scanner.c`) and the YAML schema files (`src/schema.core.c`, `src/schema.json.c`, `src/schema.legacy.c`). The scanner is adapted from the `tree-sitter-yaml` scanner, as [NOTICE](NOTICE) records, and `test/scanner_test.c` exercises it directly. Its layout otherwise mirrors `dataweave/`, and it publishes as the `tree-sitter-raml` crate, npm package, and Python package.

### [tools](tools/)

`generate-node-kinds.mjs` writes each grammar's `test/node-kinds.txt` snapshot from its `src/node-types.json`. The version, package-contents, and release checks are not kept here: the workflows call the shared composite actions in [alfpricot/tree-sitter-tools](https://github.com/alfpricot/tree-sitter-tools) at its moving `v1` tag, once per grammar directory.

### [.github/workflows](.github/workflows/)

The automation described in the next sections.

### Root files

`tree-sitter.json` declares both grammars to the tree-sitter CLI (name, scope, file types, highlight query). `Cargo.toml` is the Rust workspace with members `dataweave` and `raml`; it has no version of its own, and each crate states the release version in its own `[package]` table, which is what the shared release checks read.

`go.mod` declares one Go module for the repository, with a binding package in each grammar directory, so a release tag versions both.

`package.json` is the private npm workspace root. It holds the shared oxlint, oxfmt, TypeScript, and tree-sitter CLI dev dependencies, and gala keeps its version equal to the grammars' version. `.oxlintrc.json` and `.oxfmtrc.json` configure the lint and format tools for both grammars, and `tsconfig.json` type-checks the Node bindings and the `tools/` scripts. `.gala.toml` configures version and changelog calculation. `tree-sitter-tools.json` tells the shared `changes` action which grammar paths the crates build from and adds the `min-tree-sitter` job to the jobs the Verify roll-up may skip.

## External systems and data flow

The grammars read no external system at run time. A consumer hands source text to the generated parser through one of the bindings and receives a syntax tree; highlight queries in `queries/highlights.scm` map nodes to highlight names.

At build and release time the repository talks to these services:

- **GitHub Actions** runs verification and the release workflows, which call the shared actions in `alfpricot/tree-sitter-tools`.
- **PyPI** receives the Python packages through trusted publishing, and the Go module proxy serves the Go bindings from the release tags.
- **crates.io** and **npmjs** receive the published packages through trusted publishing, so the repository stores no registry token.
- **GitHub Packages** receives a copy of the npm packages scoped to the repository owner, and supplies the gala release tool to the release workflow.

## Build, test, release, and deploy

The `Verify` workflow (`verify.yml`) runs on every pull request, on pushes to `dev` and `main`, and on manual runs. It:

- in its first job, `changes`, scans the working tree and the Git history for secrets with Gitleaks (`--redact`), lints the workflow files, validates every YAML file, checks that every tree-sitter CLI version pin matches and that every version file in both grammars and the root agrees, and plans which build jobs the change needs;
- checks the pull request title;
- lints, type-checks (`tsc -p tsconfig.json`), and format-checks the JavaScript sources;
- regenerates both parsers and fails on drift in `parser.c`, `grammar.json`, `node-types.json`, and the node-kind snapshots;
- compiles the RAML scanner with warnings as errors, runs its test under AddressSanitizer and UndefinedBehaviorSanitizer, and runs `tree-sitter fuzz` on the RAML grammar when the scanner or the workflow changes;
- runs the corpus tests, and parses every fixture and rejects `ERROR` or `MISSING` nodes;
- runs `cargo fmt`, `clippy`, and `cargo test`, builds the Rust crates against the lowest tested tree-sitter version (0.26) as well, and, when a path a crate builds from changes, builds both crates at their declared minimum Rust version from a throwaway consumer project;
- checks the contents of both crates and both npm packages with the shared `package-check` action, plus the RAML schema sources;
- tests the Go bindings at the Go version `go.mod` declares, tests each Python package from its source distribution when a path it uses changes, and builds the wheels when the Python build changes or the pull request targets `main`;
- installs the packed npm packages and tests them on Linux, and on Windows too when the change touches what the Windows addon build sees, on every push to `main`, and on every manual run.

The job plan comes from the shared `changes` action, run at the repository root (which sees root files such as the workflows and the workspace `Cargo.toml`, plus the grammar paths in `tree-sitter-tools.json`) and in each grammar directory (which sees its own scanner and Node binding paths); the workflow combines the three. A pull request that touches only markdown files at the root or under `docs/`, `NOTICE`, `CODEOWNERS`, or the Dependabot config skips the build jobs, and so does a draft pull request. A title or body edit skips them when the last completed Verify run for the same head succeeded. The final `Verify` job uses the shared `verify-result` action to require every job to succeed or be skipped as planned.

`dev` is the default branch and `main` is the production branch. After each push to `main`, and on a manual run from `main`, `gala-release.yml` runs gala in the `release` environment. gala writes the next version into both crates' `Cargo.toml` every `package.json` and `tree-sitter.json`, and both `pyproject.toml` files, then regenerates both parsers (they embed the `tree-sitter.json` version) and writes `CHANGELOG.md`. It commits, tags `vMAJOR.MINOR.PATCH`, pushes over the `RELEASE_DEPLOY_KEY` deploy key, and fast-forwards `dev`. Checkout keeps no credential, and only the step that runs gala receives the key.

The workflow then dispatches `release.yml` on the tag. That workflow resolves and verifies the tag with the shared release actions, builds native addons, Python distributions, and a WASM build of each grammar, publishes both packages to crates.io, npmjs, GitHub Packages, and (while `PUBLISH_PYPI` is `true`) PyPI, and creates the GitHub Release with the WASM builds and both node-kind snapshots attached. No registry publish runs unless every prebuild succeeded, so no registry gets a version the others lack. [docs/RELEASING.md](docs/RELEASING.md) has the step-by-step release procedure. `cache-cleanup.yml` deletes stale Actions caches on a daily schedule.

Nothing in this repository is deployed to a server; the output is the published packages.

## Where things live

| Path | Holds |
| --- | --- |
| `dataweave/grammar.js`, `raml/grammar.js` | Grammar definitions, the source of truth for each parser |
| `dataweave/src/`, `raml/src/` | Generated parser files (committed) and, for RAML, the external scanner |
| `*/queries/` | Highlight queries |
| `*/test/corpus/` | Tree assertions in tree-sitter's corpus format |
| `*/test/fixtures/` | Larger real-shaped sample files that must parse without error |
| `*/test/node-kinds.txt` | Snapshot of node kinds and the types each field accepts, regenerated by `tools/generate-node-kinds.mjs` |
| `*/bindings/` | Rust crate source, Node.js addon, Python extension, and Go package |
| `tools/` | The node-kind snapshot generator |
| `.github/workflows/` | Verification, release, and maintenance workflows |
