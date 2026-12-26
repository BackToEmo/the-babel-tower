package render

import (
	"image/color"
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"the-babel-tower/internal/model"
)

func TestProjectionRightHandedYUp(t *testing.T) {
	pipe := NewPipeline3D(model.ScreenWidth, model.ScreenHeight)
	cam := model.DefaultCamera3D()
	cam.Pos = model.Vec3{X: 0, Y: 2, Z: 0}
	cam.Yaw = 0 // faces -Z
	cam.Pitch = 0
	cam.Roll = 0
	pipe.SetCamera(cam, 0)

	// Center point directly ahead along -Z maps to exact viewport center.
	sx, sy, depth, vis := pipe.ProjectPoint(model.Vec3{X: 0, Y: 2, Z: -10})
	if !vis {
		t.Fatalf("expected point at (0,2,-10) to be visible")
	}
	if math.Abs(sx-640) > 1e-4 || math.Abs(sy-360) > 1e-4 || math.Abs(depth-10) > 1e-4 {
		t.Fatalf("center projection mismatch: got (%v,%v) depth=%v, want (640,360) depth=10", sx, sy, depth)
	}

	// +X maps to the right of screen center; +Y maps above screen center (smaller screen Y).
	sxR, syU, _, visRU := pipe.ProjectPoint(model.Vec3{X: 3, Y: 5, Z: -10})
	if !visRU || !(sxR > 640) || !(syU < 360) {
		t.Fatalf("expected (+X,+Y) to project right & up: sx=%v sy=%v vis=%v", sxR, syU, visRU)
	}

	// Point behind camera (+Z when Yaw=0) must be invisible.
	_, _, _, visBack := pipe.ProjectPoint(model.Vec3{X: 0, Y: 2, Z: 5})
	if visBack {
		t.Fatalf("expected point behind camera to have vis=false")
	}
}

func TestNearPlaneClippingNoNaNOrInversion(t *testing.T) {
	pipe := NewPipeline3D(model.ScreenWidth, model.ScreenHeight)
	cam := model.DefaultCamera3D()
	cam.Pos = model.Vec3{X: 0, Y: 0, Z: 0}
	pipe.SetCamera(cam, 0)

	// Case 1: 1 vertex in front of near plane, 2 behind -> produces 1 clipped triangle.
	pipe.Reset()
	pipe.AddTri(
		model.Vec3{X: 0, Y: 0.5, Z: -3.0},  // in front (vz = 3.0)
		model.Vec3{X: -1.0, Y: -0.5, Z: 1}, // behind (vz = -1.0)
		model.Vec3{X: 1.0, Y: -0.5, Z: 1},  // behind (vz = -1.0)
		rgba(200, 120, 80, 255), triDoubleSided,
	)
	if pipe.ClippedTris != 1 || pipe.TriCount() != 1 {
		t.Fatalf("1-inside near clip: ClippedTris=%d TriCount=%d, want 1 and 1", pipe.ClippedTris, pipe.TriCount())
	}

	// Case 2: 2 vertices in front of near plane, 1 behind -> produces 2 clipped triangles.
	pipe.Reset()
	pipe.AddTri(
		model.Vec3{X: -1.0, Y: -0.5, Z: -4.0}, // in front
		model.Vec3{X: 1.0, Y: -0.5, Z: -4.0},  // in front
		model.Vec3{X: 0, Y: 0.5, Z: 0.5},      // behind
		rgba(100, 200, 240, 255), triDoubleSided,
	)
	if pipe.ClippedTris != 1 || pipe.TriCount() != 2 {
		t.Fatalf("2-inside near clip: ClippedTris=%d TriCount=%d, want 1 and 2", pipe.ClippedTris, pipe.TriCount())
	}

	// Verify all projected vertices are finite and have depth >= Near.
	for i, tri := range pipe.tris {
		coords := []float32{tri.x0, tri.y0, tri.x1, tri.y1, tri.x2, tri.y2, tri.depth}
		for _, v := range coords {
			if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
				t.Fatalf("tri %d has non-finite coordinate: %+v", i, tri)
			}
		}
		if float64(tri.depth) < pipe.Near-1e-4 {
			t.Fatalf("tri %d depth %v < near %v", i, tri.depth, pipe.Near)
		}
	}
}

