# Security policy

## Reporting a vulnerability

Do not open a public issue. Report it privately through [GitHub's private vulnerability reporting](https://github.com/alfpricot/tree-sitter-mulesoft/security/advisories/new), and include what you found, how to reproduce it, and the impact you expect.

## Scope

This policy covers the packages this repository publishes:

- the `tree-sitter-dataweave` and `tree-sitter-raml` crates on crates.io;
- the `tree-sitter-dataweave` and `tree-sitter-raml` packages on npm, including their prebuilt native addons;
- the `tree-sitter-dataweave` and `tree-sitter-raml` packages on PyPI, including their wheels;
- the Go module `github.com/alfpricot/tree-sitter-mulesoft`;
- the `@alfpricot/tree-sitter-dataweave` and `@alfpricot/tree-sitter-raml` copies on GitHub Packages.

That includes the generated C parsers, the RAML external scanner, and the Rust, Node.js, Python, and Go bindings. Memory-safety bugs, hangs, and runaway memory use on untrusted input are in scope. The tree-sitter runtime and the tools that embed these grammars are not.

## Supported versions

Only the latest release receives fixes. A fix ships as a new release cut from `main`.

## Practices

- No credentials in the repository: pull request checks scan the working tree and the Git history for secrets with Gitleaks, which redacts any finding from the log.
- No stored registry tokens: crates.io, npm, and PyPI are published through trusted publishing, which exchanges the release job's OIDC token for short-lived credentials, from jobs in the `publish` environment (the `tree-sitter-raml` PyPI publish uses `publish-raml`). npm packages carry provenance when the release runs on the tag.
- The release deploy key lives only in the `release` environment. The release job checks out without persisting a credential and hands the key to the one step that runs gala, which uses it for the release pushes only.
- Parser files are generated from `grammar.js` and checked in CI, so a committed parser always matches its grammar source.
- CI runs the RAML scanner's test under AddressSanitizer and UndefinedBehaviorSanitizer.
- Dependabot proposes dependency updates (`.github/dependabot.yml`).
