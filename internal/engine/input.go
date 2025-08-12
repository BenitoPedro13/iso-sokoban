package engine

import rl "github.com/gen2brain/raylib-go/raylib"

type Input struct {
    MoveDX int
    MoveDY int
    Move    bool
    Restart bool
    Pause   bool
    ZoomIn  bool
    ZoomOut bool
    CamReset bool
    MuteToggle bool
    Start   bool
}

// Poll reads key presses for a single-step, discrete input model.
func (i *Input) Poll() {
    *i = Input{}
    // Movement
    if rl.IsKeyPressed(rl.KeyW) || rl.IsKeyPressed(rl.KeyK) || rl.IsKeyPressed(rl.KeyUp) {
        i.Move = true; i.MoveDX, i.MoveDY = 0, -1
    } else if rl.IsKeyPressed(rl.KeyS) || rl.IsKeyPressed(rl.KeyJ) || rl.IsKeyPressed(rl.KeyDown) {
        i.Move = true; i.MoveDX, i.MoveDY = 0, 1
    } else if rl.IsKeyPressed(rl.KeyA) || rl.IsKeyPressed(rl.KeyH) || rl.IsKeyPressed(rl.KeyLeft) {
        i.Move = true; i.MoveDX, i.MoveDY = -1, 0
    } else if rl.IsKeyPressed(rl.KeyD) || rl.IsKeyPressed(rl.KeyL) || rl.IsKeyPressed(rl.KeyRight) {
        i.Move = true; i.MoveDX, i.MoveDY = 1, 0
    }

    i.Restart = rl.IsKeyPressed(rl.KeyR)
    i.Pause = rl.IsKeyPressed(rl.KeyEscape)
    i.ZoomIn = rl.IsKeyPressed(rl.KeyE)
    i.ZoomOut = rl.IsKeyPressed(rl.KeyQ)
    i.CamReset = rl.IsKeyPressed(rl.KeyC)
    i.MuteToggle = rl.IsKeyPressed(rl.KeyM)
    i.Start = rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeySpace)
}

