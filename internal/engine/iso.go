package engine

import rl "github.com/gen2brain/raylib-go/raylib"

const (
    TileW = 64
    TileH = 32
)

// GridToScreen converts grid (x,y) to screen coordinates for 2:1 isometric tiles.
// Using classic formulas: sx = (x - y)*TileW/2, sy = (x + y)*TileH/2.
func GridToScreen(x, y int, origin rl.Vector2) rl.Vector2 {
    halfW := float32(TileW / 2)
    halfH := float32(TileH / 2)
    sx := (float32(x - y) * halfW) + origin.X
    sy := (float32(x + y) * halfH) + origin.Y
    return rl.Vector2{X: sx, Y: sy}
}

