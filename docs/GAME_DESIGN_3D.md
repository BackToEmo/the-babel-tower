# The Babel Tower (3D Overhaul) — Game Design Document (GDD)

> **Version:** 2.0 — 3D Minimalist Roguelike Parkour Edition  
> **Platform:** Windows (`.exe`, pure-Go 3D perspective + Ebiten GPU `DrawTriangles` flat-shaded renderer, zero CGO / zero external DLLs, 60 FPS on low-spec PCs)  
> **UI Language:** Italiano (Italian) | **Codebase Language:** English  
> **Genre:** First-Person / Third-Person 3D Vertical Roguelike Parkour & Combat  
> **Inspirations:** *SUPERHOT* (crisp minimalist high-contrast geometry), *PEAK* (tactile vertical traversal, stamina/mantle readability & atmospheric depth), *Risk of Rain 2* (3D roguelike scaling, momentum grappling, distinct bosses & item synergies)

---

## 1. High-Level Concept & Core Loop

**The Babel Tower** pivots from a 2D platformer into a **minimalist 3D vertical roguelike parkour & combat game**. Players ascend a towering **100-floor shaft (`10,000 m` total vertical height)** in **First-Person (default)** or **Third-Person (`V` toggle)**, using kinetic parkour, grappling hooks, melee/ranged weapons, and roguelike risk-reward shrines to outclimb rising molten lava and conquer **5 unique Tower Bosses**.

### Core Gameplay Loop
1. **Enter Floor $N$** at the base platform (`Y = 0.0 m`, global altitude $(N-1)\times 100\text{ m}$).
2. **Grace Period (`2.5 s – 4.5 s`)**: Survey the 3D shaft upward, spot the Exit Portal beacon (`Y = 98.5 m`), Loot Chests, Slot Machine, Parkour Idol, and enemy silhouettes.
3. **Ascend, Fight & Loot**:
   - Chain sprints, jumps, wall-runs, wall-jumps, crouch-slides, ledge-mantles, grappling swings, and parachute glides across procedural 3D architecture.
   - Battle **Grounded & Flying Enemies** using **Melee & Ranged Weapons** — slay them directly for **Monete (Coins)** or knock them into the rising lava for a **`+50% RING-OUT`** coin bonus.
   - Open **Loot Chests (Casse)**, gamble coins at the **Slot Machine della Torre (`10 / 50 / 100 / 200 / 1000` monete)**, and tempt fate at **Idoli del Parkour** (random stat Buffs or Debuffs).
4. **Boss Floors (`20, 40, 60, 80, 100`)**: The Exit Portal is sealed until the Floor Boss is defeated, dropping a coin shower and a guaranteed Super/Ultra Rare Chest.
5. **Reach the Exit Portal (`Y = 98.5 m`)**: Brief Italian floor banner (`PIANO N+1`), lava resets below `0 m`, per-floor defensive charges refresh, and the next deterministic 3D shaft loads instantly.
6. **Elimination or Victory**:
   - **HP reaches `0`** or **Lava contact** (without *Scudo Termico* / *Cuore della Fenice*) → Italian **Riepilogo Corsa (Game Over)** screen with instant `R` restart.
   - **Defeat *L'Architetto di Babele* on Floor 100 & enter the Golden Crown Portal (`10,000 m`)** → **VITTORIA!**

---

## 2. 3D Vertical Tower, Coordinate System & Visual Aesthetic

### 2.1 Coordinate System & Scale (All Units in Meters)
To keep `model`, `worldgen`, `physics`, `enemies`, and `render` cleanly synchronized with zero pixel-to-meter drift, the entire simulation operates directly in **3D meters**:

| Constant | Value | Notes |
|---|---|---|
| **Target Viewport** | `1280 × 720 px` | 16:9 scalable window, low-spec friendly |
| **Fixed Simulation Tick** | `60 Hz` (`dt = 1/60 s`) | Deterministic physics, AI, and spring-damper integration |
| **Up Axis** | **`+Y` is UP** | Right-handed coordinate space (`+X` right, `+Y` up, `+Z` forward/south) |
| **Shaft Footprint** | **`30.0 m × 30.0 m`** | `X ∈ [-15.0, +15.0]`, `Z ∈ [-15.0, +15.0]` (`RoomHalfWidth = 15.0`) |
| **Floor Height** | **`100.0 m`** | `Y ∈ [0.0, 100.0]` (`RoomHeight = 100.0`) |
| **Player Capsule / AABB** | `Radius = 0.42 m`, `Height = 1.85 m` | `EyeHeight = 1.60 m` standing, `0.85 m` crouching/sliding |
| **Global Altitude** | `(floor - 1) * 100.0 + Y` | `0 m` to `10,000 m` across 100 floors |

### 2.2 Minimalist Flat-Shaded Low-Poly Aesthetic (SUPERHOT / PEAK / RoR2)
Designed for **crystal-clear 3D spatial readability** AND **locked 60 FPS on integrated-GPU low-spec Windows laptops**:
- **Zero Heavy Textures / Zero CGO:** Pure-Go perspective projection with near-plane frustum clipping, backface culling, painter's depth sort, and GPU-accelerated `ebiten.Image.DrawTriangles` flat-shaded polygons.
- **High-Contrast Silhouettes (SUPERHOT DNA):**
  - Clean architectural slabs (light neutral/biome stone tones) with crisp subtle **edge highlights** so platform ledges and distances are readable at a glance.
  - Threats pop immediately in **vivid high-saturation colors**: molten crimson-orange enemies, neon cyan wind gusts, amethyst gravity fields, radiant gold coins & portals, and glowing molten lava below.
- **Lighting & Atmospheric Depth (PEAK / RoR2 DNA):**
  - **Directional Sun/Shaft Light** from upper-diagonal (`dir = normalize(0.35, 0.85, 0.40)`) for crisp face-normal shading on every bevel and box face.
  - **Hemisphere Sky/Floor Ambient** so underside faces never turn pitch-black.
  - **Dynamic Molten Lava Underglow:** Upward-facing orange-red point/plane bounce light cast onto the bottoms of platforms and pillars within `22 m` above `lavaY`, intensifying as lava closes in.
  - **Distance Biome Fog:** Smooth linear/exponential fog blending distant architecture (`35 m – 95 m`) into the biome sky/void color, giving strong vertical depth perception and masking far geometry cheaply.

### 2.3 Camera Modes (First-Person Default + Third-Person Toggle `V`)
Players can press **`V`** at any moment to smoothly interpolate (`0.18 s` eased blend) between:
1. **First-Person (`ThirdPerson = false`, Default):**
   - Camera positioned at `player.Pos + (0, EyeHeight, 0) + ViewJiggle.Pos + HeadBobOffset`.
   - Base vertical FOV **`82°`**, dynamically widening smoothly up to **`92°`** during sprint, crouch-slide, air-dash, wall-run, or grapple slingshot for tactile speed sensation.
   - **Dynamic Parkour Camera Feel:** Rhythmic stride **head-bob** scaled by ground speed, **`CameraRoll`** banking smoothly (`±11°`) during left/right **Wall-Runs** and subtly (`±2.5°`) on strafes, downward pitch-dip on landings, and crisp upward surge on **Ledge-Mantle** and **Wall-Climb** scrambles.
   - **Visible Articulated Arms & Weapons:** Stylized low-poly right/left forearms + held weapon rendered in the foreground driven by `WeaponJiggle` and `ParkourAnimState` (scrambling hands during `AnimWallClimb`, ledge-grip hands during `AnimLedgeHang`/`AnimLedgeMantle`, melee slash arcs, and ranged recoil kick).
2. **Third-Person (`ThirdPerson = true`, Toggle `V`):**
   - Over-the-shoulder / behind-back chase camera orbiting player yaw/pitch (`distance = 4.6 m`, `heightOffset = 2.05 m`, `shoulderOffset = 0.45 m`), with continuous **raycast wall-collision pull-in** (clamping distance safely against shaft walls `|X|=15, |Z|=15` and solid pillars so the camera never clips out of bounds).
   - Displays the full **Articulated Minimalist 3D Parkour Runner** (head with glowing visor, faceted torso, upper/lower arms, upper/lower legs, held weapon, and trailing jiggle scarf/cape) performing all 17 procedural parkour animations (`ParkourAnimState`) + `BodyJiggle` squash-and-stretch!

