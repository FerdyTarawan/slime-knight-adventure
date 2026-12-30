package party

// Slime represents one member of the 4-slime squad.
type Slime struct {
	ID            string
	Name          string
	Job           JobID
	Row           Row
	Level         int
	XP            int
	MaxHP         int
	HP            int
	MaxMP         int
	MP            int
	ATK           int
	DEF           int
	MAG           int
	AGI           int
	Skills        []Skill
	Essence       *Essence
	IsProtagonist bool
}

// EffectiveMaxHP returns base MaxHP plus any equipped Essence bonus.
func (s *Slime) EffectiveMaxHP() int {
	if s.Essence == nil {
		return s.MaxHP
	}
	return s.MaxHP + s.Essence.BonusHP
}

// EffectiveATK returns base ATK plus any equipped Essence bonus.
func (s *Slime) EffectiveATK() int {
	if s.Essence == nil {
		return s.ATK
	}
	return s.ATK + s.Essence.BonusATK
}

// EffectiveDEF returns base DEF plus any equipped Essence bonus.
func (s *Slime) EffectiveDEF() int {
	if s.Essence == nil {
		return s.DEF
	}
	return s.DEF + s.Essence.BonusDEF
}

// EffectiveMAG returns base MAG plus any equipped Essence bonus.
func (s *Slime) EffectiveMAG() int {
	if s.Essence == nil {
		return s.MAG
	}
	return s.MAG + s.Essence.BonusMAG
}

// EffectiveAGI returns base AGI plus any equipped Essence bonus.
func (s *Slime) EffectiveAGI() int {
	if s.Essence == nil {
		return s.AGI
	}
	return s.AGI + s.Essence.BonusAGI
}

// AffinityFor resolves how this slime reacts to an incoming element after Essence shifts.
func (s *Slime) AffinityFor(elem Element) Affinity {
	if s.Essence != nil {
		if aff, ok := s.Essence.Affinities[elem]; ok {
			return aff
		}
	}
	return AffinityNeutral
}

// IsAlive reports whether the slime has HP above 0.
func (s *Slime) IsAlive() bool {
	return s.HP > 0
}

// XPToNext returns the XP required to reach the next level.
func (s *Slime) XPToNext() int {
	return s.Level * 30
}

// GainXP awards XP and returns true if the slime gained one or more levels.
func (s *Slime) GainXP(amount int) bool {
	if amount <= 0 || !s.IsAlive() {
		return false
	}
	s.XP += amount
	leveled := false
	for s.XP >= s.XPToNext() {
		s.XP -= s.XPToNext()
		s.Level++
		leveled = true
		switch s.Job {
		case JobBulwark:
			s.MaxHP += 9
			s.MaxMP += 3
			s.ATK += 2
			s.DEF += 3
			s.MAG += 1
			s.AGI += 1
		case JobStriker:
			s.MaxHP += 6
			s.MaxMP += 4
			s.ATK += 3
			s.DEF += 1
			s.MAG += 1
			s.AGI += 3
		case JobWeaver:
			s.MaxHP += 5
			s.MaxMP += 6
			s.ATK += 1
			s.DEF += 1
			s.MAG += 3
			s.AGI += 2
		case JobMender:
			s.MaxHP += 6
			s.MaxMP += 6
			s.ATK += 1
			s.DEF += 2
			s.MAG += 2
			s.AGI += 2
		default:
			s.MaxHP += 6
			s.MaxMP += 4
			s.ATK += 2
			s.DEF += 2
			s.MAG += 2
			s.AGI += 2
		}
		s.HP = s.EffectiveMaxHP()
		s.MP = s.MaxMP
	}
	return leveled
}

// ClampHP keeps HP in [0, EffectiveMaxHP()].
func (s *Slime) ClampHP() {
	maxHP := s.EffectiveMaxHP()
	if s.HP > maxHP {
		s.HP = maxHP
	}
	if s.HP < 0 {
		s.HP = 0
	}
}

// Party holds the 4-slime squad, collected Essences, Override gauge, and scanned enemy affinities.
type Party struct {
	Members         []*Slime
	EssenceBag      []Essence
	OverrideGauge   int
	KnownWeaknesses map[string]map[Element]Affinity
}

