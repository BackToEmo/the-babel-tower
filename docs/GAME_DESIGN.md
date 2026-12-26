# The Babel Tower — Game Design Document (GDD)

> **Version:** 1.0 (Implementation-Ready Specification)  
> **Platform:** Windows (`.exe`, native 2D, 60 FPS fixed timestep)  
> **UI Language:** Italiano (Italian) | **Codebase Language:** English  
> **Genre:** 2D Vertical Roguelike Parkour Platformer

---

## 1. High-Level Concept & Core Loop

**The Babel Tower** is a fast-paced, procedurally generated 2D vertical roguelike parkour game. The player ascends a mythic **100-floor tower** (`10,000 m` total height), where each floor is a discrete Isaac-style vertical room spanning **`100 m`**.

### Core Gameplay Loop
1. **Enter Floor $N$** at altitude $0\text{ m}$ (global altitude $(N-1)\times 100\text{ m}$).
2. **Grace Period** (`2.5s–4.5s`): inspect the opening layout and begin climbing.
3. **Ascend & Survive**: jump, wall-jump, and use parkour abilities across procedurally generated platforms while **rising lava** climbs from below and **enemies** attempt to knock the player downward.
4. **Collect & Synergize**: grab collectible items across **5 Rarity Tiers** from pedestals inside the room to scale stats, unlock signature mobility powers (**Rampino**, **Paracadute**, etc.), and trigger **Item Synergies**.
5. **Reach the Exit Portal** at $100\text{ m}$ (top of the floor): brief floor-transition banner (`PIANO N+1`), lava resets to below $0\text{ m}$, per-floor cooldowns/shields refresh, and the next procedurally generated room begins.
6. **Elimination or Victory**:
   - **Touching Lava** = instant elimination (unless saved by a one-time protection item). Displays the Italian **Run Summary** screen with stats and 1-button instant restart (`R` or click **Riprova**).
   - **Reaching the Portal on Floor 100 (`10,000 m`)** = **Vittoria!** Displays the Victory screen with full run telemetry, items/synergies collected, and completion time.

---

## 2. Coordinate System, Viewport & Scale

To keep physics, world generation, and rendering strictly aligned across packages:

| Constant | Value | Notes |
|---|---|---|
| **Target Resolution** | `1280 × 720 px` | 16:9 scalable window |
| **Fixed Physics Tick** | `60 Hz` (`dt = 1/60 s`) | Deterministic simulation |
| **Pixel Scale** | `1 m = 32 px` | Clean integer grid (`32×32` tile unit) |
| **Floor Height** | `100 m = 3200 px` | Per discrete room |
| **Playable Shaft Width** | `30 m = 960 px` | Centered horizontally (`X ∈ [0, 960]` in world coords) |
| **Tower Side Walls** | `160 px` left / `160 px` right | Decorative biome masonry + HUD side margins; **no horizontal camera scrolling needed** |
| **Player Hitbox** | `0.75 m × 1.25 m` (`24 × 40 px`) | Forgiving slightly inset hurtbox (`20 × 36 px`) |

### Coordinate Sign Convention
- **Altitude (`alt`, meters):** `0.0 m` = floor spawn base; `100.0 m` = floor exit portal.
- **Global Altitude (`globalAlt`, meters):** `(floor - 1) * 100.0 + alt` (ranges `0 m` to `10,000 m`).
- **World Pixel `Y` (screen-down):** `worldY = (100.0 - alt) * 32.0` (`worldY = 3200` at bottom, `worldY = 0` at top; negative `vy` moves upward).
- **Vertical Camera:** Tracks player vertically with smooth exponential damping (`lerp = 0.14` per tick), looking slightly upward (`leadOffset = -96 px` above player center) so the player always sees upcoming platforms and enemies. Clamped to `[0, 3200 - 720]`.

---

## 3. Player Movement & Parkour Physics (Base Stats)

All generation constraints are derived directly from these **base (unmodified) player constants**:

### 3.1 Core Physics Constants
| Parameter | Metric Value | Pixel Value (`32 px/m`) |
|---|---|---|
| Gravity (`g`) | `43.75 m/s²` | `1400 px/s²` |
| Max Fall Speed (`v_fall_max`) | `28.75 m/s` | `920 px/s` |
| Base Run Speed (`v_run`) | `10.0 m/s` | `320 px/s` |
| Ground Acceleration | `75.0 m/s²` | `2400 px/s²` |
| Ground Friction / Decel | `87.5 m/s²` | `2800 px/s²` |
| Air Acceleration | `50.0 m/s²` | `1600 px/s²` |
| Air Horizontal Drag | `12.5 m/s²` | `400 px/s²` |
| Base Jump Velocity (`v_jump`) | `-19.84 m/s` | `-635 px/s` |
| **Base Max Jump Height (`H_jump`)** | **`4.50 m`** | **`144 px`** |
| Time to Jump Apex (`t_apex`) | `0.454 s` | — |
| Full Jump Air Time (flat) | `0.907 s` | — |
| **Base Horizontal Jump Reach (flat)** | **`9.06 m`** | **`290 px`** |
| **Base Horizontal Reach at `3.4 m` height** | **`6.78 m`** | **`217 px`** |

