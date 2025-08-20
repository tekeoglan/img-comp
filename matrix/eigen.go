package matrix

import (
	"errors"
	"fmt"
	"math"

	"github.com/tekeoglan/img-comp/utils"
)

type EigenPair struct {
	eVal float64
	eVec []float64
}

const TOLERANCE = 1e-6
const MAX_ITERATION = 1000

func GetEigenPairs(m Matrix) (eVal []float64, eVec Matrix, e error) {
	if len(m) == 0 {
		return nil, nil, errors.New("Empty matrix.")
	}
	// the matrix which will converge to a diagonal matrix
	// with the eigen values of the original matrix on the diagonal
	b := Copy(m)
	// eigenvectors
	eVec = identity(len(m[0]))
	var diagonal byte = 0
	iter := 0
	for diagonal == 0 && iter < MAX_ITERATION {
		fmt.Printf("Iter:%d\n", iter)
		// Ak = Qk*Rk
		q, r, err := GSDecomp(b)
		if err != nil {
			break
		}
		var c byte = 0
		// matrix multiplication
		// Ak+1 = Rk*Qk
		for i, rw := range b {
			for j := range rw {
				// reset the original matrix
				b[i][j] = 0
				for l, ca := range r[i] {
					b[i][j] += (ca * q[l][j])
				}
				// check if the matrix is diagonal
				// by comparing the entries below the diagonal
				// with a small treshold which is close to zero
				if i != j && b[i][j] > math.Abs(TOLERANCE) {
					c |= 1
				}
			}
		}
		// the matrix contains the eigenvectors of the original matrix
		// V = Q1*Q2*..*QN
		eVec = Multiply(eVec, q)
		// if the matrix is diagonal (0 NOR 0) = 1
		// end the loop
		diagonal = utils.BolNOR(diagonal, c)
		iter++
	}

	// list of eigen values
	i := 0
	for i < len(b) && i < len(b[0]) {
		eVal = append(eVal, b[i][i])
		i++
	}

	return eVal, eVec, nil
}
