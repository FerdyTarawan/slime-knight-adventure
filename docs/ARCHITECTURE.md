# Slime Knight Adventure — Technical & Asset Architecture

> **Language:** Go  
> **Game Library:** Ebitengine (`github.com/hajimehoshi/ebiten/v2`)  
> **Logical Resolution:** `480×270` (16:9 pixel art)  
> **Art Pipeline:** Placeholder pixel art (Milestone 1) -> **Aseprite** PNG + JSON exports

---

## 1. Display & Viewport Layout (`480×270`)

Using `480×270` as the Ebitengine `Layout()` resolution guarantees crisp pixel-perfect scaling on modern 16:9 monitors (`2x = 960×540`, `3x = 1440×810`, `4x = 1920×1080`) while keeping CPU raycasting fast at 60 FPS.

### Screen Regions (Exploration Mode)
```text
+--------------------------------------------------+ 0
| +-----------------------------+ +--------------+ |
| |                             | |   AUTO-MAP   | |
| |     3D RAYCAST VIEWPORT     | |  (132×132)   | |
| |         (320×192)           | +--------------+ |
| |                             | | DANGER / FLR | |
| |                             | |   (132×54)   | |
| +-----------------------------+ +--------------+ |
| +----------------------------------------------+ |
| |  PARTY BAR (4 Slimes: Row, HP/MP, Essence)   | |
| |  / System Dialogue Overlay  (464×62)         | |
| +----------------------------------------------+ |
+--------------------------------------------------+ 270
0                                                 480
```
- **Raycast Viewport:** `320×192` (~61,440 pixels per frame). Rendering walls, floor, ceiling, fog, and billboard sprites into a pre-allocated `[]byte` RGBA pixel buffer and uploading once per frame via `ebiten.Image.WritePixels()` easily runs at 60 FPS in pure Go with zero per-frame heap allocations.
- **UI / HUD:** Drawn directly onto the `480×270` screen using Ebitengine's 2D sprites and pixel font rendering.

---

## 2. Go Package Structure

```text
slime-knight-adv/
├── cmd/
│   └── game/
│       └── main.go              # Entry point, window config, Ebitengine loop
├── internal/
│   ├── app/                     # Top-level Game struct & concrete scenes (Explore, Combat, Hub)
│   ├── assets/                  # Texture/sprite loader (procedural placeholders + Aseprite PNG/JSON loader)
│   ├── audio/                   # Audio service (WAV files from assets/audio/ + procedural synth placeholders)
│   ├── camera/                  # Grid-locked position/facing + smooth step/turn tweening (pure Go)
│   ├── combat/                  # (M2) Turn resolver, weakness/break engine, System Override (pure Go)
│   ├── dungeon/                 # Grid map, tiles, doors, shortcuts, auto-map state, FOE AI (pure Go)
│   ├── events/                  # Typed synchronous Event Bus for decoupled reactions (pure Go)
│   ├── hub/                     # (M3) Slime Village & System Shrine scenes
│   ├── input/                   # Logical action mapping via ebitengine-input
│   ├── party/                   # (M2) 4-slime party, front/back rows, jobs, skill trees, Essences (pure Go)
│   ├── raycast/                 # Pure-Go CPU raycaster (walls, floor/ceiling, fog, tint, billboards, Z-buffer)
│   ├── scene/                   # Scene interface and Manager state machine
│   ├── tween/                   # Lightweight easing & angle-interpolation helpers (pure Go)
│   └── ui/                      # Custom pixel UI widgets, Auto-Map renderer, System HUD
├── assets/
│   ├── embed.go                 # go:embed entry point for maps, sprites, and audio
│   ├── audio/                   # Optional WAV SFX files replacing procedural placeholders
│   ├── maps/                    # JSON dungeon floor definitions (e.g., stratum1_f1.json)
│   ├── data/                    # (M2+) JSON definitions for jobs, skills, enemies, essences
│   └── sprites/                 # Future Aseprite-exported PNGs & JSON sprite metadata
├── docs/
│   ├── GDD.md
│   └── ARCHITECTURE.md
├── mise.toml
└── go.mod
```

---

## 3. Raycaster & Smooth Step-Based Camera Design

### Smooth Grid-Locked Camera (`internal/camera`)
Even though gameplay is strictly **step-based** on integer grid coordinates `(GridX, GridY)` and 4 cardinal directions (`N, E, S, W`), the camera tracks interpolated floating-point render values `(PosX, PosY, Angle)`:
- **On Move Input (`W/S/A/D` or Arrow keys):**
  1. Check collision on target tile `(GridX + dx, GridY + dy)`.
  2. If walkable: update logical `(GridX, GridY)`, advance turn counter (triggering FOE step + Danger Meter), and start a short ease-out tween (`~0.16s`) from old `(PosX, PosY)` to new `(GridX + 0.5, GridY + 0.5)`.
  3. If blocked: play a subtle "bump" camera nudge (`~0.08s`) without advancing the turn.
- **On Turn Input (`Q/E` or Left/Right):**
  1. Rotate logical facing ±90° and tween `Angle` over `~0.14s` (does not consume a step/FOE turn).
- **Input Buffering:** Queue the next move/turn if pressed near the end of an active tween so exploration feels snappy and responsive.