### 3.2 Parkour Feel & Responsiveness Mechanics
- **Variable Jump Height:** Releasing the Jump key while ascending (`vy < 0`) immediately multiplies `vy` by `0.50` for crisp short hops.
- **Coyote Time:** `0.10 s` (6 ticks) after walking off a ledge where a ground jump is still allowed.
- **Jump Buffering:** `0.12 s` (7 ticks) before landing; pressing Jump slightly early triggers immediately on touch-down.
- **Wall-Slide & Wall-Jump (Built-in Base Ability):**
  - Touching either tower side wall (`X = 0` or `X = 960`) or any vertical solid pillar while airborne and pressing toward it initiates **Wall-Slide** (`v_slide_max = 3.44 m/s = 110 px/s`).
  - Pressing Jump during Wall-Slide (or within `0.10 s` wall-coyote window) triggers **Wall-Jump**:
    - Vertical impulse: `vy = -19.06 m/s (-610 px/s)` → **Wall-Jump Max Height = `4.15 m` (`132.8 px`)**.
    - Horizontal impulse: `vx = ±10.625 m/s (±340 px/s)` away from wall.
    - Horizontal input lock: `0.14 s` (prevents immediately steering back into the same wall, while allowing chimney-jumping between opposing walls).
- **One-Way Platforms:** Standard ledges are **one-way from below** (player can jump up through them and land on top). Pressing `S`/`Down` + `Space` drops through one-way platforms. Solid walls, ceilings, and crusher blocks are full-collision.
- **Enemy Stomp:** Falling onto an enemy (`vy > 0` and player bottom above enemy vertical midpoint) stuns the enemy (`2.5s–3.0s`) and grants a **Stomp Bounce** (`vy = 0.85 * v_jump`, `~3.25 m` height), resetting air-jump/air-dash charges.
- **Knockback Invulnerability:** After taking enemy knockback, the player gets `0.55 s` of knockback immunity (visual white flash) to prevent unfair stunlock chains into the lava.

---

## 4. Procedural Floor Generation & Climbability Guarantees

Every run uses a master `uint64` seed; Floor $N$ uses deterministic sub-seed `hash(runSeed, N)`.

### 4.1 Guaranteed Climbable Spine Algorithm
To **mathematically guarantee** that every floor from 1 to 100 is climbable with **base stats (0 items)**:

1. **Start Platform:** Full-width safe floor at `alt = 0.0 m` (`X ∈ [0, 960]`).
2. **Exit Platform:** Centered or offset `5.0 m` (`160 px`) wide platform at `alt = 98.5 m` with the **Exit Portal** (`2.0 m × 3.0 m` glowing archway) resting on it (`alt = 98.5 m` to `101.5 m`).
3. **Spine Generation (Bottom-Up from `alt = 0 m` to `98.5 m`):**
   - Maintain cursor `(curX, curAlt)` representing the current spine platform center and altitude.
   - Generate next spine platform with vertical step `Δy`:
     - `Δy ∈ [2.2 m, 3.4 m]` (`70.4 px` to `108.8 px`).
     - Safety margin: `3.4 m` is **`75.5%`** of base `H_jump` (`4.50 m`).
   - Compute maximum safe edge-to-edge horizontal gap for `Δy`:
     $$\Delta x_{\text{safe}}(\Delta y) = 0.72 \cdot v_{\text{run}} \cdot \left(t_{\text{apex}} + \sqrt{\frac{2 \cdot (H_{\text{jump}} - \Delta y)}{g}}\right)$$
     - At `Δy = 3.4 m`: `Δx_safe ≈ 4.88 m` (`156 px`).
     - At `Δy = 2.2 m`: `Δx_safe ≈ 5.65 m` (`181 px`).
   - Place next spine platform width `W ∈ [3.0 m, 6.5 m]` (narrowing slightly at higher floors, minimum `2.5 m` on floors 81–100) such that horizontal edge-to-edge distance from previous spine platform is `≤ Δx_safe(Δy)` AND within shaft bounds `[0.5 m, 29.5 m]`.
   - **Wall-Jump Segments (Optional Variety):** Up to `15%` of steps may be marked as **Wall-Kick Steps** where the platform is placed within `3.5 m` of the left or right tower wall, allowing a clean wall-jump at `Δy ≤ 3.2 m` (still `≤ 77%` of `4.15 m` wall-jump height) OR still reachable via a secondary stepping-stone ledge.
