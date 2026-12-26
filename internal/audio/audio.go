package audio

import (
	"encoding/binary"
	"math"

	ebitenaudio "github.com/hajimehoshi/ebiten/v2/audio"
	"the-babel-tower/internal/model"
)

const (
	SampleRate    = 44100
	BytesPerFrame = 4 // 16-bit little-endian stereo (2 channels * 2 bytes)
)

// AllSoundTypes returns every playable SoundEventType supported by the synthesizer.
func AllSoundTypes() []model.SoundEventType {
	return []model.SoundEventType{
		model.SoundJump,
		model.SoundDoubleJump,
		model.SoundWallRunStep,
		model.SoundWallClimbStep,
		model.SoundWallJump,
		model.SoundLedgeGrab,
		model.SoundSlide,
		model.SoundMantle,
		model.SoundLand,
		model.SoundDash,
		model.SoundGrappleFire,
		model.SoundGrappleAttach,
		model.SoundParachuteOpen,
		model.SoundJetpackThrust,
		model.SoundBlink,
		model.SoundWeaponRanged,
		model.SoundWeaponMelee,
		model.SoundWeaponHit,
		model.SoundCoinPickup,
		model.SoundChestOpen,
		model.SoundSlotSpin,
		model.SoundSlotWin,
		model.SoundSlotJackpot,
		model.SoundSlotLose,
		model.SoundIdolBuff,
		model.SoundIdolDebuff,
		model.SoundItemPickupCommon,
		model.SoundItemPickupRare,
		model.SoundItemPickupUltra,
		model.SoundSynergyUnlock,
		model.SoundEnemyTelegraph,
		model.SoundEnemyHit,
		model.SoundEnemyDeath,
		model.SoundEnemyStun,
		model.SoundBossRoar,
		model.SoundBossPhase,
		model.SoundBossDefeat,
		model.SoundBounce,
		model.SoundCrumble,
		model.SoundFloorClear,
		model.SoundLavaDeath,
		model.SoundVictory,
		model.SoundShieldBreak,
	}
}

// System synthesizes procedural SFX in memory and safely degrades to no-op if audio is unavailable.
type System struct {
	ctx            *ebitenaudio.Context
	muted          bool
	bank           map[model.SoundEventType][]byte
	lavaWarnBuffer []byte
	lavaWarnTimer  float64
	masterVolume   float64
}

// NewSystem initializes the procedural audio system and pre-synthesizes all SFX buffers.
func NewSystem() *System {
	ctx := safeAudioContext()
	return newSystemWithContext(ctx)
}

// NewHeadlessSystem creates an audio System with no audio device (useful for headless testing).
func NewHeadlessSystem() *System {
	return newSystemWithContext(nil)
}

func newSystemWithContext(ctx *ebitenaudio.Context) *System {
	all := AllSoundTypes()
	bank := make(map[model.SoundEventType][]byte, len(all))
	for _, t := range all {
		bank[t] = Synthesize(t)
	}
	return &System{
		ctx:            ctx,
		bank:           bank,
		lavaWarnBuffer: synthLavaRumble(),
		masterVolume:   0.65,
	}
}

func safeAudioContext() (ctx *ebitenaudio.Context) {
	defer func() {
		if recover() != nil {
			ctx = nil
		}
	}()
	if existing := ebitenaudio.CurrentContext(); existing != nil {
		return existing
	}
	return ebitenaudio.NewContext(SampleRate)
}

// SpatialAttenuation computes a distance attenuation factor in [0, 1] for 3D spatial sounds.
func SpatialAttenuation(listenerPos, soundPos model.Vec3) float64 {
	dist := listenerPos.Dist(soundPos)
	if dist <= 6.0 {
		return 1.0
	}
	if dist >= 52.0 {
		return 0.0
	}
	t := (dist - 6.0) / (52.0 - 6.0)
	// Smooth quadratic rolloff with audible floor until cutoff.
	return (1.0 - t) * (1.0 - t)
}

