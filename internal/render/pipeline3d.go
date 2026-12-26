package render

import (
	"image/color"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"the-babel-tower/internal/model"
)

// triFlags controls shading and culling behavior for submitted 3D triangles.
type triFlags uint8

const (
	triDefault     triFlags = 0
	triDoubleSided triFlags = 1 << iota // skip backface culling
	triUnlit                            // emissive/unlit (lava, portal cores, beams, particles)
	triNoFog                            // ignore distance fog (1st-person viewmodel)
	triForeground                       // render after world geometry (1st-person viewmodel)
)

// projectedTri is a flat-shaded, near-clipped, screen-space triangle ready for depth sorting.
type projectedTri struct {
	x0, y0 float32
	x1, y1 float32
	x2, y2 float32
	depth  float32
	col    color.RGBA
	fg     bool
}

// Pipeline3D transforms, culls, clips, flat-shades, depth-sorts, and batches 3D triangles
// for Ebitengine's GPU-accelerated screen.DrawTriangles.
// All internal slice buffers are reused across frames to avoid per-frame GC pressure.
type Pipeline3D struct {
	Width  float64
	Height float64

	CamPos   model.Vec3
	CamRight model.Vec3
	CamUp    model.Vec3
	CamFwd   model.Vec3

	Focal  float64
	Near   float64
	Far    float64
	FOVDeg float64

	Theme    BiomeTheme
	LavaY    float64
	SunDir   model.Vec3
	FillDir  model.Vec3
	FogStart float64
	FogEnd   float64

	tris    []projectedTri
	verts   []ebiten.Vertex
	indices []uint16

	// Metrics for diagnostics and tests.
	SubmittedTris int
	CulledTris    int
	ClippedTris   int
}

// NewPipeline3D creates a pre-allocated 3D triangle pipeline for width x height rendering.
func NewPipeline3D(width, height int) *Pipeline3D {
	p := &Pipeline3D{
		Width:    float64(width),
		Height:   float64(height),
		Near:     0.15,
		Far:      model.FarPlane,
		FOVDeg:   74.0,
		SunDir:   model.Vec3{X: 0.35, Y: 0.85, Z: 0.40}.Normalize(),
		FillDir:  model.Vec3{X: -0.45, Y: 0.30, Z: -0.55}.Normalize(),
		FogStart: 28.0,
		FogEnd:   108.0,
		tris:     make([]projectedTri, 0, 8192),
		verts:    make([]ebiten.Vertex, 0, 16384),
		indices:  make([]uint16, 0, 16384),
	}
	p.Theme = ThemeForBiome(model.BiomeStoneFoundations)
	p.SetCamera(model.DefaultCamera3D(), 0)
	return p
}

// Reset clears per-frame triangle buffers while preserving underlying capacity.
func (p *Pipeline3D) Reset() {
	p.tris = p.tris[:0]
	p.SubmittedTris = 0
	p.CulledTris = 0
	p.ClippedTris = 0
}

// SetEnvironment updates the active biome palette and lava plane height for shading.
func (p *Pipeline3D) SetEnvironment(biome model.BiomeType, lavaY float64) {
	p.Theme = ThemeForBiome(biome)
	p.LavaY = lavaY
}