4. **Secondary Branches & Obstacles:**
   - Add `1–2` optional branch platforms per vertical band (`every 8–12 m`) for risk-reward item pedestals, alternate dodge routes, or enemy perches.
   - **Headroom Check:** Never place a solid ceiling or obstacle within `2.2 m` (`70 px`) vertically above a spine platform's takeoff zone.
5. **Post-Generation Validator (Unit-Testable Gate):**
   - Run a directed reachability BFS from Start Platform (`alt = 0 m`) to Exit Platform (`alt = 98.5 m`) where an edge `A → B` exists iff `Δy ≤ 3.4 m` and `edgeGap(A, B) ≤ Δx_safe(Δy)` (or valid wall-jump transition). If unreachable (should never happen), regenerate with incremented nonce.

### 4.2 Platform & Obstacle Types (Zone Progression)
| Type | Code ID | Unlock Floor | Behavior |
|---|---|---|---|
| **Standard Ledge** | `normal` | Floor 1+ | Solid one-way platform. |
| **Crumbling Ledge** | `crumble` | Floor 15+ | Shakes on touch; breaks after `0.85 s`, respawns after `3.0 s`. Never used as sole exit platform. |
| **Bounce Pad** | `bounce` | Floor 21+ | Launches player upward at `1.45 * v_jump` (`~9.4 m` height). |
| **Moving Platform** | `moving` | Floor 31+ | Oscillates horizontally (`amplitude 3–6 m`, `speed 2.5–4.5 m/s`) or vertically (`amplitude 2–3 m`). Spine validator checks worst-case distance or ensures periodic alignment within `Δx_safe`. |
| **Ice / Slippery Ledge** | `ice` | Floor 61+ | Ground friction reduced to `20%` (`560 px/s²`); rewards jump precision and air control. |
| **Solid Pillar / Wall** | `pillar` | Floor 10+ | Full-collision vertical stone block (`1.5 m` wide, `4–6 m` tall); usable for mid-shaft wall-jumps and blocking enemy bolts. |

---

## 5. Rising Lava Mechanics

Lava rises continuously from the bottom of every room, creating relentless upward pressure.

- **Initial Position:** `lavaAlt = -4.0 m` (`128 px` below floor bottom). An orange-red glow and rising ember particles warn the player before lava crosses `0.0 m`.
- **Grace Period (`grace(floor)`):** Lava remains stationary at `-4.0 m` for:
  $$\text{grace}(\text{floor}) = \max\left(2.5,\; 4.5 - 0.5 \cdot \left\lfloor \frac{\text{floor} - 1}{20} \right\rfloor\right)\text{ seconds}$$
  - Floors 1–20: `4.5 s` | 21–40: `4.0 s` | 41–60: `3.5 s` | 61–80: `3.0 s` | 81–100: `2.5 s`.
- **Base Rise Speed Curve:**
  $$v_{\text{lava}}(\text{floor}) = 1.35 + 1.85 \cdot \left(\frac{\text{floor} - 1}{99}\right)^{0.92}\text{ m/s}$$
  - **Floor 1:** `1.35 m/s` (`43.2 px/s`) — ~74s to flood room.
  - **Floor 25:** `1.86 m/s` (`59.5 px/s`)
  - **Floor 50:** `2.34 m/s` (`74.9 px/s`)
  - **Floor 75:** `2.78 m/s` (`89.0 px/s`)
  - **Floor 100:** `3.20 m/s` (`102.4 px/s`) — ~31s to flood room (base optimal player climb rate is `~3.8 m/s`, and late-game builds exceed `5–7 m/s`).
- **Dynamic Tension Catch-Up:** If `playerAlt - lavaAlt > 28.0 m`, lava temporarily accelerates by `1.45×` until `playerAlt - lavaAlt ≤ 22.0 m` (smoothly eased, never teleports).
- **Lethality:** If `playerBottomAlt ≤ lavaAlt`:
  - Check **Scudo Termico** (once per floor) → bounce player up `14 m` + `1.5 s` invulnerability.
  - Else check **Cuore della Fenice** (once per run) → revive explosion, push lava down `18 m`, stun all enemies `5 s`.
  - Else → **Instant Elimination** (`GameOver`).

---

## 6. Enemy Archetypes (Knockback-Focused)

