package model

import (
	"math"
	"testing"
)

func almostEqual(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}

func TestVec3Operations(t *testing.T) {
	a := Vec3{X: 3, Y: 4, Z: 0}
	b := Vec3{X: 0, Y: 0, Z: 5}

	if !almostEqual(a.Len(), 5.0, 1e-9) {
		t.Fatalf("a.Len() = %f, want 5", a.Len())
	}
	if !almostEqual(a.LenSq(), 25.0, 1e-9) {
		t.Fatalf("a.LenSq() = %f, want 25", a.LenSq())
	}
	if !almostEqual(a.Dot(b), 0.0, 1e-9) {
		t.Fatalf("a.Dot(b) = %f, want 0", a.Dot(b))
	}

	cross := Vec3{X: 1, Y: 0, Z: 0}.Cross(Vec3{X: 0, Y: 1, Z: 0})
	if !almostEqual(cross.X, 0, 1e-9) || !almostEqual(cross.Y, 0, 1e-9) || !almostEqual(cross.Z, 1, 1e-9) {
		t.Fatalf("X cross Y = %+v, want (0,0,1)", cross)
	}

	norm := a.Normalize()
	if !almostEqual(norm.Len(), 1.0, 1e-9) {
		t.Fatalf("norm.Len() = %f, want 1", norm.Len())
	}
	if !(Vec3{}).Normalize().ApproxZero() {
		t.Fatal("zero vector normalize should return zero")
	}

	mid := a.Lerp(b, 0.5)
	if !almostEqual(mid.X, 1.5, 1e-9) || !almostEqual(mid.Y, 2.0, 1e-9) || !almostEqual(mid.Z, 2.5, 1e-9) {
		t.Fatalf("Lerp(0.5) = %+v", mid)
	}

	h := Vec3{X: 3, Y: 99, Z: 4}.Horizontal()
	if h.Y != 0 || !almostEqual(h.Len(), 5.0, 1e-9) {
		t.Fatalf("Horizontal() = %+v", h)
	}

	if !almostEqual(a.Dist(Vec3{X: 3, Y: 4, Z: 12}), 12.0, 1e-9) {
		t.Fatalf("Dist mismatch")
	}
}

func TestYawPitchBasisRightHanded(t *testing.T) {
	// At yaw=0: Forward=(0,0,-1), Right=(1,0,0), Forward x Up = Right.
	for _, yaw := range []float64{0, math.Pi / 4, math.Pi / 2, math.Pi, -1.2} {
		fwd := ForwardFromYaw(yaw)
		right := RightFromYaw(yaw)
		cross := fwd.Cross(Vec3Up())
		if !almostEqual(cross.X, right.X, 1e-9) || !almostEqual(cross.Y, right.Y, 1e-9) || !almostEqual(cross.Z, right.Z, 1e-9) {
			t.Fatalf("yaw=%f: Forward x Up = %+v, want Right = %+v", yaw, cross, right)
		}
		if !almostEqual(fwd.Dot(right), 0, 1e-9) {
			t.Fatalf("yaw=%f: Forward and Right not orthogonal", yaw)
		}
	}

	lookUp := ForwardFromYawPitch(0, math.Pi/2)
	if !almostEqual(lookUp.Y, 1.0, 1e-9) || !almostEqual(lookUp.Len(), 1.0, 1e-9) {
		t.Fatalf("lookUp = %+v, want (0,1,0)", lookUp)
	}
}

func TestAABB3Operations(t *testing.T) {
	a := AABB3FromCenterSize(Vec3{X: 0, Y: 1, Z: 0}, Vec3{X: 4, Y: 2, Z: 4})
	b := AABB3FromCenterSize(Vec3{X: 3, Y: 1, Z: 0}, Vec3{X: 4, Y: 2, Z: 4})
	c := AABB3FromCenterSize(Vec3{X: 4, Y: 1, Z: 0}, Vec3{X: 4, Y: 2, Z: 4}) // touching at X=2

	if !a.Intersects(b) {
		t.Fatal("expected overlapping AABBs to intersect")
	}
	if a.Intersects(c) {
		t.Fatal("expected face-touching AABBs not to intersect")
	}
	if !a.Contains(Vec3{X: 0, Y: 1, Z: 0}) {
		t.Fatal("expected center to be contained")
	}
	if a.Contains(Vec3{X: 5, Y: 1, Z: 0}) {
		t.Fatal("expected outside point not to be contained")
	}

	exp := a.Expand(1.0)
	if !almostEqual(exp.Size().X, 6.0, 1e-9) || !almostEqual(exp.Size().Y, 4.0, 1e-9) {
		t.Fatalf("Expand(1) size = %+v, want (6,4,6)", exp.Size())
	}

	if !a.IntersectsSphere(Vec3{X: 2.5, Y: 1, Z: 0}, 0.6) {
		t.Fatal("expected nearby sphere to intersect AABB")
	}
	if a.IntersectsSphere(Vec3{X: 3.5, Y: 1, Z: 0}, 0.5) {
		t.Fatal("expected distant sphere not to intersect AABB")
	}
}

