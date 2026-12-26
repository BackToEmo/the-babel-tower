package physics_test

import (
	"math"
	"math/rand"
	"strings"
	"testing"

	"the-babel-tower/internal/items"
	"the-babel-tower/internal/model"
	"the-babel-tower/internal/physics"
)

const testDT = model.FixedDT

func newTestState(floor int, platforms []model.Platform3D) *model.GameState3D {
	room := &model.FloorRoom3D{
		Floor:          floor,
		Biome:          model.BiomeForFloor(floor),
		IsBossFloor:    model.IsBossFloor(floor),
		HalfWidth:      model.RoomHalfWidth,
		Height:         model.RoomHeight,
		SpawnPos:       model.Vec3{X: 0, Y: 0, Z: 0},
		ExitPortal:     model.ExitPortal3D{Pos: model.Vec3{X: 0, Y: 98.5, Z: 0}, Radius: 1.8},
		Platforms:      platforms,
		LavaY:          model.BaseLavaStartY,
		LavaSpeed:      model.BaseLavaSpeed,
		LavaGraceTimer: 0,
	}
	p := model.NewPlayer3D(0, model.Vec3{X: 0, Y: 0, Z: 0})
	p.Grounded = true
	p.StandingPlatID = 1
	return &model.GameState3D{
		Phase:       model.PhasePlaying,
		FloorNumber: floor,
		Room:        room,
		Player:      p,
		Camera:      model.DefaultCamera3D(),
	}
}

func baseFloorPlatform() model.Platform3D {
	return model.Platform3D{
		ID:     1,
		Bounds: model.AABB3{Min: model.Vec3{X: -14, Y: -1, Z: -14}, Max: model.Vec3{X: 14, Y: 0, Z: 14}},
		Type:   model.PlatformNormal,
		Jiggle: model.NewJiggleSpring1D(240, 14, 0.35),
	}
}

func stepN(eng *physics.Engine, st *model.GameState3D, in model.InputState3D, sys model.ItemSystem3D, rng *rand.Rand, n int) bool {
	reached := false
	for i := 0; i < n; i++ {
		st.TickCount++
		if eng.Step(st, in, sys, rng, testDT) {
			reached = true
		}
		// Clear one-shot edges after the first tick.
		in.JumpPressed = false
		in.DashPressed = false
		in.PrimaryFirePressed = false
		in.MeleePressed = false
		in.GrapplePressed = false
		in.InteractPressed = false
		in.SwitchWeaponPressed = false
		in.ToggleCameraPressed = false
		in.BetCycleDelta = 0
	}
	return reached
}

func TestMovementLookPitchClampAndSlide(t *testing.T) {
	eng := physics.NewEngine()
	rng := rand.New(rand.NewSource(1))
	st := newTestState(1, []model.Platform3D{baseFloorPlatform()})

	// 1. Pitch clamp strictly to [-82°, +82°].
	max82 := 82.0 * math.Pi / 180.0
	eng.Step(st, model.InputState3D{LookDeltaY: 5.0}, nil, rng, testDT)
	if math.Abs(st.Player.Pitch-max82) > 1e-4 {
		t.Fatalf("expected pitch clamped to +82 deg (%.4f), got %.4f", max82, st.Player.Pitch)
	}
	eng.Step(st, model.InputState3D{LookDeltaY: -10.0}, nil, rng, testDT)
	if math.Abs(st.Player.Pitch+max82) > 1e-4 {
		t.Fatalf("expected pitch clamped to -82 deg (%.4f), got %.4f", -max82, st.Player.Pitch)
	}

	// Reset look to yaw=0 (facing -Z).
	st.Player.Yaw = 0
	st.Player.Pitch = 0

	// 2. Walk forward -> moves along -Z.
	startZ := st.Player.Pos.Z
	stepN(eng, st, model.InputState3D{MoveForward: 1.0}, nil, rng, 20)
	if st.Player.Pos.Z >= startZ-1.5 {
		t.Fatalf("expected forward movement along -Z, startZ=%.2f got %.2f", startZ, st.Player.Pos.Z)
	}

	// 3. Sprint forward -> reaches ~SprintSpeed (12 m/s).
	stepN(eng, st, model.InputState3D{MoveForward: 1.0, SprintHeld: true}, nil, rng, 30)
	if spd := st.Player.Vel.HorizontalLen(); spd < model.SprintSpeed*0.88 {
		t.Fatalf("expected sprint speed near %.1f, got %.2f", model.SprintSpeed, spd)
	}

	// 4. Crouch-slide burst -> triggers Sliding & bursts toward SlideInitialSpeed!
	eng.Step(st, model.InputState3D{MoveForward: 1.0, CrouchHeld: true}, nil, rng, testDT)
	if !st.Player.Sliding {
		t.Fatalf("expected player to enter crouch-slide from sprint")
	}
	if st.Player.Vel.HorizontalLen() < model.SlideInitialSpeed*0.92 {
		t.Fatalf("expected slide boost near %.1f, got %.2f", model.SlideInitialSpeed, st.Player.Vel.HorizontalLen())
	}
	if st.Player.AnimState != model.AnimSlide {
		t.Fatalf("expected AnimSlide, got %v", st.Player.AnimState)
	}
}