Enemies do not deplete an HP bar; their goal is to **knock, blow, or drag the player downward into the lava**. All enemies feature clear visual/audio telegraphs and fair counterplay.

| # | Italian Name | Code ID | Unlock | Spawn Count / Floor | Behavior & Telegraph | Knockback Vector | Counterplay |
|---|---|---|---|---|---|---|---|
| 1 | **Spintore** | `pusher` | Floor 1+ | `2` (F1) → `5` (F80+) | Patrols platforms (`≥ 4 m` wide). Within `7 m` horiz & `±2 m` vert: **0.45s crouch + red flash**, then charges at `12.5 m/s` for `0.55 s`. | `vx: ±380 px/s` (toward ledge), `vy: +180 px/s` (downward) | Jump over during telegraph, or **Stomp** (stuns `2.5 s`). |
| 2 | **Soffiatore** | `wind_imp` | Floor 11+ | `1` (F11) → `4` (F80+) | Hovers in open air on horizontal sine path. Every `2.6 s`: **0.60s expanding cyan wind ring**, then fires downward-angled gust cone (`6.5 m` long, `2.5 m` wide, `0.45 s`). | `vx: ±180 px/s`, `vy: +420 px/s` (strong downward blow) | Step out of cone, Air Dash through, or Stomp/Grapple (`3.0 s` stun). |
| 3 | **Martello** | `crusher` | Floor 26+ | `1` (F26) → `3` (F80+) | Hangs beneath upper platforms. When player is within `4.5 m` horiz below: **0.55s shake + amber glow**, then slams down at `22 m/s` until platform hit (`3.5 m` shockwave), rests `1.2 s`, retracts. | Direct hit: `vy: +540 px/s` straight down. Shockwave: `vx: ±260 px/s`, `vy: -140 px/s` (knocks off ledge). | Bait slam, climb past during `1.2 s` rest/retraction. |
| 4 | **Balestriere** | `turret` | Floor 41+ | `1` (F41) → `4` (F80+) | Wall/ledge-mounted sentinel. Aims red laser sight at player for `0.75 s` (**aim locks final `0.20 s`**), fires repulsor bolt (`16 m/s`). | `440 px/s` along bolt direction with minimum `+200 px/s` downward bias. | Use pillars/ledges for cover, dodge after aim-lock, or Stomp (`3.0 s` stun). |
| 5 | **Vortice** | `wraith` | Floor 61+ | `1` (F61) → `3` (F90+) | Floats near vertical chokepoints. **0.70s purple implosion ring**, then `1.4 s` gravity well (`radius 5.5 m`) adding `+700 px/s²` downward gravity & `-35%` air speed, ending with `+320 px/s` downward pulse. Cooldown `2.4 s`. | Gravity pull + `vy: +320 px/s` pulse | Grapple/Blink/Dash out of ring, or ascend during `2.4 s` cooldown. |

### Enemy Placement Rules
- Never spawn an enemy within `10 m` altitude of the floor start (`alt < 10 m`) so the player always has a clean launch.
- Never place two enemies within `5 m` of each other on floors 1–40 (minimum `3.5 m` on floors 41–100).
- Total enemies per floor scales smoothly: `min(12, 2 + floor(floor / 9))`.

---

## 7. Collectible Items — 5 Rarity Tiers

Items spawn on glowing pedestals inside each floor. Walking into a pedestal (or within magnet radius) automatically collects the item and shows an Italian toast notification.

### Rarity Tier Colors & Visual Signifiers
| Tier | Italian Label | Hex Color | Visual Signifier |
|---|---|---|---|
| **1. Common** | `Comune` | `#B0BEC5` | Subtle silver-gray outline & small sparks |
| **2. Uncommon** | `Non Comune` | `#4CAF50` | Emerald aura & upward leaf-like motes |
| **3. Rare** | `Raro` | `#2196F3` | Sapphire vertical light beam (short) & chime |
| **4. Super Rare** | `Super Raro` | `#9C27B0` | Amethyst double-ring pulse & harmonic chord |
| **5. Ultra Rare** | `Ultra Raro` | `#FFB300` | Radiant gold pillar of light + prismatic particles + fanfare |

### 7.1 Comune (Common) — Incremental Stackable Boosts
| Code ID | Italian Name | Effect (per stack) |
|---|---|---|
| `stivali_leggeri` | **Stivali Leggeri** | `+2.5%` velocità di corsa |
| `molle_di_rame` | **Molle di Rame** | `+2.0%` altezza salto |
| `guanti_ruvidi` | **Guanti Ruvidi** | `-8%` velocità scivolata muro & `+3%` spinta wall-jump |
| `zavorra_stabile` | **Zavorra Stabile** | `+6%` resistenza al contraccolpo |
| `piuma_di_passero` | **Piuma di Passero** | `-4%` gravità in caduta |
| `talismano_fortuna` | **Talismano di Rame** | `+4%` Fortuna (migliora rarità oggetti) |

