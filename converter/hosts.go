package converter

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// applyClashHostMappings rewrites proxy server domains that are redirected by
// the top-level hosts section. Clash uses hosts for DNS resolution, but proxy
// providers do not reliably carry that section into the parent configuration.
func applyClashHostMappings(content []byte) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(content, &doc); err != nil {
		return nil, fmt.Errorf("parse clash yaml hosts: %w", err)
	}

	root := clashDocumentRoot(&doc)
	if root == nil {
		return content, nil
	}

	hostsNode := clashMappingValue(root, "hosts")
	proxiesNode := clashMappingValue(root, "proxies")
	if hostsNode == nil || hostsNode.Kind != yaml.MappingNode ||
		proxiesNode == nil || proxiesNode.Kind != yaml.SequenceNode {
		return content, nil
	}

	hostMappings := make(map[string]string, len(hostsNode.Content)/2)
	for index := 0; index+1 < len(hostsNode.Content); index += 2 {
		key := normalizeClashHost(hostsNode.Content[index].Value)
		target := clashHostTarget(hostsNode.Content[index+1])
		if key == "" || target == "" {
			continue
		}
		hostMappings[key] = target
	}
	if len(hostMappings) == 0 {
		return content, nil
	}

	changed := false
	for _, proxyNode := range proxiesNode.Content {
		if proxyNode.Kind != yaml.MappingNode {
			continue
		}
		serverNode := clashMappingValue(proxyNode, "server")
		if serverNode == nil || serverNode.Kind != yaml.ScalarNode {
			continue
		}

		target, ok := hostMappings[normalizeClashHost(serverNode.Value)]
		if !ok || target == serverNode.Value {
			continue
		}
		serverNode.Value = target
		changed = true
	}
	if !changed {
		return content, nil
	}

	rewritten, err := yaml.Marshal(&doc)
	if err != nil {
		return nil, fmt.Errorf("marshal clash yaml with hosts mapping: %w", err)
	}
	return []byte(DecodeYAMLUnicodeEscapes(string(rewritten))), nil
}

func clashDocumentRoot(node *yaml.Node) *yaml.Node {
	if node == nil {
		return nil
	}
	if node.Kind == yaml.DocumentNode {
		if len(node.Content) == 0 {
			return nil
		}
		return node.Content[0]
	}
	return node
}

func clashMappingValue(node *yaml.Node, key string) *yaml.Node {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for index := 0; index+1 < len(node.Content); index += 2 {
		if node.Content[index].Value == key {
			return node.Content[index+1]
		}
	}
	return nil
}

func clashHostTarget(node *yaml.Node) string {
	if node == nil {
		return ""
	}
	switch node.Kind {
	case yaml.ScalarNode:
		return strings.TrimSpace(node.Value)
	case yaml.SequenceNode:
		for _, child := range node.Content {
			if child.Kind != yaml.ScalarNode {
				continue
			}
			if target := strings.TrimSpace(child.Value); target != "" {
				return target
			}
		}
	}
	return ""
}

func normalizeClashHost(host string) string {
	return strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
}
