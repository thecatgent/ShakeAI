package nn

import "math"

type Network struct {
	InputSize  int
	HiddenSize int
	OutputSize int
	Weights    []float64 // flat: input→hidden then hidden→output
}

func NewNetwork(inputSize, hiddenSize, outputSize int) *Network {
	size := inputSize*hiddenSize + hiddenSize + hiddenSize*outputSize + outputSize
	return &Network{
		InputSize:  inputSize,
		HiddenSize: hiddenSize,
		OutputSize: outputSize,
		Weights:    make([]float64, size),
	}
}

func WeightCount(inputSize, hiddenSize, outputSize int) int {
	return inputSize*hiddenSize + hiddenSize + hiddenSize*outputSize + outputSize
}

func (n *Network) Forward(inputs []float64) []float64 {
	in := n.InputSize
	h := n.HiddenSize
	out := n.OutputSize

	// Offsets into flat weights
	w1 := n.Weights[:in*h]
	b1 := n.Weights[in*h : in*h+h]
	w2 := n.Weights[in*h+h : in*h+h+h*out]
	b2 := n.Weights[in*h+h+h*out:]

	// Hidden layer
	hidden := make([]float64, h)
	for j := 0; j < h; j++ {
		sum := b1[j]
		for i := 0; i < in; i++ {
			sum += inputs[i] * w1[j*in+i]
		}
		hidden[j] = relu(sum)
	}

	// Output layer
	output := make([]float64, out)
	for k := 0; k < out; k++ {
		sum := b2[k]
		for j := 0; j < h; j++ {
			sum += hidden[j] * w2[k*h+j]
		}
		output[k] = sum
	}

	return softmax(output)
}

func relu(x float64) float64 {
	if x > 0 {
		return x
	}
	return 0
}

func softmax(x []float64) []float64 {
	max := x[0]
	for _, v := range x[1:] {
		if v > max {
			max = v
		}
	}
	sum := 0.0
	out := make([]float64, len(x))
	for i, v := range x {
		out[i] = math.Exp(v - max)
		sum += out[i]
	}
	for i := range out {
		out[i] /= sum
	}
	return out
}

func (n *Network) Argmax(inputs []float64) int {
	out := n.Forward(inputs)
	best, bestVal := 0, out[0]
	for i, v := range out[1:] {
		if v > bestVal {
			bestVal = v
			best = i + 1
		}
	}
	return best
}
