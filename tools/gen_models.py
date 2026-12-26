#!/usr/bin/env python3
"""Procedural low/mid-poly 3D .obj mesh sculptor for The Babel Tower 3D v2.

Generates 32 smooth Gouraud-ready .obj models in assets/models/ with:
- Right-handed Y-up coordinates (+X right, +Y up, -Z forward)
- Outward-facing CCW triangle winding
- Area-weighted smooth per-vertex normals (1:1 v/vn pairs)
- Performance-friendly triangle budgets (40-180 tris regular, 180-310 bosses)
"""

import math
import os

OUT_DIR = os.path.join(
    os.path.dirname(os.path.dirname(os.path.abspath(__file__))),
    "assets",
    "models",
)


def v_add(a, b):
    return (a[0] + b[0], a[1] + b[1], a[2] + b[2])


def v_sub(a, b):
    return (a[0] - b[0], a[1] - b[1], a[2] - b[2])


def v_scale(a, s):
    return (a[0] * s, a[1] * s, a[2] * s)


def v_cross(a, b):
    return (
        a[1] * b[2] - a[2] * b[1],
        a[2] * b[0] - a[0] * b[2],
        a[0] * b[1] - a[1] * b[0],
    )


def v_len(a):
    return math.sqrt(a[0] * a[0] + a[1] * a[1] + a[2] * a[2])


def v_norm(a):
    l = v_len(a)
    if l < 1e-9:
        return (0.0, 1.0, 0.0)
    return (a[0] / l, a[1] / l, a[2] / l)


def rot_x(p, ang):
    c, s = math.cos(ang), math.sin(ang)
    return (p[0], p[1] * c - p[2] * s, p[1] * s + p[2] * c)


def rot_y(p, ang):
    c, s = math.cos(ang), math.sin(ang)
    return (p[0] * c + p[2] * s, p[1], -p[0] * s + p[2] * c)


def rot_z(p, ang):
    c, s = math.cos(ang), math.sin(ang)
    return (p[0] * c - p[1] * s, p[0] * s + p[1] * c, p[2])


