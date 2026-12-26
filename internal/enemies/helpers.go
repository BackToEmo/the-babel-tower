package enemies

import (
	"fmt"
	"image/color"
	"math"

	"the-babel-tower/internal/model"
)

const (
	defaultInvulnDuration   = 0.55
	defaultKnockbackTimer   = 0.28
	aegisCounterRadius      = 6.5
	aegisCounterStunDur     = 3.0
	aegisCounterKnockback   = 14.0
	bulwarkFrontalDotThresh = 0.35
	bulwarkFrontalDmgMult   = 0.25
	bulwarkFrontalKBMult    = 0.40
)

// enemyBaseSpec holds the base (Floor 1) combat and geometry parameters for an EnemyType.
type enemyBaseSpec struct {
	BaseHP       float64
	BaseCoins    int
	BaseDamage   float64
	KnockbackPow float64
	Radius       float64
	Height       float64
}

// floorProgress returns a normalized 0.0 (Floor 1) to 1.0 (Floor 100) difficulty progression factor.
func floorProgress(floor int) float64 {
	if floor <= 1 {
		return 0.0
	}
	if floor >= model.TotalFloors {
		return 1.0
	}
	return float64(floor-1) / float64(model.TotalFloors-1)
}

// scaleByFloor linearly interpolates a combat pacing parameter from Floor 1 (early) to Floor 100 (late).
func scaleByFloor(early, late float64, floor int) float64 {
	return model.LerpFloat(early, late, floorProgress(floor))
}

// knockbackFloorScale returns a gentler knockback multiplier on early floors (0.62x on Floor 1)
// scaling smoothly up to a genuine lava-shove threat on late floors (1.15x on Floor 100).
func knockbackFloorScale(floor int) float64 {
	return scaleByFloor(0.62, 1.15, floor)
}

// downBiasFloorScale scales downward knockback bias gently on early floors (0.55x on Floor 1)
// up to full lava-dunk pressure on late floors (1.10x on Floor 100).
func downBiasFloorScale(floor int) float64 {
	return scaleByFloor(0.55, 1.10, floor)
}

// enemyMoveScale scales enemy movement/charge speed gently from 0.80x (Floor 1) to 1.10x (Floor 100).
func enemyMoveScale(floor int) float64 {
	return scaleByFloor(0.80, 1.10, floor)
}

// effectiveRoomHalfWidth returns the room's active half-width, defaulting to model.RoomHalfWidth (24.0m).
func effectiveRoomHalfWidth(room *model.FloorRoom3D) float64 {
	if room != nil && room.HalfWidth > 0 {
		return room.HalfWidth
	}
	return model.RoomHalfWidth
}

func specForEnemyType(et model.EnemyType) enemyBaseSpec {
	switch et {
	case model.EnemyCharger:
		return enemyBaseSpec{
			BaseHP:       55,
			BaseCoins:    10,
			BaseDamage:   14,
			KnockbackPow: 14.5,
			Radius:       0.58,
			Height:       1.55,
		}
	case model.EnemyCrusher:
		return enemyBaseSpec{
			BaseHP:       110,
			BaseCoins:    18,
			BaseDamage:   22,
			KnockbackPow: 15.5,
			Radius:       0.78,
			Height:       2.15,
		}
	case model.EnemyBulwark:
		return enemyBaseSpec{
			BaseHP:       135,
			BaseCoins:    22,
			BaseDamage:   18,
			KnockbackPow: 17.5,
			Radius:       0.72,
			Height:       2.00,
		}
	case model.EnemyWindImp:
		return enemyBaseSpec{
			BaseHP:       45,
			BaseCoins:    12,
			BaseDamage:   8,
			KnockbackPow: 15.5,
			Radius:       0.50,
			Height:       1.10,
		}
	case model.EnemyDrone:
		return enemyBaseSpec{
			BaseHP:       65,
			BaseCoins:    15,
			BaseDamage:   16,
			KnockbackPow: 13.0,
			Radius:       0.55,
			Height:       1.15,
		}
	case model.EnemyWraith:
		return enemyBaseSpec{
			BaseHP:       95,
			BaseCoins:    24,
			BaseDamage:   12,
			KnockbackPow: 11.0,
			Radius:       0.62,
			Height:       1.65,
		}
	default:
		return enemyBaseSpec{
			BaseHP:       55,
			BaseCoins:    10,
			BaseDamage:   12,
			KnockbackPow: 12.0,
			Radius:       0.55,
			Height:       1.50,
		}
	}
}

