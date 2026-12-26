package assets

import (
	"math"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"the-babel-tower/internal/model"
)

var expectedMeshes = []string{
	// Interactables (6)
	"chest_base",
	"chest_lid",
	"slot_machine",
	"parkour_idol",
	"coin",
	"portal_arch",
	// Obstacles & Architecture (6)
	"obstacle_pendulum",
	"obstacle_blade",
	"obstacle_bumper",
	"obstacle_vent",
	"platform_beveled",
	"pillar_column",
	// Player (3)
	"player_head",
	"player_torso",
	"player_limb",
	// Weapons (6)
	"weapon_blade",
	"weapon_hammer",
	"weapon_gauntlet",
	"weapon_pistol",
	"weapon_scatter",
	"weapon_rail",
	// Enemies (6)
	"enemy_charger",
	"enemy_crusher",
	"enemy_bulwark",
	"enemy_windimp",
	"enemy_drone",
	"enemy_wraith",
	// Bosses (5)
	"boss_colossus",
	"boss_seraph",
	"boss_forger",
	"boss_leviathan",
	"boss_architect",
}

var allItemIDs = []model.ItemID{
	model.ItemFeatherDust,
	model.ItemSwiftSandals,
	model.ItemChalkGrip,
	model.ItemIronSole,
	model.ItemSpringCoil,
	model.ItemWhetstone,
	model.ItemWindBoots,
	model.ItemGeckoGloves,
	model.ItemWallClaws,
	model.ItemHeavyCloak,
	model.ItemKineticSpring,
	model.ItemCooldownRune,
	model.ItemLuckyDice,
	model.ItemDoubleJump,
	model.ItemAirDash,
	model.ItemAnchorBelt,
	model.ItemLavaWard,
	model.ItemMagnetCharm,
	model.ItemAegisShield,
	model.ItemShockwaveStomp,
	model.ItemTimeDilator,
	model.ItemPhoenixEmber,
	model.ItemSkyStrider,
	model.ItemGrapplingHook,
	model.ItemParachute,
	model.ItemJetpack,
	model.ItemBlinkOrb,
	model.ItemChronoCrown,
}

var allWeaponIDs = []model.WeaponID{
	model.WeaponKineticBlade,
	model.WeaponGravityHammer,
	model.WeaponPulseGauntlets,
	model.WeaponShardPistol,
	model.WeaponScatterCannon,
	model.WeaponRailCarbine,
}

func TestAssetsDirResolved(t *testing.T) {
	dir := AssetsDir()
	for _, sub := range []string{"models", "icons", "fonts"} {
		p := filepath.Join(dir, sub)
		st, err := os.Stat(p)
		if err != nil || !st.IsDir() {
			t.Fatalf("expected assets subdirectory %q to exist, got err=%v", p, err)
		}
	}
}

func TestAllMeshesValid(t *testing.T) {
	for _, name := range expectedMeshes {
		m, ok := GetMesh(name)
		if !ok || m == nil {
			t.Errorf("GetMesh(%q) not found", name)
			continue
		}
		if m2, ok2 := GetMesh(name + ".obj"); !ok2 || m2 != m {
			t.Errorf("GetMesh(%q) did not match GetMesh(%q)", name+".obj", name)
		}
		if len(m.Verts) == 0 || len(m.Tris) == 0 {
			t.Errorf("mesh %q has empty geometry (verts=%d tris=%d)", name, len(m.Verts), len(m.Tris))
			continue
		}
		if len(m.Normals) != len(m.Verts) {
			t.Errorf("mesh %q normal count %d != vert count %d", name, len(m.Normals), len(m.Verts))
			continue
		}
		for i, v := range m.Verts {
			if math.IsNaN(v.X) || math.IsNaN(v.Y) || math.IsNaN(v.Z) ||
				math.IsInf(v.X, 0) || math.IsInf(v.Y, 0) || math.IsInf(v.Z, 0) {
				t.Fatalf("mesh %q vert %d has NaN/Inf: %+v", name, i, v)
			}
		}
		for i, n := range m.Normals {
			l := n.Len()
			if math.IsNaN(l) || math.Abs(l-1.0) > 0.01 {
				t.Fatalf("mesh %q normal %d not unit length (len=%f): %+v", name, i, l, n)
			}
		}
		for i, tri := range m.Tris {
			for k := 0; k < 3; k++ {
				if tri[k] < 0 || tri[k] >= len(m.Verts) {
					t.Fatalf("mesh %q tri %d index out of bounds: %v (verts=%d)", name, i, tri, len(m.Verts))
				}
			}
		}
	}

	if got := len(MeshNames()); got < len(expectedMeshes) {
		t.Errorf("MeshNames() returned %d meshes, want at least %d", got, len(expectedMeshes))
	}
}