class MeshBuilder:
    """Builds composed 3D meshes with automatic area-weighted smooth normals."""

    def __init__(self, name, comment=""):
        self.name = name
        self.comment = comment
        self.verts = []
        self.tris = []

    def add_vert(self, p):
        idx = len(self.verts)
        self.verts.append((float(p[0]), float(p[1]), float(p[2])))
        return idx

    def add_tri(self, i0, i1, i2):
        if i0 == i1 or i1 == i2 or i2 == i0:
            return
        # Skip zero-area degenerate triangles
        a, b, c = self.verts[i0], self.verts[i1], self.verts[i2]
        if v_len(v_cross(v_sub(b, a), v_sub(c, a))) < 1e-10:
            return
        self.tris.append((i0, i1, i2))

    def add_quad(self, i0, i1, i2, i3):
        self.add_tri(i0, i1, i2)
        self.add_tri(i0, i2, i3)

    def _xform_point(self, p, pos=(0, 0, 0), rot=(0, 0, 0), scale=(1, 1, 1)):
        x = p[0] * scale[0]
        y = p[1] * scale[1]
        z = p[2] * scale[2]
        q = (x, y, z)
        if rot[0]:
            q = rot_x(q, rot[0])
        if rot[1]:
            q = rot_y(q, rot[1])
        if rot[2]:
            q = rot_z(q, rot[2])
        return (q[0] + pos[0], q[1] + pos[1], q[2] + pos[2])

    def add_lathe(
        self,
        profile,
        segs=10,
        pos=(0, 0, 0),
        rot=(0, 0, 0),
        scale=(1, 1, 1),
        angle_offset=0.0,
        rx_scale=1.0,
        rz_scale=1.0,
        close_bottom=True,
        close_top=True,
    ):
        """Revolves a 2D profile [(r, y), ...] around the Y axis.

        Profile should be ordered from bottom (lowest y) to top (highest y)
        for outward CCW winding.
        """
        rings = []
        for r, y in profile:
            if r <= 1e-6:
                idx = self.add_vert(self._xform_point((0, y, 0), pos, rot, scale))
                rings.append([idx])
            else:
                ring = []
                for s in range(segs):
                    ang = angle_offset + 2.0 * math.pi * s / segs
                    px = math.cos(ang) * r * rx_scale
                    pz = -math.sin(ang) * r * rz_scale
                    ring.append(self.add_vert(self._xform_point((px, y, pz), pos, rot, scale)))
                rings.append(ring)

        for i in range(len(rings) - 1):
            r0, r1 = rings[i], rings[i + 1]
            if len(r0) == 1 and len(r1) == 1:
                continue
            elif len(r0) == 1:
                pole = r0[0]
                for s in range(segs):
                    s2 = (s + 1) % segs
                    self.add_tri(pole, r1[s2], r1[s])
            elif len(r1) == 1:
                pole = r1[0]
                for s in range(segs):
                    s2 = (s + 1) % segs
                    self.add_tri(r0[s], r0[s2], pole)
            else:
                for s in range(segs):
                    s2 = (s + 1) % segs
                    self.add_quad(r0[s], r0[s2], r1[s2], r1[s])

        if close_bottom and len(rings[0]) > 1:
            y0 = profile[0][1]
            pole = self.add_vert(self._xform_point((0, y0, 0), pos, rot, scale))
            r0 = rings[0]
            for s in range(segs):
                s2 = (s + 1) % segs
                self.add_tri(pole, r0[s2], r0[s])

        if close_top and len(rings[-1]) > 1:
            y1 = profile[-1][1]
            pole = self.add_vert(self._xform_point((0, y1, 0), pos, rot, scale))
            r1 = rings[-1]
            for s in range(segs):
                s2 = (s + 1) % segs
                self.add_tri(r1[s], r1[s2], pole)

    def add_sphere(self, radius=0.5, segs=10, rings=6, pos=(0, 0, 0), rot=(0, 0, 0), scale=(1, 1, 1)):
        profile = []
        for i in range(rings + 1):
            theta = -0.5 * math.pi + math.pi * i / rings
            r = max(0.0, math.cos(theta) * radius)
            y = math.sin(theta) * radius
            profile.append((r, y))
        self.add_lathe(profile, segs=segs, pos=pos, rot=rot, scale=scale, close_bottom=False, close_top=False)

    def add_capsule(self, radius=0.25, height=1.0, segs=8, cap_rings=2, pos=(0, 0, 0), rot=(0, 0, 0), scale=(1, 1, 1)):
        half_cyl = max(0.0, height * 0.5 - radius)
        profile = []
        for i in range(cap_rings + 1):
            theta = -0.5 * math.pi + (0.5 * math.pi) * i / cap_rings
            profile.append((max(0.0, math.cos(theta) * radius), -half_cyl + math.sin(theta) * radius))
        for i in range(cap_rings + 1):
            theta = (0.5 * math.pi) * i / cap_rings
            profile.append((max(0.0, math.cos(theta) * radius), half_cyl + math.sin(theta) * radius))
        self.add_lathe(profile, segs=segs, pos=pos, rot=rot, scale=scale, close_bottom=False, close_top=False)

    def add_cylinder(self, r_bot=0.3, r_top=0.3, height=1.0, segs=8, pos=(0, 0, 0), rot=(0, 0, 0), scale=(1, 1, 1), angle_offset=0.0):
        h = height * 0.5
        self.add_lathe([(r_bot, -h), (r_top, h)], segs=segs, pos=pos, rot=rot, scale=scale, angle_offset=angle_offset)

    def add_beveled_box(self, sx=1.0, sy=1.0, sz=1.0, bevel=0.08, pos=(0, 0, 0), rot=(0, 0, 0), taper_top=(1.0, 1.0), detailed=False):
        """Creates a smooth-beveled box (28 tris compact, or 64 tris detailed) with optional top taper."""
        hx, hy, hz = sx * 0.5, sy * 0.5, sz * 0.5
        bx = min(bevel, hx * 0.45)
        by = min(bevel, hy * 0.45)
        bz = min(bevel, hz * 0.45)
        tx, tz = taper_top

        if not detailed:
            # Compact 4-sided beveled box: 4 rings of 4 verts = 16 verts, 28 tris
            def rect4(rx, rz, y):
                return [(rx, y, rz), (rx, y, -rz), (-rx, y, -rz), (-rx, y, rz)]

            loops = [
                [self.add_vert(self._xform_point(p, pos, rot)) for p in pts]
                for pts in (
                    rect4(hx - bx, hz - bz, -hy),
                    rect4(hx, hz, -hy + by),
                    rect4(hx * tx, hz * tz, hy - by),
                    rect4((hx - bx) * tx, (hz - bz) * tz, hy),
                )
            ]
            for li in range(3):
                a, b = loops[li], loops[li + 1]
                for s in range(4):
                    s2 = (s + 1) % 4
                    self.add_quad(a[s], a[s2], b[s2], b[s])
            # Bottom & top quads (2 tris each)
            self.add_tri(loops[0][0], loops[0][2], loops[0][1])
            self.add_tri(loops[0][0], loops[0][3], loops[0][2])
            self.add_tri(loops[3][0], loops[3][1], loops[3][2])
            self.add_tri(loops[3][0], loops[3][2], loops[3][3])
            return

        # Detailed 8-sided chamfered box (64 tris)
        def ring_pts(rx, rz, chamfer_x, chamfer_z, y):
            ix, iz = rx - chamfer_x, rz - chamfer_z
            return [
                (ix, y, rz),
                (rx, y, iz),
                (rx, y, -iz),
                (ix, y, -rz),
                (-ix, y, -rz),
                (-rx, y, -iz),
                (-rx, y, iz),
                (-ix, y, rz),
            ]

        r_bot_in = ring_pts(hx - bx, hz - bz, bx * 0.5, bz * 0.5, -hy)
        r_bot_out = ring_pts(hx, hz, bx, bz, -hy + by)
        r_top_out = ring_pts(hx * tx, hz * tz, bx * tx, bz * tz, hy - by)
        r_top_in = ring_pts((hx - bx) * tx, (hz - bz) * tz, bx * 0.5 * tx, bz * 0.5 * tz, hy)

        loops = []
        for pts in (r_bot_in, r_bot_out, r_top_out, r_top_in):
            loops.append([self.add_vert(self._xform_point(p, pos, rot)) for p in pts])

        for li in range(3):
            a, b = loops[li], loops[li + 1]
            for s in range(8):
                s2 = (s + 1) % 8
                self.add_quad(a[s], a[s2], b[s2], b[s])

        # Cap bottom (CCW from below => clockwise from above)
        cb = self.add_vert(self._xform_point((0, -hy, 0), pos, rot))
        for s in range(8):
            s2 = (s + 1) % 8
            self.add_tri(cb, loops[0][s2], loops[0][s])

        # Cap top (CCW from above)
        ct = self.add_vert(self._xform_point((0, hy, 0), pos, rot))
        for s in range(8):
            s2 = (s + 1) % 8
            self.add_tri(loops[3][s], loops[3][s2], ct)

    def add_torus(self, major_r=0.4, minor_r=0.08, major_segs=14, minor_segs=6, pos=(0, 0, 0), rot=(0, 0, 0), scale=(1, 1, 1)):
        rings = []
        for i in range(major_segs):
            u = 2.0 * math.pi * i / major_segs
            cu, su = math.cos(u), math.sin(u)
            ring = []
            for j in range(minor_segs):
                v = 2.0 * math.pi * j / minor_segs
                cv, sv = math.cos(v), math.sin(v)
                r = major_r + minor_r * cv
                px = r * cu
                py = minor_r * sv
                pz = -r * su
                ring.append(self.add_vert(self._xform_point((px, py, pz), pos, rot, scale)))
            rings.append(ring)

        for i in range(major_segs):
            i2 = (i + 1) % major_segs
            for j in range(minor_segs):
                j2 = (j + 1) % minor_segs
                self.add_quad(rings[i][j], rings[i2][j], rings[i2][j2], rings[i][j2])

    def add_extruded_poly(self, poly2d, depth=0.1, pos=(0, 0, 0), rot=(0, 0, 0), scale=(1, 1, 1), bevel_scale=0.85):
        """Extrudes a CCW 2D polygon [(x, y), ...] along Z with subtle beveled edges."""
        n = len(poly2d)
        cx = sum(p[0] for p in poly2d) / n
        cy = sum(p[1] for p in poly2d) / n
        hz = depth * 0.5
        hz_in = hz * 0.65

        def scaled_loop(sc, z):
            out = []
            for x, y in poly2d:
                px = cx + (x - cx) * sc
                py = cy + (y - cy) * sc
                out.append(self.add_vert(self._xform_point((px, py, z), pos, rot, scale)))
            return out

        back_in = scaled_loop(bevel_scale, -hz)
        back_out = scaled_loop(1.0, -hz_in)
        front_out = scaled_loop(1.0, hz_in)
        front_in = scaled_loop(bevel_scale, hz)

        for a, b in ((back_in, back_out), (back_out, front_out), (front_out, front_in)):
            for i in range(n):
                i2 = (i + 1) % n
                self.add_quad(a[i], a[i2], b[i2], b[i])

        # Front cap (+Z)
        cf = self.add_vert(self._xform_point((cx, cy, hz), pos, rot, scale))
        for i in range(n):
            i2 = (i + 1) % n
            self.add_tri(front_in[i], front_in[i2], cf)

        # Back cap (-Z)
        cb = self.add_vert(self._xform_point((cx, cy, -hz), pos, rot, scale))
        for i in range(n):
            i2 = (i + 1) % n
            self.add_tri(cb, back_in[i2], back_in[i])

    def add_prism_loft(self, rings_pts, pos=(0, 0, 0), rot=(0, 0, 0), close_start=True, close_end=True):
        """Lofts a sequence of N-point rings (ordered along the spine, each CCW around +axis)."""
        loops = []
        for pts in rings_pts:
            loops.append([self.add_vert(self._xform_point(p, pos, rot)) for p in pts])
        n = len(loops[0])
        for li in range(len(loops) - 1):
            a, b = loops[li], loops[li + 1]
            for s in range(n):
                s2 = (s + 1) % n
                self.add_quad(a[s], a[s2], b[s2], b[s])
        if close_start:
            c0 = tuple(sum(p[k] for p in rings_pts[0]) / n for k in range(3))
            ci = self.add_vert(self._xform_point(c0, pos, rot))
            for s in range(n):
                s2 = (s + 1) % n
                self.add_tri(ci, loops[0][s2], loops[0][s])
        if close_end:
            c1 = tuple(sum(p[k] for p in rings_pts[-1]) / n for k in range(3))
            ci = self.add_vert(self._xform_point(c1, pos, rot))
            for s in range(n):
                s2 = (s + 1) % n
                self.add_tri(loops[-1][s], loops[-1][s2], ci)

    def add_wing(self, side=1, span=0.8, chord=0.32, thick=0.05, sweep=-0.25, lift=0.22, pos=(0, 0, 0), rot=(0, 0, 0)):
        """Adds an aerodynamic swept wing blade on +X (side=1) or -X (side=-1)."""
        def airfoil(x_off, y_off, z_off, c, t):
            # 4-point diamond airfoil in YZ plane
            pts = [
                (x_off, y_off, z_off - c * 0.5),
                (x_off, y_off + t * 0.5, z_off),
                (x_off, y_off, z_off + c * 0.5),
                (x_off, y_off - t * 0.5, z_off),
            ]
            if side < 0:
                pts.reverse()
            return pts

        r0 = airfoil(0.0, 0.0, 0.0, chord, thick)
        r1 = airfoil(side * span * 0.45, lift * 0.4, sweep * 0.35, chord * 0.78, thick * 0.75)
        r2 = airfoil(side * span * 0.88, lift * 0.88, sweep * 0.85, chord * 0.35, thick * 0.4)
        r3 = airfoil(side * span, lift, sweep, chord * 0.06, thick * 0.12)
        self.add_prism_loft([r0, r1, r2, r3], pos=pos, rot=rot, close_start=True, close_end=True)

    def compute_normals(self):
        """Computes area-weighted smooth per-vertex normals."""
        acc = [[0.0, 0.0, 0.0] for _ in range(len(self.verts))]
        for i0, i1, i2 in self.tris:
            a, b, c = self.verts[i0], self.verts[i1], self.verts[i2]
            # Cross product magnitude is 2 * triangle area (natural area weighting)
            fn = v_cross(v_sub(b, a), v_sub(c, a))
            for idx in (i0, i1, i2):
                acc[idx][0] += fn[0]
                acc[idx][1] += fn[1]
                acc[idx][2] += fn[2]
        return [v_norm(tuple(n)) for n in acc]

    def write_obj(self, filepath):
        normals = self.compute_normals()
        assert len(self.verts) == len(normals)
        assert len(self.tris) > 0, f"{self.name} has no triangles!"

        # Validate no NaNs and unit normals
        for v in self.verts:
            for c in v:
                assert not math.isnan(c) and not math.isinf(c), f"NaN/Inf vert in {self.name}"
        for n in normals:
            l = v_len(n)
            assert abs(l - 1.0) < 1e-4, f"Non-unit normal {l} in {self.name}"

        lines = [
            f"# The Babel Tower 3D v2 - {self.name}",
            f"# {self.comment}",
            f"# Vertices: {len(self.verts)}, Triangles: {len(self.tris)}",
            f"o {self.name}",
        ]
        for vx, vy, vz in self.verts:
            lines.append(f"v {vx:.5f} {vy:.5f} {vz:.5f}")
        for nx, ny, nz in normals:
            lines.append(f"vn {nx:.5f} {ny:.5f} {nz:.5f}")
        for i0, i1, i2 in self.tris:
            a, b, c = i0 + 1, i1 + 1, i2 + 1
            lines.append(f"f {a}//{a} {b}//{b} {c}//{c}")

        with open(filepath, "w", encoding="utf-8") as f:
            f.write("\n".join(lines) + "\n")

        xs = [v[0] for v in self.verts]
        ys = [v[1] for v in self.verts]
        zs = [v[2] for v in self.verts]
        return (
            len(self.verts),
            len(self.tris),
            (min(xs), max(xs)),
            (min(ys), max(ys)),
            (min(zs), max(zs)),
        )


