package party

// Element identifies damage and affinity categories.
type Element string

const (
	ElemPhysical  Element = "physical"
	ElemFire      Element = "fire"
	ElemIce       Element = "ice"
	ElemLightning Element = "lightning"
	ElemLight     Element = "light"
	ElemChaos     Element = "chaos"
)

// Short returns a compact 2-letter HUD badge label for the element.
func (e Element) Short() string {
	switch e {
	case ElemPhysical:
		return "Ph"
	case ElemFire:
		return "Fi"
	case ElemIce:
		return "Ic"
	case ElemLightning:
		return "Ln"
	case ElemLight:
		return "Lt"
	case ElemChaos:
		return "Ch"
	default:
		return "??"
	}
}

// Affinity describes how a unit reacts to an incoming element.
type Affinity string

const (
	AffinityNeutral Affinity = "neutral"
	AffinityWeak    Affinity = "weak"
	AffinityResist  Affinity = "resist"
	AffinityNull    Affinity = "null"
	AffinityAbsorb  Affinity = "absorb"
)

// Row controls Etrian Odyssey-style melee damage scaling and targeting preference.
type Row string

const (
	RowFront Row = "front"
	RowBack  Row = "back"
)

// Short returns "F" or "B" for compact HUD rows.
func (r Row) Short() string {
	if r == RowBack {
		return "B"
	}
	return "F"
}

// Opposite returns the other formation row.
func (r Row) Opposite() Row {
	if r == RowBack {
		return RowFront
	}
	return RowBack
}

// JobID identifies a starter slime archetype.
type JobID string

const (
	JobBulwark JobID = "bulwark"
	JobStriker JobID = "striker"
	JobWeaver  JobID = "weaver"
	JobMender  JobID = "mender"
)

// SkillTarget describes valid recipients for a skill.
type SkillTarget string

const (
	TargetSingleEnemy SkillTarget = "single_enemy"
	TargetAllEnemies  SkillTarget = "all_enemies"
	TargetSingleAlly  SkillTarget = "single_ally"
	TargetAllAllies   SkillTarget = "all_allies"
	TargetSelf        SkillTarget = "self"
)

// Skill represents an active ability usable by a slime in combat.
type Skill struct {
	ID      string
	Name    string
	MPCost  int
	Element Element
	Power   int
	Target  SkillTarget
	IsMagic bool
	IsRange bool
	IsHeal  bool
	IsGuard bool
}

// Essence is an equippable Slime Core core fragment that shifts affinities and stats.
type Essence struct {
	ID          string               `json:"id"`
	Name        string               `json:"name"`
	ShortName   string               `json:"shortName"`
	Description string               `json:"description"`
	Starter     bool                 `json:"starter"`
	BonusHP     int                  `json:"bonusHP"`
	BonusATK    int                  `json:"bonusATK"`
	BonusDEF    int                  `json:"bonusDEF"`
	BonusMAG    int                  `json:"bonusMAG"`
	BonusAGI    int                  `json:"bonusAGI"`
	Affinities  map[Element]Affinity `json:"affinities"`
}

// Clone returns a copy with a cloned Affinities map so instances never alias.
func (e Essence) Clone() Essence {
	out := e
	if e.Affinities != nil {
		out.Affinities = make(map[Element]Affinity, len(e.Affinities))
		for k, v := range e.Affinities {
			out.Affinities[k] = v
		}
	}
	return out
}
