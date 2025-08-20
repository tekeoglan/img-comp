package matrix

import (
	"errors"
	"math"
	"reflect"
	"testing"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name     string
		rows     int
		cols     int
		expected Matrix
	}{
		{"zero rows", 0, 5, Matrix{}},
		{"zero cols", 5, 0, Matrix{}},
		{"zero rows and cols", 0, 0, Matrix{}},
		{"valid matrix", 2, 3, Matrix{{0, 0, 0}, {0, 0, 0}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := New(tt.rows, tt.cols); !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("New() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestTranspose(t *testing.T) {
	tests := []struct {
		name     string
		input    Matrix
		expected Matrix
	}{
		{
			name:     "empty matrix",
			input:    Matrix{},
			expected: Matrix{},
		},
		{
			name:     "square matrix",
			input:    Matrix{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}},
			expected: Matrix{{1, 4, 7}, {2, 5, 8}, {3, 6, 9}},
		},
		{
			name:     "rectangular matrix",
			input:    Matrix{{1, 2, 3}, {4, 5, 6}},
			expected: Matrix{{1, 4}, {2, 5}, {3, 6}},
		},
		{
			name:     "single row matrix",
			input:    Matrix{{1, 2, 3, 4, 5}},
			expected: Matrix{{1}, {2}, {3}, {4}, {5}},
		},
		{
			name:     "single col matrix",
			input:    Matrix{{1}, {2}, {3}, {4}, {5}},
			expected: Matrix{{1, 2, 3, 4, 5}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Transpose(tt.input); !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("Transpose() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestDot(t *testing.T) {
	const float64EqualityThreshold = 1e-9

	tests := []struct {
		name     string
		v        []float64
		u        []float64
		expected float64
	}{
		{
			name:     "standard dot product",
			v:        []float64{1, 2, 3},
			u:        []float64{4, 5, 6},
			expected: 32, // 1*4 + 2*5 + 3*6 = 4 + 10 + 18 = 32
		},
		{
			name:     "one empty vector",
			v:        []float64{},
			u:        []float64{4, 5, 6},
			expected: 0,
		},
		{
			name:     "other empty vector",
			v:        []float64{1, 2, 3},
			u:        []float64{},
			expected: 0,
		},
		{
			name:     "both empty vectors",
			v:        []float64{},
			u:        []float64{},
			expected: 0,
		},
		{
			name:     "mismatched lengths",
			v:        []float64{1, 2},
			u:        []float64{4, 5, 6},
			expected: 0,
		},
		{
			name:     "vector with zero",
			v:        []float64{1, 0, 3},
			u:        []float64{4, 5, 6},
			expected: 22, // 1*4 + 0*5 + 3*6 = 4 + 0 + 18 = 22
		},
		{
			name:     "vector with negative numbers",
			v:        []float64{-1, 2, -3},
			u:        []float64{4, -5, 6},
			expected: -32, // -1*4 + 2*(-5) + -3*6 = -4 - 10 - 18 = -32
		},
		{
			name:     "single element vectors",
			v:        []float64{5},
			u:        []float64{10},
			expected: 50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Dot(tt.v, tt.u); math.Abs(got-tt.expected) > float64EqualityThreshold {
				t.Errorf("Dot() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestGetRow(t *testing.T) {
	m := Matrix{
		{1, 2, 3},
		{4, 5, 6},
	}

	tests := []struct {
		name     string
		matrix   Matrix
		row      int
		expected []float64
	}{
		{
			name:     "get first row",
			matrix:   m,
			row:      0,
			expected: []float64{1, 2, 3},
		},
		{
			name:     "get second row",
			matrix:   m,
			row:      1,
			expected: []float64{4, 5, 6},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetRow(tt.matrix, tt.row); !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("GetRow() = %v, want %v", got, tt.expected)
			}
		})
	}

	// This will cause a panic, which is expected and handled by the defer func
	GetRow(m, 5)
}

func TestGetCol(t *testing.T) {
	m := Matrix{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}

	tests := []struct {
		name     string
		matrix   Matrix
		col      int
		expected []float64
	}{
		{
			name:     "get first column",
			matrix:   m,
			col:      0,
			expected: []float64{1, 4, 7},
		},
		{
			name:     "get middle column",
			matrix:   m,
			col:      1,
			expected: []float64{2, 5, 8},
		},
		{
			name:     "get last column",
			matrix:   m,
			col:      2,
			expected: []float64{3, 6, 9},
		},
		{
			name:     "column out of bounds",
			matrix:   m,
			col:      3,
			expected: []float64{},
		},
		{
			name:     "empty matrix",
			matrix:   Matrix{},
			col:      0,
			expected: []float64{},
		},
		{
			name:     "single row matrix",
			matrix:   Matrix{{10, 20, 30}},
			col:      1,
			expected: []float64{20},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetCol(tt.matrix, tt.col); !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("GetCol() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestMultiply(t *testing.T) {
	a := Matrix{
		{1, 2, 3},
		{4, 5, 6},
	}
	b := Matrix{
		{7, 8},
		{9, 10},
		{11, 12},
	}
	// Expected result for a * b
	// [ (1*7+2*9+3*11), (1*8+2*10+3*12) ] = [ (7+18+33), (8+20+36) ] = [58, 64]
	// [ (4*7+5*9+6*11), (4*8+5*10+6*12) ] = [ (28+45+66), (32+50+72) ] = [139, 154]
	expected_a_b := Matrix{
		{58, 64},
		{139, 154},
	}

	// Matrix for invalid dimensions test
	c := Matrix{
		{1, 2},
		{3, 4},
	}
	d := Matrix{
		{5, 6, 7},
		{8, 9, 10},
		{11, 12, 13},
	}

	tests := []struct {
		name     string
		a        Matrix
		b        Matrix
		expected Matrix
	}{
		{
			name:     "standard valid multiplication",
			a:        a,
			b:        b,
			expected: expected_a_b,
		},
		{
			name:     "invalid dimensions for multiplication",
			a:        c,        // c is 2x2
			b:        d,        // d is 3x3
			expected: Matrix{}, // cols in c (2) != rows in d (3)
		},
		{
			name:     "one empty matrix",
			a:        a,
			b:        Matrix{},
			expected: Matrix{},
		},
		{
			name:     "both empty matrices",
			a:        Matrix{},
			b:        Matrix{},
			expected: Matrix{},
		},
		{
			name:     "multiply row vector by column vector",
			a:        Matrix{{1, 2, 3}},     // 1x3
			b:        Matrix{{4}, {5}, {6}}, // 3x1
			expected: Matrix{{32}},          // 1x1 result
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Multiply(tt.a, tt.b); !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("Multiply() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestSum(t *testing.T) {
	tests := []struct {
		name        string
		v           []float64
		u           []float64
		expectedVec []float64
		expectedErr error
	}{
		{
			name:        "standard sum",
			v:           []float64{1, 2, 3},
			u:           []float64{4, 5, 6},
			expectedVec: []float64{5, 7, 9},
			expectedErr: nil,
		},
		{
			name:        "sum with negative numbers",
			v:           []float64{-1, -2, 3},
			u:           []float64{4, -5, 6},
			expectedVec: []float64{3, -7, 9},
			expectedErr: nil,
		},
		{
			name:        "mismatched lengths",
			v:           []float64{1, 2},
			u:           []float64{4, 5, 6},
			expectedVec: nil,
			expectedErr: errors.New("Lengths are not equal."),
		},
		{
			name:        "one empty vector",
			v:           []float64{},
			u:           []float64{4, 5, 6},
			expectedVec: nil,
			expectedErr: errors.New("Empty array."),
		},
		{
			name:        "both empty vectors",
			v:           []float64{},
			u:           []float64{},
			expectedVec: nil,
			expectedErr: errors.New("Empty array."),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotVec, gotErr := Sum(tt.v, tt.u)

			if !reflect.DeepEqual(gotVec, tt.expectedVec) {
				t.Errorf("Sum() vector = %v, want %v", gotVec, tt.expectedVec)
			}
			if !reflect.DeepEqual(gotErr, tt.expectedErr) {
				t.Errorf("Sum() error = %v, want %v", gotErr, tt.expectedErr)
			}
		})
	}
}

func TestSubs(t *testing.T) {
	tests := []struct {
		name        string
		v           []float64
		u           []float64
		expectedVec []float64
		expectedErr error
	}{
		{
			name:        "standard subtraction",
			v:           []float64{10, 8, 6},
			u:           []float64{1, 2, 3},
			expectedVec: []float64{9, 6, 3},
			expectedErr: nil,
		},
		{
			name:        "subtraction with negative numbers",
			v:           []float64{-1, 2, -10},
			u:           []float64{4, -5, 6},
			expectedVec: []float64{-5, 7, -16},
			expectedErr: nil,
		},
		{
			name:        "mismatched lengths",
			v:           []float64{1, 2, 3},
			u:           []float64{4, 5},
			expectedVec: nil,
			expectedErr: errors.New("Lengths are not equal."),
		},
		{
			name:        "one empty vector",
			v:           []float64{1, 2, 3},
			u:           []float64{},
			expectedVec: nil,
			expectedErr: errors.New("Empty array."),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotVec, gotErr := Subs(tt.v, tt.u)

			if !reflect.DeepEqual(gotVec, tt.expectedVec) {
				t.Errorf("Subs() vector = %v, want %v", gotVec, tt.expectedVec)
			}
			if !reflect.DeepEqual(gotErr, tt.expectedErr) {
				t.Errorf("Subs() error = %v, want %v", gotErr, tt.expectedErr)
			}
		})
	}
}

func TestMultiByCons(t *testing.T) {
	tests := []struct {
		name     string
		c        float64
		v        []float64 // Input vector
		expected []float64 // Expected state of the vector after function call
	}{
		{
			name:     "multiply by positive constant",
			c:        2,
			v:        []float64{1, 2, 3},
			expected: []float64{2, 4, 6},
		},
		{
			name:     "multiply by negative constant",
			c:        -3,
			v:        []float64{1, -2, 3},
			expected: []float64{-3, 6, -9},
		},
		{
			name:     "multiply by zero",
			c:        0,
			v:        []float64{100, 200, 300},
			expected: []float64{0, 0, 0},
		},
		{
			name:     "multiply by one",
			c:        1,
			v:        []float64{5, 10, 15},
			expected: []float64{5, 10, 15},
		},
		{
			name:     "empty vector",
			c:        10,
			v:        []float64{},
			expected: []float64{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a copy for comparison if original is needed, but here we check the mutation
			subs := MultiByCons(tt.c, tt.v)
			if !reflect.DeepEqual(subs, tt.expected) {
				t.Errorf("MultiByCons() got = %v, want %v", tt.v, tt.expected)
			}
		})
	}
}

// Helper function to create a deep copy of a matrix,
// so that tests don't interfere with each other.
func copyMatrix(m Matrix) Matrix {
	dup := make(Matrix, len(m))
	for i := range m {
		dup[i] = make([]float64, len(m[i]))
		copy(dup[i], m[i])
	}
	return dup
}

func TestSetRow(t *testing.T) {
	baseMatrix := Matrix{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}

	tests := []struct {
		name     string
		matrix   Matrix
		r        int
		v        []float64
		expected Matrix
	}{
		{
			name:   "set middle row",
			matrix: copyMatrix(baseMatrix),
			r:      1,
			v:      []float64{10, 11, 12},
			expected: Matrix{
				{1, 2, 3},
				{10, 11, 12},
				{7, 8, 9},
			},
		},
		{
			name:   "set first row",
			matrix: copyMatrix(baseMatrix),
			r:      0,
			v:      []float64{10, 11, 12},
			expected: Matrix{
				{10, 11, 12},
				{4, 5, 6},
				{7, 8, 9},
			},
		},
		{
			name:   "BUG TEST: set last row", // This test will fail with the original code
			matrix: copyMatrix(baseMatrix),
			r:      2,
			v:      []float64{10, 11, 12},
			expected: Matrix{
				{1, 2, 3},
				{4, 5, 6},
				{10, 11, 12},
			},
		},
		{
			name:     "row index out of bounds (too high)",
			matrix:   copyMatrix(baseMatrix),
			r:        3,
			v:        []float64{10, 11, 12},
			expected: baseMatrix, // Expect no change
		},
		{
			name:     "row index out of bounds (negative)",
			matrix:   copyMatrix(baseMatrix),
			r:        -1,
			v:        []float64{10, 11, 12},
			expected: baseMatrix, // Expect no change
		},
		{
			name:     "empty input vector",
			matrix:   copyMatrix(baseMatrix),
			r:        1,
			v:        []float64{},
			expected: baseMatrix, // Expect no change
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			SetRow(tt.matrix, tt.r, tt.v)
			if !reflect.DeepEqual(tt.matrix, tt.expected) {
				t.Errorf("SetRow() got = %v, want %v", tt.matrix, tt.expected)
			}
		})
	}
}

func TestSetCol(t *testing.T) {
	baseMatrix := Matrix{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}

	tests := []struct {
		name     string
		matrix   Matrix
		c        int
		v        []float64
		expected Matrix
	}{
		{
			name:   "set middle column",
			matrix: copyMatrix(baseMatrix),
			c:      1,
			v:      []float64{10, 11, 12},
			expected: Matrix{
				{1, 10, 3},
				{4, 11, 6},
				{7, 12, 9},
			},
		},
		{
			name:   "set first column",
			matrix: copyMatrix(baseMatrix),
			c:      0,
			v:      []float64{10, 11, 12},
			expected: Matrix{
				{10, 2, 3},
				{11, 5, 6},
				{12, 8, 9},
			},
		},
		{
			name:   "set last column",
			matrix: copyMatrix(baseMatrix),
			c:      2,
			v:      []float64{10, 11, 12},
			expected: Matrix{
				{1, 2, 10},
				{4, 5, 11},
				{7, 8, 12},
			},
		},
		{
			name:     "col index out of bounds (too high)",
			matrix:   copyMatrix(baseMatrix),
			c:        3,
			v:        []float64{10, 11, 12},
			expected: baseMatrix, // Expect no change
		},
		{
			name:     "mismatched vector length",
			matrix:   copyMatrix(baseMatrix),
			c:        1,
			v:        []float64{10, 11}, // Length 2, should be 3
			expected: baseMatrix,        // Expect no change
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			SetCol(tt.matrix, tt.c, tt.v)
			if !reflect.DeepEqual(tt.matrix, tt.expected) {
				t.Errorf("SetCol() got = %v, want %v", tt.matrix, tt.expected)
			}
		})
	}
}

func TestCopy(t *testing.T) {
	// A base matrix to be used in tests
	originalMatrix := Matrix{
		{1, 2, 3},
		{4, 5, 6},
	}

	tests := []struct {
		name          string
		input         Matrix
		expected      Matrix
		modifyAndTest bool // Flag to run the deep copy modification test
	}{
		{
			name:          "standard matrix",
			input:         originalMatrix,
			expected:      Matrix{{1, 2, 3}, {4, 5, 6}},
			modifyAndTest: true,
		},
		{
			name:          "empty matrix",
			input:         Matrix{},
			expected:      nil, // The function correctly returns nil for a zero-length matrix
			modifyAndTest: false,
		},
		{
			name:          "matrix with empty rows",
			input:         Matrix{{}, {}},
			expected:      Matrix{{}, {}},
			modifyAndTest: false, // Cannot modify an element that doesn't exist
		},
		{
			name: "single row matrix",
			input: Matrix{
				{10, 20, 30},
			},
			expected: Matrix{
				{10, 20, 30},
			},
			modifyAndTest: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			copiedMatrix := Copy(tt.input)

			// 1. Check if the copy is identical to the expected output
			if !reflect.DeepEqual(copiedMatrix, tt.expected) {
				t.Errorf("Copy() initial result = %v, want %v", copiedMatrix, tt.expected)
			}

			// 2. The most important test: Check for deep copy property.
			// If we modify the copy, the original should NOT change.
			if tt.modifyAndTest {
				// Modify an element in the copied matrix
				copiedMatrix[0][0] = 999

				// Check if the original matrix remains unchanged.
				// If it changed, it was a shallow copy (a bug).
				if reflect.DeepEqual(copiedMatrix, tt.input) {
					t.Errorf("Copy() did not create a deep copy. Modifying the copy also changed the original input.")
				}
			}
		})
	}
}

func TestMultiplyByVec(t *testing.T) {
	tests := []struct {
		name     string
		matrix   Matrix
		vector   []float64
		expected []float64
	}{
		{
			name:   "standard 2x3 by 3x1 multiplication",
			matrix: Matrix{{1, 2, 3}, {4, 5, 6}},
			vector: []float64{7, 8, 9},
			// (1*7 + 2*8 + 3*9) = 50
			// (4*7 + 5*8 + 6*9) = 122
			expected: []float64{50, 122},
		},
		{
			name:   "square matrix multiplication",
			matrix: Matrix{{3, 4}, {5, 6}},
			vector: []float64{1, 2},
			// (3*1 + 4*2) = 11
			// (5*1 + 6*2) = 17
			expected: []float64{11, 17},
		},
		{
			name:   "matrix with negative numbers and zeros",
			matrix: Matrix{{-1, 0, 2}, {3, -4, 5}},
			vector: []float64{2, -1, 3},
			// (-1*2 + 0*-1 + 2*3) = 4
			// (3*2 + -4*-1 + 5*3) = 6 + 4 + 15 = 25
			expected: []float64{4, 25},
		},
		{
			name:     "invalid dimensions (cols != vec_len)",
			matrix:   Matrix{{1, 2, 3}, {4, 5, 6}},
			vector:   []float64{1, 2}, // Vector has length 2, matrix has 3 columns
			expected: nil,
		},
		{
			name:     "empty matrix",
			matrix:   Matrix{},
			vector:   []float64{1, 2, 3},
			expected: nil,
		},
		{
			name:     "empty vector",
			matrix:   Matrix{{1, 2, 3}},
			vector:   []float64{},
			expected: nil,
		},
		{
			name:     "both empty",
			matrix:   Matrix{},
			vector:   []float64{},
			expected: nil,
		},
		{
			name:   "row vector as matrix",
			matrix: Matrix{{10, 20, 30}}, // 1x3 matrix
			vector: []float64{1, 2, 3},
			// (10*1 + 20*2 + 30*3) = 10 + 40 + 90 = 140
			expected: []float64{140},
		},
		{
			name:   "column vector as matrix",
			matrix: Matrix{{10}, {20}, {30}}, // 3x1 matrix
			vector: []float64{5},
			// (10*5) = 50
			// (20*5) = 100
			// (30*5) = 150
			expected: []float64{50, 100, 150},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MultiplyByVec(tt.matrix, tt.vector)

			// reflect.DeepEqual correctly handles comparisons of slices,
			// including checking if a slice is nil.
			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("MultiplyByVec() = %v, want %v", got, tt.expected)
			}
		})
	}
}
