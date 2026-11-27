package review

import (
	"bytes"
	"path"
	"strings"

	"gopkg.in/yaml.v3"

	"cestlavie/server/content"
)

func briefNoteCards(doc *yaml.Node, file string) ([]Card, error) {
	var brief content.Brief
	if err := doc.Decode(&brief); err != nil {
		return nil, err
	}
	bucket := strings.TrimSuffix(strings.TrimPrefix(file, "briefs/"), path.Ext(file))
	var cards []Card
	for _, fact := range brief.Facts {
		if note := fact.Note; note != nil {
			cards = append(cards, Card{
				Key: note.ID, Kind: "history_note", File: file, Status: note.Status,
				Sensitive: note.Sensitive, Brief: bucket, Bucket: bucket,
				Text: "text: " + note.Text + "\nSource: " + fact.Source + "\n",
				Body: map[string]any{
					"id": note.ID, "status": note.Status, "sensitive": note.Sensitive,
					"text": note.Text, "source": fact.Source,
				},
			})
		}
	}
	return cards, nil
}

func updateBriefStatuses(raw []byte, statuses map[string]string) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	var brief content.Brief
	if err := doc.Decode(&brief); err != nil {
		return nil, err
	}

	// Patch the local mapping. If the value is inherited, insert a local override.
	facts, err := localField(doc.Content[0], "facts", yaml.SequenceNode, brief.Facts)
	if err != nil {
		return nil, err
	}
	changes := map[*yaml.Node]string{}
	protected := map[*yaml.Node]bool{}
	for i, fact := range brief.Facts {
		if fact.Note == nil {
			continue
		}
		status, ok := statuses[fact.Note.ID]
		if !ok || status == fact.Note.Status {
			continue
		}
		factNode := facts.Content[i]
		if factNode.Kind != yaml.MappingNode {
			if err := factNode.Encode(fact); err != nil {
				return nil, err
			}
		}
		note, err := localField(factNode, "note", yaml.MappingNode, fact.Note)
		if err != nil {
			return nil, err
		}
		field, err := localField(note, "status", yaml.ScalarNode, fact.Note.Status)
		if err != nil {
			return nil, err
		}
		changes[field] = status
		for _, node := range []*yaml.Node{facts, factNode, note, field} {
			if node.Anchor != "" {
				protected[node] = true
			}
		}
	}
	if len(changes) == 0 {
		return raw, nil
	}
	if len(protected) > 0 {
		if err := detachAliases(&doc, protected); err != nil {
			return nil, err
		}
	}
	for field, status := range changes {
		field.SetString(status)
	}

	var out bytes.Buffer
	enc := yaml.NewEncoder(&out)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// localField materializes a local value when the mapping inherits it or refers to an alias.
func localField(mapping *yaml.Node, key string, kind yaml.Kind, value any) (*yaml.Node, error) {
	for i := 0; i < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			field := mapping.Content[i+1]
			if field.Kind == kind {
				return field, nil
			}
			return field, field.Encode(value)
		}
	}
	field := &yaml.Node{}
	if err := field.Encode(value); err != nil {
		return nil, err
	}
	mapping.Content = append(mapping.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, field)
	return field, nil
}

// detachAliases keeps other notes at their old values when the edited note defines an anchor.
func detachAliases(node *yaml.Node, protected map[*yaml.Node]bool) error {
	if node.Kind == yaml.AliasNode && protected[node.Alias] {
		var value any
		if err := node.Decode(&value); err != nil {
			return err
		}
		return node.Encode(value)
	}
	for _, child := range node.Content {
		if err := detachAliases(child, protected); err != nil {
			return err
		}
	}
	return nil
}
