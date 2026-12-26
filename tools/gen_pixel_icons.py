#!/usr/bin/env python3
"""32x32 Pixel Art Icon Generator for The Babel Tower 3D v2.

Generates 34 distinct, recognizable 32x32 RGBA pixel-art PNG icons in assets/icons/:
- All 28 collectible model.ItemIDs (<item_id>.png)
- All 6 model.WeaponIDs (weapon_<weapon_id>.png)

Each icon features crisp 1px dark pixel outlines, 3-tone shading, and specular
highlights inspired by The Binding of Isaac / Risk of Rain.
"""

import math
import os
from PIL import Image

OUT_DIR = os.path.join(
    os.path.dirname(os.path.dirname(os.path.abspath(__file__))),
    "assets",
    "icons",
)

OUTLINE = (18, 16, 26, 255)
TRANSPARENT = (0, 0, 0, 0)


def shade_color(rgb, factor):
    r = max(0, min(255, int(rgb[0] * factor)))
    g = max(0, min(255, int(rgb[1] * factor)))
    b = max(0, min(255, int(rgb[2] * factor)))
    return (r, g, b, 255)


def mix(c1, c2, t):
    return (
        int(c1[0] + (c2[0] - c1[0]) * t),
        int(c1[1] + (c2[1] - c1[1]) * t),
        int(c1[2] + (c2[2] - c1[2]) * t),
        255,
    )


class PixelCanvas:
    """32x32 pixel-art canvas with 3-tone shading and automatic dark outline."""

    def __init__(self, size=32):
        self.size = size
        self.grid = [[TRANSPARENT for _ in range(size)] for _ in range(size)]

    def px(self, x, y, col):
        xi, yi = int(round(x)), int(round(y))
        if 0 <= xi < self.size and 0 <= yi < self.size:
            if len(col) == 3:
                col = (col[0], col[1], col[2], 255)
            self.grid[yi][xi] = col

    def get(self, x, y):
        if 0 <= x < self.size and 0 <= y < self.size:
            return self.grid[y][x]
        return TRANSPARENT

    def rect(self, x0, y0, x1, y1, col, shaded=True):
        xa, xb = min(int(x0), int(x1)), max(int(x0), int(x1))
        ya, yb = min(int(y0), int(y1)), max(int(y0), int(y1))
        hi = shade_color(col, 1.24)
        lo = shade_color(col, 0.72)
        for y in range(ya, yb + 1):
            for x in range(xa, xb + 1):
                c = col
                if shaded:
                    if y == ya or x == xa:
                        c = hi
                    elif y == yb or x == xb:
                        c = lo
                self.px(x, y, c)

    def circle(self, cx, cy, r, col, shaded=True):
        hi = shade_color(col, 1.28)
        lo = shade_color(col, 0.70)
        for y in range(int(cy - r - 1), int(cy + r + 2)):
            for x in range(int(cx - r - 1), int(cx + r + 2)):
                dx, dy = x - cx, y - cy
                if dx * dx + dy * dy <= r * r:
                    c = col
                    if shaded and r >= 2:
                        d = (dx + dy) / max(1.0, r * 1.4)
                        if d < -0.35:
                            c = hi
                        elif d > 0.35:
                            c = lo
                    self.px(x, y, c)

    def ellipse(self, cx, cy, rx, ry, col, shaded=True):
        hi = shade_color(col, 1.26)
        lo = shade_color(col, 0.70)
        for y in range(int(cy - ry - 1), int(cy + ry + 2)):
            for x in range(int(cx - rx - 1), int(cx + rx + 2)):
                nx = (x - cx) / max(0.5, rx)
                ny = (y - cy) / max(0.5, ry)
                if nx * nx + ny * ny <= 1.0:
                    c = col
                    if shaded:
                        d = nx + ny
                        if d < -0.45:
                            c = hi
                        elif d > 0.45:
                            c = lo
                    self.px(x, y, c)

    def line(self, x0, y0, x1, y1, col, thickness=1):
        steps = max(1, int(max(abs(x1 - x0), abs(y1 - y0)) * 2))
        for i in range(steps + 1):
            t = i / steps
            x = x0 + (x1 - x0) * t
            y = y0 + (y1 - y0) * t
            if thickness <= 1:
                self.px(x, y, col)
            else:
                r = thickness * 0.5
                self.circle(x, y, r, col, shaded=False)

    def poly(self, pts, col, shaded=True):
        xs = [p[0] for p in pts]
        ys = [p[1] for p in pts]
        minx, maxx = max(0, int(min(xs)) - 1), min(self.size - 1, int(max(xs)) + 1)
        miny, maxy = max(0, int(min(ys)) - 1), min(self.size - 1, int(max(ys)) + 1)
        cx = sum(xs) / len(xs)
        cy = sum(ys) / len(ys)
        span = max(2.0, max(maxx - minx, maxy - miny) * 0.5)
        hi = shade_color(col, 1.24)
        lo = shade_color(col, 0.72)
        n = len(pts)
        for y in range(miny, maxy + 1):
            for x in range(minx, maxx + 1):
                inside = False
                j = n - 1
                for i in range(n):
                    xi, yi = pts[i]
                    xj, yj = pts[j]
                    if ((yi > y) != (yj > y)) and (x < (xj - xi) * (y - yi) / (yj - yi + 1e-9) + xi):
                        inside = not inside
                    j = i
                if inside:
                    c = col
                    if shaded:
                        d = ((x - cx) + (y - cy)) / span
                        if d < -0.35:
                            c = hi
                        elif d > 0.35:
                            c = lo
                    self.px(x, y, c)

    def sparkle(self, cx, cy, col=(255, 252, 220)):
        self.px(cx, cy, (255, 255, 255))
        for dx, dy in ((1, 0), (-1, 0), (0, 1), (0, -1)):
            self.px(cx + dx, cy + dy, col)

    def add_outline(self, outline_col=OUTLINE):
        to_outline = []
        for y in range(self.size):
            for x in range(self.size):
                if self.grid[y][x][3] == 0:
                    for dx, dy in ((1, 0), (-1, 0), (0, 1), (0, -1)):
                        nx, ny = x + dx, y + dy
                        if 0 <= nx < self.size and 0 <= ny < self.size and self.grid[ny][nx][3] > 0:
                            to_outline.append((x, y))
                            break
        for x, y in to_outline:
            self.grid[y][x] = outline_col

    def save(self, path):
        img = Image.new("RGBA", (self.size, self.size))
        pix = img.load()
        for y in range(self.size):
            for x in range(self.size):
                pix[x, y] = self.grid[y][x]
        img.save(path, "PNG")