// ConsumeQueue drains state.SoundQueue and plays synthesized 3D/2D cues.
func (s *System) ConsumeQueue(state *model.GameState3D, dt float64) {
	if state == nil {
		return
	}
	listenerPos := state.Camera.Pos
	if listenerPos.ApproxZero() {
		listenerPos = state.Player.EyePos()
	}

	if len(state.SoundQueue) > 0 {
		if !s.muted && s.ctx != nil {
			for _, ev := range state.SoundQueue {
				if ev.Type == model.SoundNone {
					continue
				}
				buf, ok := s.bank[ev.Type]
				if !ok || len(buf) == 0 {
					continue
				}
				vol := ev.Volume
				if vol <= 0 {
					vol = 1.0
				}
				if vol > 1.0 {
					vol = 1.0
				}
				if ev.Spatial {
					vol *= SpatialAttenuation(listenerPos, ev.Pos)
				}
				if vol > 0.02 {
					s.playBytes(buf, vol*s.masterVolume)
				}
			}
		}
		state.SoundQueue = state.SoundQueue[:0]
	}

	// Subtle proximity rumble when rising lava is within 12m below the player.
	if s.lavaWarnTimer > 0 {
		s.lavaWarnTimer -= dt
	}
	if !s.muted && s.ctx != nil && state.Phase == model.PhasePlaying && state.Room != nil && state.Player.Alive {
		if state.Room.LavaGraceTimer <= 0 && s.lavaWarnTimer <= 0 {
			distM := state.Player.Pos.Y - state.Room.EffectiveLavaY()
			if distM > 0 && distM < 12.0 {
				intensity := 1.0 - distM/12.0
				s.playBytes(s.lavaWarnBuffer, (0.14+0.26*intensity)*s.masterVolume)
				s.lavaWarnTimer = 0.85 - 0.38*intensity
			}
		}
	}
}

func (s *System) playBytes(pcm []byte, volume float64) {
	if s.ctx == nil || len(pcm) == 0 || volume <= 0 {
		return
	}
	defer func() {
		_ = recover()
	}()
	p := s.ctx.NewPlayerFromBytes(pcm)
	if p == nil {
		return
	}
	p.SetVolume(volume)
	p.Play()
}

func (s *System) SetMuted(muted bool) { s.muted = muted }
func (s *System) IsMuted() bool       { return s.muted }

