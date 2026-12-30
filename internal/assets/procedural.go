package assets

import "math"

const texSize = 32

func hash2D(x, y int) int {
	h := x*374761393 + y*668265263
	h = (h ^ (h >> 13)) * 1274126177
	h = h ^ (h >> 16)
	if h < 0 {
		h = -h
	}
	return h
}

func clampU8(v int) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}

func generateProcedural(id string) *Texture {
	switch id {
	case "moss_stone":
		return genMossStone()
	case "moss_floor":
		return genMossFloor()
	case "root_ceiling":
		return genRootCeiling()
	case "wood_door":
		return genWoodDoor()
	case "shortcut_wall":
		return genShortcutWall()
	case "stairs_tile":
		return genStairsTile()
	case "foe_root_stalker":
		return genFOERootStalker()
	case "enemy_moss_sporeling":
		return genEnemyMossSporeling()
	case "enemy_gloom_mite":
		return genEnemyGloomMite()
	case "enemy_thorn_hopper":
		return genEnemyThornHopper()
	default:
		return nil
	}
}

func genMissingTexture() *Texture {
	t := NewTexture(texSize, texSize)
	for y := 0; y < texSize; y++ {
		for x := 0; x < texSize; x++ {
			if ((x/8)+(y/8))%2 == 0 {
				t.Set(x, y, 220, 40, 190, 255)
			} else {
				t.Set(x, y, 28, 18, 32, 255)
			}
		}
	}
	return t
}

func genMossStone() *Texture {
	t := NewTexture(texSize, texSize)
	for y := 0; y < texSize; y++ {
		for x := 0; x < texSize; x++ {
			brickRow := y / 8
			offset := (brickRow % 2) * 8
			bx := (x + offset) % 16
			by := y % 8
			noise := (hash2D(x, y) % 15) - 7

			// Mortar lines
			if bx == 0 || by == 0 {
				t.Set(x, y, clampU8(34+noise/2), clampU8(46+noise/2), clampU8(42+noise/2), 255)
				continue
			}
			// Stone brick base
			r, g, b := 68+noise, 82+noise, 76+noise
			// Subtle bevel highlight
			if by == 1 || bx == 1 {
				r += 12
				g += 14
				b += 12
			}
			// Creeping moss near top/bottom and seams
			mossChance := hash2D(x+11, y+29) % 100
			if (y < 6 && mossChance < 68) || (y > 26 && mossChance < 55) || (by == 7 && mossChance < 35) {
				r, g, b = 44+noise, 108+noise, 64+noise/2
				// Tiny luminous spore pixel
				if hash2D(x*3, y*7)%190 == 0 {
					r, g, b = 128, 226, 172
				}
			}
			t.Set(x, y, clampU8(r), clampU8(g), clampU8(b), 255)
		}
	}
	return t
}

func genMossFloor() *Texture {
	t := NewTexture(texSize, texSize)
	for y := 0; y < texSize; y++ {
		for x := 0; x < texSize; x++ {
			n := (hash2D(x+5, y+13) % 16) - 8
			tileEdge := x == 0 || y == 0 || x == 16 || y == 16
			r, g, b := 36+n, 58+n, 48+n
			if tileEdge {
				r -= 10
				g -= 12
				b -= 10
			}
			if hash2D(x+31, y+7)%12 == 0 {
				r, g, b = 48+n/2, 86+n/2, 58+n/2
			}
			if hash2D(x*5, y*11)%240 == 0 {
				r, g, b = 110, 210, 165
			}
			t.Set(x, y, clampU8(r), clampU8(g), clampU8(b), 255)
		}
	}
	return t
}

func genRootCeiling() *Texture {
	t := NewTexture(texSize, texSize)
	for y := 0; y < texSize; y++ {
		for x := 0; x < texSize; x++ {
			n := (hash2D(x+91, y+3) % 14) - 7
			r, g, b := 28+n, 38+n, 35+n
			// Woven dark canopy roots
			wave := int(math.Sin(float64(x)*0.4)*3.0 + math.Cos(float64(y)*0.3)*2.0)
			if (x+y+wave)%11 == 0 || (x-y+wave+64)%13 == 0 {
				r, g, b = 52+n, 46+n, 38+n
			}
			if hash2D(x*7, y*13)%180 == 0 {
				// Soft canopy glow motes
				r, g, b = 96, 184, 152
			}
			t.Set(x, y, clampU8(r), clampU8(g), clampU8(b), 255)
		}
	}
	return t
}

