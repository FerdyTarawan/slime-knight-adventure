# Slime Knight Adventure — Game Design Document (GDD)

> **Status:** Living Document (v0.1)  
> **Engine / Stack:** Go + Ebitengine  
> **Genre:** Step-Based First-Person Dungeon Crawler ("Blobber")  
> **Target Canvas:** `480×270` (16:9 crisp pixel art, integer-scales cleanly to 1080p)

---

## 1. High Concept & Pillars

**Slime Knight Adventure** is a first-person, step-based dungeon crawler where a squad of sentient forest slimes—aided by a sassy, LitRPG-style angelic "System"—must delve into a premature Chaos dungeon before it matures into a demon-invasion portal.

### Core Design Pillars
1. **Whimsical to Unsettling:** Magical, charming slime fantasy on the surface that gracefully shifts into darker, eerie, and high-stakes territory as you descend deeper into Chaos.
2. **Tactical Blobber Loop:** Crisp step-based grid exploration, pure auto-mapping, roaming FOE threats, one-way shortcuts, and tense round-based combat built around **Elemental Weakness / Break** bonuses.
3. **Every Mechanic Rooted in Lore:** The Auto-Map, Danger Meter, Evolution Trees, Essence Absorption, and emergency combat shields all exist diegetically through the Angel's System and slime biology.

---

## 2. World, Lore & Narrative Premise

### The Two Gods
Centuries ago, the **God of Light** created the world and its sentient life. The **God of Chaos** sought to unmake it, lost a cataclysmic war, and was driven back. Now, unable to invade openly, the God of Chaos has begun infiltrating the world from within by planting a hidden **Dungeon Seed**—a premature rift designed to grow until it bursts open as a full demon portal.

### The Slime Forest & The Accidental Hero
Anticipating this infiltration, the God of Light dispatched **Angels** to locate and neutralize the seed. They discovered it buried deep within a remote, primeval forest far beyond human civilization—a forest inhabited by **sentient Slimes** who have built their own quiet, humble village.

Slimes are naturally weak, so the Angels never intended to recruit them. However, one curious slime accidentally wanders into the dungeon's threshold. With human kingdoms too far away and the dungeon already stirring, the watching Angel makes a pragmatic gamble: bind to the slime, empower it with Light through a **LitRPG-style System Window**, and use the Slime Village's bravest volunteers to purge the dungeon before it matures.

### The Angel Partner (Presented as `[SYSTEM]`)
- **Strict Diegetic Rule (Background Lore Only):** The Angel's true identity is **never explicitly revealed** to the slimes in normal UI or early story dialogue. To the slimes, it is simply **`[SYSTEM]`**—a mysterious, glowing prompt window that guides them, makes them stronger, and offers pragmatic advice.
- **Personality:** Witty, mildly sassy, pragmatic, and blunt—not overly sweet, but genuinely committed to keeping the slimes alive and succeeding together.
- **Diegetic Role:** Everything the player sees as "game UI" is projected by `[SYSTEM]` (secretly powered by the Angel):
  - **Auto-Map & Danger Meter:** Spatial & Chaos-density scanners.
  - **Evolution & Essence Purification:** Secretly channels Light to safely evolve weak slimes and purify Chaos Essences.
  - **Commentary:** Sassy remarks when discovering traps, FOEs, new strata, or questionable tactical choices.
  - **System Override (Active Support):** A rechargeable emergency combat skill/shield when the party is in danger ("I said I'd protect you *when I'm able*, not babysit you every turn!").

---

## 3. Core Game Loop & Structure

### Town Hub + Multi-Floor Labyrinth
The game follows a classic *Etrian Odyssey* / *Wizardry* push-and-return loop:

1. **Prepare in the Slime Village (Hub):**
   - **Village Square / Guild:** Manage your **Protagonist Slime** + **3 recruitable/customizable villager slimes** (swap roster, rename, set Front/Back formation).
   - **System Shrine:** Evolve slimes, allocate skill tree points, purify & equip **Slime Essences**, and save progress.
   - **Dewdrop Inn:** Rest to restore HP/MP and recharge **System Override**.
   - **Forager's Stash (Shop):** Sell dungeon drops and buy consumables/gear.
