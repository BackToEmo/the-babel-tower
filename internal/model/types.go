package model

import "image/color"

// Rarity defines the 5 collectible item rarity tiers.
type Rarity int

const (
	RarityCommon Rarity = iota
	RarityUncommon
	RarityRare
	RaritySuperRare
	RarityUltraRare
)

func (r Rarity) String() string {
	switch r {
	case RarityCommon:
		return "Comune"
	case RarityUncommon:
		return "Non Comune"
	case RarityRare:
		return "Raro"
	case RaritySuperRare:
		return "Super Raro"
	case RarityUltraRare:
		return "Ultra Raro"
	default:
		return "Sconosciuto"
	}
}

func (r Rarity) Color() color.RGBA {
	switch r {
	case RarityCommon:
		return color.RGBA{R: 210, G: 215, B: 225, A: 255}
	case RarityUncommon:
		return color.RGBA{R: 72, G: 220, B: 118, A: 255}
	case RarityRare:
		return color.RGBA{R: 68, G: 160, B: 255, A: 255}
	case RaritySuperRare:
		return color.RGBA{R: 192, G: 96, B: 255, A: 255}
	case RarityUltraRare:
		return color.RGBA{R: 255, G: 198, B: 46, A: 255}
	default:
		return color.RGBA{R: 255, G: 255, B: 255, A: 255}
	}
}

// BiomeType identifies the 5 minimalist 3D visual zones across the 100 floors.
type BiomeType int

const (
	BiomeStoneFoundations BiomeType = iota // Floors 1-20
	BiomeHangingGardens                    // Floors 21-40
	BiomeClockworkFoundry                  // Floors 41-60
	BiomeObsidianSpire                     // Floors 61-80
	BiomeCelestialCrown                    // Floors 81-100
)

// BiomeForFloor maps a 1-based floor number (1..100) to its biome.
func BiomeForFloor(floor int) BiomeType {
	switch {
	case floor <= 20:
		return BiomeStoneFoundations
	case floor <= 40:
		return BiomeHangingGardens
	case floor <= 60:
		return BiomeClockworkFoundry
	case floor <= 80:
		return BiomeObsidianSpire
	default:
		return BiomeCelestialCrown
	}
}

func (b BiomeType) NameIT() string {
	switch b {
	case BiomeStoneFoundations:
		return "Fondamenta di Pietra"
	case BiomeHangingGardens:
		return "Giardini Pensili"
	case BiomeClockworkFoundry:
		return "Fonderia Meccanica"
	case BiomeObsidianSpire:
		return "Guglia d'Ossidiana"
	case BiomeCelestialCrown:
		return "Corona Celeste"
	default:
		return "Torre di Babele"
	}
}

// BiomePalette provides flat-shaded minimalist colors for the 3D renderer.
type BiomePalette struct {
	FogColor      color.RGBA
	WallColor     color.RGBA
	PlatformColor color.RGBA
	AccentColor   color.RGBA
	LavaColor     color.RGBA
}