// SetCamera builds the right-handed Y-up camera basis (Right, Up, Forward) from Camera3D
// plus deterministic shake offset.
// Convention: Yaw=0 faces -Z, Right=+X, Pitch>0 tilts up, Roll banks around Forward.
func (p *Pipeline3D) SetCamera(cam model.Camera3D, tick uint64) {
	fov := cam.FOVDeg
	if fov < 45 || fov > 115 {
		fov = 74.0
	}
	p.FOVDeg = fov
	near := cam.Near
	if near < 0.15 {
		near = 0.15
	}
	p.Near = near
	far := cam.Far
	if far <= near+10 {
		far = model.FarPlane
	}
	p.Far = far

	fovRad := fov * math.Pi / 180.0
	p.Focal = (p.Height * 0.5) / math.Tan(fovRad*0.5)

	fwd := model.ForwardFromYawPitch(cam.Yaw, cam.Pitch).Normalize()
	r0 := model.RightFromYaw(cam.Yaw).Normalize()
	// Right-handed Y-up: at yaw=0, pitch=0: r0=(1,0,0), fwd=(0,0,-1) => r0 x fwd = (0,1,0).
	u0 := r0.Cross(fwd).Normalize()

	cr := math.Cos(cam.Roll)
	sr := math.Sin(cam.Roll)
	p.CamRight = r0.Scale(cr).Sub(u0.Scale(sr)).Normalize()
	p.CamUp = u0.Scale(cr).Add(r0.Scale(sr)).Normalize()
	p.CamFwd = fwd

	pos := cam.Pos.Add(cam.Jiggle.Pos)
	if cam.ShakeTime > 0 && cam.ShakeMag > 0 {
		t := float64(tick)
		mag := cam.ShakeMag * 0.06 // scale shake magnitude cleanly into meters
		if mag > 0.35 {
			mag = 0.35
		}
		sx := math.Sin(t*2.1) * mag
		sy := math.Cos(t*3.3) * mag
		pos = pos.Add(p.CamRight.Scale(sx)).Add(p.CamUp.Scale(sy))
	}
	p.CamPos = pos
}

// WorldToView transforms a world-space point into camera view coordinates:
// vx = +right, vy = +up, vz = +forward depth in front of the camera.
func (p *Pipeline3D) WorldToView(worldPos model.Vec3) model.Vec3 {
	d := worldPos.Sub(p.CamPos)
	return model.Vec3{
		X: d.Dot(p.CamRight),
		Y: d.Dot(p.CamUp),
		Z: d.Dot(p.CamFwd),
	}
}

// ViewToWorld converts a camera-local coordinate (x=right, y=up, z=forward) to world space.
func (p *Pipeline3D) ViewToWorld(viewPos model.Vec3) model.Vec3 {
	return p.CamPos.
		Add(p.CamRight.Scale(viewPos.X)).
		Add(p.CamUp.Scale(viewPos.Y)).
		Add(p.CamFwd.Scale(viewPos.Z))
}

// ProjectPoint projects a 3D world point to 2D screen pixels and view depth.
// visible is false if the point is behind the near plane or beyond the far plane.
func (p *Pipeline3D) ProjectPoint(worldPos model.Vec3) (sx, sy, depth float64, visible bool) {
	v := p.WorldToView(worldPos)
	if v.Z < p.Near || v.Z > p.Far {
		return 0, 0, v.Z, false
	}
	invZ := p.Focal / v.Z
	sx = p.Width*0.5 + v.X*invZ
	sy = p.Height*0.5 - v.Y*invZ
	return sx, sy, v.Z, true
}

