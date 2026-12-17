# Contributing to tree-sitter-mulesoft

Two tree-sitter grammars, DataWeave and RAML, with Rust, Node.js, Python, and Go bindings.

## Before you start

1. Branch from **`dev`**. `main` is the production branch and only receives release pull requests.
2. Read [ARCHITECTURE.md](ARCHITECTURE.md) for how the two grammars and the release automation fit together.
3. There is no local configuration file to create; the repository reads no environment variables or secrets.

## Local setup

You need Rust 1.85 or later, a C compiler (`gcc` or `clang`), and Node.js 26 (the version in `.nvmrc`). The Python and Go bindings need Python 3.11 or later and Go 1.26 or later. From the repository root, install the dev dependencies and the tree-sitter CLI version CI uses, without changing `package.json`:

```bash
npm install --no-save tree-sitter-cli@0.27.2
```

Each package's `install` script (`node-gyp-build`) uses a prebuilt native addon when one exists and otherwise compiles the addon with `node-gyp`, which needs a C++ toolchain. An install on a machine without one fails at that step.

The generated parser files (`src/parser.c`, `src/grammar.json`, and `src/node-types.json`) are committed for each grammar. Regenerate and commit their diffs after changing either `grammar.js`. A failed generation leaves the previous parser in place, so verify that the command succeeds before trusting a test result.

```bash
cd dataweave && npx --yes --package=tree-sitter-cli@0.27.2 -- tree-sitter generate
cd ../raml && npx --yes --package=tree-sitter-cli@0.27.2 -- tree-sitter generate
```

## Validation before a pull request

`Verify` (`.github/workflows/verify.yml`) runs these checks on every pull request.

Rust formatting, lints, and tests:

```bash
CC=gcc CXX=g++ cargo fmt --all --check
CC=gcc CXX=g++ cargo clippy --workspace --all-targets -- -D warnings
CC=gcc CXX=g++ cargo test --workspace
```

Corpus suites, plus a refresh of each node-kind snapshot after a grammar change:

```bash
cd dataweave && npx --yes --package=tree-sitter-cli@0.27.2 -- tree-sitter test && node ../tools/generate-node-kinds.mjs .
cd ../raml && npx --yes --package=tree-sitter-cli@0.27.2 -- tree-sitter test && node ../tools/generate-node-kinds.mjs .
```

`dataweave/test/corpus/` and `raml/test/corpus/` contain focused tree assertions. The fixtures in each `test/fixtures/` are larger real-shaped samples and must parse without `ERROR` or `MISSING` nodes.

Go bindings, for both grammars:

```bash
go test -a ./dataweave/bindings/go ./raml/bindings/go
```

`-a` is needed because cgo does not track the parser sources the bindings include, so a cached build could test an old parser.

Python bindings, in a virtual environment, one grammar at a time (replace `dataweave` with `raml` for the other):

```bash
python -m pip install './dataweave[core]' pytest
python -m pytest dataweave/bindings/python/tests
```

JavaScript lint and format cover each package's `grammar.js` and `bindings/node/*.js`, plus the scripts in `tools/`. oxlint, oxfmt, and TypeScript are installed once at the repository root and read the root `.oxlintrc.json`, `.oxfmtrc.json`, and `tsconfig.json`; `npm run lint` runs oxlint and then `tsc -p tsconfig.json`, which type-checks the Node bindings and the `tools/` scripts. The root scripts cover both packages. Each package also has its own `lint`, `format`, and `format:check` scripts that you can run from inside `dataweave/` or `raml/`.

```bash
npm run lint
npm run format:check
npm run format
```

The version, package-contents, and release checks come from the shared actions in [alfpricot/tree-sitter-tools](https://github.com/alfpricot/tree-sitter-tools). With a clone of it next to this repository, the same checks run locally from each grammar directory:

```bash
cd dataweave
node ../../tree-sitter-tools/scripts/ci-policy.mjs versions
node ../../tree-sitter-tools/scripts/package-check.mjs
```

CI also does a few things a local run usually skips. It compiles the RAML scanner with warnings as errors, runs `raml/test/scanner_test.c` under AddressSanitizer and UndefinedBehaviorSanitizer, and fuzzes the RAML grammar with `tree-sitter fuzz` when the scanner changes. It builds both crates at their declared minimum Rust version, tests the Python packages from their source distributions on the oldest and newest supported Python, and builds the wheels when the Python build changes. It installs the packed npm packages and tests them on Linux, and on Windows when the change touches what the Windows addon build sees, which a local run on another platform does not cover.

## Pull requests

- Open pull requests against **`dev`**.
- Use a Conventional Commit title (`feat:`, `fix:`, `docs:`, `chore:`, `test:`, ...).
- Regenerate and commit parser artifacts and node-kind snapshots with every grammar change.
- Add a corpus case or fixture coverage for each new construct.
- Keep Rust formatting and clippy clean.
- Link the issue the pull request resolves in its description.

## Releases

Releases are cut by gala from the Conventional Commit history when `dev` is promoted to `main`; do not bump versions or edit `CHANGELOG.md` by hand. The version lives in both crates' `Cargo.toml`, every `package.json`, every `tree-sitter.json`, and both `pyproject.toml` files, and a release bumps all of them and regenerates both parsers in the release commit. [docs/RELEASING.md](docs/RELEASING.md) has the full procedure. Publishing needs this repository setup:

- Three environments: `release`, `publish`, and `publish-raml` (only for the `tree-sitter-raml` PyPI publish).
- The `RELEASE_DEPLOY_KEY` secret in the `release` environment (not at repository level), with a matching write deploy key that is a bypass actor on the `main` and `dev` rulesets and the `v*` tag ruleset. The `Gala release` workflow runs in that environment and passes the key only to the step that runs gala.
- A trusted publisher on crates.io for `tree-sitter-dataweave` and for `tree-sitter-raml`, and on npm for the `tree-sitter-dataweave` and `tree-sitter-raml` packages, each naming this repository, the workflow file `release.yml`, and the environment `publish`. The `Release` workflow exchanges the job's OIDC token for short-lived publish credentials, so the current workflow reads no `CARGO_REGISTRY_TOKEN` or `NPM_TOKEN` secret. GitHub Packages uses the workflow's own token.
- A trusted publisher on PyPI for each of the `tree-sitter-dataweave` and `tree-sitter-raml` projects, naming the same repository and workflow file, with the environment `publish` for dataweave and `publish-raml` for raml, because PyPI refuses two pending publishers with identical settings (a pending publisher creates the project on its first release), and the repository variable `PUBLISH_PYPI` set to `true`. Set the variable only after both publishers exist.
- Keep the `CARGO_REGISTRY_TOKEN` and `NPM_TOKEN` repository secrets while a tag cut before this layout (v1.0.2 and earlier) may still need a re-run: the `release.yml` stored in each of those tags reads both. Delete them once no such tag can need one.

## Documentation

| Document | Covers |
| --- | --- |
| [ARCHITECTURE.md](ARCHITECTURE.md) | Components, build and release automation, and where things live |
| [docs/RELEASING.md](docs/RELEASING.md) | How a release is cut and published |
| [SECURITY.md](SECURITY.md) | Reporting a vulnerability |