func TestJumpHeightDoubleJumpFlipAndBouncePad(t *testing.T) {
	eng := physics.NewEngine()
	rng := rand.New(rand.NewSource(2))
	st := newTestState(1, []model.Platform3D{baseFloorPlatform()})

	// Base jump height = 12.2^2 / (2*26) ≈ 2.86m.
	peakY := 0.0
	for i := 0; i < 60; i++ {
		in := model.InputState3D{JumpHeld: true}
		if i == 0 {
			in.JumpPressed = true
		}
		eng.Step(st, in, nil, rng, testDT)
		if st.Player.Pos.Y > peakY {
			peakY = st.Player.Pos.Y
		}
	}
	if peakY < 2.60 || peakY > 3.15 {
		t.Fatalf("expected base jump peak near 2.86m, got %.2fm", peakY)
	}

	// Double-jump triggers AnimDoubleJumpFlip with FlipAngle advancing 0 -> 2π.
	st.Player.Pos = model.Vec3{X: 0, Y: 0, Z: 0}
	st.Player.Vel = model.Vec3Zero()
	st.Player.Grounded = true
	st.Player.Stats.ExtraJumps = 1
	st.Player.JumpsRemaining = 1

	// First jump.
	stepN(eng, st, model.InputState3D{JumpPressed: true, JumpHeld: true}, nil, rng, 15)
	// Second air jump.
	eng.Step(st, model.InputState3D{JumpPressed: true, JumpHeld: true}, nil, rng, testDT)
	if st.Player.AnimState != model.AnimDoubleJumpFlip {
		t.Fatalf("expected AnimDoubleJumpFlip on air jump, got %v", st.Player.AnimState)
	}
	maxFlip := 0.0
	for i := 0; i < 24; i++ {
		eng.Step(st, model.InputState3D{JumpHeld: true}, nil, rng, testDT)
		if st.Player.FlipAngle > maxFlip {
			maxFlip = st.Player.FlipAngle
		}
	}
	if maxFlip < math.Pi*1.5 {
		t.Fatalf("expected FlipAngle to rotate near 2π during double-jump flip, max=%.2f", maxFlip)
	}

	// Bounce pad launch triggers high bounce + AnimBounceFlip + platform jiggle.
	bounce := model.Platform3D{
		ID:           2,
		Bounds:       model.AABB3{Min: model.Vec3{X: -2, Y: -0.5, Z: -2}, Max: model.Vec3{X: 2, Y: 0, Z: 2}},
		Type:         model.PlatformBounce,
		BounceFactor: 1.65,
		Jiggle:       model.NewJiggleSpring1D(220, 8, 0.42),
	}
	stBounce := newTestState(1, []model.Platform3D{bounce})
	stBounce.Player.Pos = model.Vec3{X: 0, Y: 0.5, Z: 0}
	stBounce.Player.Vel = model.Vec3{Y: -6.0}
	stBounce.Player.Grounded = false

	bPeak := 0.0
	sawBounceAnim := false
	for i := 0; i < 50; i++ {
		eng.Step(stBounce, model.InputState3D{}, nil, rng, testDT)
		if stBounce.Player.Pos.Y > bPeak {
			bPeak = stBounce.Player.Pos.Y
		}
		if stBounce.Player.AnimState == model.AnimBounceFlip {
			sawBounceAnim = true
		}
	}
	if bPeak < 5.5 {
		t.Fatalf("expected bounce pad launch > 5.5m, got %.2fm", bPeak)
	}
	if !sawBounceAnim {
		t.Fatalf("expected AnimBounceFlip on bounce pad launch")
	}
}

func TestWallRunAndWallJump(t *testing.T) {
	eng := physics.NewEngine()
	rng := rand.New(rand.NewSource(3))
	wallPanel := model.Platform3D{
		ID:     2,
		Bounds: model.AABB3{Min: model.Vec3{X: 3.0, Y: 0.0, Z: -12.0}, Max: model.Vec3{X: 3.6, Y: 10.0, Z: 4.0}},
		Type:   model.PlatformWallRun,
	}
	st := newTestState(5, []model.Platform3D{baseFloorPlatform(), wallPanel})
	// Airborne next to the right wall panel, moving forward (-Z) with yaw=0.
	st.Player.Pos = model.Vec3{X: 3.0 - model.PlayerRadius - 0.05, Y: 4.0, Z: 0}
	st.Player.Vel = model.Vec3{X: 0, Y: 0, Z: -9.5}
	st.Player.Yaw = 0
	st.Player.Grounded = false

	stepN(eng, st, model.InputState3D{MoveForward: 1.0, SprintHeld: true}, nil, rng, 15)
	if !st.Player.WallRunning {
		t.Fatalf("expected WallRunning=true along PlatformWallRun panel")
	}
	if st.Player.WallRunSide != 1 || st.Player.AnimState != model.AnimWallRunRight {
		t.Fatalf("expected right-side wall run (side=+1, AnimWallRunRight), got side=%d anim=%v", st.Player.WallRunSide, st.Player.AnimState)
	}
	if st.Player.CameraRoll >= -0.05 {
		t.Fatalf("expected negative CameraRoll banking away from right wall, got %.4f", st.Player.CameraRoll)
	}

	// Execute crisp 3D Wall-Jump!
	eng.Step(st, model.InputState3D{MoveForward: 1.0, JumpPressed: true, JumpHeld: true}, nil, rng, testDT)
	if st.Player.WallRunning {
		t.Fatalf("expected WallRunning=false after Wall-Jump")
	}
	if st.Player.Vel.Y < model.WallJumpUpVel*0.85 {
		t.Fatalf("expected strong upward wall-jump vel >= %.1f, got %.2f", model.WallJumpUpVel*0.85, st.Player.Vel.Y)
	}
	// Wall normal is (-1, 0, 0), so player should be kicked toward -X.
	if st.Player.Vel.X > -model.WallJumpOutVel*0.80 {
		t.Fatalf("expected outward wall-jump kick along -X, got Vel.X=%.2f", st.Player.Vel.X)
	}
	if st.Player.AnimState != model.AnimWallJump {
		t.Fatalf("expected AnimWallJump, got %v", st.Player.AnimState)
	}
}

func TestShortDurationSmoothWallClimb(t *testing.T) {
	eng := physics.NewEngine()
	rng := rand.New(rand.NewSource(4))
	// Tall smooth pillar directly ahead along -Z (yaw=0).
	pillar := model.Platform3D{
		ID:     2,
		Bounds: model.AABB3{Min: model.Vec3{X: -2.0, Y: 0.0, Z: -4.0}, Max: model.Vec3{X: 2.0, Y: 20.0, Z: -2.0}},
		Type:   model.PlatformSolid,
	}
	st := newTestState(1, []model.Platform3D{baseFloorPlatform(), pillar})
	st.Player.Pos = model.Vec3{X: 0, Y: 2.0, Z: -2.0 + model.PlayerRadius + 0.05}
	st.Player.Vel = model.Vec3{Y: 0}
	st.Player.Yaw = 0 // facing -Z into the pillar's +Z face
	st.Player.Grounded = false
	st.Player.WallClimbStamina = model.WallClimbMaxTime

	startY := st.Player.Pos.Y
	sawClimb := false
	climbedHeight := 0.0

	// Hold Forward + JumpHeld to climb vertically up the smooth wall until stamina runs out!
	for i := 0; i < 40; i++ {
		eng.Step(st, model.InputState3D{MoveForward: 1.0, JumpHeld: true}, nil, rng, testDT)
		if st.Player.WallClimbing {
			sawClimb = true
			if st.Player.AnimState != model.AnimWallClimb {
				t.Fatalf("expected AnimWallClimb while climbing, got %v", st.Player.AnimState)
			}
		}
		if st.Player.Pos.Y-startY > climbedHeight {
			climbedHeight = st.Player.Pos.Y - startY
		}
	}
	if !sawClimb {
		t.Fatalf("expected player to engage smooth WallClimbing on pillar")
	}
	if climbedHeight < 2.2 {
		t.Fatalf("expected smooth wall-climb to gain > 2.2m height, gained %.2fm", climbedHeight)
	}

	// Continue until WallClimbStamina is completely depleted -> must stop climbing!
	stepN(eng, st, model.InputState3D{MoveForward: 1.0, JumpHeld: true}, nil, rng, 35)
	if st.Player.WallClimbStamina > 0.01 {
		t.Fatalf("expected WallClimbStamina to deplete to 0, got %.3f", st.Player.WallClimbStamina)
	}
	if st.Player.WallClimbing {
		t.Fatalf("expected WallClimbing=false once stamina is depleted")
	}
}