func genWoodDoor() *Texture {
	t := NewTexture(texSize, texSize)
	for y := 0; y < texSize; y++ {
		for x := 0; x < texSize; x++ {
			n := (hash2D(x+2, y+44) % 10) - 5
			// Outer stone arch frame
			if x < 3 || x >= texSize-3 || y < 3 {
				t.Set(x, y, clampU8(64+n), clampU8(78+n), clampU8(72+n), 255)
				continue
			}
			// Vertical wooden planks
			r, g, b := 104+n, 70+n, 44+n
			if x%5 == 0 {
				r -= 24
				g -= 18
				b -= 12
			}
			// Iron cross braces
			if y == 9 || y == 10 || y == 22 || y == 23 {
				r, g, b = 74+n, 82+n, 88+n
			}
			// Brass handle ring
			dx, dy := x-23, y-16
			if dx*dx+dy*dy <= 5 && dx*dx+dy*dy >= 1 {
				r, g, b = 224, 190, 96
			}
			t.Set(x, y, clampU8(r), clampU8(g), clampU8(b), 255)
		}
	}
	return t
}

func genShortcutWall() *Texture {
	t := NewTexture(texSize, texSize)
	for y := 0; y < texSize; y++ {
		for x := 0; x < texSize; x++ {
			n := (hash2D(x+7, y+55) % 12) - 6
			// Dense dark root barrier
			r, g, b := 44+n, 52+n, 42+n
			if (x*2+y)%7 == 0 || (x-y*2+64)%9 == 0 {
				r, g, b = 72+n, 58+n, 40+n
			}
			// Glowing emerald one-way rune in the center
			dx, dy := x-16, y-16
			dist := math.Sqrt(float64(dx*dx + dy*dy))
			if dist < 7.5 && dist > 5.0 {
				r, g, b = 82, 232, 168
			} else if dist <= 2.5 || (abs(dx) <= 1 && dy >= -5 && dy <= 5) {
				r, g, b = 152, 255, 208
			}
			t.Set(x, y, clampU8(r), clampU8(g), clampU8(b), 255)
		}
	}
	return t
}

func genStairsTile() *Texture {
	t := NewTexture(texSize, texSize)
	for y := 0; y < texSize; y++ {
		for x := 0; x < texSize; x++ {
			n := (hash2D(x, y) % 8) - 4
			if x < 3 || x >= texSize-3 || y < 3 || y >= texSize-3 {
				t.Set(x, y, clampU8(56+n), clampU8(92+n), clampU8(96+n), 255)
				continue
			}
			// Descending stepped bars fading into cyan abyss
			step := y / 4
			r := 40 - step*4 + n
			g := 130 - step*10 + n
			b := 155 - step*10 + n
			if y%4 == 0 {
				r += 24
				g += 36
				b += 38
			}
			t.Set(x, y, clampU8(r), clampU8(g), clampU8(b), 255)
		}
	}
	return t
}