// ShadeFlat computes SUPERHOT / PEAK / Risk of Rain 2 flat shading:
// directional sun light + cool rim fill + hemisphere ambient + top-ledge luminance pop
// + molten lava underglow from below + smooth biome atmospheric distance fog.
func (p *Pipeline3D) ShadeFlat(base color.RGBA, normal, centroid model.Vec3, viewDepth float64, flags triFlags) color.RGBA {
	if base.A == 0 {
		return base
	}
	r := float64(base.R)
	g := float64(base.G)
	b := float64(base.B)

	if flags&triUnlit == 0 {
		nDotSun := normal.Dot(p.SunDir)
		sun := 0.0
		if nDotSun > 0 {
			sun = nDotSun
		}
		nDotFill := normal.Dot(p.FillDir)
		fill := 0.0
		if nDotFill > 0 {
			fill = nDotFill
		}

		// Hemisphere ambient: sky overhead (0.48) -> shadow floor (0.28) so undersides stay readable.
		hemi := 0.38 + 0.14*normal.Y
		shade := hemi + 0.52*sun + 0.14*fill

		// SUPERHOT / PEAK crisp ledge readability: upward-facing jumpable tops pop slightly brighter.
		if normal.Y > 0.70 {
			shade += 0.10
		} else if math.Abs(normal.X) > 0.70 {
			// Subtle axis contrast between X-facing and Z-facing architectural faces.
			shade *= 0.94
		}

		if shade < 0.24 {
			shade = 0.24
		}
		if shade > 1.22 {
			shade = 1.22
		}

		r *= shade
		g *= shade
		b *= shade

		// Dynamic molten lava underglow cast upward onto architecture within 24m of LavaY.
		distLava := centroid.Y - p.LavaY
		if distLava < 24.0 {
			prox := clamp01(1.0 - math.Max(0, distLava)/24.0)
			prox *= prox
			// Strongest on downward-facing undersides and vertical sides.
			under := clamp01(0.42 - 0.58*normal.Y)
			glow := prox * (0.20 + 0.80*under) * 0.62
			r += float64(p.Theme.LavaColor.R) * glow
			g += float64(p.Theme.LavaColor.G) * glow * 0.72
			b += float64(p.Theme.LavaColor.B) * glow * 0.35
		}
	}

	out := color.RGBA{
		R: clampU8(r),
		G: clampU8(g),
		B: clampU8(b),
		A: base.A,
	}

	// Smooth biome atmospheric fog.
	if flags&triNoFog == 0 && viewDepth > p.FogStart {
		fogT := clamp01((viewDepth - p.FogStart) / (p.FogEnd - p.FogStart))
		fogT = fogT * fogT * (3 - 2*fogT) // smoothstep
		maxFog := 0.86
		if flags&triUnlit != 0 {
			maxFog = 0.32 // glowing portals, lava & beams pierce through fog
		}
		out = lerpColor(out, p.Theme.FogColor, fogT*maxFog)
	}

	return out
}

// AddTri submits a single world-space CCW triangle (outward normal = (b-a) x (c-a)).
func (p *Pipeline3D) AddTri(a, b, c model.Vec3, baseCol color.RGBA, flags triFlags) {
	if baseCol.A == 0 {
		return
	}
	p.SubmittedTris++

	edge1 := b.Sub(a)
	edge2 := c.Sub(a)
	rawNormal := edge1.Cross(edge2)
	nLenSq := rawNormal.LenSq()
	if nLenSq < 1e-12 {
		p.CulledTris++
		return
	}

	// Exact perspective backface culling in world space.
	toCam := p.CamPos.Sub(a)
	dotCam := rawNormal.Dot(toCam)
	if flags&triDoubleSided == 0 {
		if dotCam <= 0 {
			p.CulledTris++
			return
		}
	} else if dotCam < 0 {
		// Flip normal for double-sided triangle viewed from the back so shading stays accurate.
		rawNormal = rawNormal.Neg()
	}

	va := p.WorldToView(a)
	vb := p.WorldToView(b)
	vc := p.WorldToView(c)

	near := p.Near
	// Quick near/far rejection.
	if va.Z < near && vb.Z < near && vc.Z < near {
		p.CulledTris++
		return
	}
	if va.Z > p.Far && vb.Z > p.Far && vc.Z > p.Far {
		p.CulledTris++
		return
	}

	normal := rawNormal.Scale(1.0 / math.Sqrt(nLenSq))
	centroid := a.Add(b).Add(c).Scale(1.0 / 3.0)
	avgDepth := (va.Z + vb.Z + vc.Z) / 3.0
	if avgDepth < near {
		avgDepth = near
	}
	shaded := p.ShadeFlat(baseCol, normal, centroid, avgDepth, flags)
	fg := flags&triForeground != 0

	// Near-plane frustum clipping: guarantees z_view >= Near so triangles never invert or blow up.
	inA := va.Z >= near
	inB := vb.Z >= near
	inC := vc.Z >= near

	if inA && inB && inC {
		p.emitViewTri(va, vb, vc, shaded, fg)
		return
	}

	p.ClippedTris++
	// Collect inside vs outside vertices preserving winding order.
	var inside [3]model.Vec3
	var outside [3]model.Vec3
	inCount := 0
	outCount := 0

	// Rotate vertices so inside ones are grouped cleanly while maintaining cyclic order.
	verts := [3]model.Vec3{va, vb, vc}
	ins := [3]bool{inA, inB, inC}
	for i := 0; i < 3; i++ {
		if ins[i] {
			inside[inCount] = verts[i]
			inCount++
		} else {
			outside[outCount] = verts[i]
			outCount++
		}
	}

	clipEdge := func(vIn, vOut model.Vec3) model.Vec3 {
		dz := vOut.Z - vIn.Z
		if math.Abs(dz) < 1e-9 {
			return model.Vec3{X: vIn.X, Y: vIn.Y, Z: near}
		}
		t := (near - vIn.Z) / dz
		return model.Vec3{
			X: vIn.X + (vOut.X-vIn.X)*t,
			Y: vIn.Y + (vOut.Y-vIn.Y)*t,
			Z: near,
		}
	}

	if inCount == 1 {
		// 1 inside, 2 outside -> 1 clipped triangle.
		// Find original index of the inside vertex to preserve winding.
		idx := 0
		if inB {
			idx = 1
		} else if inC {
			idx = 2
		}
		v0 := verts[idx]
		v1 := verts[(idx+1)%3]
		v2 := verts[(idx+2)%3]
		c1 := clipEdge(v0, v1)
		c2 := clipEdge(v0, v2)
		p.emitViewTri(v0, c1, c2, shaded, fg)
		return
	}

	if inCount == 2 {
		// 2 inside, 1 outside -> 2 clipped triangles.
		idxOut := 0
		if !inB {
			idxOut = 1
		} else if !inC {
			idxOut = 2
		}
		vOut := verts[idxOut]
		v1 := verts[(idxOut+1)%3] // inside
		v2 := verts[(idxOut+2)%3] // inside
		c1 := clipEdge(v1, vOut)
		c2 := clipEdge(v2, vOut)
		// Winding of original was (vOut, v1, v2) -> replacing vOut by edge (c2 -> c1) gives (v1, v2, c2) & (v1, c2, c1).
		p.emitViewTri(v1, v2, c2, shaded, fg)
		p.emitViewTri(v1, c2, c1, shaded, fg)
	}
}

