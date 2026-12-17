# Releasing

How a release of `tree-sitter-dataweave` and `tree-sitter-raml` is cut and published. Both grammars always release together under one `vMAJOR.MINOR.PATCH` tag. The workspace root is private and is never published.

## What gets published

The `Release` workflow (`.github/workflows/release.yml`) publishes:

- both crates to crates.io;
- both npm packages (`tree-sitter-dataweave`, `tree-sitter-raml`) to npmjs;
- the same npm packages to GitHub Packages, scoped to the repository owner (currently `@alfpricot/tree-sitter-dataweave` and `@alfpricot/tree-sitter-raml`);
- both Python packages (`tree-sitter-dataweave`, `tree-sitter-raml`) to PyPI, while the repository variable `PUBLISH_PYPI` is `true`.

The Go bindings need no publish step: the `vX.Y.Z` tag is the version of the module `github.com/alfpricot/tree-sitter-mulesoft`.

The npm packages ship the generated C parsers and prebuilt Node-API addons for x64 Linux and x64 Windows. On a platform without a prebuilt addon, installation compiles one from source. The GitHub Release carries a WASM build of each grammar (`tree-sitter-dataweave.wasm`, `tree-sitter-raml.wasm`) for web-tree-sitter consumers, and each grammar's node-kind snapshot (`tree-sitter-dataweave-node-kinds.txt`, `tree-sitter-raml-node-kinds.txt`).

## Automated release path

1. Changes land on `dev` through pull requests, and `dev` is promoted to `main` by pull request.
2. Each push to `main` runs `Gala release` (`gala-release.yml`) in the `release` environment; a manual run from `main` does the same. gala (configured in `.gala.toml`) reads the Conventional Commits since the latest `v*` tag. When nothing is due it changes nothing. When a release is due, it:
   - writes the next version into both crates' `Cargo.toml`, the root and grammar `package.json` files, every `tree-sitter.json`, and both `pyproject.toml` files;
   - regenerates both parsers with `npm run build` (they embed the `tree-sitter.json` version) and writes `CHANGELOG.md`;
   - commits `chore(release): vX.Y.Z` and tags the commit;
   - pushes the branch and tag atomically over the `RELEASE_DEPLOY_KEY` deploy key, and fast-forwards `dev` to the release commit.
3. The release commit carries a skip-ci marker that can also suppress the tag-push trigger of `release.yml`, so `gala-release.yml` dispatches `Release` on the new tag itself. If both triggers fire, the second run finds every version already published and skips it.

Both grammar packages release together, so gala sees one app (`manager = "none"`) whose version comes from the tags and the listed version files, with `dataweave/Cargo.toml` standing in for the manifest. The root `Cargo.toml` is a virtual workspace with no version of its own. Every file that states the version is written in the release commit, so the tag carries exactly what `Release` publishes, and the regenerated parsers keep the Verify drift check passing on the release commit. Verify fails a pull request that lets any of those files drift: the shared `versions` action checks each grammar directory, and a short check compares the two grammars and the root files.

A release publishes both packages, and a published version number cannot be reused on crates.io or npm, so check the plan before promoting. `go run github.com/alfpricot/gala/cmd/gala@v1.1.0 plan` runs the gala version that `GALA_VERSION` pins in `gala-release.yml`, and it writes nothing.

## What the Release workflow does

The workflow starts on a pushed `v*` tag, or manually with an existing tag as input:

```bash
gh workflow run release.yml --ref <tag> -f tag=<tag>
```

Run it with the tag as the ref, as above. That runs the `release.yml` stored in the tag, and npm provenance is attached only when the run's ref and commit are the tag's; a run from another ref publishes to npmjs without provenance. A tag cut before the move to trusted publishing (v1.0.2 and earlier) carries a `release.yml` that reads the `CARGO_REGISTRY_TOKEN` and `NPM_TOKEN` secrets, so it can only be re-run while those secrets exist. The current workflow cannot publish such a tag from another ref: its crates inherit the workspace version, which the shared tag check does not read.

It then runs these stages in order:

1. **Verify before publishing.** From a checkout of `main`, the shared `release-resolve` action checks, once per grammar, that the tag is a stable `vMAJOR.MINOR.PATCH` tag on `main` whose `Cargo.toml` carries its version. Then, on the tagged commit, it:
   - checks with the shared `versions` action that each grammar's `package.json` and `tree-sitter.json` carry the same version (and `pyproject.toml`, where the tag has one);
   - regenerates both parsers and the node-kind snapshots and fails on any difference from the committed files;
   - runs the corpus tests, and parses every fixture and rejects `ERROR` or `MISSING` nodes;
   - runs formatting, lints, and tests for the Rust workspace;
   - runs the RAML scanner test under AddressSanitizer and UndefinedBehaviorSanitizer;
   - runs the Node.js binding tests, and checks both crates' and both npm packages' contents with the shared `package-check` action.
2. **Prebuild and WASM.** Builds the native Node-API addon for each grammar on Linux and Windows with prebuildify, and a WASM build of each grammar. For a tag with Python bindings it also builds each grammar's abi3 wheels on Linux and Windows and its source distribution.
3. **Publish.** Once verification and every prebuild leg pass, publishes each crate to crates.io and each npm package to npmjs and GitHub Packages. No registry publishes while a prebuild failed, and while `PUBLISH_PYPI` is `true` the crate and npm publishes are also skipped unless the Python build succeeded (or the tag has no Python bindings), so no registry gets a version the others lack. The PyPI publish uses trusted publishing too and skips files already live. crates.io and npmjs use trusted publishing from jobs in the `publish` environment. Before each npm publish, the shared `release-check-npm` action checks the package versions against the tag and decides whether provenance can be attached, and `prebuild-check` fails the job if the tarball lacks the Linux or Windows addon. The published versions are the ones committed at the tag, and the only change the workflow makes is the owner scope on the GitHub Packages name. Each publish first checks whether the version is already live and skips it, so a rerun after a partial failure only publishes what is missing.
4. **GitHub Release.** Creates the GitHub Release, with generated notes, after the crate and npm packages have succeeded (it does not wait for PyPI), and attaches the WASM builds (when they succeeded) and both node-kind snapshots.

## Repository setup

- Environments `release`, `publish`, and `publish-raml` (the last is only for the `tree-sitter-raml` PyPI publish); `publish` and `publish-raml` both limit deployments to `v*` tags.
- `RELEASE_DEPLOY_KEY` in the `release` environment, holding the private half of a write-access deploy key; the repository rulesets must let that key push `main` and `dev` and create `v*` tags.
- A trusted publisher on crates.io for each crate (`tree-sitter-dataweave`, `tree-sitter-raml`) and on npm for each package (`tree-sitter-dataweave`, `tree-sitter-raml`), naming this repository, the workflow file `release.yml`, and the environment `publish`. Renaming either means updating every trusted publisher.
- A trusted publisher on PyPI for each Python project, naming the same repository and workflow file, with the environment `publish` for `tree-sitter-dataweave` and `publish-raml` for `tree-sitter-raml` (PyPI refuses two pending publishers with identical settings), and the repository variable `PUBLISH_PYPI` set to `true`. Set the variable only after both publishers exist: a failed PyPI publish leaves that version on the other registries only until it is re-run.
- GitHub Packages uses the workflow's own `GITHUB_TOKEN`, both to publish the scoped npm copies and to install gala.
- The `CARGO_REGISTRY_TOKEN` and `NPM_TOKEN` repository secrets are read only by the `release.yml` of tags v1.0.2 and earlier. Keep them while one of those tags may need a re-run, then delete them.