// Synthesize generates a 16-bit little-endian stereo PCM buffer for the given SoundEventType.
func Synthesize(t model.SoundEventType) []byte {
	switch t {
	// Parkour & movement
	case model.SoundJump:
		return synthSweep(0.09, 220, 520, waveTriangle, 0.50)
	case model.SoundDoubleJump:
		return synthDualSweep(0.11, 330, 760, 495, 1140, 0.48)
	case model.SoundWallRunStep:
		return synthFootstep(0.055, 190, 95, 0.34, 0x11223344)
	case model.SoundWallClimbStep:
		return synthFootstep(0.065, 290, 150, 0.40, 0x33445566)
	case model.SoundWallJump:
		return synthWallJump()
	case model.SoundLedgeGrab:
		return synthLedgeGrab()
	case model.SoundSlide:
		return synthNoiseWhoosh(0.18, 0.36, 0.25, 0.55)
	case model.SoundMantle:
		return synthDualSweep(0.12, 210, 460, 315, 640, 0.44)
	case model.SoundLand:
		return synthSweep(0.065, 145, 58, waveSine, 0.42)
	case model.SoundDash:
		return synthNoiseWhoosh(0.13, 0.46, 0.30, 0.85)
	case model.SoundGrappleFire:
		return synthGrappleFire()
	case model.SoundGrappleAttach:
		return synthGrappleAttach()
	case model.SoundParachuteOpen:
		return synthNoiseWhoosh(0.20, 0.38, 0.88, 0.42)
	case model.SoundJetpackThrust:
		return synthJetpackThrust()
	case model.SoundBlink:
		return synthBlink()

	// Weapons & combat
	case model.SoundWeaponRanged:
		return synthWeaponRanged()
	case model.SoundWeaponMelee:
		return synthWeaponMelee()
	case model.SoundWeaponHit:
		return synthWeaponHit()

	// Economy, chests, slot machine & parkour idols
	case model.SoundCoinPickup:
		return synthArpeggio([]float64{987.77, 1318.51}, 0.055, 0.42)
	case model.SoundChestOpen:
		return synthChestOpen()
	case model.SoundSlotSpin:
		return synthSlotSpin()
	case model.SoundSlotWin:
		return synthArpeggio([]float64{523.25, 659.25, 783.99, 1046.50}, 0.075, 0.48)
	case model.SoundSlotJackpot:
		return synthChordFanfare([]float64{523.25, 659.25, 783.99, 1046.50, 1318.51, 1567.98}, 0.58, 0.56)
	case model.SoundSlotLose:
		return synthArpeggio([]float64{349.23, 311.13, 261.63}, 0.095, 0.44)
	case model.SoundIdolBuff:
		return synthChordFanfare([]float64{440.00, 554.37, 659.25, 880.00}, 0.42, 0.48)
	case model.SoundIdolDebuff:
		return synthIdolDebuff()

	// Items & synergies
	case model.SoundItemPickupCommon:
		return synthArpeggio([]float64{523.25, 659.25}, 0.085, 0.45)
	case model.SoundItemPickupRare:
		return synthArpeggio([]float64{523.25, 659.25, 783.99}, 0.085, 0.48)
	case model.SoundItemPickupUltra:
		return synthArpeggio([]float64{523.25, 659.25, 783.99, 987.77, 1046.50}, 0.09, 0.52)
	case model.SoundSynergyUnlock:
		return synthChordFanfare([]float64{523.25, 659.25, 783.99, 987.77, 1174.66}, 0.48, 0.50)

	// Enemies & bosses
	case model.SoundEnemyTelegraph:
		return synthSweep(0.16, 440, 690, waveSquare, 0.32)
	case model.SoundEnemyHit:
		return synthEnemyHit()
	case model.SoundEnemyDeath:
		return synthEnemyDeath()
	case model.SoundEnemyStun:
		return synthSweep(0.16, 250, 580, waveSine, 0.50)
	case model.SoundBossRoar:
		return synthBossRoar()
	case model.SoundBossPhase:
		return synthBossPhase()
	case model.SoundBossDefeat:
		return synthBossDefeat()

	// World & run state
	case model.SoundBounce:
		return synthSweep(0.18, 180, 680, waveTriangle, 0.52)
	case model.SoundCrumble:
		return synthCrumble()
	case model.SoundFloorClear:
		return synthArpeggio([]float64{587.33, 739.99, 880.00, 1174.66}, 0.10, 0.50)
	case model.SoundLavaDeath:
		return synthLavaDeath()
	case model.SoundVictory:
		return synthArpeggio([]float64{523.25, 659.25, 783.99, 1046.50, 1318.51, 1567.98}, 0.12, 0.55)
	case model.SoundShieldBreak:
		return synthShieldBreak()
	default:
		return nil
	}
}

type waveKind int

const (
	waveSine waveKind = iota
	waveTriangle
	waveSquare
	waveSaw
)

func evalWave(kind waveKind, phase float64) float64 {
	p := phase - math.Floor(phase)
	switch kind {
	case waveTriangle:
		if p < 0.25 {
			return 4 * p
		}
		if p < 0.75 {
			return 2 - 4*p
		}
		return 4*p - 4
	case waveSquare:
		if p < 0.5 {
			return 0.8
		}
		return -0.8
	case waveSaw:
		return 2*p - 1
	default:
		return math.Sin(2 * math.Pi * p)
	}
}

func encodeStereoPCM(samples []float64) []byte {
	out := make([]byte, len(samples)*BytesPerFrame)
	for i, v := range samples {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			v = 0
		}
		if v > 1.0 {
			v = 1.0
		} else if v < -1.0 {
			v = -1.0
		}
		s16 := int16(v * 32767.0)
		u16 := uint16(s16)
		off := i * BytesPerFrame
		binary.LittleEndian.PutUint16(out[off:], u16)
		binary.LittleEndian.PutUint16(out[off+2:], u16)
	}
	return out
}

func envelopeAD(i, n int, attackFrac float64) float64 {
	if n <= 1 {
		return 0
	}
	t := float64(i) / float64(n-1)
	if attackFrac > 0 && t < attackFrac {
		return t / attackFrac
	}
	rem := (1.0 - t) / (1.0 - attackFrac)
	if rem < 0 {
		return 0
	}
	return rem * rem
}