// NewEnemyForFloor constructs a fully initialized 3D enemy scaled for the given floor (1..100).
func NewEnemyForFloor(id int, et model.EnemyType, floor int, pos model.Vec3, platID int) model.Enemy3D {
	if floor < 1 {
		floor = 1
	}
	spec := specForEnemyType(et)
	hpScale := 1.0 + 0.045*float64(floor-1)
	dmgScale := 1.0 + 0.015*float64(floor-1)
	coinScale := 1.0 + 0.04*float64(floor-1)
	kbScale := knockbackFloorScale(floor)

	maxHP := math.Round(spec.BaseHP * hpScale)
	coins := int(math.Round(float64(spec.BaseCoins) * coinScale))
	if coins < 1 {
		coins = 1
	}

	flying := et.IsFlying()
	if flying {
		platID = -1
	}

	return model.Enemy3D{
		ID:           id,
		Type:         et,
		Flying:       flying,
		Pos:          pos,
		HomePos:      pos,
		Radius:       spec.Radius,
		Height:       spec.Height,
		HP:           maxHP,
		MaxHP:        maxHP,
		State:        model.EnemyPatrol,
		KnockbackPow: math.Round(spec.KnockbackPow*kbScale*10) / 10,
		Damage:       math.Round(spec.BaseDamage*dmgScale*10) / 10,
		Alive:        true,
		PlatformID:   platID,
		Jiggle:       model.NewJiggleSpring(160.0, 8.0, 0.38),
		CoinReward:   coins,
	}
}

// ensureEnemyDefaults populates any zeroed dimensions, stats, or springs on an externally spawned Enemy3D.
func ensureEnemyDefaults(state *model.GameState3D, e *model.Enemy3D, floor int) {
	if e.ID <= 0 {
		e.ID = state.AllocID()
	}
	e.Flying = e.Type.IsFlying()
	if e.Flying {
		e.PlatformID = -1
	}

	spec := specForEnemyType(e.Type)
	if floor < 1 {
		floor = 1
	}
	if e.Radius <= 0 {
		e.Radius = spec.Radius
	}
	if e.Height <= 0 {
		e.Height = spec.Height
	}
	if e.MaxHP <= 0 {
		hpScale := 1.0 + 0.045*float64(floor-1)
		e.MaxHP = math.Round(spec.BaseHP * hpScale)
		if e.HP <= 0 {
			e.HP = e.MaxHP
		}
	}
	if e.Damage <= 0 {
		dmgScale := 1.0 + 0.015*float64(floor-1)
		e.Damage = math.Round(spec.BaseDamage*dmgScale*10) / 10
	}
	if e.KnockbackPow <= 0 {
		e.KnockbackPow = math.Round(spec.KnockbackPow*knockbackFloorScale(floor)*10) / 10
	}
	if e.CoinReward <= 0 {
		coinScale := 1.0 + 0.04*float64(floor-1)
		e.CoinReward = int(math.Round(float64(spec.BaseCoins) * coinScale))
		if e.CoinReward < 1 {
			e.CoinReward = 1
		}
	}
	if e.Jiggle.Stiffness <= 0 {
		e.Jiggle = model.NewJiggleSpring(160.0, 8.0, 0.38)
	}
	if e.HomePos.ApproxZero() && !e.Pos.ApproxZero() {
		e.HomePos = e.Pos
	}
}

