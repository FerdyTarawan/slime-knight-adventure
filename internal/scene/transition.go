package scene

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// EncounterTransition plays a classic JRPG flash + zoom + horizontal shutter wipe
// from the exploration snapshot into the combat scene.
type EncounterTransition struct {
	mgr      *Manager
	from     Scene
	to       Scene
	duration float64
	elapsed  float64
	isFOE    bool
	gentle   bool

	fromBuf  *ebiten.Image
	toBuf    *ebiten.Image
	captured bool
}

// NewEncounterTransition creates a dramatic ambush transition into combat (zoom + flash + shutter wipe).
func NewEncounterTransition(mgr *Manager, from, to Scene, isFOE bool, duration float64) *EncounterTransition {
	if duration <= 0 {
		duration = 0.55
	}
	return &EncounterTransition{
		mgr:      mgr,
		from:     from,
		to:       to,
		duration: duration,
		isFOE:    isFOE,
	}
}

// NewExitTransition creates a smoother shutter wipe for exiting combat back to exploration or retry/restart.
func NewExitTransition(mgr *Manager, from, to Scene, duration float64) *EncounterTransition {
	if duration <= 0 {
		duration = 0.42
	}
	return &EncounterTransition{
		mgr:      mgr,
		from:     from,
		to:       to,
		duration: duration,
		gentle:   true,
	}
}

func (t *EncounterTransition) OnEnter() {}
func (t *EncounterTransition) OnExit()  {}

func (t *EncounterTransition) Update(dt float64) error {
	t.elapsed += dt
	if t.elapsed >= t.duration {
		t.mgr.Set(t.to)
	}
	return nil
}

func (t *EncounterTransition) Draw(screen *ebiten.Image) {
	b := screen.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return
	}

	if !t.captured {
		t.fromBuf = ebiten.NewImage(w, h)
		t.toBuf = ebiten.NewImage(w, h)
		if t.from != nil {
			t.from.Draw(t.fromBuf)
		}
		if t.to != nil {
			t.to.Draw(t.toBuf)
		}
		t.captured = true
	}

	progress := t.elapsed / t.duration
	if progress < 0 {
		progress = 0
	} else if progress > 1 {
		progress = 1
	}

	flashRGB := [3]uint8{210, 248, 246}
	if t.isFOE {
		flashRGB = [3]uint8{255, 86, 118}
	}

	if t.gentle {
		t.drawShutter(screen, w, h, progress, [3]uint8{180, 224, 220}, 70)
		return
	}

	if progress < 0.45 {
		// Phase 1: subtle zoom-in pulse + two crisp retro flashes.
		p := progress / 0.45
		scale := 1.0 + 0.06*p
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(-float64(w)/2, -float64(h)/2)
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(float64(w)/2, float64(h)/2)
		screen.DrawImage(t.fromBuf, op)

		flashAlpha := 0.0
		switch {
		case p < 0.22:
			flashAlpha = math.Sin(p / 0.22 * math.Pi)
		case p >= 0.45 && p < 0.78:
			flashAlpha = math.Sin((p - 0.45) / 0.33 * math.Pi)
		}
		if flashAlpha > 0 {
			a := uint8(flashAlpha * 210)
			vector.FillRect(screen, 0, 0, float32(w), float32(h), color.RGBA{R: flashRGB[0], G: flashRGB[1], B: flashRGB[2], A: a}, false)
		}
		return
	}

	// Phase 2: horizontal venetian-blind shutter wipe revealing the destination scene.
	p := (progress - 0.45) / 0.55
	t.drawShutter(screen, w, h, p, flashRGB, 140)
}

func (t *EncounterTransition) drawShutter(screen *ebiten.Image, w, h int, p float64, flashRGB [3]uint8, trailMaxAlpha float64) {
	screen.DrawImage(t.toBuf, nil)

	const bands = 12
	bandH := h / bands
	if bandH < 1 {
		bandH = 1
	}
	for i := 0; i < bands; i++ {
		y0 := i * bandH
		y1 := y0 + bandH
		if i == bands-1 {
			y1 = h
		}
		curH := y1 - y0
		shrink := int(float64(curH) * (1.0 - p))
		if shrink <= 0 {
			continue
		}
		// Alternate top/bottom anchor for classic retro shutter feel.
		sy0 := y0
		if i%2 == 1 {
			sy0 = y1 - shrink
		}
		sub := t.fromBuf.SubImage(image.Rect(0, sy0, w, sy0+shrink)).(*ebiten.Image)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(0, float64(sy0))
		screen.DrawImage(sub, op)
	}

	// Brief trailing flash fade-out as the destination scene snaps in.
	if p < 0.3 {
		a := uint8((1.0 - p/0.3) * trailMaxAlpha)
		vector.FillRect(screen, 0, 0, float32(w), float32(h), color.RGBA{R: flashRGB[0], G: flashRGB[1], B: flashRGB[2], A: a}, false)
	}
}
