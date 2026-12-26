package physics

import (
	"image/color"
	"math"
	"math/rand"

	"the-babel-tower/internal/model"
)

// Compile-time check that Engine implements model.PhysicsEngine3D.
var _ model.PhysicsEngine3D = (*Engine)(nil)

// Engine implements 60Hz 3D parkour movement, jiggle springs, abilities,
// weapons/combat, interactables, rising lava, and exit portal detection.
type Engine struct {
	wallJumpLockNormal     model.Vec3
	wallJumpLockTimer      float64
	wallCoyoteTimer        float64
	wallCoyoteNormal       model.Vec3
	lastGrappleReleaseTime float64
	skyHookBoostTimer      float64
	prevJumpHeld           bool
	stepSoundAccum         float64
	lavaFreezeTimer        float64
	lastFloor              int
}

// NewEngine creates a new 3D physics engine instance.
func NewEngine() *Engine {
	return &Engine{
		lastGrappleReleaseTime: 10.0,
	}
}

// Step advances the entire 3D player physics, combat, interactable, jiggle, camera,
// rising lava, and exit portal simulation by dt seconds.
// Returns reachedExit = true when the player enters the unlocked ExitPortal3D.
func (e *Engine) Step(state *model.GameState3D, input model.InputState3D, items model.ItemSystem3D, rng *rand.Rand, dt float64) (reachedExit bool) {
	if state == nil || state.Room == nil || dt <= 0 {
		return false
	}
	if state.Phase != model.PhasePlaying || !state.Player.Alive {
		return false
	}
	if dt > 0.05 {
		dt = 0.05
	}
	if rng == nil {
		rng = rand.New(rand.NewSource(int64(state.TickCount) + 1337))
	}

	// Reset transient per-floor timers when advancing to a new floor.
	if state.FloorNumber != e.lastFloor {
		e.lastFloor = state.FloorNumber
		e.wallJumpLockTimer = 0
		e.wallCoyoteTimer = 0
		e.lastGrappleReleaseTime = 10.0
		e.skyHookBoostTimer = 0
		e.stepSoundAccum = 0
		e.lavaFreezeTimer = 0
		e.prevJumpHeld = false
	}

	room := state.Room
	room.ElapsedTime += dt
	room.ExitPortal.Pulse += dt * 3.2
	state.Stats.RunTimeSeconds += dt

	// Advance transient visuals & UI toasts.
	updateParticles(state, dt)
	updateDamageNumbers(state, dt)
	updateNotifications(state, dt)

	// Decay player & engine cooldowns.
	e.tickCooldowns(state, dt)

	// 1. Update platforms (moving platforms, crumbling blocks, platform jiggle springs).
	carriedDelta, carriedVel := e.updatePlatforms(state, dt)

	// 2. Player 3D parkour movement, abilities, and collision resolution.
	e.updatePlayerMovement(state, input, carriedDelta, carriedVel, dt)

	// 2b. Dynamic 3D obstacles (Pendulum, Sweeper, LaserGate, Updraft, Bumper).
	e.updateObstacles(state, dt)

	// 3. Weapons & Combat (melee arc sweep, ranged projectiles, lava ring-out bonus).
	e.updateCombat(state, input, items, rng, dt)

	// 4. Interactables (Chests, Slot Machines, Parkour Idols, Coins, ItemDrops).
	e.updateInteractablesAndPickups(state, input, items, rng, dt)

	// 5. Jiggle springs, 17-state ParkourAnimState machine, and 1st/3rd-person Camera3D.
	e.updateJiggleAndAnimation(state, input, dt)
	e.updateCamera(state, dt)

	// 6. Track altitude records.
	alt := state.CurrentAltitudeMeters()
	if alt > state.Stats.MaxAltitudeMeters {
		state.Stats.MaxAltitudeMeters = alt
	}
	if alt > state.Stats.BestAltitudeMeters {
		state.Stats.BestAltitudeMeters = alt
	}

	// 7. Update rising lava and check lava / HP elimination (with Thermal Shield & Phoenix save).
	e.updateLavaAndSurvival(state, dt)
	if !state.Player.Alive || state.Phase == model.PhaseGameOver {
		return false
	}

	// 8. Check Exit Portal completion.
	return e.checkExitPortal(state)
}