func synthSweep(dur, f0, f1 float64, kind waveKind, gain float64) []byte {
	n := int(dur * SampleRate)
	samples := make([]float64, n)
	phase := 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		freq := f0 + (f1-f0)*t
		phase += freq / SampleRate
		samples[i] = evalWave(kind, phase) * envelopeAD(i, n, 0.06) * gain
	}
	return encodeStereoPCM(samples)
}

func synthDualSweep(dur, f0, f1, g0, g1, gain float64) []byte {
	n := int(dur * SampleRate)
	samples := make([]float64, n)
	p1, p2 := 0.0, 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		p1 += (f0 + (f1-f0)*t) / SampleRate
		p2 += (g0 + (g1-g0)*t) / SampleRate
		val := 0.65*evalWave(waveSine, p1) + 0.35*evalWave(waveTriangle, p2)
		samples[i] = val * envelopeAD(i, n, 0.05) * gain
	}
	return encodeStereoPCM(samples)
}

func synthFootstep(dur, f0, f1, gain float64, seed uint32) []byte {
	n := int(dur * SampleRate)
	samples := make([]float64, n)
	phase := 0.0
	rng := seed
	lp := 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		phase += (f0 + (f1-f0)*t) / SampleRate
		rng = xorshift32(rng)
		white := float64(rng)/float64(math.MaxUint32)*2 - 1
		lp += 0.35 * (white - lp)
		samples[i] = (0.55*evalWave(waveTriangle, phase) + 0.45*lp) * envelopeAD(i, n, 0.05) * gain
	}
	return encodeStereoPCM(samples)
}

func synthLedgeGrab() []byte {
	n := int(math.Round(0.085 * SampleRate))
	samples := make([]float64, n)
	phase := 0.0
	rng := uint32(0x778899AA)
	lp := 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		phase += (240 - 110*t) / SampleRate
		rng = xorshift32(rng)
		white := float64(rng)/float64(math.MaxUint32)*2 - 1
		lp += 0.42 * (white - lp)
		samples[i] = (0.60*evalWave(waveSine, phase) + 0.40*lp) * envelopeAD(i, n, 0.03) * 0.48
	}
	return encodeStereoPCM(samples)
}

func synthWallJump() []byte {
	n := int(0.09 * SampleRate)
	samples := make([]float64, n)
	phase := 0.0
	rng := uint32(0x13579BDF)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		phase += (300 + 320*t) / SampleRate
		tone := evalWave(waveTriangle, phase) * envelopeAD(i, n, 0.04) * 0.45
		click := 0.0
		if i < n/5 {
			rng = xorshift32(rng)
			click = (float64(rng)/float64(math.MaxUint32)*2 - 1) * (1.0 - float64(i)/float64(n/5)) * 0.35
		}
		samples[i] = tone + click
	}
	return encodeStereoPCM(samples)
}

func synthNoiseWhoosh(dur, gain, lpStart, lpEnd float64) []byte {
	n := int(dur * SampleRate)
	samples := make([]float64, n)
	rng := uint32(0xCAFEBABE)
	lp := 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		rng = xorshift32(rng)
		white := float64(rng)/float64(math.MaxUint32)*2 - 1
		alpha := lpStart + (lpEnd-lpStart)*t
		lp += alpha * (white - lp)
		samples[i] = lp * envelopeAD(i, n, 0.14) * gain
	}
	return encodeStereoPCM(samples)
}

func synthJetpackThrust() []byte {
	n := int(0.14 * SampleRate)
	samples := make([]float64, n)
	phase := 0.0
	rng := uint32(0xABCDEF01)
	lp := 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		phase += (120 + 60*t) / SampleRate
		rng = xorshift32(rng)
		white := float64(rng)/float64(math.MaxUint32)*2 - 1
		lp += 0.25 * (white - lp)
		samples[i] = (0.35*evalWave(waveSaw, phase) + 0.65*lp) * envelopeAD(i, n, 0.12) * 0.44
	}
	return encodeStereoPCM(samples)
}

func synthBlink() []byte {
	n := int(0.15 * SampleRate)
	samples := make([]float64, n)
	p1, p2 := 0.0, 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		p1 += (1420 - 940*t) / SampleRate
		p2 += (620 + 1180*t) / SampleRate
		val := 0.55*evalWave(waveSine, p1) + 0.45*evalWave(waveTriangle, p2)
		samples[i] = val * envelopeAD(i, n, 0.03) * 0.50
	}
	return encodeStereoPCM(samples)
}