func (p *Pipeline3D) emitViewTri(va, vb, vc model.Vec3, col color.RGBA, fg bool) {
	halfW := p.Width * 0.5
	halfH := p.Height * 0.5

	invA := p.Focal / va.Z
	x0 := halfW + va.X*invA
	y0 := halfH - va.Y*invA

	invB := p.Focal / vb.Z
	x1 := halfW + vb.X*invB
	y1 := halfH - vb.Y*invB

	invC := p.Focal / vc.Z
	x2 := halfW + vc.X*invC
	y2 := halfH - vc.Y*invC

	// Coarse 2D viewport frustum rejection.
	if (x0 < -4 && x1 < -4 && x2 < -4) || (x0 > p.Width+4 && x1 > p.Width+4 && x2 > p.Width+4) {
		p.CulledTris++
		return
	}
	if (y0 < -4 && y1 < -4 && y2 < -4) || (y0 > p.Height+4 && y1 > p.Height+4 && y2 > p.Height+4) {
		p.CulledTris++
		return
	}

	depth := float32((va.Z + vb.Z + vc.Z) / 3.0)
	p.tris = append(p.tris, projectedTri{
		x0: float32(x0), y0: float32(y0),
		x1: float32(x1), y1: float32(y1),
		x2: float32(x2), y2: float32(y2),
		depth: depth,
		col:   col,
		fg:    fg,
	})
}

// TriCount returns the number of projected triangles currently queued for flushing.
func (p *Pipeline3D) TriCount() int {
	return len(p.tris)
}

// SortAndBuildBuffers sorts queued triangles back-to-front (world first, foreground viewmodel on top)
// and populates internal vertex/index slices. Exported/callable for headless unit testing.
func (p *Pipeline3D) SortAndBuildBuffers() {
	slices.SortFunc(p.tris, func(a, b projectedTri) int {
		if a.fg != b.fg {
			if a.fg {
				return 1 // foreground drawn AFTER world
			}
			return -1
		}
		// Back-to-front: larger depth drawn first.
		if a.depth > b.depth {
			return -1
		}
		if a.depth < b.depth {
			return 1
		}
		return 0
	})
}

