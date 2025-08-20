package img

import (
	"image"
	"image/color"
	"reflect"
	"testing"

	"github.com/tekeoglan/img-comp/matrix" // Make sure this import path matches your project structure
)

func TestToGrayscale(t *testing.T) {
	rgbaImg := createTestRGBAImage()

	// Expected grayscale values are based on the standard luminance formula,
	// correctly rounded to the nearest integer.
	expected := image.NewGray(image.Rect(0, 0, 2, 2))
	expected.SetGray(0, 0, color.Gray{Y: 76})  // Red
	expected.SetGray(1, 0, color.Gray{Y: 150}) // Green (Corrected from 149 to 150)
	expected.SetGray(0, 1, color.Gray{Y: 29})  // Blue
	expected.SetGray(1, 1, color.Gray{Y: 255}) // White

	got := ToGrayscale(rgbaImg)

	// Compare dimensions
	if !got.Bounds().Eq(expected.Bounds()) {
		t.Fatalf("ToGrayscale() bounds = %v, want %v", got.Bounds(), expected.Bounds())
	}

	// Compare pixel values
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got.GrayAt(x, y) != expected.GrayAt(x, y) {
				t.Errorf("ToGrayscale() pixel at (%d,%d) = %v, want %v", x, y, got.GrayAt(x, y), expected.GrayAt(x, y))
			}
		}
	}
}

func TestToMatrix(t *testing.T) {
	// Create a test gray image
	grayImg := image.NewGray(image.Rect(0, 0, 2, 2))
	grayImg.SetGray(0, 0, color.Gray{Y: 10})
	grayImg.SetGray(1, 0, color.Gray{Y: 50})
	grayImg.SetGray(0, 1, color.Gray{Y: 120})
	grayImg.SetGray(1, 1, color.Gray{Y: 255})

	tests := []struct {
		name     string
		input    *image.Gray
		expected matrix.Matrix
	}{
		{
			name:  "standard conversion",
			input: grayImg,
			expected: matrix.Matrix{
				{10, 50},
				{120, 255},
			},
		},
		{
			name:     "empty image",
			input:    image.NewGray(image.Rect(0, 0, 0, 0)),
			expected: matrix.Matrix{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ToMatrix(tt.input)
			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("ToMatrix() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestFromMatrix(t *testing.T) {
	// A matrix with values that need clamping and a standard value.
	mat := matrix.Matrix{
		{10.5, -50.0},    // Normal (will be truncated), Negative (should be clamped to 0)
		{300.123, 255.0}, // Above 255 (should be clamped), Exactly 255
	}

	// The expected image should have the values clamped and converted to uint8.
	expected := image.NewGray(image.Rect(0, 0, 2, 2))
	expected.SetGray(0, 0, color.Gray{Y: 10})  // 10.5 truncates to 10
	expected.SetGray(1, 0, color.Gray{Y: 0})   // -50.0 clamps to 0
	expected.SetGray(0, 1, color.Gray{Y: 255}) // 300.123 clamps to 255
	expected.SetGray(1, 1, color.Gray{Y: 255}) // 255.0 stays 255

	got := FromMatrix(mat)

	if !got.Bounds().Eq(expected.Bounds()) {
		t.Fatalf("FromMatrix() bounds = %v, want %v", got.Bounds(), expected.Bounds())
	}

	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got.GrayAt(x, y) != expected.GrayAt(x, y) {
				t.Errorf("FromMatrix() pixel at (%d,%d) = %v, want %v", x, y, got.GrayAt(x, y), expected.GrayAt(x, y))
			}
		}
	}
}

// TestConversionRoundTrip is an integration test to ensure the functions work together.
func TestConversionRoundTrip(t *testing.T) {
	// 1. Start with a matrix of valid pixel values.
	originalMatrix := matrix.Matrix{
		{0, 64},
		{128, 255},
	}

	// 2. Convert from Matrix to Image.
	img := FromMatrix(originalMatrix)

	// 3. Convert from Image back to Matrix.
	finalMatrix := ToMatrix(img)

	// 4. The final matrix should be identical to the original.
	if !reflect.DeepEqual(originalMatrix, finalMatrix) {
		t.Errorf("Round-trip conversion failed.\nOriginal: %v\nFinal:    %v", originalMatrix, finalMatrix)
	}
}

// Helper function to create a simple 2x2 RGBA test image
func createTestRGBAImage() *image.RGBA {
	rect := image.Rect(0, 0, 2, 2)
	img := image.NewRGBA(rect)
	// Set pixels: Red, Green, Blue, White
	img.Set(0, 0, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	img.Set(1, 0, color.RGBA{R: 0, G: 255, B: 0, A: 255})
	img.Set(0, 1, color.RGBA{R: 0, G: 0, B: 255, A: 255})
	img.Set(1, 1, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	return img
}
