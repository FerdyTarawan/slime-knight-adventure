# Milestone Tracker

Living checklist of what's done and what's coming next for **Slime Knight Adventure**.

| Milestone | Focus | Status |
| :--- | :--- | :--- |
| **Milestone 1** | Exploration Prototype | Done |
| **Milestone 2** | Combat & Slime Core Loop | Done |
| **Milestone 3** | Slime Village Hub & Vertical Slice | Next |
| **Milestone 4+** | Art, Audio & Full Dungeon Strata | Planned |

---

## Milestone 1 — Exploration Prototype
**Status:** Done

- [x] Go + Ebitengine setup with a `480×270` pixel-art canvas (scales `2×` to `960×540`)
- [x] `mise.toml` task runner (`play`, `build`, `vet`, `test`, `check`)
- [x] Headless-core packages (`dungeon`, `camera`, `events`, `tween`, `raycast`) with zero `ebiten` imports and unit tests (`go test -race ./...`)
- [x] CPU raycaster with textured walls, floor, ceiling, distance fog, ambient tinting, and Z-buffered billboard FOEs
- [x] Smooth step-based camera tweening, wall bump nudge, and input buffering via `ebitengine-input`
- [x] `12×12` Stratum 1 JSON floor (`assets/maps/stratum1_f1.json`) with doors, one-way shortcut, stairs down, pure auto-map, and 1 patrolling FOE
- [x] Procedural `32×32` placeholder textures (automatically replaced by matching PNGs in `assets/sprites/`)
- [x] Procedural placeholder SFX (`step`, `turn`, `bump`, `shortcut`, `foe_alert`) with `M` mute toggle (automatically replaced by matching WAVs in `assets/audio/`)
- [x] `[SYSTEM]` HUD frame, live auto-map, compass/step status panel, and event-driven message bar

---

## Milestone 2 — Combat & Slime Core Loop
**Status:** Done

- [x] 4-slime party data model with Front / Back rows and starter jobs (**Bulwark**, **Striker**, **Weaver**, **Mender**)
- [x] Step-based Danger Meter and transition from exploration into combat (random encounters + FOE contact)
- [x] Pure-Go round-based combat engine with Elemental Weakness / Break / "1 More" bonus actions (once per slime per round)
- [x] 3 Stratum 1 enemies (*Moss Sporeling*, *Gloom Mite*, *Thorn Hopper*) plus the patrolling *Root Stalker* FOE battle
- [x] Slime Core Essence equipping via quick Field Party Menu (`Tab` / `I`), affinity shifts, stat bonuses, and enemy drops
- [x] Expandable, categorized `System Override` ultimates (*Luminous Lance*, *Aegis Protocol*, *Emergency Warp*)
- [x] Bottom 4-slime Party Strip + Danger Meter HUD and procedural combat SFX + Victory / Game Over retry flow

---

## Milestone 3 — Slime Village Hub & Vertical Slice
**Status:** Next

- [ ] Slime Village hub screen and navigation back/forth with the dungeon
- [ ] Guild roster (manage the protagonist + 3 recruitable/customizable villager slimes and formations)
- [ ] Dewdrop Inn (restore HP/MP and recharge `System Override`)
- [ ] System Shrine (branching evolutions, skill trees, and Essence purification)
- [ ] Multi-floor dungeon transitions via stairs, plus treasure chests and locked doors
- [ ] JSON save/load support
- [ ] Background music (BGM) support in `internal/audio`

---

## Milestone 4+ — Art, Audio & Full Dungeon Strata
**Status:** Planned

- [ ] Integrate `goaseprite` and swap placeholder art for custom Aseprite tiles and animated sprites
- [ ] Replace synthesized placeholder SFX with final `.wav`/`.ogg` audio assets
- [ ] Build Strata 2–4 (*Warped Sunken Ruins*, *Fractured Chaos Sanctum*, *The Premature Core*) with distinct fog/tint palettes
- [ ] Advanced slime evolutions, bosses, and full story progression