// Flush sorts all queued triangles back-to-front and submits them in uint16-safe GPU batches
// to screen.DrawTriangles using the 1x1 white source image.
func (p *Pipeline3D) Flush(screen *ebiten.Image, whiteTex *ebiten.Image) {
	if screen == nil || whiteTex == nil || len(p.tris) == 0 {
		return
	}
	p.SortAndBuildBuffers()

	const maxTrisPerBatch = 20000 // 20000 * 3 = 60000 < 65535 (uint16 limit)
	opts := &ebiten.DrawTrianglesOptions{
		AntiAlias: false,
	}

	total := len(p.tris)
	for start := 0; start < total; start += maxTrisPerBatch {
		end := start + maxTrisPerBatch
		if end > total {
			end = total
		}
		p.verts = p.verts[:0]
		p.indices = p.indices[:0]

		var vi uint16
		for i := start; i < end; i++ {
			t := p.tris[i]
			af := float32(t.col.A) / 255.0
			rf := (float32(t.col.R) / 255.0) * af
			gf := (float32(t.col.G) / 255.0) * af
			bf := (float32(t.col.B) / 255.0) * af

			p.verts = append(p.verts,
				ebiten.Vertex{DstX: t.x0, DstY: t.y0, SrcX: 0.5, SrcY: 0.5, ColorR: rf, ColorG: gf, ColorB: bf, ColorA: af},
				ebiten.Vertex{DstX: t.x1, DstY: t.y1, SrcX: 0.5, SrcY: 0.5, ColorR: rf, ColorG: gf, ColorB: bf, ColorA: af},
				ebiten.Vertex{DstX: t.x2, DstY: t.y2, SrcX: 0.5, SrcY: 0.5, ColorR: rf, ColorG: gf, ColorB: bf, ColorA: af},
			)
			p.indices = append(p.indices, vi, vi+1, vi+2)
			vi += 3
		}
		screen.DrawTriangles(p.verts, p.indices, whiteTex, opts)
	}
}

// --- Fast Reusable 3D Mesh Builders ---

// AddQuad emits a CCW quad (a, b, c, d) as two triangles.
func (p *Pipeline3D) AddQuad(a, b, c, d model.Vec3, col color.RGBA, flags triFlags) {
	p.AddTri(a, b, c, col, flags)
	p.AddTri(a, c, d, col, flags)
}

// AddBox emits an axis-aligned 3D box centered at center with half extents halfSize.
func (p *Pipeline3D) AddBox(center, halfSize model.Vec3, col color.RGBA, flags triFlags) {
	p.AddBoxTopColored(center, halfSize, col, col, col, flags)
}

// AddBoxTopColored emits an axis-aligned 3D box with distinct side, top, and bottom colors
// for crisp SUPERHOT / PEAK jumpable ledge separation.
func (p *Pipeline3D) AddBoxTopColored(center, halfSize model.Vec3, sideCol, topCol, botCol color.RGBA, flags triFlags) {
	x0, x1 := center.X-halfSize.X, center.X+halfSize.X
	y0, y1 := center.Y-halfSize.Y, center.Y+halfSize.Y
	z0, z1 := center.Z-halfSize.Z, center.Z+halfSize.Z

	// 8 corners
	p000 := model.Vec3{X: x0, Y: y0, Z: z0}
	p100 := model.Vec3{X: x1, Y: y0, Z: z0}
	p110 := model.Vec3{X: x1, Y: y1, Z: z0}
	p010 := model.Vec3{X: x0, Y: y1, Z: z0}

	p001 := model.Vec3{X: x0, Y: y0, Z: z1}
	p101 := model.Vec3{X: x1, Y: y0, Z: z1}
	p111 := model.Vec3{X: x1, Y: y1, Z: z1}
	p011 := model.Vec3{X: x0, Y: y1, Z: z1}

	// Outward CCW faces (verified right-handed: (b-a) x (c-a) points outward).
	// +Y (top)
	p.AddQuad(p011, p111, p110, p010, topCol, flags)
	// -Y (bottom)
	p.AddQuad(p000, p100, p101, p001, botCol, flags)
	// +Z (south)
	p.AddQuad(p001, p101, p111, p011, sideCol, flags)
	// -Z (north)
	p.AddQuad(p100, p000, p010, p110, sideCol, flags)
	// +X (east)
	p.AddQuad(p101, p100, p110, p111, sideCol, flags)
	// -X (west)
	p.AddQuad(p000, p001, p011, p010, sideCol, flags)
}