### 7.2 Non Comune (Uncommon) — Noticeable Parkour Upgrades
| Code ID | Italian Name | Effect (per stack) |
|---|---|---|
| `molle_d_acciaio` | **Molle d'Acciaio** | `+6%` altezza salto & `+8%` rimbalzo stomp sui nemici |
| `calzari_del_vento` | **Calzari del Vento** | `+8%` velocità di corsa & `+15%` accelerazione aerea |
| `artigli_di_ferro` | **Artigli di Ferro** | `+10%` spinta wall-jump & `0.35 s` presa statica sul muro |
| `corazza_di_bronzo` | **Corazza di Bronzo** | `+16%` resistenza contraccolpo & `+0.25 s` invulnerabilità post-colpo |
| `bussola_d_oro` | **Bussola d'Oro** | Mostra indicatori direzionali per oggetti/portale + `+10%` Fortuna |
| `suole_rimbalzanti` | **Suole Rimbalzanti** | Premere Salto entro `0.15 s` dall'atterraggio da `>5 m` dà `+12%` altezza salto |

### 7.3 Raro (Rare) — Strong Movement Modifiers
| Code ID | Italian Name | Effect | Stacking |
|---|---|---|---|
| `doppio_salto` | **Ali di Mercurio** | Concede `+1` salto aereo (`0.92 * H_jump`). | Fino a `3` salti aerei extra (cap). |
| `scatto_aereo` | **Scatto Aereo** | `Shift`: scatto direzionale `4.8 m` in `0.14 s` (annulla gravità, attraversa nemici). Cooldown `1.6 s` (resetta a terra/muro). | `-20%` cooldown per stack (min `0.65 s`). |
| `presa_magnetica` | **Presa del Geco** | Presa totale sul muro senza scivolare + arrampicata verticale a `3.5 m/s` (stamina `1.5 s` per tocco). | `+0.6 s` stamina e `+15%` velocità arrampicata. |
| `ancora_di_piombo` | **Cuore di Roccia** | `+35%` resistenza contraccolpo & `+1.0 s` stordimento nemici allo stomp. | Diminishing returns (cap `75%` res). |
| `calamita_reliquie` | **Calamita di Babele** | Attira gli oggetti entro `5.5 m` e mostra avvisi per nemici fuori schermo. | `+2.0 m` raggio per stack. |

### 7.4 Super Raro (Super Rare) — Major Utility / Defensive / Mobility Powers
| Code ID | Italian Name | Effect | Stacking |
|---|---|---|---|
| `scudo_termico` | **Scudo Termico** | `1` volta per piano: toccare la lava salva il giocatore lanciandolo su di `14 m` con `1.5 s` invulnerabilità. | `+1` carica per piano (max 2). |
| `onda_d_urto` | **Onda Repulsiva** | Ogni `6.0 s` (o in auto-difesa se un nemico attacca entro `3.0 m`), emette un impulso (`raggio 5.0 m`) che stordisce i nemici `3.0 s` e distrugge proiettili. | `-1.0 s` cooldown (min `3.0 s`), `+0.8 m` raggio. |
| `cronometro_sabbia` | **Clessidra di Babele** | Rallenta la lava del `22%` e aggiunge `+1.5 s` di grazia a ogni piano. | Diminishing returns (hard cap `-45%` lava). |
| `stivali_razzo` | **Propulsori a Vapore** | Tenere premuto `Spazio` a mezz'aria (dopo i salti) attiva spinta verticale per `0.55 s` (`+5.5 m` extra); ricarica a terra/muro. | `+0.25 s` carburante per stack (max `1.2 s`). |

### 7.5 Ultra Raro (Ultra Rare) — Signature Game-Changing Items
*Duplicate Protection:* Already-owned Ultra Rare items are removed from the drop pool. If all 5 are owned, any further Ultra Rare roll grants **Benedizione di Babele** (`+8%` velocità, `+6%` salto, `+10%` resistenza contraccolpo).

