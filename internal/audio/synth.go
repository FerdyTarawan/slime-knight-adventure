package audio

import (
	"encoding/binary"
	"math"
)

// SampleRate is the output audio sample rate for all synthesized and decoded SFX.
const SampleRate = 44100

// GeneratePCM synthesizes a 16-bit signed little-endian stereo PCM placeholder SFX for id.
// Returns nil if id is unknown.
func GeneratePCM(id string) []byte {
	switch id {
	case "step":
		return synthSlimeStep()
	case "turn":
		return synthTurnWhoosh()
	case "bump":
		return synthBumpThud()
	case "shortcut":
		return synthShortcutChime()
	case "foe_alert":
		return synthFOEAlert()
	case "encounter":
		return synthEncounter()
	case "encounter_foe":
		return synthEncounterFOE()
	case "hit":
		return synthHit()
	case "weakness":
		return synthWeakness()
	case "break":
		return synthBreak()
	case "heal":
		return synthHeal()
	case "override":
		return synthOverride()
	case "flee":
		return synthFlee()
	case "victory":
		return synthVictory()
	case "defeat":
		return synthDefeat()
	case "ui_move":
		return synthUIMove()
	case "ui_select":
		return synthUISelect()
	default:
		return nil
	}
}

func newPCM(frames int) []byte {
	// 2 channels * 2 bytes (int16) = 4 bytes per frame.
	return make([]byte, frames*4)
}

func writeStereoFrame(buf []byte, frame int, left, right float64) {
	l := clampSample(left)
	r := clampSample(right)
	i := frame * 4
	binary.LittleEndian.PutUint16(buf[i:i+2], uint16(l))
	binary.LittleEndian.PutUint16(buf[i+2:i+4], uint16(r))
}

func clampSample(v float64) int16 {
	if v > 1 {
		v = 1
	} else if v < -1 {
		v = -1
	}
	return int16(v * 32767)
}

// synthSlimeStep creates a soft gelatinous squish (~75ms) designed to stay pleasant on repeat.
func synthSlimeStep() []byte {
	frames := SampleRate * 75 / 1000
	buf := newPCM(frames)
	phase := 0.0
	for i := 0; i < frames; i++ {
		t := float64(i) / float64(frames)
		// Gentle upward-then-downward wobble pitch sweep.
		var freq float64
		if t < 0.45 {
			freq = 165 + (255-165)*(t/0.45)
		} else {
			freq = 255 + (125-255)*((t-0.45)/0.55)
		}
		phase += 2 * math.Pi * freq / float64(SampleRate)

		env := math.Sin(math.Pi * t)
		env *= env
		sig := (math.Sin(phase) + 0.25*math.Sin(phase*2.1)) * 0.26 * env
		writeStereoFrame(buf, i, sig, sig)
	}
	return buf
}

// synthTurnWhoosh creates a very subtle soft turn tick/whoosh (~50ms).
func synthTurnWhoosh() []byte {
	frames := SampleRate * 50 / 1000
	buf := newPCM(frames)
	phase := 0.0
	noiseState := uint32(0x13579bdf)
	for i := 0; i < frames; i++ {
		t := float64(i) / float64(frames)
		freq := 260 + 90*t
		phase += 2 * math.Pi * freq / float64(SampleRate)

		noiseState = noiseState*1664525 + 1013904223
		noise := (float64(noiseState>>16)/32768.0 - 1.0) * 0.25

		env := math.Sin(math.Pi * t)
		sig := (0.65*math.Sin(phase) + 0.35*noise) * 0.14 * env
		writeStereoFrame(buf, i, sig, sig)
	}
	return buf
}

// synthBumpThud creates a muted low wall-bump thud (~110ms).
func synthBumpThud() []byte {
	frames := SampleRate * 110 / 1000
	buf := newPCM(frames)
	phase := 0.0
	for i := 0; i < frames; i++ {
		t := float64(i) / float64(frames)
		freq := 120 - 65*t
		phase += 2 * math.Pi * freq / float64(SampleRate)

		env := math.Exp(-t * 6.0)
		sig := math.Sin(phase) * 0.42 * env
		writeStereoFrame(buf, i, sig, sig)
	}
	return buf
}

// synthShortcutChime creates a magical ascending C5-E5-G5 shimmer (~360ms).
func synthShortcutChime() []byte {
	notes := []float64{523.25, 659.25, 783.99}
	noteFrames := SampleRate * 120 / 1000
	buf := newPCM(noteFrames * len(notes))
	for n, freq := range notes {
		start := n * noteFrames
		phase := 0.0
		for i := 0; i < noteFrames; i++ {
			t := float64(i) / float64(noteFrames)
			phase += 2 * math.Pi * freq / float64(SampleRate)
			attack := math.Min(1.0, t*14.0)
			decay := math.Exp(-t * 3.8)
			env := attack * decay
			sig := (math.Sin(phase) + 0.3*math.Sin(phase*2)) * 0.28 * env
			writeStereoFrame(buf, start+i, sig, sig)
		}
	}
	return buf
}

// synthFOEAlert creates a tense two-pulse Chaos warning sting (~320ms).
func synthFOEAlert() []byte {
	frames := SampleRate * 320 / 1000
	buf := newPCM(frames)
	phaseA := 0.0
	phaseB := 0.0
	for i := 0; i < frames; i++ {
		t := float64(i) / float64(frames)
		pulse := 0.0
		var baseFreq float64
		if t < 0.42 {
			lt := t / 0.42
			pulse = math.Sin(math.Pi * lt)
			baseFreq = 220
		} else if t >= 0.52 {
			lt := (t - 0.52) / 0.48
			pulse = math.Sin(math.Pi * lt)
			baseFreq = 207.65 // eerie minor-second drop
		}
		phaseA += 2 * math.Pi * baseFreq / float64(SampleRate)
		phaseB += 2 * math.Pi * (baseFreq * 1.498) / float64(SampleRate)
		sig := (0.6*math.Sin(phaseA) + 0.4*math.Sin(phaseB)) * 0.34 * pulse
		writeStereoFrame(buf, i, sig, sig)
	}
	return buf
}

