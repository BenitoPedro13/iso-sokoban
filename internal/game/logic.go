package game

// TryMove applies Sokoban push rules for a single step.
// Returns true if the player moved (with or without pushing a crate).
func (lv *Level) TryMove(dx, dy int) bool {
    if dx == 0 && dy == 0 { return false }
    nx := lv.Player.X + dx
    ny := lv.Player.Y + dy

    // Blocked by wall
    if lv.IsWall(nx, ny) { return false }

    // If crate ahead, try to push
    if lv.HasCrate(nx, ny) {
        cx := nx + dx
        cy := ny + dy
        if lv.IsWall(cx, cy) || lv.HasCrate(cx, cy) { return false }
        // Move crate
        delete(lv.Crates, IVec2{nx, ny})
        lv.Crates[IVec2{cx, cy}] = true
        // Move player
        lv.Player = IVec2{nx, ny}
        return true
    }

    // Free space (floor or goal)
    lv.Player = IVec2{nx, ny}
    return true
}

func (lv *Level) IsCompleted() bool {
    // Win when every goal has a crate
    for g := range lv.Goals {
        if !lv.Crates[g] { return false }
    }
    return true
}

