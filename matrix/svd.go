package matrix

import (
	"math"
	"slices"
)

func SVD(m Matrix) (u, s, v Matrix, e error) {
	mT := Transpose(m)
	b := Multiply(mT, m)
	epsilon := TOLERANCE
	// perturbation
	for i := 0; i < len(b); i++ {
		b[i][i] += epsilon
	}

	eVal, eVec, err := GetEigenPairs(b)
	if err != nil {
		return nil, nil, nil, err
	}

	ePairs := make([]EigenPair, len(eVal))
	// construct eigenpairs
	for i, ev := range eVal {
		ePairs[i] = EigenPair{eVal: ev, eVec: GetCol(eVec, i)}
	}

	// constructing the sigma matrix
	// s is a diagonal matrix with the singular values on the diagonal size (mxn)
	// sort the singular values that are on the diagonal in decending order
	slices.SortFunc(ePairs, func(a, b EigenPair) int {
		if b.eVal > a.eVal {
			return 1
		}
		if b.eVal < a.eVal {
			return -1
		}
		return 0
	})
	s = New(len(m), len(m[0]))
	// set the singular values on the diagonal
	i := 0
	for i < len(s) && i < len(s[0]) {
		s[i][i] = math.Sqrt(ePairs[i].eVal)
		i++
	}

	// v is an orthogonal matrix with the eigenvectors
	// size (nxn)
	// we change the order of the eigenvalues which broke the correspondence
	// between eigenvalue and eigenvector
	// thus, we apply the canges the original eigenvectors matrix
	for i := range eVec {
		SetCol(eVec, i, ePairs[i].eVec)
	}
	v = eVec

	// u is an orthogonal matrix
	// size (mxm)
	// constructing u
	// using the fallowing identities
	// AV = US
	// Axv_i = sg_ixu_i
	u = New(len(m), len(m))
	for i, _ := range u {
		av_i := MultiplyByVec(m, GetCol(v, i))
		// If the singular value is non-zero, calculate the column of U normally.
		if s[i][i] > TOLERANCE { // Use a tolerance, not s[i][i] != 0
			col := MultiByCons((1 / s[i][i]), av_i)
			SetCol(u, i, col)
		} else {
			// If the singular value is zero, the corresponding column of U cannot be
			// found with this formula. It belongs to the null space of A.
			// For a basic SVD, we can leave this column as a zero vector.
			// More advanced (and much more complex) methods would find an
			// orthonormal basis for this null space.
			// For now, this prevents the panic and allows the decomposition to complete.
			SetCol(u, i, make([]float64, len(u)))
		}
	}

	return u, s, v, nil
}

func TruncateSVD(u, s, v Matrix, k int) (Matrix, Matrix, Matrix) {
	// U_k is the first k columns of U
	u_k := New(len(u), k)
	for i := range u_k {
		for j := 0; j < k; j++ {
			u_k[i][j] = u[i][j]
		}
	}

	// S_k is the top-left k x k block of S
	s_k := New(k, k)
	for i := 0; i < k; i++ {
		s_k[i][i] = s[i][i]
	}

	// V_k is the first k columns of V
	v_k := New(len(v), k)
	for i := range v_k {
		for j := 0; j < k; j++ {
			v_k[i][j] = v[i][j]
		}
	}

	return u_k, s_k, v_k
}
