// Package tree_sitter_dataweave provides the DataWeave grammar for tree-sitter.
package tree_sitter_dataweave

// #cgo CFLAGS: -std=c11 -fPIC
// #include "../../src/parser.c"
import "C"

import "unsafe"

// Language returns the tree-sitter language for this grammar.
func Language() unsafe.Pointer {
	return unsafe.Pointer(C.tree_sitter_dataweave())
}
