package game

import (
    "bufio"
    "encoding/csv"
    "fmt"
    "io"
    "os"
)

// LoadCSV loads a level from a CSV file using symbols:
// # wall, . floor, @ player, $ crate, * goal, + crate on goal
func LoadCSV(path string) (*Level, error) {
    f, err := os.Open(path)
    if err != nil { return nil, err }
    defer f.Close()
    return LoadCSVFromReader(f)
}

func LoadCSVFromReader(r io.Reader) (*Level, error) {
    cr := csv.NewReader(bufio.NewReader(r))
    cr.FieldsPerRecord = -1
    rows, err := cr.ReadAll()
    if err != nil { return nil, err }
    if len(rows) == 0 { return nil, fmt.Errorf("empty level") }

    h := len(rows)
    w := 0
    for _, row := range rows {
        if len(row) > w { w = len(row) }
    }
    lv := &Level{
        Width: w, Height: h,
        Tiles: make([][]Tile, h),
        Crates: map[IVec2]bool{},
        Goals: map[IVec2]bool{},
    }
    for y := 0; y < h; y++ {
        lv.Tiles[y] = make([]Tile, w)
        for x := 0; x < len(rows[y]); x++ {
            if len(rows[y][x]) == 0 { continue }
            ch := rows[y][x][0]
            switch ch {
            case '#':
                lv.Tiles[y][x] = TileWall
            case '.':
                lv.Tiles[y][x] = TileFloor
            case '*':
                lv.Tiles[y][x] = TileGoal
                lv.Goals[IVec2{x,y}] = true
            case '@':
                lv.Tiles[y][x] = TileFloor
                lv.Player = IVec2{x,y}
            case '$':
                lv.Tiles[y][x] = TileFloor
                lv.Crates[IVec2{x,y}] = true
            case '+':
                lv.Tiles[y][x] = TileGoal
                lv.Goals[IVec2{x,y}] = true
                lv.Crates[IVec2{x,y}] = true
            default:
                return nil, fmt.Errorf("invalid symbol '%c' at %d,%d", ch, x, y)
            }
        }
    }
    lv.startPlayer = lv.Player
    lv.startCrates = map[IVec2]bool{}
    for k := range lv.Crates { lv.startCrates[k] = true }
    return lv, nil
}

