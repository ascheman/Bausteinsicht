package sync

import (
	"fmt"
	"strings"

	"github.com/docToolchain/Bausteinsicht/internal/model"
)

// ReversePatchOps converts the reverse (draw.io → model) changes in cs into
// PatchOps that can be applied to the JSONC file directly. Returns the ops
// and true if all changes are patchable (only element field modifications).
// Returns nil, false if any structural change (add/delete) or relationship
// change is present — the caller should fall back to full Save.
func ReversePatchOps(cs *ChangeSet) ([]model.PatchOp, bool) {
	// Any relationship change or structural element change means we can't patch.
	if len(cs.DrawioRelationshipChanges) > 0 {
		return nil, false
	}

	var ops []model.PatchOp
	for _, ch := range cs.DrawioElementChanges {
		if ch.Type != Modified || ch.Field == "" {
			return nil, false
		}
		path := elementFieldPath(ch.ID, ch.Field)
		ops = append(ops, model.PatchOp{
			Path:  path,
			Value: `"` + jsonEscapeString(ch.NewValue) + `"`,
		})
	}
	return ops, true
}

// elementFieldPath converts a dot-separated element ID and field name into
// a JSON path. E.g., ("webshop.api", "technology") →
// ["model", "webshop", "children", "api", "technology"]
func elementFieldPath(id, field string) []string {
	parts := strings.Split(id, ".")
	path := []string{"model"}
	for i, part := range parts {
		path = append(path, part)
		if i < len(parts)-1 {
			path = append(path, "children")
		}
	}
	path = append(path, field)
	return path
}

// jsonEscapeString escapes special characters for JSON string values.
func jsonEscapeString(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// ReverseSurgicallyPatchable reports whether every reverse (draw.io → model)
// change in cs can be written to the JSONC file with comment-preserving in-place
// edits: element field modifications and element additions only — no deletions
// and no relationship changes, which still require a full Save.
func ReverseSurgicallyPatchable(cs *ChangeSet) bool {
	if len(cs.DrawioRelationshipChanges) > 0 {
		return false
	}
	for _, ch := range cs.DrawioElementChanges {
		switch ch.Type {
		case Modified:
			if ch.Field == "" {
				return false
			}
		case Added:
			// Insertable as a new object entry.
		default:
			return false
		}
	}
	return true
}

// ApplyReverseSurgical writes the reverse element changes in cs to the raw JSONC
// data in place, preserving comments, key ordering and formatting. Modified
// fields are replaced; added elements are inserted as new object entries using
// the same comment-preserving path as the `add element` command — avoiding the
// whole-file rewrite that a full Save would cause. The caller must have checked
// ReverseSurgicallyPatchable(cs); m supplies the resolved values of added
// elements.
func ApplyReverseSurgical(cs *ChangeSet, m *model.BausteinsichtModel, data []byte) ([]byte, error) {
	flat, err := model.FlattenElements(m)
	if err != nil {
		return nil, err
	}
	for _, ch := range cs.DrawioElementChanges {
		switch ch.Type {
		case Modified:
			data, err = model.PatchValue(data, elementFieldPath(ch.ID, ch.Field),
				`"`+jsonEscapeString(ch.NewValue)+`"`)
		case Added:
			data, err = insertAddedElement(data, ch.ID, flat)
		default:
			return nil, fmt.Errorf("reverse change for %q is not surgically patchable", ch.ID)
		}
		if err != nil {
			return nil, err
		}
	}
	return data, nil
}

// insertAddedElement inserts the element with the given dot-path id (looked up
// in flat) as a new entry in the enclosing "model" object of data, preserving
// comments and key order. Top-level IDs go into "model"; nested IDs into the
// parent's "children" object.
func insertAddedElement(data []byte, id string, flat map[string]*model.Element) ([]byte, error) {
	elem, ok := flat[id]
	if !ok {
		return nil, fmt.Errorf("added element %q not found in model", id)
	}
	parts := strings.Split(id, ".")
	objectPath := []string{"model"}
	for i := 0; i < len(parts)-1; i++ {
		objectPath = append(objectPath, parts[i], "children")
	}
	leaf := parts[len(parts)-1]
	// "model" → leaf is depth 2; each nesting level adds 2 (element + "children").
	depth := 2 * len(parts)
	elemJSON := model.MarshalElementJSON(*elem, depth)
	return model.InsertObjectEntry(data, objectPath, leaf, elemJSON)
}