// yawToward computes the right-handed Y-up yaw (0 faces -Z, +clockwise from +Y)
// pointing from origin toward target in the XZ plane.
func yawToward(origin, target model.Vec3) float64 {
	dx := target.X - origin.X
	dz := target.Z - origin.Z
	if dx*dx+dz*dz < 1e-10 {
		return 0
	}
	return math.Atan2(dx, -dz)
}

// turnYawToward rotates current yaw toward targetYaw by at most maxDelta radians.
func turnYawToward(current, targetYaw, maxDelta float64) float64 {
	diff := model.WrapAngle(targetYaw - current)
	if math.Abs(diff) <= maxDelta {
		return model.WrapAngle(targetYaw)
	}
	if diff > 0 {
		return model.WrapAngle(current + maxDelta)
	}
	return model.WrapAngle(current - maxDelta)
}

// enemyTimeScale returns the simulation speed multiplier for enemies/bosses,
// factoring in the player's Time Dilator item (18% slow per stack, floor 0.55x).
func enemyTimeScale(player *model.Player3D) float64 {
	if player == nil || player.Inventory == nil {
		return 1.0
	}
	stacks := player.Inventory[model.ItemTimeDilator]
	if stacks <= 0 {
		return 1.0
	}
	scale := 1.0 - 0.18*float64(stacks)
	if scale < 0.55 {
		scale = 0.55
	}
	return scale
}

// IsFrontalShieldHit reports whether an attack originating from hitOrigin strikes the
// armored frontal shield of an active (non-stunned) EnemyBulwark.
func IsFrontalShieldHit(e *model.Enemy3D, hitOrigin model.Vec3) bool {
	if e == nil || e.Type != model.EnemyBulwark || e.State == model.EnemyStunned || !e.Alive {
		return false
	}
	toAttacker := hitOrigin.Sub(e.Pos).Horizontal()
	if toAttacker.LenSq() < 1e-8 {
		return false
	}
	fwd := model.ForwardFromYaw(e.Yaw)
	return fwd.Dot(toAttacker.Normalize()) > bulwarkFrontalDotThresh
}

// ApplyEnemyDamage applies player damage and 3D knockback to an enemy, honoring EnemyBulwark's
// frontal shield (reduced damage unless flanked, stunned, or shattered by a shield-breaking weapon).
// Returns the actual HP damage dealt.
func ApplyEnemyDamage(state *model.GameState3D, e *model.Enemy3D, rawDamage float64, knockback model.Vec3, hitOrigin model.Vec3, breaksShield bool) float64 {
	if state == nil || e == nil || !e.Alive || rawDamage <= 0 {
		return 0
	}

	dmg := rawDamage
	kb := knockback
	shieldBlocked := IsFrontalShieldHit(e, hitOrigin)

	if shieldBlocked {
		if breaksShield {
			// Heavy shield-breaker (e.g., Gravity Hammer) shatters the Bulwark's guard and stuns it.
			e.State = model.EnemyStunned
			e.StunTimer = 2.2
			e.StateTimer = 2.2
			e.Jiggle.AddImpulse(model.Vec3{X: 0, Y: -6.5, Z: 0})
			state.QueueSoundAt(model.SoundShieldBreak, e.Pos, 1.0, 0.9)
			state.QueueSoundAt(model.SoundEnemyStun, e.Pos, 0.9, 1.0)
			spawnBurstParticles(state, e.Pos.Add(model.Vec3{Y: e.Height * 0.6}), 10, color.RGBA{R: 80, G: 220, B: 255, A: 255}, 5.5)
		} else {
			dmg *= bulwarkFrontalDmgMult
			kb = kb.Scale(bulwarkFrontalKBMult)
			e.Jiggle.AddImpulse(kb.Normalize().Scale(2.0))
			state.QueueSoundAt(model.SoundShieldBreak, e.Pos, 0.8, 1.35)
			spawnBurstParticles(state, e.Pos.Add(model.Vec3{Y: e.Height * 0.55}), 6, color.RGBA{R: 120, G: 210, B: 255, A: 255}, 3.5)
		}
	}

	e.HP -= dmg
	e.HitFlash = 0.14
	e.Vel = e.Vel.Add(kb)
	if !kb.ApproxZero() {
		jiggleKick := kb.Normalize().Scale(4.5)
		jiggleKick.Y -= 2.0
		e.Jiggle.AddImpulse(jiggleKick)
	} else {
		e.Jiggle.AddImpulse(model.Vec3{Y: -3.0})
	}

	if e.HP <= 0 {
		handleEnemyWeaponDeath(state, e)
	} else if !shieldBlocked {
		state.QueueSoundAt(model.SoundEnemyHit, e.Pos, 0.85, 1.0)
	}
	return dmg
}

