package scenes

import (
    rl "github.com/gen2brain/raylib-go/raylib"
    "example.com/iso-sokoban/internal/engine"
    "example.com/iso-sokoban/internal/game"
)

type TitleScene struct {
    sm *engine.SceneManager
    r  *engine.Renderer
    input engine.Input
}

func NewTitleScene(sm *engine.SceneManager, r *engine.Renderer) *TitleScene {
    return &TitleScene{sm: sm, r: r}
}

func (s *TitleScene) Enter() {}
func (s *TitleScene) Exit() {}

func (s *TitleScene) Update(dt float32) {
    s.input.Poll()
    if s.input.MuteToggle { game.ToggleMute() }
    if s.input.Start {
        gs := NewGameScene(s.sm, s.r)
        s.sm.Set(gs)
    }
}

func (s *TitleScene) Draw() {
    rl.ClearBackground(rl.NewColor(30,30,46,255))
    msg := "Iso Sokoban"
    sub := "Enter/Space: Start  |  M: Mute"
    rl.DrawText(msg, 20, 20, 28, rl.RayWhite)
    rl.DrawText(sub, 20, 56, 16, rl.Gray)
}