| Code ID | Italian Name | Controls | Exact Mechanical Behavior |
|---|---|---|---|
| `rampino` | **Rampino** | `Left-Click` (aim cursor) or `E` (auto-aim upward-forward) | Fires hook at `45 m/s` up to **`13.0 m` (`416 px`)**. Latches onto platforms, walls, pillars, or enemies. Pulls player toward anchor at **`24.0 m/s`** (`768 px/s`); releasing or jumping near anchor preserves `85%` momentum (**slingshot**). Hitting an enemy stuns it for `2.5 s` and vaults player `4.0 m` above it. Cooldown: `1.8 s` (resets on ground touch). |
| `paracadute` | **Paracadute** | Hold `Space` while falling (`vy > 0`) | Deploys canopy: caps fall speed at **`2.8 m/s` (`89.6 px/s`)**, doubles air horizontal acceleration (`+100%`), reduces wind-imp downward knockback by `60%`, and enables controlled landing on narrow ledges. |
| `teletrasporto_lampo` | **Lampo di Babele** | `Right-Click` or `Q` | Instantly teleports player up to **`8.0 m` (`256 px`)** toward cursor (or movement direction if keyboard-only). Can phase through one-way platforms and enemies; snaps cleanly to nearest open space if target is inside a solid pillar. Grants `0.25 s` post-blink invulnerability. Cooldown: `4.0 s`. |
| `ali_di_icaro` | **Ali di Icaro** | `Space` mid-air | Grants `3` mid-air wing flaps per ground/wall touch (`+3.5 m` vertical lift each, overrides downward momentum) + total immunity to **Soffiatore** wind gusts. |
| `fenice_di_cenere` | **Cuore della Fenice** | Passive (auto-triggers on fatal lava contact) | **Once per run:** prevents death, erupts in a golden nova that pushes lava down by **`18.0 m`**, stuns all enemies on the floor for `5.0 s`, and grants `+20%` speed & jump for `10.0 s`. |

---

## 8. Item Synergies (8 Concrete Combos)

When the player owns both required items, the synergy activates immediately, displays a golden **SINERGIA ATTIVATA!** banner, and appears in the HUD synergy bar.

| # | Synergy ID | Italian Name | Required Items | Exact Implementation Formula |
|---|---|---|---|---|
| 1 | `fionda_del_cielo` | **Fionda del Cielo** | `rampino` + `paracadute` | Releasing `rampino` while `vy < 0` and deploying `paracadute` within `0.35 s` converts residual upward speed into a boosted glide: `vx *= 1.40` (clamped to `1.8 * v_run`), gravity set to `0.15 * g` for `1.20 s`. |
| 2 | `arpione_fulminante` | **Arpione Fulminante** | `rampino` + `scatto_aereo` | Activating `scatto_aereo` while `rampino` is tethered or within `0.25 s` of release multiplies launch velocity by `1.35×` and sets `rampino.cooldown = 0` if player touches ground/wall within `1.5 s`. |
| 3 | `gancio_d_urto` | **Gancio d'Urto** | `rampino` + `onda_d_urto` | Latching `rampino` onto an enemy (or a surface within `3.5 m` of an enemy) triggers a free `onda_d_urto` pulse (`radius = 5.5 m`, `stun = 3.5 s`) and adds `+4.0 m` vertical vault impulse. |
| 4 | `correnti_termiche` | **Correnti Termiche** | `paracadute` + `scudo_termico` | While `paracadute` is open and `playerAlt - lavaAlt <= 16.0 m`, thermal updraft overrides fall speed and lifts player **upward** at `vy = -4.5 m/s` (`-144 px/s`) until reaching `16.0 m` above lava. |
| 5 | `volo_a_reazione` | **Volo a Reazione** | `paracadute` + `stivali_razzo` | While `paracadute` is open, `stivali_razzo` fuel drain is multiplied by `0.55` (`0.55 s → 1.00 s` effective burn) and horizontal thrust increases by `+35%`. |
| 6 | `passi_nell_etere` | **Passi nell'Etere** | `doppio_salto` + `teletrasporto_lampo` | Using `teletrasporto_lampo` immediately restores `+1` air-jump charge (up to max) and grants `0.40 s` knockback immunity. |
| 7 | `sfondamento_sismico` | **Sfondamento Sismico** | `ancora_di_piombo` + `molle_d_acciaio` | Stomping an enemy emits a `4.0 m` shockwave stunning nearby enemies for `2.5 s`, boosts stomp bounce to `1.15 * v_jump`, and resets `scatto_aereo` cooldown. |
| 8 | `tempo_congelato` | **Tempo Congelato** | `cronometro_sabbia` + `fenice_di_cenere` | Increases `cronometro_sabbia` lava slow by an additional `10%` (respecting `-45%` cap); when `fenice_di_cenere` revives the player, lava velocity is set to `0 m/s` for `5.0 s`. |

---

## 9. Balance, Drop Rates & Stat Caps

