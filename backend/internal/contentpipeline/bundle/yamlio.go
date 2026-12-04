package bundle

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	canonicalKey = "id_key"
	bundleKey    = "stable_key"
)

type opts struct {
	zero bool
	deep bool
	raw  bool

	keep string
	pre  func(*yaml.Node)
}

func encode(v any, o opts) ([]byte, error) {
	var n yaml.Node
	if err := n.Encode(v); err != nil {
		return nil, fmt.Errorf("encode yaml: %w", err)
	}
	if o.pre != nil {
		o.pre(&n)
	}
	prune(&n, o, true)
	if !o.raw {
		rename(&n, canonicalKey, bundleKey)
	}
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&n); err != nil {
		return nil, fmt.Errorf("encode yaml: %w", err)
	}
	if err := enc.Close(); err != nil {
		return nil, fmt.Errorf("encode yaml: %w", err)
	}
	return buf.Bytes(), nil
}

func decode(raw []byte, v any, o opts) error {
	var n yaml.Node
	if err := yaml.Unmarshal(raw, &n); err != nil {
		return fmt.Errorf("decode yaml: %w", err)
	}
	if n.Kind == 0 {
		return nil
	}
	if !o.raw {
		rename(&n, bundleKey, canonicalKey)
	}
	var buf bytes.Buffer
	if err := yaml.NewEncoder(&buf).Encode(&n); err != nil {
		return fmt.Errorf("decode yaml: %w", err)
	}
	dec := yaml.NewDecoder(&buf)
	dec.KnownFields(true)
	if err := dec.Decode(v); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("decode yaml: %w", err)
	}
	return nil
}

func prune(n *yaml.Node, o opts, top bool) {
	switch n.Kind {
	case yaml.MappingNode:
		kept := n.Content[:0]
		for i := 0; i+1 < len(n.Content); i += 2 {
			k, val := n.Content[i], n.Content[i+1]
			if (top || o.deep) && k.Value != o.keep && droppable(val, o.zero) {
				continue
			}
			kept = append(kept, k, val)
		}
		n.Content = kept
		if o.deep {
			for i := 1; i < len(n.Content); i += 2 {
				prune(n.Content[i], o, false)
			}
		}
	case yaml.SequenceNode:
		if o.deep {
			for _, c := range n.Content {
				prune(c, o, false)
			}
		}
	}
}

func droppable(n *yaml.Node, zero bool) bool {
	switch n.Kind {
	case yaml.SequenceNode, yaml.MappingNode:
		return len(n.Content) == 0
	case yaml.ScalarNode:
		switch n.ShortTag() {
		case "!!null":
			return true
		case "!!str":
			return zero && n.Value == ""
		case "!!int", "!!float":
			return zero && strings.Trim(n.Value, "0.") == ""
		case "!!bool":
			return zero && n.Value == "false"
		}
	}
	return false
}

func rename(n *yaml.Node, from, to string) {
	if n.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(n.Content); i += 2 {
			if n.Content[i].Value == from {
				n.Content[i].Value = to
			}
		}
	}
	for _, c := range n.Content {
		rename(c, from, to)
	}
}

func dropKey(n *yaml.Node, key string) {
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			n.Content = append(n.Content[:i], n.Content[i+2:]...)
			return
		}
	}
}
