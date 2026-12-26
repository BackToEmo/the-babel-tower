package physics

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"

	"the-babel-tower/internal/model"
)

type interactKind int

const (
	interactNone interactKind = iota
	interactChest
	interactSlot
	interactIdol
)

// updateInteractablesAndPickups steps interactable jiggle springs, updates contextual Italian
// InteractPrompt, handles E-key interaction & Q/wheel bet tier cycling, and collects nearby coins & items.
func (e *Engine) updateInteractablesAndPickups(state *model.GameState3D, input model.InputState3D, items model.ItemSystem3D, rng *rand.Rand, dt float64) {
	room := state.Room
	p := &state.Player
	if room == nil {
		state.InteractPrompt = ""
		return
	}

	// --- 1. Step Jiggle Springs & Animations on all Interactables ---
	for i := range room.Chests {
		room.Chests[i].LidJiggle.Step(dt, 0)
	}
	for i := range room.SlotMachines {
		sm := &room.SlotMachines[i]
		sm.LeverJiggle.Step(dt, 0)
		if sm.Spinning {
			sm.SpinTimer -= dt
			// Spin the 3 reels rapidly, locking them sequentially as SpinTimer counts down.
			if sm.SpinTimer > model.SlotSpinDuration*0.62 {
				sm.ReelAngles[0] += dt * 18.0
			}
			if sm.SpinTimer > model.SlotSpinDuration*0.32 {
				sm.ReelAngles[1] += dt * 21.0
			}
			if sm.SpinTimer > 0.05 {
				sm.ReelAngles[2] += dt * 24.0
			}
			if sm.SpinTimer <= 0 {
				sm.SpinTimer = 0
				sm.Spinning = false
				sm.LeverJiggle.AddImpulse(3.2)
			}
		}
	}
	for i := range room.Idols {
		id := &room.Idols[i]
		id.BobPhase += dt * 2.4
		if id.BobPhase > 2*math.Pi {
			id.BobPhase -= 2 * math.Pi
		}
		id.BobJiggle.Step(dt, model.Vec3{})
	}

	// --- 2. Find Nearest Interactable within InteractRange ---
	playerCenter := p.Pos.Add(model.Vec3{Y: 0.95})
	bestKind := interactNone
	bestIdx := -1
	bestDist := model.InteractRange + 1e-6

	for i := range room.Chests {
		if room.Chests[i].Opened {
			continue
		}
		d := playerCenter.Dist(room.Chests[i].Pos.Add(model.Vec3{Y: 0.5}))
		if d < bestDist {
			bestDist = d
			bestKind = interactChest
			bestIdx = i
		}
	}
	for i := range room.SlotMachines {
		d := playerCenter.Dist(room.SlotMachines[i].Pos.Add(model.Vec3{Y: 1.0}))
		if d < bestDist {
			bestDist = d
			bestKind = interactSlot
			bestIdx = i
		}
	}
	for i := range room.Idols {
		if room.Idols[i].Used {
			continue
		}
		d := playerCenter.Dist(room.Idols[i].Pos.Add(model.Vec3{Y: 1.0}))
		if d < bestDist {
			bestDist = d
			bestKind = interactIdol
			bestIdx = i
		}
	}

	// --- 3. Set Contextual Italian InteractPrompt & Handle Bet Cycling / E-key ---
	switch bestKind {
	case interactChest:
		chest := &room.Chests[bestIdx]
		state.InteractPrompt = "[E] Apri Cassa"
		if input.InteractPressed {
			e.interactWithChest(state, chest, items, rng)
		}

	case interactSlot:
		sm := &room.SlotMachines[bestIdx]
		maxUses := sm.MaxUses
		if maxUses <= 0 {
			maxUses = model.SlotMaxUses
		}
		if sm.Exhausted() {
			state.InteractPrompt = fmt.Sprintf("Slot Machine Esaurita (0/%d)", maxUses)
		} else {
			if input.BetCycleDelta != 0 && !sm.Spinning {
				nTiers := len(model.SlotBetTiers)
				sm.SelectedTier = ((sm.SelectedTier+input.BetCycleDelta)%nTiers + nTiers) % nTiers
			}
			if sm.Spinning {
				state.InteractPrompt = "Slot in corso..."
			} else {
				state.InteractPrompt = fmt.Sprintf("[E] Slot Machine (%d Monete) — Tentativi: %d/%d  [Q/Rotella: puntata]", sm.CurrentBet(), sm.UsesRemaining(), maxUses)
				if input.InteractPressed {
					e.interactWithSlot(state, sm, items, rng)
				}
			}
		}

	case interactIdol:
		idol := &room.Idols[bestIdx]
		state.InteractPrompt = "[E] Attiva Idolo del Parkour"
		if input.InteractPressed {
			e.interactWithIdol(state, idol, items, rng)
		}

	default:
		state.InteractPrompt = ""
	}

	// --- 4. Update & Auto-Collect Coins (with magnet pull) ---
	e.updateCoins(state, dt)

	// --- 5. Update & Auto-Collect Floating ItemDrop3Ds ---
	e.updateItemDrops(state, items, dt)
}

