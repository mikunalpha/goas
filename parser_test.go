package main

import (
	"go/ast"
	goparser "go/parser"
	"go/token"
	"testing"
)

func TestEmbeddedNamedStruct(t *testing.T) {
	file, err := goparser.ParseFile(token.NewFileSet(), "types.go", `package example
type C struct { ID int }
type B C
type Alias = B
type A struct { B }
type WithAlias struct { Alias }
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	specs := make(map[string]*ast.TypeSpec)
	for _, decl := range file.Decls {
		spec := decl.(*ast.GenDecl).Specs[0].(*ast.TypeSpec)
		specs[spec.Name.Name] = spec
	}
	p := &parser{
		TypeSpecs:     map[string]map[string]*ast.TypeSpec{"example": specs},
		KnownIDSchema: make(map[string]*SchemaObject),
	}
	p.OpenAPI.Components.Schemas = make(map[string]*SchemaObject)
	for _, name := range []string{"A", "WithAlias"} {
		schema, err := p.parseSchemaObject("example", "example", name)
		if err != nil {
			t.Fatal(err)
		}
		if schema.ID != "example."+name {
			t.Errorf("unexpected schema ID %q for %s", schema.ID, name)
		}
		field, ok := schema.Properties.Get("ID")
		if !ok || field.(*SchemaObject).Type != "integer" {
			t.Errorf("%s: expected promoted integer ID, got %v", name, field)
		}
	}
}
