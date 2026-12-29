# Slime Knight Adventure

A personal first-person, step-based dungeon crawler ("blobber") written in Go with [Ebitengine](https://ebitengine.org/).

You play as a small forest slime who accidentally wanders into a strange dungeon growing deep in the woods. With a blunt, slightly sassy `[SYSTEM]` prompt guiding you along, you gather a squad of four slimes, map out the labyrinth, absorb enemy Essences to shift your strengths, and evolve into stronger classes to stop the dungeon before it spreads.

## Status

Early prototype. **Milestone 1** (first-person exploration) is done and playable: you can walk around a `12×12` test floor rendered with a CPU raycaster, use the auto-map, unlock a one-way shortcut, dodge a patrolling FOE, and hear placeholder sound effects. Combat, party management, and the village hub are next.

Check [docs/MILESTONES.md](docs/MILESTONES.md) for what's finished and what's left.

## Running it

If you use [mise](https://mise.jdx.dev/):

```sh
mise trust
mise install
mise run play
```

Other handy tasks:

```sh
mise run check   # runs go vet and race-checked unit tests
mise run build   # builds bin/slime-knight-adv
```

Without `mise`, plain Go works fine:

```sh
go run ./cmd/game
go test -race ./...
```

## Controls

- **W / S** or **Up / Down** — step forward / backward
- **A / D** — strafe left / right
- **Q / E** or **Left / Right** — turn 90°
- **M** — mute / unmute sound effects

## Docs

- [docs/GDD.md](docs/GDD.md) — game design, lore, combat, and slime job plans
- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) — package layout, raycaster notes, and coding conventions
- [docs/MILESTONES.md](docs/MILESTONES.md) — progress tracker
