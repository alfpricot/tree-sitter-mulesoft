# tree-sitter-mulesoft

[![Verify](https://github.com/alfpricot/tree-sitter-mulesoft/actions/workflows/verify.yml/badge.svg?branch=dev)](https://github.com/alfpricot/tree-sitter-mulesoft/actions/workflows/verify.yml)
[![crates.io: tree-sitter-dataweave](https://img.shields.io/crates/v/tree-sitter-dataweave?label=tree-sitter-dataweave)](https://crates.io/crates/tree-sitter-dataweave)
[![crates.io: tree-sitter-raml](https://img.shields.io/crates/v/tree-sitter-raml?label=tree-sitter-raml)](https://crates.io/crates/tree-sitter-raml)
[![npm: tree-sitter-dataweave](https://img.shields.io/npm/v/tree-sitter-dataweave?label=tree-sitter-dataweave)](https://www.npmjs.com/package/tree-sitter-dataweave)
[![npm: tree-sitter-raml](https://img.shields.io/npm/v/tree-sitter-raml?label=tree-sitter-raml)](https://www.npmjs.com/package/tree-sitter-raml)

Two [tree-sitter](https://tree-sitter.github.io/tree-sitter/) grammars for MuleSoft file formats, kept in one repository and released together: DataWeave (`.dwl`), the transformation and mapping language, and RAML (`.raml`), the RESTful API Modeling Language. Each grammar ships as a Rust crate, a Node.js package, and a Python package with the generated C parser, plus Go bindings, so an editor, linter, or code-analysis tool can parse these files without MuleSoft's own tooling.

| Grammar | Directory | C symbol | npm and Python package | Rust crate |
| --- | --- | --- | --- | --- |
| DataWeave | [`dataweave/`](dataweave/) | `tree_sitter_dataweave` | `tree-sitter-dataweave` | `tree-sitter-dataweave` |
| RAML | [`raml/`](raml/) | `tree_sitter_raml` | `tree-sitter-raml` | `tree-sitter-raml` |

## Installation

Rust:

```bash
cargo add tree-sitter tree-sitter-dataweave tree-sitter-raml
```

Node.js:

```bash
npm install tree-sitter tree-sitter-dataweave tree-sitter-raml
```

Go, available starting with the first release after v1.0.2:

```bash
go get github.com/alfpricot/tree-sitter-mulesoft@latest
```

Python. The packages are not on PyPI yet; until then, install from a checkout of this repository:

```bash
pip install './dataweave[core]' './raml[core]'
```

Each [GitHub Release](https://github.com/alfpricot/tree-sitter-mulesoft/releases) also carries a WASM build of each grammar (`tree-sitter-dataweave.wasm`, `tree-sitter-raml.wasm`) for `web-tree-sitter`, starting with the first release after v1.0.2.

### Requirements

- Rust 1.85 or later (the `rust-version` in each crate's `Cargo.toml`). The crates are tested against `tree-sitter` 0.26 and 0.27.
- Node.js 24 or later, with the `tree-sitter` package 0.25 (`^0.25.0`), which each npm package lists as an optional peer dependency.
- Python 3.11 or later, with the `tree-sitter` package 0.25 or later; the `core` extra of each Python package installs a release matching `tree-sitter~=0.25`. Wheels are built for x64 Linux and x64 Windows (abi3); elsewhere the install builds from the source distribution and needs a C compiler.
- Go 1.26 or later and cgo (a C compiler).
- The npm packages ship prebuilt Node-API addons for x64 Linux and x64 Windows. On another platform, installation compiles the addon from source with `node-gyp`, which needs a C and C++ toolchain.

## Usage

Rust:

```rust
use tree_sitter::Parser;

let mut parser = Parser::new();
parser
    .set_language(&tree_sitter_dataweave::LANGUAGE.into())
    .expect("Error loading DataWeave parser");
let tree = parser
    .parse("%dw 2.0\noutput application/json\n---\n{ key: 'value' }", None)
    .unwrap();
```

Node.js:

```javascript
import Parser from "tree-sitter";
import DataWeave from "tree-sitter-dataweave";

const parser = new Parser();
parser.setLanguage(DataWeave);
```

Python:

```python
import tree_sitter_dataweave
from tree_sitter import Language, Parser

parser = Parser(Language(tree_sitter_dataweave.language()))
tree = parser.parse(b"%dw 2.0\noutput application/json\n---\n{ key: 'value' }")
```

Go, importing `github.com/alfpricot/tree-sitter-mulesoft/dataweave/bindings/go`:

```go
parser := tree_sitter.NewParser()
defer parser.Close()
parser.SetLanguage(tree_sitter.NewLanguage(tree_sitter_dataweave.Language()))
```

The RAML grammar loads the same way from `tree-sitter-raml` and `tree_sitter_raml`. Each directory's own README lists the syntax that grammar covers.

## How to contribute

Branch from `dev`, regenerate and commit the parser files after any `grammar.js` change, and run the Rust, corpus, binding, and lint checks before opening a pull request against `dev`. [CONTRIBUTING.md](CONTRIBUTING.md) has the commands, [ARCHITECTURE.md](ARCHITECTURE.md) explains how the repository is laid out, and [docs/RELEASING.md](docs/RELEASING.md) covers how a release is published.

## License

MIT (see [LICENSE](LICENSE) and [NOTICE](NOTICE)).