func TestBackfaceCulling(t *testing.T) {
	pipe := NewPipeline3D(model.ScreenWidth, model.ScreenHeight)
	cam := model.DefaultCamera3D()
	cam.Pos = model.Vec3{X: 0, Y: 0, Z: 0}
	pipe.SetCamera(cam, 0)

	// Front-facing CCW triangle at z = -5 (normal points +Z toward camera).
	a := model.Vec3{X: -1, Y: -1, Z: -5}
	b := model.Vec3{X: 1, Y: -1, Z: -5}
	c := model.Vec3{X: 0, Y: 1, Z: -5}

	pipe.Reset()
	pipe.AddTri(a, b, c, rgba(220, 220, 220, 255), triDefault)
	if pipe.TriCount() != 1 {
		t.Fatalf("front-facing triangle should not be culled, got TriCount=%d", pipe.TriCount())
	}

	// Reversed winding (normal points -Z away from camera) must be culled.
	pipe.Reset()
	pipe.AddTri(a, c, b, rgba(220, 220, 220, 255), triDefault)
	if pipe.TriCount() != 0 {
		t.Fatalf("back-facing triangle should be culled, got TriCount=%d", pipe.TriCount())
	}

	// Double-sided flag must keep reversed winding visible.
	pipe.Reset()
	pipe.AddTri(a, c, b, rgba(220, 220, 220, 255), triDoubleSided)
	if pipe.TriCount() != 1 {
		t.Fatalf("double-sided back-facing triangle should be kept, got TriCount=%d", pipe.TriCount())
	}
}

func TestFlatShadingLavaUnderglowAndFog(t *testing.T) {
	pipe := NewPipeline3D(model.ScreenWidth, model.ScreenHeight)
	pipe.SetEnvironment(model.BiomeStoneFoundations, 0.0)
	base := rgba(180, 180, 180, 255)

	// Upward face high above lava should be brighter than downward face high above lava.
	topCol := pipe.ShadeFlat(base, model.Vec3{Y: 1}, model.Vec3{Y: 50}, 10.0, triDefault)
	botCol := pipe.ShadeFlat(base, model.Vec3{Y: -1}, model.Vec3{Y: 50}, 10.0, triDefault)
	if !(topCol.R > botCol.R && topCol.G > botCol.G) {
		t.Fatalf("expected top face (%+v) brighter than underside (%+v)", topCol, botCol)
	}

	// Underside close to lava (Y = 2m) must receive warm orange-red molten lava underglow.
	nearLava := pipe.ShadeFlat(base, model.Vec3{Y: -1}, model.Vec3{Y: 2.0}, 10.0, triDefault)
	if !(nearLava.R > botCol.R+25) {
		t.Fatalf("expected strong red lava underglow near LavaY: nearLava=%+v farBot=%+v", nearLava, botCol)
	}

	// Far geometry (depth = 105m) should blend strongly toward biome FogColor.
	farCol := pipe.ShadeFlat(rgba(20, 20, 20, 255), model.Vec3{Y: 1}, model.Vec3{Y: 50}, 105.0, triDefault)
	fog := pipe.Theme.FogColor
	if math.Abs(float64(farCol.R)-float64(fog.R)) > 45 {
		t.Fatalf("expected far triangle (%+v) to blend closely toward FogColor (%+v)", farCol, fog)
	}
}

func TestBiomeThemesDistinctAndOpaque(t *testing.T) {
	biomes := []model.BiomeType{
		model.BiomeStoneFoundations,
		model.BiomeHangingGardens,
		model.BiomeClockworkFoundry,
		model.BiomeObsidianSpire,
		model.BiomeCelestialCrown,
	}
	seenFog := make(map[[3]uint8]model.BiomeType)
	for _, b := range biomes {
		th := ThemeForBiome(b)
		if th.FogColor.A != 255 || th.PlatformTop.A != 255 || th.AccentColor.A != 255 {
			t.Errorf("biome %v has non-opaque core theme colors: %+v", b, th)
		}
		key := [3]uint8{th.FogColor.R, th.FogColor.G, th.FogColor.B}
		if prev, dup := seenFog[key]; dup {
			t.Errorf("biome %v shares identical FogColor with %v", b, prev)
		}
		seenFog[key] = b
	}
}