func TestAllItemIconsValid(t *testing.T) {
	if len(allItemIDs) != 28 {
		t.Fatalf("expected 28 item IDs, got %d", len(allItemIDs))
	}
	for _, id := range allItemIDs {
		img, ok := GetItemIconRGBA(id)
		if !ok || img == nil {
			t.Errorf("GetItemIconRGBA(%q) failed", id)
			continue
		}
		b := img.Bounds()
		if b.Dx() != 32 || b.Dy() != 32 {
			t.Errorf("item icon %q size=%dx%d, want 32x32", id, b.Dx(), b.Dy())
		}
		opaque := 0
		for y := 0; y < b.Dy(); y++ {
			for x := 0; x < b.Dx(); x++ {
				if img.RGBAAt(x, y).A > 0 {
					opaque++
				}
			}
		}
		if opaque < 64 {
			t.Errorf("item icon %q has too few non-transparent pixels (%d)", id, opaque)
		}
	}
}

func TestAllWeaponIconsValid(t *testing.T) {
	if len(allWeaponIDs) != 6 {
		t.Fatalf("expected 6 weapon IDs, got %d", len(allWeaponIDs))
	}
	for _, id := range allWeaponIDs {
		img, ok := GetWeaponIconRGBA(id)
		if !ok || img == nil {
			t.Errorf("GetWeaponIconRGBA(%q) failed", id)
			continue
		}
		b := img.Bounds()
		if b.Dx() != 32 || b.Dy() != 32 {
			t.Errorf("weapon icon %q size=%dx%d, want 32x32", id, b.Dx(), b.Dy())
		}
		opaque := 0
		for y := 0; y < b.Dy(); y++ {
			for x := 0; x < b.Dx(); x++ {
				if img.RGBAAt(x, y).A > 0 {
					opaque++
				}
			}
		}
		if opaque < 64 {
			t.Errorf("weapon icon %q has too few non-transparent pixels (%d)", id, opaque)
		}
	}
}

func TestFontsValid(t *testing.T) {
	isValidTTF := func(b []byte) bool {
		if len(b) < 1024 {
			return false
		}
		// Standard TrueType sfnt header (0x00010000) or OpenType ("OTTO" / "true")
		return (b[0] == 0x00 && b[1] == 0x01 && b[2] == 0x00 && b[3] == 0x00) ||
			string(b[:4]) == "OTTO" || string(b[:4]) == "true"
	}

	reg := FontRegularBytes()
	if !isValidTTF(reg) {
		t.Errorf("FontRegularBytes() invalid TTF (len=%d)", len(reg))
	}
	bold := FontBoldBytes()
	if !isValidTTF(bold) {
		t.Errorf("FontBoldBytes() invalid TTF (len=%d)", len(bold))
	}
}

func TestConcurrentAssetAccess(t *testing.T) {
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, name := range expectedMeshes {
				if m, ok := GetMesh(name); !ok || m == nil {
					t.Errorf("concurrent GetMesh(%q) failed", name)
				}
			}
			for _, id := range allItemIDs {
				if img, ok := GetItemIconRGBA(id); !ok || img == nil {
					t.Errorf("concurrent GetItemIconRGBA(%q) failed", id)
				}
			}
			for _, id := range allWeaponIDs {
				if img, ok := GetWeaponIconRGBA(id); !ok || img == nil {
					t.Errorf("concurrent GetWeaponIconRGBA(%q) failed", id)
				}
			}
			_ = FontRegularBytes()
			_ = FontBoldBytes()
		}()
	}
	wg.Wait()
}
