package physics

import (
	"fmt"
	"image/color"
	"math"

	"the-babel-tower/internal/model"
)

// updateActiveAbilities handles 3D Grappling Hook, 3D Air-Dash, and 3D Blink.
// Returns true when an active ability (Grapple or Air-Dash) directly drives player velocity this tick.
func (e *Engine) updateActiveAbilities(state *model.GameState3D, input model.InputState3D, dt float64) bool {
	p := &state.Player

	// --- 1. 3D Grappling Hook (Rampino) ---
	if p.Stats.HasGrapple {
		if input.GrapplePressed {
			if p.Grapple.Active && p.Grapple.Attached {
				e.releaseGrapple(state, true)
			} else if p.Grapple.Cooldown <= 0 {
				e.fireGrapple(state)
			}
		}

		if p.Grapple.Active && p.Grapple.Attached {
			// Allow Jump or releasing Grapple button after a brief minimum pull to slingshot off.
			if input.JumpPressed || (!input.GrappleHeld && p.Grapple.Timer > 0.18) {
				p.JumpBufferTimer = 0
				e.releaseGrapple(state, true)
			} else {
				e.stepGrapple(state, input, dt)
				return true
			}
		}
	}

	// --- 2. 3D Air-Dash & Blink ---
	if input.DashPressed {
		// If player has Blink (and either no AirDash or currently grounded / AirDash on cooldown), Blink!
		if p.Stats.HasBlink && p.BlinkCooldown <= 0 && (!p.Stats.HasAirDash || p.Grounded || p.DashCooldown > 0) {
			e.executeBlink(state)
		} else if p.Stats.HasAirDash && p.DashCooldown <= 0 && p.DashTimer <= 0 {
			e.startAirDash(state, input)
		}
	}

	if p.DashTimer > 0 {
		p.DashTimer -= dt
		dashSpd := model.BaseAirDashSpeed * p.Stats.MoveSpeedMult
		if p.Stats.SynWindWalker {
			dashSpd *= 1.25
		}
		if e.lastGrappleReleaseTime <= 0.45 && p.Stats.SynLightningPull {
			dashSpd *= 1.35
		}
		p.Vel = p.DashDir.Scale(dashSpd)
		if p.DashTimer <= 0 {
			p.DashTimer = 0
			p.Vel = p.Vel.Scale(0.68)
		}
		return true
	}

	return false
}

// fireGrapple casts a 3D ray along ForwardFromYawPitch against enemies, boss, platforms, and shaft walls.
func (e *Engine) fireGrapple(state *model.GameState3D) {
	p := &state.Player
	room := state.Room
	if room == nil {
		return
	}

	origin := p.EyePos()
	aimDir := model.ForwardFromYawPitch(p.Yaw, p.Pitch).Normalize()
	maxRange := model.BaseGrappleRange * p.Stats.GrappleRangeMult
	if maxRange <= 0 {
		maxRange = model.BaseGrappleRange
	}

	state.QueueSound(model.SoundGrappleFire)

	bestDist := maxRange + 1.0
	var anchor model.Vec3
	attachedEnemyID := -1
	found := false

	// Check alive enemies first (generous lock-on radius for aerial combat fluidity).
	for i := range room.Enemies {
		en := &room.Enemies[i]
		if !en.Alive {
			continue
		}
		center := en.Pos.Add(model.Vec3{Y: en.Height * 0.55})
		toEn := center.Sub(origin)
		proj := toEn.Dot(aimDir)
		if proj <= 0.5 || proj > maxRange || proj >= bestDist {
			continue
		}
		closestOnRay := origin.Add(aimDir.Scale(proj))
		perpDist := center.Dist(closestOnRay)
		if perpDist <= en.Radius+0.75 {
			bestDist = proj
			anchor = center
			attachedEnemyID = en.ID
			found = true
		}
	}

	// Check active Boss.
	if room.Boss != nil && room.Boss.Active && !room.Boss.Defeated {
		b := room.Boss
		center := b.Pos.Add(model.Vec3{Y: b.Height * 0.55})
		toB := center.Sub(origin)
		proj := toB.Dot(aimDir)
		if proj > 0.5 && proj <= maxRange && proj < bestDist {
			closestOnRay := origin.Add(aimDir.Scale(proj))
			if center.Dist(closestOnRay) <= b.Radius+0.90 {
				bestDist = proj
				anchor = center
				attachedEnemyID = -2 // sentinel for Boss
				found = true
			}
		}
	}

	// Check world geometry (platforms & shaft walls).
	worldHit := raycastWorld(room, origin, aimDir, maxRange)
	if worldHit.hit && worldHit.dist < bestDist {
		bestDist = worldHit.dist
		anchor = worldHit.point
		attachedEnemyID = -1
		found = true
	}

	if !found {
		return
	}

	p.Grapple.Active = true
	p.Grapple.Attached = true
	p.Grapple.Anchor = anchor
	p.Grapple.Timer = 0
	p.Grapple.AttachedEnemyID = attachedEnemyID
	p.Grounded = false
	p.StandingPlatID = -1
	p.Sliding = false
	p.WallRunning = false
	p.WallClimbing = false
	p.ParachuteOpen = false

	p.WeaponJiggle.AddImpulse(model.Vec3{Z: -2.6, Y: 1.2})
	p.ViewJiggle.AddImpulse(model.Vec3{Z: -1.4})
	spawnBurstParticles(state, anchor, color.RGBA{R: 255, G: 215, B: 85, A: 255}, 8, 4.0)
	state.QueueSoundAt(model.SoundGrappleAttach, anchor, 1.0, 1.0)
}