func TestJiggleSpringsConvergeAndClamp(t *testing.T) {
	s3 := NewJiggleSpring(200, 16, 0.30)
	s3.Step(FixedDT, Vec3{X: 50, Y: -40, Z: 30})
	if s3.Pos.Len() > 0.30+1e-9 {
		t.Fatalf("JiggleSpring exceeded MaxDisp: %f > 0.30", s3.Pos.Len())
	}
	// Step 3 seconds with no further impulse -> must converge to zero.
	for i := 0; i < 180; i++ {
		s3.Step(FixedDT, Vec3{})
	}
	if s3.Pos.Len() > 1e-3 {
		t.Fatalf("JiggleSpring failed to damp to rest: pos=%+v", s3.Pos)
	}

	s1 := NewJiggleSpring1D(220, 15, 0.25)
	s1.Step(0.1, -60.0) // large dt sub-stepping check
	if math.Abs(s1.Pos) > 0.25+1e-9 {
		t.Fatalf("JiggleSpring1D exceeded MaxDisp: %f", s1.Pos)
	}
	for i := 0; i < 180; i++ {
		s1.Step(FixedDT, 0)
	}
	if math.Abs(s1.Pos) > 1e-3 {
		t.Fatalf("JiggleSpring1D failed to damp to rest: pos=%f", s1.Pos)
	}
}

func TestBiomeAndBossFloorMapping(t *testing.T) {
	biomeCases := []struct {
		floor int
		want  BiomeType
	}{
		{1, BiomeStoneFoundations},
		{20, BiomeStoneFoundations},
		{21, BiomeHangingGardens},
		{40, BiomeHangingGardens},
		{41, BiomeClockworkFoundry},
		{60, BiomeClockworkFoundry},
		{61, BiomeObsidianSpire},
		{80, BiomeObsidianSpire},
		{81, BiomeCelestialCrown},
		{100, BiomeCelestialCrown},
	}
	for _, tc := range biomeCases {
		got := BiomeForFloor(tc.floor)
		if got != tc.want {
			t.Errorf("BiomeForFloor(%d) = %v, want %v", tc.floor, got, tc.want)
		}
		if got.NameIT() == "" {
			t.Errorf("empty Italian name for biome %v", got)
		}
		if got.Palette().PlatformColor.A != 255 {
			t.Errorf("invalid palette alpha for biome %v", got)
		}
	}

	wantBosses := map[int]BossType{
		20:  BossStoneColossus,
		40:  BossWindSeraph,
		60:  BossClockworkForger,
		80:  BossObsidianLeviathan,
		100: BossBabelArchitect,
	}
	for f := 1; f <= TotalFloors; f++ {
		want, isBoss := wantBosses[f]
		if IsBossFloor(f) != isBoss {
			t.Fatalf("IsBossFloor(%d) = %v, want %v", f, IsBossFloor(f), isBoss)
		}
		if got := BossTypeForFloor(f); got != want {
			t.Fatalf("BossTypeForFloor(%d) = %v, want %v", f, got, want)
		}
		if isBoss && (want.NameIT() == "" || want.TitleIT() == "") {
			t.Fatalf("boss %v missing Italian name/title", want)
		}
	}
}

func TestSlotMachineTiersAndDefaults(t *testing.T) {
	wantTiers := [5]int{10, 50, 100, 200, 1000}
	if SlotBetTiers != wantTiers {
		t.Fatalf("SlotBetTiers = %v, want %v", SlotBetTiers, wantTiers)
	}

	sm := SlotMachine{SelectedTier: -2}
	if sm.CurrentBet() != 10 {
		t.Fatalf("underflow tier bet = %d, want 10", sm.CurrentBet())
	}
	sm.SelectedTier = 4
	if sm.CurrentBet() != 1000 {
		t.Fatalf("tier 4 bet = %d, want 1000", sm.CurrentBet())
	}
	sm.SelectedTier = 99
	if sm.CurrentBet() != 1000 {
		t.Fatalf("overflow tier bet = %d, want 1000", sm.CurrentBet())
	}
}