func TestAll17ParkourAnimStatesValidPoses(t *testing.T) {
	states := []model.ParkourAnimState{
		model.AnimIdle,
		model.AnimRun,
		model.AnimSprint,
		model.AnimJump,
		model.AnimDoubleJumpFlip,
		model.AnimFall,
		model.AnimSlide,
		model.AnimWallRunLeft,
		model.AnimWallRunRight,
		model.AnimWallClimb,
		model.AnimWallJump,
		model.AnimLedgeHang,
		model.AnimLedgeMantle,
		model.AnimGrappleSwing,
		model.AnimParachute,
		model.AnimMeleeSlash,
		model.AnimBounceFlip,
	}
	if len(states) != 17 {
		t.Fatalf("expected 17 ParkourAnimState values, got %d", len(states))
	}

	r := NewRenderer()
	cam := model.DefaultCamera3D()
	cam.Pos = model.Vec3{X: 0, Y: 2.5, Z: 5.5}
	cam.Blend = 1.0
	r.pipe.SetCamera(cam, 12)

	for _, st := range states {
		for _, animT := range []float64{0.0, 0.14, 0.45, 1.25} {
			pl := model.NewPlayer3D(0, model.Vec3{X: 0, Y: 0, Z: 0})
			pl.AnimState = st
			pl.AnimTime = animT
			pl.FlipAngle = animT * 10.0
			pl.ParachuteOpen = st == model.AnimParachute
			pl.MeleeSwingTimer = 0.15

			pose := ComputeParkourPose(pl, 30)
			vals := []float64{
				pose.HipOffsetY, pose.TorsoPitch, pose.TorsoRoll, pose.TorsoYaw,
				pose.FlipPitch, pose.LArmPitch, pose.RArmPitch, pose.LThighPitch, pose.RThighPitch,
			}
			for _, v := range vals {
				if math.IsNaN(v) || math.IsInf(v, 0) {
					t.Fatalf("state %v animT=%v produced non-finite pose value: %+v", st, animT, pose)
				}
			}

			// Also verify full 12-part 3rd-person character geometry builds cleanly without panic.
			r.pipe.Reset()
			r.drawThirdPersonPlayer(pl, 30, false)
			if r.pipe.TriCount() == 0 {
				t.Fatalf("state %v animT=%v generated 0 visible triangles", st, animT)
			}
		}
	}
}