// NewStarterParty builds the 4 starter slimes and stocks starter Essences in the bag.
func NewStarterParty(starterEssences []Essence) *Party {
	bag := make([]Essence, 0, len(starterEssences))
	for _, e := range starterEssences {
		bag = append(bag, e.Clone())
	}

	members := []*Slime{
		{
			ID:            "pip",
			Name:          "Pip",
			Job:           JobBulwark,
			Row:           RowFront,
			Level:         1,
			MaxHP:         62,
			HP:            62,
			MaxMP:         16,
			MP:            16,
			ATK:           13,
			DEF:           11,
			MAG:           7,
			AGI:           8,
			IsProtagonist: true,
			Skills: []Skill{
				{ID: "gel_bash", Name: "Gel Bash", MPCost: 4, Element: ElemPhysical, Power: 16, Target: TargetSingleEnemy},
				{ID: "bulwark_guard", Name: "Bulwark", MPCost: 3, Element: ElemPhysical, Power: 0, Target: TargetSelf, IsGuard: true},
				{ID: "flame_coat", Name: "Flame Coat", MPCost: 5, Element: ElemFire, Power: 15, Target: TargetSingleEnemy},
			},
		},
		{
			ID:    "zed",
			Name:  "Zed",
			Job:   JobStriker,
			Row:   RowFront,
			Level: 1,
			MaxHP: 48,
			HP:    48,
			MaxMP: 18,
			MP:    18,
			ATK:   15,
			DEF:   8,
			MAG:   8,
			AGI:   13,
			Skills: []Skill{
				{ID: "pseudopod_slash", Name: "Pod Slash", MPCost: 4, Element: ElemPhysical, Power: 17, Target: TargetSingleEnemy},
				{ID: "frost_fang", Name: "Frost Fang", MPCost: 5, Element: ElemIce, Power: 16, Target: TargetSingleEnemy},
				{ID: "volt_dart", Name: "Volt Dart", MPCost: 5, Element: ElemLightning, Power: 15, Target: TargetSingleEnemy, IsRange: true},
			},
		},
		{
			ID:    "lumi",
			Name:  "Lumi",
			Job:   JobWeaver,
			Row:   RowBack,
			Level: 1,
			MaxHP: 40,
			HP:    40,
			MaxMP: 28,
			MP:    28,
			ATK:   7,
			DEF:   6,
			MAG:   16,
			AGI:   10,
			Skills: []Skill{
				{ID: "ember_bolt", Name: "Ember Bolt", MPCost: 5, Element: ElemFire, Power: 19, Target: TargetSingleEnemy, IsMagic: true},
				{ID: "frost_shard", Name: "Frost Shard", MPCost: 5, Element: ElemIce, Power: 19, Target: TargetSingleEnemy, IsMagic: true},
				{ID: "spark_arc", Name: "Spark Arc", MPCost: 6, Element: ElemLightning, Power: 18, Target: TargetSingleEnemy, IsMagic: true},
			},
		},
		{
			ID:    "dew",
			Name:  "Dew",
			Job:   JobMender,
			Row:   RowBack,
			Level: 1,
			MaxHP: 46,
			HP:    46,
			MaxMP: 26,
			MP:    26,
			ATK:   8,
			DEF:   8,
			MAG:   14,
			AGI:   9,
			Skills: []Skill{
				{ID: "light_ray", Name: "Light Ray", MPCost: 5, Element: ElemLight, Power: 18, Target: TargetSingleEnemy, IsMagic: true},
				{ID: "dew_mend", Name: "Dew Mend", MPCost: 5, Element: ElemLight, Power: 28, Target: TargetSingleAlly, IsMagic: true, IsHeal: true},
				{ID: "mist_veil", Name: "Mist Veil", MPCost: 8, Element: ElemLight, Power: 18, Target: TargetAllAllies, IsMagic: true, IsHeal: true},
			},
		},
	}

	return &Party{
		Members:         members,
		EssenceBag:      bag,
		OverrideGauge:   35,
		KnownWeaknesses: make(map[string]map[Element]Affinity),
	}
}

// EquipEssence equips EssenceBag[bagIdx] onto Members[slimeIdx], returning any previously equipped Essence to the bag.
func (p *Party) EquipEssence(slimeIdx, bagIdx int) bool {
	if slimeIdx < 0 || slimeIdx >= len(p.Members) || bagIdx < 0 || bagIdx >= len(p.EssenceBag) {
		return false
	}
	slime := p.Members[slimeIdx]
	chosen := p.EssenceBag[bagIdx].Clone()
	p.EssenceBag = append(p.EssenceBag[:bagIdx], p.EssenceBag[bagIdx+1:]...)
	if slime.Essence != nil {
		p.EssenceBag = append(p.EssenceBag, slime.Essence.Clone())
	}
	slime.Essence = &chosen
	slime.ClampHP()
	return true
}

// UnequipEssence moves Members[slimeIdx]'s equipped Essence back into EssenceBag.
func (p *Party) UnequipEssence(slimeIdx int) {
	if slimeIdx < 0 || slimeIdx >= len(p.Members) {
		return
	}
	slime := p.Members[slimeIdx]
	if slime.Essence == nil {
		return
	}
	p.EssenceBag = append(p.EssenceBag, slime.Essence.Clone())
	slime.Essence = nil
	slime.ClampHP()
}

// AddEssence stores a newly dropped Essence in the party bag.
func (p *Party) AddEssence(e Essence) {
	p.EssenceBag = append(p.EssenceBag, e.Clone())
}

// SwapRow toggles the selected slime between Front and Back rows.
func (p *Party) SwapRow(slimeIdx int) {
	if slimeIdx < 0 || slimeIdx >= len(p.Members) {
		return
	}
	p.Members[slimeIdx].Row = p.Members[slimeIdx].Row.Opposite()
}

// AddOverride adjusts OverrideGauge clamped within [0, 100].
func (p *Party) AddOverride(delta int) {
	p.OverrideGauge += delta
	if p.OverrideGauge < 0 {
		p.OverrideGauge = 0
	}
	if p.OverrideGauge > 100 {
		p.OverrideGauge = 100
	}
}

// RecordEnemyAffinity remembers an enemy's affinity to an element so the battle HUD can reveal it.
func (p *Party) RecordEnemyAffinity(templateID string, elem Element, aff Affinity) {
	if p.KnownWeaknesses == nil {
		p.KnownWeaknesses = make(map[string]map[Element]Affinity)
	}
	if p.KnownWeaknesses[templateID] == nil {
		p.KnownWeaknesses[templateID] = make(map[Element]Affinity)
	}
	p.KnownWeaknesses[templateID][elem] = aff
}

// FullHeal restores all party members' HP and MP to maximum.
func (p *Party) FullHeal() {
	for _, s := range p.Members {
		s.HP = s.EffectiveMaxHP()
		s.MP = s.MaxMP
	}
}

// AliveCount returns how many slimes currently have HP > 0.
func (p *Party) AliveCount() int {
	n := 0
	for _, s := range p.Members {
		if s.IsAlive() {
			n++
		}
	}
	return n
}

// IsWiped reports whether all slimes have fallen.
func (p *Party) IsWiped() bool {
	return p.AliveCount() == 0
}
