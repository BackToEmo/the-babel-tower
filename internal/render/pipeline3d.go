package render

import (
	"image/color"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"the-babel-tower/internal/assets"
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

// projectedTri is a Gouraud- or flat-shaded, near-clipped, screen-space triangle ready for depth sorting.
type projectedTri struct {
	x0, y0 float32
	x1, y1 float32
	x2, y2 float32
	depth  float32
	c0     color.RGBA
	c1     color.RGBA
	c2     color.RGBA
	fg     bool
}

// Pipeline3D transforms, culls, clips, Gouraud/flat-shades, depth-sorts, and batches 3D triangles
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

	// Reusable per-mesh scratch buffers (zero heap allocs per frame).
	meshWorldPos  []model.Vec3
	meshWorldNorm []model.Vec3
	meshViewPos   []model.Vec3
	meshColors    []color.RGBA

	// Metrics for diagnostics and tests.
	SubmittedTris int
	CulledTris    int
	ClippedTris   int
}

// NewPipeline3D creates a pre-allocated 3D triangle pipeline for width x height rendering.
func NewPipeline3D(width, height int) *Pipeline3D {
	p := &Pipeline3D{
		Width:         float64(width),
		Height:        float64(height),
		Near:          0.15,
		Far:           model.FarPlane,
		FOVDeg:        74.0,
		SunDir:        model.Vec3{X: 0.35, Y: 0.85, Z: 0.40}.Normalize(),
		FillDir:       model.Vec3{X: -0.45, Y: 0.30, Z: -0.55}.Normalize(),
		FogStart:      30.0,
		FogEnd:        115.0,
		tris:          make([]projectedTri, 0, 12288),
		verts:         make([]ebiten.Vertex, 0, 24576),
		indices:       make([]uint16, 0, 24576),
		meshWorldPos:  make([]model.Vec3, 0, 512),
		meshWorldNorm: make([]model.Vec3, 0, 512),
		meshViewPos:   make([]model.Vec3, 0, 512),
		meshColors:    make([]color.RGBA, 0, 512),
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

// ShadeVertex computes smooth per-vertex Gouraud lighting:
// directional key light + cool rim/fill light + hemisphere ambient + subtle Blinn-Phong specular
// + emissive self-illumination + molten lava underglow + smooth biome atmospheric distance fog.
func (p *Pipeline3D) ShadeVertex(base color.RGBA, normal, worldPos model.Vec3, viewDepth, emissive float64, flags triFlags) color.RGBA {
	if base.A == 0 {
		return base
	}
	r := float64(base.R)
	g := float64(base.G)
	b := float64(base.B)

	if flags&triUnlit == 0 && emissive < 0.999 {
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

		// Hemisphere ambient: sky overhead -> soft shadow underside.
		hemi := 0.39 + 0.16*normal.Y
		keyLit := hemi + 0.54*sun + 0.14*fill

		// Subtle upward-facing ledge luminance lift for clean parkour readability.
		if normal.Y > 0.65 {
			keyLit += 0.08 * ((normal.Y - 0.65) / 0.35)
		}
		if keyLit < 0.25 {
			keyLit = 0.25
		}
		if keyLit > 1.24 {
			keyLit = 1.24
		}

		// Cool rim/fill color modulation (subtle cool blue-slate lift on fill side).
		lr := r*keyLit + 10.0*fill
		lg := g*keyLit + 14.0*fill
		lb := b*keyLit + 22.0*fill

		// Subtle Blinn-Phong specular highlight for smooth curved silhouettes.
		viewDir := p.CamPos.Sub(worldPos)
		vLenSq := viewDir.LenSq()
		if vLenSq > 1e-6 && sun > 0.02 {
			vDir := viewDir.Scale(1.0 / math.Sqrt(vLenSq))
			halfVec := p.SunDir.Add(vDir).Normalize()
			ndh := normal.Dot(halfVec)
			if ndh > 0 {
				// Fast specular power ~16 via squaring 4 times (zero math.Pow overhead!).
				s2 := ndh * ndh
				s4 := s2 * s2
				s8 := s4 * s4
				spec := s8 * s8 * 54.0
				lr += spec
				lg += spec * 0.97
				lb += spec * 0.92
			}
		}

		// Dynamic molten lava underglow cast upward onto architecture within 24m of LavaY.
		distLava := worldPos.Y - p.LavaY
		if distLava < 24.0 {
			prox := clamp01(1.0 - math.Max(0, distLava)/24.0)
			prox *= prox
			under := clamp01(0.44 - 0.56*normal.Y)
			glow := prox * (0.20 + 0.80*under) * 0.60
			lr += float64(p.Theme.LavaColor.R) * glow
			lg += float64(p.Theme.LavaColor.G) * glow * 0.72
			lb += float64(p.Theme.LavaColor.B) * glow * 0.35
		}

		if emissive > 0 {
			em := clamp01(emissive)
			r = lr*(1.0-em) + r*em*1.08
			g = lg*(1.0-em) + g*em*1.08
			b = lb*(1.0-em) + b*em*1.08
		} else {
			r, g, b = lr, lg, lb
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
		maxFog := 0.84
		if flags&triUnlit != 0 || emissive >= 0.7 {
			maxFog = 0.30 // glowing portals, lava, lasers & beacons pierce through fog
		} else if emissive > 0 {
			maxFog = 0.84*(1.0-emissive) + 0.30*emissive
		}
		out = lerpColor(out, p.Theme.FogColor, fogT*maxFog)
	}

	return out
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

// AddTri submits a single world-space CCW flat-shaded triangle (outward normal = (b-a) x (c-a)).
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
	p.clipAndEmitViewTri(va, vb, vc, shaded, shaded, shaded, flags&triForeground != 0)
}

// AddTriGouraud submits a single world-space CCW triangle with smooth per-vertex normals.
func (p *Pipeline3D) AddTriGouraud(a, b, c, na, nb, nc model.Vec3, baseCol color.RGBA, emissive float64, flags triFlags) {
	if baseCol.A == 0 {
		return
	}
	p.SubmittedTris++

	edge1 := b.Sub(a)
	edge2 := c.Sub(a)
	rawNormal := edge1.Cross(edge2)
	if rawNormal.LenSq() < 1e-12 {
		p.CulledTris++
		return
	}

	toCam := p.CamPos.Sub(a)
	dotCam := rawNormal.Dot(toCam)
	if flags&triDoubleSided == 0 {
		if dotCam <= 0 {
			p.CulledTris++
			return
		}
	} else if dotCam < 0 {
		na = na.Neg()
		nb = nb.Neg()
		nc = nc.Neg()
	}

	va := p.WorldToView(a)
	vb := p.WorldToView(b)
	vc := p.WorldToView(c)

	near := p.Near
	if va.Z < near && vb.Z < near && vc.Z < near {
		p.CulledTris++
		return
	}
	if va.Z > p.Far && vb.Z > p.Far && vc.Z > p.Far {
		p.CulledTris++
		return
	}

	ca := p.ShadeVertex(baseCol, na, a, math.Max(near, va.Z), emissive, flags)
	cb := p.ShadeVertex(baseCol, nb, b, math.Max(near, vb.Z), emissive, flags)
	cc := p.ShadeVertex(baseCol, nc, c, math.Max(near, vc.Z), emissive, flags)
	p.clipAndEmitViewTri(va, vb, vc, ca, cb, cc, flags&triForeground != 0)
}

// clipAndEmitViewTri performs near-plane frustum clipping (z_view >= p.Near) while interpolating
// both 3D view positions and per-vertex Gouraud colors cleanly across clipped edges.
func (p *Pipeline3D) clipAndEmitViewTri(va, vb, vc model.Vec3, ca, cb, cc color.RGBA, fg bool) {
	near := p.Near
	inA := va.Z >= near
	inB := vb.Z >= near
	inC := vc.Z >= near

	if inA && inB && inC {
		p.emitViewTriGouraud(va, vb, vc, ca, cb, cc, fg)
		return
	}

	p.ClippedTris++
	verts := [3]model.Vec3{va, vb, vc}
	cols := [3]color.RGBA{ca, cb, cc}
	ins := [3]bool{inA, inB, inC}

	inCount := 0
	for i := 0; i < 3; i++ {
		if ins[i] {
			inCount++
		}
	}

	clipEdge := func(vIn, vOut model.Vec3, cIn, cOut color.RGBA) (model.Vec3, color.RGBA) {
		dz := vOut.Z - vIn.Z
		if math.Abs(dz) < 1e-9 {
			return model.Vec3{X: vIn.X, Y: vIn.Y, Z: near}, cIn
		}
		t := clamp01((near - vIn.Z) / dz)
		return model.Vec3{
			X: vIn.X + (vOut.X-vIn.X)*t,
			Y: vIn.Y + (vOut.Y-vIn.Y)*t,
			Z: near,
		}, lerpColor(cIn, cOut, t)
	}

	if inCount == 1 {
		idx := 0
		if inB {
			idx = 1
		} else if inC {
			idx = 2
		}
		i1 := (idx + 1) % 3
		i2 := (idx + 2) % 3
		p1, col1 := clipEdge(verts[idx], verts[i1], cols[idx], cols[i1])
		p2, col2 := clipEdge(verts[idx], verts[i2], cols[idx], cols[i2])
		p.emitViewTriGouraud(verts[idx], p1, p2, cols[idx], col1, col2, fg)
		return
	}

	if inCount == 2 {
		idxOut := 0
		if !inB {
			idxOut = 1
		} else if !inC {
			idxOut = 2
		}
		i1 := (idxOut + 1) % 3
		i2 := (idxOut + 2) % 3
		p1, col1 := clipEdge(verts[i1], verts[idxOut], cols[i1], cols[idxOut])
		p2, col2 := clipEdge(verts[i2], verts[idxOut], cols[i2], cols[idxOut])
		p.emitViewTriGouraud(verts[i1], verts[i2], p2, cols[i1], cols[i2], col2, fg)
		p.emitViewTriGouraud(verts[i1], p2, p1, cols[i1], col2, col1, fg)
	}
}

func (p *Pipeline3D) emitViewTriGouraud(va, vb, vc model.Vec3, ca, cb, cc color.RGBA, fg bool) {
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
		c0:    ca,
		c1:    cb,
		c2:    cc,
		fg:    fg,
	})
}

// AddMesh submits a smooth Gouraud-shaded 3D .obj mesh positioned at pos, scaled by scale,
// and rotated by Euler (yaw, pitch, roll) in radians (matching SetCamera's right-handed Y-up basis).
func (p *Pipeline3D) AddMesh(mesh *assets.Mesh, pos, scale model.Vec3, yaw, pitch, roll float64, baseCol color.RGBA, emissive float64) {
	p.AddMeshFlags(mesh, pos, scale, yaw, pitch, roll, baseCol, emissive, triDefault)
}

// AddMeshFlags is AddMesh with explicit triFlags (e.g., triForeground|triNoFog for viewmodels).
func (p *Pipeline3D) AddMeshFlags(mesh *assets.Mesh, pos, scale model.Vec3, yaw, pitch, roll float64, baseCol color.RGBA, emissive float64, flags triFlags) {
	if mesh == nil || len(mesh.Verts) == 0 || len(mesh.Tris) == 0 || baseCol.A == 0 {
		return
	}
	fwd := model.ForwardFromYawPitch(yaw, pitch).Normalize()
	r0 := model.RightFromYaw(yaw).Normalize()
	u0 := r0.Cross(fwd).Normalize()
	cr, sr := math.Cos(roll), math.Sin(roll)
	right := r0.Scale(cr).Sub(u0.Scale(sr)).Normalize()
	up := u0.Scale(cr).Add(r0.Scale(sr)).Normalize()
	p.AddMeshBasisFlags(mesh, pos, scale, right, up, fwd, baseCol, emissive, flags)
}

// AddMeshBasis submits a smooth Gouraud-shaded 3D .obj mesh oriented by orthonormal basis (right, up, forward)
// where local +X maps to right, local +Y maps to up, and local -Z maps to forward.
func (p *Pipeline3D) AddMeshBasis(mesh *assets.Mesh, pos, scale, right, up, forward model.Vec3, baseCol color.RGBA, emissive float64) {
	p.AddMeshBasisFlags(mesh, pos, scale, right, up, forward, baseCol, emissive, triDefault)
}

// AddMeshBasisFlags is AddMeshBasis with explicit triFlags and zero-alloc vertex scratch caching.
func (p *Pipeline3D) AddMeshBasisFlags(mesh *assets.Mesh, pos, scale, right, up, forward model.Vec3, baseCol color.RGBA, emissive float64, flags triFlags) {
	if mesh == nil || len(mesh.Verts) == 0 || len(mesh.Tris) == 0 || baseCol.A == 0 {
		return
	}
	nVerts := len(mesh.Verts)
	if cap(p.meshWorldPos) < nVerts {
		p.meshWorldPos = make([]model.Vec3, nVerts)
		p.meshWorldNorm = make([]model.Vec3, nVerts)
		p.meshViewPos = make([]model.Vec3, nVerts)
		p.meshColors = make([]color.RGBA, nVerts)
	} else {
		p.meshWorldPos = p.meshWorldPos[:nVerts]
		p.meshWorldNorm = p.meshWorldNorm[:nVerts]
		p.meshViewPos = p.meshViewPos[:nVerts]
		p.meshColors = p.meshColors[:nVerts]
	}

	// Safe inverse scale for inverse-transpose normal transformation.
	invSX := safeInvScale(scale.X)
	invSY := safeInvScale(scale.Y)
	invSZ := safeInvScale(scale.Z)

	// Local +Z corresponds to -forward (right x up == -forward).
	back := forward.Neg()
	near := p.Near
	far := p.Far

	hasNorms := len(mesh.Normals) == nVerts
	allBehind := true
	allBeyond := true

	for i := 0; i < nVerts; i++ {
		lv := mesh.Verts[i]
		wx := pos.X + right.X*(lv.X*scale.X) + up.X*(lv.Y*scale.Y) + back.X*(lv.Z*scale.Z)
		wy := pos.Y + right.Y*(lv.X*scale.X) + up.Y*(lv.Y*scale.Y) + back.Y*(lv.Z*scale.Z)
		wz := pos.Z + right.Z*(lv.X*scale.X) + up.Z*(lv.Y*scale.Y) + back.Z*(lv.Z*scale.Z)
		wp := model.Vec3{X: wx, Y: wy, Z: wz}
		p.meshWorldPos[i] = wp

		vp := p.WorldToView(wp)
		p.meshViewPos[i] = vp
		if vp.Z >= near {
			allBehind = false
		}
		if vp.Z <= far {
			allBeyond = false
		}

		var wn model.Vec3
		if hasNorms {
			ln := mesh.Normals[i]
			nx := ln.X * invSX
			ny := ln.Y * invSY
			nz := ln.Z * invSZ
			wn = model.Vec3{
				X: right.X*nx + up.X*ny + back.X*nz,
				Y: right.Y*nx + up.Y*ny + back.Y*nz,
				Z: right.Z*nx + up.Z*ny + back.Z*nz,
			}.Normalize()
		} else {
			wn = model.Vec3Up()
		}
		p.meshWorldNorm[i] = wn
	}

	// Whole-mesh fast frustum reject!
	if allBehind || allBeyond {
		p.SubmittedTris += len(mesh.Tris)
		p.CulledTris += len(mesh.Tris)
		return
	}

	// Shade every vertex once (O(V) instead of O(3*T)).
	for i := 0; i < nVerts; i++ {
		depth := p.meshViewPos[i].Z
		if depth < near {
			depth = near
		}
		p.meshColors[i] = p.ShadeVertex(baseCol, p.meshWorldNorm[i], p.meshWorldPos[i], depth, emissive, flags)
	}

	fg := flags&triForeground != 0
	doubleSided := flags&triDoubleSided != 0

	for _, tri := range mesh.Tris {
		i0, i1, i2 := tri[0], tri[1], tri[2]
		if i0 < 0 || i1 < 0 || i2 < 0 || i0 >= nVerts || i1 >= nVerts || i2 >= nVerts {
			continue
		}
		p.SubmittedTris++

		va := p.meshViewPos[i0]
		vb := p.meshViewPos[i1]
		vc := p.meshViewPos[i2]
		if va.Z < near && vb.Z < near && vc.Z < near {
			p.CulledTris++
			continue
		}
		if va.Z > far && vb.Z > far && vc.Z > far {
			p.CulledTris++
			continue
		}

		a := p.meshWorldPos[i0]
		b := p.meshWorldPos[i1]
		c := p.meshWorldPos[i2]
		rawN := b.Sub(a).Cross(c.Sub(a))
		if rawN.LenSq() < 1e-12 {
			p.CulledTris++
			continue
		}
		dotCam := rawN.Dot(p.CamPos.Sub(a))
		if !doubleSided && dotCam <= 0 {
			p.CulledTris++
			continue
		}

		p.clipAndEmitViewTri(va, vb, vc, p.meshColors[i0], p.meshColors[i1], p.meshColors[i2], fg)
	}
}

func safeInvScale(s float64) float64 {
	if math.Abs(s) < 1e-5 {
		if s < 0 {
			return -1.0
		}
		return 1.0
	}
	return 1.0 / s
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
// to screen.DrawTriangles using the 1x1 white source image with per-vertex Gouraud colors.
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

			a0 := float32(t.c0.A) / 255.0
			r0 := (float32(t.c0.R) / 255.0) * a0
			g0 := (float32(t.c0.G) / 255.0) * a0
			b0 := (float32(t.c0.B) / 255.0) * a0

			a1 := float32(t.c1.A) / 255.0
			r1 := (float32(t.c1.R) / 255.0) * a1
			g1 := (float32(t.c1.G) / 255.0) * a1
			b1 := (float32(t.c1.B) / 255.0) * a1

			a2 := float32(t.c2.A) / 255.0
			r2 := (float32(t.c2.R) / 255.0) * a2
			g2 := (float32(t.c2.G) / 255.0) * a2
			b2 := (float32(t.c2.B) / 255.0) * a2

			p.verts = append(p.verts,
				ebiten.Vertex{DstX: t.x0, DstY: t.y0, SrcX: 0.5, SrcY: 0.5, ColorR: r0, ColorG: g0, ColorB: b0, ColorA: a0},
				ebiten.Vertex{DstX: t.x1, DstY: t.y1, SrcX: 0.5, SrcY: 0.5, ColorR: r1, ColorG: g1, ColorB: b1, ColorA: a1},
				ebiten.Vertex{DstX: t.x2, DstY: t.y2, SrcX: 0.5, SrcY: 0.5, ColorR: r2, ColorG: g2, ColorB: b2, ColorA: a2},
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

	p000 := model.Vec3{X: x0, Y: y0, Z: z0}
	p100 := model.Vec3{X: x1, Y: y0, Z: z0}
	p110 := model.Vec3{X: x1, Y: y1, Z: z0}
	p010 := model.Vec3{X: x0, Y: y1, Z: z0}

	p001 := model.Vec3{X: x0, Y: y0, Z: z1}
	p101 := model.Vec3{X: x1, Y: y0, Z: z1}
	p111 := model.Vec3{X: x1, Y: y1, Z: z1}
	p011 := model.Vec3{X: x0, Y: y1, Z: z1}

	p.AddQuad(p011, p111, p110, p010, topCol, flags)  // +Y (top)
	p.AddQuad(p000, p100, p101, p001, botCol, flags)  // -Y (bottom)
	p.AddQuad(p001, p101, p111, p011, sideCol, flags) // +Z (south)
	p.AddQuad(p100, p000, p010, p110, sideCol, flags) // -Z (north)
	p.AddQuad(p101, p100, p110, p111, sideCol, flags) // +X (east)
	p.AddQuad(p000, p001, p011, p010, sideCol, flags) // -X (west)
}

// AddOrientedBox emits a 3D box oriented by orthonormal basis (right, up, fwd).
// Convention: right x up == -fwd (matching ForwardFromYawPitch where Right x Up = +Z = -Fwd).
func (p *Pipeline3D) AddOrientedBox(center, halfSize, right, up, fwd model.Vec3, col color.RGBA, flags triFlags) {
	rx := right.Scale(halfSize.X)
	uy := up.Scale(halfSize.Y)
	fz := fwd.Scale(halfSize.Z)

	blb := center.Sub(rx).Sub(uy).Sub(fz)
	brb := center.Add(rx).Sub(uy).Sub(fz)
	brt := center.Add(rx).Add(uy).Sub(fz)
	blt := center.Sub(rx).Add(uy).Sub(fz)

	blf := center.Sub(rx).Sub(uy).Add(fz)
	brf := center.Add(rx).Sub(uy).Add(fz)
	brtf := center.Add(rx).Add(uy).Add(fz)
	bltf := center.Sub(rx).Add(uy).Add(fz)

	p.AddQuad(blb, brb, brt, blt, col, flags)
	p.AddQuad(brf, blf, bltf, brtf, col, flags)
	p.AddQuad(blt, brt, brtf, bltf, col, flags)
	p.AddQuad(blf, brf, brb, blb, col, flags)
	p.AddQuad(brb, brf, brtf, brt, col, flags)
	p.AddQuad(blf, blb, blt, bltf, col, flags)
}

// AddRamp emits a true 3D sloped wedge inside bounds ascending along rampDir.
func (p *Pipeline3D) AddRamp(bounds model.AABB3, rampDir model.Vec3, sideCol, topCol color.RGBA, flags triFlags) {
	dir := rampDir.Horizontal()
	if dir.LenSq() < 1e-6 {
		dir = model.Vec3{Z: -1}
	} else {
		dir = dir.Normalize()
	}
	x0, x1 := bounds.Min.X, bounds.Max.X
	y0, y1 := bounds.Min.Y, bounds.Max.Y
	z0, z1 := bounds.Min.Z, bounds.Max.Z

	var lowL, lowR, highL, highR, topL, topR model.Vec3
	if math.Abs(dir.X) >= math.Abs(dir.Z) {
		if dir.X > 0 {
			lowL = model.Vec3{X: x0, Y: y0, Z: z0}
			lowR = model.Vec3{X: x0, Y: y0, Z: z1}
			highL = model.Vec3{X: x1, Y: y0, Z: z0}
			highR = model.Vec3{X: x1, Y: y0, Z: z1}
			topL = model.Vec3{X: x1, Y: y1, Z: z0}
			topR = model.Vec3{X: x1, Y: y1, Z: z1}
		} else {
			lowL = model.Vec3{X: x1, Y: y0, Z: z1}
			lowR = model.Vec3{X: x1, Y: y0, Z: z0}
			highL = model.Vec3{X: x0, Y: y0, Z: z1}
			highR = model.Vec3{X: x0, Y: y0, Z: z0}
			topL = model.Vec3{X: x0, Y: y1, Z: z1}
			topR = model.Vec3{X: x0, Y: y1, Z: z0}
		}
	} else {
		if dir.Z > 0 {
			lowL = model.Vec3{X: x1, Y: y0, Z: z0}
			lowR = model.Vec3{X: x0, Y: y0, Z: z0}
			highL = model.Vec3{X: x1, Y: y0, Z: z1}
			highR = model.Vec3{X: x0, Y: y0, Z: z1}
			topL = model.Vec3{X: x1, Y: y1, Z: z1}
			topR = model.Vec3{X: x0, Y: y1, Z: z1}
		} else {
			lowL = model.Vec3{X: x0, Y: y0, Z: z1}
			lowR = model.Vec3{X: x1, Y: y0, Z: z1}
			highL = model.Vec3{X: x0, Y: y0, Z: z0}
			highR = model.Vec3{X: x1, Y: y0, Z: z0}
			topL = model.Vec3{X: x0, Y: y1, Z: z0}
			topR = model.Vec3{X: x1, Y: y1, Z: z0}
		}
	}

	p.AddQuad(lowL, lowR, topR, topL, topCol, flags)
	p.AddQuad(highR, highL, topL, topR, sideCol, flags)
	p.AddQuad(lowR, lowL, highL, highR, brighten(sideCol, 0.72), flags)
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