func TestLedgeGrabMantleAndDrop(t *testing.T) {
	eng := physics.NewEngine()
	rng := rand.New(rand.NewSource(5))
	ledgePlat := model.Platform3D{
		ID:     2,
		Bounds: model.AABB3{Min: model.Vec3{X: -2.5, Y: 2.5, Z: -6.0}, Max: model.Vec3{X: 2.5, Y: 3.5, Z: -2.0}},
		Type:   model.PlatformNormal,
	}
	st := newTestState(1, []model.Platform3D{baseFloorPlatform(), ledgePlat})
	// Airborne near top edge (topY=3.5, feet at 2.1 -> diffY=1.4m within MantleMaxHeight±LedgeGrabVertTol).
	st.Player.Pos = model.Vec3{X: 0, Y: 2.1, Z: -2.0 + model.PlayerRadius + 0.12}
	st.Player.Vel = model.Vec3{Y: -1.0, Z: -2.0}
	st.Player.Yaw = 0 // facing -Z toward ledge
	st.Player.Grounded = false

	// Tick 1: should auto-grab the ledge!
	eng.Step(st, model.InputState3D{}, nil, rng, testDT)
	if !st.Player.LedgeGrabbing {
		t.Fatalf("expected automatic LedgeGrabbing near platform top edge")
	}
	if st.Player.AnimState != model.AnimLedgeHang {
		t.Fatalf("expected AnimLedgeHang, got %v", st.Player.AnimState)
	}

	// Press Jump to Mantle / Vault smoothly onto platform top!
	eng.Step(st, model.InputState3D{JumpPressed: true, JumpHeld: true}, nil, rng, testDT)
	if !st.Player.Mantling {
		t.Fatalf("expected Mantling=true after pressing Jump during ledge hang")
	}
	if st.Player.AnimState != model.AnimLedgeMantle {
		t.Fatalf("expected AnimLedgeMantle, got %v", st.Player.AnimState)
	}

	// Complete the vault arc (~0.28s = 17 ticks).
	stepN(eng, st, model.InputState3D{}, nil, rng, 25)
	if st.Player.Mantling {
		t.Fatalf("expected mantle to complete within 25 ticks")
	}
	if !st.Player.Grounded {
		t.Fatalf("expected player to be Grounded on top of platform after mantle")
	}
	if math.Abs(st.Player.Pos.Y-3.5) > 0.08 {
		t.Fatalf("expected player feet cleanly on platform top Y=3.5, got %.2f", st.Player.Pos.Y)
	}
	if st.Player.Pos.Z > -2.0 {
		t.Fatalf("expected player pulled onto platform interior (Z < -2.0), got Z=%.2f", st.Player.Pos.Z)
	}

	// Also verify Crouch drops cleanly off a ledge with LedgeCooldown.
	st.Player.Pos = model.Vec3{X: 0, Y: 2.1, Z: -2.0 + model.PlayerRadius + 0.12}
	st.Player.Vel = model.Vec3{Y: -1.0, Z: -2.0}
	st.Player.Grounded = false
	st.Player.LedgeCooldown = 0
	eng.Step(st, model.InputState3D{}, nil, rng, testDT)
	if !st.Player.LedgeGrabbing {
		t.Fatalf("expected second ledge grab")
	}
	eng.Step(st, model.InputState3D{CrouchHeld: true}, nil, rng, testDT)
	if st.Player.LedgeGrabbing || st.Player.LedgeCooldown <= 0 {
		t.Fatalf("expected Crouch to drop off ledge with positive LedgeCooldown")
	}
}

func TestFirstThirdPersonCameraToggleAndWallPullIn(t *testing.T) {
	eng := physics.NewEngine()
	rng := rand.New(rand.NewSource(6))
	st := newTestState(1, []model.Platform3D{baseFloorPlatform()})

	// Start in 1st-person (Blend == 0).
	eng.Step(st, model.InputState3D{}, nil, rng, testDT)
	if st.Camera.ThirdPerson || st.Camera.Blend > 0.01 {
		t.Fatalf("expected 1st-person default, ThirdPerson=%v Blend=%.2f", st.Camera.ThirdPerson, st.Camera.Blend)
	}

	// Press V (ToggleCameraPressed) -> blends smoothly toward 1.0.
	eng.Step(st, model.InputState3D{ToggleCameraPressed: true}, nil, rng, testDT)
	if !st.Player.ThirdPerson || !st.Camera.ThirdPerson {
		t.Fatalf("expected ThirdPerson=true after ToggleCameraPressed")
	}
	stepN(eng, st, model.InputState3D{}, nil, rng, 20)
	if st.Camera.Blend < 0.99 {
		t.Fatalf("expected Camera.Blend to reach 1.0, got %.2f", st.Camera.Blend)
	}
	openDist := st.Camera.ThirdPersonDist
	if openDist < model.ThirdPersonDist*0.85 {
		t.Fatalf("expected full 3rd-person dist in open space, got %.2f", openDist)
	}

	// Move player right up against the +Z shaft wall (Z=14.4) looking -Z (camera wants +Z behind player).
	st.Player.Pos = model.Vec3{X: 0, Y: 0, Z: 14.4}
	st.Player.Yaw = 0
	st.Player.Pitch = 0
	eng.Step(st, model.InputState3D{}, nil, rng, testDT)

	if st.Camera.Pos.Z >= model.RoomHalfWidth {
		t.Fatalf("expected 3rd-person camera never to clip outside shaft wall (+15), got Z=%.2f", st.Camera.Pos.Z)
	}
	if st.Camera.ThirdPersonDist >= openDist-1.5 {
		t.Fatalf("expected wall raycast pull-in to shorten ThirdPersonDist (open=%.2f, nearWall=%.2f)", openDist, st.Camera.ThirdPersonDist)
	}
}