### 2.4 Architectural Geometry Types (8 Distinct 3D Elements)
| Type | Code ID | Unlock | Visual & Physical Identity |
|---|---|---|---|
| **Standard Platform** | `normal` | Floor 1+ | Clean flat-shaded architectural floating block (`3.2×3.2 m` to `5.5×5.5 m`, `0.6 m` thick) with crisp top-rim highlight. |
| **Solid Pillar / Column** | `pillar` | Floor 1+ | Tall vertical monolithic column (`1.6–2.4 m` square, `5–14 m` tall); provides mid-air cover and 360° wall-run / wall-jump anchors. |
| **Wall-Run Panel** | `wallrun` | Floor 5+ | Wide vertical billboard-like architectural wall (`6–10 m` wide, `3.5 m` tall) painted with high-contrast directional chevron stripes; grants `+10%` wall-run speed and resets air-jumps. |
| **Ramp / Inclined Slab** | `ramp` | Floor 8+ | Angled architectural slope (`20°–32°`); smooth walk-up or **Crouch-Slide speed booster** when sliding downhill. |
| **Bounce Pad (Jelly/Spring)** | `bounce` | Floor 15+ | Vibrant lime-cyan spring pad with **Jiggle squash-and-rebound deformation**; launches player upward at `1.50 × JumpVel` (`~6.4 m` height) with zero fall damage. |
| **Crumbling Block** | `crumble` | Floor 18+ | Cracked sandstone/amber segmented cube; vibrates aggressively on contact, shatters after `0.85 s`, respawns cleanly after `3.2 s`. Never sole exit pad. |
| **Moving Platform** | `moving` | Floor 28+ | Iron-framed hovering slab oscillating smoothly along `X`, `Z`, or `Y` (`amplitude 3.0–6.0 m`, `speed 2.2–4.2 m/s`); imparts platform velocity to standing players. |
| **Ice Slab** | `ice` | Floor 55+ | Translucent pale-cyan crystal block; reduces ground friction to `20%` (`11.0 m/s²`), encouraging controlled crouch-slides and air-strafe hops. |

### 2.5 Five Visual Tower Biomes (Floors 1–100)
| Zone | Floors | Altitude | Italian Name | Palette (Fog / Wall / Platform / Accent) | 3D Architectural & Atmospheric Mood |
|---|---|---|---|---|---|
| **1** | 1–20 | 0–2,000 m | **Fondamenta di Pietra** | `#D6CFC7` / `#78716C` / `#F5F0EB` / `#EA580C` | Warm sunlit limestone & alabaster brutalist slabs (SUPERHOT-meets-PEAK contrast), floating dust motes, warm amber embers from below. |
| **2** | 21–40 | 2,000–4,000 m | **Giardini Pensili** | `#CBE3D8` / `#2F5D4E` / `#E9F5EE` / `#65A30D` | Crisp emerald hanging monoliths, bright teal fog, low-poly floating vine prisms, bounce pads & aerial wind lanes. |
| **3** | 41–60 | 4,000–6,000 m | **Fonderia Meccanica** | `#2A2421` / `#5C3D2E` / `#CBD5E1` / `#38BDF8` | Industrial dark bronze shaft with gleaming chrome platforms, rotating wall-run panels, moving pistons, and electric cyan sparks. |
| **4** | 61–80 | 6,000–8,000 m | **Guglia d'Ossidiana** | `#160D21` / `#2E1A47` / `#6D28D9` / `#F43F5E` | Jagged obsidian spires, deep violet abyssal fog, ice crystal bridges, glowing crimson rune pillars, rising ash. |
| **5** | 81–100 | 8,000–10,000 m | **Corona Celeste** | `#0F172A` / `#334155` / `#F8FAFC` / `#FACC15` | Gleaming white marble & radiant gold monoliths piercing a starry sky void; dramatic silhouette lighting culminating at **La Vetta di Babele**. |

---

## 3. Realistic 3D Parkour Physics, Jiggle Physics & Climbability Guarantees

### 3.1 Core 3D Movement & Parkour Constants
All world generation reachability math is derived directly from these **base (unmodified) 3D constants**:

| Parameter | Value | Derived Kinematics / Notes |
|---|---|---|
| **Gravity (`Gravity`)** | `26.0 m/s²` | Crisp, readable arc (snappier than moon-float, lighter than punishing fall) |
| **Max Fall Speed** | `32.0 m/s` | Terminal velocity (no fall damage; momentum feeds into crouch-slides) |
| **Walk Speed (`WalkSpeed`)** | `8.5 m/s` | Base strafe/run speed (`WASD`) |
| **Sprint Speed (`SprintSpeed`)** | `12.0 m/s` | Hold `Left-Shift` while moving forward (`1.41×` walk) |
| **Crouch Speed** | `4.5 m/s` | Holding `Ctrl` below slide threshold |
| **Ground Acceleration** | `65.0 m/s²` | Instant, responsive start |
| **Ground Friction / Decel** | `55.0 m/s²` | Crisp stops (`11.0 m/s²` on `ice` slabs) |
| **Air Acceleration** | `24.0 m/s²` | Responsive air control + Source-style **Air Strafe** (`airWishCap = 2.4 m/s`) |
| **Base Jump Velocity (`JumpVel`)** | `12.2 m/s` | **Max Base Jump Height:** $H_{\text{jump}} = \frac{12.2^2}{2 \times 26.0} = \mathbf{2.86\text{ m}}$ |
| **Time to Apex (`t_apex`)** | `0.469 s` | Full flat jump air time: `0.938 s` |
| **Flat Horizontal Reach** | `7.98 m` (walk) / `11.26 m` (sprint) | Base unmodified jump across level platforms |
| **Variable Jump Cut** | `vy *= 0.52` | On early `Space` release while `vy > 0` |
| **Coyote Time** | `0.12 s` (7 ticks) | Forgiving ledge takeoff window |
| **Jump Buffer** | `0.14 s` (8 ticks) | Pre-landing jump input queue |

### 3.2 Signature 3D Parkour Mechanics
1. **3D Wall-Run & Crisp Wall-Jump (Built-in Base Ability):**
   - **Wall-Run Trigger:** Airborne, horizontal speed `≥ 5.5 m/s`, side contact within `0.18 m` of any shaft wall (`|X|=15` or `|Z|=15`), `pillar`, or `wallrun` panel (`|normal.Y| < 0.2`), and camera looking within `65°` of the wall tangent (`AnimWallRunLeft` / `AnimWallRunRight`).
   - **Wall-Run Behavior:** Effective gravity drops to `0.28 × Gravity` (`7.28 m/s²`), downward velocity clamped to `vy ≥ -1.5 m/s`, tangential speed boosted to `13.2 m/s` (`14.5 m/s` on `wallrun` panels), `CameraRoll` banks `±11°` away from wall. Max single wall-run duration: `1.40 s` (resets on touching a different wall or landing).
   - **Wall-Jump (`Space` against any vertical wall/pillar — during Wall-Run, Wall-Climb, Ledge-Hang, or within `0.12 s` wall-coyote):** Crisp 3D kick launching upward at `vy = 11.8 m/s` (`2.68 m` height), outward kick `9.5 m/s` along `WallNormal`, and preserving `105%` tangential forward velocity (`AnimWallJump`). Brief `0.12 s` reattach lockout on the same normal prevents sticking to the same wall while allowing fluid chimney-jumping between opposing walls.
2. **Short-Duration Smooth Wall-Climb (`Arrampicata su superfici lisce`):**
   - **Trigger:** Facing directly into any smooth vertical wall, pillar, or block face (dot product between look direction and `-WallNormal` `≥ 0.65`) while holding **`W` (Forward) + `Space` (Jump)** OR sprinting straight into the wall while airborne, with `WallClimbStamina > 0`.
   - **Behavior (`AnimWallClimb`):** Player scrambles smoothly **vertically UP** the smooth wall (`WallClimbTimer` counts up against base **`WallClimbStamina = 0.85 s`**, upgradeable by *Artigli di Ferro* `+0.30 s`/stack and *Presa del Geco* `+0.65 s`). Upward climb velocity starts at **`+6.8 m/s`** and tapers smoothly down to `0 m/s` over the final `0.20 s` (giving ~`+3.8 m` vertical wall-scramble boost!), with subtle rapid alternating hand/foot camera bob.
   - **Chaining:** Reaching the top edge of the wall automatically transitions seamlessly into **Ledge-Grab / Mantle**; pressing **`Space`** mid-climb executes an immediate **Wall-Jump** kicking away + upward; stamina refills instantaneously upon touching solid ground.
