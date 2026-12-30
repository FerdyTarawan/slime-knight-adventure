package combat

import "slime-knight-adv/internal/party"

// OverrideCategory groups System Override ultimates for menu browsing and expansion.
type OverrideCategory string

const (
	OverrideOffensive OverrideCategory = "offensive"
	OverrideDefensive OverrideCategory = "defensive"
	OverrideUtility   OverrideCategory = "utility"
)

// SystemOverride describes an instant-priority ultimate loaded from assets/data/overrides.json.
type SystemOverride struct {
	ID             string            `json:"id"`
	Name           string            `json:"name"`
	Category       OverrideCategory  `json:"category"`
	Description    string            `json:"description"`
	Target         party.SkillTarget `json:"target"`
	Element        party.Element     `json:"element"`
	Power          int               `json:"power"`
	IgnoresResist  bool              `json:"ignoresResist"`
	ShieldAmount   int               `json:"shieldAmount"`
	GuaranteedFlee bool              `json:"guaranteedFlee"`
}

// EnemyTemplate defines a reusable enemy archetype loaded from JSON.
type EnemyTemplate struct {
	ID            string                         `json:"id"`
	Name          string                         `json:"name"`
	Sprite        string                         `json:"sprite"`
	IsFOE         bool                           `json:"isFOE"`
	MaxHP         int                            `json:"maxHP"`
	ATK           int                            `json:"atk"`
	DEF           int                            `json:"def"`
	AGI           int                            `json:"agi"`
	XP            int                            `json:"xp"`
	DropEssence   string                         `json:"dropEssence"`
	DropChance    float64                        `json:"dropChance"`
	AttackElement party.Element                  `json:"attackElement"`
	Affinities    map[party.Element]party.Affinity `json:"affinities"`
}

// EncounterGroup defines a random battle enemy composition.
type EncounterGroup struct {
	ID      string   `json:"id"`
	Enemies []string `json:"enemies"`
}

// EnemyDatabase holds loaded enemy templates and encounter pools.
type EnemyDatabase struct {
	Enemies    []EnemyTemplate  `json:"enemies"`
	Encounters []EncounterGroup `json:"encounters"`
	ByID       map[string]EnemyTemplate
}

// Enemy is a live battle instance spawned from an EnemyTemplate.
type Enemy struct {
	Template EnemyTemplate
	Name     string
	HP       int
	MaxHP    int
	Broken   bool
}

// IsAlive reports whether the enemy still has HP above 0.
func (e *Enemy) IsAlive() bool {
	return e.HP > 0
}

// AffinityFor resolves how this enemy reacts to an incoming element.
func (e *Enemy) AffinityFor(elem party.Element) party.Affinity {
	if e.Template.Affinities != nil {
		if aff, ok := e.Template.Affinities[elem]; ok {
			return aff
		}
	}
	return party.AffinityNeutral
}

// Phase identifies the current state of the combat state machine.
type Phase int

const (
	PhaseSelecting Phase = iota
	PhaseResolving
	PhaseBonusAction
	PhaseVictory
	PhaseDefeat
	PhaseFled
)

// ActionKind identifies the player's chosen command for a slime.
type ActionKind int

const (
	ActAttack ActionKind = iota
	ActSkill
	ActGuard
	ActSwapRow
	ActFlee
	ActOverride
)

// PlannedAction represents a single command selected for a slime (or override).
type PlannedAction struct {
	Kind           ActionKind
	SkillIdx       int
	OverrideIdx    int
	TargetEnemyIdx int
	TargetAllyIdx  int
}

// ActionLogEntry communicates a resolved combat step and optional SFX cue to the UI.
type ActionLogEntry struct {
	Message        string
	SFXCue         string
	TargetEnemyIdx int
	TargetAllyIdx  int
}
