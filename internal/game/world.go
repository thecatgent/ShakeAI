package game

import (
	"fmt"
	"math/rand"
)

type World struct {
	GridSize int
	Snakes   []*Snake
	Food     Point
	rng      *rand.Rand
}

func NewWorld(gridSize, population, stepLimitBase int, colors []string, rng *rand.Rand) *World {
	w := &World{GridSize: gridSize, rng: rng}
	w.spawnFood(nil)
	w.Snakes = make([]*Snake, population)
	// Spawn in center 50% so snakes have room to learn before hitting walls
	quarter := gridSize / 4
	mid := gridSize / 2
	for i := 0; i < population; i++ {
		x := rng.Intn(mid) + quarter
		y := rng.Intn(mid-2) + quarter + 1 // +1 so body[2] doesn't go out of bounds
		color := ""
		if i < len(colors) {
			color = colors[i]
		} else {
			color = fmt.Sprintf("#%06x", rng.Intn(0xFFFFFF))
		}
		w.Snakes[i] = NewSnake(i, x, y, gridSize, stepLimitBase, color)
	}
	return w
}

func (w *World) spawnFood(avoid []Point) {
	avoidSet := make(map[Point]bool)
	for _, p := range avoid {
		avoidSet[p] = true
	}
	for {
		p := Point{w.rng.Intn(w.GridSize), w.rng.Intn(w.GridSize)}
		if !avoidSet[p] {
			w.Food = p
			return
		}
	}
}

func (w *World) Step(dirs []Direction) {
	for i, s := range w.Snakes {
		if !s.Alive {
			continue
		}
		dir := dirs[i]
		ate := s.Step(dir, w.Food, w.GridSize)
		if ate {
			// Collect all body positions to avoid
			var avoid []Point
			for _, sn := range w.Snakes {
				avoid = append(avoid, sn.Body...)
			}
			w.spawnFood(avoid)
		}
	}
}

func (w *World) AnyAlive() bool {
	for _, s := range w.Snakes {
		if s.Alive {
			return true
		}
	}
	return false
}

func (w *World) AliveCount() int {
	n := 0
	for _, s := range w.Snakes {
		if s.Alive {
			n++
		}
	}
	return n
}
