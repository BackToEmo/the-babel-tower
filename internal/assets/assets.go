// Package assets loads and caches runtime game assets (3D .obj meshes, 32x32
// pixel-art .png icons, and TrueType UI fonts) from the Steam-style external
// assets/ directory located beside the game executable or repository root.
package assets

import (
	"bufio"
	"image"
	"image/draw"
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"

	"the-babel-tower/internal/model"
)

// Mesh holds a parsed 3D triangle mesh with 1:1 per-vertex area-weighted smooth
// normals in right-handed Y-up coordinates, ready for Gouraud-shaded rendering.
//
// Unit scale conventions:
//   - platform_beveled, pillar_column: unit 1x1x1 centered at origin
//   - player_head, player_torso, player_limb: normalized height 1.0 around origin
//   - chest_base, slot_machine, parkour_idol, portal_arch, obstacle_vent: base at Y=0
//   - chest_lid: hinge at (0,0,0), extends forward along -Z
//   - obstacle_pendulum: pivot at (0,0,0), hangs to Y=-1.0
//   - coin, obstacle_blade, obstacle_bumper: centered at origin, diameter ~1.0
//   - weapon_*: grip at origin, barrel/blade extends along -Z (length ~1.0)
//   - enemy_*, boss_*: Y in [0,1], radius ~0.5, facing -Z
type Mesh struct {
	Name    string
	Verts   []model.Vec3
	Normals []model.Vec3
	Tris    [][3]int
}

var (
	dirOnce   sync.Once
	assetsDir string

	meshOnce sync.Once
	meshes   map[string]*Mesh

	fontOnce        sync.Once
	fontRegularData []byte
	fontBoldData    []byte

	rgbaMu        sync.RWMutex
	itemRGBACache = make(map[model.ItemID]*image.RGBA)
	weapRGBACache = make(map[model.WeaponID]*image.RGBA)

	ebitenMu        sync.Mutex
	itemImageCache  = make(map[model.ItemID]*ebiten.Image)
	weapImageCache  = make(map[model.WeaponID]*ebiten.Image)
)

// AssetsDir resolves and caches the path to the external assets/ directory.
// Search order:
//  1. <executable_dir>/assets (Steam-style distribution folder)
//  2. ./assets (current working directory)
//  3. Parent directories of cwd (../assets, ../../assets, ... for go test)
//  4. Source-relative fallback (<repo>/assets via runtime.Caller)
func AssetsDir() string {
	dirOnce.Do(func() {
		assetsDir = resolveAssetsDir()
	})
	return assetsDir
}

func isValidAssetsDir(dir string) bool {
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return false
	}
	for _, sub := range []string{"models", "icons", "fonts"} {
		if st, err := os.Stat(filepath.Join(dir, sub)); err == nil && st.IsDir() {
			return true
		}
	}
	return false
}

func resolveAssetsDir() string {
	// 1. <executable_dir>/assets
	if exe, err := os.Executable(); err == nil {
		if realExe, err := filepath.EvalSymlinks(exe); err == nil {
			exe = realExe
		}
		cand := filepath.Join(filepath.Dir(exe), "assets")
		if isValidAssetsDir(cand) {
			return cand
		}
	}

	// 2 & 3. ./assets and walking up parent directories
	if cwd, err := os.Getwd(); err == nil {
		cur := cwd
		for i := 0; i < 8; i++ {
			cand := filepath.Join(cur, "assets")
			if isValidAssetsDir(cand) {
				return cand
			}
			parent := filepath.Dir(cur)
			if parent == cur {
				break
			}
			cur = parent
		}
	}

	// 4. Source-relative fallback (internal/assets/assets.go -> ../../assets)
	if _, file, _, ok := runtime.Caller(0); ok {
		cand := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "assets"))
		if isValidAssetsDir(cand) {
			return cand
		}
	}

	return "assets"
}

// GetMesh returns a parsed & cached 3D mesh by base name (with or without .obj).
func GetMesh(name string) (*Mesh, bool) {
	loadAllMeshes()
	key := strings.TrimSuffix(name, ".obj")
	m, ok := meshes[key]
	return m, ok
}

// MeshNames returns a sorted list of all loaded 3D mesh names.
func MeshNames() []string {
	loadAllMeshes()
	names := make([]string, 0, len(meshes))
	for k := range meshes {
		names = append(names, k)
	}
	sort.Strings(names)
	return names
}

