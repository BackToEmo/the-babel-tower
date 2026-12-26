package model

import "math/rand"

// ItemRoller3D is the minimal RNG drop interface used by WorldGenerator3D to populate floors.
type ItemRoller3D interface {
	RollDrop(floor int, luck float64, minRarity Rarity, rng *rand.Rand) (ItemID, Rarity)
}

// WorldGenerator3D procedurally builds a guaranteed-climbable 100m 3D shaft floor
// including platforms, interactables (slots, idols, chests), coins, enemies, and boss arena.
// Implemented by internal/worldgen.
type WorldGenerator3D interface {
	GenerateFloor(floor int, seed int64, roller ItemRoller3D) *FloorRoom3D
}

// ItemSystem3D manages the 5-tier item catalog, 6 weapons, synergies, stat calculation,
// and RNG interactables (Slot Machine, Parkour Idol, Loot Chest).
// Implemented by internal/items.
type ItemSystem3D interface {
	ItemRoller3D
	Catalog() []ItemDef
	GetItem(id ItemID) (ItemDef, bool)
	Synergies() []SynergyDef
	GetSynergy(id SynergyID) (SynergyDef, bool)
	Weapons() []WeaponDef
	GetWeapon(id WeaponID) (WeaponDef, bool)
	ApplyPickup(player *Player3D, id ItemID) (newlyUnlocked []SynergyDef)
	RecalculateStats(player *Player3D)
	SpinSlotMachine(state *GameState3D, slot *SlotMachine, rng *rand.Rand)
	ActivateIdol(state *GameState3D, idol *ParkourIdol, rng *rand.Rand)
	OpenChest(state *GameState3D, chest *LootChest, rng *rand.Rand)
}

// PhysicsEngine3D advances 3D player parkour, weapons/projectiles, grapple, parachute,
// jetpack, interactables, pickups, rising lava, jiggle springs, and exit portal detection.
// Implemented by internal/physics.
type PhysicsEngine3D interface {
	Step(state *GameState3D, input InputState3D, items ItemSystem3D, rng *rand.Rand, dt float64) (reachedExit bool)
}

// EnemySystem3D updates all grounded and flying 3D enemies and enemy projectiles in FloorRoom3D.
// Implemented by internal/enemies.
type EnemySystem3D interface {
	Update(state *GameState3D, dt float64)
}

// BossSystem3D spawns and updates the 5 floor-milestone bosses (Floors 20, 40, 60, 80, 100).
// Implemented by internal/enemies.
type BossSystem3D interface {
	SpawnBossForFloor(floor int, seed int64) *Boss3D
	Update(state *GameState3D, dt float64)
}

// AudioPlayer consumes queued SoundEvents and renders procedural SFX and ambient audio.
// Implemented by internal/audio.
type AudioPlayer interface {
	ConsumeQueue(state *GameState3D, dt float64)
	SetMuted(muted bool)
	IsMuted() bool
}