### 9.1 Item Pedestals per Floor
- **Standard Floors:** `1` guaranteed pedestal + chance for a 2nd pedestal (`40%` on Floors 1–40, `55%` on Floors 41–100).
- **Milestone Floors (10, 20, 30, 40, 50, 60, 70, 80, 90):** Always spawn an extra **Altare d'Oro (Milestone Pedestal)** near `alt = 85–95 m` that guarantees **`Raro` or higher** (weights: Rare 50%, Super Rare 32%, Ultra Rare 18%).

### 9.2 Base Rarity Drop-Rate Table by Zone
| Zone (Floors) | Comune | Non Comune | Raro | Super Raro | Ultra Raro |
|---|---:|---:|---:|---:|---:|
| **Zone 1 (1–20)** | 52% | 28% | 13% | 5% | 2% |
| **Zone 2 (21–40)** | 40% | 30% | 18% | 8% | 4% |
| **Zone 3 (41–60)** | 28% | 29% | 23% | 13% | 7% |
| **Zone 4 (61–80)** | 18% | 25% | 26% | 19% | 12% |
| **Zone 5 (81–100)** | 10% | 20% | 28% | 24% | 18% |

**Luck Formula:** Let `L` be total Luck bonus (e.g., `L = 0.14` for `+14%`, capped at `L = 1.00`):
- Multiply weights: `Rare *= (1 + 0.5*L)`, `SuperRare *= (1 + 0.9*L)`, `UltraRare *= (1 + 1.2*L)`, `Common *= max(0.3, 1 - 0.6*L)`.
- Normalize weights so they sum to `100%`.

### 9.3 Diminishing Returns & Hard Caps (Physics Safety)
To prevent late-game stacking from breaking collisions or skipping rooms unintentionally:

| Stat | Stacking Formula | Hard Cap |
|---|---|---|
| **Move Speed Multiplier** | `1 + min(0.75, rawBonus / (1 + 0.35 * rawBonus))` | `1.75×` (`560 px/s`) |
| **Jump Height Multiplier** | `1 + min(0.65, rawBonus / (1 + 0.40 * rawBonus))` | `1.65×` (`7.42 m` single jump) |
| **Knockback Resistance** | `rawRes / (1 + rawRes)` | `0.75` (`75%` reduction) |
| **Fall Gravity Reduction** | Linear up to cap | `-35%` (outside Parachute) |
| **Lava Speed Reduction** | `1 - (1 - 0.22)^stacks` (plus synergy) | `-45%` (`0.55×` min lava speed) |
| **Extra Air Jumps** | `+1` per stack | `3` (excluding Icarus Wings) |
| **Air Dash Cooldown** | `1.6 * (0.80 ^ (stacks - 1))` | `0.65 s` minimum |

---

## 10. Visual Biomes (5 Tower Zones across 100 Floors)

Each zone has a distinct procedural color palette, background architecture, ambient particles, and audio mood:

| Zone | Floors | Altitude | Italian Name | Palette (BG / Wall / Platform / Accent) | Visual & Gameplay Identity |
|---|---|---|---|---|---|
| **1** | 1–20 | 0–2,000 m | **Fondamenta di Pietra** | `#1C1917` / `#44403C` / `#78716C` / `#F59E0B` | Warm torchlit sandstone & mossy bricks; flickering embers; introduces Pushers & Wind Imps. |
| **2** | 21–40 | 2,000–4,000 m | **Giardini Pensili** | `#0F241D` / `#2D4F3E` / `#4D7C5F` / `#A3E635` | Overgrown terraces, hanging vines, sunlit shafts; introduces Crumbling ledges, Bounce Pads & Hammer Golems. |
| **3** | 41–60 | 4,000–6,000 m | **Fonderia Meccanica** | `#1E1B18` / `#5C3D2E` / `#B45309` / `#38BDF8` | Rotating background brass gears, iron girders, steam plumes; introduces Moving Platforms & Repulsor Turrets. |
| **4** | 61–80 | 6,000–8,000 m | **Guglia d'Ossidiana** | `#120B18` / `#2E1A3B` / `#4C1D95` / `#F43F5E` | Jagged volcanic basalt, glowing crimson runes, ash drift; introduces Ice Ledges & Gravity Wraiths. |
| **5** | 81–100 | 8,000–10,000 m | **Corona Celeste** | `#0B132B` / `#334155` / `#E2E8F0` / `#FACC15` | White marble, gold filigree, starry sky through arched windows; all hazards active; Floor 100 culminates at **La Vetta di Babele**. |

---

## 11. Controls & Italian UI / HUD Specification