func (e *Engine) interactWithChest(state *model.GameState3D, chest *model.LootChest, items model.ItemSystem3D, rng *rand.Rand) {
	if chest.Opened {
		return
	}
	if items != nil {
		items.OpenChest(state, chest, rng)
		chest.Opened = true
		if math.Abs(chest.LidJiggle.Vel) < 0.05 && math.Abs(chest.LidJiggle.Pos) < 0.01 {
			chest.LidJiggle.AddImpulse(11.5)
		}
		return
	}
	chest.Opened = true
	chest.LidJiggle.AddImpulse(11.5)
	state.Stats.ChestsOpened++
	state.QueueSoundAt(model.SoundChestOpen, chest.Pos, 1.0, 1.0)
	spawnBurstParticles(state, chest.Pos.Add(model.Vec3{Y: 0.7}), chest.SpawnedRarity.Color(), 14, 5.2)
}

func (e *Engine) interactWithSlot(state *model.GameState3D, sm *model.SlotMachine, items model.ItemSystem3D, rng *rand.Rand) {
	if sm.Spinning || sm.Exhausted() {
		return
	}
	if items != nil {
		items.SpinSlotMachine(state, sm, rng)
		if sm.Spinning {
			if sm.SpinTimer <= 0 {
				sm.SpinTimer = model.SlotSpinDuration
			}
			if math.Abs(sm.LeverJiggle.Vel) < 0.05 && math.Abs(sm.LeverJiggle.Pos) < 0.01 {
				sm.LeverJiggle.AddImpulse(-11.0)
			}
		}
		return
	}

	bet := sm.CurrentBet()
	if state.Player.Coins < bet {
		state.AddNotification(model.Notification{
			Title:    "Monete insufficienti!",
			Subtitle: fmt.Sprintf("Servono %d Monete per girare la Slot.", bet),
			Color:    color.RGBA{R: 239, G: 68, B: 68, A: 255},
			MaxTimer: 2.2,
		})
		state.QueueSoundAt(model.SoundSlotLose, sm.Pos, 0.85, 0.9)
		sm.LeverJiggle.AddImpulse(-3.5)
		return
	}

	state.Player.Coins -= bet
	state.Stats.CoinsSpent += bet
	state.Stats.SlotsSpun++
	sm.Uses++
	sm.Spinning = true
	sm.SpinTimer = model.SlotSpinDuration
	sm.LeverJiggle.AddImpulse(-11.0)
	state.QueueSoundAt(model.SoundSlotSpin, sm.Pos, 1.0, 1.0)
	spawnBurstParticles(state, sm.Pos.Add(model.Vec3{Y: 1.3}), color.RGBA{R: 255, G: 210, B: 60, A: 255}, 12, 4.8)
}

func (e *Engine) interactWithIdol(state *model.GameState3D, idol *model.ParkourIdol, items model.ItemSystem3D, rng *rand.Rand) {
	if idol.Used {
		return
	}
	if items != nil {
		items.ActivateIdol(state, idol, rng)
		idol.Used = true
		if idol.BobJiggle.Vel.LenSq() < 0.05 && idol.BobJiggle.Pos.LenSq() < 0.001 {
			idol.BobJiggle.AddImpulse(model.Vec3{X: 3.6, Y: 5.5, Z: -2.8})
		}
		return
	}
	idol.Used = true
	idol.WasBuff = true
	idol.LastEffectText = "Benedizione della Torre"
	idol.BobJiggle.AddImpulse(model.Vec3{X: 3.6, Y: 5.5, Z: -2.8})
	state.Stats.IdolsActivated++
	state.QueueSoundAt(model.SoundIdolBuff, idol.Pos, 1.0, 1.0)
	spawnBurstParticles(state, idol.Pos.Add(model.Vec3{Y: 1.1}), color.RGBA{R: 72, G: 230, B: 140, A: 255}, 16, 5.5)
}