// ApplyBossDamage applies damage to a boss, respecting ShieldActive mitigation, hit flash, and jiggle.
// Returns the actual HP damage dealt.
func ApplyBossDamage(state *model.GameState3D, boss *model.Boss3D, rawDamage float64, hitDir model.Vec3) float64 {
	if state == nil || boss == nil || !boss.Active || boss.Defeated || rawDamage <= 0 {
		return 0
	}
	dmg := rawDamage
	if boss.ShieldActive {
		dmg *= 0.30
		state.QueueSoundAt(model.SoundShieldBreak, boss.Pos, 0.85, 1.25)
		spawnBurstParticles(state, boss.Pos.Add(model.Vec3{Y: boss.Height * 0.5}), 8, color.RGBA{R: 100, G: 220, B: 255, A: 255}, 5.0)
	} else {
		if boss.State == model.EnemyStunned {
			// Stunned boss exposes weak core for 1.5x critical damage.
			dmg *= 1.5
		}
		state.QueueSoundAt(model.SoundEnemyHit, boss.Pos, 0.9, 0.85)
	}
	boss.HP -= dmg
	if boss.HP < 0 {
		boss.HP = 0
	}
	boss.HitFlash = 0.14
	if !hitDir.ApproxZero() {
		boss.Jiggle.AddImpulse(hitDir.Normalize().Scale(3.5))
	} else {
		boss.Jiggle.AddImpulse(model.Vec3{Y: -3.5})
	}
	return dmg
}