# ---------------------------------------------------------------------------
# 1. INTERACTABLES (6 models)
# ---------------------------------------------------------------------------

def build_chest_base():
    m = MeshBuilder("chest_base", "Beveled treasure chest lower body, base at Y=0, width 1.0, height 0.55")
    # Main tapered beveled basin
    m.add_beveled_box(0.96, 0.48, 0.66, bevel=0.06, pos=(0, 0.28, 0), taper_top=(1.06, 1.06))
    # Pedestal feet rim
    m.add_beveled_box(0.90, 0.08, 0.60, bevel=0.03, pos=(0, 0.04, 0))
    # Front clasp plate
    m.add_beveled_box(0.18, 0.20, 0.08, bevel=0.025, pos=(0, 0.36, -0.34))
    return m


def build_chest_lid():
    m = MeshBuilder("chest_lid", "Arched beveled treasure chest lid, hinge at (0,0,0), extends forward to -Z")
    # Curved vaulted lid approximated by a 6-segment half-octagonal arch along X
    n_arch = 5
    rings = []
    for x in (-0.50, -0.44, 0.44, 0.50):
        sc = 0.86 if abs(x) > 0.47 else 1.0
        ring = []
        # Bottom rear to front arch in YZ plane (hinge at Z=0, front at Z=-0.68)
        for i in range(n_arch + 1):
            ang = math.pi * i / n_arch  # 0 = back (Z=0), pi = front (Z=-0.68)
            z = -0.34 + 0.34 * math.cos(ang) * sc
            y = 0.28 * math.sin(ang) * sc
            ring.append((x, y, z))
        rings.append(ring)
    # Build arch surface
    loops = [[m.add_vert(p) for p in r] for r in rings]
    for li in range(len(loops) - 1):
        a, b = loops[li], loops[li + 1]
        for s in range(n_arch):
            m.add_quad(a[s], b[s], b[s + 1], a[s + 1])
        # Underside flat close between s=n_arch and s=0
        m.add_quad(a[n_arch], b[n_arch], b[0], a[0])
    # End caps
    c_left = m.add_vert((-0.50, 0.08, -0.34))
    for s in range(n_arch):
        m.add_tri(c_left, loops[0][s + 1], loops[0][s])
    m.add_tri(c_left, loops[0][0], loops[0][n_arch])
    c_right = m.add_vert((0.50, 0.08, -0.34))
    for s in range(n_arch):
        m.add_tri(c_right, loops[-1][s], loops[-1][s + 1])
    m.add_tri(c_right, loops[-1][n_arch], loops[-1][0])
    # Top decorative lock rim
    m.add_beveled_box(0.16, 0.12, 0.08, bevel=0.02, pos=(0, 0.08, -0.68))
    return m


