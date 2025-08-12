package main

import (
    rl "github.com/gen2brain/raylib-go/raylib"
    "example.com/iso-sokoban/internal/engine"
    "example.com/iso-sokoban/internal/game/scenes"
)

const (
    virtualW = 640
    virtualH = 360
    targetFPS = 60
)

func main() {
    rl.SetConfigFlags(rl.FlagVsyncHint)
    rl.InitWindow(960, 540, "Iso Sokoban")
    defer rl.CloseWindow()

    rl.InitAudioDevice()
    defer rl.CloseAudioDevice()

    renderer := engine.NewRenderer(virtualW, virtualH)
    defer renderer.Unload()

    sm := engine.NewSceneManager()
    title := scenes.NewTitleScene(sm, renderer)
    sm.Set(title)

    accumulator := float32(0)
    dt := float32(1.0 / targetFPS)
    rl.SetTargetFPS(targetFPS)

    for !rl.WindowShouldClose() {
        frame := rl.GetFrameTime()
        if frame > 0.25 { // avoid spiral of death
            frame = 0.25
        }
        accumulator += frame

        for accumulator >= dt {
            sm.Update(dt)
            accumulator -= dt
        }

        renderer.Begin()
        sm.Draw()
        renderer.End()
    }
}
