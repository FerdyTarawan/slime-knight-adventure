package combat

import (
	"fmt"
	"math"
	"math/rand/v2"
	"sort"

	"slime-knight-adv/internal/party"
)

type turnSlot struct {
	isEnemy bool
	index   int
	agi     int
}

// Engine drives a pure-Go round-based battle with Weakness/Break + "1 More" bonus actions.
type Engine struct {
	rng         *rand.Rand
	Party       *party.Party
	Enemies     []*Enemy
	Overrides   []SystemOverride
	EssenceByID map[string]party.Essence
	IsFOEBattle bool
	FOEID       string

	Phase          Phase
	Round          int
	ActiveSlimeIdx int
	Planned        []PlannedAction
	TurnQueue      []turnSlot
	QueueIdx       int

	GuardFlags         []bool
	UsedBonusThisRound []bool
	ShieldHP           int

	LastLog         ActionLogEntry
	RewardXP        int
	LevelUps        []string
	DroppedEssences []party.Essence
}

// NewEngine initializes a battle encounter with injected deterministic RNG.
func NewEngine(
	rng *rand.Rand,
	p *party.Party,
	enemies []EnemyTemplate,
	overrides []SystemOverride,
	essenceByID map[string]party.Essence,
	isFOE bool,
	foeID string,
) *Engine {
	if rng == nil {
		rng = rand.New(rand.NewPCG(1, 2))
	}
	live := make([]*Enemy, len(enemies))
	nameCounts := make(map[string]int, len(enemies))
	for _, t := range enemies {
		nameCounts[t.Name]++
	}
	seen := make(map[string]int, len(enemies))
	for i, t := range enemies {
		name := t.Name
		if nameCounts[t.Name] > 1 {
			seen[t.Name]++
			name = fmt.Sprintf("%s %c", t.Name, 'A'+rune(seen[t.Name]-1))
		}
		live[i] = &Enemy{
			Template: t,
			Name:     name,
			HP:       t.MaxHP,
			MaxHP:    t.MaxHP,
		}
	}

	e := &Engine{
		rng:                rng,
		Party:              p,
		Enemies:            live,
		Overrides:          overrides,
		EssenceByID:        essenceByID,
		IsFOEBattle:        isFOE,
		FOEID:              foeID,
		Phase:              PhaseSelecting,
		Round:              1,
		Planned:            make([]PlannedAction, len(p.Members)),
		GuardFlags:         make([]bool, len(p.Members)),
		UsedBonusThisRound: make([]bool, len(p.Members)),
		LastLog: ActionLogEntry{
			Message:        "Hostiles detected. Select squad commands.",
			TargetEnemyIdx: -1,
			TargetAllyIdx:  -1,
		},
	}
	e.ActiveSlimeIdx = e.firstAliveSlimeFrom(0)
	return e
}

func (e *Engine) firstAliveSlimeFrom(start int) int {
	for i := start; i < len(e.Party.Members); i++ {
		if e.Party.Members[i].IsAlive() {
			return i
		}
	}
	return -1
}

// FirstAliveEnemy returns the index of the first living enemy, or -1 if all are defeated.
func (e *Engine) FirstAliveEnemy() int {
	for i, en := range e.Enemies {
		if en.IsAlive() {
			return i
		}
	}
	return -1
}

func (e *Engine) ensureAliveEnemyTarget(idx int) int {
	if idx >= 0 && idx < len(e.Enemies) && e.Enemies[idx].IsAlive() {
		return idx
	}
	return e.FirstAliveEnemy()
}

func (e *Engine) ensureAliveAllyTarget(idx int) int {
	if idx >= 0 && idx < len(e.Party.Members) && e.Party.Members[idx].IsAlive() {
		return idx
	}
	return e.firstAliveSlimeFrom(0)
}