3. **Ledge-Grab & Mantle / Vault (`Aggrapparsi ai bordi` — PEAK-Style Tactile Climb):**
   - **Automatic Ledge-Grab (`LedgeGrabbing = true`, `AnimLedgeHang`):** When airborne near the top edge of any platform, pillar, or ledge — where platform top `Y` sits within `[playerFeetY + 0.85 m, playerFeetY + 2.05 m]` (chest-to-overhead reach) and horizontal edge distance `≤ 0.58 m` with `≥ 1.90 m` headroom above the ledge — the player automatically catches and hangs cleanly onto `LedgePoint` facing `-LedgeNormal` (cancelling downward fall momentum and triggering a crisp tactile grip jiggle).
   - **Mantle / Vault (`MantleTimer`, `AnimLedgeMantle`):** Pressing **`Space` (Jump)** or holding **`W` (Forward)** while hanging (or arriving with strong upward momentum) immediately executes a smooth **`0.24 s` vault/pull-up arc** onto the ledge (`+0.40 m` inward), preserving `55%` sprint momentum and triggering an energetic upward `ViewJiggle` dip-and-lift!
   - **Drop or Kick-Off Options:** Pressing **`Ctrl` (Crouch)** cleanly releases the ledge to drop down (`0.20 s` re-grab cooldown); turning away from `LedgeNormal` and pressing **`Space`** kicks off into a full **Wall-Jump**!
4. **Crouch-Slide & Slide-Jump Momentum (`AnimSlide`):**
   - **Trigger:** Pressing `Ctrl` while grounded at horizontal speed `≥ 7.5 m/s` (or landing from a fall with `Ctrl` held).
   - **Behavior:** `EyeHeight` drops smoothly `1.60 m → 0.85 m`, grants an instant `+3.5 m/s` forward burst (capped at `15.5 m/s` flat, up to `18.0 m/s` down `ramp` slopes), friction drops to `10.5 m/s²`. Lasts up to `0.95 s` or until speed drops below `5.5 m/s`.
   - **Slide-Jump:** Pressing `Space` during a slide launches with `1.05 × JumpVel` and preserves `112%` of sprint speed!
5. **3D Grappling Hook (`Rampino` — Ultra Rare Item / Signature Tool, `AnimGrappleSwing`):**
   - **Activation:** `E` (when not facing an interactable within `2.8 m`) casts a 3D hook ray up to **`24.0 m`** along crosshair (with a forgiving `4°` aim-assist cone locking onto platforms, pillars, wall-run panels, enemies, or Boss weak cores).
   - **Physics:** Hybrid **reel-in + pendulum swing**: applies `42.0 m/s²` pull acceleration toward the anchor (max pull speed `26.0 m/s`) while `A/D` apply `14.0 m/s²` perpendicular swing force. Pressing `Space` or releasing near the anchor detaches with **`88%` velocity preservation + `+4.5 m/s` upward slingshot pop**. Hitting a normal enemy stuns it (`2.5 s`) and vaults the player `4.2 m` above it. Cooldown: `1.8 s` (resets on ground touch).
6. **3D Parachute Glide (`Paracadute`, `AnimParachute`) + Lava Thermal Updrafts:**
   - **Activation:** Hold `Space` while falling (`vy < -1.5 m/s`).
   - **Physics:** Caps downward velocity at **`-3.2 m/s`**, boosts air-strafe responsiveness by **`+120%`**, and reduces *Soffiatore* wind knockback by `60%`.
   - **Lava Thermal Updrafts:** When gliding within **`12.0 m`** above the rising lava plane, rising superheated air softens descent to **`-1.4 m/s`** (with shimmering upward amber particles). With the **Correnti Termiche** synergy (`paracadute` + `scudo_termico`), thermal updrafts within `18.0 m` actively lift the player **upward at `+5.2 m/s`**!

### 3.3 Jiggle Physics (Spring-Damper Secondary Motion)
Every interactive object, weapon, bounce surface, enemy, and character silhouette uses a lightweight, deterministic **3D/1D Damped Harmonic Oscillator** (`JiggleSpring` / `JiggleSpring1D`) integrated via semi-implicit Euler at `dt = 1/60 s`:

$$\mathbf{a}_t = -k \cdot \mathbf{x}_t - c \cdot \mathbf{v}_t, \qquad \mathbf{v}_{t+\Delta t} = \mathbf{v}_t + \mathbf{a}_t \Delta t, \qquad \mathbf{x}_{t+\Delta t} = \text{clamp}(\mathbf{x}_t + \mathbf{v}_{t+\Delta t}\Delta t,\; \|\mathbf{x}\| \le d_{\max})$$

where natural frequency $\omega_0 = \sqrt{k}$ and damping ratio $\zeta = \frac{c}{2\sqrt{k}}$ (underdamped $\zeta \in [0.22, 0.55]$ produces lively, juicy bounce without instability; stability guaranteed since $k\Delta t^2 < 0.15$).

| Element / Target | Spring Type | Stiffness `k` | Damping `c` | Damping Ratio `ζ` | `maxDisplacement` | Driven Impulses & Visual Effect |
|---|---|---:|---:|---:|---:|---|
| **FP Weapon / Hand Sway & Recoil** (`WeaponJiggle`) | 3D (`JiggleSpring`) | `180.0` | `14.0` | `0.52` | `0.18 m` | Mouse look lag, stride bob, landing dip (`-Y`), ranged recoil kick (`-Z/+Y`), melee swing follow-through. |
| **FP Camera Landing & Impact Dip** (`ViewJiggle`) | 3D (`JiggleSpring`) | `145.0` | `13.5` | `0.56` | `0.24 m` | Hard landing dip (`-0.25 * impactVy`), mantle pop, explosion shake, knockback flinch. |
| **Bounce / Jelly Platforms & Landing Wobble** (`Platform3D.Jiggle`) | 1D (`JiggleSpring1D`) | `220.0` | `7.5` | `0.25` | `0.42 m` | Compresses down on player landing and oscillates with juicy squash-stretch (`scaleY = 1 + pos`, `scaleXZ = 1 - 0.5*pos`); standard slabs use subtle `k=280, c=18, max=0.10 m`. |
| **Enemy Core / Crest Squash & Knockback** (`Enemy3D.Jiggle`) | 3D (`JiggleSpring`) | `160.0` | `8.0` | `0.32` | `0.38 m` | Squashes/stretches on bullet hit, melee strike, charge wind-up, and mid-air knockback tumble; Bosses use heavier `k=110, c=7.0, max=0.55 m`. |
| **Parkour Idol Tassels / Totem Bob** (`ParkourIdol.BobJiggle`) | 3D (`JiggleSpring`) | `75.0` | `4.2` | `0.24` | `0.35 m` | Gentle idle sway + dramatic energetic ring/tassel whip when activated by the player. |
| **Slot Machine Lever & Reel Settle** (`SlotMachine.LeverJiggle`) | 1D (`JiggleSpring1D`) | `190.0` | `6.8` | `0.25` | `0.45 rad` | Lever snaps down on spin and rebounds with springy mechanical snap; reels overshoot slightly on lock. |
| **Loot Chest Lid Pop & Squash** (`LootChest.LidJiggle`) | 1D (`JiggleSpring1D`) | `150.0` | `6.2` | `0.25` | `0.40 m` | Chest squashes before popping open; lid bounces open with buoyant elasticity. |
| **3rd-Person Cape / Scarf & Head Bob** (`Player3D.BodyJiggle`) | 3D (`JiggleSpring`) | `120.0` | `7.5` | `0.34` | `0.36 m` | Trailing velocity lag on cape/scarf polygons, landing squash-stretch on stylized torso, jump elongation. |

### 3.4 Stylish Procedural Parkour Humanoid Animations (`ParkourAnimState`)
To make 3rd-person parkour (`V`) feel fluid, readable, and acrobatic on low-spec hardware without skeletal mesh assets, `Player3D` exposes explicit procedural animation state (`ParkourAnimState`, `AnimTime`, `FlipAngle`, `LeanAngle`, `CameraRoll`) driving a **12-part Articulated Minimalist 3D Runner** (Head + glowing visor, Torso, Upper/Lower Left & Right Arms, Upper/Lower Left & Right Legs, Held Weapon, and a 2-segment Jiggle Scarf/Cape):