func TestJiggleSpringResponseOnLandingAndRecoil(t *testing.T) {
	eng := physics.NewEngine()
	rng := rand.New(rand.NewSource(7))
	st := newTestState(1, []model.Platform3D{baseFloorPlatform()})
	st.Player.Pos = model.Vec3{X: 0, Y: 3.0, Z: 0}
	st.Player.Vel = model.Vec3{Y: -12.0}
	st.Player.Grounded = false

	// Fall until landing on base platform.
	landed := false
	for i := 0; i < 40; i++ {
		eng.Step(st, model.InputState3D{}, nil, rng, testDT)
		if st.Player.Grounded {
			landed = true
			break
		}
	}
	if !landed {
		t.Fatalf("expected player to land")
	}
	// Step 2 more ticks so spring integrates velocity into displacement.
	stepN(eng, st, model.InputState3D{}, nil, rng, 2)
	if math.Abs(st.Player.ViewJiggle.Pos.Y) < 1e-3 {
		t.Fatalf("expected landing impulse to excite ViewJiggle.Pos.Y, got %.6f", st.Player.ViewJiggle.Pos.Y)
	}
	if math.Abs(st.Room.Platforms[0].Jiggle.Pos) < 1e-3 {
		t.Fatalf("expected landing impulse to excite Platform3D.Jiggle.Pos, got %.6f", st.Room.Platforms[0].Jiggle.Pos)
	}

	// Fire ranged weapon -> excites WeaponJiggle recoil!
	st.Player.WeaponJiggle.Reset()
	eng.Step(st, model.InputState3D{PrimaryFirePressed: true}, nil, rng, testDT)
	eng.Step(st, model.InputState3D{}, nil, rng, testDT)
	if st.Player.WeaponJiggle.Pos.Len() < 1e-3 {
		t.Fatalf("expected ranged recoil to excite WeaponJiggle, got %+v", st.Player.WeaponJiggle.Pos)
	}
}

func TestGrappleParachuteThermalUpdraftAndMobilityAbilities(t *testing.T) {
	eng := physics.NewEngine()
	rng := rand.New(rand.NewSource(8))

	// Overhead platform to grapple onto at Y=10, Z=-8.
	overhead := model.Platform3D{
		ID:     2,
		Bounds: model.AABB3{Min: model.Vec3{X: -3, Y: 10, Z: -10}, Max: model.Vec3{X: 3, Y: 11, Z: -6}},
		Type:   model.PlatformNormal,
	}
	st := newTestState(1, []model.Platform3D{baseFloorPlatform(), overhead})
	st.Player.Stats.HasGrapple = true
	st.Player.Stats.HasParachute = true
	st.Player.Stats.ParachuteUpdraft = true
	st.Player.Yaw = 0
	st.Player.Pitch = 0.78 // aiming ~45° up toward overhead platform

	startPos := st.Player.Pos
	eng.Step(st, model.InputState3D{GrapplePressed: true, GrappleHeld: true}, nil, rng, testDT)
	if !st.Player.Grapple.Attached {
		t.Fatalf("expected 3D grapple to attach to overhead platform")
	}
	stepN(eng, st, model.InputState3D{GrappleHeld: true}, nil, rng, 20)
	if st.Player.Pos.Y <= startPos.Y+2.0 {
		t.Fatalf("expected grapple pull to lift player significantly, Y=%.2f", st.Player.Pos.Y)
	}
	if st.Player.AnimState != model.AnimGrappleSwing && st.Player.Grapple.Attached {
		t.Fatalf("expected AnimGrappleSwing while attached, got %v", st.Player.AnimState)
	}

	// Test Parachute + Correnti Termiche lava thermal updraft!
	stPara := newTestState(1, []model.Platform3D{baseFloorPlatform()})
	stPara.Room.LavaY = 2.0
	stPara.Player.Pos = model.Vec3{X: 0, Y: 10.0, Z: 0} // 8m above lava (< 18m thermal zone)
	stPara.Player.Vel = model.Vec3{Y: -8.0}
	stPara.Player.Grounded = false
	stPara.Player.Stats.HasParachute = true
	stPara.Player.Stats.ParachuteUpdraft = true

	stepN(eng, stPara, model.InputState3D{JumpHeld: true}, nil, rng, 25)
	if !stPara.Player.ParachuteOpen {
		t.Fatalf("expected ParachuteOpen=true while holding Jump while falling")
	}
	if stPara.Player.AnimState != model.AnimParachute {
		t.Fatalf("expected AnimParachute, got %v", stPara.Player.AnimState)
	}
	if stPara.Player.Vel.Y <= 0.5 {
		t.Fatalf("expected Correnti Termiche updraft to lift player upward (Vel.Y > 0.5), got %.2f", stPara.Player.Vel.Y)
	}

	// Base parachute without updraft caps fall speed near -3.2 m/s.
	stPara2 := newTestState(1, []model.Platform3D{baseFloorPlatform()})
	stPara2.Room.LavaY = -30.0 // far below thermal zone
	stPara2.Player.Pos = model.Vec3{X: 0, Y: 20.0, Z: 0}
	stPara2.Player.Vel = model.Vec3{Y: -12.0}
	stPara2.Player.Grounded = false
	stPara2.Player.Stats.HasParachute = true
	stepN(eng, stPara2, model.InputState3D{JumpHeld: true}, nil, rng, 15)
	if stPara2.Player.Vel.Y < -model.BaseParachuteFallSpeed-0.1 {
		t.Fatalf("expected parachute to cap downward velocity at -%.1f, got %.2f", model.BaseParachuteFallSpeed, stPara2.Player.Vel.Y)
	}
}