// TriggerOverride immediately executes a System Override ultimate when OverrideGauge == 100.
func (e *Engine) TriggerOverride(overrideIdx int) (ActionLogEntry, error) {
	if e.Party.OverrideGauge < 100 {
		return ActionLogEntry{}, fmt.Errorf("override gauge not full (%d%%)", e.Party.OverrideGauge)
	}
	if overrideIdx < 0 || overrideIdx >= len(e.Overrides) {
		return ActionLogEntry{}, fmt.Errorf("invalid override index %d", overrideIdx)
	}

	ov := e.Overrides[overrideIdx]
	e.Party.OverrideGauge = 0

	var entry ActionLogEntry
	entry.SFXCue = "override"
	entry.TargetEnemyIdx = -1
	entry.TargetAllyIdx = -1

	switch {
	case ov.GuaranteedFlee:
		e.Phase = PhaseFled
		entry.Message = fmt.Sprintf("[OVERRIDE] %s! Squad warped safely out!", ov.Name)
		entry.SFXCue = "flee"
	case ov.ShieldAmount > 0:
		e.ShieldHP += ov.ShieldAmount
		entry.Message = fmt.Sprintf("[OVERRIDE] %s! +%d HP party barrier!", ov.Name, ov.ShieldAmount)
	case ov.Power > 0:
		total := 0
		hits := 0
		for _, en := range e.Enemies {
			if !en.IsAlive() {
				continue
			}
			dmg := ov.Power + e.rng.IntN(7)
			if en.Broken {
				dmg = int(math.Round(float64(dmg) * 1.25))
			}
			if !ov.IgnoresResist {
				aff := en.AffinityFor(ov.Element)
				if aff == party.AffinityWeak {
					dmg = int(math.Round(float64(dmg) * 1.5))
					en.Broken = true
				} else if aff == party.AffinityResist {
					dmg = int(math.Round(float64(dmg) * 0.5))
				}
			}
			en.HP -= dmg
			if en.HP < 0 {
				en.HP = 0
			}
			total += dmg
			hits++
		}
		entry.Message = fmt.Sprintf("[OVERRIDE] %s! %d dmg across %d foe(s)!", ov.Name, total, hits)
		e.checkBattleEnd()
	default:
		entry.Message = fmt.Sprintf("[OVERRIDE] %s activated.", ov.Name)
	}

	e.LastLog = entry
	return entry, nil
}

// SubmitAction records the current slime's action during PhaseSelecting and advances selection.
// When all living slimes have chosen, it builds the AGI-sorted TurnQueue and enters PhaseResolving.
func (e *Engine) SubmitAction(act PlannedAction) error {
	if e.Phase != PhaseSelecting {
		return fmt.Errorf("cannot submit action in phase %d", e.Phase)
	}
	if e.ActiveSlimeIdx < 0 || e.ActiveSlimeIdx >= len(e.Party.Members) {
		return fmt.Errorf("invalid active slime index %d", e.ActiveSlimeIdx)
	}
	e.Planned[e.ActiveSlimeIdx] = act

	next := e.firstAliveSlimeFrom(e.ActiveSlimeIdx + 1)
	if next != -1 {
		e.ActiveSlimeIdx = next
		return nil
	}

	e.buildTurnQueue()
	e.Phase = PhaseResolving
	return nil
}

// CancelSelection steps back one slime during PhaseSelecting if possible.
func (e *Engine) CancelSelection() bool {
	if e.Phase != PhaseSelecting {
		return false
	}
	for i := e.ActiveSlimeIdx - 1; i >= 0; i-- {
		if e.Party.Members[i].IsAlive() {
			e.ActiveSlimeIdx = i
			return true
		}
	}
	return false
}

// SubmitBonusAction executes the active slime's "1 More" follow-up action and resumes resolution.
func (e *Engine) SubmitBonusAction(act PlannedAction) (ActionLogEntry, error) {
	if e.Phase != PhaseBonusAction {
		return ActionLogEntry{}, fmt.Errorf("not in bonus action phase")
	}
	if act.Kind == ActOverride {
		entry, err := e.TriggerOverride(act.OverrideIdx)
		if err != nil {
			return ActionLogEntry{}, err
		}
		if e.Phase == PhaseBonusAction {
			e.Phase = PhaseResolving
		}
		return entry, nil
	}

	entry, _ := e.executeSlimeAction(e.ActiveSlimeIdx, act, true)
	e.LastLog = entry
	if !e.checkBattleEnd() {
		e.Phase = PhaseResolving
	}
	return entry, nil
}