| # | State ID (`ParkourAnimState`) | Pose & Articulated Limb Motion | `FlipAngle` / `LeanAngle` / `CameraRoll` |
|---|---|---|---|
| 1 | `AnimIdle` | Relaxed athletic stance, subtle breathing torso rise (`0.03 m`, `1.8 Hz`), gentle scarf sway. | Lean `0°`, Roll `0°` |
| 2 | `AnimRun` | Crisp opposing arm/leg sinusoidal swing (`8.5 rad/s`), bent knees & elbows, subtle forward torso pitch. | Lean `+8°` fwd, Roll `±1.5°` |
| 3 | `AnimSprint` | Aggressive deep parkour sprint (`13.5 rad/s`), wide arm pump, high knee drive, trailing scarf streams back. | Lean `+18°` fwd, Roll `±2.5°` |
| 4 | `AnimJump` | One knee tucked high, trailing leg extended down, arms driving upward in explosive launch silhouette. | Lean `+6°`, upward stretch |
| 5 | `AnimDoubleJumpFlip` | Stylish tucked **360° forward parkour front-flip** (`FlipAngle: 0 → 2π` over `0.42 s`) with knees pulled to chest! | `FlipAngle` full `360°` tuck |
| 6 | `AnimFall` | Arms splayed slightly for balance, legs pedaling/readying for landing absorption, scarf fluttering straight up. | Lean `-6°` back |
| 7 | `AnimSlide` | Low baseball/parkour knee-slide: torso leaned far back (`-42°`), lead leg extended straight forward, trailing leg tucked, off-hand skimming ground with sparks! | Lean `-42°` back, `EyeHeight = 0.85 m` |
| 8 | `AnimWallRunLeft` | Body canted `26°` away from left wall, rapid high-cadence stride along wall plane, inner arm balancing near wall. | Lean `+26°` right, `CameraRoll = +11°` |
| 9 | `AnimWallRunRight` | Mirror of left wall-run: body canted `26°` away from right wall, rapid stride, outer arm extended for balance. | Lean `-26°` left, `CameraRoll = -11°` |
| 10 | `AnimWallClimb` | Upright wall-scramble: rapid alternating upward arm-reaches & high-stepping kicks (`18 rad/s`) climbing straight up the smooth wall face! | Lean `-8°` into wall, vertical scramble bob |
| 11 | `AnimWallJump` | Explosive diagonal twist-kick off the wall: push-off leg fully extended, opposite knee driving up & away. | Twist yaw kick, brief roll snap |
| 12 | `AnimLedgeHang` | Both hands locked onto `LedgePoint`, arms extended overhead, torso dangling flush against wall with gentle pendulum sway. | Lean `0°`, gentle leg dangle |
| 13 | `AnimLedgeMantle` | Crisp two-beat parkour vault (`0.24 s`): elbows drive down pushing torso above ledge, lead knee plants up onto surface, smooth spring pop to standing! | Forward vault lean `+28° → 0°` |
| 14 | `AnimGrappleSwing` | One arm locked outstretched along taut grapple tether line, body tilted along velocity vector like a high-speed pendulum swing. | Dynamic swing bank along vel |
| 15 | `AnimParachute` | Both arms raised gripping twin glowing low-poly canopy risers overhead; legs relaxed & tilted toward strafe input. | Canopy pitch/bank `±14°` |
| 16 | `AnimMeleeSlash` | Upper-body rotational cleave (`120°` torso twist) overlaid smoothly onto lower-body run/jump pose so combat never interrupts parkour! | Torso twist overlay + weapon trail |
| 17 | `AnimBounceFlip` | Joyful high-altitude **aerial backflip / twist** (`FlipAngle: 0 → -2π` over `0.55 s`) triggered on `bounce` pad launches! | `FlipAngle` `-360°` aerial arc |

### 3.5 Guaranteed 3D Climbability Constraints & BFS Validator
Every floor (`1..100`) is generated from deterministic sub-seed `hash(runSeed, floor)` and **mathematically guaranteed climbable with base stats (0 items, no sprint required)**:
1. **Start Deck (`Y = 0.0 m`):** Centered `10 m × 10 m` safe spawn platform (`X, Z ∈ [-5, +5]`).
2. **Exit Platform (`Y = 98.5 m`):** `6 m × 6 m` summit deck holding the glowing **Exit Portal** (`Radius = 1.8 m`).
3. **3D Spiral / Zigzag Spine Generation (`Y = 0 → 98.5 m`):**
   - Vertical step between consecutive spine platforms: **`Δy ∈ [1.4 m, 2.2 m]`** (maximum `2.2 m` is **`76.9%`** of base `2.86 m` jump — and with **Ledge-Grab & Mantle** plus **Wall-Climb**, errors up to `1.1 m` still recover effortlessly!).
   - Maximum safe 3D horizontal edge-to-edge gap `Δxz_safe(Δy)` (computed strictly from **base WalkSpeed = 8.5 m/s** with a `0.72` safety margin):
     $$\Delta xz_{\text{safe}}(\Delta y) = 0.72 \cdot v_{\text{walk}} \cdot \left(t_{\text{apex}} + \sqrt{\frac{2 \cdot (H_{\text{jump}} - \Delta y)}{g}}\right)$$
     - At `Δy = 2.2 m`: **`Δxz_safe = 4.25 m`** (walking) — sprinting players (`12.0 m/s`) can even skip platforms!
     - At `Δy = 1.4 m`: **`Δxz_safe = 4.92 m`**.
   - Spine platform footprints: `4.5×4.5 m` early floors, tapering smoothly to minimum `2.8×2.8 m` on Floors 81–100, kept strictly inside shaft bounds `X, Z ∈ [-14.2, +14.2]`.
   - **3D Headroom Clearance:** No solid block or underside of another platform may intrude within `2.6 m` vertically above any spine platform's surface.
   - **Wall-Run, Wall-Climb & Bounce Express Shortcuts (Optional Fast Lanes):** Every 12–18 m vertically, place optional `wallrun` panels, smooth climbable pillars, `ramp` chains, or `bounce` pads along the shaft perimeter allowing skilled parkour players to skip 2–3 spine platforms at high speed.
   - **Side-Route Alcoves:** `2–3` branch decks per floor for Loot Chests, Coin stashes, the Slot Machine, and the Parkour Idol — each verified reachable from and back to the spine.
4. **3D BFS Reachability Validator (Unit-Test Gate):**
   - Construct directed reachability graph over all non-crumbling solid platforms (moving platforms evaluated at worst-case or guaranteed periodic alignment).
   - Edge `A → B` exists iff `0 < B.topY - A.topY <= 2.2 m` (or `B.topY <= A.topY`) AND 3D horizontal AABB edge-to-edge distance `distXZ(A, B) <= Δxz_safe(max(0, B.topY - A.topY))`.
   - Run BFS from `StartDeck` to `ExitPlatform`. If unreachable, increment deterministic nonce and regenerate (unit tests verify 100/100 floors pass on first or second try).

---

## 4. Rising Lava Mechanics

Molten lava spans the entire `30 m × 30 m` shaft cross-section (`Y = lavaY`) with animated flat-shaded magma waves, rising ember particles, and dynamic upward orange underglow:

- **Initial Position:** `lavaY = -4.0 m` (glows ominously beneath the start deck).
- **Grace Period:** `max(2.5, 4.5 - 0.5 * floor((floor - 1) / 20))` seconds (`4.5 s` F1–20 → `2.5 s` F81–100).
- **Base Rise Speed:**
  $$v_{\text{lava}}(\text{floor}) = 1.30 + 1.80 \cdot \left(\frac{\text{floor} - 1}{99}\right)^{0.92}\text{ m/s}$$
  - Floor 1: `1.30 m/s` (~77 s) | Floor 50: `2.26 m/s` (~44 s) | Floor 100: `3.10 m/s` (~32 s).
- **Dynamic Catch-Up:** If `player.Y - lavaY > 26.0 m`, lava speeds up by `1.45×` smoothly until gap `≤ 20.0 m`.
- **Boss Floor Lava Rule:** On Boss Floors (`20, 40, 60, 80, 100`), lava rises slowly (`0.40×`) up to a **Boss Arena Cap (`Y = 6.0 m`)** so falling off the arena is still lethal, without ever flooding the boss battle platforms — except during *Leviatano d'Ossidiana*'s temporary **Lava Surge (`+10 to +16 m`)** and *L'Architetto*'s **Phase 3 Vertical Chase**!
- **Lava Contact:** Triggers *Scudo Termico* (launch `+15 m` + `1.5 s` invulnerability, 1/floor) → else *Cuore della Fenice* (push lava `-18 m`, revive full HP, 1/run) → else **Instant Elimination**.

