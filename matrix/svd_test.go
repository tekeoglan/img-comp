package matrix

import (
	"reflect"
	"testing"
)

func TestSVD(t *testing.T) {
	// A non-square test matrix.
	// This is a well-known example where the decomposition is understood.
	m := Matrix{
		{3, 2, 2},
		{2, 3, -2},
	}

	// --- Execute ---
	u, s, v, err := SVD(m)
	if err != nil {
		t.Fatalf("SVD() returned an unexpected error: %v", err)
	}

	// --- Verify ---

	// 1. THE PRIMARY TEST: Reconstruct the matrix A = U * S * Vᵀ
	t.Run("Reconstruction", func(t *testing.T) {
		vT := Transpose(v)
		reconstructedM := Multiply(Multiply(u, s), vT)

		if !matricesApproxEqual(m, reconstructedM, TOLERANCE) {
			t.Errorf("Matrix reconstruction failed. A != U*S*Vᵀ\nOriginal:\n%v\nReconstructed:\n%v", m, reconstructedM)
		}
	})

	// 2. PROPERTY TEST: U must be an orthogonal matrix (Uᵀ * U = I)
	t.Run("U_Orthogonality", func(t *testing.T) {
		uT := Transpose(u)
		uTu := Multiply(uT, u)
		identU := identity(len(u))

		if !matricesApproxEqual(uTu, identU, TOLERANCE) {
			t.Errorf("U is not an orthogonal matrix. Uᵀ*U should be the identity matrix.\nGot:\n%v", uTu)
		}
	})

	// 3. PROPERTY TEST: V must be an orthogonal matrix (Vᵀ * V = I)
	t.Run("V_Orthogonality", func(t *testing.T) {
		vT := Transpose(v)
		vTv := Multiply(vT, v)
		identV := identity(len(v))

		if !matricesApproxEqual(vTv, identV, TOLERANCE) {
			t.Errorf("V is not an orthogonal matrix. Vᵀ*V should be the identity matrix.\nGot:\n%v", vTv)
		}
	})

	// 4. PROPERTY TEST: S must be a diagonal matrix
	t.Run("S_Diagonality", func(t *testing.T) {
		if !isDiagonal(s, TOLERANCE) {
			t.Errorf("S is not a diagonal matrix.\nGot:\n%v", s)
		}
	})
}

// Test for a rank-deficient matrix which will have a zero singular value.
func TestSVD_RankDeficient(t *testing.T) {
	// This matrix has linearly dependent columns, its rank is 1.
	// This will result in a singular value of 0.
	m := Matrix{
		{1, 2},
		{1, 2},
	}

	// Your current code `1 / s[i][i]` will cause a panic (division by zero)
	// when s[i][i] is 0. A robust implementation should handle this.
	// This test checks that the code doesn't panic.
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("SVD panicked on a rank-deficient matrix, likely due to division by zero. It should handle this case gracefully. Panic: %v", r)
		}
	}()

	u, s, v, err := SVD(m)
	if err != nil {
		t.Fatalf("SVD() returned an unexpected error for rank-deficient matrix: %v", err)
	}

	// If it didn't panic, it should still satisfy the reconstruction property.
	vT := Transpose(v)
	reconstructedM := Multiply(Multiply(u, s), vT)
	if !matricesApproxEqual(m, reconstructedM, TOLERANCE) {
		t.Errorf("Matrix reconstruction failed for rank-deficient matrix.\nOriginal:\n%v\nReconstructed:\n%v", m, reconstructedM)
	}
}

func TestTruncateSVD(t *testing.T) {
	// --- Test Data Setup ---
	// Let's simulate the SVD of a 4x3 matrix.
	// U would be 4x4, S would be 4x3, and V would be 3x3.
	u := Matrix{
		{0.1, 0.2, 0.3, 0.4},
		{0.5, 0.6, 0.7, 0.8},
		{0.9, 1.0, 1.1, 1.2},
		{1.3, 1.4, 1.5, 1.6},
	}
	s := Matrix{
		{100, 0, 0},
		{0, 50, 0},
		{0, 0, 2},
		{0, 0, 0},
	}
	v := Matrix{
		{2.1, 2.2, 2.3},
		{2.4, 2.5, 2.6},
		{2.7, 2.8, 2.9},
	}

	tests := []struct {
		name        string
		k           int
		expectedU_k Matrix
		expectedS_k Matrix
		expectedV_k Matrix
		shouldPanic bool
	}{
		{
			name: "standard truncation k=2",
			k:    2,
			expectedU_k: Matrix{
				{0.1, 0.2},
				{0.5, 0.6},
				{0.9, 1.0},
				{1.3, 1.4},
			},
			expectedS_k: Matrix{
				{100, 0},
				{0, 50},
			},
			expectedV_k: Matrix{
				{2.1, 2.2},
				{2.4, 2.5},
				{2.7, 2.8},
			},
			shouldPanic: false,
		},
		{
			name:        "k is zero",
			k:           0,
			expectedU_k: New(4, 0),
			expectedS_k: New(0, 0),
			expectedV_k: New(3, 0),
			shouldPanic: false,
		},
		{
			name: "k equals the full rank",
			k:    3,
			expectedU_k: Matrix{
				{0.1, 0.2, 0.3},
				{0.5, 0.6, 0.7},
				{0.9, 1.0, 1.1},
				{1.3, 1.4, 1.5},
			},
			expectedS_k: Matrix{
				{100, 0, 0},
				{0, 50, 0},
				{0, 0, 2},
			},
			expectedV_k: Matrix{
				{2.1, 2.2, 2.3},
				{2.4, 2.5, 2.6},
				{2.7, 2.8, 2.9},
			},
			shouldPanic: false,
		},
		{
			name:        "k is larger than matrix dimensions (should panic)",
			k:           5, // Larger than the number of columns in U, S, and V
			shouldPanic: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Special handling for the panic test case
			if tt.shouldPanic {
				defer func() {
					if r := recover(); r == nil {
						t.Errorf("The code did not panic when k was out of bounds")
					}
				}()
			}

			// Execute the function
			gotU, gotS, gotV := TruncateSVD(u, s, v, tt.k)

			// The panic will be caught by the defer, so we only run checks if no panic is expected.
			if !tt.shouldPanic {
				if !reflect.DeepEqual(gotU, tt.expectedU_k) {
					t.Errorf("TruncateSVD() got U_k = %v, want %v", gotU, tt.expectedU_k)
				}
				if !reflect.DeepEqual(gotS, tt.expectedS_k) {
					t.Errorf("TruncateSVD() got S_k = %v, want %v", gotS, tt.expectedS_k)
				}
				if !reflect.DeepEqual(gotV, tt.expectedV_k) {
					t.Errorf("TruncateSVD() got V_k = %v, want %v", gotV, tt.expectedV_k)
				}
			}
		})
	}
}