func (e *Engine) buildTurnQueue() {
	e.TurnQueue = e.TurnQueue[:0]
	e.QueueIdx = 0
	for i := range e.GuardFlags {
		e.GuardFlags[i] = false
	}

	for i, s := range e.Party.Members {
		if !s.IsAlive() {
			continue
		}
		agi := s.EffectiveAGI()
		// Guard and SwapRow resolve slightly earlier so tanking feels responsive.
		if e.Planned[i].Kind == ActGuard || e.Planned[i].Kind == ActSwapRow {
			agi += 100
		}
		e.TurnQueue = append(e.TurnQueue, turnSlot{isEnemy: false, index: i, agi: agi})
	}
	for i, en := range e.Enemies {
		if !en.IsAlive() {
			continue
		}
		e.TurnQueue = append(e.TurnQueue, turnSlot{isEnemy: true, index: i, agi: en.Template.AGI})
	}

	sort.SliceStable(e.TurnQueue, func(i, j int) bool {
		if e.TurnQueue[i].agi != e.TurnQueue[j].agi {
			return e.TurnQueue[i].agi > e.TurnQueue[j].agi
		}
		return !e.TurnQueue[i].isEnemy && e.TurnQueue[j].isEnemy
	})
}

// StepResolution resolves one turn slot from TurnQueue.
// Returns done=true when the battle ended or the round finished.
func (e *Engine) StepResolution() (ActionLogEntry, bool) {
	if e.Phase != PhaseResolving {
		return e.LastLog, true
	}

	for e.QueueIdx < len(e.TurnQueue) {
		slot := e.TurnQueue[e.QueueIdx]
		e.QueueIdx++

		if !slot.isEnemy {
			slime := e.Party.Members[slot.index]
			if !slime.IsAlive() {
				continue
			}
			entry, triggerBonus := e.executeSlimeAction(slot.index, e.Planned[slot.index], false)
			e.LastLog = entry
			if e.checkBattleEnd() {
				return entry, true
			}
			if e.Phase == PhaseFled {
				return entry, true
			}
			if triggerBonus && e.FirstAliveEnemy() != -1 {
				e.UsedBonusThisRound[slot.index] = true
				e.ActiveSlimeIdx = slot.index
				e.Phase = PhaseBonusAction
				return entry, false
			}
			return entry, false
		}

		enemy := e.Enemies[slot.index]
		if !enemy.IsAlive() {
			continue
		}
		entry := e.executeEnemyAction(slot.index)
		e.LastLog = entry
		if e.checkBattleEnd() {
			return entry, true
		}
		return entry, false
	}

	// End of round: reset bonus flags and award modest survival Override charge.
	e.Round++
	e.Party.AddOverride(8)
	for i := range e.UsedBonusThisRound {
		e.UsedBonusThisRound[i] = false
	}
	e.ActiveSlimeIdx = e.firstAliveSlimeFrom(0)
	e.Phase = PhaseSelecting
	summary := ActionLogEntry{
		Message:        fmt.Sprintf("Round %d — Choose squad commands.", e.Round),
		TargetEnemyIdx: -1,
		TargetAllyIdx:  -1,
	}
	e.LastLog = summary
	return summary, true
}