---

## 5. Roguelike Items, Monete (Coins), Loot Chests, Slot Machine & Parkour Idols

### 5.1 Monete (Coins) Economy
Spinning faceted gold octagonal coins (`CoinDrop`) with `1.8 m` base magnetic pickup radius:
- **Platform & Side-Route Coins:** `12–22` coins placed along optimal parkour lines and risky branch ledges per floor (`5–10` coins per coin cluster, scaling `+1` per 10 floors).
- **Enemy Coin Drops:** Killing an enemy bursts `BaseCoins × (1 + 0.04 × (floor - 1))` coins straight into the air with jiggle bounce (`10–24` base → `45–110` late game).
- **Lava Ring-Out Bonus (`RING-OUT! +50%`):** Knocking any enemy into the lava auto-credits **`1.5×`** its coin drop directly to the player with a celebratory audio chime!
- **Boss Coin Shower:** Defeating a Boss awards `250` (F20), `450` (F40), `700` (F60), `950` (F80), `1,200` (F100) Monete.

### 5.2 Loot Chests (Casse del Tesoro)
- **Spawning:** `1` guaranteed Loot Chest per floor + `50%` chance for a 2nd Chest on a risky side ledge. Milestone floors (`10, 30, 50, 70, 90`) add a gilded **Cassa d'Oro** (`Raro+` guaranteed). Boss kills spawn a **Cassa del Boss** (`Super Raro+` F20/F40, `Ultra Raro` F60/F80).
- **Interaction:** Approach within `2.8 m` and press `E` → `LidJiggle` bursts open, showering rarity-colored particles and granting **1 Item** (or a Weapon/Upgrade if rolled on the `15%` weapon slot).
- **Zone Rarity Drop Rates:**

| Zone (Floors) | Comune (`#B0BEC5`) | Non Comune (`#4CAF50`) | Raro (`#2196F3`) | Super Raro (`#9C27B0`) | Ultra Raro (`#FFB300`) |
|---|---:|---:|---:|---:|---:|
| **Zone 1 (1–20)** | 50% | 29% | 14% | 5% | 2% |
| **Zone 2 (21–40)** | 38% | 31% | 19% | 8% | 4% |
| **Zone 3 (41–60)** | 26% | 29% | 24% | 14% | 7% |
| **Zone 4 (61–80)** | 16% | 25% | 27% | 20% | 12% |
| **Zone 5 (81–100)** | 10% | 19% | 28% | 25% | 18% |

*Luck Formula:* Total Luck `L ∈ [0.0, 1.50]` scales weights before normalization: `Rare *= (1 + 0.5L)`, `SuperRare *= (1 + 0.9L)`, `UltraRare *= (1 + 1.3L)`, `Common *= max(0.25, 1 - 0.6L)`.

### 5.3 Slot Machine della Torre (RNG Bet Altar)
A chunky, glowing minimalist 3D shrine with 3 faceted spinning reels and a spring-loaded side lever (`LeverJiggle`), spawned on a safe alcove platform (`100%` on even floors, `50%` on odd floors; up to `5` spins per machine while lava rises!).
- **Controls:** Face the Slot Machine within `3.2 m` → press **`Q` or `Mouse Wheel`** to cycle the **5 exact bet tiers**, press **`E`** to pull the lever and spin!
- **Spin Sequence (`1.15 s`):** Coins deduct immediately, lever pulls down with spring rebound, 3 reels spin rapidly and lock sequentially (`0.45 s`, `0.78 s`, `1.10 s`) with rising harmonic synth ticks, culminating in a rarity light pillar, Italian toast, and immediate item grant!
- **Exact 5 Bet Tier Probability Tables:**

| Bet Tier (Monete) | Comune | Non Comune | Raro | Super Raro | Ultra Raro | Role in Run Economy |
|---:|---:|---:|---:|---:|---:|---|
| **`10`** | **62%** | **25%** | 9% | 3% | 1% | Early-floor cheap filler & common stat stacking |
| **`50`** | 15% | **48%** | **26%** | 8% | 3% | Mid-early power spikes & movement upgrades |
| **`100`** | 0% | 14% | **48%** | **28%** | 10% | Reliable Rare / Super Rare build engine |
| **`200`** | 0% | 0% | 18% | **54%** | **28%** | High-roller build accelerator after Boss 1–2 |
| **`1000`** | 0% | 0% | 0% | 30% | **70%** | **JACKPOT TIER** — massive Ultra Rare payoff! |

