package combat

import (
	"encoding/json"
	"fmt"
	"io"
)

// LoadEnemies parses assets/data/enemies.json and builds the template lookup map.
func LoadEnemies(r io.Reader) (*EnemyDatabase, error) {
	var db EnemyDatabase
	if err := json.NewDecoder(r).Decode(&db); err != nil {
		return nil, fmt.Errorf("decode enemies json: %w", err)
	}
	db.ByID = make(map[string]EnemyTemplate, len(db.Enemies))
	for _, tmpl := range db.Enemies {
		if tmpl.ID == "" {
			return nil, fmt.Errorf("enemy template missing id")
		}
		db.ByID[tmpl.ID] = tmpl
	}
	for _, enc := range db.Encounters {
		for _, eid := range enc.Enemies {
			if _, ok := db.ByID[eid]; !ok {
				return nil, fmt.Errorf("encounter %q references unknown enemy %q", enc.ID, eid)
			}
		}
	}
	return &db, nil
}

// LoadOverrides parses assets/data/overrides.json.
func LoadOverrides(r io.Reader) ([]SystemOverride, error) {
	var list []SystemOverride
	if err := json.NewDecoder(r).Decode(&list); err != nil {
		return nil, fmt.Errorf("decode overrides json: %w", err)
	}
	return list, nil
}