// applyPlayerHit deals enemy/boss damage & downward-biased 3D knockback to the player,
// respecting i-frames, KnockbackResist, Aegis Shield, SynAegisCounter, and Phoenix Ember.
// Returns true if the hit connected (either absorbed by Aegis or dealt damage).
func applyPlayerHit(
	state *model.GameState3D,
	damage float64,
	horizDir model.Vec3,
	kbPower float64,
	downBias float64,
	sourcePos model.Vec3,
	sourceName string,
) bool {
	if state == nil {
		return false
	}
	p := &state.Player
	if !p.Alive || p.InvulnTimer > 0 {
		return false
	}

	// 1. Aegis Shield absorbs the hit completely.
	if p.ShieldCharges > 0 {
		p.ShieldCharges--
		p.InvulnTimer = 0.70
		state.QueueSound(model.SoundShieldBreak)
		state.TriggerShake(0.16, 0.22)
		spawnBurstParticles(state, p.Pos.Add(model.Vec3{Y: p.Height * 0.5}), 14, color.RGBA{R: 90, G: 220, B: 255, A: 255}, 6.5)
		state.AddNotification(model.Notification{
			Title:    "SCUDO EGIDA",
			Subtitle: "Colpo nemico assorbito!",
			Color:    color.RGBA{R: 90, G: 220, B: 255, A: 255},
			MaxTimer: 2.0,
		})
		if p.Stats.SynAegisCounter {
			triggerAegisCounter(state)
		}
		return true
	}

	// 2. Compute knockback vector with KnockbackResist & downward bias toward lava.
	kbResist := model.Clamp(p.Stats.KnockbackResist, 0, model.MaxKnockbackResist)
	kbScale := 1.0 - kbResist

	dir := horizDir.Horizontal()
	if dir.LenSq() < 1e-8 {
		dir = p.Pos.Sub(sourcePos).Horizontal()
	}
	if dir.LenSq() < 1e-8 {
		dir = model.Vec3{X: 1, Z: 0}
	} else {
		dir = dir.Normalize()
	}

	hImpulse := dir.Scale(kbPower * kbScale)
	vDown := -math.Abs(downBias) * kbScale

	p.Vel.X += hImpulse.X
	p.Vel.Z += hImpulse.Z
	if vDown < 0 {
		// Downward-biased shove pushes player downward toward the rising lava.
		if p.Vel.Y > 0 {
			p.Vel.Y = vDown
		} else {
			p.Vel.Y += vDown
		}
		if p.Vel.Y < -model.MaxFallSpeed {
			p.Vel.Y = -model.MaxFallSpeed
		}
	}

	p.KnockbackTimer = defaultKnockbackTimer
	p.InvulnTimer = defaultInvulnDuration
	p.ViewJiggle.AddImpulse(model.Vec3{X: dir.X * 2.5, Y: -4.2, Z: dir.Z * 2.5})
	p.BodyJiggle.AddImpulse(model.Vec3{X: dir.X * 4.0, Y: -3.5, Z: dir.Z * 4.0})
	state.TriggerShake(0.20, 0.28)
	state.QueueSound(model.SoundEnemyHit)

	// 3. Apply HP damage.
	if damage > 0 {
		p.HP -= damage
		state.SpawnDamageNumber(model.DamageNumber3D{
			Pos:   p.Pos.Add(model.Vec3{Y: p.Height + 0.3}),
			Vel:   model.Vec3{Y: 2.2},
			Text:  fmt.Sprintf("-%.0f", damage),
			Color: color.RGBA{R: 255, G: 72, B: 72, A: 255},
		})
	}
	spawnBurstParticles(state, p.Pos.Add(model.Vec3{Y: p.Height * 0.5}), 10, color.RGBA{R: 255, G: 96, B: 64, A: 255}, 5.0)

	// 4. Check lethal HP & Phoenix Ember revive.
	if p.HP <= 0 {
		if p.Stats.PhoenixRevives > 0 && !p.PhoenixUsed {
			p.PhoenixUsed = true
			p.HP = p.MaxHP
			if p.HP <= 0 {
				p.HP = model.BaseMaxHP
			}
			p.InvulnTimer = 2.0
			p.Vel.Y = model.JumpVel * 1.1
			if state.Room != nil {
				state.Room.LavaY -= 14.0
				if state.Room.LavaY < model.BaseLavaStartY {
					state.Room.LavaY = model.BaseLavaStartY
				}
				// Stun nearby enemies on Phoenix burst.
				for i := range state.Room.Enemies {
					e := &state.Room.Enemies[i]
					if e.Alive && e.Pos.Dist(p.Pos) <= 10.0 {
						e.State = model.EnemyStunned
						e.StunTimer = 4.0
						e.StateTimer = 4.0
					}
				}
			}
			state.QueueSound(model.SoundSynergyUnlock)
			state.AddNotification(model.Notification{
				Title:    "BRACE DELLA FENICE!",
				Subtitle: "Risorto dalle ceneri: HP al massimo!",
				Color:    color.RGBA{R: 255, G: 165, B: 40, A: 255},
				MaxTimer: 3.5,
			})
			spawnBurstParticles(state, p.Pos.Add(model.Vec3{Y: 1.0}), 24, color.RGBA{R: 255, G: 150, B: 40, A: 255}, 8.0)
			return true
		}

		p.HP = 0
		p.Alive = false
		if sourceName != "" {
			state.Stats.DeathCauseIT = fmt.Sprintf("Eliminato da %s", sourceName)
		} else {
			state.Stats.DeathCauseIT = "Sconfitto dai guardiani della Torre"
		}
	}

	return true
}