// AddOrientedBox emits a 3D box oriented by orthonormal basis (right, up, fwd).
// Convention: right x up == -fwd (matching ForwardFromYawPitch where Right x Up = +Z = -Fwd).
func (p *Pipeline3D) AddOrientedBox(center, halfSize, right, up, fwd model.Vec3, col color.RGBA, flags triFlags) {
	rx := right.Scale(halfSize.X)
	uy := up.Scale(halfSize.Y)
	fz := fwd.Scale(halfSize.Z) // +fwd points forward (-Z local)

	// Define 8 corners: back = -fz, front = +fz
	blb := center.Sub(rx).Sub(uy).Sub(fz) // -X -Y -fwd
	brb := center.Add(rx).Sub(uy).Sub(fz) // +X -Y -fwd
	brt := center.Add(rx).Add(uy).Sub(fz) // +X +Y -fwd
	blt := center.Sub(rx).Add(uy).Sub(fz) // -X +Y -fwd

	blf := center.Sub(rx).Sub(uy).Add(fz) // -X -Y +fwd
	brf := center.Add(rx).Sub(uy).Add(fz) // +X -Y +fwd
	brtf := center.Add(rx).Add(uy).Add(fz)
	bltf := center.Sub(rx).Add(uy).Add(fz)

	// Verify winding: when right=(1,0,0), up=(0,1,0), fwd=(0,0,-1):
	// blb=(-1,-1,+1), brb=(+1,-1,+1), brt=(+1,+1,+1), blt=(-1,+1,+1) -> -fwd face (+Z)
	// (brb-blb) x (brt-blb) = (+2,0,0) x (+2,+2,0) = (0,0,+4) = -fwd (outward!)
	p.AddQuad(blb, brb, brt, blt, col, flags)     // back (-fwd)
	p.AddQuad(brf, blf, bltf, brtf, col, flags)   // front (+fwd)
	p.AddQuad(blt, brt, brtf, bltf, col, flags)   // top (+up)
	p.AddQuad(blf, brf, brb, blb, col, flags)     // bottom (-up)
	p.AddQuad(brb, brf, brtf, brt, col, flags)    // right (+right)
	p.AddQuad(blf, blb, blt, bltf, col, flags)    // left (-right)
}