def build_slot_machine():
    m = MeshBuilder("slot_machine", "Stylized arcade/shrine slot machine, base at Y=0, height 1.0, faces -Z")
    # Heavy base plinth
    m.add_beveled_box(0.66, 0.22, 0.52, bevel=0.04, pos=(0, 0.11, 0), taper_top=(0.94, 0.94))
    # Main cabinet torso
    m.add_beveled_box(0.58, 0.56, 0.44, bevel=0.05, pos=(0, 0.48, 0.02), taper_top=(0.92, 0.86))
    # Angled top marquee crown
    m.add_beveled_box(0.54, 0.22, 0.34, bevel=0.05, pos=(0, 0.85, 0.02), taper_top=(0.76, 0.76))
    # Coin tray lip in front
    m.add_beveled_box(0.42, 0.09, 0.16, bevel=0.02, pos=(0, 0.25, -0.25))
    # Side lever arm + orb handle on +X
    m.add_cylinder(0.03, 0.025, 0.34, segs=6, pos=(0.35, 0.56, -0.02), rot=(0.25, 0, -0.18))
    m.add_sphere(0.07, segs=8, rings=4, pos=(0.39, 0.74, 0.03))
    return m


def build_parkour_idol():
    m = MeshBuilder("parkour_idol", "Mystical sculpted shrine idol on pedestal, base at Y=0, height 1.0")
    # Stepped lotus/octagonal pedestal
    m.add_lathe(
        [(0.42, 0.0), (0.38, 0.08), (0.28, 0.14), (0.32, 0.22), (0.20, 0.28)],
        segs=8,
    )
    # Floating crystal/totem figure
    m.add_lathe(
        [
            (0.0, 0.32),
            (0.18, 0.46),
            (0.24, 0.64),
            (0.16, 0.80),
            (0.08, 0.92),
            (0.0, 1.0),
        ],
        segs=6,
    )
    # Halo ring behind idol
    m.add_torus(0.28, 0.035, major_segs=12, minor_segs=5, pos=(0, 0.68, 0.06), rot=(math.pi * 0.5, 0, 0))
    return m


def build_coin():
    m = MeshBuilder("coin", "Beveled octagonal gold coin with raised rim, centered at origin, diameter 1.0")
    # Lathe around Y, then rotate 90 deg around X so flat faces face +/-Z
    profile = [
        (0.0, -0.08),
        (0.32, -0.08),
        (0.38, -0.12),
        (0.46, -0.12),
        (0.50, -0.05),
        (0.50, 0.05),
        (0.46, 0.12),
        (0.38, 0.12),
        (0.32, 0.08),
        (0.0, 0.08),
    ]
    m.add_lathe(profile, segs=12, rot=(math.pi * 0.5, 0, 0), close_bottom=False, close_top=False)
    return m


def build_portal_arch():
    m = MeshBuilder("portal_arch", "Monumental Babel exit portal ring & plinth, base at Y=0, height 1.0")
    # Base dais
    m.add_beveled_box(0.96, 0.12, 0.42, bevel=0.04, pos=(0, 0.06, 0), taper_top=(0.90, 0.85))
    # Outer portal ring
    m.add_torus(0.44, 0.08, major_segs=16, minor_segs=6, pos=(0, 0.54, 0), rot=(math.pi * 0.5, 0, 0))
    # Top keystone spire
    m.add_lathe([(0.10, 0.94), (0.06, 1.02), (0.0, 1.10)], segs=6, close_top=False)
    return m


# ---------------------------------------------------------------------------
# 2. OBSTACLES & ARCHITECTURE (6 models)
# ---------------------------------------------------------------------------

def build_obstacle_pendulum():
    m = MeshBuilder("obstacle_pendulum", "Spiked wrecking orb on tapered rod, pivot at (0,0,0), hangs to Y=-1.0")
    # Pivot collar
    m.add_cylinder(0.08, 0.08, 0.12, segs=8, pos=(0, 0, 0), rot=(math.pi * 0.5, 0, 0))
    # Shaft rod
    m.add_cylinder(0.032, 0.042, 0.72, segs=6, pos=(0, -0.38, 0))
    # Faceted wrecking orb
    m.add_sphere(0.24, segs=10, rings=6, pos=(0, -0.82, 0))
    # 6 radial spikes around orb equator
    for i in range(6):
        ang = 2.0 * math.pi * i / 6
        sx = math.cos(ang) * 0.27
        sz = -math.sin(ang) * 0.27
        m.add_lathe(
            [(0.065, 0.0), (0.0, 0.14)],
            segs=5,
            pos=(sx, -0.82, sz),
            rot=(0, ang, -math.pi * 0.5),
            close_top=False,
        )
    return m


def build_obstacle_blade():
    m = MeshBuilder("obstacle_blade", "Sleek dual spinning turbine blade bar, centered at origin, span 1.0 along X")
    # Central rotor hub
    m.add_lathe([(0.12, -0.14), (0.15, -0.06), (0.15, 0.06), (0.10, 0.16), (0.0, 0.20)], segs=8, close_top=False)
    # Two aerodynamic opposing blades along +X and -X
    m.add_wing(side=1, span=0.50, chord=0.16, thick=0.045, sweep=-0.06, lift=0.0, pos=(0.08, 0, 0))
    m.add_wing(side=-1, span=0.50, chord=0.16, thick=0.045, sweep=0.06, lift=0.0, pos=(-0.08, 0, 0))
    return m