func (e *Engine) stepGrapple(state *model.GameState3D, input model.InputState3D, dt float64) {
	p := &state.Player
	room := state.Room
	p.Grapple.Timer += dt

	// Track moving enemy/boss anchor if attached to a combat target.
	if p.Grapple.AttachedEnemyID >= 0 && room != nil {
		for i := range room.Enemies {
			if room.Enemies[i].ID == p.Grapple.AttachedEnemyID {
				if !room.Enemies[i].Alive {
					e.releaseGrapple(state, true)
					return
				}
				p.Grapple.Anchor = room.Enemies[i].Pos.Add(model.Vec3{Y: room.Enemies[i].Height * 0.55})
				break
			}
		}
	} else if p.Grapple.AttachedEnemyID == -2 && room != nil && room.Boss != nil && room.Boss.Active {
		p.Grapple.Anchor = room.Boss.Pos.Add(model.Vec3{Y: room.Boss.Height * 0.55})
	}

	playerCenter := p.Pos.Add(model.Vec3{Y: p.Height * 0.55})
	toAnchor := p.Grapple.Anchor.Sub(playerCenter)
	dist := toAnchor.Len()

	// Auto-release on reaching anchor or max grapple duration.
	if dist <= 1.85 || p.Grapple.Timer >= 1.65 {
		// If we grappled an enemy, stun it and vault above it!
		if p.Grapple.AttachedEnemyID >= 0 && room != nil {
			for i := range room.Enemies {
				en := &room.Enemies[i]
				if en.ID == p.Grapple.AttachedEnemyID && en.Alive {
					en.State = model.EnemyStunned
					en.StunTimer = 2.5
					en.Jiggle.AddImpulse(model.Vec3{Y: -4.0})
					state.QueueSoundAt(model.SoundEnemyStun, en.Pos, 0.9, 1.0)
					break
				}
			}
		}
		e.releaseGrapple(state, true)
		return
	}

	pullDir := toAnchor.Scale(1.0 / dist)
	pullSpeed := model.BaseGrappleSpeed
	if p.Stats.SynLightningPull {
		pullSpeed *= 1.25
	}
	pullAccel := pullSpeed * 2.1

	// Hybrid reel-in + lateral pendulum swing steering.
	right := model.RightFromYaw(p.Yaw)
	swingForce := right.Scale(input.MoveRight * 15.0)
	p.Vel = p.Vel.Add(pullDir.Scale(pullAccel * dt)).Add(swingForce.Scale(dt))
	p.Vel = p.Vel.ClampLen(pullSpeed)
}

func (e *Engine) releaseGrapple(state *model.GameState3D, slingshot bool) {
	p := &state.Player
	p.Grapple.Active = false
	p.Grapple.Attached = false
	p.Grapple.Timer = 0
	p.Grapple.AttachedEnemyID = -1
	p.Grapple.Cooldown = model.BaseGrappleCooldown * p.Stats.CooldownMult
	e.lastGrappleReleaseTime = 0

	if slingshot {
		p.Vel = p.Vel.Scale(0.90)
		p.Vel.Y = math.Max(p.Vel.Y+4.5, 6.5)
		p.ViewJiggle.AddImpulse(model.Vec3{Y: 1.8})
	}
}

