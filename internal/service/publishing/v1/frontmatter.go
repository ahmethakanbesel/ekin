package publishing

import (
	"strings"

	"gopkg.in/yaml.v3"
)

// setField sets the frontmatter key (dotted for a nested one, "cover.src")
// in mapping m to the string value, adding what is missing and keeping
// the order of what is there.
func setField(m *yaml.Node, key, value string) {
	head, rest, nested := strings.Cut(key, ".")
	var child *yaml.Node
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == head {
			child = m.Content[i+1]
			if nested && child.Kind != yaml.MappingNode {
				child = &yaml.Node{Kind: yaml.MappingNode}
				m.Content[i+1] = child
			}
			if !nested {
				m.Content[i+1] = &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
				return
			}
			break
		}
	}
	if child == nil {
		k := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: head}
		if !nested {
			m.Content = append(m.Content, k, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value})
			return
		}
		child = &yaml.Node{Kind: yaml.MappingNode}
		m.Content = append(m.Content, k, child)
	}
	setField(child, rest, value)
}