*(Luck `L` shifts probability mass upward inside each tier's non-zero rarities; on the `1000` tier, max Luck pushes Ultra Raro up to `85%`!)*

### 5.4 Idoli del Parkour (Parkour Idols — High-Risk Stat Totems)
Floating 3D monolithic obelisks adorned with swinging jiggle charms (`BobJiggle`), spawned on `~75%` of floors on optional side ledges (1 use per idol).
- **Interaction:** Press **`E`** within `2.8 m` → `0.45 s` mystical chime & aura burst → permanently modifies the run's `IdolModifier` with **1 randomly rolled Buff (60% weight)** or **Debuff (40% weight)** (Luck increases Buff chance up to `70% / 30%`).
- **12 Concrete Idol Outcomes (Italian Feedback & Exact Deltas):**

| # | Polarity | Italian Title | Exact Stat Effect | Toast Color |
|---|---|---|---|---|
| 1 | **BUFF** | **Benedizione del Salto** | `+15% Altezza Salto` | Emerald `#4CAF50` |
| 2 | **BUFF** | **Passo del Vento** | `+18% Velocità di Movimento` | Emerald `#4CAF50` |
| 3 | **BUFF** | **Leggerezza Astrale** | `-15% Gravità` | Cyan `#38BDF8` |
| 4 | **BUFF** | **Furia Cinetica** | `+25% Danno Armi & +20% Spinta` | Gold `#FACC15` |
| 5 | **BUFF** | **Radici di Granito** | `+20% Resistenza al Contraccolpo` | Emerald `#4CAF50` |
| 6 | **BUFF** | **Sguardo della Fortuna** | `+50% Fortuna (Casse e Slot)` | Gold `#FACC15` |
| 7 | **BUFF** | **Piuma d'Ascesa** | `+1 Salto Aereo Extra` | Cyan `#38BDF8` |
| 8 | **DEBUFF** | **Catene di Piombo** | `-10% Altezza Salto` | Crimson `#EF4444` |
| 9 | **DEBUFF** | **Sabbie Mobili** | `-12% Velocità di Movimento` | Crimson `#EF4444` |
| 10 | **DEBUFF** | **Peso della Torre** | `+15% Gravità` | Crimson `#EF4444` |
| 11 | **DEBUFF** | **Lama Smussata** | `-15% Danno Armi` | Crimson `#EF4444` |
| 12 | **DEBUFF** | **Furia Magmatica** | `Lava +15% più veloce` | Orange-Red `#F97316` |

*Physics Safety Floor:* Cumulative Idol Debuffs are clamped (`JumpMult ≥ 0.85×`, `SpeedMult ≥ 0.82×`, `GravityMult ≤ 1.25×`, `DamageMult ≥ 0.65×`) so bad RNG creates real tension without ever making a floor physically impossible.

### 5.5 Collectible Roguelike Item Catalog (26 Items across 5 Tiers)

| Tier | Code ID | Italian Name | Effect (per stack) |
|---|---|---|---|
| **Comune** | `stivali_leggeri` | **Stivali Leggeri** | `+4%` velocità di corsa e sprint |
| **Comune** | `molle_di_rame` | **Molle di Rame** | `+3.5%` altezza salto |
| **Comune** | `guanti_ruvidi` | **Guanti Ruvidi** | `+10%` durata wall-run & `+5%` spinta wall-jump |
| **Comune** | `zavorra_stabile` | **Zavorra Stabile** | `+8%` resistenza al contraccolpo |
| **Comune** | `piuma_di_passero` | **Piuma di Passero** | `-5%` gravità in caduta |
| **Comune** | `talismano_fortuna` | **Talismano di Rame** | `+6%` Fortuna & `+10%` Monete trovate |
| **Comune** | `munizioni_cinetiche` | **Munizioni Cinetiche** | `+10%` danno armi & `+8%` spinta nemici |
| **Non Comune** | `molle_d_acciaio` | **Molle d'Acciaio** | `+7%` altezza salto & `+12%` rimbalzo su bounce/stomp |
| **Non Comune** | `calzari_del_vento` | **Calzari del Vento** | `+9%` velocità & `+18%` accelerazione aerea/slide |
| **Non Comune** | `artigli_di_ferro` | **Artigli di Ferro** | `+12%` spinta wall-jump, `+0.30 s` stamina arrampicata (`WallClimbStamina`) & velocità mantle `+35%` |
| **Non Comune** | `corazza_di_bronzo` | **Corazza di Bronzo** | `+20 HP max`, `+15%` resistenza contraccolpo |
| **Non Comune** | `bussola_d_oro` | **Bussola d'Oro** | Indicatori HUD 3D per Casse/Slot/Portale + `+12%` Fortuna |
| **Non Comune** | `caricatore_rapido` | **Caricatore Rapido** | `+14%` cadenza di fuoco e velocità attacco corpo a corpo |
| **Raro** | `doppio_salto` | **Ali di Mercurio** | `+1` salto aereo (`0.94×` altezza, max 3 extra) |
| **Raro** | `scatto_aereo` | **Scatto Aereo** | `Shift` in aria: scatto 3D `6.5 m` in `0.15 s` (cd `1.6 s`, `-20%` per stack) |
| **Raro** | `presa_magnetica` | **Presa del Geco** | Wall-run senza perdita di quota (`vy ≥ 0`) + `+0.65 s` stamina arrampicata (`WallClimbStamina`) |
| **Raro** | `ancora_di_piombo` | **Cuore di Roccia** | `+35%` resistenza contraccolpo & `+25%` danno da impatto/stomp |
| **Raro** | `calamita_reliquie` | **Calamita di Babele** | Attira Monete entro `7.5 m` (`+2.5 m`/stack) & `+15%` Monete |
| **Super Raro** | `scudo_termico` | **Scudo Termico** | `1/piano`: la lava ti salva lanciandoti `+15 m` + `1.5 s` invulnerabilità |
| **Super Raro** | `onda_d_urto` | **Onda Repulsiva** | Ogni `6.0 s` (o auto-difesa) onda 3D `6.0 m` che stordisce nemici (`3 s`) e devia colpi |
| **Super Raro** | `cronometro_sabbia` | **Clessidra di Babele** | Lava `-22%` più lenta (cap `-45%`) & `+1.5 s` grazia per piano |
| **Super Raro** | `stivali_razzo` | **Propulsori a Vapore** | Tieni `Spazio` a mezz'aria (dopo i salti): spinta verticale `0.65 s` (`+6.5 m`) |
| **Ultra Raro** | `rampino` | **Rampino** | `E`: aggancio 3D fino a `24 m`, pendolo + fionda ad alta velocità (`1.8 s` cd) |
| **Ultra Raro** | `paracadute` | **Paracadute** | Tieni `Spazio` in caduta: planata controllata `-3.2 m/s`, `+120%` air-strafe, updraft lava |
| **Ultra Raro** | `teletrasporto_lampo` | **Lampo di Babele** | `Q`: teletrasporto istantaneo `10.0 m` lungo la visuale + `0.30 s` invulnerabilità (`4.0 s` cd) |
| **Ultra Raro** | `ali_di_icaro` | **Ali di Icaro** | `3` battiti d'ali aerei (`+3.8 m` ciascuno) + immunità totale ai venti dei *Soffiatori* e del *Serafino* |
| **Ultra Raro** | `fenice_di_cenere` | **Cuore della Fenice** | `1/corsa`: previene la morte (lava o HP=0), cura `100%`, abbassa lava `-18 m`, stordisce nemici `5 s` |

*(Duplicate Protection on Ultra Rare: owning all 5 turns extra Ultra Rare rolls into **Corona di Babele**: `+10%` velocità, `+8%` salto, `+20%` danno armi.)*

### 5.6 Eight 3D Item Synergies
| # | Synergy ID | Italian Name | Required Items | 3D Mechanical Combo |
|---|---|---|---|---|
| 1 | `fionda_del_cielo` | **Fionda del Cielo** | `rampino` + `paracadute` | Opening `paracadute` within `0.40 s` of grapple release converts launch momentum into a `1.45×` horizontal turbo-glide with `0.15×` gravity for `1.3 s`. |
| 2 | `arpione_fulminante` | **Arpione Fulminante** | `rampino` + `scatto_aereo` | Air-dashing during or right after a grapple boosts impulse by `1.35×` and instantly resets grapple cooldown on landing/wall-touch. |
| 3 | `gancio_d_urto` | **Gancio d'Urto** | `rampino` + `onda_d_urto` | Grappling an enemy or surface within `4.0 m` of enemies emits a free `6.5 m` repulsor blast (`45` dmg + `18 m/s` lava-knockback + `3.5 s` stun). |
| 4 | `correnti_termiche` | **Correnti Termiche** | `paracadute` + `scudo_termico` | Gliding within `18.0 m` of lava triggers a glowing thermal updraft lifting the player **upward at `+5.2 m/s`**. |
| 5 | `volo_a_reazione` | **Volo a Reazione** | `paracadute` + `stivali_razzo` | While gliding, thruster fuel drains `45%` slower and adds `+35%` forward jet thrust. |
| 6 | `passi_nell_etere` | **Passi nell'Etere** | `doppio_salto` + `teletrasporto_lampo` | Blinking restores `+1` air-jump charge and grants `0.45 s` knockback & damage immunity. |
| 7 | `sfondamento_sismico` | **Sfondamento Sismico** | `ancora_di_piombo` + `molle_d_acciaio` | High-velocity landing (`> 10 m/s` fall) or melee slam emits a `5.0 m` shockwave (`50` dmg, heavy knockback) and resets `scatto_aereo`. |
| 8 | `tempo_congelato` | **Tempo Congelato** | `cronometro_sabbia` + `fenice_di_cenere` | Extra `-10%` lava speed (up to `-45%` cap); Phoenix revive freezes lava completely (`0 m/s`) for `6.0 s`. |

---

## 6. Weapons & Combat (Single Player Now, Multiplayer-Ready)

### 6.1 Dual-Weapon Loadout
Every climber always wields **1 Ranged Weapon** (Slot `1`) and **1 Melee Weapon** (Slot `2`):
- **`Left-Click`**: Fires the active weapon (defaults to Ranged; swings Melee if Slot `2` is selected).
- **`Right-Click`**: Instant **Quick Melee Strike** (swings equipped Melee weapon with zero swap delay — ideal for knocking charging enemies off platforms mid-jump!).
- **`1` / `2`**: Switch primary hand between Ranged and Melee (visual weapon model swaps with spring pop).
- **Player Health:** `100 Base HP` (regenerates `25 HP` on entering each new Floor; lava remains instant-lethal unless saved by *Scudo Termico* / *Cuore della Fenice*).

### 6.2 Three Melee Weapons (Corto Raggio)
| Code ID | Italian Name | Damage | Rate (swings/s) | Reach / Arc | Knockback Impulse | Special Trait |
|---|---|---:|---:|---|---|---|
| `melee_kinetic_staff` | **Bastone Cinetico** *(Starter)* | `32` | `1.85` | `3.2 m` / `75°` | `14.0 m/s` (`+4.0` up) | Reliable horizontal punt for knocking grounded foes into lava. |
| `melee_impact_hammer` | **Martello d'Urto** | `78` | `0.90` | `3.6 m` / `100°` + `2.5 m` AoE | `24.0 m/s` (`+6.5` up) | Shatters *Guardia Scudo* front shield; heavy camera & enemy jiggle impact! |
| `melee_swift_blade` | **Lama Rapida** | `24` | `3.60` | `2.8 m` / `65°` | `8.0 m/s` (`+2.0` up) | `+8%` sprint carry while slashing; slashes **deflect enemy bolts** back at `1.5×` dmg! |

### 6.3 Three Ranged Weapons (A Distanza)
| Code ID | Italian Name | Damage | Rate (shots/s) | Proj. Speed / Range | Knockback Impulse | Special Trait |
|---|---|---:|---:|---|---|---|
| `ranged_pulse_pistol` | **Pistola a Impulsi** *(Starter)* | `22` | `4.20` | `58 m/s` / `55 m` | `7.5 m/s` | Zero spread, crisp cyan plasma bolts; dependable vs flying enemies. |
| `ranged_babel_crossbow` | **Balestra di Babele** | `88` | `1.10` | `85 m/s` / `80 m` | `19.0 m/s` | High-velocity piercing rail-bolt (pierces 1 enemy), `1.5×` weakpoint crit! |
| `ranged_shard_shotgun` | **Fucile a Frammenti** | `16 × 6` (`96`) | `1.35` | `48 m/s` / `24 m` | `3.8 × 6` (`22.8 m/s`) | `7.5°` 6-shard crystal cone; devastating point-blank knockback into lava! |

### 6.4 Weapon Drops & Tier Progression
- Non-starter weapons drop from dedicated **Piedistalli d'Armi** (guaranteed on Floors `5, 15, 25, 35, 50, 70`) and `15%` of Loot Chests.
- Picking up an already-owned weapon upgrades it (**`Lv. 1 → Lv. 5`**: `+15%` damage & `+8%` knockback per level, visibly intensifying its accent glow).

### 6.5 Multiplayer-Ready Architecture
Built single-player first, engineered cleanly for future Co-op / Competitive Climb multiplayer:
- **Identity & Ownership:** `Player3D.ID` (`PlayerID`) and `TeamID`; every `Projectile3D`, melee strike, coin pickup, and kill credit carries `OwnerID`.
- **Decoupled Input Contract:** Simulation consumes pure `InputState3D` structs (never reads hardware directly inside `physics` or `enemies`).
- **Authoritative Event Stream:** Damage, knockback vectors, jiggle impulses, boss phase shifts, and slot rolls emit deterministic state deltas ready for server-authoritative sync + client-side prediction.

---

## 7. Grounded & Flying 3D Enemies (6 Archetypes)

All enemies scale cleanly with floor depth:
$$\text{EnemyHP}(\text{floor}) = \text{BaseHP} \cdot \left(1 + 0.045 \cdot (\text{floor} - 1)\right)$$
All enemies have full 3D velocity + knockback physics — blasting an enemy off a ledge into `lavaY` triggers an instant **RING-OUT kill (`+50%` Monete)**!

| # | Category | Italian Name | Code ID | Unlock | Base HP | Base Coins | 3D Silhouette & Behavior | Attack & Knockback |
|---|---|---|---|---|---:|---:|---|---|
| 1 | **Grounded** | **Spintore** | `EnemyCharger` | Floor 1+ | `55` | `10` | Crimson angular ram with glowing horn crest. Patrols platforms; within `10 m`: `0.45 s` crouch flash, then charges at `13.0 m/s`. | `14` dmg + `15.0 m/s` outward knockback |
| 2 | **Grounded** | **Martello** | `EnemyCrusher` | Floor 21+ | `110` | `18` | Heavy amber-slate boxy juggernaut. Leaps/slams (`0.60 s` wind-up) emitting a `4.2 m` 3D shockwave ring. | `22` dmg + `16.0 m/s` radial knockback |
| 3 | **Grounded** | **Guardia Scudo** | `EnemyBulwark` | Floor 31+ | `135` | `22` | Broad metallic sentinel with glowing front hexagonal energy shield (`75%` frontal ranged reduction; broken by *Martello d'Urto* or flanked). | `18` dmg + `18.5 m/s` shield-bash knockback |
| 4 | **Flying** | **Soffiatore** | `EnemyWindImp` | Floor 11+ | `45` | `12` | Hovering cyan diamond imp with bobbing wing-fins. Telegraphs `0.55 s` wind ring, blasts `8.0 m` 3D gust cone. | `8` dmg + `16.0 m/s` pushing/downward wind |
| 5 | **Flying** | **Balestriere Aereo** | `EnemyDrone` | Floor 26+ | `65` | `15` | Twin-ring hovering crimson drone. Tracks player with `0.75 s` red laser (`locks final 0.20 s`), fires `24 m/s` repulsor bolt. | `16` dmg + `14.0 m/s` knockback (`-4.5 m/s` down bias) |
| 6 | **Flying** | **Vortice** | `EnemyWraith` | Floor 51+ | `95` | `24` | Floating violet octahedron near vertical chokepoints. `0.70 s` implosion telegraph → `1.5 s` `6.5 m` gravity well (`+18 m/s²` down pull, `-35%` air speed). | `12` dmg/pulse + heavy downward drag |

**Spawn Rules:** Zero enemies below `Y = 12.0 m` (clean launch); total enemy count per floor = `min(14, 3 + floor(floor / 8))` with roughly `55%` Grounded / `45%` Flying mix once flying foes unlock.

---

## 8. Scaling Tower Bosses (5 Distinct Encounters)

Bosses appear every 20 floors (**Floors 20, 40, 60, 80, and 100**) inside custom 3D arenas. The Exit Portal at `Y = 98.5 m` displays a crimson barrier (`PORTALE BLOCCATO — SCONFIGGI IL BOSS`) until the Boss falls. Every Boss features a dedicated top-center **Italian Boss Health Bar**, phase transitions, dynamic jiggle deformation, and a completely distinct parkour + combat style:

| Floor | Italian Name | Code ID | Level / HP | Arena Layout | Moveset & Parkour Counterplay | Defeat Rewards |
|---|---|---|---|---|---|---|
| **20** | **Colosso di Pietra** | `BossStoneColossus` | Lv. 20 / `900 HP` | Multi-tiered sandstone arena (`Y = 12–40 m`) with `6` destructible/crumbling stone pillars & outer bounce pads. | **Ground Bruiser:** 1) Expanding shockwave rings (jump/double-jump over); 2) Telegraphed bull-charge slam (bait into a pillar to stun `3.0 s` and expose glowing crimson back core for `2.0×` crit!); 3) Arced boulder toss. | `250` Monete + **Super Raro** Chest + Portal Unlock |
| **40** | **Serafino dei Venti** | `BossWindSeraph` | Lv. 40 / `1,650 HP` | Open airy vertical sanctuary (`Y = 15–65 m`) with ring-arranged floating platforms, `4` wall-run columns, and `4` bounce pads. | **Aerial Tempest:** 1) Sweeping tornado gusts trying to blow player off ledges into lava; 2) Expanding horizontal air-rings (duck/slide or jump); 3) High-speed dive swoop. **Counterplay:** Wall-run columns, bounce pads, grapple-slingshot, and ranged tracking. | `450` Monete + **Super Raro** Chest + Portal Unlock |
| **60** | **Forgiatore Meccanico** | `BossClockworkForger` | Lv. 60 / `2,600 HP` | Central rotating forge tower (`Y = 16–58 m`) ringed by `moving` iron platforms, `wallrun` steel panels, and heated crumbling decks. | **Artillery Engineer:** 1) Dual rotating laser/bolt turrets (jump or duck beneath beams); 2) Summons `2` *Balestrieri Aerei* drones; 3) Rotary shield phase at 60% & 30% HP — flank via moving platforms to hit unshielded glowing vents. | `700` Monete + **Ultra Raro** Chest + Portal Unlock |
| **80** | **Leviatano d'Ossidiana** | `BossObsidianLeviathan` | Lv. 80 / `3,800 HP` | Deep volcanic caldera shaft (`Y = 10–78 m`) with staggered obsidian spires, ice bridges, and high perimeter ledges. | **Magma Apex Predator:** 1) **Ondata di Lava (Lava Surge)** temporarily raises `LavaPulseOffset` by `+12 to +16 m` for `6.0 s` (forcing rapid upward parkour!); 2) Wall-to-wall predatory leaps; 3) Meteor boulder shower with glowing ground shadow circles. | `950` Monete + **Ultra Raro** Chest + Portal Unlock |
| **100** | **L'Architetto di Babele** | `BossBabelArchitect` | Lv. 100 / `5,500 HP` | **La Vetta di Babele** — radiant marble-and-gold monolithic spire spanning the full `100 m` height. | **3-Phase Final Boss:** <br>• *Fase 1 (100–66%):* Summons floating geometry, fires precision prism beams + melee shock-lances.<br>• *Fase 2 (66–33%):* **Inversioni di Gravità** alternating low-G (`0.55×`) & heavy-G (`1.35×`) pulses with rotating wall-run rings.<br>• *Fase 3 (33–0%):* **Inseguimento Verticale** — shatters the lower deck and ascends the final `60 m` as lava surges; climb summoned stairs, grapple, and shatter the Architect's exposed golden core to unlock **La Corona di Babele**! | `1,200` Monete + **VITTORIA!** (Floor 100 Crown Portal) |