func (e *Engine) startAirDash(state *model.GameState3D, input model.InputState3D) {
	p := &state.Player
	fwd := model.ForwardFromYawPitch(p.Yaw, p.Pitch)
	right := model.RightFromYaw(p.Yaw)

	dir := fwd.Scale(input.MoveForward).Add(right.Scale(input.MoveRight))
	if dir.LenSq() < 1e-4 {
		dir = fwd
	} else {
		dir = dir.Normalize()
	}

	p.DashDir = dir
	p.DashTimer = model.BaseAirDashDuration
	p.DashCooldown = model.BaseAirDashCooldown * p.Stats.CooldownMult
	p.Grounded = false
	p.StandingPlatID = -1
	p.WallRunning = false
	p.WallClimbing = false
	p.ParachuteOpen = false

	// Lightning Pull synergy: air-dash resets grapple cooldown!
	if p.Stats.SynLightningPull {
		p.Grapple.Cooldown = 0
	}

	p.ViewJiggle.AddImpulse(dir.Scale(-2.2))
	p.BodyJiggle.AddImpulse(dir.Scale(3.0))
	spawnBurstParticles(state, p.Pos.Add(model.Vec3{Y: 1.0}), color.RGBA{R: 120, G: 225, B: 255, A: 255}, 10, 5.0)
	state.QueueSound(model.SoundDash)
}

func (e *Engine) executeBlink(state *model.GameState3D) {
	p := &state.Player
	room := state.Room
	if room == nil {
		return
	}

	origin := p.EyePos()
	dir := model.ForwardFromYawPitch(p.Yaw, p.Pitch).Normalize()
	dist := model.BaseBlinkDist

	hit := raycastWorld(room, origin, dir, dist)
	if hit.hit {
		dist = math.Max(0.2, hit.dist-playerRadius(p)-0.35)
	}

	dest := p.Pos.Add(dir.Scale(dist))
	halfW := roomHalfWidth(room) - playerRadius(p)
	maxH := roomHeight(room) - playerActiveHeight(p)
	dest.X = model.Clamp(dest.X, -halfW, halfW)
	dest.Z = model.Clamp(dest.Z, -halfW, halfW)
	dest.Y = model.Clamp(dest.Y, room.EffectiveLavaY()+0.5, maxH)

	spawnBurstParticles(state, p.Pos.Add(model.Vec3{Y: 1.0}), color.RGBA{R: 210, G: 130, B: 255, A: 255}, 10, 4.5)
	p.Pos = dest
	p.Vel.Y = math.Max(p.Vel.Y, 2.5)
	p.Grounded = false
	p.StandingPlatID = -1
	p.InvulnTimer = math.Max(p.InvulnTimer, 0.35)
	p.BlinkCooldown = model.BaseBlinkCooldown * p.Stats.CooldownMult
	// Restore 1 air jump on Blink when player has extra jumps (Passi nell'Etere synergy / mobility reward).
	if p.Stats.ExtraJumps > 0 && p.JumpsRemaining < p.Stats.ExtraJumps {
		p.JumpsRemaining++
	}
	p.ViewJiggle.AddImpulse(model.Vec3{Z: -2.0})
	spawnBurstParticles(state, p.Pos.Add(model.Vec3{Y: 1.0}), color.RGBA{R: 230, G: 170, B: 255, A: 255}, 10, 4.5)
	state.QueueSound(model.SoundBlink)
}