def build_obstacle_bumper():
    m = MeshBuilder("obstacle_bumper", "Faceted energy bumper sphere with glowing equatorial ring, centered at origin")
    m.add_sphere(0.36, segs=10, rings=6, pos=(0, 0, 0))
    m.add_torus(0.46, 0.065, major_segs=14, minor_segs=5, pos=(0, 0, 0))
    return m


def build_obstacle_vent():
    m = MeshBuilder("obstacle_vent", "Tapered thermal geyser nozzle, base at Y=0, height 1.0")
    profile = [
        (0.50, 0.0),
        (0.48, 0.14),
        (0.38, 0.26),
        (0.34, 0.65),
        (0.42, 0.84),
        (0.38, 0.96),
        (0.28, 1.00),
        (0.22, 0.72),
    ]
    m.add_lathe(profile, segs=10, close_bottom=True, close_top=False)
    return m


def build_platform_beveled():
    m = MeshBuilder("platform_beveled", "Unit 1x1x1 chamfered/beveled modern slab centered at origin")
    m.add_beveled_box(1.0, 1.0, 1.0, bevel=0.09, pos=(0, 0, 0), detailed=True)
    return m


def build_pillar_column():
    m = MeshBuilder("pillar_column", "Fluted/beveled architectural column centered at origin, height 1.0, diameter 1.0")
    profile = [
        (0.50, -0.50),
        (0.50, -0.40),
        (0.42, -0.35),
        (0.37, -0.28),
        (0.35, 0.0),
        (0.37, 0.28),
        (0.42, 0.35),
        (0.50, 0.40),
        (0.50, 0.50),
    ]
    m.add_lathe(profile, segs=10)
    return m


# ---------------------------------------------------------------------------
# 3. PLAYER PARTS (3 models)
# ---------------------------------------------------------------------------

def build_player_head():
    m = MeshBuilder("player_head", "Sleek sci-fi parkour visor helmet, centered at origin, faces -Z")
    # Smooth sculpted helmet shell (slightly elongated front-to-back)
    m.add_sphere(0.44, segs=10, rings=6, pos=(0, 0.02, 0.03), scale=(0.92, 1.02, 1.08))
    # Swept wrap-around visor plate on -Z front
    m.add_beveled_box(0.68, 0.30, 0.26, bevel=0.07, pos=(0, 0.03, -0.30), taper_top=(0.90, 0.80))
    # Rear aero fin crest
    m.add_beveled_box(0.14, 0.24, 0.42, bevel=0.04, pos=(0, 0.28, 0.14), rot=(-0.35, 0, 0), taper_top=(0.55, 0.65))
    return m


def build_player_torso():
    m = MeshBuilder("player_torso", "Tapered athletic chest armor with compact thrusters/pack, centered at origin, faces -Z")
    # V-tapered athletic chest (wider shoulders at top, narrow waist at bottom)
    m.add_beveled_box(0.66, 0.92, 0.46, bevel=0.09, pos=(0, 0.0, 0), taper_top=(1.32, 1.10))
    # Compact rear parkour/jetpack unit on +Z
    m.add_beveled_box(0.46, 0.54, 0.26, bevel=0.06, pos=(0, 0.08, 0.28), taper_top=(0.86, 0.82))
    return m


def build_player_limb():
    m = MeshBuilder("player_limb", "Tapered capsule parkour limb, centered at origin, height 1.0")
    profile = [
        (0.0, -0.50),
        (0.14, -0.44),
        (0.17, -0.25),
        (0.21, 0.05),
        (0.24, 0.32),
        (0.18, 0.45),
        (0.0, 0.50),
    ]
    m.add_lathe(profile, segs=8, close_bottom=False, close_top=False)
    return m


# ---------------------------------------------------------------------------
# 4. ALL 6 WEAPONS (grip at origin, points toward -Z, length ~1.0)
# ---------------------------------------------------------------------------

def build_weapon_blade():
    m = MeshBuilder("weapon_blade", "Kinetic Blade: curved plasma katana, grip at origin, blade extends along -Z")
    # Grip
    m.add_cylinder(0.045, 0.05, 0.26, segs=6, pos=(0, -0.02, 0.12), rot=(math.pi * 0.5, 0, 0))
    # Angled handguard
    m.add_beveled_box(0.20, 0.14, 0.08, bevel=0.025, pos=(0, 0.0, -0.02))
    # Swept diamond-cross-section blade along -Z
    blade_rings = [
        [(0, 0.065, -0.06), (0.032, 0.0, -0.06), (0, -0.055, -0.06), (-0.032, 0.0, -0.06)],
        [(0, 0.075, -0.42), (0.028, 0.01, -0.42), (0, -0.045, -0.42), (-0.028, 0.01, -0.42)],
        [(0, 0.085, -0.78), (0.020, 0.03, -0.78), (0, -0.020, -0.78), (-0.020, 0.03, -0.78)],
        [(0, 0.11, -1.04), (0.004, 0.09, -1.04), (0, 0.07, -1.04), (-0.004, 0.09, -1.04)],
    ]
    m.add_prism_loft(blade_rings, close_start=True, close_end=True)
    return m


def build_weapon_hammer():
    m = MeshBuilder("weapon_hammer", "Gravity Hammer: heavy chamfered maul head + energy core, extends along -Z")
    # Haft
    m.add_cylinder(0.045, 0.055, 0.82, segs=8, pos=(0, 0, -0.28), rot=(math.pi * 0.5, 0, 0))
    # Pommel cap
    m.add_sphere(0.07, segs=6, rings=4, pos=(0, 0, 0.15))
    # Heavy beveled hammer head across X at Z=-0.76
    m.add_beveled_box(0.52, 0.30, 0.30, bevel=0.06, pos=(0, 0, -0.76))
    # Energy gravity rings on left/right faces
    m.add_cylinder(0.11, 0.13, 0.58, segs=8, pos=(0, 0, -0.76), rot=(0, 0, math.pi * 0.5))
    return m


def build_weapon_gauntlet():
    m = MeshBuilder("weapon_gauntlet", "Pulse Gauntlet: sculpted armored forearm cuff & knuckle emitter, extends along -Z")
    # Forearm armored sleeve
    m.add_beveled_box(0.26, 0.24, 0.52, bevel=0.06, pos=(0, 0, -0.18), taper_top=(0.95, 0.92))
    # Heavy sculpted fist/knuckle ram at front
    m.add_beveled_box(0.34, 0.30, 0.30, bevel=0.07, pos=(0, 0.01, -0.56))
    # Shockwave emitter ring on front face
    m.add_torus(0.13, 0.032, major_segs=10, minor_segs=5, pos=(0, 0.01, -0.72), rot=(math.pi * 0.5, 0, 0))
    return m


