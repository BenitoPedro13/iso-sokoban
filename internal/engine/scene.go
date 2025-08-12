package engine

// Scene defines a simple scene interface used for switching between screens.
type Scene interface {
    Enter()
    Exit()
    Update(dt float32)
    Draw()
}

type SceneManager struct {
    current Scene
    pending Scene
}

func NewSceneManager() *SceneManager { return &SceneManager{} }

func (m *SceneManager) Set(s Scene) { m.pending = s }

func (m *SceneManager) switchIfNeeded() {
    if m.pending != nil {
        if m.current != nil {
            m.current.Exit()
        }
        m.current = m.pending
        m.pending = nil
        if m.current != nil { m.current.Enter() }
    }
}

func (m *SceneManager) Update(dt float32) {
    m.switchIfNeeded()
    if m.current != nil { m.current.Update(dt) }
}

func (m *SceneManager) Draw() {
    if m.current != nil { m.current.Draw() }
}

