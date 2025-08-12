package scenes

import (
    rl "github.com/gen2brain/raylib-go/raylib"
    "example.com/iso-sokoban/internal/engine"
    "example.com/iso-sokoban/internal/game"
)

type WinScene struct {
    sm *engine.SceneManager
    r  *engine.Renderer
    input engine.Input
}

func NewWinScene(sm *engine.SceneManager, r *engine.Renderer) *WinScene {
    return &WinScene{sm: sm, r: r}
}

func (w *WinScene) Enter() {}
func (w *WinScene) Exit() {}

func (w *WinScene) Update(dt float32) {
    w.input.Poll()
    if w.input.MuteToggle { game.ToggleMute() }
    if w.input.Start {
        // Back to title
        w.sm.Set(NewTitleScene(w.sm, w.r))
    }
}

func (w *WinScene) Draw() {
    rl.ClearBackground(rl.NewColor(16,24,16,255))
    rl.DrawText("You Win!", 20, 20, 28, rl.RayWhite)
    rl.DrawText("Enter/Space: Back to Title", 20, 56, 16, rl.Gray)
}