func genFOERootStalker() *Texture {
	t := NewTexture(texSize, texSize)
	for y := 0; y < texSize; y++ {
		for x := 0; x < texSize; x++ {
			dx := float64(x - 16)
			dy := float64(y - 16)
			// Cloak/thorn silhouette
			bodyDist := math.Sqrt((dx/9.5)*(dx/9.5) + (dy/12.0)*(dy/12.0))
			crown := y < 10 && abs(x-16) <= (10-y) && ((x+y)%2 == 0 || abs(x-16) <= 2)
			tendril := y >= 22 && (abs(x-10) <= 1 || abs(x-16) <= 1 || abs(x-22) <= 1)

			if bodyDist > 1.0 && !crown && !tendril {
				continue // transparent
			}

			n := (hash2D(x*3, y*5) % 14) - 7
			r, g, b := 56+n, 28+n, 64+n
			if bodyDist > 0.84 {
				// Crisp rim highlight
				r, g, b = 128, 62, 134
			}
			// Pulsing Chaos core chest orb
			coreDist := math.Sqrt(dx*dx + (dy-2)*(dy-2))
			if coreDist < 3.5 {
				r, g, b = 248, 72, 128
				if coreDist < 1.8 {
					r, g, b = 255, 200, 224
				}
			}
			// Piercing eyes
			if (y == 12 || y == 13) && ((x >= 11 && x <= 13) || (x >= 19 && x <= 21)) {
				r, g, b = 255, 196, 86
			}
			t.Set(x, y, clampU8(r), clampU8(g), clampU8(b), 255)
		}
	}
	return t
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func genEnemyMossSporeling() *Texture {
	t := NewTexture(texSize, texSize)
	for y := 0; y < texSize; y++ {
		for x := 0; x < texSize; x++ {
			dx, dy := float64(x-16), float64(y-14)
			capDist := math.Sqrt((dx/11.0)*(dx/11.0) + (dy/8.0)*(dy/8.0))
			stem := y >= 18 && y <= 27 && abs(x-16) <= 5
			if (capDist <= 1.0 && y <= 19) || stem {
				n := (hash2D(x+17, y+9) % 12) - 6
				if stem && !(capDist <= 1.0 && y <= 19) {
					r, g, b := 178+n, 168+n, 134+n
					if y == 21 && (x == 14 || x == 18) {
						r, g, b = 34, 42, 36
					}
					t.Set(x, y, clampU8(r), clampU8(g), clampU8(b), 255)
					continue
				}
				r, g, b := 56+n, 136+n, 82+n
				if hash2D(x*3, y*5)%31 == 0 {
					r, g, b = 158, 240, 176
				}
				if capDist > 0.85 {
					r, g, b = 38, 92, 58
				}
				t.Set(x, y, clampU8(r), clampU8(g), clampU8(b), 255)
			}
		}
	}
	return t
}

func genEnemyGloomMite() *Texture {
	t := NewTexture(texSize, texSize)
	for y := 0; y < texSize; y++ {
		for x := 0; x < texSize; x++ {
			dx, dy := float64(x-16), float64(y-16)
			bodyDist := math.Sqrt((dx/8.5)*(dx/8.5) + (dy/9.5)*(dy/9.5))
			wingL := x >= 3 && x <= 9 && y >= 10 && y <= 20 && abs(y-15) <= (x-2)
			wingR := x >= 23 && x <= 29 && y >= 10 && y <= 20 && abs(y-15) <= (30-x)
			if bodyDist > 1.0 && !wingL && !wingR {
				continue
			}
			n := (hash2D(x+3, y+21) % 14) - 7
			if wingL || wingR {
				t.Set(x, y, clampU8(86+n), clampU8(64+n), clampU8(138+n), 255)
				continue
			}
			r, g, b := 44+n, 32+n, 72+n
			if bodyDist > 0.82 {
				r, g, b = 112, 82, 168
			}
			if (y == 14 || y == 15) && (x == 13 || x == 14 || x == 18 || x == 19) {
				r, g, b = 250, 96, 152
			}
			t.Set(x, y, clampU8(r), clampU8(g), clampU8(b), 255)
		}
	}
	return t
}

func genEnemyThornHopper() *Texture {
	t := NewTexture(texSize, texSize)
	for y := 0; y < texSize; y++ {
		for x := 0; x < texSize; x++ {
			dx, dy := float64(x-16), float64(y-18)
			bodyDist := math.Sqrt((dx/9.0)*(dx/9.0) + (dy/7.5)*(dy/7.5))
			earL := y >= 5 && y <= 13 && abs(x-(11+(y-5)/2)) <= 1
			earR := y >= 5 && y <= 13 && abs(x-(21-(y-5)/2)) <= 1
			if bodyDist > 1.0 && !earL && !earR {
				continue
			}
			n := (hash2D(x+11, y+41) % 12) - 6
			r, g, b := 124+n, 146+n, 58+n
			if earL || earR {
				r, g, b = 212+n, 186+n, 76+n
			}
			if bodyDist > 0.82 {
				r, g, b = 78, 92, 34
			}
			if (y == 16 || y == 17) && (x == 12 || x == 13 || x == 19 || x == 20) {
				r, g, b = 255, 232, 92
			}
			t.Set(x, y, clampU8(r), clampU8(g), clampU8(b), 255)
		}
	}
	return t
}