### 11.1 Controls (Keyboard + Mouse)
| Action | Primary Input | Alternate Input |
|---|---|---|
| Move Left / Right | `A` / `D` | `←` / `→` |
| Jump / Wall-Jump / Double Jump | `Space` | `W` / `↑` |
| Drop Through One-Way Platform | `S` + `Space` | `↓` + `Space` |
| Parachute (when owned) | Hold `Space` while falling | Hold `W` / `↑` while falling |
| Air Dash (when owned) | `Left Shift` | `K` |
| Grappling Hook (when owned) | `Left-Click` (aim at cursor) | `E` (auto-aim upward/facing) |
| Blink Teleport (when owned) | `Right-Click` (toward cursor) | `Q` |
| Pause / Menu | `Esc` | `P` |
| Quick Restart (on Game Over) | `R` | Click `Riprova` |

### 11.2 Italian HUD & Screen Labels
- **Top-Left HUD Panel:**
  - `PIANO {N} / 100` (with Biome Name below, e.g., `Fondamenta di Pietra`)
  - `ALTITUDINE: {globalAlt} m / 10.000 m`
  - `LAVA: -{dist} m` (turns pulsing red when `< 8 m`; displays `IN SALITA` or `GRAZIA: {t}s`)
- **Right-Side Vertical Altitude Bar:**
  - Shows current floor progress (`0 m` → `100 m`), player marker (white), lava fill (glowing orange-red), item pedestals (rarity dot), and exit portal (gold star at top).
- **Bottom-Left HUD Panel (Active Abilities & Cooldowns):**
  - Compact icon slots with keybind badges (`SHIFT`, `LMB/E`, `SPAZIO`, `RMB/Q`) and radial/bar cooldown indicators for owned active items (`Scatto`, `Rampino`, `Paracadute`, `Lampo`, `Scudo Termico`).
- **Bottom-Right HUD Panel (Inventory & Synergies):**
  - Compact grid of collected item icons (bordered by rarity color, stack count badge) + glowing synergy badges (`SINERGIE: {count}`).
- **Dynamic Banners / Toasts:**
  - Floor Entry: `PIANO {N} — {Nome Zona}` (`{minAlt}m – {maxAlt}m`)
  - Item Pickup: `[{Rarità}] {Nome Oggetto} — {Effetto breve}`
  - Synergy Trigger: `✦ SINERGIA ATTIVATA: {Nome Sinergia}! ✦`
- **Main Menu (`THE BABEL TOWER`):**
  - Subtitle: `Scala i 100 Piani. Sfuggi alla Lava.`
  - Buttons: `Nuova Partita`, `Comandi`, `Esci`
  - Shows best record: `Record: Piano {bestFloor} ({bestAlt} m)`
- **Pause Menu (`PAUSA`):**
  - `Riprendi`, `Ricomincia`, `Comandi`, `Menu Principale`
- **Game Over Screen (`ELIMINATO DALLA LAVA`):**
  - Stats: `Piano Raggiunto`, `Altitudine Massima`, `Tempo di Corsa`, `Oggetti Raccolti`, `Sinergie Attivate`, `Nemici Storditi`
  - Buttons: `Riprova (R)`, `Menu Principale`
- **Victory Screen (`VETTA RAGGIUNTA — 10.000 m!`):**
  - Celebrates conquering The Babel Tower with full run breakdown, seed display, and `Nuova Partita` / `Menu Principale`.

---

## 12. Procedural Audio Cues (Synthesized SFX)
Zero external assets required; synthesize crisp retro-modern waveforms at runtime:
- **Jump / Double Jump:** Short upward pitch-sweep sine/triangle (`220 → 520 Hz`, `80 ms`; higher harmonic for air jump).
- **Wall-Jump:** Percussive click + crisp upward chirp (`300 → 600 Hz`).
- **Air Dash:** Filtered white-noise whoosh (`120 ms`).
- **Grappling Hook Fire / Latch:** Metallic zip (`900 → 400 Hz`) + crisp clank on latch.
- **Parachute Open:** Soft low-pass fabric billow noise (`180 ms`).
- **Enemy Telegraph:** Rising warning beep/hum (`440 → 660 Hz`).
- **Enemy Knockback Hit:** Heavy low-end thud (`110 → 45 Hz`, `140 ms`).
- **Enemy Stomp Stun:** Bouncy arcade boing (`260 → 540 Hz`).
- **Item Pickup:** Ascending arpeggio scaling in richness with rarity (2 notes Common → 5-note golden chord Ultra Rare).
- **Synergy Unlocked:** Radiant major-9th chime fanfare (`450 ms`).
- **Floor Portal Clear:** Ethereal upward portal chord (`350 ms`).
- **Lava Ambient:** Subtle low-pass rumble that increases in volume when lava is within `12 m` of the player.