// triggerAegisCounter emits a 3D counter-shockwave when the player's Aegis shield breaks
// with the SynAegisCounter synergy active, stunning and pushing back nearby enemies.
func triggerAegisCounter(state *model.GameState3D) {
	if state == nil || state.Room == nil {
		return
	}
	pPos := state.Player.Pos
	state.QueueSoundAt(model.SoundEnemyStun, pPos, 1.0, 1.05)
	spawnRingParticles(state, pPos.Add(model.Vec3{Y: 0.9}), aegisCounterRadius, 18, color.RGBA{R: 96, G: 235, B: 255, A: 255})

	for i := range state.Room.Enemies {
		e := &state.Room.Enemies[i]
		if !e.Alive {
			continue
		}
		delta := e.Pos.Sub(pPos)
		dist := delta.Len()
		if dist <= aegisCounterRadius {
			e.State = model.EnemyStunned
			e.StunTimer = aegisCounterStunDur
			e.StateTimer = aegisCounterStunDur
			dir := delta.Horizontal().Normalize()
			if dir.ApproxZero() {
				dir = model.Vec3{X: 1}
			}
			e.Vel = e.Vel.Add(dir.Scale(aegisCounterKnockback))
			e.Vel.Y += 4.0
			e.Jiggle.AddImpulse(model.Vec3{X: dir.X * 6.0, Y: -5.0, Z: dir.Z * 6.0})
			e.HitFlash = 0.25
		}
	}

	if b := state.Room.Boss; b != nil && b.Active && !b.Defeated {
		if b.Pos.Dist(pPos) <= aegisCounterRadius+b.Radius {
			b.HitFlash = 0.25
			b.Jiggle.AddImpulse(model.Vec3{Y: -5.0})
		}
	}
}

// handleEnemyWeaponDeath marks an enemy dead after HP <= 0 and drops physical CoinDrops.
func handleEnemyWeaponDeath(state *model.GameState3D, e *model.Enemy3D) {
	if state == nil || state.Room == nil || e == nil || !e.Alive {
		return
	}
	e.HP = 0
	e.Alive = false
	state.Stats.EnemiesKilled++
	state.QueueSoundAt(model.SoundEnemyDeath, e.Pos, 0.95, 1.0)

	reward := e.CoinReward
	if reward <= 0 {
		reward = 10
	}
	spawnCoinBurst(state, e.Pos.Add(model.Vec3{Y: e.Height * 0.6}), reward, 4, 4.5, 7.5)
	spawnBurstParticles(state, e.Pos.Add(model.Vec3{Y: e.Height * 0.5}), 14, color.RGBA{R: 255, G: 110, B: 56, A: 255}, 6.0)
}