func synthWeaponRanged() []byte {
	n := int(0.11 * SampleRate)
	samples := make([]float64, n)
	p1, p2 := 0.0, 0.0
	rng := uint32(0x12345678)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		p1 += (1180 - 920*t) / SampleRate
		p2 += (420 - 280*t) / SampleRate
		rng = xorshift32(rng)
		snap := (float64(rng)/float64(math.MaxUint32)*2 - 1) * math.Exp(-t*14) * 0.35
		val := 0.50*evalWave(waveSaw, p1) + 0.35*evalWave(waveTriangle, p2) + snap
		samples[i] = val * envelopeAD(i, n, 0.02) * 0.50
	}
	return encodeStereoPCM(samples)
}

func synthWeaponMelee() []byte {
	n := int(0.13 * SampleRate)
	samples := make([]float64, n)
	phase := 0.0
	rng := uint32(0x87654321)
	lp := 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		phase += (380 - 240*t) / SampleRate
		rng = xorshift32(rng)
		white := float64(rng)/float64(math.MaxUint32)*2 - 1
		alpha := 0.15 + 0.65*math.Sin(t*math.Pi)
		lp += alpha * (white - lp)
		val := 0.35*evalWave(waveTriangle, phase) + 0.70*lp
		samples[i] = val * envelopeAD(i, n, 0.10) * 0.52
	}
	return encodeStereoPCM(samples)
}

func synthWeaponHit() []byte {
	n := int(math.Round(0.085 * SampleRate))
	samples := make([]float64, n)
	p1, p2 := 0.0, 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		p1 += (740 - 320*t) / SampleRate
		p2 += (1110 - 480*t) / SampleRate
		val := 0.60*evalWave(waveTriangle, p1) + 0.40*evalWave(waveSquare, p2)
		samples[i] = val * envelopeAD(i, n, 0.02) * 0.48
	}
	return encodeStereoPCM(samples)
}

func synthChestOpen() []byte {
	n := int(0.32 * SampleRate)
	samples := make([]float64, n)
	freqs := []float64{392.00, 493.88, 587.33, 783.99}
	phases := make([]float64, len(freqs))
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		sum := 0.0
		for k, f := range freqs {
			start := float64(k) * 0.09
			if t < start {
				continue
			}
			phases[k] += f / SampleRate
			loc := (t - start) / (1.0 - start)
			sum += (0.7*evalWave(waveTriangle, phases[k]) + 0.3*evalWave(waveSine, phases[k]*2)) * (1.0 - loc)
		}
		samples[i] = sum * 0.35 * 0.55
	}
	return encodeStereoPCM(samples)
}

func synthSlotSpin() []byte {
	n := int(0.28 * SampleRate)
	samples := make([]float64, n)
	phase := 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		// Mechanical clicking reel ticks accelerating then decelerating
		tickRate := 18.0 + 22.0*math.Sin(t*math.Pi)
		tickEnv := math.Pow(0.5+0.5*math.Sin(t*tickRate*2*math.Pi), 6)
		phase += (520 + 260*t) / SampleRate
		samples[i] = evalWave(waveSquare, phase) * tickEnv * envelopeAD(i, n, 0.05) * 0.42
	}
	return encodeStereoPCM(samples)
}

func synthIdolDebuff() []byte {
	n := int(0.38 * SampleRate)
	samples := make([]float64, n)
	p1, p2 := 0.0, 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		// Ominous descending tritone
		p1 += (311.13 - 135*t) / SampleRate
		p2 += (220.00 - 95*t) / SampleRate
		val := 0.55*evalWave(waveSaw, p1) + 0.45*evalWave(waveTriangle, p2)
		samples[i] = val * envelopeAD(i, n, 0.06) * 0.45
	}
	return encodeStereoPCM(samples)
}

func synthGrappleFire() []byte {
	n := int(0.11 * SampleRate)
	samples := make([]float64, n)
	phase := 0.0
	rng := uint32(0x2468ACE1)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		phase += (960 - 580*t) / SampleRate
		rng = xorshift32(rng)
		noise := (float64(rng)/float64(math.MaxUint32)*2 - 1) * 0.18
		samples[i] = (0.7*evalWave(waveTriangle, phase) + noise) * envelopeAD(i, n, 0.04) * 0.48
	}
	return encodeStereoPCM(samples)
}

