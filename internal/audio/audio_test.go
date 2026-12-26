package audio

import (
	"encoding/binary"
	"math"
	"testing"

	"the-babel-tower/internal/model"
)

// Compile-time interface check.
var _ model.AudioPlayer = (*System)(nil)

func TestSynthesizeAllSoundTypes(t *testing.T) {
	types := AllSoundTypes()
	if len(types) < 43 {
		t.Fatalf("expected all 43 3D SoundEventTypes covered, got %d", len(types))
	}
	seen := make(map[model.SoundEventType]bool, len(types))
	for _, st := range types {
		if seen[st] {
			t.Errorf("duplicate SoundEventType in AllSoundTypes: %v", st)
		}
		seen[st] = true

		pcm := Synthesize(st)
		if len(pcm) == 0 {
			t.Errorf("Synthesize(%v) returned empty buffer", st)
			continue
		}
		if len(pcm)%BytesPerFrame != 0 {
			t.Errorf("Synthesize(%v) byte length %d not aligned to stereo 16-bit frame (%d)", st, len(pcm), BytesPerFrame)
			continue
		}
		frames := len(pcm) / BytesPerFrame
		minFrames := SampleRate / 25 // at least 40ms
		if frames < minFrames {
			t.Errorf("Synthesize(%v) too short: %d frames (< %d)", st, frames, minFrames)
		}

		var maxAbs int16
		for off := 0; off < len(pcm); off += BytesPerFrame {
			l := int16(binary.LittleEndian.Uint16(pcm[off:]))
			r := int16(binary.LittleEndian.Uint16(pcm[off+2:]))
			if l != r {
				t.Fatalf("Synthesize(%v) stereo mismatch at byte %d: L=%d R=%d", st, off, l, r)
			}
			a := l
			if a < 0 {
				if a == math.MinInt16 {
					a = math.MaxInt16
				} else {
					a = -a
				}
			}
			if a > maxAbs {
				maxAbs = a
			}
		}
		if maxAbs < 500 {
			t.Errorf("Synthesize(%v) peak amplitude too quiet: %d", st, maxAbs)
		}
	}

	if got := Synthesize(model.SoundNone); got != nil {
		t.Errorf("Synthesize(SoundNone) = %d bytes, want nil", len(got))
	}
}

func TestSpatialAttenuation(t *testing.T) {
	origin := model.Vec3{}
	if got := SpatialAttenuation(origin, model.Vec3{X: 3}); got != 1.0 {
		t.Errorf("within 6m should be 1.0, got %v", got)
	}
	mid := SpatialAttenuation(origin, model.Vec3{X: 25})
	if !(mid > 0 && mid < 1.0) {
		t.Errorf("mid-range attenuation should be in (0,1), got %v", mid)
	}
	if got := SpatialAttenuation(origin, model.Vec3{X: 60}); got != 0.0 {
		t.Errorf("beyond 52m should be 0.0, got %v", got)
	}
}

func TestHeadlessConsumeQueueAndMute(t *testing.T) {
	sys := NewHeadlessSystem()
	if sys.IsMuted() {
		t.Fatalf("expected unmuted by default")
	}

	// Nil state must be safe.
	sys.ConsumeQueue(nil, model.FixedDT)

	state := &model.GameState3D{
		Phase: model.PhasePlaying,
		Room: &model.FloorRoom3D{
			LavaY:          4.0,
			LavaGraceTimer: 0,
		},
		Player: model.NewPlayer3D(0, model.Vec3{X: 0, Y: 8.0, Z: 0}),
		Camera: model.DefaultCamera3D(),
	}
	for _, st := range AllSoundTypes() {
		state.QueueSound(st)
	}
	state.QueueSoundAt(model.SoundBossRoar, model.Vec3{X: 10, Y: 12, Z: -8}, 0.9, 1.0)

	sys.ConsumeQueue(state, model.FixedDT)
	if len(state.SoundQueue) != 0 {
		t.Fatalf("expected SoundQueue to be drained, still has %d events", len(state.SoundQueue))
	}

	sys.SetMuted(true)
	if !sys.IsMuted() {
		t.Fatalf("expected muted after SetMuted(true)")
	}
	state.QueueSound(model.SoundVictory)
	sys.ConsumeQueue(state, model.FixedDT)
	if len(state.SoundQueue) != 0 {
		t.Fatalf("expected SoundQueue to be drained even when muted")
	}
}

func TestNewSystemSafeMultipleCalls(t *testing.T) {
	s1 := NewSystem()
	s2 := NewSystem()
	if s1 == nil || s2 == nil {
		t.Fatalf("NewSystem returned nil")
	}
	state := &model.GameState3D{}
	state.QueueSound(model.SoundJump)
	s1.ConsumeQueue(state, model.FixedDT)
	if len(state.SoundQueue) != 0 {
		t.Fatalf("expected SoundQueue to be drained")
	}
}