> **Post-1.0 Expansion Note (*Modalità Infinita / Corsa ai Boss*):** Because floor generation, enemy HP (`1 + 0.045*(N-1)`), lava speed, and boss scaling are purely formulaic over `floor N`, continuing past Floor 100 (`Piano 101+` cycling biomes & scaled bosses every 20 floors) or launching a 5-Boss Rush mode requires zero architectural changes.

---

## 9. Ergonomic 3D Controls & Italian UI / HUD Specification

### 9.1 Controls (Keyboard + Mouse)
| Action | Primary Input | Notes |
|---|---|---|
| **Move (Forward / Back / Strafe)** | `W` `A` `S` `D` | Camera-relative horizontal 3D movement |
| **Camera Look / Aim** | `Mouse` | Captured pointer during play; smooth sensitivity |
| **Jump / Wall-Jump / Double-Jump / Wall-Climb / Vault** | `Space` | Tap to jump / wall-jump / air-jump / vault from ledge; **hold `W` + `Space` against a smooth wall** for short **Wall-Climb**; **hold while falling** for *Paracadute* / *Propulsori* |
| **Sprint / Air-Dash** | `Left-Shift` | Hold on ground to Sprint (`12.0 m/s`, or sprint into wall to Wall-Climb); press mid-air for *Scatto Aereo* (when owned) |
| **Crouch / Crouch-Slide / Ledge Drop** | `Ctrl` | Crouch stationary; press while running/landing to **Crouch-Slide**; press while hanging to drop cleanly from a ledge |
| **Primary Fire / Attack** | `Left-Click` | Fires active weapon (Ranged by default) |
| **Quick Melee Bash / Alt-Attack** | `Right-Click` | Instant melee swing with equipped Melee weapon |
| **Switch Active Weapon Slot** | `1` / `2` | `1` = Ranged (*A Distanza*), `2` = Melee (*Corto Raggio*) |
| **Grapple / Context Interact** | `E` | Opens Chests, spins Slot Machine, invokes Parkour Idol within `2.8–3.2 m`; otherwise fires *Rampino* (when owned) |
| **Cycle Slot Bet / Blink Teleport** | `Q` / `Mouse Wheel` | When facing a Slot Machine: cycles bet tier **`10 / 50 / 100 / 200 / 1000`**. Otherwise `Q` triggers *Lampo di Babele* (when owned) |
| **Toggle 1st / 3rd Person Camera** | `V` | Smoothly switches between First-Person and Third-Person view |
| **Pause / Menu** | `P` / `Esc` | Releases mouse cursor and opens Italian Pause Menu |
| **Quick Restart** | `R` | Instant new run from Game Over / Victory (or Pause) |
| **Mute / Unmute Audio** | `M` | Toggles procedural synth SFX & ambient lava rumble |