def build_weapon_pistol():
    m = MeshBuilder("weapon_pistol", "Shard Pistol: sleek angled sci-fi sidearm, grip at origin, barrel along -Z")
    # Angled grip
    m.add_beveled_box(0.12, 0.30, 0.16, bevel=0.03, pos=(0, -0.14, 0.04), rot=(0.24, 0, 0))
    # Upper slide/receiver
    m.add_beveled_box(0.14, 0.16, 0.58, bevel=0.035, pos=(0, 0.06, -0.22), taper_top=(0.86, 0.92))
    # Tapered crystalline barrel tip
    m.add_cylinder(0.055, 0.038, 0.24, segs=6, pos=(0, 0.07, -0.60), rot=(math.pi * 0.5, 0, 0))
    return m


def build_weapon_scatter():
    m = MeshBuilder("weapon_scatter", "Scatter Cannon: heavy twin-barrel flared scattergun, extends along -Z")
    # Stock / grip
    m.add_beveled_box(0.15, 0.26, 0.24, bevel=0.04, pos=(0, -0.10, 0.12), rot=(0.25, 0, 0))
    # Chunky receiver body
    m.add_beveled_box(0.24, 0.22, 0.48, bevel=0.05, pos=(0, 0.04, -0.20))
    # Twin side-by-side flared barrels
    m.add_cylinder(0.075, 0.065, 0.48, segs=8, pos=(-0.07, 0.06, -0.62), rot=(math.pi * 0.5, 0, 0))
    m.add_cylinder(0.075, 0.065, 0.48, segs=8, pos=(0.07, 0.06, -0.62), rot=(math.pi * 0.5, 0, 0))
    return m


def build_weapon_rail():
    m = MeshBuilder("weapon_rail", "Rail Carbine: long dual-rail electromagnetic accelerator rifle, extends along -Z")
    # Compact stock + receiver
    m.add_beveled_box(0.14, 0.20, 0.44, bevel=0.035, pos=(0, 0.0, 0.04))
    # Upper & lower accelerator rails extending far forward
    m.add_beveled_box(0.11, 0.065, 0.82, bevel=0.02, pos=(0, 0.085, -0.54))
    m.add_beveled_box(0.11, 0.065, 0.78, bevel=0.02, pos=(0, -0.025, -0.52))
    # Top optic scope
    m.add_cylinder(0.045, 0.045, 0.26, segs=8, pos=(0, 0.16, -0.12), rot=(math.pi * 0.5, 0, 0))
    return m


# ---------------------------------------------------------------------------
# 5. ALL 6 ENEMIES (feet at Y=0, height 1.0, faces -Z)
# ---------------------------------------------------------------------------

def build_enemy_charger():
    m = MeshBuilder("enemy_charger", "Ariete: horned armored bull-bot, feet at Y=0, height 1.0, faces -Z")
    # Hunched wedge armored body
    m.add_beveled_box(0.68, 0.54, 0.84, bevel=0.10, pos=(0, 0.48, 0.04), rot=(0.15, 0, 0), taper_top=(0.88, 0.85))
    # Heavy front bull-head visor
    m.add_beveled_box(0.46, 0.36, 0.36, bevel=0.07, pos=(0, 0.54, -0.42), taper_top=(0.82, 0.78))
    # Curved forward-swept charging horns (left & right)
    for side in (-1, 1):
        horn_rings = [
            [(side * 0.18, 0.62, -0.44), (side * 0.24, 0.66, -0.38), (side * 0.22, 0.54, -0.38), (side * 0.16, 0.56, -0.44)],
            [(side * 0.34, 0.66, -0.58), (side * 0.38, 0.70, -0.54), (side * 0.36, 0.60, -0.54), (side * 0.32, 0.62, -0.58)],
            [(side * 0.28, 0.76, -0.82), (side * 0.30, 0.78, -0.80), (side * 0.29, 0.74, -0.80), (side * 0.27, 0.75, -0.82)],
        ]
        if side < 0:
            horn_rings = [list(reversed(r)) for r in horn_rings]
        m.add_prism_loft(horn_rings)
    # Sturdy hind & front legs
    m.add_capsule(0.11, 0.34, segs=6, cap_rings=1, pos=(-0.24, 0.17, -0.22))
    m.add_capsule(0.11, 0.34, segs=6, cap_rings=1, pos=(0.24, 0.17, -0.22))
    m.add_capsule(0.11, 0.34, segs=6, cap_rings=1, pos=(-0.22, 0.17, 0.24))
    m.add_capsule(0.11, 0.34, segs=6, cap_rings=1, pos=(0.22, 0.17, 0.24))
    return m


def build_enemy_crusher():
    m = MeshBuilder("enemy_crusher", "Frantumatore: heavy wide-shouldered golem, feet at Y=0, height 1.0, faces -Z")
    # Heavy legs
    m.add_beveled_box(0.24, 0.38, 0.28, bevel=0.05, pos=(-0.22, 0.19, 0))
    m.add_beveled_box(0.24, 0.38, 0.28, bevel=0.05, pos=(0.22, 0.19, 0))
    # Massive V-shaped torso
    m.add_beveled_box(0.66, 0.50, 0.50, bevel=0.09, pos=(0, 0.60, 0), taper_top=(1.38, 1.15))
    # Towering shoulder pauldrons
    m.add_sphere(0.24, segs=8, rings=4, pos=(-0.46, 0.74, 0))
    m.add_sphere(0.24, segs=8, rings=4, pos=(0.46, 0.74, 0))
    # Recessed armored helm
    m.add_beveled_box(0.32, 0.24, 0.30, bevel=0.06, pos=(0, 0.90, -0.06), taper_top=(0.75, 0.75))
    return m


def build_enemy_bulwark():
    m = MeshBuilder("enemy_bulwark", "Bastione: tower-shield sentinel, feet at Y=0, height 1.0, faces -Z")
    # Armored sentinel core behind shield
    m.add_lathe([(0.24, 0.0), (0.28, 0.35), (0.32, 0.72), (0.20, 0.88), (0.14, 1.0), (0.0, 1.02)], segs=8, pos=(0, 0, 0.14), close_top=False)
    # Massive curved front tower shield facing -Z
    m.add_beveled_box(0.76, 0.86, 0.14, bevel=0.05, pos=(0, 0.46, -0.26), taper_top=(0.90, 1.0))
    # Shield central boss ridge
    m.add_beveled_box(0.20, 0.62, 0.10, bevel=0.03, pos=(0, 0.48, -0.35))
    return m