func loadAllMeshes() {
	meshOnce.Do(func() {
		meshes = make(map[string]*Mesh, 36)
		modelsDir := filepath.Join(AssetsDir(), "models")
		entries, err := os.ReadDir(modelsDir)
		if err != nil {
			return
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".obj") {
				continue
			}
			name := strings.TrimSuffix(e.Name(), ".obj")
			if m, err := parseOBJFile(name, filepath.Join(modelsDir, e.Name())); err == nil {
				meshes[name] = m
			}
		}
	})
}

func parseOBJFile(name, path string) (*Mesh, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var rawVerts []model.Vec3
	var rawNorms []model.Vec3

	type vertKey struct {
		vi int
		ni int
	}
	keyToIdx := make(map[vertKey]int, 128)
	var outVerts []model.Vec3
	var outNorms []model.Vec3
	var tris [][3]int
	hasNormals := false

	resolveIndex := func(idxStr string, n int) int {
		v, err := strconv.Atoi(idxStr)
		if err != nil {
			return -1
		}
		if v < 0 {
			return n + v
		}
		return v - 1
	}

	getVertex := func(tok string) int {
		parts := strings.Split(tok, "/")
		vi := resolveIndex(parts[0], len(rawVerts))
		if vi < 0 || vi >= len(rawVerts) {
			return -1
		}
		ni := -1
		if len(parts) >= 3 && parts[2] != "" {
			ni = resolveIndex(parts[2], len(rawNorms))
			if ni >= 0 && ni < len(rawNorms) {
				hasNormals = true
			} else {
				ni = -1
			}
		}
		k := vertKey{vi: vi, ni: ni}
		if idx, ok := keyToIdx[k]; ok {
			return idx
		}
		idx := len(outVerts)
		keyToIdx[k] = idx
		outVerts = append(outVerts, rawVerts[vi])
		if ni >= 0 {
			outNorms = append(outNorms, rawNorms[ni].Normalize())
		} else {
			outNorms = append(outNorms, model.Vec3{})
		}
		return idx
	}

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		switch fields[0] {
		case "v":
			if len(fields) >= 4 {
				x, err1 := strconv.ParseFloat(fields[1], 64)
				y, err2 := strconv.ParseFloat(fields[2], 64)
				z, err3 := strconv.ParseFloat(fields[3], 64)
				if err1 == nil && err2 == nil && err3 == nil {
					rawVerts = append(rawVerts, model.Vec3{X: x, Y: y, Z: z})
				}
			}
		case "vn":
			if len(fields) >= 4 {
				x, err1 := strconv.ParseFloat(fields[1], 64)
				y, err2 := strconv.ParseFloat(fields[2], 64)
				z, err3 := strconv.ParseFloat(fields[3], 64)
				if err1 == nil && err2 == nil && err3 == nil {
					rawNorms = append(rawNorms, model.Vec3{X: x, Y: y, Z: z})
				}
			}
		case "f":
			if len(fields) >= 4 {
				poly := make([]int, 0, len(fields)-1)
				for _, tok := range fields[1:] {
					if idx := getVertex(tok); idx >= 0 {
						poly = append(poly, idx)
					}
				}
				for i := 1; i+1 < len(poly); i++ {
					tris = append(tris, [3]int{poly[0], poly[i], poly[i+1]})
				}
			}
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}

	// If any vertex lacks a normal (e.g. externally modded OBJ without vn), compute area-weighted smooth normals.
	if !hasNormals {
		computeSmoothNormals(outVerts, outNorms, tris)
	} else {
		for i, n := range outNorms {
			if n.LenSq() < 1e-8 || math.IsNaN(n.X) || math.IsNaN(n.Y) || math.IsNaN(n.Z) {
				computeSmoothNormals(outVerts, outNorms, tris)
				break
			}
			outNorms[i] = n.Normalize()
		}
	}

	return &Mesh{
		Name:    name,
		Verts:   outVerts,
		Normals: outNorms,
		Tris:    tris,
	}, nil
}