### 9.2 Italian HUD & Diegetic Prompts
- **Center Crosshair & Parkour Arc:** Minimalist crisp reticle (`+` dot) that dynamically expands with spread/movement, flashes white/gold on hit/crit, turns **cyan ring** when a *Rampino* anchor is within `24 m`, displays a compact curved **Arrampicata (`WallClimbStamina`) bar** beside the reticle while wall-climbing, and shows directional crimson damage arcs when hit.
- **Contextual Interaction / Parkour Prompt (Lower-Center above Crosshair):**
  - Ledge Hang: `[SPAZIO / W] Scavalca  |  [CTRL] Lascia`
  - Chest: `[E] Apri Cassa`
  - Slot Machine: `[E] Gira Slot — Puntata: {bet} Monete  |  [Q / Rotella] Cambia (10/50/100/200/1000)`
  - Parkour Idol: `[E] Invoca Idolo del Parkour (Buff o Malus Casuale)`
- **Top-Left Panel:**
  - `PIANO {N} / 100 — {Nome Bioma}`
  - `ALTITUDINE: {globalAlt} m / 10.000 m`
  - `MONETE: {coins}` (gold coin icon, pops with bounce on gain)
  - `LAVA: -{dist} m` (pulsing crimson alert + subtle bottom screen vignette when `< 10 m`; `GRAZIA: {t}s` during grace period)
- **Top-Center (Boss Floors Only):**
  - `LV.{level} — {Nome Boss}  [FASE {phase}]` with wide segmented crimson-gold HP bar.
- **Right-Side Vertical Altitude Gauge:**
  - Compact vertical strip (`0 m → 100 m`) marking player altitude, lava rise level, unopened Chests/Slot/Idol dots, and Exit Portal icon (`🔒` on Boss Floors until unlocked).
- **Bottom-Left Panel (Vitals & Active Abilities):**
  - Crisp `HP: {hp} / {maxHP}` bar + `CAM: 1ª / 3ª [V]` badge.
  - Active ability cooldown chips: `[SHIFT] Scatto`, `[E] Rampino`, `[SPAZIO] Paracadute`, `[Q] Lampo`, `Scudo Termico`.
- **Bottom-Right Panel (Weapons, Inventory & Modifiers):**
  - Equipped **Ranged `[1]`** and **Melee `[2]`** badges (with upgrade level `Lv.{n}`).
  - Compact rarity-bordered item icons, active Synergy counter (`SINERGIE: {n}`), and active **Idol Modifier** pills (e.g., `+15% Salto`, `-12% Vel`).
- **Dynamic Italian Toasts & Banners:**
  - Floor Entry: `PIANO {N} — {Nome Bioma}`
  - Item / Slot Win: `[{Rarità}] {Nome Oggetto} — {Effetto}`
  - Synergy: `✦ SINERGIA ATTIVATA: {Nome Sinergia}! ✦`
  - Parkour Idol: `▲ IDOLO BENEVOLO: {Effetto}` or `▼ MALEDIZIONE DELL'IDOLO: {Effetto}`
  - Lava Kill: `RING-OUT! +{bonus} Monete`
- **Screens (100% Italian):**
  - **Menu Principale (`THE BABEL TOWER`):** Subtitle `Parkour 3D Roguelike — Scala i 100 Piani`, buttons `Nuova Partita`, `Comandi`, `Esci`, best record `Record: Piano {bestFloor} ({bestAlt} m)`.
  - **Pausa (`PAUSA`):** `Riprendi`, `Ricomincia`, `Comandi`, `Audio: ON/OFF (M)`, `Visuale: 1ª/3ª Persona (V)`, `Menu Principale`.
  - **Game Over (`CADUTO NELLA TORRE` / `ELIMINATO DALLA LAVA`):** Displays `Piano Raggiunto`, `Altitudine Massima`, `Nemici Sconfitti`, `Boss Abbattuti`, `Monete Raccolte`, `Oggetti & Sinergie`, `Tempo`, buttons `Riprova (R)`, `Menu Principale`.
  - **Vittoria (`LA VETTA DI BABELE — 10.000 m!`):** Full victory telemetry, run seed, `Nuova Partita`, `Menu Principale`.

---

## 10. Procedural Audio Feedback (Synthesized Zero-Asset SFX)
All audio is synthesized cleanly in pure Go (`44.1 kHz` PCM waveforms) with zero external audio files:
- **Parkour:** Crisp jump sweep (`220 → 520 Hz`), wall-run rhythmic footstep taps, slide filtered noise hiss, ledge-mantle thump, bounce pad elastic spring boing (`180 → 640 Hz` harmonic wobble), parachute soft fabric billow, grapple metallic zip + anchor clank.
- **Weapons & Combat:** Pulse pistol crisp laser zap, crossbow resonant rail-twang, shard shotgun punchy layered crack, melee staff/hammer/blade whoosh + metallic impact thud, shield-block clang, **RING-OUT** bright coin-cascade chord.
- **RNG & Shrines:** Coin pickup bright crystalline chime (pitch climbs on rapid streaks), Chest spring pop + rarity arpeggio, **Slot Machine** mechanical lever pull + rapid reel-tick clicks + suspenseful reel locks + golden jackpot fanfare (`1000` tier / Ultra Rare), **Parkour Idol** mystical bell chord (ascending major for Buff, eerie descending tritone for Debuff).
- **Bosses & Lava:** Deep low-pass lava rumble scaling when `< 14 m`, Boss telegraph horns/roars, shockwave bass drop, and triumphant orchestral synth fanfare on Boss defeat & Portal unlock.