# ---------------------------------------------------------------------------
# 28 COLLECTIBLE ITEMS
# ---------------------------------------------------------------------------

def icon_feather_dust(c):
    # Diagonal soft white-gold feather + floating sparkle dust
    c.poly([(8, 23), (12, 14), (20, 7), (26, 6), (25, 13), (18, 21), (11, 24)], (236, 238, 245))
    c.poly([(13, 18), (19, 11), (25, 8), (22, 15), (16, 21)], (255, 255, 255), shaded=False)
    c.line(6, 26, 23, 9, (212, 178, 92), 1)
    c.line(14, 15, 16, 11, (190, 198, 215), 1)
    c.line(18, 17, 22, 15, (190, 198, 215), 1)
    c.add_outline()
    c.sparkle(8, 10, (255, 235, 140))
    c.sparkle(24, 22, (215, 235, 255))
    c.px(11, 7, (255, 245, 190))


def icon_swift_sandals(c):
    # Winged tan/gold leather sandal
    c.poly([(6, 22), (24, 22), (26, 25), (6, 25)], (152, 98, 52))  # sole
    c.poly([(8, 15), (15, 15), (19, 21), (8, 21)], (196, 134, 72))  # strap body
    c.line(15, 19, 23, 21, (226, 172, 96), 2)  # front strap
    # Ankle wing
    c.poly([(7, 15), (4, 8), (11, 10), (15, 7), (14, 14)], (240, 246, 255))
    c.line(6, 11, 12, 12, (195, 215, 240), 1)
    c.add_outline()
    c.line(3, 19, 5, 19, (220, 238, 255), 1)


def icon_chalk_grip(c):
    # Blue-cloth chalk pouch with white chalk puff
    c.ellipse(16, 20, 8, 7, (82, 128, 186))
    c.rect(12, 12, 20, 15, (215, 172, 74))  # drawstring collar
    c.poly([(11, 11), (13, 8), (19, 8), (21, 11)], (96, 144, 202))
    # Chalk dust cloud erupting from top
    c.circle(13, 9, 3.2, (242, 245, 250))
    c.circle(18, 8, 3.5, (250, 252, 255))
    c.circle(16, 11, 2.5, (232, 238, 246))
    c.add_outline()
    c.px(10, 6, (255, 255, 255))
    c.px(22, 6, (255, 255, 255))