// AddRamp emits a true 3D sloped wedge inside bounds ascending along rampDir.
func (p *Pipeline3D) AddRamp(bounds model.AABB3, rampDir model.Vec3, sideCol, topCol color.RGBA, flags triFlags) {
	dir := rampDir.Horizontal()
	if dir.LenSq() < 1e-6 {
		dir = model.Vec3{Z: -1}
	} else {
		dir = dir.Normalize()
	}
	// Snap to dominant horizontal axis so the wedge fits bounds cleanly.
	x0, x1 := bounds.Min.X, bounds.Max.X
	y0, y1 := bounds.Min.Y, bounds.Max.Y
	z0, z1 := bounds.Min.Z, bounds.Max.Z

	// Base 4 corners at y0, and high edge 2 corners at y1.
	var lowL, lowR, highL, highR, topL, topR model.Vec3
	if math.Abs(dir.X) >= math.Abs(dir.Z) {
		if dir.X > 0 {
			// Ascends toward +X
			lowL = model.Vec3{X: x0, Y: y0, Z: z0}
			lowR = model.Vec3{X: x0, Y: y0, Z: z1}
			highL = model.Vec3{X: x1, Y: y0, Z: z0}
			highR = model.Vec3{X: x1, Y: y0, Z: z1}
			topL = model.Vec3{X: x1, Y: y1, Z: z0}
			topR = model.Vec3{X: x1, Y: y1, Z: z1}
		} else {
			// Ascends toward -X
			lowL = model.Vec3{X: x1, Y: y0, Z: z1}
			lowR = model.Vec3{X: x1, Y: y0, Z: z0}
			highL = model.Vec3{X: x0, Y: y0, Z: z1}
			highR = model.Vec3{X: x0, Y: y0, Z: z0}
			topL = model.Vec3{X: x0, Y: y1, Z: z1}
			topR = model.Vec3{X: x0, Y: y1, Z: z0}
		}
	} else {
		if dir.Z > 0 {
			// Ascends toward +Z
			lowL = model.Vec3{X: x1, Y: y0, Z: z0}
			lowR = model.Vec3{X: x0, Y: y0, Z: z0}
			highL = model.Vec3{X: x1, Y: y0, Z: z1}
			highR = model.Vec3{X: x0, Y: y0, Z: z1}
			topL = model.Vec3{X: x1, Y: y1, Z: z1}
			topR = model.Vec3{X: x0, Y: y1, Z: z1}
		} else {
			// Ascends toward -Z
			lowL = model.Vec3{X: x0, Y: y0, Z: z1}
			lowR = model.Vec3{X: x1, Y: y0, Z: z1}
			highL = model.Vec3{X: x0, Y: y0, Z: z0}
			highR = model.Vec3{X: x1, Y: y0, Z: z0}
			topL = model.Vec3{X: x0, Y: y1, Z: z0}
			topR = model.Vec3{X: x1, Y: y1, Z: z0}
		}
	}

	// Sloped top surface (double-checked outward normal upward/backward)
	p.AddQuad(lowL, lowR, topR, topL, topCol, flags)
	// Vertical high back wall
	p.AddQuad(highR, highL, topL, topR, sideCol, flags)
	// Bottom face
	p.AddQuad(lowR, lowL, highL, highR, brighten(sideCol, 0.72), flags)
	// Left & right triangular cheeks
	p.AddTri(lowL, topL, highL, sideCol, flags)
	p.AddTri(lowR, highR, topR, sideCol, flags)
}

// AddOctahedron emits a faceted 8-triangle diamond/crystal centered at center.
func (p *Pipeline3D) AddOctahedron(center model.Vec3, rx, ry, rz, yaw float64, col color.RGBA, flags triFlags) {
	top := model.Vec3{X: center.X, Y: center.Y + ry, Z: center.Z}
	bot := model.Vec3{X: center.X, Y: center.Y - ry, Z: center.Z}

	c := math.Cos(yaw)
	s := math.Sin(yaw)
	ring := [4]model.Vec3{
		{X: center.X + rx*c, Y: center.Y, Z: center.Z + rx*s},
		{X: center.X - rz*s, Y: center.Y, Z: center.Z + rz*c},
		{X: center.X - rx*c, Y: center.Y, Z: center.Z - rx*s},
		{X: center.X + rz*s, Y: center.Y, Z: center.Z - rz*c},
	}

	// Right-handed outward CCW: as angle increases from +X toward +Z (clockwise from +Y),
	// ring[i+1] -> ring[i] -> top has outward normal.
	for i := 0; i < 4; i++ {
		next := (i + 1) & 3
		p.AddTri(ring[next], ring[i], top, col, flags)
		p.AddTri(ring[i], ring[next], bot, brighten(col, 0.84), flags)
	}
}

// AddPrism emits a vertical N-sided prism centered at center with radius and full height.
func (p *Pipeline3D) AddPrism(center model.Vec3, radius, height float64, sides int, yaw float64, col color.RGBA, flags triFlags) {
	if sides < 3 {
		sides = 6
	}
	if sides > 16 {
		sides = 16
	}
	halfH := height * 0.5
	topCenter := model.Vec3{X: center.X, Y: center.Y + halfH, Z: center.Z}
	botCenter := model.Vec3{X: center.X, Y: center.Y - halfH, Z: center.Z}
	topCol := brighten(col, 1.08)
	botCol := brighten(col, 0.78)

	step := (2 * math.Pi) / float64(sides)
	var prevTop, prevBot model.Vec3
	for i := 0; i <= sides; i++ {
		ang := yaw + float64(i)*step
		dx := math.Cos(ang) * radius
		dz := math.Sin(ang) * radius
		curTop := model.Vec3{X: center.X + dx, Y: center.Y + halfH, Z: center.Z + dz}
		curBot := model.Vec3{X: center.X + dx, Y: center.Y - halfH, Z: center.Z + dz}
		if i > 0 {
			p.AddQuad(curBot, prevBot, prevTop, curTop, col, flags)
			p.AddTri(topCenter, curTop, prevTop, topCol, flags)
			p.AddTri(botCenter, prevBot, curBot, botCol, flags)
		}
		prevTop = curTop
		prevBot = curBot
	}
}