func (e *Engine) tickCooldowns(state *model.GameState3D, dt float64) {
	p := &state.Player

	if p.AttackCooldown > 0 {
		p.AttackCooldown = math.Max(0, p.AttackCooldown-dt)
	}
	if p.MeleeSwingTimer > 0 {
		p.MeleeSwingTimer = math.Max(0, p.MeleeSwingTimer-dt)
	}
	if p.InvulnTimer > 0 {
		p.InvulnTimer = math.Max(0, p.InvulnTimer-dt)
	}
	if p.KnockbackTimer > 0 {
		p.KnockbackTimer = math.Max(0, p.KnockbackTimer-dt)
	}
	if p.DashCooldown > 0 {
		p.DashCooldown = math.Max(0, p.DashCooldown-dt)
	}
	if p.Grapple.Cooldown > 0 {
		p.Grapple.Cooldown = math.Max(0, p.Grapple.Cooldown-dt)
	}
	if p.BlinkCooldown > 0 {
		p.BlinkCooldown = math.Max(0, p.BlinkCooldown-dt)
	}
	if p.LedgeCooldown > 0 {
		p.LedgeCooldown = math.Max(0, p.LedgeCooldown-dt)
	}
	if p.RecoilPitch > 0 {
		p.RecoilPitch = math.Max(0, p.RecoilPitch-dt*0.45)
	}

	if e.wallJumpLockTimer > 0 {
		e.wallJumpLockTimer = math.Max(0, e.wallJumpLockTimer-dt)
	}
	if e.wallCoyoteTimer > 0 {
		e.wallCoyoteTimer = math.Max(0, e.wallCoyoteTimer-dt)
	}
	if e.skyHookBoostTimer > 0 {
		e.skyHookBoostTimer = math.Max(0, e.skyHookBoostTimer-dt)
	}
	if e.lavaFreezeTimer > 0 {
		e.lavaFreezeTimer = math.Max(0, e.lavaFreezeTimer-dt)
	}
	e.lastGrappleReleaseTime += dt
}

func (e *Engine) updateLavaAndSurvival(state *model.GameState3D, dt float64) {
	room := state.Room
	p := &state.Player

	// Advance rising lava after grace period (unless frozen by Phoenix revive).
	if room.LavaGraceTimer > 0 {
		room.LavaGraceTimer = math.Max(0, room.LavaGraceTimer-dt)
	} else if e.lavaFreezeTimer <= 0 {
		baseSpd := room.LavaSpeed
		if baseSpd <= 0 {
			baseSpd = model.LavaSpeedForFloor(room.Floor)
			if room.IsBossFloor {
				baseSpd *= model.BossLavaSpeedMult
			}
		}

		// Respect LavaSlowMult (already combines items + IdolMod.LavaSpeedDelta via RecalculateStats).
		slowMult := p.Stats.LavaSlowMult
		if slowMult <= 0 {
			slowMult = 1.0
		}
		slowMult = model.Clamp(slowMult, model.MinLavaSlowMult, model.MaxLavaSlowMult)

		effSpd := baseSpd * slowMult

		// Gentle dynamic rubber-band catch-up if player climbs far ahead of lava.
		gap := p.Pos.Y - room.LavaY
		if gap > model.LavaRubberBandDist {
			catchup := 1.0 + model.Clamp((gap-model.LavaRubberBandDist)/24.0, 0.0, 1.0)*(model.LavaRubberBandMult-1.0)
			effSpd *= catchup
		}

		room.LavaY += effSpd * dt

		// Boss Floor Arena Cap: don't flood the upper boss arena while boss is active
		// (Boss 80 still surges temporarily via Boss.LavaPulseOffset!).
		if room.IsBossFloor && room.Boss != nil && room.Boss.Active && !room.Boss.Defeated {
			const bossArenaLavaCap = 6.0
			if room.LavaY > bossArenaLavaCap {
				room.LavaY = bossArenaLavaCap
			}
		}
	}

	// Check HP death first (e.g. enemy/boss damage).
	if p.HP <= 0 {
		if e.tryPhoenixRevive(state) {
			return
		}
		p.Alive = false
		p.HP = 0
		state.Phase = model.PhaseGameOver
		if state.Stats.DeathCauseIT == "" {
			state.Stats.DeathCauseIT = "Sconfitto nella Torre"
		}
		state.QueueSound(model.SoundLavaDeath)
		return
	}

	// Check lava contact (using EffectiveLavaY which includes Boss.LavaPulseOffset).
	effLavaY := room.EffectiveLavaY()
	if p.Pos.Y <= effLavaY-0.10 && p.InvulnTimer <= 0 {
		// 1. Thermal Shield (1/floor rescue launch + invuln).
		if p.ShieldCharges > 0 {
			p.ShieldCharges--
			p.Pos.Y = effLavaY + 0.65
			p.Vel.Y = 20.5
			p.Grounded = false
			p.StandingPlatID = -1
			p.InvulnTimer = 1.60
			p.ViewJiggle.AddImpulse(model.Vec3{Y: 4.5})
			state.TriggerShake(0.28, 0.28)
			spawnBurstParticles(state, p.Pos, color.RGBA{R: 80, G: 215, B: 255, A: 255}, 18, 7.5)
			state.QueueSound(model.SoundShieldBreak)
			state.AddNotification(model.Notification{
				Title:    "SCUDO TERMICO ATTIVATO!",
				Subtitle: "Salvato dalla lava!",
				Color:    color.RGBA{R: 80, G: 215, B: 255, A: 255},
				MaxTimer: 2.8,
			})
			return
		}

		// 2. Phoenix Revive (1/run full heal + push lava -18m).
		if e.tryPhoenixRevive(state) {
			return
		}

		// 3. Instant Lava Elimination.
		p.Alive = false
		p.HP = 0
		state.Phase = model.PhaseGameOver
		state.Stats.DeathCauseIT = "Inghiottito dalla Lava"
		state.TriggerShake(0.35, 0.30)
		spawnBurstParticles(state, p.Pos, color.RGBA{R: 255, G: 90, B: 25, A: 255}, 20, 8.0)
		state.QueueSound(model.SoundLavaDeath)
	}
}