// handleEnemyLavaRingOut triggers an instant RING-OUT lava kill awarding +50% bonus coins directly.
func handleEnemyLavaRingOut(state *model.GameState3D, e *model.Enemy3D) {
	if state == nil || state.Room == nil || e == nil || !e.Alive {
		return
	}
	e.HP = 0
	e.Alive = false
	state.Stats.EnemiesKilled++

	baseReward := e.CoinReward
	if baseReward <= 0 {
		baseReward = 10
	}
	coinMult := state.Player.Stats.CoinMult
	if coinMult <= 0 {
		coinMult = 1.0
	}
	// +50% RING-OUT bonus credited immediately to the player (plus celebratory coin particles).
	bonusCoins := int(math.Round(float64(baseReward) * 1.5 * coinMult))
	if bonusCoins < 1 {
		bonusCoins = 1
	}
	state.Player.Coins += bonusCoins
	state.Stats.CoinsEarned += bonusCoins

	state.QueueSoundAt(model.SoundEnemyDeath, e.Pos, 1.0, 0.85)
	state.QueueSound(model.SoundCoinPickup)
	state.AddNotification(model.Notification{
		Title:    fmt.Sprintf("RING-OUT LAVICO! +%d Monete (+50%%)", bonusCoins),
		Subtitle: fmt.Sprintf("%s gettato nella lava!", e.Type.NameIT()),
		Color:    color.RGBA{R: 255, G: 198, B: 46, A: 255},
		MaxTimer: 2.8,
	})
	state.SpawnDamageNumber(model.DamageNumber3D{
		Pos:     e.Pos.Add(model.Vec3{Y: 1.6}),
		Vel:     model.Vec3{Y: 3.5},
		Text:    fmt.Sprintf("RING-OUT! +%d", bonusCoins),
		Color:   color.RGBA{R: 255, G: 210, B: 60, A: 255},
		MaxLife: 1.25,
		Crit:    true,
	})
	spawnBurstParticles(state, e.Pos.Add(model.Vec3{Y: 0.4}), 18, color.RGBA{R: 255, G: 120, B: 30, A: 255}, 7.0)
	spawnBurstParticles(state, e.Pos.Add(model.Vec3{Y: 0.8}), 10, color.RGBA{R: 255, G: 215, B: 50, A: 255}, 6.0)
}

// spawnCoinBurst spawns count CoinDrops into state.Room.Coins whose values sum exactly to totalCoins.
func spawnCoinBurst(state *model.GameState3D, origin model.Vec3, totalCoins, count int, horizSpeed, upSpeed float64) {
	if state == nil || state.Room == nil || totalCoins <= 0 {
		return
	}
	if count < 1 {
		count = 1
	}
	if count > totalCoins {
		count = totalCoins
	}

	baseVal := totalCoins / count
	rem := totalCoins % count
	for i := 0; i < count; i++ {
		val := baseVal
		if i < rem {
			val++
		}
		angle := (2.0 * math.Pi * float64(i)) / float64(count)
		speedScale := 0.75 + 0.5*float64(i%3)/2.0
		vel := model.Vec3{
			X: math.Cos(angle) * horizSpeed * speedScale,
			Y: upSpeed * (0.85 + 0.3*float64((i+1)%3)/2.0),
			Z: math.Sin(angle) * horizSpeed * speedScale,
		}
		offset := model.Vec3{
			X: math.Cos(angle) * 0.35,
			Y: 0.2,
			Z: math.Sin(angle) * 0.35,
		}
		state.Room.Coins = append(state.Room.Coins, model.CoinDrop{
			ID:        state.AllocID(),
			Pos:       origin.Add(offset),
			Vel:       vel,
			Value:     val,
			SpinPhase: angle,
		})
	}
}

// spawnEnemyProjectile appends a non-player Projectile3D into state.Room.Projectiles.
func spawnEnemyProjectile(
	state *model.GameState3D,
	ownerID int,
	pos, vel model.Vec3,
	radius, damage, knockback, downBias, maxLife float64,
	col color.RGBA,
) {
	if state == nil || state.Room == nil {
		return
	}
	if maxLife <= 0 {
		maxLife = 3.0
	}
	state.Room.Projectiles = append(state.Room.Projectiles, model.Projectile3D{
		ID:         state.AllocID(),
		Pos:        pos,
		Vel:        vel,
		Radius:     radius,
		FromPlayer: false,
		OwnerID:    ownerID,
		Damage:     damage,
		Knockback:  knockback,
		DownBias:   downBias,
		Life:       maxLife,
		MaxLife:    maxLife,
		Color:      col,
		Active:     true,
	})
}

