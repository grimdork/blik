package render

import (
	"strings"
	"testing"
)

func TestTreeFromXMLNested(t *testing.T) {
	xmlSrc := `<root><parent>before<child>inner</child>after</parent><empty/></root>`
	root, err := TreeFromXML(strings.NewReader(xmlSrc))
	if err != nil {
		t.Fatal(err)
	}
	if len(root.Children) != 1 {
		t.Fatalf("expected 1 root element, got %d", len(root.Children))
	}
	rootEl := root.Children[0]
	if len(rootEl.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(rootEl.Children))
	}
	parent := rootEl.Children[0]
	if parent.Children[0].Key != "child" || parent.Children[0].Value != "inner" {
		t.Errorf("unexpected child: %+v", parent.Children[0])
	}
	if parent.Value == "innerafter" || strings.Contains(parent.Value, "inner") {
		t.Errorf("parent text leaked child text: %q", parent.Value)
	}
	empty := rootEl.Children[1]
	if empty.Type != "null" {
		t.Errorf("empty element type = %q, want null", empty.Type)
	}
}

func TestTreeFromYAMLTypes(t *testing.T) {
	yamlSrc := "count: 42\n1: one\n"
	root, err := TreeFromYAML(strings.NewReader(yamlSrc))
	if err != nil {
		t.Fatal(err)
	}
	if root.Type != "object" || len(root.Children) != 2 {
		t.Fatalf("unexpected root: %+v", root)
	}
	foundCount := false
	for _, c := range root.Children {
		if c.Key == "count" {
			foundCount = true
			if c.Type != "number" || c.Value != "42" {
				t.Errorf("count = %+v, want number 42", c)
			}
		}
	}
	if !foundCount {
		t.Error("missing count key")
	}
}