func TestMeleeAndRangedCombatCoinDropAndBossUnlock(t *testing.T) {
	eng := physics.NewEngine()
	itemSys := items.NewSystem()
	rng := rand.New(rand.NewSource(9))
	st := newTestState(20, []model.Platform3D{baseFloorPlatform()})
	st.Room.ExitPortal.Locked = true

	// Place a grounded enemy right in front of player (-Z).
	st.Room.Enemies = []model.Enemy3D{
		{
			ID:         100,
			Type:       model.EnemyCharger,
			Pos:        model.Vec3{X: 0, Y: 0, Z: -2.2},
			Radius:     0.6,
			Height:     1.6,
			HP:         30,
			MaxHP:      30,
			Alive:      true,
			CoinReward: 15,
			Jiggle:     model.NewJiggleSpring(160, 8, 0.35),
		},
	}

	// Quick Melee kills enemy, applies knockback, and spawns coin drop!
	eng.Step(st, model.InputState3D{MeleePressed: true}, itemSys, rng, testDT)
	if st.Room.Enemies[0].Alive {
		t.Fatalf("expected melee strike to kill 30HP enemy, remaining HP=%.1f", st.Room.Enemies[0].HP)
	}
	if len(st.Room.Coins) == 0 {
		t.Fatalf("expected killed enemy to spawn CoinDrops")
	}
	if st.Stats.EnemiesKilled != 1 {
		t.Fatalf("expected EnemiesKilled=1, got %d", st.Stats.EnemiesKilled)
	}

	// Switch weapon slot toggles 0 <-> 1.
	st.Player.AttackCooldown = 0
	eng.Step(st, model.InputState3D{SwitchWeaponPressed: true}, itemSys, rng, testDT)
	if st.Player.ActiveSlot != 1 {
		t.Fatalf("expected ActiveSlot=1 after SwitchWeaponPressed")
	}
	eng.Step(st, model.InputState3D{SwitchWeaponPressed: true}, itemSys, rng, testDT)
	if st.Player.ActiveSlot != 0 {
		t.Fatalf("expected ActiveSlot=0 after second SwitchWeaponPressed")
	}

	// Ranged weapon (Rail Carbine / Scatter Cannon) hits & defeats Boss -> unlocks ExitPortal!
	st.Player.RangedWeapon = model.WeaponScatterCannon
	st.Room.Boss = &model.Boss3D{
		Active:     true,
		BossType:   model.BossStoneColossus,
		Name:       model.BossStoneColossus.NameIT(),
		Pos:        model.Vec3{X: 0, Y: 0, Z: -7.0},
		Radius:     1.6,
		Height:     3.2,
		HP:         40,
		MaxHP:      900,
		CoinReward: 250,
		Jiggle:     model.NewJiggleSpring(110, 7, 0.5),
	}

	// Fire ranged weapon along -Z toward boss.
	eng.Step(st, model.InputState3D{PrimaryFirePressed: true}, itemSys, rng, testDT)
	if len(st.Room.Projectiles) < 2 {
		t.Fatalf("expected ScatterCannon to spawn multiple pellets, got %d", len(st.Room.Projectiles))
	}
	if st.Room.Projectiles[0].OwnerID != st.Player.ID {
		t.Fatalf("expected projectile OwnerID=%d, got %d", st.Player.ID, st.Room.Projectiles[0].OwnerID)
	}

	// Step projectiles until they strike and defeat the boss.
	stepN(eng, st, model.InputState3D{}, itemSys, rng, 20)
	if !st.Room.Boss.Defeated || st.Room.Boss.Active {
		t.Fatalf("expected ranged volley to defeat low-HP boss, HP=%.1f active=%v", st.Room.Boss.HP, st.Room.Boss.Active)
	}
	if st.Room.ExitPortal.Locked {
		t.Fatalf("expected defeating boss to unlock ExitPortal3D")
	}
}

func TestInteractablesChestSlotBetCycleIdolAndPickups(t *testing.T) {
	eng := physics.NewEngine()
	itemSys := items.NewSystem()
	rng := rand.New(rand.NewSource(10))
	st := newTestState(10, []model.Platform3D{baseFloorPlatform()})
	st.Player.Coins = 250

	// 1. Loot Chest nearby -> prompt & open.
	st.Room.Chests = []model.LootChest{
		{ID: 10, Pos: model.Vec3{X: 0, Y: 0, Z: -1.5}, LidJiggle: model.NewJiggleSpring1D(150, 6.2, 0.4)},
	}
	eng.Step(st, model.InputState3D{}, itemSys, rng, testDT)
	if !strings.Contains(st.InteractPrompt, "Cassa") {
		t.Fatalf("expected Italian Chest prompt, got %q", st.InteractPrompt)
	}
	eng.Step(st, model.InputState3D{InteractPressed: true}, itemSys, rng, testDT)
	if !st.Room.Chests[0].Opened {
		t.Fatalf("expected LootChest to be Opened after pressing E")
	}
	if st.Stats.ChestsOpened != 1 {
		t.Fatalf("expected ChestsOpened=1, got %d", st.Stats.ChestsOpened)
	}

	// 2. Slot Machine -> bet cycle (10 -> 50 -> 100) & spin deducts 100 coins & spins reels!
	st.Room.SlotMachines = []model.SlotMachine{
		{ID: 20, Pos: model.Vec3{X: 0, Y: 0, Z: -1.8}, SelectedTier: 0, LeverJiggle: model.NewJiggleSpring1D(190, 6.8, 0.45)},
	}
	eng.Step(st, model.InputState3D{BetCycleDelta: 1}, itemSys, rng, testDT)
	eng.Step(st, model.InputState3D{BetCycleDelta: 1}, itemSys, rng, testDT)
	if st.Room.SlotMachines[0].CurrentBet() != 100 {
		t.Fatalf("expected Slot bet cycled to 100, got %d", st.Room.SlotMachines[0].CurrentBet())
	}
	if !strings.Contains(st.InteractPrompt, "100 Monete") {
		t.Fatalf("expected Slot prompt with 100 Monete, got %q", st.InteractPrompt)
	}

	coinsBefore := st.Player.Coins
	eng.Step(st, model.InputState3D{InteractPressed: true}, itemSys, rng, testDT)
	if st.Player.Coins != coinsBefore-100 {
		t.Fatalf("expected 100 coins deducted (before=%d, after=%d)", coinsBefore, st.Player.Coins)
	}
	if !st.Room.SlotMachines[0].Spinning || st.Room.SlotMachines[0].SpinTimer <= 0 {
		t.Fatalf("expected SlotMachine to enter Spinning state")
	}
	// Finish spin animation.
	stepN(eng, st, model.InputState3D{}, itemSys, rng, 85)
	if st.Room.SlotMachines[0].Spinning {
		t.Fatalf("expected SlotMachine spin to finish after SlotSpinDuration")
	}

	// 3. Parkour Idol -> prompt & activation mutates IdolMod / marks Used.
	st.Room.SlotMachines = nil
	st.Room.Idols = []model.ParkourIdol{
		{ID: 30, Pos: model.Vec3{X: 0, Y: 0, Z: -1.6}, BobJiggle: model.NewJiggleSpring(75, 4.2, 0.35)},
	}
	eng.Step(st, model.InputState3D{}, itemSys, rng, testDT)
	if !strings.Contains(st.InteractPrompt, "Idolo") {
		t.Fatalf("expected Italian Idol prompt, got %q", st.InteractPrompt)
	}
	eng.Step(st, model.InputState3D{InteractPressed: true}, itemSys, rng, testDT)
	if !st.Room.Idols[0].Used {
		t.Fatalf("expected ParkourIdol to be marked Used after activation")
	}
	if st.Stats.IdolsActivated != 1 {
		t.Fatalf("expected IdolsActivated=1, got %d", st.Stats.IdolsActivated)
	}

	// 4. Coin magnet (via ItemMagnetCharm) & ItemDrop3D auto-collection.
	itemSys.ApplyPickup(&st.Player, model.ItemMagnetCharm)
	st.Room.Coins = []model.CoinDrop{
		{ID: 40, Pos: model.Vec3{X: 0, Y: 0.8, Z: -3.0}, Value: 25},
	}
	st.Room.Items = []model.ItemDrop3D{
		{ID: 41, ItemID: model.ItemSwiftSandals, Rarity: model.RarityCommon, Pos: model.Vec3{X: 0, Y: 0.8, Z: -0.6}, BaseY: 0.8},
	}
	cStart := st.Player.Coins
	stepN(eng, st, model.InputState3D{}, itemSys, rng, 30)
	if !st.Room.Coins[0].Collected || st.Player.Coins <= cStart {
		t.Fatalf("expected nearby coin to be magnetically pulled and collected (radius=%.2f, dist=%.2f)",
			st.Player.Stats.PickupRadius, st.Player.Pos.Dist(st.Room.Coins[0].Pos))
	}
	if !st.Room.Items[0].Collected || st.Player.Inventory[model.ItemSwiftSandals] != 1 {
		t.Fatalf("expected ItemDrop3D to be auto-collected and applied to inventory")
	}
}

