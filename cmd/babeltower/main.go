package main

import (
	"fmt"
	"image/color"
	"log"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"the-babel-tower/internal/audio"
	"the-babel-tower/internal/enemies"
	"the-babel-tower/internal/items"
	"the-babel-tower/internal/model"
	"the-babel-tower/internal/physics"
	"the-babel-tower/internal/render"
	"the-babel-tower/internal/worldgen"
)

const (
	gameOverInputLockout = 0.35   // prevents accidental instant restart if Space was held on death
	mouseSensitivity     = 0.0026 // radians per pixel of relative mouse movement
	keyLookSpeedRad      = 2.25   // radians per second for arrow-key look fallback
	maxMouseDeltaPx      = 180.0  // guards against OS window-refocus cursor spikes
)

// playerItemRoller adapts items.System + current player state to model.ItemRoller3D
// so player Luck, owned Inventory unique-item duplicate protection (MaxStacks == 1),
// and GuaranteedMinRarity / milestone drops work cleanly across floors without
// mutating player.Inventory during worldgen.
type playerItemRoller struct {
	sys   *items.System
	base  model.ItemSystem3D
	luck  float64
	owned map[model.ItemID]int
}

func newPlayerItemRoller(base model.ItemSystem3D, player *model.Player3D) *playerItemRoller {
	r := &playerItemRoller{
		base:  base,
		owned: make(map[model.ItemID]int),
	}
	if player != nil {
		for id, count := range player.Inventory {
			r.owned[id] = count
		}
		r.luck = player.Stats.LuckBonus
	}
	if sys, ok := base.(*items.System); ok {
		r.sys = sys
	}
	return r
}

func (r *playerItemRoller) markIfUnique(id model.ItemID) {
	if r.base == nil {
		return
	}
	if def, ok := r.base.GetItem(id); ok && def.MaxStacks == 1 {
		r.owned[id]++
	}
}

// RollDrop implements model.ItemRoller3D.
func (r *playerItemRoller) RollDrop(floor int, luck float64, minRarity model.Rarity, rng *rand.Rand) (model.ItemID, model.Rarity) {
	totalLuck := r.luck + luck
	if r.sys != nil {
		id, rar := r.sys.RollDropWithOwned(floor, totalLuck, minRarity, r.owned, rng)
		r.markIfUnique(id)
		return id, rar
	}
	id, rar := r.base.RollDrop(floor, totalLuck, minRarity, rng)
	r.markIfUnique(id)
	return id, rar
}

// Game wires together all 3D subsystems of The Babel Tower for Ebitengine.
type Game struct {
	state           *model.GameState3D
	worldGen        model.WorldGenerator3D
	physics         model.PhysicsEngine3D
	items           model.ItemSystem3D
	enemies         model.EnemySystem3D
	bosses          model.BossSystem3D
	renderer        *render.Renderer
	audio           model.AudioPlayer
	rng             *rand.Rand
	gameOverLockout float64

	// Mouse-look capture tracking (prevents first-frame camera snap).
	mouseCaptured bool
	lastCursorX   int
	lastCursorY   int
}

// NewGame initializes all 3D gameplay, rendering, and procedural audio subsystems.
func NewGame() *Game {
	return newGameWithAudio(audio.NewSystem())
}

// NewHeadlessGame initializes all 3D gameplay subsystems with a silent headless audio engine
// for deterministic integration tests.
func NewHeadlessGame() *Game {
	return newGameWithAudio(audio.NewHeadlessSystem())
}