// Palette returns the SUPERHOT/PEAK-inspired crisp flat-shaded palette for the biome.
func (b BiomeType) Palette() BiomePalette {
	switch b {
	case BiomeStoneFoundations:
		return BiomePalette{
			FogColor:      color.RGBA{R: 224, G: 222, B: 218, A: 255},
			WallColor:     color.RGBA{R: 192, G: 188, B: 182, A: 255},
			PlatformColor: color.RGBA{R: 238, G: 235, B: 230, A: 255},
			AccentColor:   color.RGBA{R: 235, G: 78, B: 48, A: 255},
			LavaColor:     color.RGBA{R: 255, G: 92, B: 28, A: 255},
		}
	case BiomeHangingGardens:
		return BiomePalette{
			FogColor:      color.RGBA{R: 208, G: 226, B: 218, A: 255},
			WallColor:     color.RGBA{R: 162, G: 184, B: 172, A: 255},
			PlatformColor: color.RGBA{R: 226, G: 236, B: 224, A: 255},
			AccentColor:   color.RGBA{R: 54, G: 188, B: 122, A: 255},
			LavaColor:     color.RGBA{R: 255, G: 102, B: 32, A: 255},
		}
	case BiomeClockworkFoundry:
		return BiomePalette{
			FogColor:      color.RGBA{R: 186, G: 174, B: 162, A: 255},
			WallColor:     color.RGBA{R: 136, G: 126, B: 118, A: 255},
			PlatformColor: color.RGBA{R: 214, G: 196, B: 170, A: 255},
			AccentColor:   color.RGBA{R: 232, G: 158, B: 44, A: 255},
			LavaColor:     color.RGBA{R: 255, G: 84, B: 20, A: 255},
		}
	case BiomeObsidianSpire:
		return BiomePalette{
			FogColor:      color.RGBA{R: 46, G: 38, B: 58, A: 255},
			WallColor:     color.RGBA{R: 58, G: 50, B: 74, A: 255},
			PlatformColor: color.RGBA{R: 92, G: 82, B: 116, A: 255},
			AccentColor:   color.RGBA{R: 210, G: 68, B: 255, A: 255},
			LavaColor:     color.RGBA{R: 255, G: 62, B: 46, A: 255},
		}
	case BiomeCelestialCrown:
		return BiomePalette{
			FogColor:      color.RGBA{R: 228, G: 236, B: 248, A: 255},
			WallColor:     color.RGBA{R: 204, G: 214, B: 234, A: 255},
			PlatformColor: color.RGBA{R: 246, G: 244, B: 236, A: 255},
			AccentColor:   color.RGBA{R: 245, G: 194, B: 56, A: 255},
			LavaColor:     color.RGBA{R: 255, G: 124, B: 42, A: 255},
		}
	default:
		return BiomeStoneFoundations.Palette()
	}
}

// BossType identifies the 5 apex bosses stationed every 20 floors.
type BossType int

const (
	BossNone              BossType = iota
	BossStoneColossus              // Floor 20
	BossWindSeraph                 // Floor 40
	BossClockworkForger            // Floor 60
	BossObsidianLeviathan          // Floor 80
	BossBabelArchitect             // Floor 100
)

// IsBossFloor reports whether floor is one of the 5 boss floors (20, 40, 60, 80, 100).
func IsBossFloor(floor int) bool {
	return BossTypeForFloor(floor) != BossNone
}

// BossTypeForFloor returns the boss assigned to floor, or BossNone for regular floors.
func BossTypeForFloor(floor int) BossType {
	switch floor {
	case 20:
		return BossStoneColossus
	case 40:
		return BossWindSeraph
	case 60:
		return BossClockworkForger
	case 80:
		return BossObsidianLeviathan
	case 100:
		return BossBabelArchitect
	default:
		return BossNone
	}
}

func (b BossType) NameIT() string {
	switch b {
	case BossStoneColossus:
		return "Colosso di Pietra"
	case BossWindSeraph:
		return "Serafino del Vento"
	case BossClockworkForger:
		return "Forgiatore Meccanico"
	case BossObsidianLeviathan:
		return "Leviatano d'Ossidiana"
	case BossBabelArchitect:
		return "Architetto di Babele"
	default:
		return ""
	}
}

func (b BossType) TitleIT() string {
	switch b {
	case BossStoneColossus:
		return "Custode delle Fondamenta"
	case BossWindSeraph:
		return "Signore dei Giardini Pensili"
	case BossClockworkForger:
		return "Cuore della Fonderia"
	case BossObsidianLeviathan:
		return "Flagello della Guglia"
	case BossBabelArchitect:
		return "Sovrano della Corona Celeste"
	default:
		return ""
	}
}

// GamePhase represents the top-level state machine of the game.
type GamePhase int