def icon_iron_sole(c):
    # Heavy riveted steel boot sole plate
    c.ellipse(16, 11, 6.5, 6, (148, 158, 172))
    c.ellipse(16, 21, 5.2, 5.5, (132, 142, 158))
    c.rect(11, 13, 21, 19, (140, 150, 166))
    # Rivets
    for rx, ry in ((13, 9), (19, 9), (12, 15), (20, 15), (14, 23), (18, 23)):
        c.px(rx, ry, (235, 242, 252))
    c.line(13, 18, 19, 18, (88, 96, 112), 1)
    c.add_outline()


def icon_spring_coil(c):
    # Metallic helical coil spring with brass caps
    c.rect(9, 6, 23, 9, (214, 162, 62))
    c.rect(9, 23, 23, 26, (214, 162, 62))
    for y in (11, 15, 19):
        c.line(10, y, 22, y + 2, (165, 178, 196), 2)
        c.line(10, y, 21, y + 1, (225, 234, 245), 1)
    c.add_outline()


def icon_whetstone(c):
    # Angled dark slate sharpening stone + silver glint sparks
    c.poly([(5, 19), (18, 9), (27, 14), (14, 24)], (118, 128, 142))
    c.poly([(5, 19), (14, 24), (14, 27), (5, 22)], (78, 86, 98), shaded=False)
    c.poly([(14, 24), (27, 14), (27, 17), (14, 27)], (94, 104, 118), shaded=False)
    c.line(10, 18, 21, 12, (195, 206, 222), 1)
    c.add_outline()
    c.sparkle(21, 8, (255, 242, 160))
    c.sparkle(11, 11, (210, 235, 255))


def icon_wind_boots(c):
    # Emerald-teal aerodynamic winged boot
    c.poly([(9, 8), (17, 8), (17, 18), (25, 19), (26, 24), (8, 24)], (54, 194, 134))
    c.rect(8, 23, 26, 25, (38, 108, 84))  # sole
    c.rect(9, 8, 17, 10, (140, 245, 200))  # cuff
    # Swept cyan wing
    c.poly([(10, 14), (4, 8), (11, 10), (14, 13)], (190, 252, 235))
    c.add_outline()
    c.line(3, 18, 6, 18, (150, 245, 210), 1)
    c.line(4, 21, 6, 21, (150, 245, 210), 1)


def icon_gecko_gloves(c):
    # Vibrant green climbing glove with amber sticky pads
    c.rect(10, 15, 22, 24, (64, 196, 94))
    c.rect(10, 23, 22, 26, (44, 128, 68))  # wrist cuff
    # 4 fingers + thumb
    for fx, fy in ((10, 9), (14, 7), (18, 8), (22, 10)):
        c.line(fx, 15, fx, fy, (74, 212, 104), 2)
        c.circle(fx, fy, 1.5, (255, 194, 58), shaded=False)  # sticky pad
    c.line(10, 19, 6, 16, (74, 212, 104), 2)
    c.circle(6, 15, 1.5, (255, 194, 58), shaded=False)
    c.add_outline()


def icon_wall_claws(c):
    # 3 curved steel climbing claws mounted on an emerald/leather bracer
    c.rect(9, 17, 23, 25, (64, 156, 108))
    c.rect(10, 19, 22, 21, (198, 152, 68))  # brass band
    for cx in (11, 16, 21):
        c.poly([(cx - 1, 17), (cx + 1, 17), (cx + 2, 10), (cx - 1, 6), (cx - 2, 11)], (215, 226, 238))
        c.px(cx, 8, (255, 255, 255))
    c.add_outline()


def icon_heavy_cloak(c):
    # Draped heavy slate-emerald armored cloak with gold clasp
    c.poly([(11, 8), (21, 8), (26, 25), (19, 27), (16, 24), (13, 27), (6, 25)], (78, 118, 104))
    c.poly([(13, 9), (19, 9), (21, 22), (11, 22)], (56, 86, 78), shaded=False)
    c.rect(12, 7, 20, 10, (112, 164, 142))  # collar
    c.circle(16, 10, 2.0, (242, 196, 68))  # gold brooch
    c.add_outline()