func synthToneSweep(ms int, f0, f1, amp, decay float64, harmonic float64) []byte {
	frames := SampleRate * ms / 1000
	buf := newPCM(frames)
	phase := 0.0
	for i := 0; i < frames; i++ {
		t := float64(i) / float64(frames)
		freq := f0 + (f1-f0)*t
		phase += 2 * math.Pi * freq / float64(SampleRate)
		env := math.Min(1.0, t*22.0) * math.Exp(-t*decay)
		sig := (math.Sin(phase) + harmonic*math.Sin(phase*2)) * amp * env
		writeStereoFrame(buf, i, sig, sig)
	}
	return buf
}

func synthArpeggio(notes []float64, noteMS int, amp, decay float64) []byte {
	noteFrames := SampleRate * noteMS / 1000
	buf := newPCM(noteFrames * len(notes))
	for n, freq := range notes {
		start := n * noteFrames
		phase := 0.0
		for i := 0; i < noteFrames; i++ {
			t := float64(i) / float64(noteFrames)
			phase += 2 * math.Pi * freq / float64(SampleRate)
			env := math.Min(1.0, t*18.0) * math.Exp(-t*decay)
			sig := (math.Sin(phase) + 0.22*math.Sin(phase*2)) * amp * env
			writeStereoFrame(buf, start+i, sig, sig)
		}
	}
	return buf
}

func synthHit() []byte      { return synthToneSweep(95, 220, 75, 0.38, 7.0, 0.25) }
func synthWeakness() []byte { return synthArpeggio([]float64{587.33, 880.0}, 70, 0.34, 4.5) }
func synthBreak() []byte    { return synthArpeggio([]float64{440.0, 659.25, 1046.5}, 85, 0.36, 3.6) }
func synthHeal() []byte     { return synthArpeggio([]float64{523.25, 659.25, 783.99}, 95, 0.24, 3.5) }
func synthOverride() []byte { return synthArpeggio([]float64{392.0, 523.25, 659.25, 1046.5}, 95, 0.34, 2.8) }
func synthFlee() []byte     { return synthToneSweep(180, 640, 200, 0.28, 3.5, 0.1) }
func synthVictory() []byte  { return synthArpeggio([]float64{523.25, 659.25, 783.99, 1046.5}, 110, 0.30, 3.0) }
func synthDefeat() []byte   { return synthArpeggio([]float64{293.66, 261.63, 220.0, 174.61}, 140, 0.30, 2.6) }
func synthUIMove() []byte   { return synthToneSweep(36, 520, 620, 0.14, 9.0, 0.0) }
func synthUISelect() []byte { return synthToneSweep(55, 620, 820, 0.18, 7.0, 0.1) }

// synthEncounter creates a classic retro JRPG battle-start sting (~420ms rapid shimmer + rising sweep).
func synthEncounter() []byte {
	frames := SampleRate * 420 / 1000
	buf := newPCM(frames)
	notes := []float64{329.63, 392.0, 493.88, 659.25, 783.99, 987.77}
	noteFrames := frames / len(notes)
	phase := 0.0
	sweepPhase := 0.0
	for i := 0; i < frames; i++ {
		t := float64(i) / float64(frames)
		idx := i / noteFrames
		if idx >= len(notes) {
			idx = len(notes) - 1
		}
		lt := float64(i%noteFrames) / float64(noteFrames)
		freq := notes[idx]
		phase += 2 * math.Pi * freq / float64(SampleRate)

		sweepFreq := 220 + 660*t*t
		sweepPhase += 2 * math.Pi * sweepFreq / float64(SampleRate)

		arpEnv := math.Min(1.0, lt*16.0) * math.Exp(-lt*2.6)
		overallEnv := 1.0 - t*0.35
		sig := (math.Sin(phase)*0.55*arpEnv + math.Sin(phase*2)*0.18*arpEnv + math.Sin(sweepPhase)*0.24*(1-t*0.5)) * 0.38 * overallEnv
		writeStereoFrame(buf, i, sig, sig)
	}
	return buf
}

// synthEncounterFOE creates a deeper, ominous ambush sting (~480ms).
func synthEncounterFOE() []byte {
	frames := SampleRate * 480 / 1000
	buf := newPCM(frames)
	phaseA := 0.0
	phaseB := 0.0
	phaseHigh := 0.0
	for i := 0; i < frames; i++ {
		t := float64(i) / float64(frames)
		base := 146.83 // D3
		if t > 0.45 {
			base = 138.59 // C#3 eerie drop
		}
		phaseA += 2 * math.Pi * base / float64(SampleRate)
		phaseB += 2 * math.Pi * (base * 1.414) / float64(SampleRate) // tritone
		phaseHigh += 2 * math.Pi * (base * 4.0) / float64(SampleRate)

		pulse := 0.65 + 0.35*math.Sin(t*math.Pi*6.0)
		env := math.Min(1.0, t*18.0) * (1.0 - t*0.45)
		sig := (math.Sin(phaseA)*0.48 + math.Sin(phaseB)*0.34 + math.Sin(phaseHigh)*0.18*t) * 0.40 * pulse * env
		writeStereoFrame(buf, i, sig, sig)
	}
	return buf
}