func newGameWithAudio(audioPlayer model.AudioPlayer) *Game {
	return &Game{
		state: &model.GameState3D{
			Phase:  model.PhaseTitle,
			Camera: model.DefaultCamera3D(),
		},
		worldGen: worldgen.NewGenerator(),
		physics:  physics.NewEngine(),
		items:    items.NewSystem(),
		enemies:  enemies.NewSystem(),
		bosses:   enemies.NewBossSystem(),
		renderer: render.NewRenderer(),
		audio:    audioPlayer,
		rng:      rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (g *Game) startNewRun() {
	g.startNewRunWithSeed(time.Now().UnixNano())
}

func (g *Game) startNewRunWithSeed(seed int64) {
	bestFloor := g.state.Stats.BestFloor
	bestAlt := g.state.Stats.BestAltitudeMeters
	keepThirdPerson := g.state.Player.ThirdPerson

	g.rng = rand.New(rand.NewSource(seed ^ 0x517cc1b727220a95))

	roller := newPlayerItemRoller(g.items, nil)
	room := g.worldGen.GenerateFloor(1, seed, roller)
	if room.IsBossFloor && room.Boss == nil {
		room.Boss = g.bosses.SpawnBossForFloor(1, seed)
	}

	player := model.NewPlayer3D(0, room.SpawnPos)
	player.ThirdPerson = keepThirdPerson
	g.items.RecalculateStats(&player)
	player.ShieldCharges = player.Stats.ShieldPerFloor
	player.JetpackFuel = player.Stats.JetpackFuelMax
	player.JumpsRemaining = player.Stats.ExtraJumps
	player.WallClimbStamina = player.MaxWallClimbStamina()

	cam := model.DefaultCamera3D()
	cam.Pos = player.EyePos()
	cam.Yaw = player.Yaw
	cam.Pitch = player.Pitch
	cam.ThirdPerson = player.ThirdPerson
	if player.ThirdPerson {
		cam.Blend = 1.0
	}

	g.state = &model.GameState3D{
		Phase:       model.PhasePlaying,
		FloorNumber: 1,
		Room:        room,
		Player:      player,
		Camera:      cam,
		Stats: model.RunStats3D{
			Seed:               seed,
			BestFloor:          bestFloor,
			BestAltitudeMeters: bestAlt,
		},
		Muted:        g.audio.IsMuted(),
		NextEntityID: 10000,
	}
	g.gameOverLockout = 0
	g.state.AddNotification(model.Notification{
		Title:    "Piano 1 — " + room.Biome.NameIT(),
		Subtitle: "Scala la torre 3D prima che la lava ti raggiunga!",
		Color:    color.RGBA{R: 255, G: 205, B: 90, A: 255},
		MaxTimer: 3.2,
	})
}

// loadFloor generates floorNum and prepares the player at the new room's spawn while
// preserving all roguelike progression (inventory, synergies, coins, weapons, IdolMod, stats).
func (g *Game) loadFloor(floorNum int) {
	floorSeed := g.state.Stats.Seed + int64(floorNum)*7919
	roller := newPlayerItemRoller(g.items, &g.state.Player)
	room := g.worldGen.GenerateFloor(floorNum, floorSeed, roller)
	if room.IsBossFloor && room.Boss == nil {
		room.Boss = g.bosses.SpawnBossForFloor(floorNum, floorSeed)
	}

	g.state.FloorNumber = floorNum
	g.state.Room = room

	p := &g.state.Player
	p.Pos = room.SpawnPos
	p.Vel = model.Vec3{}
	p.Grounded = false
	p.OnIce = false
	p.StandingPlatID = -1
	p.WallRunning = false
	p.WallNormal = model.Vec3{}
	p.WallRunTimer = 0
	p.WallRunSide = 0
	p.WallClimbing = false
	p.WallClimbTimer = 0
	p.WallClimbStamina = p.MaxWallClimbStamina()
	p.LedgeGrabbing = false
	p.LedgePlatID = -1
	p.LedgeCooldown = 0
	p.Mantling = false
	p.MantleTimer = 0
	p.Sliding = false
	p.SlideTimer = 0
	p.Crouching = false
	p.DashTimer = 0
	p.ParachuteOpen = false
	p.KnockbackTimer = 0
	p.InvulnTimer = 0.65
	p.Grapple = model.GrappleState3D{AttachedEnemyID: -1}
	p.ShieldCharges = p.Stats.ShieldPerFloor
	p.JetpackFuel = p.Stats.JetpackFuelMax
	p.JumpsRemaining = p.Stats.ExtraJumps
	p.AnimState = model.AnimIdle
	p.AnimTime = 0
	p.FlipAngle = 0
	p.LeanAngle = 0
	p.CameraRoll = 0
	p.ViewJiggle.Reset()
	p.WeaponJiggle.Reset()
	p.BodyJiggle.Reset()
	p.ScarfJiggle.Reset()

	// Restore +25 HP on floor clear (full HP entering a Boss Floor).
	if room.IsBossFloor {
		p.HP = p.MaxHP
	} else {
		p.HP = model.Clamp(p.HP+25.0, 0, p.MaxHP)
	}

	g.state.Particles = g.state.Particles[:0]
	g.state.DamageNumbers = g.state.DamageNumbers[:0]
	g.state.InteractPrompt = ""

	cam := model.DefaultCamera3D()
	cam.Pos = p.EyePos()
	cam.Yaw = p.Yaw
	cam.Pitch = p.Pitch
	cam.ThirdPerson = p.ThirdPerson
	if p.ThirdPerson {
		cam.Blend = 1.0
	}
	g.state.Camera = cam

	if room.IsBossFloor && room.Boss != nil {
		g.state.QueueSound(model.SoundBossRoar)
		g.state.AddNotification(model.Notification{
			Title:    fmt.Sprintf("BOSS PIANO %d — %s", floorNum, room.Boss.Name),
			Subtitle: room.Boss.Title + " — Sconfiggilo per sbloccare il Portale!",
			Color:    color.RGBA{R: 255, G: 76, B: 64, A: 255},
			MaxTimer: 4.0,
		})
	} else {
		g.state.AddNotification(model.Notification{
			Title:    fmt.Sprintf("Piano %d — %s", floorNum, room.Biome.NameIT()),
			Subtitle: fmt.Sprintf("%d m — %d m", (floorNum-1)*100, floorNum*100),
			Color:    color.RGBA{R: 130, G: 210, B: 255, A: 255},
			MaxTimer: 2.8,
		})
	}
}

func (g *Game) advanceToNextFloor() {
	g.loadFloor(g.state.FloorNumber + 1)
	g.state.Phase = model.PhasePlaying
}

func (g *Game) updateTransientUI(dt float64) {
	if len(g.state.Notifications) > 0 {
		active := g.state.Notifications[:0]
		for _, n := range g.state.Notifications {
			n.Timer -= dt
			if n.Timer > 0 {
				active = append(active, n)
			}
		}
		g.state.Notifications = active
	}
	if len(g.state.DamageNumbers) > 0 {
		active := g.state.DamageNumbers[:0]
		for _, dn := range g.state.DamageNumbers {
			dn.Life -= dt
			dn.Pos = dn.Pos.Add(dn.Vel.Scale(dt))
			if dn.Life > 0 {
				active = append(active, dn)
			}
		}
		g.state.DamageNumbers = active
	}
}

func (g *Game) syncCursorCapture() {
	wantCaptured := g.state != nil && g.state.Phase == model.PhasePlaying
	if wantCaptured && !g.mouseCaptured {
		ebiten.SetCursorMode(ebiten.CursorModeCaptured)
		g.lastCursorX, g.lastCursorY = ebiten.CursorPosition()
		g.mouseCaptured = true
	} else if !wantCaptured && g.mouseCaptured {
		ebiten.SetCursorMode(ebiten.CursorModeVisible)
		g.mouseCaptured = false
	}
}

func (g *Game) sampleInput() model.InputState3D {
	var in model.InputState3D

	// 3D WASD movement.
	if ebiten.IsKeyPressed(ebiten.KeyW) {
		in.MoveForward += 1
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) {
		in.MoveForward -= 1
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) {
		in.MoveRight += 1
	}
	if ebiten.IsKeyPressed(ebiten.KeyA) {
		in.MoveRight -= 1
	}

	// Mouse-look while captured during PhasePlaying (zero delta on capture transition).
	if g.state != nil && g.state.Phase == model.PhasePlaying {
		if !g.mouseCaptured {
			ebiten.SetCursorMode(ebiten.CursorModeCaptured)
			g.lastCursorX, g.lastCursorY = ebiten.CursorPosition()
			g.mouseCaptured = true
		} else {
			cx, cy := ebiten.CursorPosition()
			dx := model.Clamp(float64(cx-g.lastCursorX), -maxMouseDeltaPx, maxMouseDeltaPx)
			dy := model.Clamp(float64(cy-g.lastCursorY), -maxMouseDeltaPx, maxMouseDeltaPx)
			g.lastCursorX, g.lastCursorY = cx, cy
			in.LookDeltaX += dx * mouseSensitivity
			in.LookDeltaY -= dy * mouseSensitivity // screen up (-dy) pitches upward (+Pitch)
		}
	}

	// Arrow-key look fallback for keyboard-only play.
	if ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
		in.LookDeltaX += keyLookSpeedRad * model.FixedDT
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowLeft) {
		in.LookDeltaX -= keyLookSpeedRad * model.FixedDT
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowUp) {
		in.LookDeltaY += keyLookSpeedRad * model.FixedDT
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
		in.LookDeltaY -= keyLookSpeedRad * model.FixedDT
	}

	// Parkour movement controls.
	in.JumpPressed = inpututil.IsKeyJustPressed(ebiten.KeySpace)
	in.JumpHeld = ebiten.IsKeyPressed(ebiten.KeySpace)
	in.SprintHeld = ebiten.IsKeyPressed(ebiten.KeyShiftLeft) || ebiten.IsKeyPressed(ebiten.KeyShiftRight)
	in.DashPressed = inpututil.IsKeyJustPressed(ebiten.KeyShiftLeft) || inpututil.IsKeyJustPressed(ebiten.KeyShiftRight) || inpututil.IsKeyJustPressed(ebiten.KeyK)
	in.CrouchHeld = ebiten.IsKeyPressed(ebiten.KeyControlLeft) || ebiten.IsKeyPressed(ebiten.KeyControlRight) || ebiten.IsKeyPressed(ebiten.KeyC)

	// Combat controls.
	in.PrimaryFirePressed = inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	in.PrimaryFireHeld = ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	in.MeleePressed = inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight)

	// Direct weapon slot selection (1 = Ranged, 2 = Melee, Tab = toggle).
	if inpututil.IsKeyJustPressed(ebiten.KeyTab) {
		in.SwitchWeaponPressed = true
	} else if inpututil.IsKeyJustPressed(ebiten.Key1) && g.state.Player.ActiveSlot != 0 {
		in.SwitchWeaponPressed = true
	} else if inpututil.IsKeyJustPressed(ebiten.Key2) && g.state.Player.ActiveSlot != 1 {
		in.SwitchWeaponPressed = true
	}

	// Seamless Interact (E on Chest/Slot/Idol) & Grapple (F / G / Middle-Click, or E when no interactable).
	eJust := inpututil.IsKeyJustPressed(ebiten.KeyE)
	eHeld := ebiten.IsKeyPressed(ebiten.KeyE)
	grappleKeyJust := inpututil.IsKeyJustPressed(ebiten.KeyF) || inpututil.IsKeyJustPressed(ebiten.KeyG) || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonMiddle)
	grappleKeyHeld := ebiten.IsKeyPressed(ebiten.KeyF) || ebiten.IsKeyPressed(ebiten.KeyG) || ebiten.IsMouseButtonPressed(ebiten.MouseButtonMiddle)
	hasInteract := g.state != nil && g.state.InteractPrompt != ""

	in.InteractPressed = eJust && hasInteract
	in.GrapplePressed = grappleKeyJust || (eJust && !hasInteract)
	in.GrappleHeld = grappleKeyHeld || (eHeld && !hasInteract)

	// Slot Machine wager tier cycle (Q / Z / Mouse Wheel across 10/50/100/200/1000).
	_, wheelY := ebiten.Wheel()
	if inpututil.IsKeyJustPressed(ebiten.KeyQ) || wheelY > 0.05 {
		in.BetCycleDelta = 1
	} else if inpututil.IsKeyJustPressed(ebiten.KeyZ) || wheelY < -0.05 {
		in.BetCycleDelta = -1
	}

	// Camera toggle (1st <-> 3rd person) & system hotkeys.
	in.ToggleCameraPressed = inpututil.IsKeyJustPressed(ebiten.KeyV) || inpututil.IsKeyJustPressed(ebiten.KeyF5)
	in.PausePressed = inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyP)
	in.RestartPressed = inpututil.IsKeyJustPressed(ebiten.KeyR)
	in.ConfirmPressed = inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace)
	in.MutePressed = inpututil.IsKeyJustPressed(ebiten.KeyM)

	return in
}

