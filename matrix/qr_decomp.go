package matrix

import (
	"errors"
	"fmt"
	"math"
)

const NormErr = 1e-9

// gram-schimidt decomposition
// A = QR
func GSDecomp(m Matrix) (q Matrix, r Matrix, e error) {
	if len(m) == 0 {
		return nil, nil, errors.New("Matrix is empty")
	}
	q = New(len(m), len(m[0]))
	r = New(len(m[0]), len(m[0]))
	// rows of the transpose is the columns of the original
	// matrix, hence we can easily access the columns of the original
	aT := Transpose(m)

	// constructing the matrix Q
	for i := 0; i < len(aT); i++ {
		v := GetRow(aT, i)
		for j := 0; j < i; j++ {
			// v - <v,q>q
			q_j := GetCol(q, j)
			c := Dot(v, q_j)
			sub := MultiByCons(c, q_j)
			v, _ = Subs(v, sub)
		}

		n := math.Sqrt(Dot(v, v))
		// if n is zoro then the columns of the matrix are dependent
		// because we're dealing with floating numbers we can't use zero, so use a small tolerance.
		if n < NormErr {
			return nil, nil, fmt.Errorf("Columns are linearly dependent; failed at column %d", i)
		}

		// q = v/||v||
		q_i := 1 / n
		v = MultiByCons(q_i, v)
		// constructing the matrix R
		// r_ij = <q_i,a_j>
		for k := i; k < len(r[0]); k++ {
			r[i][k] = Dot(v, aT[k])
		}
		SetCol(q, i, v)
	}
	return q, r, nil
}
