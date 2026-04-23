package sim

import (
	"fmt"
	"math/rand"
	"sync"
	"time"

	"snakeai/internal/ga"
	"snakeai/internal/game"
	"snakeai/internal/nn"
)

type SnakeState struct {
	ID    int        `json:"id"`
	Color string     `json:"color"`
	Body  []game.Point `json:"body"`
	Score int        `json:"score"`
	Alive bool       `json:"alive"`
}

type State struct {
	Gen              int          `json:"gen"`
	Alive            int          `json:"alive"`
	Population       int          `json:"population"`
	Snakes           []SnakeState `json:"snakes"`
	Food             game.Point   `json:"food"`
	BestScore        int          `json:"best_score"`
	BestFitness      float64      `json:"best_fitness"`
	AvgFitnessHistory []float64   `json:"avg_fitness_history"`
	Running          bool         `json:"running"`
}

type Settings struct {
	PopSize        int     `json:"pop_size"`
	MutationRate   float64 `json:"mutation_rate"`
	MutationStddev float64 `json:"mutation_stddev"`
	StepLimitBase  int     `json:"step_limit_base"`
	GridSize       int     `json:"grid_size"`
	HiddenSize     int     `json:"hidden_size"`
	FPS            int     `json:"fps"`
}

func DefaultSettings() Settings {
	return Settings{
		PopSize:        100,
		MutationRate:   0.05,
		MutationStddev: 0.10,
		StepLimitBase:  300,
		GridSize:       20,
		HiddenSize:     16,
		FPS:            30,
	}
}

type Simulation struct {
	mu       sync.RWMutex
	state    State
	settings Settings

	controlCh chan string // "play","pause","stop"
	settingsCh chan Settings

	rng *rand.Rand
}

func New() *Simulation {
	s := &Simulation{
		settings:   DefaultSettings(),
		controlCh:  make(chan string, 4),
		settingsCh: make(chan Settings, 4),
		rng:        rand.New(rand.NewSource(time.Now().UnixNano())),
	}
	s.state.Running = false
	return s
}

func (s *Simulation) GetState() State {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state
}

func (s *Simulation) SendControl(cmd string) {
	s.controlCh <- cmd
}

func (s *Simulation) ApplySettings(cfg Settings) {
	s.settingsCh <- cfg
}

func (s *Simulation) Run() {
	var (
		paused  = true
		gaInst  *ga.GA
		world   *world
		genNum  = 0
		avgHist []float64
		bestScore int
		bestFit   float64
	)

	tick := time.NewTicker(time.Second / 30)
	defer tick.Stop()

	resetSim := func(cfg Settings) {
		genNum = 0
		bestScore = 0
		bestFit = 0
		avgHist = nil

		gaCfg := ga.Config{
			PopSize:        cfg.PopSize,
			MutationRate:   cfg.MutationRate,
			MutationStddev: cfg.MutationStddev,
			InputSize:      28,
			HiddenSize:     cfg.HiddenSize,
			OutputSize:     4,
		}
		gaInst = ga.New(gaCfg, s.rng)
		world = newWorld(cfg, gaInst.Genomes(), s.rng, cfg.StepLimitBase)
		genNum = 1
	}

	advanceGen := func(cfg Settings) {
		fitnesses := world.fitnesses()
		avg := average(fitnesses)
		avgHist = append(avgHist, avg)
		if len(avgHist) > 100 {
			avgHist = avgHist[len(avgHist)-100:]
		}

		for _, sn := range world.w.Snakes {
			if sn.Score > bestScore {
				bestScore = sn.Score
			}
			if sn.Fitness() > bestFit {
				bestFit = sn.Fitness()
			}
		}

		gaInst.Evolve(fitnesses)
		genNum++
		world = newWorld(cfg, gaInst.Genomes(), s.rng, cfg.StepLimitBase)
	}

	updateState := func(cfg Settings) {
		if world == nil {
			return
		}
		snakes := make([]SnakeState, len(world.w.Snakes))
		for i, sn := range world.w.Snakes {
			body := make([]game.Point, len(sn.Body))
			copy(body, sn.Body)
			snakes[i] = SnakeState{
				ID:    sn.ID,
				Color: sn.Color,
				Body:  body,
				Score: sn.Score,
				Alive: sn.Alive,
			}
		}
		hist := make([]float64, len(avgHist))
		copy(hist, avgHist)

		s.mu.Lock()
		s.state = State{
			Gen:               genNum,
			Alive:             world.w.AliveCount(),
			Population:        cfg.PopSize,
			Snakes:            snakes,
			Food:              world.w.Food,
			BestScore:         bestScore,
			BestFitness:       bestFit,
			AvgFitnessHistory: hist,
			Running:           !paused,
		}
		s.mu.Unlock()
	}

	cfg := s.settings

	for {
		select {
		case cmd := <-s.controlCh:
			switch cmd {
			case "play":
				if world == nil {
					resetSim(cfg)
				}
				paused = false
				tick.Reset(tickDuration(cfg.FPS))
			case "pause":
				paused = true
			case "stop":
				paused = true
				world = nil
				gaInst = nil
				genNum = 0
				bestScore = 0
				bestFit = 0
				avgHist = nil
				s.mu.Lock()
				s.state = State{}
				s.mu.Unlock()
			}
			updateState(cfg)

		case newCfg := <-s.settingsCh:
			cfg = newCfg
			s.mu.Lock()
			s.settings = cfg
			s.mu.Unlock()
			paused = true
			resetSim(cfg)
			updateState(cfg)

		case <-tick.C:
			if paused || world == nil {
				continue
			}
			world.step()
			if !world.w.AnyAlive() {
				advanceGen(cfg)
				tick.Reset(tickDuration(cfg.FPS))
			}
			updateState(cfg)
		}
	}
}