// StepWithInput advances the 3D game state machine by one fixed tick using the provided input.
// Separated from Update() so headless tests can drive the complete game loop deterministically.
func (g *Game) StepWithInput(in model.InputState3D) {
	if in.MutePressed {
		g.audio.SetMuted(!g.audio.IsMuted())
		g.state.Muted = g.audio.IsMuted()
	}

	switch g.state.Phase {
	case model.PhaseTitle:
		g.state.TickCount++
		if in.ConfirmPressed {
			g.startNewRun()
		}

	case model.PhasePlaying:
		if in.PausePressed {
			g.state.Phase = model.PhasePaused
			break
		}
		if in.RestartPressed {
			g.startNewRun()
			break
		}

		g.state.TickCount++
		reachedExit := g.physics.Step(g.state, in, g.items, g.rng, model.FixedDT)
		if g.state.Player.Alive && !reachedExit {
			g.enemies.Update(g.state, model.FixedDT)
			g.bosses.Update(g.state, model.FixedDT)
		}

		if alt := g.state.CurrentAltitudeMeters(); alt > g.state.Stats.MaxAltitudeMeters {
			g.state.Stats.MaxAltitudeMeters = alt
			if alt > g.state.Stats.BestAltitudeMeters {
				g.state.Stats.BestAltitudeMeters = alt
			}
		}

		if !g.state.Player.Alive || g.state.Phase == model.PhaseGameOver {
			g.state.Phase = model.PhaseGameOver
			g.gameOverLockout = gameOverInputLockout
		} else if reachedExit {
			g.state.Stats.FloorsCleared = g.state.FloorNumber
			if g.state.FloorNumber > g.state.Stats.BestFloor {
				g.state.Stats.BestFloor = g.state.FloorNumber
			}
			if g.state.FloorNumber >= model.TotalFloors || g.state.Phase == model.PhaseVictory {
				g.state.Phase = model.PhaseVictory
				g.gameOverLockout = gameOverInputLockout
			} else {
				// Preload next floor immediately so the transition banner previews the upcoming
				// biome / Boss Arena (e.g., "PIANO 20 / 100 — ATTENZIONE BOSS").
				g.loadFloor(g.state.FloorNumber + 1)
				g.state.TransitionTimer = model.FloorTransitionDt
				g.state.Phase = model.PhaseFloorTransition
			}
		}

	case model.PhaseFloorTransition:
		g.state.TickCount++
		g.updateTransientUI(model.FixedDT)
		g.state.TransitionTimer -= model.FixedDT
		if g.state.TransitionTimer <= 0 {
			g.state.Phase = model.PhasePlaying
		}

	case model.PhasePaused:
		if in.ToggleCameraPressed {
			g.state.Player.ThirdPerson = !g.state.Player.ThirdPerson
			g.state.Camera.ThirdPerson = g.state.Player.ThirdPerson
			if g.state.Player.ThirdPerson {
				g.state.Camera.Blend = 1.0
			} else {
				g.state.Camera.Blend = 0.0
			}
		}
		if in.PausePressed {
			g.state.Phase = model.PhasePlaying
		} else if in.RestartPressed {
			g.startNewRun()
		}

	case model.PhaseGameOver, model.PhaseVictory:
		g.state.TickCount++
		g.updateTransientUI(model.FixedDT)
		if g.gameOverLockout > 0 {
			g.gameOverLockout -= model.FixedDT
		}
		if in.RestartPressed || (g.gameOverLockout <= 0 && in.ConfirmPressed) {
			g.startNewRun()
		}
	}

	g.audio.ConsumeQueue(g.state, model.FixedDT)
}

func (g *Game) Update() error {
	g.StepWithInput(g.sampleInput())
	g.syncCursorCapture()
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.renderer.Draw(screen, g.state, g.items)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return model.ScreenWidth, model.ScreenHeight
}

func main() {
	ebiten.SetWindowSize(model.ScreenWidth, model.ScreenHeight)
	ebiten.SetWindowTitle("The Babel Tower 3D")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetTPS(model.TPS)
	if err := ebiten.RunGame(NewGame()); err != nil {
		log.Fatal(err)
	}
}
