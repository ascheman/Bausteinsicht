package model

import (
	"fmt"
	"strings"
)

// MarshalElementJSON builds a formatted JSON object for an element at the given
// nesting depth (2 for a top-level "model.X" entry, 4 for "model.X.children.Y",
// each level adding 2 spaces). Only the fields a model element can carry are
// emitted and empty optional fields are omitted, so no spurious "config": {} or
// null values are introduced. Used both by the `add element` command and by
// comment-preserving reverse sync when a new element is imported from draw.io.
func MarshalElementJSON(elem Element, depth int) string {
	fieldIndent := strings.Repeat(" ", (depth+1)*2)
	closeIndent := strings.Repeat(" ", depth*2)

	parts := []string{fmt.Sprintf(`"kind": %q`, elem.Kind)}
	parts = append(parts, fmt.Sprintf(`"title": %q`, elem.Title))
	if elem.Technology != "" {
		parts = append(parts, fmt.Sprintf(`"technology": %q`, elem.Technology))
	}
	if elem.Description != "" {
		parts = append(parts, fmt.Sprintf(`"description": %q`, elem.Description))
	}

	result := "{\n"
	for i, p := range parts {
		result += fieldIndent + p
		if i < len(parts)-1 {
			result += ","
		}
		result += "\n"
	}
	result += closeIndent + "}"
	return result
}
