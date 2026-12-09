package aocutils

import (
	"math"
)

type Equation struct {
	Terms    []Term
	Constant float64
}

type Term struct {
	Name        string
	Coefficient float64
}

func LinearSolve(equations []Equation, knownVariables map[string]float64) map[string]float64 {
	// 1. Collect unknown variables.
	var unknowns []string
	indexes := map[string]int{}

	for _, eq := range equations {
		for _, term := range eq.Terms {
			if _, ok := knownVariables[term.Name]; ok {
				continue
			}
			if _, exists := indexes[term.Name]; !exists {
				indexes[term.Name] = len(unknowns)
				unknowns = append(unknowns, term.Name)
			}
		}
	}

	n := len(unknowns)
	m := len(equations)

	// 2. Build augmented matrix [A | b].
	matrix := make([][]float64, m)
	for i, eq := range equations {
		row := make([]float64, n+1)
		constant := eq.Constant

		for _, term := range eq.Terms {
			if value, ok := knownVariables[term.Name]; ok {
				constant -= term.Coefficient * value
				continue
			}

			col := indexes[term.Name]
			row[col] += term.Coefficient
		}

		row[n] = constant
		matrix[i] = row
	}

	// 3. Gaussian elimination with partial pivoting.
	pivotRow := 0
	pivotColumns := make([]int, 0, n)
	const epsilon = 1e-10

	for col := 0; col < n && pivotRow < m; col++ {

		// Find largest pivot.
		selected := pivotRow

		for r := pivotRow + 1; r < m; r++ {
			if math.Abs(matrix[r][col]) >
				math.Abs(matrix[selected][col]) {
				selected = r
			}
		}

		if math.Abs(matrix[selected][col]) < epsilon {
			continue
		}

		// Swap rows.
		matrix[pivotRow], matrix[selected] =
			matrix[selected], matrix[pivotRow]

		// Normalize pivot row.
		pivot := matrix[pivotRow][col]

		for c := col; c <= n; c++ {
			matrix[pivotRow][c] /= pivot
		}

		// Eliminate pivot column from other rows.
		for r := 0; r < m; r++ {
			if r == pivotRow {
				continue
			}

			factor := matrix[r][col]

			for c := col; c <= n; c++ {
				matrix[r][c] -= factor * matrix[pivotRow][c]
			}
		}

		pivotColumns = append(pivotColumns, col)
		pivotRow++
	}

	// 6. Extract solutions.
	results := make(map[string]float64)

	for name, value := range knownVariables {
		results[name] = value
	}

	for r, col := range pivotColumns {
		results[unknowns[col]] = matrix[r][n]
	}

	return results
}
