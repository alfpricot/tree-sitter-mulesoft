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

The Go package is `github.com/alfpricot/tree-sitter-mulesoft/raml/bindings/go`. The Go bindings are available starting with the first release after v1.0.2. The Python package is not on PyPI yet; until then, run `pip install ./raml` from a checkout of the repository. The [repository README](https://github.com/alfpricot/tree-sitter-mulesoft#readme) has the requirements and usage.

## License

MIT