const (
	PhaseTitle GamePhase = iota
	PhasePlaying
	PhaseFloorTransition
	PhasePaused
	PhaseGameOver
	PhaseVictory
)

// MenuScreen identifies the active sub-screen on the modern Home Page and Pause menus.
type MenuScreen int

const (
	MenuMain MenuScreen = iota
	MenuControls
	MenuCompendium
)

// InputState3D captures per-tick 3D FPS/TPS keyboard and mouse inputs in a platform-neutral struct.
type InputState3D struct {
	MoveForward         float64 // -1 (S) .. +1 (W)
	MoveRight           float64 // -1 (A) .. +1 (D)
	LookDeltaX          float64 // yaw delta (radians)
	LookDeltaY          float64 // pitch delta (radians)
	MouseX              float64 // cursor X in logical screen coordinates
	MouseY              float64 // cursor Y in logical screen coordinates
	MouseLeftPressed    bool    // edge-triggered left click for menu UI
	MouseLeftHeld       bool    // held left click for menu UI
	JumpPressed         bool    // edge-triggered Space
	JumpHeld            bool    // held Space (parachute / jetpack)
	SprintHeld          bool    // Shift
	DashPressed         bool    // Left Shift / Q / double-tap
	CrouchHeld          bool    // Ctrl / C (slide when sprinting)
	PrimaryFireHeld     bool    // Left-Click held
	PrimaryFirePressed  bool    // Left-Click edge
	MeleePressed        bool    // F / V / Right-Click when melee active
	GrapplePressed      bool    // Right-Click / G
	GrappleHeld         bool
	InteractPressed     bool // E (Slot Machine, Idol, Loot Chest)
	SwitchWeaponPressed bool // 1/2 / Tab / Q
	BetCycleDelta       int  // -1 or +1 to cycle Slot Machine bet tier
	ToggleCameraPressed bool // V / F5 (smooth 1st <-> 3rd person toggle)
	PausePressed        bool // Esc / P
	RestartPressed      bool // R
	ConfirmPressed      bool // Enter / Space on menus
	MutePressed         bool // M
}

// SoundEventType identifies procedural SFX cues emitted by simulation systems.
type SoundEventType int

const (
	SoundNone SoundEventType = iota
	SoundJump
	SoundDoubleJump
	SoundWallRunStep
	SoundWallClimbStep
	SoundWallJump
	SoundLedgeGrab
	SoundSlide
	SoundMantle
	SoundLand
	SoundDash
	SoundGrappleFire
	SoundGrappleAttach
	SoundParachuteOpen
	SoundJetpackThrust
	SoundBlink
	SoundWeaponRanged
	SoundWeaponMelee
	SoundWeaponHit
	SoundCoinPickup
	SoundChestOpen
	SoundSlotSpin
	SoundSlotWin
	SoundSlotJackpot
	SoundSlotLose
	SoundIdolBuff
	SoundIdolDebuff
	SoundItemPickupCommon
	SoundItemPickupRare
	SoundItemPickupUltra
	SoundSynergyUnlock
	SoundEnemyTelegraph
	SoundEnemyHit
	SoundEnemyDeath
	SoundEnemyStun
	SoundBossRoar
	SoundBossPhase
	SoundBossDefeat
	SoundBounce
	SoundCrumble
	SoundFloorClear
	SoundLavaDeath
	SoundVictory
	SoundShieldBreak
)

// SoundEvent is queued by gameplay systems and consumed by internal/audio.
type SoundEvent struct {
	Type    SoundEventType
	Volume  float64 // 0..1 (0 defaults to 1.0)
	Pitch   float64 // 0 defaults to 1.0
	Pos     Vec3    // world position if Spatial is true
	Spatial bool
}

// Notification is a transient on-screen toast (item pickup, synergy unlock, idol effect, boss banner).
type Notification struct {
	Title    string
	Subtitle string
	Color    color.RGBA
	Timer    float64
	MaxTimer float64
}