func (e *Engine) executeSlimeAction(slimeIdx int, act PlannedAction, isBonus bool) (ActionLogEntry, bool) {
	slime := e.Party.Members[slimeIdx]
	entry := ActionLogEntry{TargetEnemyIdx: -1, TargetAllyIdx: -1}
	prefix := ""
	if isBonus {
		prefix = "[1 MORE] "
	}

	switch act.Kind {
	case ActGuard:
		e.GuardFlags[slimeIdx] = true
		entry.Message = fmt.Sprintf("%s%s braces for impact.", prefix, slime.Name)
		entry.SFXCue = "ui_select"
		return entry, false

	case ActSwapRow:
		e.Party.SwapRow(slimeIdx)
		entry.Message = fmt.Sprintf("%s%s shifts to %s row.", prefix, slime.Name, slime.Row)
		entry.SFXCue = "ui_move"
		return entry, false

	case ActFlee:
		if e.IsFOEBattle {
			entry.Message = fmt.Sprintf("%sCannot flee from FOE! Use Emergency Warp.", prefix)
			entry.SFXCue = "bump"
			return entry, false
		}
		if e.rng.IntN(100) < 65 {
			e.Phase = PhaseFled
			entry.Message = fmt.Sprintf("%s%s led a quick retreat!", prefix, slime.Name)
			entry.SFXCue = "flee"
			return entry, false
		}
		entry.Message = fmt.Sprintf("%sFailed to escape!", prefix)
		entry.SFXCue = "bump"
		return entry, false

	case ActSkill:
		if act.SkillIdx < 0 || act.SkillIdx >= len(slime.Skills) {
			return e.executeBasicAttack(slimeIdx, act.TargetEnemyIdx, prefix, isBonus)
		}
		sk := slime.Skills[act.SkillIdx]
		if slime.MP < sk.MPCost {
			entry.Message = fmt.Sprintf("%s%s lacks MP for %s!", prefix, slime.Name, sk.Name)
			entry.SFXCue = "bump"
			return entry, false
		}
		slime.MP -= sk.MPCost

		if sk.IsGuard {
			e.GuardFlags[slimeIdx] = true
			entry.Message = fmt.Sprintf("%s%s raises %s!", prefix, slime.Name, sk.Name)
			entry.SFXCue = "ui_select"
			return entry, false
		}

		if sk.IsHeal {
			if sk.Target == party.TargetAllAllies {
				healed := 0
				for _, m := range e.Party.Members {
					if !m.IsAlive() {
						continue
					}
					amt := sk.Power + slime.EffectiveMAG()/3
					m.HP += amt
					m.ClampHP()
					healed = amt
				}
				entry.Message = fmt.Sprintf("%s%s casts %s! Party +%d HP.", prefix, slime.Name, sk.Name, healed)
			} else {
				targetIdx := e.ensureAliveAllyTarget(act.TargetAllyIdx)
				if targetIdx == -1 {
					entry.Message = fmt.Sprintf("%sNo target to heal.", prefix)
					return entry, false
				}
				ally := e.Party.Members[targetIdx]
				amt := sk.Power + slime.EffectiveMAG()/2
				ally.HP += amt
				ally.ClampHP()
				entry.TargetAllyIdx = targetIdx
				entry.Message = fmt.Sprintf("%s%s casts %s on %s! +%d HP.", prefix, slime.Name, sk.Name, ally.Name, amt)
			}
			entry.SFXCue = "heal"
			return entry, false
		}

		return e.executeOffensiveSkill(slimeIdx, sk, act.TargetEnemyIdx, prefix, isBonus)

	default:
		return e.executeBasicAttack(slimeIdx, act.TargetEnemyIdx, prefix, isBonus)
	}
}

func (e *Engine) executeBasicAttack(slimeIdx, targetIdx int, prefix string, isBonus bool) (ActionLogEntry, bool) {
	sk := party.Skill{
		Name:    "Attack",
		Element: party.ElemPhysical,
		Power:   10,
		Target:  party.TargetSingleEnemy,
	}
	return e.executeOffensiveSkill(slimeIdx, sk, targetIdx, prefix, isBonus)
}