func TestRisingLavaThermalShieldPhoenixAndExitPortal(t *testing.T) {
	eng := physics.NewEngine()
	rng := rand.New(rand.NewSource(11))

	// 1. Lava rises in +Y after grace period and Thermal Shield rescues player!
	st := newTestState(1, []model.Platform3D{baseFloorPlatform()})
	st.Room.LavaY = -0.5
	st.Room.LavaSpeed = 2.0
	st.Player.ShieldCharges = 1
	stepN(eng, st, model.InputState3D{}, nil, rng, 45)
	if st.Room.LavaY <= -0.5 {
		t.Fatalf("expected lava to rise in +Y")
	}
	if st.Player.ShieldCharges != 0 || !st.Player.Alive || st.Player.Pos.Y <= 0.5 {
		t.Fatalf("expected Thermal Shield to consume charge and launch player safely above lava (alive=%v Y=%.2f charges=%d)",
			st.Player.Alive, st.Player.Pos.Y, st.Player.ShieldCharges)
	}

	// 2. Phoenix Revive rescues player from lava and pushes lava down -18m.
	stPhx := newTestState(1, []model.Platform3D{baseFloorPlatform()})
	stPhx.Room.LavaY = 0.6
	stPhx.Player.Stats.PhoenixRevives = 1
	eng.Step(stPhx, model.InputState3D{}, nil, rng, testDT)
	if !stPhx.Player.Alive || !stPhx.Player.PhoenixUsed || stPhx.Room.LavaY > -15.0 {
		t.Fatalf("expected Phoenix revive to save player & push lava -18m (alive=%v used=%v lavaY=%.1f)",
			stPhx.Player.Alive, stPhx.Player.PhoenixUsed, stPhx.Room.LavaY)
	}

	// 3. Without saves, touching lava triggers PhaseGameOver.
	stDie := newTestState(1, []model.Platform3D{baseFloorPlatform()})
	stDie.Room.LavaY = 0.5
	stDie.Player.Pos = model.Vec3{X: 0, Y: 0, Z: 0}
	eng.Step(stDie, model.InputState3D{}, nil, rng, testDT)
	if stDie.Phase != model.PhaseGameOver || stDie.Player.Alive {
		t.Fatalf("expected PhaseGameOver on lethal lava contact, phase=%v alive=%v", stDie.Phase, stDie.Player.Alive)
	}

	// 4. Boss 80 LavaPulseOffset surge is respected via EffectiveLavaY().
	stSurge := newTestState(80, []model.Platform3D{baseFloorPlatform()})
	stSurge.Room.LavaY = -3.0
	stSurge.Room.Boss = &model.Boss3D{Active: true, LavaPulseOffset: 5.0}
	eng.Step(stSurge, model.InputState3D{}, nil, rng, testDT)
	if stSurge.Phase != model.PhaseGameOver {
		t.Fatalf("expected Boss LavaPulseOffset surge to count as lethal lava contact")
	}

	// 5. Exit Portal completes floor (and triggers PhaseVictory on Floor 100).
	stExit := newTestState(100, []model.Platform3D{baseFloorPlatform()})
	stExit.Room.ExitPortal = model.ExitPortal3D{Pos: model.Vec3{X: 0, Y: 1.0, Z: 0}, Radius: 1.8, Locked: false}
	stExit.Player.Pos = model.Vec3{X: 0, Y: 0, Z: 0}
	reached := eng.Step(stExit, model.InputState3D{}, nil, rng, testDT)
	if !reached {
		t.Fatalf("expected reachedExit=true when entering unlocked ExitPortal3D")
	}
	if stExit.Phase != model.PhaseVictory {
		t.Fatalf("expected PhaseVictory on clearing Floor 100, got %v", stExit.Phase)
	}
}

