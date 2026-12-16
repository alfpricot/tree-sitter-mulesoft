package tree_sitter_dataweave_test

import (
	"os"
	"testing"

	tree_sitter_dataweave "github.com/alfpricot/tree-sitter-mulesoft/dataweave/bindings/go"
	tree_sitter "github.com/tree-sitter/go-tree-sitter"
)

// Parsing a whole fixture exercises the DataWeave parser through cgo.
func TestParsesAFixtureWithoutErrors(t *testing.T) {
	source, err := os.ReadFile("../../test/fixtures/msg-loan-payload.dwl")
	if err != nil {
		t.Fatal(err)
	}
	parser := tree_sitter.NewParser()
	defer parser.Close()
	if err := parser.SetLanguage(tree_sitter.NewLanguage(tree_sitter_dataweave.Language())); err != nil {
		t.Fatal(err)
	}
	tree := parser.Parse(source, nil)
	defer tree.Close()
	if tree.RootNode().Kind() != "document" {
		t.Errorf("root node is %q", tree.RootNode().Kind())
	}
	if tree.RootNode().HasError() {
		t.Error("the fixture parsed with errors")
	}
}