def icon_kinetic_spring(c):
    # Glowing emerald-cyan hydraulic shock coil
    c.rect(10, 5, 22, 8, (84, 218, 152))
    c.rect(10, 24, 22, 27, (84, 218, 152))
    c.rect(14, 8, 18, 24, (130, 146, 168))  # central piston
    for y in (10, 14, 18, 21):
        c.line(9, y, 23, y + 2, (118, 248, 220), 2)
    c.add_outline()
    c.sparkle(25, 10, (140, 255, 225))


def icon_cooldown_rune(c):
    # Carved rune stone tablet with glowing emerald hourglass glyph
    c.poly([(9, 7), (16, 4), (23, 7), (25, 24), (16, 28), (7, 24)], (86, 102, 118))
    # Glowing rune glyph inside
    c.line(12, 10, 20, 10, (92, 248, 178), 1)
    c.line(12, 22, 20, 22, (92, 248, 178), 1)
    c.line(12, 10, 20, 22, (92, 248, 178), 1)
    c.line(20, 10, 12, 22, (92, 248, 178), 1)
    c.circle(16, 16, 1.5, (235, 255, 245), shaded=False)
    c.add_outline()


def icon_lucky_dice(c):
    # Pair of ivory & emerald-trimmed lucky dice
    # Back die
    c.rect(14, 6, 25, 17, (236, 242, 230))
    for px, py in ((17, 9), (22, 9), (19, 12), (17, 14), (22, 14)):
        c.px(px, py, (46, 178, 96))
    # Front die
    c.rect(6, 14, 18, 26, (250, 252, 246))
    for px, py in ((9, 17), (15, 17), (12, 20), (9, 23), (15, 23)):
        c.px(px, py, (226, 62, 68))
    c.add_outline()
    c.sparkle(8, 8, (130, 255, 165))


def icon_double_jump(c):
    # Dual glowing sky-blue upward chevrons over cloud puff
    c.poly([(7, 14), (16, 5), (25, 14), (22, 16), (16, 10), (10, 16)], (86, 188, 255))
    c.poly([(8, 22), (16, 14), (24, 22), (21, 24), (16, 19), (11, 24)], (146, 222, 255))
    c.circle(12, 26, 2.5, (232, 246, 255))
    c.circle(16, 26, 3.0, (245, 252, 255))
    c.circle(20, 26, 2.5, (232, 246, 255))
    c.add_outline()


def icon_air_dash(c):
    # High-speed azure comet arrow slicing through a wind ring
    c.ellipse(11, 16, 4, 8, (160, 224, 255))
    c.ellipse(11, 16, 2, 5, TRANSPARENT, shaded=False)
    c.poly([(5, 14), (18, 12), (18, 8), (27, 16), (18, 24), (18, 20), (5, 18)], (68, 172, 255))
    c.line(8, 16, 23, 16, (220, 245, 255), 1)
    c.add_outline()


def icon_anchor_belt(c):
    # Heavy brown leather belt with forged blue-steel anchor buckle
    c.rect(4, 13, 28, 19, (132, 82, 46))
    c.rect(10, 11, 22, 21, (82, 134, 198))  # buckle plate
    # Anchor icon on buckle
    c.line(16, 13, 16, 19, (225, 238, 255), 1)
    c.line(13, 15, 19, 15, (225, 238, 255), 1)
    c.line(13, 18, 16, 20, (225, 238, 255), 1)
    c.line(19, 18, 16, 20, (225, 238, 255), 1)
    c.add_outline()


def icon_lava_ward(c):
    # Frost-cyan protective crystal medallion warding off orange lava waves
    c.circle(16, 16, 10, (74, 154, 236))
    c.circle(16, 16, 7.5, (42, 72, 124), shaded=False)
    # Ice crystal star inside
    c.poly([(16, 9), (19, 16), (16, 23), (13, 16)], (168, 244, 255))
    c.poly([(10, 16), (16, 13), (22, 16), (16, 19)], (132, 226, 255))
    c.circle(16, 16, 1.5, (255, 255, 255), shaded=False)
    # Chain bail on top
    c.rect(14, 4, 18, 7, (220, 184, 88))
    c.add_outline()