2. **Delve into the Labyrinth:**
   - Explore grid-based floors step-by-step, uncovering the auto-map.
   - Evade or outmaneuver roaming **FOEs (Chaos Anomalies)**.
   - Unlock **one-way shortcuts** (breakable roots, latchable gates, Light-beacons) so future delves reach deeper areas faster.
3. **Return & Grow Stronger:**
   - Retreat before being wiped out, purify collected Essences, invest skill points, and push deeper toward the Chaos Core.

---

## 4. Dungeon Exploration & Visuals

### First-Person Raycaster
- **Renderer:** Custom CPU raycaster in Go + Ebitengine rendered onto the `480×270` pixel-art canvas.
- **Features:**
  - Textured walls, textured floor, and textured ceiling.
  - Distance-based **fog** and **dynamic atmospheric color tinting** (used to smoothly shift the mood from luminous forest greens to eerie twilight blues and ominous crimson-violet).
  - **Billboard sprites** for roaming FOEs, treasure chests, doors, shrines, and props.
- **Movement Feel:** Step-based grid movement (forward/back/strafe + 90° left/right turns) with **smoothly tweened camera transitions** between tiles and angles.

### Encounters & Mapping
- **Random Encounters:** Driven by a step-based **Danger Meter** (color/pulse indicator projected by `[SYSTEM]`) that rises as you move and triggers a battle when maxed.
- **Roaming Elites (FOEs / Chaos Anomalies):** Powerful, visible entities on the dungeon grid that move 1 step (or follow patrol/chase patterns) each time the player steps. Meant to be avoided as spatial puzzles early on, and hunted later for rare Essences.
- **Minimap:** **Pure auto-map**—automatically reveals visited tiles, walls, doors, locked gates, shortcuts, stairs, and nearby FOEs. No manual drawing required.

### Dungeon Strata (Whimsical -> Dark Progression)
| Stratum | Name | Visual Mood & Fog Tint | Narrative Role |
| :--- | :--- | :--- | :--- |
| **Stratum 1** | **Overgrown Root-Caverns** | Glowing moss, ancient roots, dappled emerald-teal fog | The dungeon's premature outer shell blending with the Slime Forest. Whimsical and mysterious. |
| **Stratum 2** | **Warped Sunken Ruins** | Twisted stonework, petrified flora, eerie indigo-amber fog | Chaos begins distorting reality; remnants of ancient forgotten structures surface. |
| **Stratum 3** | **Fractured Chaos Sanctum** | Floating shards, veined obsidian, crimson-violet fog | Unstable demonic architecture; the System's signal flickers and the stakes turn grim. |
| **Stratum 4** | **The Premature Core** | Abyssal void, pulsing Chaos veins, stark high-contrast lighting | The heart of the Dungeon Seed where the proto-portal and its warden await. |

---

## 5. Party, Jobs & Slime Core System

### Party Formation
- **4 Slimes:** The **Protagonist Slime** (central narrative voice with the Angel) + **3 customizable villager slimes**.
- **Rows:** **Front Row** (deals & takes full melee damage; protects back row) and **Back Row** (reduced melee damage taken/dealt; ideal for casters, ranged attacks, and support).

### Starter Archetypes & Branching Evolutions
Every slime begins in one of **4 starter archetypes** and later evolves along **branching permanent/semi-permanent evolution paths** with dedicated skill trees (rare "Re-Mold" rituals at the System Shrine allow respecs later):

| Starter Job | Role & Row | Signature Flavor | Branching Advanced Evolutions (2 per job) |
| :--- | :--- | :--- | :--- |
| **Bulwark** | Tank / Knight (Front) | Hardened gel-plate, taunts, row-guarding | **Aegis Slime** (Light-warded fortress tank) / **Juggernaut Slime** (thorny counter-brawler) |
| **Striker** | Melee / Scout (Front) | Pseudopod blades, high speed, crits & debuffs | **Blade Slime** (multi-hit elemental swordplay) / **Stalker Slime** (ailments, ambush & evasion) |
| **Weaver** | Elemental Mage (Back) | Channels elemental spells to exploit weaknesses | **Prism Slime** (pure multi-element burst) / **Hex Slime** (status curses & Chaos-siphon) |
| **Mender** | Support / Alchemist (Back) | Healing dew, buffs, cleansing & Light magic | **Seraph Slime** (Light barriers & revives) / **Brew Slime** (potions, buffs & acid debuffs) |

