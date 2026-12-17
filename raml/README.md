# tree-sitter-raml

Tree-sitter grammar for RESTful API Modeling Language (RAML, `.raml`).

## Scope

This is a YAML 1.2 grammar for files in RAML's YAML syntax. It has no RAML-specific rules, so RAML constructs parse as ordinary YAML:

- The `#%RAML 1.0` header is a comment.
- Resource paths (`/resource/{id}`), HTTP methods, `types`, `traits`, `resourceTypes`, and `securitySchemes` are block mappings.
- `!include` is a generic tag.

Tools that need RAML meaning, such as recognizing a resource or a method, interpret the mapping keys on top of the syntax tree.

## Installation

```bash
cargo add tree-sitter-raml
npm install tree-sitter-raml
go get github.com/alfpricot/tree-sitter-mulesoft@latest
```

The Go package is `github.com/alfpricot/tree-sitter-mulesoft/raml/bindings/go`. The Go bindings are available starting with v1.1.0. Install the Python package with `pip install tree-sitter-raml` (or `tree-sitter-raml[core]` to pull in the tree-sitter runtime). The [repository README](https://github.com/alfpricot/tree-sitter-mulesoft#readme) has the requirements and usage.

## License

MIT
