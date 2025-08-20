package matrix

import (
	"errors"
	"reflect"
	"testing"
)

func TestGSDecomp(t *testing.T) {
	// A small tolerance for floating point comparisons
	const tolerance = 1e-9

	// A sample matrix with linearly independent columns
	a := Matrix{
		{1, 1, 0},
		{1, 0, 1},
		{0, 1, 1},
	}

	tests := []struct {
		name        string
		matrix      Matrix
		expectedErr error
		checkResult bool // Flag to indicate if we should check Q and R properties
	}{
		{
			name:        "empty matrix",
			matrix:      Matrix{},
			expectedErr: errors.New("Matrix is empty"),
			checkResult: false,
		},
		{
			name:        "standard 3x3 matrix with independent columns",
			matrix:      a,
			expectedErr: nil,
			checkResult: true,
		},
		{
			name: "2x2 matrix",
			matrix: Matrix{
				{3, 1},
				{4, 2},
			},
			expectedErr: nil,
			checkResult: true,
		},
		{
			name: "linearly dependent columns",
			matrix: Matrix{
				{1, 2},
				{1, 2},
			},
			expectedErr: errors.New("Columns are linearly dependent; failed at column 1"),
			checkResult: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// NOTE: This test requires a corrected version of MultiByCons that does NOT modify
			// its input vector in-place. Otherwise, these tests will fail.
			// It also requires a corrected Multiply function.
			q, r, err := GSDecomp(tt.matrix)

			if !reflect.DeepEqual(err, tt.expectedErr) {
				t.Errorf("GSDecomp() error = %v, want %v", err, tt.expectedErr)
				return
			}

			if !tt.checkResult {
				return
			}

			// 1. Primary Check: A = QR
			a_reconstructed := Multiply(q, r)
			if !matricesApproxEqual(tt.matrix, a_reconstructed, tolerance) {
				t.Errorf("A != QR. \nOriginal A:\n%v\nReconstructed A (Q*R):\n%v\nQ:\n%v\nR:\n%v", tt.matrix, a_reconstructed, q, r)
			}

			// 2. Property Check: Q should have orthonormal columns (Q^T * Q = I)
			qT := Transpose(q)
			qTq := Multiply(qT, q)
			ident := identity(len(qTq))
			if !matricesApproxEqual(qTq, ident, tolerance) {
				t.Errorf("Q does not have orthonormal columns. Q^T * Q should be identity.\nGot:\n%v\nWant:\n%v", qTq, ident)
			}

			// 3. Property Check: R should be upper triangular
			if !isUpperTriangular(r, tolerance) {
				t.Errorf("R is not upper triangular.\nR:\n%v", r)
			}
		})
	}
}
