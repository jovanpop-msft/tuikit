package controls

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"strings"
)

// XMLValue decodes value, an XML document or a fragment of several top-level
// nodes (as FOR XML returns), as a ShowValueTree root: a fragment's root
// `<…>` holds its top-level nodes, a single top-level node is the root itself. An
// element's children are its attributes (`@id: 7`), then its elements, text
// (`#text: …`), comments (`#comment: …`) and processing instructions
// (`?target: …`) in document order. A row is `name <…>`, `name <>` when
// empty, or `name: text` when it holds only text. Copy takes an element's
// markup, any other node's value.
func XMLValue(value []byte) (ValueNode, error) {
	value = bytes.TrimSpace(value)
	// Each element's markup is a substring of this one copy: copying it per
	// element repeats a nested element's bytes once per ancestor (~760 MB for a
	// 100 KB chain of 14,000 nested elements).
	doc := string(value)
	dec := xml.NewDecoder(strings.NewReader(doc))
	// value is already text: an encoding its declaration names is not applied.
	dec.CharsetReader = func(_ string, r io.Reader) (io.Reader, error) { return r, nil }
	type open struct {
		name  string
		start int64
		kids  []ValueNode
	}
	stack := []*open{{}}
	for {
		start := dec.InputOffset()
		// RawToken keeps prefixes as written; start and end tags are matched here.
		tok, err := dec.RawToken()
		if err == io.EOF {
			break
		}
		if err != nil {
			return ValueNode{}, err
		}
		top := stack[len(stack)-1]
		switch t := tok.(type) {
		case xml.StartElement:
			e := &open{name: xmlName(t.Name), start: start}
			for _, a := range t.Attr {
				e.kids = append(e.kids, ValueNode{Label: "@" + xmlName(a.Name) + ": " + a.Value, Text: a.Value})
			}
			stack = append(stack, e)
		case xml.EndElement:
			if len(stack) == 1 || xmlName(t.Name) != top.name {
				return ValueNode{}, errors.New("mismatched end tag </" + xmlName(t.Name) + ">")
			}
			stack = stack[:len(stack)-1]
			parent := stack[len(stack)-1]
			parent.kids = append(parent.kids, xmlElement(top.name, doc[top.start:dec.InputOffset()], top.kids))
		case xml.CharData:
			if s := strings.TrimSpace(string(t)); s != "" {
				top.kids = append(top.kids, ValueNode{Label: "#text: " + s, Text: s})
			}
		case xml.Comment:
			s := strings.TrimSpace(string(t))
			top.kids = append(top.kids, ValueNode{Label: "#comment: " + s, Text: s})
		case xml.ProcInst:
			if t.Target != "xml" {
				s := strings.TrimSpace(string(t.Inst))
				top.kids = append(top.kids, ValueNode{Label: "?" + t.Target + ": " + s, Text: s})
			}
		}
	}
	if len(stack) > 1 {
		return ValueNode{}, errors.New("unclosed element <" + stack[len(stack)-1].name + ">")
	}
	nodes := stack[0].kids
	switch len(nodes) {
	case 0:
		return ValueNode{}, errors.New("not XML")
	case 1:
		return nodes[0], nil
	}
	return ValueNode{Label: "<…>", Text: doc, Children: func() []ValueNode { return nodes }}, nil
}

func xmlElement(name, markup string, kids []ValueNode) ValueNode {
	n := ValueNode{Label: name + " <>", Text: markup}
	switch {
	case len(kids) == 1 && strings.HasPrefix(kids[0].Label, "#text: "):
		n.Label = name + ": " + kids[0].Text
	case len(kids) > 0:
		n.Label = name + " <…>"
		n.Children = func() []ValueNode { return kids }
	}
	return n
}

func xmlName(n xml.Name) string {
	if n.Space == "" {
		return n.Local
	}
	return n.Space + ":" + n.Local
}