func synthGrappleAttach() []byte {
	n := int(math.Round(0.095 * SampleRate))
	samples := make([]float64, n)
	p1, p2 := 0.0, 0.0
	for i := 0; i < n; i++ {
		p1 += 780.0 / SampleRate
		p2 += 1245.0 / SampleRate
		val := 0.55*evalWave(waveSquare, p1) + 0.45*evalWave(waveSine, p2)
		samples[i] = val * envelopeAD(i, n, 0.02) * 0.46
	}
	return encodeStereoPCM(samples)
}

func synthArpeggio(freqs []float64, noteDur, gain float64) []byte {
	noteN := int(noteDur * SampleRate)
	totalN := noteN * len(freqs)
	samples := make([]float64, totalN)
	for idx, f := range freqs {
		p1, p2 := 0.0, 0.0
		base := idx * noteN
		for i := 0; i < noteN; i++ {
			p1 += f / SampleRate
			p2 += (f * 2.0) / SampleRate
			env := envelopeAD(i, noteN, 0.05)
			samples[base+i] = (0.75*evalWave(waveSine, p1) + 0.25*evalWave(waveTriangle, p2)) * env * gain
		}
	}
	return encodeStereoPCM(samples)
}

func synthChordFanfare(freqs []float64, dur, gain float64) []byte {
	n := int(dur * SampleRate)
	samples := make([]float64, n)
	phases := make([]float64, len(freqs))
	invLen := 1.0 / float64(len(freqs))
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		sum := 0.0
		for k, f := range freqs {
			entry := float64(k) * 0.06
			if t < entry {
				continue
			}
			phases[k] += f / SampleRate
			local := (t - entry) / (1.0 - entry)
			env := math.Pow(1.0-local, 1.4)
			sum += (0.7*evalWave(waveSine, phases[k]) + 0.3*evalWave(waveTriangle, phases[k]*2)) * env
		}
		samples[i] = sum * invLen * 1.45 * gain
	}
	return encodeStereoPCM(samples)
}

func synthEnemyHit() []byte {
	n := int(0.15 * SampleRate)
	samples := make([]float64, n)
	phase := 0.0
	rng := uint32(0xDEADBEEF)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		phase += (120 - 78*t) / SampleRate
		rng = xorshift32(rng)
		crunch := (float64(rng)/float64(math.MaxUint32)*2 - 1) * 0.35 * (1 - t)
		samples[i] = (0.75*evalWave(waveSine, phase) + crunch) * envelopeAD(i, n, 0.03) * 0.62
	}
	return encodeStereoPCM(samples)
}

func synthEnemyDeath() []byte {
	n := int(0.24 * SampleRate)
	samples := make([]float64, n)
	p1, p2 := 0.0, 0.0
	rng := uint32(0xFEEDBACC)
	lp := 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		p1 += (340 - 260*t) / SampleRate
		p2 += (680 - 520*t) / SampleRate
		rng = xorshift32(rng)
		white := float64(rng)/float64(math.MaxUint32)*2 - 1
		lp += 0.30 * (white - lp)
		val := 0.45*evalWave(waveSaw, p1) + 0.25*evalWave(waveTriangle, p2) + 0.40*lp
		samples[i] = val * envelopeAD(i, n, 0.02) * 0.56
	}
	return encodeStereoPCM(samples)
}

func synthBossRoar() []byte {
	n := int(0.55 * SampleRate)
	samples := make([]float64, n)
	p1, p2 := 0.0, 0.0
	rng := uint32(0xB0551234)
	lp := 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		vib := 10.0 * math.Sin(t*28.0)
		p1 += (95 - 35*t + vib) / SampleRate
		p2 += (142 - 50*t + vib*1.2) / SampleRate
		rng = xorshift32(rng)
		white := float64(rng)/float64(math.MaxUint32)*2 - 1
		lp += 0.14 * (white - lp)
		val := 0.55*evalWave(waveSaw, p1) + 0.35*evalWave(waveSquare, p2) + 0.35*lp
		samples[i] = val * envelopeAD(i, n, 0.12) * 0.58
	}
	return encodeStereoPCM(samples)
}