func (e *Engine) executeOffensiveSkill(slimeIdx int, sk party.Skill, targetIdx int, prefix string, isBonus bool) (ActionLogEntry, bool) {
	slime := e.Party.Members[slimeIdx]
	targetIdx = e.ensureAliveEnemyTarget(targetIdx)
	if targetIdx == -1 {
		return ActionLogEntry{Message: prefix + "No foes remain.", TargetEnemyIdx: -1, TargetAllyIdx: -1}, false
	}

	enemy := e.Enemies[targetIdx]
	aff := enemy.AffinityFor(sk.Element)
	e.Party.RecordEnemyAffinity(enemy.Template.ID, sk.Element, aff)

	atkStat := slime.EffectiveATK()
	if sk.IsMagic {
		atkStat = slime.EffectiveMAG()
	}
	base := float64(sk.Power+atkStat) - float64(enemy.Template.DEF)*0.5
	if base < 4 {
		base = 4
	}
	// Classic Etrian Odyssey row rule: melee attacks deal 50% from Back row.
	if !sk.IsMagic && !sk.IsRange && slime.Row == party.RowBack {
		base *= 0.5
	}
	base += float64(e.rng.IntN(4))

	entry := ActionLogEntry{
		TargetEnemyIdx: targetIdx,
		TargetAllyIdx:  -1,
		SFXCue:         "hit",
	}

	switch aff {
	case party.AffinityAbsorb:
		heal := int(math.Round(base * 0.75))
		enemy.HP += heal
		if enemy.HP > enemy.MaxHP {
			enemy.HP = enemy.MaxHP
		}
		e.Party.AddOverride(-12)
		entry.Message = fmt.Sprintf("%s%s %s -> %s ABSORBS +%d!", prefix, slime.Name, sk.Name, enemy.Name, heal)
		return entry, false

	case party.AffinityNull:
		e.Party.AddOverride(-8)
		entry.Message = fmt.Sprintf("%s%s %s -> %s NULLIFIED!", prefix, slime.Name, sk.Name, enemy.Name)
		return entry, false

	case party.AffinityResist:
		dmg := int(math.Max(1, math.Round(base*0.5)))
		if enemy.Broken {
			dmg = int(math.Round(float64(dmg) * 1.25))
		}
		enemy.HP -= dmg
		if enemy.HP < 0 {
			enemy.HP = 0
		}
		e.Party.AddOverride(2)
		entry.Message = fmt.Sprintf("%s%s %s -> %s %d (Resist)", prefix, slime.Name, sk.Name, enemy.Name, dmg)
		return entry, false

	case party.AffinityWeak:
		wasBroken := enemy.Broken
		mult := 1.5
		if wasBroken {
			mult *= 1.25
		}
		dmg := int(math.Max(1, math.Round(base*mult)))
		enemy.HP -= dmg
		if enemy.HP < 0 {
			enemy.HP = 0
		}
		enemy.Broken = true
		e.Party.AddOverride(18)

		grantBonus := !isBonus && !e.UsedBonusThisRound[slimeIdx] && e.FirstAliveEnemy() != -1
		if !wasBroken {
			entry.SFXCue = "break"
			if grantBonus {
				entry.Message = fmt.Sprintf("%s%s %s -> %s %d WEAK+BREAK! 1 MORE!", prefix, slime.Name, sk.Name, enemy.Name, dmg)
			} else {
				entry.Message = fmt.Sprintf("%s%s %s -> %s %d WEAK+BREAK!", prefix, slime.Name, sk.Name, enemy.Name, dmg)
			}
		} else {
			entry.SFXCue = "weakness"
			if grantBonus {
				entry.Message = fmt.Sprintf("%s%s %s -> %s %d WEAK! 1 MORE!", prefix, slime.Name, sk.Name, enemy.Name, dmg)
			} else {
				entry.Message = fmt.Sprintf("%s%s %s -> %s %d WEAK!", prefix, slime.Name, sk.Name, enemy.Name, dmg)
			}
		}
		return entry, grantBonus

	default:
		dmg := int(math.Max(1, math.Round(base)))
		if enemy.Broken {
			dmg = int(math.Round(float64(dmg) * 1.25))
		}
		enemy.HP -= dmg
		if enemy.HP < 0 {
			enemy.HP = 0
		}
		e.Party.AddOverride(6)
		entry.Message = fmt.Sprintf("%s%s %s -> %s %d dmg.", prefix, slime.Name, sk.Name, enemy.Name, dmg)
		return entry, false
	}
}