### Signature Mechanic: Slime Core & Elemental Absorption
Because slimes are gelatinous, adaptable creatures, each slime has a **Slime Core** that can absorb purified **Essences** dropped by dungeon enemies and FOEs:
- **Affinity Shifting:** Equipping an Essence shifts a slime's elemental resistances and weaknesses (e.g., absorbing an *Ember Essence* grants Fire resistance and unlocks a Fire-imbued passive, at the cost of Ice vulnerability).
- **Passive Traits:** Essences grant 1–2 unique passives or bonus skills, letting players customize their slimes to counter specific floor/boss elements.
- **Lore Link:** Raw Chaos Essences are toxic; the Angel purifies them at the Sanctum so slimes can absorb them safely.

---

## 6. Combat System

### Combat System (Milestone 2 Rules)
- **Round Structure:** At the start of each round, the player selects actions for all living slimes (`Attack`, `Skill`, `Guard`, `Swap Row`, `Flee`, plus `System Override` when charged to `100%`). Actions then resolve in **Agility/Speed order** across all allies and enemies.
- **Row Rules (*Etrian Odyssey* style):** Melee attacks deal and take `100%` damage in Front and `50%` in Back (enemies prefer targeting Front). Ranged and Magic skills ignore row penalties.
- **Elemental Weakness, Break & "1 More":**
  - Core Elements: **Physical**, **Fire**, **Ice**, **Lightning**, **Light**, **Chaos**.
  - **Exploiting a Weakness** deals `1.5×` damage, applies **Broken** (staggering the target so it skips its next action and takes increased damage), logs the affinity in `[SYSTEM]`, and immediately pauses to grant that slime **1 Bonus Action ("1 More")** (capped at once per slime per round).
  - **Resisted / Nullified / Absorbed** hits reduce / negate / heal damage and dampen `System Override` charge.
- **Expandable `System Override`:** A shared party gauge charged by exploiting weaknesses and surviving turns. When at `100%`, the player chooses an instant-priority ultimate organized by category (**Offensive**, **Defensive**, **Utility**). Milestone 2 ships with *Luminous Lance* (Offensive), *Aegis Protocol* (Defensive), and *Emergency Warp* (Utility), loaded from `assets/data/overrides.json` so more can be added later.
- **Field Party / Essence Menu:** During exploration, press `Tab` or `I` to swap Front/Back rows and equip purified **Slime Essences** dropped by battles and FOEs.

---

## 7. Milestone Roadmap

### Milestone 1: Exploration Prototype *(Next Up)*
- Go + Ebitengine project setup (`480×270` scaled canvas).
- Raycaster with textured walls, textured floor/ceiling, distance fog, and dynamic tinting.
- Smoothly tweened step movement & 90° turning on a JSON-loaded test floor (Stratum 1: Overgrown Root-Caverns).
- Pure auto-map HUD + minimal placeholder System Window frame.
- 1 visible roaming **FOE** (billboard sprite) that moves on the grid when the player steps.
- Placeholder procedural pixel-art textures designed to be swapped cleanly with **Aseprite** exports later.

### Milestone 2: Combat & Slime Core
- 4-slime party HUD (Front/Back rows, HP/MP, portraits).
- Step-based Danger Meter & transition into menu-driven round-based combat.
- Elemental Weakness / Break / Extra-Action combat engine + 2–3 Stratum 1 enemies.
- Basic Slime Core Essence equipping & `System Override` gauge.

### Milestone 3: Slime Village Hub & Full Vertical Slice
- Slime Village Hub (Guild/Party management, Dewdrop Inn, System Shrine for Evolutions & Essence purification).
- Skill trees for the 4 starter slime jobs.
- One-way shortcuts, doors, treasure chests, stairs, and sassy `[SYSTEM]` dialogue triggers.
- Save/Load support and Aseprite asset pipeline integration.
