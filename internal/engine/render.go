package engine

import (
    rl "github.com/gen2brain/raylib-go/raylib"
)

type Renderer struct {
    target   rl.RenderTexture2D
    virtualW int
    virtualH int
    scale    int
}

func NewRenderer(vw, vh int) *Renderer {
    rt := rl.LoadRenderTexture(int32(vw), int32(vh))
    rl.SetTextureFilter(rt.Texture, rl.FilterPoint)
    return &Renderer{target: rt, virtualW: vw, virtualH: vh, scale: 2}
}

func (r *Renderer) Unload() { rl.UnloadRenderTexture(r.target) }

func (r *Renderer) SetScale(s int) {
    if s < 1 { s = 1 }
    if s > 6 { s = 6 }
    r.scale = s
}

func (r *Renderer) GetScale() int { return r.scale }

// Virtual dimensions for pixel-perfect backbuffer.
func (r *Renderer) VirtualW() int { return r.virtualW }
func (r *Renderer) VirtualH() int { return r.virtualH }

func (r *Renderer) Begin() {
    rl.BeginTextureMode(r.target)
    rl.ClearBackground(rl.Black)
}

func (r *Renderer) End() {
    rl.EndTextureMode()

    // Begin default screen drawing and blit the render texture scaled with nearest filter.
    rl.BeginDrawing()
    rl.ClearBackground(rl.Black)

    // Cast to int32 to match texture rect math consistently.
    winW := int32(rl.GetScreenWidth())
    winH := int32(rl.GetScreenHeight())

    scaledW := int32(r.virtualW * r.scale)
    scaledH := int32(r.virtualH * r.scale)
    x := (winW - scaledW) / 2
    y := (winH - scaledH) / 2

    src := rl.NewRectangle(0, 0, float32(r.target.Texture.Width), -float32(r.target.Texture.Height))
    dst := rl.NewRectangle(float32(x), float32(y), float32(scaledW), float32(scaledH))
    rl.DrawTexturePro(r.target.Texture, src, dst, rl.NewVector2(0, 0), 0, rl.White)

    rl.EndDrawing()
}