def icon_magnet_charm(c):
    # Classic crimson & steel horseshoe magnet with golden pull sparks
    c.ellipse(16, 18, 9, 9, (224, 62, 68))
    c.ellipse(16, 17, 4.5, 5, TRANSPARENT, shaded=False)
    c.rect(7, 9, 25, 17, TRANSPARENT, shaded=False)
    # Left & right arms
    c.rect(7, 10, 12, 19, (224, 62, 68))
    c.rect(20, 10, 25, 19, (224, 62, 68))
    # Silver pole tips
    c.rect(7, 7, 12, 11, (216, 228, 242))
    c.rect(20, 7, 25, 11, (216, 228, 242))
    c.add_outline()
    c.sparkle(16, 7, (255, 224, 92))


def icon_aegis_shield(c):
    # Ornate super-rare violet & gold kite shield
    c.poly([(7, 6), (25, 6), (25, 17), (16, 27), (7, 17)], (176, 84, 238))
    c.poly([(10, 9), (22, 9), (22, 16), (16, 23), (10, 16)], (122, 48, 184))
    # Gold cross emblem
    c.rect(15, 9, 17, 22, (250, 206, 76), shaded=False)
    c.rect(10, 13, 22, 15, (250, 206, 76), shaded=False)
    c.circle(16, 14, 2.0, (255, 248, 200), shaded=False)
    c.add_outline()


def icon_shockwave_stomp(c):
    # Heavy armored boot slamming down + purple-gold shockwave rings
    c.ellipse(16, 24, 11, 3.5, (210, 108, 255))
    c.ellipse(16, 24, 7, 2, (255, 214, 96), shaded=False)
    # Stomping greave
    c.poly([(11, 5), (19, 5), (19, 16), (24, 18), (24, 22), (10, 22)], (146, 86, 212))
    c.rect(11, 5, 19, 8, (245, 198, 72))
    c.add_outline()


def icon_time_dilator(c):
    # Ornate violet-gold hourglass with glowing sand
    c.rect(8, 5, 24, 8, (236, 186, 68))
    c.rect(8, 24, 24, 27, (236, 186, 68))
    # Glass bulbs
    c.poly([(10, 8), (22, 8), (17, 16), (15, 16)], (166, 212, 250))
    c.poly([(15, 16), (17, 16), (22, 24), (10, 24)], (166, 212, 250))
    # Glowing violet sand
    c.poly([(12, 11), (20, 11), (16, 16)], (202, 92, 255), shaded=False)
    c.poly([(16, 19), (21, 24), (11, 24)], (202, 92, 255), shaded=False)
    c.line(16, 16, 16, 20, (240, 186, 255), 1)
    c.add_outline()


def icon_phoenix_ember(c):
    # Blazing phoenix flame feather / ember heart
    c.poly([(16, 4), (22, 11), (24, 19), (16, 27), (8, 19), (10, 11)], (242, 86, 36))
    c.poly([(16, 8), (20, 14), (21, 20), (16, 25), (11, 20), (12, 14)], (255, 168, 42))
    c.poly([(16, 13), (19, 18), (16, 23), (13, 18)], (255, 244, 172), shaded=False)
    c.add_outline()
    c.sparkle(8, 8, (255, 196, 82))
    c.sparkle(24, 9, (255, 152, 68))


def icon_sky_strider(c):
    # Celestial winged boot with starlight violet-gold aura
    c.poly([(11, 9), (19, 9), (19, 18), (26, 20), (26, 25), (10, 25)], (178, 94, 246))
    c.rect(10, 24, 26, 26, (245, 202, 72))
    # Sweeping golden-white celestial wing
    c.poly([(11, 15), (4, 7), (10, 9), (14, 6), (15, 14)], (255, 238, 156))
    c.add_outline()
    c.sparkle(24, 10, (255, 244, 178))


def icon_grappling_hook(c):
    # Ultra-rare golden-steel 3-pronged mechanical grapple hook + cable
    c.line(7, 25, 18, 14, (226, 182, 72), 2)  # shaft
    c.circle(7, 25, 2.5, (245, 202, 76))  # cable loop
    # 3 curved sharp prongs
    c.poly([(16, 14), (11, 6), (16, 8), (19, 12)], (218, 228, 242))
    c.poly([(18, 14), (25, 7), (24, 12), (20, 16)], (245, 206, 84))
    c.poly([(18, 16), (26, 21), (22, 22), (16, 18)], (218, 228, 242))
    c.circle(18, 14, 2.5, (255, 214, 74))
    c.add_outline()