// AddCylinder emits a tapered N-sided cylinder/limb from p0 (radius r0) to p1 (radius r1).
func (p *Pipeline3D) AddCylinder(p0, p1 model.Vec3, r0, r1 float64, sides int, col color.RGBA, flags triFlags) {
	axis := p1.Sub(p0)
	length := axis.Len()
	if length < 1e-5 {
		return
	}
	if sides < 3 {
		sides = 4
	}
	if sides > 12 {
		sides = 12
	}
	dir := axis.Scale(1.0 / length)
	ref := model.Vec3{Y: 1}
	if math.Abs(dir.Dot(ref)) > 0.92 {
		ref = model.Vec3{X: 1}
	}
	u := dir.Cross(ref).Normalize()
	v := dir.Cross(u).Normalize()

	step := (2 * math.Pi) / float64(sides)
	var prev0, prev1 model.Vec3
	for i := 0; i <= sides; i++ {
		ang := float64(i) * step
		ca := math.Cos(ang)
		sa := math.Sin(ang)
		off := u.Scale(ca).Add(v.Scale(sa))
		c0 := p0.Add(off.Scale(r0))
		c1 := p1.Add(off.Scale(r1))
		if i > 0 {
			p.AddQuad(prev0, c0, c1, prev1, col, flags)
			p.AddTri(p0, c0, prev0, brighten(col, 0.85), flags)
			p.AddTri(p1, prev1, c1, brighten(col, 1.05), flags)
		}
		prev0 = c0
		prev1 = c1
	}
}

// AddBeam3D emits a lightweight 4-sided glowing 3D beam from p0 to p1.
func (p *Pipeline3D) AddBeam3D(p0, p1 model.Vec3, radius float64, col color.RGBA, flags triFlags) {
	p.AddCylinder(p0, p1, radius, radius, 4, col, flags)
}

// AddRing3D emits a flat segmented 3D ring centered at center lying in the plane perpendicular to normal.
func (p *Pipeline3D) AddRing3D(center, normal model.Vec3, innerR, outerR float64, segments int, col color.RGBA, flags triFlags) {
	if segments < 6 {
		segments = 6
	}
	if segments > 24 {
		segments = 24
	}
	n := normal.Normalize()
	if n.ApproxZero() {
		n = model.Vec3Up()
	}
	ref := model.Vec3Up()
	if math.Abs(n.Dot(ref)) > 0.92 {
		ref = model.Vec3{X: 1}
	}
	u := n.Cross(ref).Normalize()
	v := n.Cross(u).Normalize()

	step := (2 * math.Pi) / float64(segments)
	var prevIn, prevOut model.Vec3
	for i := 0; i <= segments; i++ {
		ang := float64(i) * step
		dir := u.Scale(math.Cos(ang)).Add(v.Scale(math.Sin(ang)))
		curIn := center.Add(dir.Scale(innerR))
		curOut := center.Add(dir.Scale(outerR))
		if i > 0 {
			p.AddQuad(prevIn, prevOut, curOut, curIn, col, flags|triDoubleSided)
		}
		prevIn = curIn
		prevOut = curOut
	}
}

// AddBillboardDiamond emits a camera-facing diamond quad at center (fast 3D particles & glints).
func (p *Pipeline3D) AddBillboardDiamond(center model.Vec3, size float64, col color.RGBA, flags triFlags) {
	if size <= 0 {
		return
	}
	r := p.CamRight.Scale(size)
	u := p.CamUp.Scale(size)
	top := center.Add(u)
	bot := center.Sub(u)
	left := center.Sub(r)
	right := center.Add(r)
	p.AddQuad(left, bot, right, top, col, flags|triDoubleSided)
}
