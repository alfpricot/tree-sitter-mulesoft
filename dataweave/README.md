# tree-sitter-dataweave

Tree-sitter grammar for MuleSoft DataWeave (`.dwl`).

## Features

- Full support for DataWeave headers and directives (`%dw`, `%output`, `%input`, `%var`, `%fun`, `%type`, `%ns`, `%import`).
- Object literals with dynamic keys `(key): value`, conditional pairs `(key: value) if (cond)`, and spread `{(...)}`.
- Field and range selectors (`.`, `..`, `..*`, `.*`, `.@`, `.^`, `.#`, `.&`, `.?`, `[0 to 2]`, `[?(...)]`).
- Operators (`++`, `--`, `~=`, `default`, `as`, `is`, `and`, `or`, `not`).
- Control expressions (`if/else`, `unless/else`, `match/case` with value, type, array (`[head ~ tail]`) and object patterns, `do`).
- Lambda literals `(x) -> expr`, anonymous parameters (`$`, `$$`), and infix calls.
- Structural types (`%type`, object types, union/intersection types), type annotations on `var`, type parameters on `fun` and `type` (`fun id<T>(x: T): T`), and applied generic types such as `Box<String>`.

## Installation

```bash
cargo add tree-sitter-dataweave
npm install tree-sitter-dataweave
go get github.com/alfpricot/tree-sitter-mulesoft@latest
```

The Go package is `github.com/alfpricot/tree-sitter-mulesoft/dataweave/bindings/go`. The Go bindings are available starting with v1.1.0. Install the Python package with `pip install tree-sitter-dataweave` (or `tree-sitter-dataweave[core]` to pull in the tree-sitter runtime). The [repository README](https://github.com/alfpricot/tree-sitter-mulesoft#readme) has the requirements and usage.

## License

MIT