def icon_parachute(c):
    # Striped domed canopy parachute + suspension lines + gold harness
    c.ellipse(16, 14, 11, 8, (255, 198, 52))
    c.rect(4, 14, 28, 24, TRANSPARENT, shaded=False)  # cut bottom half of dome
    # Crimson canopy panels
    c.poly([(11, 7), (15, 6), (14, 14), (9, 14)], (232, 68, 62))
    c.poly([(17, 6), (21, 7), (23, 14), (18, 14)], (232, 68, 62))
    # Suspension lines converging to harness
    c.line(7, 14, 15, 23, (235, 232, 220), 1)
    c.line(13, 14, 16, 23, (235, 232, 220), 1)
    c.line(19, 14, 16, 23, (235, 232, 220), 1)
    c.line(25, 14, 17, 23, (235, 232, 220), 1)
    c.rect(13, 23, 19, 27, (112, 124, 142))  # harness pack
    c.add_outline()


def icon_jetpack(c):
    # Twin-thruster golden-red rocket jetpack with roaring cyan-orange flames
    c.rect(12, 10, 20, 19, (110, 118, 134))  # center bridge
    # Twin rocket tanks
    c.rect(7, 7, 13, 20, (242, 188, 52))
    c.rect(19, 7, 25, 20, (242, 188, 52))
    c.rect(8, 11, 12, 14, (226, 68, 52), shaded=False)  # red stripe
    c.rect(20, 11, 24, 14, (226, 68, 52), shaded=False)
    # Thruster flames
    c.poly([(7, 21), (13, 21), (10, 28)], (255, 128, 36))
    c.poly([(19, 21), (25, 21), (22, 28)], (255, 128, 36))
    c.poly([(9, 21), (11, 21), (10, 26)], (150, 244, 255), shaded=False)
    c.poly([(21, 21), (23, 21), (22, 26)], (150, 244, 255), shaded=False)
    c.add_outline()


def icon_blink_orb(c):
    # Golden-rimmed crystalline teleport orb with glowing magenta-cyan rift
    c.circle(16, 16, 10, (248, 196, 56))  # golden outer bezel
    c.circle(16, 16, 7.8, (64, 34, 118), shaded=False)
    c.circle(16, 16, 5.5, (196, 86, 255))
    c.circle(15, 15, 3.0, (124, 244, 255), shaded=False)
    c.px(14, 13, (255, 255, 255))
    c.add_outline()
    c.sparkle(6, 7, (140, 245, 255))
    c.sparkle(25, 24, (255, 224, 112))


def icon_chrono_crown(c):
    # Majestic golden spiked crown with cyan & ruby clockwork gems
    c.poly([(5, 23), (5, 11), (11, 16), (16, 7), (21, 16), (27, 11), (27, 23)], (252, 202, 54))
    c.rect(5, 21, 27, 24, (214, 148, 34))
    # Gems
    c.circle(16, 18, 2.2, (86, 236, 255), shaded=False)
    c.px(16, 17, (255, 255, 255))
    c.circle(9, 19, 1.4, (242, 68, 92), shaded=False)
    c.circle(23, 19, 1.4, (242, 68, 92), shaded=False)
    c.circle(16, 7, 1.5, (255, 246, 180), shaded=False)
    c.add_outline()
    c.sparkle(16, 3, (255, 248, 180))


# ---------------------------------------------------------------------------
# 6 WEAPONS
# ---------------------------------------------------------------------------

def icon_weapon_kinetic_blade(c):
    # Diagonal sleek glowing cyan plasma katana
    c.poly([(11, 19), (24, 5), (27, 6), (14, 22)], (96, 226, 255))
    c.line(12, 20, 25, 6, (230, 252, 255), 1)
    # Guard
    c.line(9, 17, 15, 23, (242, 194, 68), 2)
    # Hilt
    c.line(6, 26, 11, 21, (64, 72, 92), 2)
    c.circle(5, 27, 1.5, (242, 194, 68))
    c.add_outline()
    c.sparkle(24, 8, (180, 248, 255))


def icon_weapon_gravity_hammer(c):
    # Heavy diagonal steel & violet-core warhammer
    c.line(6, 26, 19, 13, (124, 132, 152), 2)
    # Massive beveled hammer head
    c.poly([(12, 8), (19, 4), (27, 12), (22, 19), (14, 14)], (152, 162, 184))
    # Glowing gravity core
    c.circle(19, 12, 3.0, (192, 96, 255), shaded=False)
    c.px(18, 11, (245, 220, 255))
    c.add_outline()


