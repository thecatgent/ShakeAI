package ga

import (
	"math/rand"
	"sort"

	"snakeai/internal/nn"
)

type Individual struct {
	Genome  []float64
	Fitness float64
}

type Config struct {
	PopSize        int
	MutationRate   float64
	MutationStddev float64
	InputSize      int
	HiddenSize     int
	OutputSize     int
}

type GA struct {
	Config Config
	Pop    []Individual
	rng    *rand.Rand
}

func New(cfg Config, rng *rand.Rand) *GA {
	g := &GA{Config: cfg, rng: rng}
	wc := nn.WeightCount(cfg.InputSize, cfg.HiddenSize, cfg.OutputSize)
	g.Pop = make([]Individual, cfg.PopSize)
	for i := range g.Pop {
		genome := make([]float64, wc)
		for j := range genome {
			// Small init so softmax outputs are nearly uniform (≈0.25 each).
			// Snakes explore pseudo-randomly and survive long enough to find
			// food by chance, giving the GA a signal to amplify.
			genome[j] = rng.NormFloat64() * 0.05
		}
		g.Pop[i] = Individual{Genome: genome}
	}
	return g
}

func (g *GA) Evolve(fitnesses []float64) {
	for i := range g.Pop {
		g.Pop[i].Fitness = fitnesses[i]
	}

	sort.Slice(g.Pop, func(a, b int) bool {
		return g.Pop[a].Fitness > g.Pop[b].Fitness
	})

	// Top 20% pass unchanged
	eliteCount := g.Config.PopSize / 5
	if eliteCount < 2 {
		eliteCount = 2
	}
	next := make([]Individual, g.Config.PopSize)

	for i := 0; i < eliteCount; i++ {
		genome := make([]float64, len(g.Pop[i].Genome))
		copy(genome, g.Pop[i].Genome)
		next[i] = Individual{Genome: genome}
	}

	// Offspring: fitness-proportional selection among elites, then mutate.
	// A food-eater (fitness ~5000) is picked ~100× more often than a wanderer
	// (~50), so good genes spread rapidly even when rare in the elite pool.
	for i := eliteCount; i < g.Config.PopSize; i++ {
		parentIdx := g.fitnessProportionalSelect(eliteCount)
		child := make([]float64, len(g.Pop[parentIdx].Genome))
		copy(child, g.Pop[parentIdx].Genome)
		g.mutate(child)
		next[i] = Individual{Genome: child}
	}

	g.Pop = next
}

// fitnessProportionalSelect picks an index from [0, n) with probability
// proportional to each individual's fitness (roulette-wheel selection).
func (g *GA) fitnessProportionalSelect(n int) int {
	total := 0.0
	for i := 0; i < n; i++ {
		total += g.Pop[i].Fitness
	}
	if total <= 0 {
		return g.rng.Intn(n)
	}
	r := g.rng.Float64() * total
	cum := 0.0
	for i := 0; i < n; i++ {
		cum += g.Pop[i].Fitness
		if cum >= r {
			return i
		}
	}
	return n - 1
}

func (g *GA) mutate(genome []float64) {
	for i := range genome {
		if g.rng.Float64() < g.Config.MutationRate {
			genome[i] += g.rng.NormFloat64() * g.Config.MutationStddev
		}
	}
}

func (g *GA) Genomes() [][]float64 {
	out := make([][]float64, len(g.Pop))
	for i, ind := range g.Pop {
		out[i] = ind.Genome
	}
	return out
}