func synthBossPhase() []byte {
	n := int(0.40 * SampleRate)
	samples := make([]float64, n)
	p1, p2 := 0.0, 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		p1 += (180 + 380*t) / SampleRate
		p2 += (270 + 570*t) / SampleRate
		val := 0.55*evalWave(waveSaw, p1) + 0.45*evalWave(waveTriangle, p2)
		samples[i] = val * envelopeAD(i, n, 0.08) * 0.52
	}
	return encodeStereoPCM(samples)
}

func synthBossDefeat() []byte {
	n := int(0.65 * SampleRate)
	samples := make([]float64, n)
	freqs := []float64{261.63, 329.63, 392.00, 523.25, 659.25, 783.99}
	phases := make([]float64, len(freqs))
	rng := uint32(0xD00D5555)
	lp := 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		rng = xorshift32(rng)
		white := float64(rng)/float64(math.MaxUint32)*2 - 1
		lp += 0.12 * (white - lp)
		boom := lp * math.Exp(-t*5.0) * 0.55
		chime := 0.0
		for k, f := range freqs {
			entry := 0.08 + float64(k)*0.07
			if t < entry {
				continue
			}
			phases[k] += f / SampleRate
			loc := (t - entry) / (1.0 - entry)
			chime += evalWave(waveTriangle, phases[k]) * (1.0 - loc) * 0.25
		}
		samples[i] = (boom + chime) * 0.62
	}
	return encodeStereoPCM(samples)
}

func synthCrumble() []byte {
	n := int(0.20 * SampleRate)
	samples := make([]float64, n)
	rng := uint32(0x98765432)
	lp := 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		rng = xorshift32(rng)
		white := float64(rng)/float64(math.MaxUint32)*2 - 1
		lp += 0.28 * (white - lp)
		burst := 0.5 + 0.5*math.Sin(t*36)
		samples[i] = lp * burst * envelopeAD(i, n, 0.05) * 0.55
	}
	return encodeStereoPCM(samples)
}

func synthLavaDeath() []byte {
	n := int(0.48 * SampleRate)
	samples := make([]float64, n)
	phase := 0.0
	rng := uint32(0xFACEFEED)
	lp := 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		phase += (185 - 145*t) / SampleRate
		rng = xorshift32(rng)
		white := float64(rng)/float64(math.MaxUint32)*2 - 1
		lp += (0.18 + 0.25*(1-t)) * (white - lp)
		val := 0.65*evalWave(waveSine, phase) + 0.45*lp
		samples[i] = val * envelopeAD(i, n, 0.04) * 0.60
	}
	return encodeStereoPCM(samples)
}

func synthShieldBreak() []byte {
	n := int(0.24 * SampleRate)
	samples := make([]float64, n)
	p1, p2 := 0.0, 0.0
	rng := uint32(0x55AA55AA)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		p1 += (1150 - 700*t) / SampleRate
		p2 += (1620 - 950*t) / SampleRate
		rng = xorshift32(rng)
		spark := (float64(rng)/float64(math.MaxUint32)*2 - 1) * 0.25
		val := 0.45*evalWave(waveTriangle, p1) + 0.35*evalWave(waveSine, p2) + spark
		samples[i] = val * envelopeAD(i, n, 0.02) * 0.50
	}
	return encodeStereoPCM(samples)
}

func synthLavaRumble() []byte {
	n := int(0.32 * SampleRate)
	samples := make([]float64, n)
	phase := 0.0
	rng := uint32(0x0BADC0DE)
	lp := 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		phase += (58 + 14*math.Sin(t*math.Pi)) / SampleRate
		rng = xorshift32(rng)
		white := float64(rng)/float64(math.MaxUint32)*2 - 1
		lp += 0.05 * (white - lp)
		env := math.Sin(t * math.Pi)
		samples[i] = (0.6*evalWave(waveSine, phase) + 0.5*lp) * env * 0.40
	}
	return encodeStereoPCM(samples)
}

func xorshift32(x uint32) uint32 {
	x ^= x << 13
	x ^= x >> 17
	x ^= x << 5
	return x
}
