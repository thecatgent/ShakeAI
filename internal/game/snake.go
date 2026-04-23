package game

type Point struct {
	X, Y int
}

type Direction int

const (
	DirUp Direction = iota
	DirDown
	DirLeft
	DirRight
)

var dirDeltas = map[Direction]Point{
	DirUp:    {0, -1},
	DirDown:  {0, 1},
	DirLeft:  {-1, 0},
	DirRight: {1, 0},
}

type Snake struct {
	ID             int
	Body           []Point
	Dir            Direction
	Alive          bool
	Score          int
	Steps          int
	StepLimit      int
	Color          string
	ProximityScore float64 // accumulated 1/(manhattan_dist+1) each step
}

func NewSnake(id int, startX, startY, gridSize, stepLimit int, color string) *Snake {
	body := []Point{{startX, startY}, {startX, startY + 1}, {startX, startY + 2}}
	return &Snake{
		ID:        id,
		Body:      body,
		Dir:       DirUp,
		Alive:     true,
		Color:     color,
		StepLimit: stepLimit,
	}
}

func (s *Snake) Head() Point { return s.Body[0] }

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func (s *Snake) Step(dir Direction, food Point, gridSize int) (ate bool) {
	if !s.Alive {
		return false
	}
	s.Steps++
	s.Dir = dir

	delta := dirDeltas[dir]
	head := Point{s.Head().X + delta.X, s.Head().Y + delta.Y}

	// Wall collision
	if head.X < 0 || head.Y < 0 || head.X >= gridSize || head.Y >= gridSize {
		s.Alive = false
		return false
	}

	// Self collision
	for _, b := range s.Body {
		if b == head {
			s.Alive = false
			return false
		}
	}

	ate = head == food
	s.Body = append([]Point{head}, s.Body...)
	if !ate {
		s.Body = s.Body[:len(s.Body)-1]
	} else {
		s.Score++
		// Grow step budget on each food eaten; base is whatever was set at spawn
		s.StepLimit += 100
	}

	// Accumulate proximity reward toward current food
	dx := abs(s.Head().X - food.X)
	dy := abs(s.Head().Y - food.Y)
	s.ProximityScore += 1.0 / float64(dx+dy+1)

	if s.Steps >= s.StepLimit {
		s.Alive = false
	}

	return ate
}

// Fitness heavily rewards food eating; snakes that never eat are nearly
// worthless so selection pressure stays on food-seeking from gen 1.
func (s *Snake) Fitness() float64 {
	if s.Score == 0 {
		// No food eaten: tiny survival bonus + proximity signal
		return float64(s.Steps)*0.1 + s.ProximityScore
	}
	// Ate food: large reward that dwarfs pure survival
	return float64(s.Score*s.Score)*5000 + float64(s.Steps) + s.ProximityScore*10
}

// Compute28Inputs returns 28 neural network inputs (8 rays×3 + 4 direction one-hot).
func (s *Snake) Compute28Inputs(food Point, gridSize int) [28]float64 {
	var inputs [28]float64
	head := s.Head()

	bodySet := make(map[Point]bool, len(s.Body))
	for _, b := range s.Body[1:] {
		bodySet[b] = true
	}

	type ray struct{ dx, dy int }
	rays := []ray{{0, -1}, {0, 1}, {-1, 0}, {1, 0}, {-1, -1}, {1, -1}, {-1, 1}, {1, 1}}

	for i, r := range rays {
		wallDist, foodDist, bodyDist := 0.0, 0.0, 0.0
		x, y := head.X+r.dx, head.Y+r.dy
		dist := 1
		for x >= 0 && y >= 0 && x < gridSize && y < gridSize {
			p := Point{x, y}
			if foodDist == 0 && p == food {
				foodDist = 1.0 / float64(dist)
			}
			if bodyDist == 0 && bodySet[p] {
				bodyDist = 1.0 / float64(dist)
			}
			x += r.dx
			y += r.dy
			dist++
		}
		wallDist = 1.0 / float64(dist)
		inputs[i*3] = wallDist
		inputs[i*3+1] = foodDist
		inputs[i*3+2] = bodyDist
	}

	// Direction one-hot
	inputs[24+int(s.Dir)] = 1.0
	return inputs
}
