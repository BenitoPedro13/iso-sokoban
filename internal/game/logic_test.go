package game

import (
    "strings"
    "testing"
)

// Tiny unit test: push rules across floor and blocking walls
func TestPushRules(t *testing.T) {
    // 4x3 level, border walls, player, crate, goal in row 2
    data := strings.Join([]string{
        "#,#,#,#",
        "#,@,$,*",
        "#,.,#,#",
    }, "\n")

    lv, err := LoadCSVFromReader(strings.NewReader(data))
    if err != nil { t.Fatalf("load: %v", err) }

    // Push right twice to goal
    if !lv.TryMove(1,0) { t.Fatal("expected first push move") }
    if !lv.TryMove(1,0) { t.Fatal("expected second push move") }
    if !lv.IsCompleted() { t.Fatal("expected level complete") }

    // Reset and try to push into wall (down into '#')
    lv.Reset()
    if lv.TryMove(0,1) { t.Fatal("should not move into wall") }
}
