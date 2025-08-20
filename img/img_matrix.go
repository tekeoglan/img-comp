package img

import (
	"image"
	"image/color"

	"github.com/tekeoglan/img-comp/matrix"
)

func ToGrayscale(img image.Image) *image.Gray {
	bounds := img.Bounds()
	grayImg := image.NewGray(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			grayImg.Set(x, y, img.At(x, y))
		}
	}
	return grayImg
}

func ToMatrix(img *image.Gray) matrix.Matrix {
	bounds := img.Bounds()
	rows := bounds.Max.Y - bounds.Min.Y
	cols := bounds.Max.X - bounds.Min.X

	mat := matrix.New(rows, cols)

	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			// image.Gray.At() returns a color.Gray object which has one field, Y.
			// The pixel value is a uint8, so we convert it to float64.
			mat[y][x] = float64(img.GrayAt(x+bounds.Min.X, y+bounds.Min.Y).Y)
		}
	}
	return mat
}

func FromMatrix(mat matrix.Matrix) *image.Gray {
	rows := len(mat)
	if rows == 0 {
		return image.NewGray(image.Rect(0, 0, 0, 0))
	}
	cols := len(mat[0])

	img := image.NewGray(image.Rect(0, 0, cols, rows))

	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			// Clamp the value to the valid [0, 255] range for a pixel
			pixelValue := mat[y][x]
			if pixelValue < 0 {
				pixelValue = 0
			}
			if pixelValue > 255 {
				pixelValue = 255
			}
			img.SetGray(x, y, color.Gray{Y: uint8(pixelValue)})
		}
	}
	return img
}