def build_enemy_windimp():
    m = MeshBuilder("enemy_windimp", "Folletto del Vento: winged aerodynamic imp, Y in [0,1], faces -Z")
    # Sleek teardrop core body
    m.add_lathe(
        [(0.0, 0.18), (0.14, 0.36), (0.22, 0.55), (0.18, 0.74), (0.10, 0.86), (0.0, 0.92)],
        segs=8,
        rot=(0.35, 0, 0),
        close_bottom=False,
        close_top=False,
    )
    # Swept aerodynamic wings
    m.add_wing(side=1, span=0.68, chord=0.30, thick=0.05, sweep=0.28, lift=0.22, pos=(0.14, 0.56, 0.02))
    m.add_wing(side=-1, span=0.68, chord=0.30, thick=0.05, sweep=0.28, lift=0.22, pos=(-0.14, 0.56, 0.02))
    # Tail stabilizer fin
    m.add_beveled_box(0.06, 0.22, 0.32, bevel=0.02, pos=(0, 0.44, 0.30), rot=(0.4, 0, 0))
    return m


def build_enemy_drone():
    m = MeshBuilder("enemy_drone", "Drone della Torre: sleek multi-rotor turret drone, Y in [0,1], faces -Z")
    # Central lens chassis
    m.add_sphere(0.28, segs=10, rings=5, pos=(0, 0.52, 0), scale=(1.1, 0.85, 1.15))
    # Front targeting eye/barrel
    m.add_cylinder(0.09, 0.06, 0.26, segs=8, pos=(0, 0.48, -0.34), rot=(math.pi * 0.5, 0, 0))
    # 3 radial rotor pods
    for i in range(3):
        ang = math.pi * 0.5 + 2.0 * math.pi * i / 3.0
        px = math.cos(ang) * 0.42
        pz = -math.sin(ang) * 0.42
        m.add_torus(0.14, 0.032, major_segs=8, minor_segs=4, pos=(px, 0.62, pz))
    return m


def build_enemy_wraith():
    m = MeshBuilder("enemy_wraith", "Spettro d'Ossidiana: hooded floating spectral spire, Y in [0,1], faces -Z")
    # Swirling tapered cloak spire
    m.add_lathe(
        [(0.0, 0.02), (0.10, 0.20), (0.24, 0.46), (0.30, 0.68), (0.22, 0.84), (0.10, 0.96), (0.0, 1.0)],
        segs=8,
        close_bottom=False,
        close_top=False,
    )
    # Pointed forward cowl hood
    m.add_beveled_box(0.28, 0.24, 0.26, bevel=0.06, pos=(0, 0.78, -0.14), rot=(0.25, 0, 0), taper_top=(0.65, 0.65))
    # Floating obsidian ring halo
    m.add_torus(0.32, 0.035, major_segs=12, minor_segs=5, pos=(0, 0.66, 0), rot=(0.35, 0, 0.2))
    return m


# ---------------------------------------------------------------------------
# 6. ALL 5 BOSSES (feet at Y=0, height 1.0, faces -Z, ~180-320 tris)
# ---------------------------------------------------------------------------

def build_boss_colossus():
    m = MeshBuilder("boss_colossus", "Colosso di Pietra: monumental stone titan with shoulder pylons, Y in [0,1], faces -Z")
    # Pillar legs
    m.add_beveled_box(0.24, 0.36, 0.28, bevel=0.05, pos=(-0.22, 0.18, 0))
    m.add_beveled_box(0.24, 0.36, 0.28, bevel=0.05, pos=(0.22, 0.18, 0))
    # Monolithic chest
    m.add_beveled_box(0.62, 0.44, 0.44, bevel=0.07, pos=(0, 0.56, 0), taper_top=(1.25, 1.10))
    # Towering twin shoulder monolith pylons
    m.add_beveled_box(0.22, 0.44, 0.26, bevel=0.05, pos=(-0.44, 0.78, 0), taper_top=(0.75, 0.75))
    m.add_beveled_box(0.22, 0.44, 0.26, bevel=0.05, pos=(0.44, 0.78, 0), taper_top=(0.75, 0.75))
    # Massive stone fists
    m.add_beveled_box(0.22, 0.30, 0.24, bevel=0.05, pos=(-0.48, 0.40, -0.14))
    m.add_beveled_box(0.22, 0.30, 0.24, bevel=0.05, pos=(0.48, 0.40, -0.14))
    # Crowned monolith head
    m.add_beveled_box(0.28, 0.24, 0.28, bevel=0.05, pos=(0, 0.88, -0.04), taper_top=(0.82, 0.82))
    return m


def build_boss_seraph():
    m = MeshBuilder("boss_seraph", "Serafino del Vento: radiant 4-winged angelic spire with halo, Y in [0,1], faces -Z")
    # Radiant sculpted torso spire
    m.add_lathe(
        [(0.0, 0.04), (0.14, 0.25), (0.20, 0.52), (0.24, 0.70), (0.14, 0.84), (0.16, 0.94), (0.0, 1.0)],
        segs=10,
        close_bottom=False,
        close_top=False,
    )
    # 4 sweeping angelic wings (upper + lower pairs)
    m.add_wing(side=1, span=0.72, chord=0.28, thick=0.045, sweep=0.22, lift=0.26, pos=(0.14, 0.68, 0.04))
    m.add_wing(side=-1, span=0.72, chord=0.28, thick=0.045, sweep=0.22, lift=0.26, pos=(-0.14, 0.68, 0.04))
    m.add_wing(side=1, span=0.56, chord=0.22, thick=0.04, sweep=0.30, lift=-0.16, pos=(0.12, 0.52, 0.06))
    m.add_wing(side=-1, span=0.56, chord=0.22, thick=0.04, sweep=0.30, lift=-0.16, pos=(-0.12, 0.52, 0.06))
    # Double celestial halo
    m.add_torus(0.24, 0.028, major_segs=14, minor_segs=5, pos=(0, 0.90, 0.10), rot=(math.pi * 0.45, 0, 0))
    return m


