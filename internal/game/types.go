package game

type Tile uint8

const (
    TileEmpty Tile = iota
    TileWall
    TileFloor
    TileGoal
)

type IVec2 struct { X, Y int }

type Level struct {
    Width, Height int
    Tiles [][]Tile
    Player IVec2
    Crates map[IVec2]bool
    Goals  map[IVec2]bool

    // For reset
    startPlayer IVec2
    startCrates map[IVec2]bool
}

func (lv *Level) InBounds(x, y int) bool {
    return x >= 0 && y >= 0 && x < lv.Width && y < lv.Height
}

func (lv *Level) TileAt(x, y int) Tile {
    if !lv.InBounds(x, y) { return TileWall }
    return lv.Tiles[y][x]
}

func (lv *Level) IsWall(x, y int) bool { return lv.TileAt(x,y) == TileWall }
func (lv *Level) IsGoal(x, y int) bool { return lv.TileAt(x,y) == TileGoal }
func (lv *Level) HasCrate(x, y int) bool { return lv.Crates[IVec2{x,y}] }

func (lv *Level) Reset() {
    lv.Player = lv.startPlayer
    lv.Crates = map[IVec2]bool{}
    for k := range lv.startCrates { lv.Crates[k] = true }
}

