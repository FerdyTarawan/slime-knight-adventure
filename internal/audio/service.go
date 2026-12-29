package audio

import (
	"io"
	"io/fs"
	"path"

	ebaudio "github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
)

// Player is a small consumer-facing interface for triggering SFX by string ID.
type Player interface {
	Play(id string)
	ToggleMute() bool
	IsMuted() bool
}

// Service manages Ebitengine audio playback, loading WAV files from fs.FS when present
// and falling back to procedurally synthesized placeholder PCM clips.
type Service struct {
	ctx    *ebaudio.Context
	fsys   fs.FS
	cache  map[string][]byte
	muted  bool
	volume float64
}

// NewService creates an audio Service backed by fsys (may be nil for synth-only placeholders).
func NewService(fsys fs.FS) *Service {
	ctx := ebaudio.CurrentContext()
	if ctx == nil {
		ctx = ebaudio.NewContext(SampleRate)
	}
	return &Service{
		ctx:    ctx,
		fsys:   fsys,
		cache:  make(map[string][]byte),
		volume: 0.55,
	}
}

// Play triggers the sound effect identified by id if unmuted and available.
func (s *Service) Play(id string) {
	if s == nil || s.muted || id == "" {
		return
	}
	pcm := s.load(id)
	if len(pcm) == 0 {
		return
	}
	p := s.ctx.NewPlayerFromBytes(pcm)
	p.SetVolume(s.volume)
	p.Play()
}

// ToggleMute flips mute state and returns the new muted value.
func (s *Service) ToggleMute() bool {
	if s == nil {
		return false
	}
	s.muted = !s.muted
	return s.muted
}

// IsMuted reports whether sound effects are currently muted.
func (s *Service) IsMuted() bool {
	if s == nil {
		return true
	}
	return s.muted
}

func (s *Service) load(id string) []byte {
	if pcm, ok := s.cache[id]; ok {
		return pcm
	}

	if s.fsys != nil {
		if pcm, ok := s.loadWAV(path.Join("audio", id+".wav")); ok {
			s.cache[id] = pcm
			return pcm
		}
	}

	pcm := GeneratePCM(id)
	s.cache[id] = pcm
	return pcm
}

func (s *Service) loadWAV(filePath string) ([]byte, bool) {
	f, err := s.fsys.Open(filePath)
	if err != nil {
		return nil, false
	}
	defer f.Close()

	stream, err := wav.DecodeWithSampleRate(SampleRate, f)
	if err != nil {
		return nil, false
	}
	data, err := io.ReadAll(stream)
	if err != nil || len(data) == 0 {
		return nil, false
	}
	return data, true
}