### Raycaster Pipeline (`internal/raycast`)
1. **Floor & Ceiling Casting:** Row-by-row horizontal scanline projection from horizon outward using floor/ceiling texture IDs per tile (or per stratum default), sampling `32×32` or `64×64` textures.
2. **Wall Casting (DDA):** One ray per viewport column (`320` rays). Computes perpendicular wall distance (avoiding fisheye), stores distance in `zBuffer[320]`, and samples wall texture columns.
3. **Distance Fog & Dynamic Tinting:** Every shaded pixel blends toward the stratum's `FogColor` based on `clamp(dist / MaxFogDist, 0, 1)`, plus a subtle global `AmbientTint` for smooth whimsical-to-dark transitions or System alerts.
4. **Billboard Sprites (FOEs, Chests, Props):** Sort visible entities back-to-front by distance, project into screen space, clip against `zBuffer[x]`, skip transparent pixels (`alpha == 0`), and apply the same distance fog.

---

## 4. Data-Driven Map & Asset Pipeline (Aseprite-Ready)

### Dungeon Floor JSON Schema (`assets/maps/stratum1_f1.json`)
Keeping floors in human-readable JSON makes editing and adding strata fast:
```json
{
  "id": "stratum1_f1",
  "name": "Overgrown Root-Caverns B1F",
  "stratum": 1,
  "width": 12,
  "height": 12,
  "theme": {
    "fogColor": [18, 34, 30],
    "fogMaxDist": 5.5,
    "ambientTint": [235, 255, 245],
    "defaultFloorTex": "moss_floor",
    "defaultCeilingTex": "root_ceiling"
  },
  "playerStart": { "x": 1, "y": 1, "dir": "E" },
  "tiles": [
    "############",
    "#....#.....#",
    "#.##.#.###.#"
  ],
  "tileLegend": {
    "#": { "type": "wall", "wallTex": "moss_stone" },
    ".": { "type": "floor" },
    "D": { "type": "door", "wallTex": "wood_door" },
    "S": { "type": "shortcut", "oneWayDir": "E" },
    ">": { "type": "stairs_down" }
  },
  "foes": [
    {
      "id": "foe_root_stalker_1",
      "sprite": "foe_root_stalker",
      "x": 6,
      "y": 5,
      "patrol": [[6,5], [6,6], [6,7], [6,6]]
    }
  ]
}
```

### Aseprite-Ready Asset Abstraction (`internal/assets`)
All textures and sprites are requested by string ID (e.g., `"moss_stone"`, `"foe_root_stalker"`), never hardcoded to pixel generators:
- **Milestone 1:** `assets.Registry` checks `assets/sprites/<id>.png` (embedded via `go:embed` or loaded from disk). If the PNG doesn't exist yet, it automatically falls back to a clean **procedural pixel-art generator** (`32×32` textures with brick/moss/root patterns and crisp placeholder FOE sprites).
- **Aseprite Integration (Later):**
  - Export static tiles (`32×32` or `64×64`) as PNGs directly into `assets/sprites/` with matching IDs -> they automatically replace the placeholders with zero code changes.
  - For animated sprites (slime idle/attack, FOE bobbing, combat VFX), support **Aseprite JSON Hash/Array sprite sheets** (`aseprite -b hero.aseprite --sheet hero.png --data hero.json`) via a lightweight parser in `internal/assets/aseprite.go`.

---

## 5. Codebase Standards & Library Stack

### Architecture Approach: Idiomatic Go (No ECS)
This game uses a **headless-core simulation** with idiomatic Go composition and small consumer-defined interfaces rather than an ECS framework. Step-based grid movement, turn-based RPG combat, and multi-step menus stay clearer, easier to debug, and easier to refactor as structured domain packages.

### Strict Dependency Rule
The following core packages must have **zero `ebiten` imports** so simulation logic remains fast to test and completely decoupled from presentation:
- `internal/dungeon`
- `internal/camera`
- `internal/events`
- `internal/tween`
- `internal/raycast`
- *(M2+)* `internal/combat`, `internal/party`

### Library Stack
| Area | Choice | Notes |
| :--- | :--- | :--- |
| **Game Loop & 2D** | `github.com/hajimehoshi/ebiten/v2` | Windowing, rendering, pixel buffer upload |
| **Input Mapping** | `github.com/quasilyte/ebitengine-input` | Logical actions mapped to keyboard/gamepad |
| **Text Rendering** | Built-in `ebiten/v2/text/v2` | Crisp pixel font rendering (`basicfont.Face7x13` placeholder) |
| **UI & Tweening** | Custom `internal/ui` & `internal/tween` | Lightweight, cohesive `480×270` System aesthetic |
| **Aseprite (M4+)** | `github.com/SolarLune/goaseprite` | Deferred until real Aseprite sprite sheets are added |

### Engineering Conventions
- **Explicit Dependency Injection:** Pass dependencies (assets, event bus, RNG, input) via constructors—no hidden global singletons.
- **Deterministic RNG:** Inject `*math/rand/v2.Rand` into simulation packages that use randomness so tests are reproducible.
- **Quality Gates:** Table-driven unit tests for core logic, `mise run check` (`vet` + `test` with `-race`), and `mise run build`.

---

## 6. Milestone 1 Implementation Plan

When we start coding Milestone 1, we'll build it in clean, testable steps:
1. Initialize `go.mod` with Ebitengine v2 and `ebitengine-input`, plus `mise.toml` tasks.
2. Add embedded map data (`assets/maps/stratum1_f1.json`) and `assets/embed.go`.
3. Implement pure-Go core packages (`internal/events`, `internal/tween`, `internal/dungeon`, `internal/camera`) with unit tests.
4. Implement `internal/assets` (`32×32` procedural pixel-art placeholders with Aseprite-ready ID lookup) and `internal/raycast`.
5. Implement `internal/input`, `internal/scene`, `internal/ui`, `internal/app`, and `cmd/game/main.go`.
6. Verify with `mise run check`, `mise run build`, and confirm zero `ebiten` imports in headless-core packages.