// updateAirborneGadgets applies 3D Jetpack thrust and 3D Parachute glide + lava thermal updrafts.
func (e *Engine) updateAirborneGadgets(state *model.GameState3D, input model.InputState3D, fwdHoriz model.Vec3, dt float64) {
	p := &state.Player
	room := state.Room

	// --- 1. Jetpack (Propulsori) ---
	usingJetpack := false
	if p.Stats.HasJetpack && input.JumpHeld && p.JetpackFuel > 0 && p.JumpsRemaining <= 0 {
		// If player also has Parachute and is gliding with SynRocketGlider, keep parachute open + slower fuel drain.
		drainMult := 1.0
		if p.Stats.SynRocketGlider {
			drainMult = 0.55
			p.Vel.X += fwdHoriz.X * 8.0 * dt
			p.Vel.Z += fwdHoriz.Z * 8.0 * dt
		}
		p.JetpackFuel = math.Max(0, p.JetpackFuel-dt*drainMult)
		p.Vel.Y += model.BaseJetpackThrust * dt
		if p.Vel.Y > 13.5 {
			p.Vel.Y = 13.5
		}
		usingJetpack = true
		if state.TickCount%3 == 0 {
			state.SpawnParticle(model.Particle3D{
				Pos:     p.Pos.Add(model.Vec3{Y: 0.35}),
				Vel:     model.Vec3{X: -p.Vel.X * 0.2, Y: -5.5, Z: -p.Vel.Z * 0.2},
				Size:    0.22,
				Color:   color.RGBA{R: 255, G: 170, B: 60, A: 255},
				Life:    0.25,
				MaxLife: 0.25,
				Gravity: 2.0,
			})
		}
		if state.TickCount%12 == 0 {
			state.QueueSound(model.SoundJetpackThrust)
		}
	}

	// --- 2. 3D Parachute (Paracadute) + Lava Thermal Updrafts ---
	if p.Stats.HasParachute && input.JumpHeld && !usingJetpack && (p.Vel.Y < -0.5 || p.ParachuteOpen) {
		if !p.ParachuteOpen {
			p.ParachuteOpen = true
			state.QueueSound(model.SoundParachuteOpen)
			p.ViewJiggle.AddImpulse(model.Vec3{Y: 2.2})

			// SkyHook synergy: opening parachute right after grapple release gives horizontal turbo-glide + CD reset!
			if p.Stats.SynSkyHook && e.lastGrappleReleaseTime <= 0.45 {
				e.skyHookBoostTimer = 1.30
				p.Vel.X *= 1.35
				p.Vel.Z *= 1.35
				p.Vel.Y = math.Max(p.Vel.Y, 4.2)
				p.Grapple.Cooldown = 0
			}
		}

		distToLava := 1000.0
		if room != nil {
			distToLava = p.Pos.Y - room.EffectiveLavaY()
		}

		// Thermal Glide synergy (Correnti Termiche): rising lava heat actively lifts player UP!
		if p.Stats.ParachuteUpdraft && distToLava <= 18.0 {
			const updraftTarget = 5.2
			p.Vel.Y = model.LerpFloat(p.Vel.Y, updraftTarget, model.Clamp(dt*6.0, 0, 1))
			if p.Vel.Y < 2.2 {
				p.Vel.Y += 22.0 * dt
			}
			if state.TickCount%4 == 0 {
				state.SpawnParticle(model.Particle3D{
					Pos:     p.Pos.Add(model.Vec3{Y: -0.2}),
					Vel:     model.Vec3{Y: 6.5},
					Size:    0.18,
					Color:   color.RGBA{R: 255, G: 150, B: 45, A: 255},
					Life:    0.35,
					MaxLife: 0.35,
				})
			}
		} else if distToLava <= 12.0 {
			// Base thermal cushion near lava softens descent to -1.4 m/s.
			if p.Vel.Y < -1.4 {
				p.Vel.Y = -1.4
			}
		} else {
			if p.Vel.Y < -model.BaseParachuteFallSpeed {
				p.Vel.Y = -model.BaseParachuteFallSpeed
			}
		}
	} else if !input.JumpHeld || usingJetpack {
		p.ParachuteOpen = false
	}
}

// triggerLandingShockwave emits a 3D radial stun + knockback wave on hard landings (HasShockwave / SynMeteorSlam).
func (e *Engine) triggerLandingShockwave(state *model.GameState3D, impactSpeed float64) {
	room := state.Room
	p := &state.Player
	if room == nil {
		return
	}

	radius := 5.0
	dmg := 42.0 * p.Stats.DamageMult
	kb := 16.0
	if p.Stats.SynMeteorSlam {
		radius = 6.8
		dmg = 62.0 * p.Stats.DamageMult
		kb = 22.0
		p.DashCooldown = 0
	}

	state.TriggerShake(0.22, 0.25)
	spawnBurstParticles(state, p.Pos.Add(model.Vec3{Y: 0.2}), color.RGBA{R: 255, G: 195, B: 75, A: 255}, 14, 7.0)

	for i := range room.Enemies {
		en := &room.Enemies[i]
		if !en.Alive {
			continue
		}
		d := en.Pos.Dist(p.Pos)
		if d > radius {
			continue
		}
		dir := en.Pos.Sub(p.Pos).Horizontal()
		if dir.LenSq() < 1e-6 {
			dir = model.ForwardFromYaw(p.Yaw)
		} else {
			dir = dir.Normalize()
		}
		e.damageEnemy(state, en, dmg, dir.Scale(kb).Add(model.Vec3{Y: 6.5}), false)
		if en.Alive {
			en.State = model.EnemyStunned
			en.StunTimer = 2.5
		}
	}

	if room.Boss != nil && room.Boss.Active && !room.Boss.Defeated {
		if room.Boss.Pos.Dist(p.Pos) <= radius+room.Boss.Radius {
			e.damageBoss(state, room.Boss, dmg, false)
		}
	}

	state.SpawnDamageNumber(model.DamageNumber3D{
		Pos:   p.Pos.Add(model.Vec3{Y: 1.8}),
		Vel:   model.Vec3{Y: 2.2},
		Text:  fmt.Sprintf("ONDA! (%.0fm/s)", impactSpeed),
		Color: color.RGBA{R: 255, G: 215, B: 70, A: 255},
	})
}
