package matrix

import (
	"math"
	"sort"
	"testing"
)

// Helper to check if two vectors are approximately equal element-wise
func vectorsApproxEqual(a, b []float64, tolerance float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if math.Abs(a[i]-b[i]) > tolerance {
			return false
		}
	}
	return true
}

func TestGetEigenPairs(t *testing.T) {
	// The QR algorithm is guaranteed to work for symmetric matrices.
	// We'll use a simple 2x2 symmetric matrix for which we know the answer.
	// A = [[6, 2], [2, 3]]
	// Its characteristic equation is λ² - 9λ + 14 = 0, which gives (λ-7)(λ-2) = 0.
	// The eigenvalues are λ₁=7, λ₂=2.
	m := Matrix{
		{6, 2},
		{2, 3},
	}
	expectedEigenvalues := []float64{7, 2}
	eigenvalues, eigenvectors, _ := GetEigenPairs(m)

	// 1. CHECK THE EIGENVALUES
	if len(eigenvalues) != len(expectedEigenvalues) {
		t.Fatalf("GetEigenPairs() returned %d eigenvalues, want %d", len(eigenvalues), len(expectedEigenvalues))
	}

	// To check if the *set* of eigenvalues is correct without depending on order,
	// we sort a *copy* of the computed eigenvalues.
	sortedComputedEigenvalues := make([]float64, len(eigenvalues))
	copy(sortedComputedEigenvalues, eigenvalues)
	// The order of eigenvalues is not guaranteed, so we sort both lists before comparing.
	sort.Float64s(sortedComputedEigenvalues)
	sort.Float64s(expectedEigenvalues)

	if !vectorsApproxEqual(sortedComputedEigenvalues, expectedEigenvalues, TOLERANCE) {
		t.Errorf("GetEigenPairs() eigenvalues = %v, want %v", eigenvalues, expectedEigenvalues)
	}

	// 2. VERIFY THE EIGENVECTORS USING THE DEFINITION A*v = λ*v
	t.Run("EigenvectorVerification", func(t *testing.T) {
		if len(eigenvalues) != len(GetCol(eigenvectors, 0)) {
			t.Fatalf("Number of eigenvectors does not match number of eigenvalues.")
		}

		// For each computed eigenpair (λ, v), check if the definition holds.
		for i, lambda := range eigenvalues {
			// Eigenvectors are the COLUMNS of the returned matrix
			v := GetCol(eigenvectors, i)

			// Calculate the left-hand side: A * v
			// We multiply the original matrix 'm' by the column vector 'v'.
			lhsMatrix := Multiply(m, Transpose(Matrix{v}))
			lhsVector := GetCol(lhsMatrix, 0)

			// Calculate the right-hand side: λ * v
			rhsVector := make([]float64, len(v))
			for j := range v {
				rhsVector[j] = lambda * v[j]
			}

			// Check if A*v is approximately equal to λ*v
			if !vectorsApproxEqual(lhsVector, rhsVector, TOLERANCE) {
				t.Errorf("Eigenvector for eigenvalue λ=%.4f is incorrect.\n  A*v = %v\n  λ*v = %v", lambda, lhsVector, rhsVector)
			}
		}
	})
}

func TestGetEigenPairs_EmptyMatrix(t *testing.T) {
	eVal, eVec, _ := GetEigenPairs(Matrix{})
	if eVal != nil || eVec != nil {
		t.Errorf("GetEigenPairs() on an empty matrix should return nil, nil, but got %v, %v", eVal, eVec)
	}
}
