package matrix

import (
	"errors"
	"math"
)

type Matrix = [][]float64

func New(rows, cols int) Matrix {
	if rows == 0 || cols == 0 {
		return Matrix{}
	}
	mat := make(Matrix, rows)
	for i := range mat {
		mat[i] = make([]float64, cols)
	}
	return mat
}

func Transpose(m Matrix) Matrix {
	if len(m) == 0 {
		return Matrix{}
	}
	rows := len(m)
	cols := len(m[0])
	mat := New(cols, rows)

	// if it's a square, then just change the respective entries
	// if rows == cols {
	// 	r := 1
	// 	c := 0
	// 	for r < rows {
	// 		// this way, it would only change the entries below the diagonal with
	// 		// corrasponding entries above the diagonal
	// 		for c < r {
	// 			tmp := m[r][c]
	// 			m[r][c] = m[c][r]
	// 			m[c][r] = tmp
	// 			c++
	// 		}
	// 		c = 0
	// 		r++
	// 	}
	// 	return m
	// }

	// if it's not a square, then create a new matrix
	// and reflect the entries about the diagonal
	for i, r := range mat {
		for j := range r {
			mat[i][j] = m[j][i]
		}
	}
	return mat
}

func Multiply(a, b Matrix) Matrix {
	if len(a) == 0 || len(b) == 0 {
		return Matrix{}
	}
	if len(a[0]) != len(b) {
		return Matrix{}
	}
	mat := New(len(a), len(b[0]))
	for i, r := range mat {
		for j := range r {
			// this basicly takes dot product of ith row of a and jth column of b
			// then assigns to ijth entry of the product matrix
			for l, ca := range a[i] {
				mat[i][j] += (ca * b[l][j])
			}
		}
	}

	return mat
}

// Take the dot product of two vectors
func Dot(v, u []float64) float64 {
	if len(v) == 0 || len(u) == 0 {
		return 0
	}
	if len(v) != len(u) {
		return 0
	}
	var dot float64 = 0
	for i, x := range v {
		dot += (x * u[i])
	}

	return dot
}

func Sum(v, u []float64) ([]float64, error) {
	if len(v) == 0 || len(u) == 0 {
		return nil, errors.New("Empty array.")
	}
	if len(v) != len(u) {
		return nil, errors.New("Lengths are not equal.")
	}
	sum := make([]float64, len(v))
	for i, x := range v {
		sum[i] = (x + u[i])
	}

	return sum, nil
}

func Subs(v, u []float64) ([]float64, error) {
	if len(v) == 0 || len(u) == 0 {
		return nil, errors.New("Empty array.")
	}
	if len(v) != len(u) {
		return nil, errors.New("Lengths are not equal.")
	}
	sub := make([]float64, len(v))
	for i, x := range v {
		sub[i] = (x - u[i])
	}

	return sub, nil
}

func MultiByCons(c float64, v []float64) []float64 {
	if len(v) == 0 {
		return v
	}
	arr := make([]float64, len(v))
	for i, x := range v {
		arr[i] = (c * x)
	}
	return arr
}

func MultiplyByVec(m Matrix, v []float64) []float64 {
	if len(m) == 0 || len(v) == 0 {
		return nil
	}
	if len(m[0]) != len(v) {
		return nil
	}
	vec := make([]float64, len(m))
	for i, _ := range vec {
		for j, ca := range m[i] {
			vec[i] += (ca * v[j])
		}
	}
	return vec
}

func SetRow(m Matrix, r int, v []float64) {
	if len(m) == 0 || len(v) == 0 {
		return
	}
	if r >= len(m) || r < 0 {
		return
	}
	m[r] = v
}

func SetCol(m Matrix, c int, v []float64) {
	if len(m) == 0 || len(v) == 0 {
		return
	}
	if len(m) != len(v) {
		return
	}
	if c >= len(m[0]) || c < 0 {
		return
	}
	for i := range m {
		m[i][c] = v[i]
	}
}

func GetRow(m Matrix, r int) []float64 {
	if len(m) == 0 {
		return []float64{}
	}
	if r >= len(m) {
		return []float64{}
	}
	return m[r]
}

func GetCol(m Matrix, c int) []float64 {
	if len(m) == 0 {
		return []float64{}
	}
	if c >= len(m[0]) {
		return []float64{}
	}
	col := make([]float64, len(m))
	for i, r := range m {
		col[i] = r[c]
	}
	return col
}

func Copy(m Matrix) Matrix {
	if len(m) == 0 {
		return nil
	}
	a := make(Matrix, len(m))
	for i, rw := range m {
		a[i] = make([]float64, len(rw))
		copy(a[i], rw)
	}
	return a
}

// Helper function to check if a matrix is upper triangular
func isUpperTriangular(m Matrix, tolerance float64) bool {
	if len(m) == 0 {
		return true // An empty matrix is trivially upper triangular
	}
	for i := 1; i < len(m); i++ {
		for j := 0; j < i; j++ {
			if math.Abs(m[i][j]) > tolerance {
				return false
			}
		}
	}
	return true
}

// Helper to create an identity matrix
func identity(size int) Matrix {
	m := New(size, size)
	for i := 0; i < size; i++ {
		m[i][i] = 1
	}
	return m
}

// Helper function to check if two matrices are approximately equal
func matricesApproxEqual(a, b Matrix, tolerance float64) bool {
	if len(a) != len(b) || (len(a) > 0 && len(b) > 0 && len(a[0]) != len(b[0])) {
		return false
	}
	for i, row := range a {
		for j, valA := range row {
			valB := b[i][j]
			if math.Abs(valA-valB) > tolerance {
				return false
			}
		}
	}
	return true
}

// Helper function to check if a matrix is diagonal
func isDiagonal(m Matrix, tolerance float64) bool {
	for i, row := range m {
		for j, val := range row {
			if i != j && math.Abs(val) > tolerance {
				return false
			}
		}
	}
	return true
}
