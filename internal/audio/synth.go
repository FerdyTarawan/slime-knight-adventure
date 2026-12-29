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