func makeRichTestState() *model.GameState3D {
	room := &model.FloorRoom3D{
		Floor:          20,
		Biome:          model.BiomeStoneFoundations,
		IsBossFloor:    true,
		HalfWidth:      model.RoomHalfWidth,
		Height:         model.RoomHeight,
		SpawnPos:       model.Vec3{X: 0, Y: 1, Z: 0},
		ExitPortal:     model.ExitPortal3D{Pos: model.Vec3{X: 0, Y: 22, Z: -10}, Radius: 1.8, Locked: true},
		LavaY:          -1.5,
		LavaGraceTimer: 0,
		ElapsedTime:    4.25,
	}

	// All 8 PlatformTypes.
	platTypes := []model.PlatformType{
		model.PlatformNormal, model.PlatformSolid, model.PlatformWallRun,
		model.PlatformCrumble, model.PlatformBounce, model.PlatformMoving,
		model.PlatformIce, model.PlatformRamp,
	}
	for i, pt := range platTypes {
		x := float64(i%4)*5.0 - 7.5
		z := -4.0 - float64(i/4)*6.0
		y := 1.0 + float64(i)*1.5
		p := model.Platform3D{
			ID:           i + 1,
			Bounds:       model.AABB3FromCenterSize(model.Vec3{X: x, Y: y, Z: z}, model.Vec3{X: 3.4, Y: 0.6, Z: 3.4}),
			Type:         pt,
			OriginCenter: model.Vec3{X: x, Y: y, Z: z},
			MoveAxis:     model.Vec3{X: 1},
			MoveAmp:      2.5,
			RampDir:      model.Vec3{Z: -1},
			OnMainPath:   i == 0,
			Jiggle:       model.JiggleSpring1D{Pos: 0.15},
		}
		if pt == model.PlatformCrumble {
			p.CrumbleState = 1
		}
		room.Platforms = append(room.Platforms, p)
	}

	// All 6 EnemyTypes.
	enemyTypes := []model.EnemyType{
		model.EnemyCharger, model.EnemyCrusher, model.EnemyBulwark,
		model.EnemyWindImp, model.EnemyDrone, model.EnemyWraith,
	}
	for i, et := range enemyTypes {
		room.Enemies = append(room.Enemies, model.Enemy3D{
			ID:        100 + i,
			Type:      et,
			Flying:    et.IsFlying(),
			Pos:       model.Vec3{X: float64(i)*2.5 - 6.0, Y: 4.0 + float64(i), Z: -11.0},
			Radius:    0.65,
			Height:    1.6,
			HP:        40,
			MaxHP:     80,
			State:     model.EnemyTelegraph,
			StunTimer: 0.5,
			Alive:     true,
		})
	}

	// Interactables, coins, items, projectiles.
	room.Chests = []model.LootChest{
		{ID: 1, Pos: model.Vec3{X: -4, Y: 1.5, Z: -6}, GuaranteedMinRarity: model.RarityRare, Opened: true, LidJiggle: model.JiggleSpring1D{Pos: 0.2}},
	}
	room.SlotMachines = []model.SlotMachine{
		{ID: 2, Pos: model.Vec3{X: 4, Y: 1.5, Z: -6}, Spinning: true, LeverJiggle: model.JiggleSpring1D{Pos: 0.25}},
	}
	room.Idols = []model.ParkourIdol{
		{ID: 3, Pos: model.Vec3{X: 0, Y: 2.0, Z: -9}, BobPhase: 0.5},
	}
	room.Coins = []model.CoinDrop{
		{ID: 4, Pos: model.Vec3{X: 1, Y: 2.5, Z: -5}, Value: 5},
	}
	room.Items = []model.ItemDrop3D{
		{ID: 5, ItemID: model.ItemGrapplingHook, Rarity: model.RarityUltraRare, Pos: model.Vec3{X: -2, Y: 2.5, Z: -5}},
	}
	room.Projectiles = []model.Projectile3D{
		{ID: 6, Pos: model.Vec3{X: 0, Y: 4, Z: -7}, Vel: model.Vec3{Z: -20}, Radius: 0.2, FromPlayer: true, Active: true},
	}

	room.Boss = &model.Boss3D{
		Active:       true,
		BossType:     model.BossStoneColossus,
		Name:         model.BossStoneColossus.NameIT(),
		Title:        model.BossStoneColossus.TitleIT(),
		Level:        20,
		Phase:        2,
		Pos:          model.Vec3{X: 0, Y: 8, Z: -12},
		Radius:       2.4,
		Height:       5.0,
		HP:           450,
		MaxHP:        900,
		State:        model.EnemyTelegraph,
		ShieldActive: true,
	}

	pl := model.NewPlayer3D(0, model.Vec3{X: 0, Y: 1.2, Z: 2.0})
	pl.Stats.HasGrapple = true
	pl.Stats.HasParachute = true
	pl.Stats.HasAirDash = true
	pl.Grapple = model.GrappleState3D{Active: true, Attached: true, Anchor: model.Vec3{X: 2, Y: 12, Z: -8}}
	pl.ParachuteOpen = true
	pl.WallClimbing = true
	pl.WallClimbStamina = 0.45
	pl.ShieldCharges = 1
	pl.MeleeSwingTimer = 0.14
	pl.Inventory[model.ItemGrapplingHook] = 1
	pl.ItemOrder = []model.ItemID{model.ItemGrapplingHook}
	pl.ActiveSynergies = []model.SynergyID{model.SynergySkyHook}

	cam := model.DefaultCamera3D()
	cam.Pos = pl.EyePos()
	cam.Yaw = 0
	cam.Pitch = 0.12

	return &model.GameState3D{
		Phase:          model.PhasePlaying,
		FloorNumber:    20,
		Room:           room,
		Player:         pl,
		RemotePlayers:  []model.Player3D{model.NewPlayer3D(1, model.Vec3{X: 3, Y: 1.5, Z: -4})},
		Camera:         cam,
		InteractPrompt: "[E] Slot Machine - Puntata: 100 Monete [Q/Rotella]",
		Particles: []model.Particle3D{
			{Pos: model.Vec3{X: 0, Y: 3, Z: -6}, Size: 0.25, Color: color.RGBA{R: 255, G: 180, B: 60, A: 255}, Life: 0.5, MaxLife: 1.0},
		},
		DamageNumbers: []model.DamageNumber3D{
			{Pos: model.Vec3{X: 0, Y: 6, Z: -11}, Text: "78!", Color: color.RGBA{R: 255, G: 210, B: 60, A: 255}, Life: 0.6, MaxLife: 0.85, Crit: true},
		},
		Notifications: []model.Notification{
			{Title: "SINERGIA SBLOCCATA", Subtitle: "Fionda del Cielo", Color: model.RarityUltraRare.Color(), Timer: 2.0, MaxTimer: 3.0},
		},
		TickCount: 120,
	}
}