func TestMovingIceCrumbleRampPlatformsAndRingOut(t *testing.T) {
	eng := physics.NewEngine()
	rng := rand.New(rand.NewSource(12))

	// 1. Moving platform carries standing player along X.
	mover := model.Platform3D{
		ID:           1,
		Bounds:       model.AABB3FromCenterSize(model.Vec3{X: 0, Y: -0.5, Z: 0}, model.Vec3{X: 4, Y: 1, Z: 4}),
		Type:         model.PlatformMoving,
		MoveAxis:     model.Vec3{X: 1, Y: 0, Z: 0},
		MoveAmp:      4.0,
		MoveSpeed:    2.0,
		OriginCenter: model.Vec3{X: 0, Y: -0.5, Z: 0},
	}
	stMove := newTestState(28, []model.Platform3D{mover})
	stepN(eng, stMove, model.InputState3D{}, nil, rng, 20)
	if stMove.Player.Pos.X < 1.5 {
		t.Fatalf("expected moving platform to carry player in +X, got X=%.2f", stMove.Player.Pos.X)
	}

	// 2. Ice platform retains significantly more glide speed after releasing movement input.
	ice := model.Platform3D{
		ID:     1,
		Bounds: model.AABB3{Min: model.Vec3{X: -14, Y: -1, Z: -14}, Max: model.Vec3{X: 14, Y: 0, Z: 14}},
		Type:   model.PlatformIce,
	}
	stIce := newTestState(55, []model.Platform3D{ice})
	stIce.Player.OnIce = true
	stIce.Player.Vel = model.Vec3{Z: -8.0}
	stepN(eng, stIce, model.InputState3D{}, nil, rng, 15) // 0.25s coasting
	if stIce.Player.Vel.HorizontalLen() < 4.5 {
		t.Fatalf("expected ice low-friction glide to preserve speed > 4.5 m/s, got %.2f", stIce.Player.Vel.HorizontalLen())
	}

	// 3. Crumbling platform breaks after standing on it, then respawns.
	crumble := model.Platform3D{
		ID:     1,
		Bounds: model.AABB3{Min: model.Vec3{X: -3, Y: -0.6, Z: -3}, Max: model.Vec3{X: 3, Y: 0, Z: 3}},
		Type:   model.PlatformCrumble,
	}
	stCr := newTestState(18, []model.Platform3D{crumble})
	stCr.Room.LavaY = -50.0
	stepN(eng, stCr, model.InputState3D{}, nil, rng, 60) // 1.0s > 0.85s shake
	if !stCr.Room.Platforms[0].Broken {
		t.Fatalf("expected PlatformCrumble to break after 0.85s")
	}

	// 4. Ramp lets player walk smoothly uphill without snagging.
	ramp := model.Platform3D{
		ID:      2,
		Bounds:  model.AABB3{Min: model.Vec3{X: -2, Y: 0, Z: -6}, Max: model.Vec3{X: 2, Y: 2.0, Z: -1}},
		Type:    model.PlatformRamp,
		RampDir: model.Vec3{Z: -1}, // climbs toward -Z
	}
	stRamp := newTestState(8, []model.Platform3D{baseFloorPlatform(), ramp})
	stRamp.Player.Pos = model.Vec3{X: 0, Y: 0, Z: -0.5}
	stepN(eng, stRamp, model.InputState3D{MoveForward: 1.0}, nil, rng, 35)
	if stRamp.Player.Pos.Y < 1.0 {
		t.Fatalf("expected player to walk smoothly up PlatformRamp (Y > 1.0), got Y=%.2f Z=%.2f", stRamp.Player.Pos.Y, stRamp.Player.Pos.Z)
	}

	// 5. Enemy Lava Ring-Out awards +50% coin bonus directly to player!
	stRing := newTestState(1, []model.Platform3D{baseFloorPlatform()})
	stRing.Room.LavaY = 0.0
	stRing.Player.Pos = model.Vec3{X: 0, Y: 5.0, Z: 0}
	stRing.Player.Grounded = false
	stRing.Room.Enemies = []model.Enemy3D{
		{ID: 77, Type: model.EnemyCharger, Pos: model.Vec3{X: 5, Y: -0.5, Z: 0}, Alive: true, HP: 50, CoinReward: 20},
	}
	coinsStart := stRing.Player.Coins
	eng.Step(stRing, model.InputState3D{}, nil, rng, testDT)
	if stRing.Room.Enemies[0].Alive {
		t.Fatalf("expected enemy in lava to die via ring-out")
	}
	if stRing.Player.Coins != coinsStart+30 {
		t.Fatalf("expected +50%% RING-OUT coin bonus (+30), got +%d", stRing.Player.Coins-coinsStart)
	}
}

func TestDashBlinkJetpackAndWallClimbToMantleChain(t *testing.T) {
	eng := physics.NewEngine()
	rng := rand.New(rand.NewSource(13))

	// 1. Air-Dash bursts forward in 3D.
	stDash := newTestState(1, []model.Platform3D{baseFloorPlatform()})
	stDash.Player.Pos = model.Vec3{X: 0, Y: 4.0, Z: 0}
	stDash.Player.Grounded = false
	stDash.Player.Stats.HasAirDash = true
	eng.Step(stDash, model.InputState3D{DashPressed: true, MoveForward: 1.0}, nil, rng, testDT)
	if stDash.Player.DashTimer <= 0 || stDash.Player.Vel.Len() < model.BaseAirDashSpeed*0.9 {
		t.Fatalf("expected active Air-Dash burst, timer=%.2f vel=%.2f", stDash.Player.DashTimer, stDash.Player.Vel.Len())
	}

	// 2. Blink teleports cleanly along look direction without clipping walls.
	stBlink := newTestState(1, []model.Platform3D{baseFloorPlatform()})
	stBlink.Player.Stats.HasBlink = true
	stBlink.Player.Yaw = 0
	stBlink.Player.Pitch = 0
	eng.Step(stBlink, model.InputState3D{DashPressed: true}, nil, rng, testDT)
	if stBlink.Player.Pos.Z > -5.0 {
		t.Fatalf("expected Blink to teleport player forward along -Z, got Z=%.2f", stBlink.Player.Pos.Z)
	}

	// 3. Jetpack thrusts upward while holding Jump and consumes fuel.
	stJet := newTestState(1, []model.Platform3D{baseFloorPlatform()})
	stJet.Player.Pos = model.Vec3{X: 0, Y: 3.0, Z: 0}
	stJet.Player.Grounded = false
	stJet.Player.Stats.HasJetpack = true
	stJet.Player.Stats.JetpackFuelMax = model.BaseJetpackFuel
	stJet.Player.JetpackFuel = model.BaseJetpackFuel
	stepN(eng, stJet, model.InputState3D{JumpHeld: true}, nil, rng, 30)
	if stJet.Player.Pos.Y <= 4.2 || stJet.Player.JetpackFuel >= model.BaseJetpackFuel {
		t.Fatalf("expected Jetpack to lift player and drain fuel (Y=%.2f fuel=%.2f)", stJet.Player.Pos.Y, stJet.Player.JetpackFuel)
	}

	// 4. Wall-Climb chaining seamlessly into Mantle onto top of a 4.0m smooth block!
	block := model.Platform3D{
		ID:     2,
		Bounds: model.AABB3{Min: model.Vec3{X: -2.0, Y: 0.0, Z: -10.0}, Max: model.Vec3{X: 2.0, Y: 4.0, Z: -2.0}},
		Type:   model.PlatformSolid,
	}
	stChain := newTestState(1, []model.Platform3D{baseFloorPlatform(), block})
	stChain.Player.Pos = model.Vec3{X: 0, Y: 1.4, Z: -2.0 + model.PlayerRadius + 0.05}
	stChain.Player.Grounded = false
	stChain.Player.Yaw = 0
	stChain.Player.WallClimbStamina = model.WallClimbMaxTime

	sawMantle := false
	for i := 0; i < 45; i++ {
		eng.Step(stChain, model.InputState3D{MoveForward: 1.0, JumpHeld: true}, nil, rng, testDT)
		if stChain.Player.Mantling {
			sawMantle = true
		}
	}
	if !sawMantle {
		t.Fatalf("expected Wall-Climb to trigger Mantle at top of block")
	}
	if !stChain.Player.Grounded || math.Abs(stChain.Player.Pos.Y-4.0) > 0.15 {
		t.Fatalf("expected Wall-Climb to chain seamlessly into Mantle onto top Y=4.0, got grounded=%v Y=%.2f",
			stChain.Player.Grounded, stChain.Player.Pos.Y)
	}
}