func tickDuration(fps int) time.Duration {
	if fps <= 0 {
		fps = 30
	}
	return time.Second / time.Duration(fps)
}

func average(fs []float64) float64 {
	if len(fs) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range fs {
		sum += v
	}
	return sum / float64(len(fs))
}

// world wraps game.World + neural networks
type world struct {
	w        *game.World
	nets     []*nn.Network
	hiddenSz int
}

func newWorld(cfg Settings, genomes [][]float64, rng *rand.Rand, stepBase int) *world {
	colors := make([]string, cfg.PopSize)
	for i := range colors {
		// bright saturated colors: high saturation, varied hue
		hue := float64(i) / float64(cfg.PopSize)
		colors[i] = hslToHex(hue, 0.9, 0.55)
	}

	gw := game.NewWorld(cfg.GridSize, cfg.PopSize, cfg.StepLimitBase, colors, rng)

	nets := make([]*nn.Network, cfg.PopSize)
	for i := range nets {
		net := nn.NewNetwork(28, cfg.HiddenSize, 4)
		if i < len(genomes) {
			net.Weights = genomes[i]
		}
		nets[i] = net
	}

	return &world{w: gw, nets: nets, hiddenSz: cfg.HiddenSize}
}

func (w *world) step() {
	dirs := make([]game.Direction, len(w.w.Snakes))
	for i, sn := range w.w.Snakes {
		if !sn.Alive {
			dirs[i] = sn.Dir
			continue
		}
		inputs := sn.Compute28Inputs(w.w.Food, w.w.GridSize)
		out := w.nets[i].Argmax(inputs[:])
		dirs[i] = game.Direction(out)
	}
	w.w.Step(dirs)
}

func (w *world) fitnesses() []float64 {
	fs := make([]float64, len(w.w.Snakes))
	for i, sn := range w.w.Snakes {
		fs[i] = sn.Fitness()
	}
	return fs
}

// hslToHex converts HSL to a hex color string.
func hslToHex(h, s, l float64) string {
	r, g, b := hslToRGB(h, s, l)
	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}

func hslToRGB(h, s, l float64) (uint8, uint8, uint8) {
	if s == 0 {
		v := uint8(l * 255)
		return v, v, v
	}
	var q float64
	if l < 0.5 {
		q = l * (1 + s)
	} else {
		q = l + s - l*s
	}
	p := 2*l - q
	r := hue2rgb(p, q, h+1.0/3)
	g := hue2rgb(p, q, h)
	b := hue2rgb(p, q, h-1.0/3)
	return uint8(r * 255), uint8(g * 255), uint8(b * 255)
}

func hue2rgb(p, q, t float64) float64 {
	if t < 0 {
		t++
	}
	if t > 1 {
		t--
	}
	switch {
	case t < 1.0/6:
		return p + (q-p)*6*t
	case t < 1.0/2:
		return q
	case t < 2.0/3:
		return p + (q-p)*(2.0/3-t)*6
	default:
		return p
	}
}