func TestDefaultsAndPhysicsClimbabilityInvariant(t *testing.T) {
	// Base vertical jump height = JumpVel^2 / (2 * Gravity) must exceed SafeVerticalStep.
	baseJumpHeight := (JumpVel * JumpVel) / (2.0 * Gravity)
	if baseJumpHeight <= SafeVerticalStep+0.3 {
		t.Fatalf("base jump height %.2fm too close to SafeVerticalStep %.2fm", baseJumpHeight, SafeVerticalStep)
	}

	p := NewPlayer3D(0, Vec3{X: 0, Y: 1.0, Z: 0})
	if !p.Alive || p.HP != BaseMaxHP || p.Coins != StartingCoins {
		t.Fatalf("unexpected NewPlayer3D defaults: %+v", p)
	}
	if p.WallClimbStamina != WallClimbMaxTime || p.MaxWallClimbStamina() != WallClimbMaxTime {
		t.Fatalf("unexpected wall-climb stamina: %f / %f", p.WallClimbStamina, p.MaxWallClimbStamina())
	}
	if p.ActiveWeapon() != WeaponShardPistol {
		t.Fatalf("default active weapon = %s, want %s", p.ActiveWeapon(), WeaponShardPistol)
	}
	p.ActiveSlot = 1
	if p.ActiveWeapon() != WeaponKineticBlade {
		t.Fatalf("melee slot weapon = %s, want %s", p.ActiveWeapon(), WeaponKineticBlade)
	}
	if !almostEqual(p.EyePos().Y, 1.0+PlayerEyeHeight, 1e-9) {
		t.Fatalf("EyePos().Y = %f, want %f", p.EyePos().Y, 1.0+PlayerEyeHeight)
	}

	cam := DefaultCamera3D()
	if cam.FOVDeg != DefaultFOVDeg || cam.Near != NearPlane || cam.ThirdPersonDist != ThirdPersonDist {
		t.Fatalf("unexpected DefaultCamera3D: %+v", cam)
	}

	// Verify 3 grounded + 3 flying enemy archetypes.
	grounded, flying := 0, 0
	for _, et := range []EnemyType{EnemyCharger, EnemyCrusher, EnemyBulwark, EnemyWindImp, EnemyDrone, EnemyWraith} {
		if et.IsFlying() {
			flying++
		} else {
			grounded++
		}
		if et.NameIT() == "" {
			t.Errorf("enemy %v missing Italian name", et)
		}
	}
	if grounded != 3 || flying != 3 {
		t.Fatalf("expected 3 grounded and 3 flying enemies, got %d grounded / %d flying", grounded, flying)
	}
}

func TestGameState3DHelpers(t *testing.T) {
	g := &GameState3D{
		FloorNumber: 4,
		Room: &FloorRoom3D{
			Floor:     4,
			HalfWidth: RoomHalfWidth,
			Height:    RoomHeight,
			LavaY:     12.0,
			Boss:      &Boss3D{Active: true, LavaPulseOffset: 2.5},
		},
		Player: NewPlayer3D(0, Vec3{X: 0, Y: 42.5, Z: 0}),
		Camera: DefaultCamera3D(),
	}

	if got := g.CurrentAltitudeMeters(); !almostEqual(got, 342.5, 1e-9) {
		t.Fatalf("CurrentAltitudeMeters() = %.2f, want 342.50", got)
	}
	if got := g.Room.EffectiveLavaY(); !almostEqual(got, 14.5, 1e-9) {
		t.Fatalf("EffectiveLavaY() = %.2f, want 14.50", got)
	}
	if g.AllocID() != 1 || g.AllocID() != 2 {
		t.Fatal("AllocID did not increment monotonically")
	}
	g.QueueSoundAt(SoundBossRoar, Vec3{Y: 50}, 0.9, 1.1)
	if len(g.SoundQueue) != 1 || !g.SoundQueue[0].Spatial {
		t.Fatalf("QueueSoundAt failed: %+v", g.SoundQueue)
	}
}