func TestVerifierFixesBossRewardsBulwarkAndCameraShakeBounds(t *testing.T) {
	eng := physics.NewEngine()
	itemSys := items.NewSystem()
	rng := rand.New(rand.NewSource(99))

	// 1. Stunned Boss receives 1.5x crit; defeating Boss resets ShieldActive & LavaPulseOffset,
	// spawns guaranteed Ultra Rare LootChest on F60+ (Super Rare on F20/F40), and spawns 16 coins!
	st := newTestState(80, []model.Platform3D{baseFloorPlatform()})
	st.Room.LavaY = -20.0
	st.Room.ExitPortal.Locked = true
	st.Player.MeleeWeapon = model.WeaponKineticBlade
	blade, _ := itemSys.GetWeapon(model.WeaponKineticBlade)

	st.Room.Boss = &model.Boss3D{
		Active:          true,
		BossType:        model.BossObsidianLeviathan,
		Name:            model.BossObsidianLeviathan.NameIT(),
		Level:           80,
		Pos:             model.Vec3{X: 0, Y: 0, Z: -2.2},
		Radius:          1.6,
		Height:          3.2,
		HP:              blade.Damage*1.5 + 10.0,
		MaxHP:           2500,
		State:           model.EnemyStunned,
		ShieldActive:    true,
		LavaPulseOffset: 12.0,
		CoinReward:      950,
		Jiggle:          model.NewJiggleSpring(110, 7, 0.5),
	}

	// Hit 1: stunned boss should take full 1.5x crit damage (bypassing shield while stunned).
	hpBefore := st.Room.Boss.HP
	eng.Step(st, model.InputState3D{MeleePressed: true}, itemSys, rng, testDT)
	dealt := hpBefore - st.Room.Boss.HP
	expectedCrit := blade.Damage * 1.5
	if math.Abs(dealt-expectedCrit) > 0.5 {
		t.Fatalf("expected 1.5x stunned boss crit (%.1f), dealt %.1f", expectedCrit, dealt)
	}

	// Hit 2: kill the boss -> verify rewards and resets.
	st.Player.AttackCooldown = 0
	eng.Step(st, model.InputState3D{MeleePressed: true}, itemSys, rng, testDT)
	if !st.Room.Boss.Defeated || st.Room.Boss.Active {
		t.Fatalf("expected boss defeated")
	}
	if st.Room.Boss.ShieldActive || st.Room.Boss.LavaPulseOffset != 0 {
		t.Fatalf("expected ShieldActive=false and LavaPulseOffset=0 after boss defeat, got shield=%v lavaOff=%.2f",
			st.Room.Boss.ShieldActive, st.Room.Boss.LavaPulseOffset)
	}
	if len(st.Room.Chests) != 1 || st.Room.Chests[0].GuaranteedMinRarity != model.RarityUltraRare {
		t.Fatalf("expected guaranteed Ultra Rare Boss reward LootChest on F80, got %+v", st.Room.Chests)
	}
	if len(st.Room.Coins) != 16 {
		t.Fatalf("expected 16-coin boss shower burst, got %d coins", len(st.Room.Coins))
	}

	// 2. EnemyBulwark: Gravity Hammer shatters shield & stuns; stunned Bulwark takes full unreduced damage.
	stB := newTestState(35, []model.Platform3D{baseFloorPlatform()})
	stB.Player.MeleeWeapon = model.WeaponGravityHammer
	hammer, _ := itemSys.GetWeapon(model.WeaponGravityHammer)
	stB.Room.Enemies = []model.Enemy3D{
		{
			ID:     201,
			Type:   model.EnemyBulwark,
			Pos:    model.Vec3{X: 0, Y: 0, Z: -2.0},
			Yaw:    math.Pi, // facing +Z directly toward player at (0,0,0)
			Radius: 0.7,
			Height: 1.8,
			HP:     300,
			MaxHP:  300,
			Alive:  true,
			State:  model.EnemyPatrol,
		},
	}
	eng.Step(stB, model.InputState3D{MeleePressed: true}, itemSys, rng, testDT)
	if stB.Room.Enemies[0].State != model.EnemyStunned || stB.Room.Enemies[0].StunTimer <= 0 {
		t.Fatalf("expected GravityHammer to shatter Bulwark shield and stun it, state=%v stun=%.2f",
			stB.Room.Enemies[0].State, stB.Room.Enemies[0].StunTimer)
	}
	if math.Abs((300-stB.Room.Enemies[0].HP)-hammer.Damage) > 0.5 {
		t.Fatalf("expected full hammer damage %.1f on Bulwark, got %.1f", hammer.Damage, 300-stB.Room.Enemies[0].HP)
	}
	// Follow-up hit with KineticBlade while stunned must deal full damage (no frontal 0.35x shield reduction!).
	stB.Player.MeleeWeapon = model.WeaponKineticBlade
	stB.Player.AttackCooldown = 0
	stB.Room.Enemies[0].Pos = model.Vec3{X: 0, Y: 0, Z: -2.0}
	hpStunnedBefore := stB.Room.Enemies[0].HP
	eng.Step(stB, model.InputState3D{MeleePressed: true}, itemSys, rng, testDT)
	if math.Abs((hpStunnedBefore-stB.Room.Enemies[0].HP)-blade.Damage) > 0.5 {
		t.Fatalf("expected stunned Bulwark to take full unreduced blade damage %.1f, got %.1f",
			blade.Damage, hpStunnedBefore-stB.Room.Enemies[0].HP)
	}

	// 3. Camera.Pos never clips shaft walls during heavy screen shake & Camera.Jiggle (no double-application).
	stCam := newTestState(1, []model.Platform3D{baseFloorPlatform()})
	stCam.Player.ThirdPerson = true
	stCam.Camera.ThirdPerson = true
	stCam.Camera.Blend = 1.0
	stCam.Player.Pos = model.Vec3{X: 0, Y: 1.0, Z: 14.5}
	stCam.Player.Yaw = 0
	stCam.TriggerShake(0.5, 0.45)
	stCam.Camera.Jiggle.Pos = model.Vec3{Z: 0.35}
	eng.Step(stCam, model.InputState3D{}, nil, rng, testDT)
	if stCam.Camera.Pos.Z >= model.RoomHalfWidth {
		t.Fatalf("expected Camera.Pos strictly inside shaft wall (< %.1f) even with shake+jiggle, got Z=%.3f",
			model.RoomHalfWidth, stCam.Camera.Pos.Z)
	}
	if stCam.Camera.ShakeTime >= 0.5 {
		t.Fatalf("expected Camera.ShakeTime to decay, got %.3f", stCam.Camera.ShakeTime)
	}
}

