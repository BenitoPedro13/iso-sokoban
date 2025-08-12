package scenes

import (
    "path/filepath"
    rl "github.com/gen2brain/raylib-go/raylib"
    "example.com/iso-sokoban/internal/engine"
    "example.com/iso-sokoban/internal/game"
)

type GameScene struct {
    sm *engine.SceneManager
    r  *engine.Renderer
    input engine.Input
    level *game.Level
    origin rl.Vector2
}

func NewGameScene(sm *engine.SceneManager, r *engine.Renderer) *GameScene {
    g := &GameScene{sm: sm, r: r}
    g.loadLevel()
    return g
}

func (g *GameScene) loadLevel() {
    path := filepath.Join("assets", "maps", "level1.csv")
    lv, err := game.LoadCSV(path)
    if err != nil { panic(err) }
    g.level = lv
    // Place origin near top-center; simple, readable default.
    g.origin = rl.NewVector2(float32(g.r.VirtualW()/2), 64)
}

func (g *GameScene) Enter() {}
func (g *GameScene) Exit() {}

func (g *GameScene) Update(dt float32) {
    g.input.Poll()
    if g.input.MuteToggle { game.ToggleMute() }
    if g.input.Pause {
        g.sm.Set(NewPauseScene(g.sm, g.r, g))
        return
    }
    if g.input.Restart { g.level.Reset() }
    if g.input.ZoomIn { g.r.SetScale(g.r.GetScale()+1) }
    if g.input.ZoomOut { g.r.SetScale(g.r.GetScale()-1) }
    if g.input.CamReset { g.r.SetScale(2) }

    if g.input.Move {
        moved := g.level.TryMove(g.input.MoveDX, g.input.MoveDY)
        if moved {
            if g.level.IsCompleted() {
                game.PlayWin()
                g.sm.Set(NewWinScene(g.sm, g.r))
            } else {
                game.PlayMove()
            }
        }
    }
}

func (g *GameScene) Draw() {
    rl.ClearBackground(rl.NewColor(18,18,22,255))
    // Draw grid
    for y := 0; y < g.level.Height; y++ {
        for x := 0; x < g.level.Width; x++ {
            pos := engine.GridToScreen(x, y, g.origin)
            // Draw diamond tile base
            col := rl.NewColor(60,60,76,255)
            switch g.level.TileAt(x,y) {
            case game.TileWall: col = rl.NewColor(90,90,120,255)
            case game.TileGoal: col = rl.NewColor(80,100,80,255)
            default: // floor
            }
            drawDiamond(pos, col)

            if g.level.IsWall(x,y) {
                rl.DrawText("#", int32(pos.X-4), int32(pos.Y-20), 18, rl.RayWhite)
            }
            if g.level.IsGoal(x,y) {
                rl.DrawCircle(int32(pos.X), int32(pos.Y-8), 3, rl.Yellow)
            }
        }
    }
    // Draw crates and player after tiles so they appear on top
    for c := range g.level.Crates {
        pos := engine.GridToScreen(c.X, c.Y, g.origin)
        rl.DrawRectangle(int32(pos.X-10), int32(pos.Y-22), 20, 14, rl.Brown)
    }
    p := engine.GridToScreen(g.level.Player.X, g.level.Player.Y, g.origin)
    rl.DrawCircle(int32(p.X), int32(p.Y-14), 6, rl.SkyBlue)

    rl.DrawText("R: Restart  Esc: Pause  Q/E: Zoom  C: Reset  M: Mute", 8, int32(g.r.VirtualH()-20), 12, rl.Gray)
}

func drawDiamond(center rl.Vector2, c rl.Color) {
    hw := float32(engine.TileW / 2)
    hh := float32(engine.TileH / 2)
    pts := []rl.Vector2{
        {X: center.X, Y: center.Y - hh},
        {X: center.X + hw, Y: center.Y},
        {X: center.X, Y: center.Y + hh},
        {X: center.X - hw, Y: center.Y},
    }
    rl.DrawTriangle(pts[0], pts[1], pts[3], c)
    rl.DrawTriangle(pts[2], pts[1], pts[3], c)
}