def icon_weapon_pulse_gauntlets(c):
    # Sculpted armored energy fist gauntlet with orange-gold shock arcs
    c.poly([(8, 13), (22, 10), (25, 19), (19, 25), (9, 23)], (236, 142, 54))
    c.rect(8, 21, 18, 25, (92, 102, 122))  # wrist cuff
    # Glowing pulse knuckle vents
    c.line(11, 13, 21, 11, (112, 244, 255), 2)
    c.line(12, 16, 21, 15, (255, 226, 124), 1)
    c.add_outline()
    c.sparkle(25, 11, (140, 248, 255))


def icon_weapon_shard_pistol(c):
    # Sleek sci-fi sidearm facing right
    c.poly([(6, 11), (24, 11), (26, 15), (14, 17), (12, 25), (7, 24), (8, 16)], (178, 188, 206))
    c.rect(7, 11, 23, 13, (238, 178, 62))  # amber top rail
    c.rect(24, 12, 27, 14, (112, 236, 255), shaded=False)  # shard muzzle
    c.add_outline()


def icon_weapon_scatter_cannon(c):
    # Heavy twin-barrel crimson & brass scattergun
    c.poly([(4, 18), (11, 15), (13, 22), (5, 24)], (138, 86, 48))  # stock
    c.rect(10, 12, 21, 19, (218, 68, 56))  # receiver
    c.rect(19, 10, 27, 14, (186, 196, 212))  # upper barrel
    c.rect(19, 15, 27, 18, (152, 162, 178))  # lower barrel
    c.rect(25, 9, 27, 19, (238, 188, 64))  # flared muzzle collar
    c.add_outline()


def icon_weapon_rail_carbine(c):
    # Long diagonal cyan-blue electromagnetic rail carbine
    c.line(5, 23, 26, 8, (132, 148, 176), 3)  # upper rail
    c.line(8, 25, 27, 11, (98, 112, 140), 2)  # lower rail
    c.line(11, 21, 25, 10, (96, 236, 255), 1)  # glowing plasma channel
    c.rect(10, 13, 15, 16, (68, 152, 232))  # optic scope
    c.add_outline()
    c.sparkle(27, 8, (150, 248, 255))


ICONS = {
    # 28 Items
    "feather_dust": icon_feather_dust,
    "swift_sandals": icon_swift_sandals,
    "chalk_grip": icon_chalk_grip,
    "iron_sole": icon_iron_sole,
    "spring_coil": icon_spring_coil,
    "whetstone": icon_whetstone,
    "wind_boots": icon_wind_boots,
    "gecko_gloves": icon_gecko_gloves,
    "wall_claws": icon_wall_claws,
    "heavy_cloak": icon_heavy_cloak,
    "kinetic_spring": icon_kinetic_spring,
    "cooldown_rune": icon_cooldown_rune,
    "lucky_dice": icon_lucky_dice,
    "double_jump": icon_double_jump,
    "air_dash": icon_air_dash,
    "anchor_belt": icon_anchor_belt,
    "lava_ward": icon_lava_ward,
    "magnet_charm": icon_magnet_charm,
    "aegis_shield": icon_aegis_shield,
    "shockwave_stomp": icon_shockwave_stomp,
    "time_dilator": icon_time_dilator,
    "phoenix_ember": icon_phoenix_ember,
    "sky_strider": icon_sky_strider,
    "grappling_hook": icon_grappling_hook,
    "parachute": icon_parachute,
    "jetpack": icon_jetpack,
    "blink_orb": icon_blink_orb,
    "chrono_crown": icon_chrono_crown,
    # 6 Weapons
    "weapon_kinetic_blade": icon_weapon_kinetic_blade,
    "weapon_gravity_hammer": icon_weapon_gravity_hammer,
    "weapon_pulse_gauntlets": icon_weapon_pulse_gauntlets,
    "weapon_shard_pistol": icon_weapon_shard_pistol,
    "weapon_scatter_cannon": icon_weapon_scatter_cannon,
    "weapon_rail_carbine": icon_weapon_rail_carbine,
}


def main():
    os.makedirs(OUT_DIR, exist_ok=True)
    for name, fn in ICONS.items():
        canvas = PixelCanvas(32)
        fn(canvas)
        path = os.path.join(OUT_DIR, f"{name}.png")
        canvas.save(path)
    print(f"Generated {len(ICONS)} 32x32 pixel-art PNG icons in {OUT_DIR}")


if __name__ == "__main__":
    main()
