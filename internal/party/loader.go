package party

import (
	"encoding/json"
	"fmt"
	"io"
)

// LoadEssences parses assets/data/essences.json into ordered slices and an ID lookup map.
func LoadEssences(r io.Reader) ([]Essence, map[string]Essence, error) {
	var list []Essence
	if err := json.NewDecoder(r).Decode(&list); err != nil {
		return nil, nil, fmt.Errorf("decode essences json: %w", err)
	}
	byID := make(map[string]Essence, len(list))
	for i := range list {
		if list[i].ID == "" {
			return nil, nil, fmt.Errorf("essence at index %d missing id", i)
		}
		if list[i].ShortName == "" {
			list[i].ShortName = list[i].Name
		}
		byID[list[i].ID] = list[i].Clone()
	}
	return list, byID, nil
}
