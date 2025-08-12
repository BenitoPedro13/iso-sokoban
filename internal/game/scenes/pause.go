package scenes

import (
    rl "github.com/gen2brain/raylib-go/raylib"
    "example.com/iso-sokoban/internal/engine"
    "example.com/iso-sokoban/internal/game"
)

type PauseScene struct {
    sm *engine.SceneManager
    r  *engine.Renderer
    game *GameScene
    input engine.Input
}

func NewPauseScene(sm *engine.SceneManager, r *engine.Renderer, g *GameScene) *PauseScene {
    return &PauseScene{sm: sm, r: r, game: g}
}

func (p *PauseScene) Enter() {}
func (p *PauseScene) Exit() {}

func (p *PauseScene) Update(dt float32) {
    p.input.Poll()
    if p.input.MuteToggle { game.ToggleMute() }
    if p.input.Pause { p.sm.Set(p.game) }
}

func (p *PauseScene) Draw() {
    // Draw underlying game to keep context
    p.game.Draw()
    // Overlay
    rl.DrawRectangle(0, 0, int32(p.r.VirtualW()), int32(p.r.VirtualH()), rl.NewColor(0,0,0,140))
    rl.DrawText("Paused", 20, 20, 28, rl.RayWhite)
    rl.DrawText("Esc: Resume  M: Mute", 20, 56, 16, rl.Gray)
}

