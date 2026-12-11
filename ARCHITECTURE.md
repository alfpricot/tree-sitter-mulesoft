# tree-sitter-mulesoft architecture

This repository holds two tree-sitter grammars for MuleSoft file formats, DataWeave (`.dwl`) and RAML (`.raml`). Each grammar is a self-contained package with its own `grammar.js`, generated C parser, highlight queries, tests, and Rust and Node.js bindings. The root ties them together as a Cargo workspace and an npm workspace, and releases them as one unit under a single version.

The design choice that shapes the rest is that the generated parser files are committed. Consumers install a crate or package that already contains `src/parser.c`, so nobody needs the tree-sitter CLI to use a grammar. CI fails when a committed parser differs from what `tree-sitter generate` produces from the current `grammar.js`.

The repository owns syntax only: each grammar turns source text into a syntax tree, and interpreting that tree (validating a RAML API, linting a DataWeave script) is up to the consuming tool. DataWeave and RAML share no rules and change independently, even though they are versioned and released together. Only the two grammar packages go to a registry; the workspace root is private.

## Major components

### [dataweave](dataweave/)

The DataWeave grammar, written from scratch in JavaScript (`grammar.js`) with no external scanner. It owns the generated parser in `src/`, highlight queries in `queries/`, corpus tests and sample `.dwl` fixtures in `test/`, and the Rust crate and Node.js addon under `bindings/`. It publishes as the `tree-sitter-dataweave` crate and npm package.

### [raml](raml/)

The RAML grammar, built on YAML syntax. In addition to the generated parser it carries a hand-maintained C external scanner (`src/scanner.c`) and the YAML schema files (`src/schema.core.c`, `src/schema.json.c`, `src/schema.legacy.c`). The scanner is adapted from the `tree-sitter-yaml` scanner, as [NOTICE](NOTICE) records, and `test/scanner_test.c` exercises it directly. Its layout otherwise mirrors `dataweave/`, and it publishes as the `tree-sitter-raml` crate and npm package.

### [tools](tools/)

Two Node.js scripts. `release-versions.mjs` (with its test) checks that the root `Cargo.toml`'s `[workspace.package]` version, which both crates inherit, matches the root and grammar `package.json` files and every `tree-sitter.json`, and, given a tag, that they all carry the tag's version. `Verify` runs it on every pull request and `release.yml` runs it before publishing. `generate-node-kinds.mjs` writes each grammar's `test/node-kinds.txt` snapshot from its `src/node-types.json`.

### [.github/workflows](.github/workflows/)

The automation described in the next sections.

### Root files

`tree-sitter.json` declares both grammars to the tree-sitter CLI (name, scope, file types, highlight query). `Cargo.toml` is the Rust workspace with members `dataweave` and `raml`; its `[workspace.package]` version is the one both crates inherit.

`package.json` is the private npm workspace root. It holds the shared oxlint, oxfmt, and tree-sitter CLI dev dependencies, and gala keeps its version equal to the workspace version. `.oxlintrc.json` and `.oxfmtrc.json` configure the lint and format tools for both grammars. `.gala.toml` configures version and changelog calculation.

## External systems and data flow

The grammars read no external system at run time. A consumer hands source text to the generated parser through the Rust crate or the Node.js addon and receives a syntax tree; highlight queries in `queries/highlights.scm` map nodes to highlight names.

At build and release time the repository talks to these services:

- **GitHub Actions** runs verification and the release workflows.
- **crates.io** and **npmjs** receive the published packages.
- **GitHub Packages** receives a copy of the npm packages scoped to the repository owner, and supplies the gala release tool to the release workflow.

## Build, test, release, and deploy

The `Verify` workflow (`verify.yml`) runs on every pull request, on pushes to `dev` and `main`, and on manual runs. It:

- checks the pull request title and scans the working tree and the Git history for secrets;
- lints and format-checks the JavaScript sources, tests the release scripts, and checks that every version file agrees;
- regenerates both parsers and fails on drift in `parser.c`, `grammar.json`, `node-types.json`, and the node-kind snapshots;
- compiles the RAML scanner with warnings as errors and runs its test under AddressSanitizer and UndefinedBehaviorSanitizer;
- runs the corpus tests, and parses every fixture and rejects `ERROR` or `MISSING` nodes;
- runs `cargo fmt`, `clippy`, and `cargo test`, and builds the Rust crates against the lowest tested tree-sitter version (0.26) as well;
- checks the contents of both crates and both npm packages, then installs the packed npm packages and tests them on Linux and Windows;
- lints the workflow files, validates every YAML file, and checks that every tree-sitter CLI version pin matches.

A pull request that touches only the root `README.md`, `CONTRIBUTING.md`, or `SECURITY.md` skips the heavy jobs, and so does a draft pull request.

`dev` is the default branch and `main` is the production branch. After each push to `main`, and on a manual run from `main`, `gala-release.yml` runs gala. gala bumps the `[workspace.package]` version and writes it into every `package.json` and `tree-sitter.json`, then regenerates both parsers (they embed the `tree-sitter.json` version) and writes `CHANGELOG.md`. It commits, tags `vMAJOR.MINOR.PATCH`, pushes over a deploy key, and fast-forwards `dev`.

The workflow then dispatches `release.yml` on the tag. That workflow verifies the tag, builds native addons, publishes both packages to crates.io, npmjs, and GitHub Packages, and creates the GitHub Release. [docs/RELEASING.md](docs/RELEASING.md) has the step-by-step release procedure. `cache-cleanup.yml` deletes stale Actions caches on a daily schedule.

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
| `*/bindings/rust/`, `*/bindings/node/` | Rust crate source and Node.js addon |
| `tools/` | Release version check script and its tests, and the node-kind snapshot generator |
| `.github/workflows/` | Verification, release, and maintenance workflows |
