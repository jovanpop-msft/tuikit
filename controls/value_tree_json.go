package controls

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
)

// JSONValue decodes value as a ShowValueTree root: objects hold their members
// and arrays their elements, each level decoded from the raw text only when
// expanded. A scalar row is its raw JSON (`name: "Ana"`); a container row is
// `{…}` / `[…]`, or `{}` / `[]` when empty. Members keep document order,
// duplicate keys included. Copy takes a node's raw JSON.
func JSONValue(value []byte) (ValueNode, error) {
	doc := strings.TrimSpace(string(value))
	if !json.Valid([]byte(doc)) {
		return ValueNode{}, errors.New("not valid JSON")
	}
	return jsonNode("", doc), nil
}

// raw is a substring of the one document string, so a deep chain costs its
// size once, not once per expanded ancestor.
func jsonNode(name, raw string) ValueNode {
	n := ValueNode{Label: raw, Text: raw}
	sep := ": "
	if open, end := raw[0], raw[len(raw)-1]; open == '{' || open == '[' {
		sep, n.Label = " ", string(open)+string(end)
		if strings.TrimSpace(raw[1:len(raw)-1]) != "" {
			n.Label = string(open) + "…" + string(end)
			n.Children = func() []ValueNode { return jsonChildren(raw) }
		}
	}
	if name != "" {
		n.Label = name + sep + n.Label
	}
	return n
}

// jsonChildren decodes one level of raw. The document was validated as a
// whole, so a decode error cannot happen; one would end the children there.
func jsonChildren(raw string) []ValueNode {
	dec := json.NewDecoder(strings.NewReader(raw))
	_, _ = dec.Token() // the opening delimiter
	var kids []ValueNode
	for i := 0; dec.More(); i++ {
		name := "[" + strconv.Itoa(i) + "]"
		if raw[0] == '{' {
			key, err := dec.Token()
			if err != nil {
				break
			}
			name, _ = key.(string)
			if name == "" {
				name = `""` // a bare row would read as an unnamed root
			}
		}
		var v json.RawMessage
		if dec.Decode(&v) != nil {
			break
		}
		end := int(dec.InputOffset())
		kids = append(kids, jsonNode(name, raw[end-len(v):end]))
	}
	return kids
}