func (e *Engine) updateCoins(state *model.GameState3D, dt float64) {
	room := state.Room
	p := &state.Player
	if room == nil || len(room.Coins) == 0 {
		return
	}

	playerCenter := p.Pos.Add(model.Vec3{Y: 0.9})
	magnetR := p.Stats.PickupRadius
	if magnetR <= 0 {
		magnetR = 1.65
	}
	collectR := 1.15
	coinMult := p.Stats.CoinMult
	if coinMult <= 0 {
		coinMult = 1.0
	}
	halfW := roomHalfWidth(room) - 0.3

	for i := range room.Coins {
		c := &room.Coins[i]
		if c.Collected {
			continue
		}
		c.SpinPhase += dt * 4.5
		if c.SpinPhase > 2*math.Pi {
			c.SpinPhase -= 2 * math.Pi
		}

		// Simple bounce physics for enemy-dropped coins that have velocity.
		if !c.Vel.ApproxZero() {
			c.Vel.Y -= model.Gravity * 0.65 * dt
			c.Pos = c.Pos.Add(c.Vel.Scale(dt))
			c.Pos.X = model.Clamp(c.Pos.X, -halfW, halfW)
			c.Pos.Z = model.Clamp(c.Pos.Z, -halfW, halfW)

			// Settle onto platform tops.
			for j := range room.Platforms {
				plat := &room.Platforms[j]
				if plat.Broken {
					continue
				}
				if c.Pos.X >= plat.Bounds.Min.X && c.Pos.X <= plat.Bounds.Max.X &&
					c.Pos.Z >= plat.Bounds.Min.Z && c.Pos.Z <= plat.Bounds.Max.Z &&
					c.Vel.Y <= 0 && c.Pos.Y <= plat.Bounds.Max.Y+0.35 && c.Pos.Y >= plat.Bounds.Min.Y {
					c.Pos.Y = plat.Bounds.Max.Y + 0.35
					c.Vel.Y = -c.Vel.Y * 0.35
					c.Vel.X *= 0.65
					c.Vel.Z *= 0.65
					if math.Abs(c.Vel.Y) < 0.6 && c.Vel.HorizontalLen() < 0.4 {
						c.Vel = model.Vec3Zero()
					}
					break
				}
			}
			// Remove coins lost deep in lava.
			if c.Pos.Y < room.EffectiveLavaY()-2.0 {
				c.Collected = true
				continue
			}
		}

		toPlayer := playerCenter.Sub(c.Pos)
		dist := toPlayer.Len()
		if dist <= collectR {
			c.Collected = true
			val := c.Value
			if val <= 0 {
				val = 1
			}
			earned := int(math.Round(float64(val) * coinMult))
			if earned < 1 {
				earned = 1
			}
			p.Coins += earned
			state.Stats.CoinsEarned += earned
			state.QueueSoundAt(model.SoundCoinPickup, c.Pos, 0.75, 1.0)
			continue
		}
		if dist <= magnetR && dist > 1e-4 {
			pullSpd := 14.0 + (magnetR-dist)*2.5
			c.Pos = c.Pos.Add(toPlayer.Scale((pullSpd * dt) / dist))
		}
	}
}

func (e *Engine) updateItemDrops(state *model.GameState3D, items model.ItemSystem3D, dt float64) {
	room := state.Room
	p := &state.Player
	if room == nil || len(room.Items) == 0 {
		return
	}

	playerCenter := p.Pos.Add(model.Vec3{Y: 0.9})
	pickupR := math.Max(1.45, p.Stats.PickupRadius*0.75)

	for i := range room.Items {
		drop := &room.Items[i]
		if drop.Collected {
			continue
		}
		drop.BobPhase += dt * 3.0
		if drop.BaseY == 0 {
			drop.BaseY = drop.Pos.Y
		}
		drop.Pos.Y = drop.BaseY + math.Sin(drop.BobPhase)*0.16

		if playerCenter.Dist(drop.Pos) <= pickupR {
			drop.Collected = true
			state.Stats.TotalItemsCollected++

			var synergies []model.SynergyDef
			title := string(drop.ItemID)
			sub := drop.Rarity.String()
			if items != nil {
				synergies = items.ApplyPickup(p, drop.ItemID)
				if def, ok := items.GetItem(drop.ItemID); ok {
					title = def.NameIT
					sub = def.Description
				}
			} else {
				if p.Inventory == nil {
					p.Inventory = make(map[model.ItemID]int)
				}
				if p.Inventory[drop.ItemID] == 0 {
					p.ItemOrder = append(p.ItemOrder, drop.ItemID)
				}
				p.Inventory[drop.ItemID]++
			}

			state.AddNotification(model.Notification{
				Title:    title,
				Subtitle: sub,
				Color:    drop.Rarity.Color(),
				MaxTimer: 3.2,
			})
			switch drop.Rarity {
			case model.RarityUltraRare:
				state.QueueSound(model.SoundItemPickupUltra)
			case model.RarityRare, model.RaritySuperRare:
				state.QueueSound(model.SoundItemPickupRare)
			default:
				state.QueueSound(model.SoundItemPickupCommon)
			}
			spawnBurstParticles(state, drop.Pos, drop.Rarity.Color(), 14, 5.0)

			for _, syn := range synergies {
				state.Stats.SynergiesUnlocked++
				state.AddNotification(model.Notification{
					Title:    "SINERGIA: " + syn.NameIT,
					Subtitle: syn.Description,
					Color:    color.RGBA{R: 255, G: 215, B: 60, A: 255},
					MaxTimer: 4.2,
				})
				state.QueueSound(model.SoundSynergyUnlock)
			}
		}
	}
}
