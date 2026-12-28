package terrakube

import (
	"bytes"
	"encoding/json"
	"maps"
	"strings"
)

type (
	includeTree map[string]includeTree
	resourceKey struct{ typ, id string }
)

func nodeKey(node map[string]any) resourceKey {
	typ, _ := node["type"].(string)
	id, _ := node["id"].(string)
	return resourceKey{typ, id}
}

// google/jsonapi follows every link to an included record, even a back-link
// from project to organization to project. Inline only the requested paths
// before decoding. Each step consumes one component of the include tree.
func inlineIncludes(body []byte, include string) ([]byte, error) {
	var doc map[string]any
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	if err := dec.Decode(&doc); err != nil {
		return nil, err
	}
	included, _ := doc["included"].([]any)
	if len(included) == 0 {
		return body, nil
	}
	index := make(map[resourceKey]map[string]any, len(included))
	for _, item := range included {
		node, _ := item.(map[string]any)
		index[nodeKey(node)] = node
	}
	tree := includeTree{}
	for path := range strings.SplitSeq(include, ",") {
		branch := tree
		for name := range strings.SplitSeq(path, ".") {
			name = strings.TrimSpace(name)
			if name == "" {
				continue
			}
			if branch[name] == nil {
				branch[name] = includeTree{}
			}
			branch = branch[name]
		}
	}
	doc["data"] = tree.expand(doc["data"], index, true)
	delete(doc, "included")
	return json.Marshal(doc)
}

func (tree includeTree) expand(data any, index map[resourceKey]map[string]any, primary bool) any {
	if items, ok := data.([]any); ok {
		result := make([]any, len(items))
		for i, item := range items {
			result[i] = tree.expand(item, index, primary)
		}
		return result
	}
	node, ok := data.(map[string]any)
	if !ok {
		return data
	}
	if !primary {
		full := index[nodeKey(node)]
		if full == nil {
			return data
		}
		node = full
	}
	result := maps.Clone(node)
	rels, _ := node["relationships"].(map[string]any)
	selected := make(map[string]any)
	for name, value := range rels {
		children, requested := tree[name]
		if !requested {
			if primary {
				selected[name] = value
			}
			continue
		}
		if rel, ok := value.(map[string]any); ok {
			link := maps.Clone(rel)
			link["data"] = children.expand(rel["data"], index, false)
			selected[name] = link
		}
	}
	result["relationships"] = selected
	return result
}
