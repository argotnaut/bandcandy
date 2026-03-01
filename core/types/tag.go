package types

import (
	"encoding/json"
	"fmt"
)

type Tag struct {
	Id         int
	Label      string
	Slug       string
	ParentSlug string
	Parent     *Tag
	Children   []*Tag
}

func (tag Tag) MarshalJSON() ([]byte, error) {
	type outputTag struct {
		Label    string
		Slug     string
		Parent   string
		Children []string
	}
	output := outputTag{
		Label: tag.Label,
		Slug:  tag.Slug,
	}
	if tag.Parent != nil {
		output.Parent = tag.Parent.Slug
	}
	if len(tag.Children) > 0 {
		for _, childTag := range tag.Children {
			output.Children = append(output.Children, childTag.Slug)
		}
	}
	outputBytes, err := json.Marshal(output)
	if err != nil {
		return nil, fmt.Errorf("error marshalling outputTag to bytes: %e", err)
	}
	return outputBytes, nil
}