func (e *Engine) executeEnemyAction(enemyIdx int) ActionLogEntry {
	enemy := e.Enemies[enemyIdx]
	entry := ActionLogEntry{TargetEnemyIdx: -1, TargetAllyIdx: -1}

	if enemy.Broken {
		enemy.Broken = false
		entry.Message = fmt.Sprintf("%s is staggered and recovers!", enemy.Name)
		entry.SFXCue = "ui_move"
		return entry
	}

	targetIdx := e.pickEnemyTarget()
	if targetIdx == -1 {
		entry.Message = "Squad is down."
		return entry
	}
	slime := e.Party.Members[targetIdx]
	entry.TargetAllyIdx = targetIdx

	elem := enemy.Template.AttackElement
	if elem == "" {
		elem = party.ElemPhysical
	}
	aff := slime.AffinityFor(elem)

	base := float64(enemy.Template.ATK) - float64(slime.EffectiveDEF())*0.45
	if base < 3 {
		base = 3
	}
	// Classic Etrian Odyssey row rule: Back row takes 50% melee damage.
	if elem == party.ElemPhysical && slime.Row == party.RowBack {
		base *= 0.5
	}
	if e.GuardFlags[targetIdx] {
		base *= 0.5
	}
	base += float64(e.rng.IntN(4))

	switch aff {
	case party.AffinityAbsorb:
		heal := int(math.Round(base * 0.7))
		slime.HP += heal
		slime.ClampHP()
		entry.Message = fmt.Sprintf("%s hits %s — ABSORBED +%d HP!", enemy.Name, slime.Name, heal)
		entry.SFXCue = "heal"
		return entry

	case party.AffinityNull:
		entry.Message = fmt.Sprintf("%s hits %s — NULLIFIED!", enemy.Name, slime.Name)
		entry.SFXCue = "ui_select"
		return entry

	case party.AffinityWeak:
		base *= 1.5
	case party.AffinityResist:
		base *= 0.5
	}

	dmg := int(math.Max(1, math.Round(base)))
	absorbed := 0
	if e.ShieldHP > 0 {
		if e.ShieldHP >= dmg {
			absorbed = dmg
			e.ShieldHP -= dmg
			dmg = 0
		} else {
			absorbed = e.ShieldHP
			dmg -= e.ShieldHP
			e.ShieldHP = 0
		}
	}
	slime.HP -= dmg
	if slime.HP < 0 {
		slime.HP = 0
	}
	e.Party.AddOverride(4)

	entry.SFXCue = "hit"
	if aff == party.AffinityWeak {
		entry.SFXCue = "weakness"
	}
	if absorbed > 0 {
		entry.Message = fmt.Sprintf("%s -> %s %d dmg (%d shielded).", enemy.Name, slime.Name, dmg, absorbed)
	} else {
		entry.Message = fmt.Sprintf("%s -> %s %d dmg.", enemy.Name, slime.Name, dmg)
	}
	return entry
}

func (e *Engine) pickEnemyTarget() int {
	var front, back []int
	for i, s := range e.Party.Members {
		if !s.IsAlive() {
			continue
		}
		if s.Row == party.RowFront {
			front = append(front, i)
		} else {
			back = append(back, i)
		}
	}
	if len(front) == 0 && len(back) == 0 {
		return -1
	}
	if len(front) > 0 && (len(back) == 0 || e.rng.IntN(100) < 75) {
		return front[e.rng.IntN(len(front))]
	}
	return back[e.rng.IntN(len(back))]
}

func (e *Engine) checkBattleEnd() bool {
	if e.Phase == PhaseFled || e.Phase == PhaseVictory || e.Phase == PhaseDefeat {
		return true
	}
	if e.FirstAliveEnemy() == -1 {
		e.finalizeVictory()
		return true
	}
	if e.Party.IsWiped() {
		e.Phase = PhaseDefeat
		e.LastLog = ActionLogEntry{
			Message:        "Squad incapacitated. [SYSTEM] awaiting retry...",
			SFXCue:         "defeat",
			TargetEnemyIdx: -1,
			TargetAllyIdx:  -1,
		}
		return true
	}
	return false
}

func (e *Engine) finalizeVictory() {
	e.Phase = PhaseVictory
	totalXP := 0
	for _, en := range e.Enemies {
		totalXP += en.Template.XP
		if en.Template.DropEssence != "" && e.rng.Float64() < en.Template.DropChance {
			if ess, ok := e.EssenceByID[en.Template.DropEssence]; ok {
				e.Party.AddEssence(ess)
				e.DroppedEssences = append(e.DroppedEssences, ess.Clone())
			}
		}
	}
	e.RewardXP = totalXP
	for _, s := range e.Party.Members {
		if s.GainXP(totalXP) {
			e.LevelUps = append(e.LevelUps, fmt.Sprintf("%s Lv.%d", s.Name, s.Level))
		}
	}
	e.LastLog = ActionLogEntry{
		Message:        fmt.Sprintf("Victory! +%d XP earned.", totalXP),
		SFXCue:         "victory",
		TargetEnemyIdx: -1,
		TargetAllyIdx:  -1,
	}
}