func spawnBurstParticles(state *model.GameState3D, origin model.Vec3, count int, col color.RGBA, speed float64) {
	if state == nil || count <= 0 {
		return
	}
	for i := 0; i < count; i++ {
		theta := (2.0 * math.Pi * float64(i)) / float64(count)
		elev := -0.35 + 0.9*float64(i%4)/3.0
		dir := model.Vec3{
			X: math.Cos(theta) * math.Cos(elev),
			Y: math.Sin(elev) + 0.35,
			Z: math.Sin(theta) * math.Cos(elev),
		}.Normalize()
		state.SpawnParticle(model.Particle3D{
			Pos:     origin,
			Vel:     dir.Scale(speed * (0.6 + 0.4*float64(i%3)/2.0)),
			Size:    0.18 + 0.08*float64(i%3),
			Color:   col,
			Life:    0.45,
			MaxLife: 0.45,
			Gravity: 9.0,
		})
	}
}

func spawnRingParticles(state *model.GameState3D, center model.Vec3, radius float64, count int, col color.RGBA) {
	if state == nil || count <= 0 {
		return
	}
	for i := 0; i < count; i++ {
		angle := (2.0 * math.Pi * float64(i)) / float64(count)
		dir := model.Vec3{X: math.Cos(angle), Y: 0.12, Z: math.Sin(angle)}
		state.SpawnParticle(model.Particle3D{
			Pos:      center.Add(dir.Scale(math.Min(1.0, radius*0.25))),
			Vel:      dir.Scale(math.Max(4.0, radius*1.6)),
			Size:     0.24,
			Color:    col,
			Life:     0.42,
			MaxLife:  0.42,
			Gravity:  1.5,
			Additive: true,
		})
	}
}

// findPlatformByID returns a pointer to the intact platform matching id, or nil.
func findPlatformByID(room *model.FloorRoom3D, id int) *model.Platform3D {
	if room == nil || id < 0 {
		return nil
	}
	for i := range room.Platforms {
		p := &room.Platforms[i]
		if p.ID == id && !p.Broken {
			return p
		}
	}
	return nil
}

// isPointOverPlatform reports whether horizontal (x, z) is within platform bounds with inset margin.
func isPointOverPlatform(p *model.Platform3D, x, z, inset float64) bool {
	if p == nil || p.Broken {
		return false
	}
	minX := p.Bounds.Min.X + inset
	maxX := p.Bounds.Max.X - inset
	minZ := p.Bounds.Min.Z + inset
	maxZ := p.Bounds.Max.Z - inset
	if minX > maxX {
		midX := (p.Bounds.Min.X + p.Bounds.Max.X) * 0.5
		minX, maxX = midX, midX
	}
	if minZ > maxZ {
		midZ := (p.Bounds.Min.Z + p.Bounds.Max.Z) * 0.5
		minZ, maxZ = midZ, midZ
	}
	return x >= minX && x <= maxX && z >= minZ && z <= maxZ
}

// clampInsideShaft restricts pos.X and pos.Z inside the room's 3D shaft boundaries.
// Returns true if the position hit a shaft wall.
func clampInsideShaft(pos *model.Vec3, vel *model.Vec3, radius, halfW float64) bool {
	if halfW <= 0 {
		halfW = model.RoomHalfWidth
	}
	limit := halfW - radius
	if limit < 0.5 {
		limit = 0.5
	}
	hitWall := false
	if pos.X < -limit {
		pos.X = -limit
		if vel != nil && vel.X < 0 {
			vel.X = 0
		}
		hitWall = true
	} else if pos.X > limit {
		pos.X = limit
		if vel != nil && vel.X > 0 {
			vel.X = 0
		}
		hitWall = true
	}
	if pos.Z < -limit {
		pos.Z = -limit
		if vel != nil && vel.Z < 0 {
			vel.Z = 0
		}
		hitWall = true
	} else if pos.Z > limit {
		pos.Z = limit
		if vel != nil && vel.Z > 0 {
			vel.Z = 0
		}
		hitWall = true
	}
	return hitWall
}