func (e *Engine) tryPhoenixRevive(state *model.GameState3D) bool {
	p := &state.Player
	room := state.Room
	if p.Stats.PhoenixRevives <= 0 || p.PhoenixUsed {
		return false
	}
	p.PhoenixUsed = true
	if p.MaxHP <= 0 {
		p.MaxHP = model.BaseMaxHP
	}
	p.HP = p.MaxHP
	p.Alive = true
	p.InvulnTimer = 2.60
	p.Vel.Y = 18.0
	p.Grounded = false
	p.StandingPlatID = -1
	if room != nil {
		room.LavaY -= 18.0
		if p.Pos.Y < room.EffectiveLavaY()+2.0 {
			p.Pos.Y = room.EffectiveLavaY() + 2.5
		}
		// Stun nearby enemies in fiery rebirth shockwave.
		for i := range room.Enemies {
			if room.Enemies[i].Alive {
				room.Enemies[i].State = model.EnemyStunned
				room.Enemies[i].StunTimer = 4.0
			}
		}
	}
	e.lavaFreezeTimer = 6.0
	state.TriggerShake(0.40, 0.32)
	spawnBurstParticles(state, p.Pos.Add(model.Vec3{Y: 1.0}), color.RGBA{R: 255, G: 175, B: 40, A: 255}, 24, 8.5)
	state.QueueSound(model.SoundSynergyUnlock)
	state.AddNotification(model.Notification{
		Title:    "CUORE DELLA FENICE!",
		Subtitle: "Risorto dalle fiamme — Lava respinta!",
		Color:    color.RGBA{R: 255, G: 195, B: 45, A: 255},
		MaxTimer: 3.8,
	})
	return true
}

func (e *Engine) checkExitPortal(state *model.GameState3D) bool {
	room := state.Room
	p := &state.Player
	if room == nil || room.ExitPortal.Locked {
		return false
	}

	portalR := room.ExitPortal.Radius
	if portalR <= 0 {
		portalR = 1.8
	}
	playerCenter := p.Pos.Add(model.Vec3{Y: p.Height * 0.5})
	portalPos := room.ExitPortal.Pos
	hitDist := portalR + playerRadius(p)

	if playerCenter.Dist(portalPos) <= hitDist || p.Pos.Dist(portalPos) <= hitDist {
		if state.FloorNumber >= model.TotalFloors {
			state.Phase = model.PhaseVictory
			state.QueueSound(model.SoundVictory)
		} else {
			state.QueueSound(model.SoundFloorClear)
		}
		return true
	}
	return false
}

func spawnBurstParticles(state *model.GameState3D, origin model.Vec3, col color.RGBA, count int, speed float64) {
	if state == nil || count <= 0 {
		return
	}
	for i := 0; i < count; i++ {
		ang := float64(i) * (2.0 * math.Pi / float64(count))
		elev := 0.25 + 0.55*math.Abs(math.Sin(ang*1.7))
		vel := model.Vec3{
			X: math.Cos(ang) * speed * (0.65 + 0.35*math.Cos(ang*2.3)),
			Y: elev * speed,
			Z: math.Sin(ang) * speed * (0.65 + 0.35*math.Sin(ang*2.1)),
		}
		state.SpawnParticle(model.Particle3D{
			Pos:     origin,
			Vel:     vel,
			Size:    0.16,
			Color:   col,
			Life:    0.42,
			MaxLife: 0.42,
			Gravity: 14.0,
		})
	}
}

func updateParticles(state *model.GameState3D, dt float64) {
	n := 0
	for i := range state.Particles {
		pt := state.Particles[i]
		pt.Life -= dt
		if pt.Life <= 0 {
			continue
		}
		pt.Vel.Y -= pt.Gravity * dt
		pt.Pos = pt.Pos.Add(pt.Vel.Scale(dt))
		state.Particles[n] = pt
		n++
	}
	state.Particles = state.Particles[:n]
}

func updateDamageNumbers(state *model.GameState3D, dt float64) {
	n := 0
	for i := range state.DamageNumbers {
		dn := state.DamageNumbers[i]
		dn.Life -= dt
		if dn.Life <= 0 {
			continue
		}
		dn.Pos = dn.Pos.Add(dn.Vel.Scale(dt))
		dn.Vel.Y *= math.Exp(-2.2 * dt)
		state.DamageNumbers[n] = dn
		n++
	}
	state.DamageNumbers = state.DamageNumbers[:n]
}

func updateNotifications(state *model.GameState3D, dt float64) {
	n := 0
	for i := range state.Notifications {
		nf := state.Notifications[i]
		nf.Timer -= dt
		if nf.Timer <= 0 {
			continue
		}
		state.Notifications[n] = nf
		n++
	}
	state.Notifications = state.Notifications[:n]
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
