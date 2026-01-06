package main

import (
	"fmt"
	"io"
	"log"
	"math"
	"os"
)

func main() {
	file, err := os.Create("out.ppm")
	if err != nil {
		log.Fatalf("failed to create output file: %v", err)
	}
	defer file.Close()

	width := 512
	height := 512

	createImage(io.WriteCloser(file), width, height)
}

func createImage(writeCloser io.WriteCloser, width, height int) {
	// Write the ppm header newlines or spaces are allowed
	fmt.Fprintf(writeCloser, "P6 %d %d 255\n", width, height)

	// coordinates
	// y first because height
	for y := range height {
		for x := range width {
			shader(writeCloser, float64(x)/float64(width), float64(y)/float64(height))
		}
	}
}

func lerp(a, b, gamma float64) float64 {
	if gamma > 1.0 {
		gamma = 0.0
	}
	return a + (b-a)*gamma
}

func shader(writeCloser io.WriteCloser, x, y float64) {
	// x and y are normalized coords

	// the color at radius r should be something solid
	// x ranges from 0 to 1
	// we want x to range from -1 to 1
	x_new := (x - 0.5) * 2.0
	y_new := -(y - 0.5) * 2.0

	r := x_new*x_new + y_new*y_new - y_new*math.Abs(x_new)
	bin_factor := 0.1

	r_discretized := float64(int(r/bin_factor)) * bin_factor

	// // color
	// red_norm := r_discretized
	// green_norm := r_discretized + .33
	// blue_norm := r_discretized + .66

	// dark pink = #ea3c71
	// baby pink = #f9c7cd
	red := byte(lerp(float64(0xea), float64(0xf9), r_discretized))
	green := byte(lerp(float64(0x3c), float64(0xc7), r_discretized))
	blue := byte(lerp(float64(0x7a), float64(0xcd), r_discretized))
	writeCloser.Write([]byte{red, green, blue})
}
