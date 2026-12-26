package model

import "image/color"

// FloorRoom3D represents one discrete 100m vertical 3D shaft floor of The Babel Tower.
type FloorRoom3D struct {
	Floor          int
	Biome          BiomeType
	IsBossFloor    bool
	Seed           int64
	HalfWidth      float64 // default RoomHalfWidth (24m -> 48m × 48m)
	Height         float64 // default RoomHeight (100m)
	SpawnPos       Vec3
	ExitPortal     ExitPortal3D
	Platforms      []Platform3D
	Obstacles      []Obstacle3D
	Items          []ItemDrop3D
	Coins          []CoinDrop
	Chests         []LootChest
	SlotMachines   []SlotMachine
	Idols          []ParkourIdol
	Enemies        []Enemy3D
	Boss           *Boss3D // non-nil on BossFloors (20, 40, 60, 80, 100)
	Projectiles    []Projectile3D
	LavaY          float64
	LavaSpeed      float64
	LavaGraceTimer float64
	ElapsedTime    float64
}

// EffectiveLavaY returns the current lava height including any active boss lava surge offset.
func (r *FloorRoom3D) EffectiveLavaY() float64 {
	if r == nil {
		return BaseLavaStartY
	}
	y := r.LavaY
	if r.Boss != nil && r.Boss.Active {
		y += r.Boss.LavaPulseOffset
	}
	return y
}

// Camera3D holds the 3D perspective camera transform, FOV, roll, 1st/3rd person blend, and jiggle/shake state.
type Camera3D struct {
	Pos             Vec3
	Yaw             float64
	Pitch           float64
	Roll            float64 // radians (wall-run tilt & slide lean)
	FOVDeg          float64
	Near            float64
	Far             float64
	ThirdPerson     bool
	Blend           float64 // 0.0 = 1st-person, 1.0 = 3rd-person (smoothly interpolated)
	ThirdPersonDist float64 // effective follow distance after shaft/platform collision pull-in
	ShakeTime       float64
	ShakeMag        float64
	Jiggle          JiggleSpring
}

// DefaultCamera3D returns a camera initialized with standard perspective settings.
func DefaultCamera3D() Camera3D {
	return Camera3D{
		FOVDeg:          DefaultFOVDeg,
		Near:            NearPlane,
		Far:             FarPlane,
		ThirdPersonDist: ThirdPersonDist,
		Jiggle:          NewJiggleSpring(200.0, 16.0, 0.35),
	}
}

// Particle3D is a lightweight 3D particle rendered as a flat billboard/diamond quad.
type Particle3D struct {
	Pos      Vec3
	Vel      Vec3
	Size     float64 // meters
	Color    color.RGBA
	Life     float64
	MaxLife  float64
	Gravity  float64
	Additive bool
}

// DamageNumber3D is a floating 3D world-space combat feedback popup.
type DamageNumber3D struct {
	Pos     Vec3
	Vel     Vec3
	Text    string
	Color   color.RGBA
	Life    float64
	MaxLife float64
	Crit    bool
}

// RunStats3D records metrics for the current roguelike run and session bests.
type RunStats3D struct {
	FloorsCleared       int
	MaxAltitudeMeters   float64
	TotalItemsCollected int
	CoinsEarned         int
	CoinsSpent          int
	EnemiesKilled       int
	BossesDefeated      int
	ChestsOpened        int
	SlotsSpun           int
	IdolsActivated      int
	SynergiesUnlocked   int
	RunTimeSeconds      float64
	Seed                int64
	DeathCauseIT        string
	BestFloor           int
	BestAltitudeMeters  float64
}

// GameState3D is the single source of truth shared across simulation, 3D rendering, and audio.
type GameState3D struct {
	Phase           GamePhase
	MenuScreen      MenuScreen
	MenuHoveredBtn  int
	QuitRequested   bool
	FloorNumber     int
	Room            *FloorRoom3D
	Player          Player3D
	RemotePlayers   []Player3D // multiplayer-ready peer players
	Camera          Camera3D
	Particles       []Particle3D
	DamageNumbers   []DamageNumber3D
	SoundQueue      []SoundEvent
	Notifications   []Notification
	Stats           RunStats3D
	TransitionTimer float64
	InteractPrompt  string // contextual HUD prompt when aiming/near an interactable
	Muted           bool
	DebugMode       bool
	TickCount       uint64
	NextEntityID    int
}

// AllocID returns a monotonically increasing entity ID unique within the run.
func (g *GameState3D) AllocID() int {
	g.NextEntityID++
	return g.NextEntityID
}

// QueueSound appends a non-spatial sound event for internal/audio to consume.
func (g *GameState3D) QueueSound(t SoundEventType) {
	g.SoundQueue = append(g.SoundQueue, SoundEvent{Type: t, Volume: 1.0, Pitch: 1.0})
}

// QueueSoundAt appends a 3D spatialized sound event with custom volume and pitch.
func (g *GameState3D) QueueSoundAt(t SoundEventType, pos Vec3, volume, pitch float64) {
	if volume <= 0 {
		volume = 1.0
	}
	if pitch <= 0 {
		pitch = 1.0
	}
	g.SoundQueue = append(g.SoundQueue, SoundEvent{
		Type:    t,
		Volume:  volume,
		Pitch:   pitch,
		Pos:     pos,
		Spatial: true,
	})
}

// AddNotification pushes a toast message for the HUD.
func (g *GameState3D) AddNotification(n Notification) {
	if n.MaxTimer <= 0 {
		n.MaxTimer = 3.2
	}
	if n.Timer <= 0 {
		n.Timer = n.MaxTimer
	}
	g.Notifications = append(g.Notifications, n)
}

// SpawnParticle adds a 3D particle while capping total active particles for low-spec performance.
func (g *GameState3D) SpawnParticle(p Particle3D) {
	const maxParticles = 320
	if len(g.Particles) >= maxParticles {
		g.Particles = g.Particles[1:]
	}
	g.Particles = append(g.Particles, p)
}

// SpawnDamageNumber adds a floating world-space damage/status number.
func (g *GameState3D) SpawnDamageNumber(dn DamageNumber3D) {
	if dn.MaxLife <= 0 {
		dn.MaxLife = 0.85
	}
	if dn.Life <= 0 {
		dn.Life = dn.MaxLife
	}
	const maxNumbers = 48
	if len(g.DamageNumbers) >= maxNumbers {
		g.DamageNumbers = g.DamageNumbers[1:]
	}
	g.DamageNumbers = append(g.DamageNumbers, dn)
}

// TriggerShake triggers a brief camera shake effect.
func (g *GameState3D) TriggerShake(duration, magnitude float64) {
	if magnitude > g.Camera.ShakeMag || duration > g.Camera.ShakeTime {
		g.Camera.ShakeTime = duration
		g.Camera.ShakeMag = magnitude
	}
}

// CurrentAltitudeMeters returns the player's absolute height in the 10,000m tower.
func (g *GameState3D) CurrentAltitudeMeters() float64 {
	if g.Room == nil || g.FloorNumber < 1 {
		return 0
	}
	localM := Clamp(g.Player.Pos.Y, 0, RoomHeight)
	return float64(g.FloorNumber-1)*RoomHeight + localM
}
