package img

import (
	"image"
	"log"

	"github.com/tekeoglan/img-comp/matrix"
)

func Compress(img image.Image, k int) *image.Gray {
	// convert img to gray img
	grayImg := ToGrayscale(img)
	// convert gray img to matrix
	originalMatrix := ToMatrix(grayImg)

	// perform SVD decomposition
	u, s, v, err := matrix.SVD(originalMatrix)
	if err != nil {
		log.Fatalf("SVD failed: %v", err)
	}

	// compress the raw img
	u_k, s_k, v_k := matrix.TruncateSVD(u, s, v, k)
	v_k_T := matrix.Transpose(v_k)
	reconstructedMatrix := matrix.Multiply(matrix.Multiply(u_k, s_k), v_k_T)
	compressedImage := FromMatrix(reconstructedMatrix)

	return compressedImage
}