func computeSmoothNormals(verts, norms []model.Vec3, tris [][3]int) {
	for i := range norms {
		norms[i] = model.Vec3{}
	}
	for _, t := range tris {
		a, b, c := verts[t[0]], verts[t[1]], verts[t[2]]
		fn := b.Sub(a).Cross(c.Sub(a))
		norms[t[0]] = norms[t[0]].Add(fn)
		norms[t[1]] = norms[t[1]].Add(fn)
		norms[t[2]] = norms[t[2]].Add(fn)
	}
	for i := range norms {
		if norms[i].LenSq() < 1e-12 {
			norms[i] = model.Vec3Up()
		} else {
			norms[i] = norms[i].Normalize()
		}
	}
}

func loadPNGAsRGBA(path string) (*image.RGBA, bool) {
	f, err := os.Open(path)
	if err != nil {
		return nil, false
	}
	defer f.Close()

	src, _, err := image.Decode(f)
	if err != nil {
		return nil, false
	}
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
	return dst, true
}

// GetItemIconRGBA decodes and caches the 32x32 RGBA pixel-art icon for an item.
// Safe to call in headless tests without an active Ebiten graphics context.
func GetItemIconRGBA(id model.ItemID) (*image.RGBA, bool) {
	rgbaMu.RLock()
	img, ok := itemRGBACache[id]
	rgbaMu.RUnlock()
	if ok {
		return img, img != nil
	}

	path := filepath.Join(AssetsDir(), "icons", string(id)+".png")
	decoded, found := loadPNGAsRGBA(path)

	rgbaMu.Lock()
	if existing, exists := itemRGBACache[id]; exists {
		rgbaMu.Unlock()
		return existing, existing != nil
	}
	itemRGBACache[id] = decoded
	rgbaMu.Unlock()
	return decoded, found
}

// GetWeaponIconRGBA decodes and caches the 32x32 RGBA pixel-art icon for a weapon.
// Safe to call in headless tests without an active Ebiten graphics context.
func GetWeaponIconRGBA(id model.WeaponID) (*image.RGBA, bool) {
	rgbaMu.RLock()
	img, ok := weapRGBACache[id]
	rgbaMu.RUnlock()
	if ok {
		return img, img != nil
	}

	path := filepath.Join(AssetsDir(), "icons", "weapon_"+string(id)+".png")
	decoded, found := loadPNGAsRGBA(path)

	rgbaMu.Lock()
	if existing, exists := weapRGBACache[id]; exists {
		rgbaMu.Unlock()
		return existing, existing != nil
	}
	weapRGBACache[id] = decoded
	rgbaMu.Unlock()
	return decoded, found
}

// GetItemIcon lazily converts and caches the item's 32x32 icon as an *ebiten.Image.
// Returns nil if the icon file is missing.
func GetItemIcon(id model.ItemID) *ebiten.Image {
	ebitenMu.Lock()
	defer ebitenMu.Unlock()
	if img, ok := itemImageCache[id]; ok {
		return img
	}
	rgba, ok := GetItemIconRGBA(id)
	if !ok || rgba == nil {
		return nil
	}
	eimg := ebiten.NewImageFromImage(rgba)
	itemImageCache[id] = eimg
	return eimg
}

// GetWeaponIcon lazily converts and caches the weapon's 32x32 icon as an *ebiten.Image.
// Returns nil if the icon file is missing.
func GetWeaponIcon(id model.WeaponID) *ebiten.Image {
	ebitenMu.Lock()
	defer ebitenMu.Unlock()
	if img, ok := weapImageCache[id]; ok {
		return img
	}
	rgba, ok := GetWeaponIconRGBA(id)
	if !ok || rgba == nil {
		return nil
	}
	eimg := ebiten.NewImageFromImage(rgba)
	weapImageCache[id] = eimg
	return eimg
}

func loadFonts() {
	fontOnce.Do(func() {
		fontsDir := filepath.Join(AssetsDir(), "fonts")
		if b, err := os.ReadFile(filepath.Join(fontsDir, "ui_regular.ttf")); err == nil {
			fontRegularData = b
		}
		if b, err := os.ReadFile(filepath.Join(fontsDir, "ui_bold.ttf")); err == nil {
			fontBoldData = b
		} else {
			fontBoldData = fontRegularData
		}
	})
}

// FontRegularBytes returns the raw TrueType bytes of assets/fonts/ui_regular.ttf.
func FontRegularBytes() []byte {
	loadFonts()
	return fontRegularData
}

// FontBoldBytes returns the raw TrueType bytes of assets/fonts/ui_bold.ttf
// (falling back to regular if bold is absent).
func FontBoldBytes() []byte {
	loadFonts()
	return fontBoldData
}