def build_boss_forger():
    m = MeshBuilder("boss_forger", "Forgiatore Meccanico: furnace-core industrial titan with gear halo, Y in [0,1], faces -Z")
    # Heavy tripod/armored base
    m.add_lathe([(0.36, 0.0), (0.40, 0.16), (0.28, 0.34), (0.36, 0.64), (0.28, 0.82), (0.16, 0.94), (0.0, 0.98)], segs=10, close_top=False)
    # Anvil pauldrons
    m.add_beveled_box(0.26, 0.24, 0.32, bevel=0.05, pos=(-0.44, 0.66, 0), taper_top=(1.15, 0.9))
    m.add_beveled_box(0.26, 0.24, 0.32, bevel=0.05, pos=(0.44, 0.66, 0), taper_top=(1.15, 0.9))
    # Twin rear furnace smokestacks
    m.add_cylinder(0.065, 0.05, 0.36, segs=6, pos=(-0.18, 0.84, 0.24))
    m.add_cylinder(0.065, 0.05, 0.36, segs=6, pos=(0.18, 0.84, 0.24))
    # Giant industrial cog ring behind shoulders
    m.add_torus(0.42, 0.045, major_segs=14, minor_segs=5, pos=(0, 0.64, 0.26), rot=(math.pi * 0.5, 0, 0))
    return m


def build_boss_leviathan():
    m = MeshBuilder("boss_leviathan", "Leviatano d'Ossidiana: serpentine wyrm with dorsal fins & horned maw, Y in [0,1], faces -Z")
    # S-curved serpentine dragon body loft (6 octagonal rings)
    spine = [
        (0.0, 0.06, 0.38, 0.06),
        (0.0, 0.20, 0.26, 0.16),
        (0.0, 0.40, 0.18, 0.24),
        (0.0, 0.62, 0.02, 0.26),
        (0.0, 0.80, -0.14, 0.22),
        (0.0, 0.84, -0.38, 0.14),
        (0.0, 0.80, -0.52, 0.04),
    ]
    rings = []
    for cx, cy, cz, r in spine:
        ring = []
        for s in range(8):
            # Spine progresses toward -Z, so wind CCW around -Z for outward normals.
            ang = -2.0 * math.pi * s / 8.0
            ring.append((cx + math.cos(ang) * r, cy + math.sin(ang) * r * 0.9, cz))
        rings.append(ring)
    m.add_prism_loft(rings)
    # Swept obsidian crest horns
    m.add_wing(side=1, span=0.44, chord=0.18, thick=0.05, sweep=0.35, lift=0.22, pos=(0.14, 0.84, -0.18))
    m.add_wing(side=-1, span=0.44, chord=0.18, thick=0.05, sweep=0.35, lift=0.22, pos=(-0.14, 0.84, -0.18))
    # Side serpentine fins
    m.add_wing(side=1, span=0.52, chord=0.22, thick=0.04, sweep=0.26, lift=0.08, pos=(0.20, 0.56, 0.06))
    m.add_wing(side=-1, span=0.52, chord=0.22, thick=0.04, sweep=0.26, lift=0.08, pos=(-0.20, 0.56, 0.06))
    return m


def build_boss_architect():
    m = MeshBuilder("boss_architect", "Architetto di Babele: geometric celestial sovereign with astrolabe rings & crown, Y in [0,1], faces -Z")
    # Floating inverted geometric pyramid core
    m.add_lathe(
        [(0.0, 0.08), (0.14, 0.34), (0.30, 0.66), (0.20, 0.78), (0.0, 0.84)],
        segs=6,
        close_bottom=False,
        close_top=False,
    )
    # Central glowing sovereign head/crown crystal
    m.add_lathe([(0.0, 0.82), (0.14, 0.92), (0.0, 1.04)], segs=6, close_bottom=False, close_top=False)
    # Two intersecting concentric astrolabe rings
    m.add_torus(0.46, 0.036, major_segs=14, minor_segs=5, pos=(0, 0.58, 0), rot=(0.55, 0.25, 0))
    m.add_torus(0.38, 0.032, major_segs=14, minor_segs=5, pos=(0, 0.58, 0), rot=(-0.60, 0.0, 0.55))
    # Floating crown obelisk satellites (left & right)
    m.add_lathe([(0.0, 0.62), (0.07, 0.76), (0.0, 0.94)], segs=5, pos=(-0.38, 0, 0), close_bottom=False, close_top=False)
    m.add_lathe([(0.0, 0.62), (0.07, 0.76), (0.0, 0.94)], segs=5, pos=(0.38, 0, 0), close_bottom=False, close_top=False)
    return m


BUILDERS = {
    # Interactables
    "chest_base": build_chest_base,
    "chest_lid": build_chest_lid,
    "slot_machine": build_slot_machine,
    "parkour_idol": build_parkour_idol,
    "coin": build_coin,
    "portal_arch": build_portal_arch,
    # Obstacles & Architecture
    "obstacle_pendulum": build_obstacle_pendulum,
    "obstacle_blade": build_obstacle_blade,
    "obstacle_bumper": build_obstacle_bumper,
    "obstacle_vent": build_obstacle_vent,
    "platform_beveled": build_platform_beveled,
    "pillar_column": build_pillar_column,
    # Player
    "player_head": build_player_head,
    "player_torso": build_player_torso,
    "player_limb": build_player_limb,
    # Weapons
    "weapon_blade": build_weapon_blade,
    "weapon_hammer": build_weapon_hammer,
    "weapon_gauntlet": build_weapon_gauntlet,
    "weapon_pistol": build_weapon_pistol,
    "weapon_scatter": build_weapon_scatter,
    "weapon_rail": build_weapon_rail,
    # Enemies
    "enemy_charger": build_enemy_charger,
    "enemy_crusher": build_enemy_crusher,
    "enemy_bulwark": build_enemy_bulwark,
    "enemy_windimp": build_enemy_windimp,
    "enemy_drone": build_enemy_drone,
    "enemy_wraith": build_enemy_wraith,
    # Bosses
    "boss_colossus": build_boss_colossus,
    "boss_seraph": build_boss_seraph,
    "boss_forger": build_boss_forger,
    "boss_leviathan": build_boss_leviathan,
    "boss_architect": build_boss_architect,
}


def main():
    os.makedirs(OUT_DIR, exist_ok=True)
    total_tris = 0
    for name, fn in BUILDERS.items():
        mesh = fn()
        path = os.path.join(OUT_DIR, f"{name}.obj")
        nv, nt, bx, by, bz = mesh.write_obj(path)
        total_tris += nt
        print(
            f"  {name:20s}  verts={nv:4d}  tris={nt:4d}  "
            f"X[{bx[0]:+.2f},{bx[1]:+.2f}] Y[{by[0]:+.2f},{by[1]:+.2f}] Z[{bz[0]:+.2f},{bz[1]:+.2f}]"
        )
    print(f"Generated {len(BUILDERS)} .obj models ({total_tris} total triangles) in {OUT_DIR}")


if __name__ == "__main__":
    main()