func TestBuildSceneAllBossesAndWeapons(t *testing.T) {
	r := NewRenderer()
	state := makeRichTestState()

	bosses := []model.BossType{
		model.BossStoneColossus,
		model.BossWindSeraph,
		model.BossClockworkForger,
		model.BossObsidianLeviathan,
		model.BossBabelArchitect,
	}
	weapons := []model.WeaponID{
		model.WeaponShardPistol,
		model.WeaponScatterCannon,
		model.WeaponRailCarbine,
		model.WeaponKineticBlade,
		model.WeaponGravityHammer,
		model.WeaponPulseGauntlets,
	}

	for bi, bt := range bosses {
		state.Room.Boss.BossType = bt
		state.Room.Boss.Name = bt.NameIT()
		state.Player.RangedWeapon = weapons[bi%3]
		state.Player.MeleeWeapon = weapons[3+bi%3]
		state.Player.ActiveSlot = bi % 2

		// 1st-person pass
		state.Camera.Blend = 0.0
		state.Camera.ThirdPerson = false
		r.BuildScene(state)
		r.pipe.SortAndBuildBuffers()
		if r.pipe.TriCount() < 100 {
			t.Fatalf("boss %v 1st-person scene too few triangles: %d", bt, r.pipe.TriCount())
		}

		// 3rd-person pass
		state.Camera.Blend = 1.0
		state.Camera.ThirdPerson = true
		state.Camera.Pos = state.Player.Pos.Add(model.Vec3{Y: 2.1, Z: 5.0})
		r.BuildScene(state)
		r.pipe.SortAndBuildBuffers()
		if r.pipe.TriCount() < 120 {
			t.Fatalf("boss %v 3rd-person scene too few triangles: %d", bt, r.pipe.TriCount())
		}
	}
}

func TestOffscreenDrawSmoke(t *testing.T) {
	r := NewRenderer()
	state := makeRichTestState()
	screen := ebiten.NewImage(model.ScreenWidth, model.ScreenHeight)
	defer screen.Deallocate()

	phases := []model.GamePhase{
		model.PhaseTitle,
		model.PhasePlaying,
		model.PhaseFloorTransition,
		model.PhasePaused,
		model.PhaseGameOver,
		model.PhaseVictory,
	}
	for _, ph := range phases {
		state.Phase = ph
		r.Draw(screen, state, nil)
	}

	// Verify 3rd-person offscreen Draw as well.
	state.Phase = model.PhasePlaying
	state.Camera.ThirdPerson = true
	state.Camera.Blend = 1.0
	state.Camera.Pos = state.Player.Pos.Add(model.Vec3{Y: 2.2, Z: 5.2})
	r.Draw(screen, state, nil)

	// Nil safety.
	r.Draw(nil, state, nil)
	r.Draw(screen, nil, nil)
}

func TestFontMeasureAndTruncateItalian(t *testing.T) {
	w, h := MeasureText("Velocità 1ª/3ª 360°", 2)
	if w <= 0 || h != 14 {
		t.Fatalf("unexpected MeasureText = (%v, %v)", w, h)
	}
	trunc := TruncateText("Fondamenta di Pietra", 1, 50)
	tw, _ := MeasureText(trunc, 1)
	if tw > 50 {
		t.Fatalf("TruncateText exceeded maxWidth 50: %q has width %v", trunc, tw)
	}
}

func TestCameraRollBankingAndKineticBladeWinding(t *testing.T) {
	pipe := NewPipeline3D(model.ScreenWidth, model.ScreenHeight)
	cam := model.DefaultCamera3D()
	cam.Pos = model.Vec3{X: 0, Y: 2, Z: 0}
	cam.Yaw = 0
	cam.Pitch = 0
	cam.Roll = 0.20 // +roll (AnimWallRunLeft) should bank camera up right (+X) away from left wall
	pipe.SetCamera(cam, 0)

	if !(pipe.CamUp.X > 0.15) {
		t.Fatalf("positive Roll should tilt CamUp toward +X (right): got CamUp=%+v", pipe.CamUp)
	}
	// Verify right-handedness: CamRight x CamUp == -CamFwd.
	cross := pipe.CamRight.Cross(pipe.CamUp)
	if cross.Sub(pipe.CamFwd.Neg()).Len() > 1e-6 {
		t.Fatalf("camera basis is not right-handed: Right x Up = %+v, -Fwd = %+v", cross, pipe.CamFwd.Neg())
	}

	// Verify WeaponKineticBlade blade geometry produces outward-facing triangles (not inside-out).
	r := NewRenderer()
	cam.Roll = 0
	r.pipe.SetCamera(cam, 0)
	r.pipe.Reset()
	handPos := model.Vec3{X: 0, Y: 2, Z: -2.0}
	r.drawWeaponModel3D(model.WeaponKineticBlade, handPos, model.Vec3{X: 1}, model.Vec3Up(), model.Vec3{Z: -1}, 1.0, triDefault)
	// Hilt + guard + blade = 3 boxes = 36 submitted tris; outward-facing boxes viewed from outside should have > 6 visible tris.
	if r.pipe.TriCount() < 8 {
		t.Fatalf("WeaponKineticBlade visible triangles too low (%d), possible inside-out winding", r.pipe.TriCount())
	}
}

