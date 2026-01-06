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
	// im dumb

	width := 512
	height := 512

	createImage(io.WriteCloser(file), width, height)
}

func createImage(writeCloser io.WriteCloser, width, height int) {
	// Write the ppm header
	// newlines are allowed
	// I wonder if the P6 can be
	// jammed in a single write call [noice]
	fmt.Fprintf(writeCloser, "P6 %d %d 255\n", width, height)

	// coordinates
	// y first because height
	for y := range height {
		for x := range width {
			shader(writeCloser, float64(x)/float64(width), float64(y)/float64(height))
		}
	}
}

func capRadius(radius float64) float64 {
	if radius < 0.0 {
		return 0.0
	}
	if radius > 1.0 {
		return 1.0
	}

	return radius
}

func inverseRadiusFromPolarCoordinates(x, y float64) float64 {
	return math.Pow(x, 2) + math.Pow(y, 2) - math.Pow(x, 0.66667)*y
}

func shader(writeCloser io.WriteCloser, x, y float64) {
	// x and y are normalized coords

	// the color at radius r should be something solid
	// x ranges from 0 to 1
	// we want x to range from -1 to 1
	x_new := -(x - 0.5) * 2.0
	y_new := -(y - 0.5) * 2.0

	r := capRadius(inverseRadiusFromPolarCoordinates(x_new, y_new))

	if math.IsNaN(r) {
		x_new := (x - 0.5) * 2.0
		r = capRadius(inverseRadiusFromPolarCoordinates(x_new, y_new))
	}

	bin_factor := 0.05
	r_discretized := float64(int(r/bin_factor)) * bin_factor

	// interpolated_x := byte(int(x * 255.0))
	// interpolated_y := byte(int(y * 255.0))
	interp_r := byte(r_discretized * 255.0)
	writeCloser.Write([]byte{interp_r, interp_r, interp_r})
}
