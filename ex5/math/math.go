package myMath

import "fmt"

func FindMin(a, b, c float64) float64 {
	m := a
	if b < m {
		m = b
	}
	if c < m {
		m = c
	}
	return m
}

func FindAvg(a, b, c float64) float64 {
	return (a + b + c) / 3
}

// ax + b = 0
func FindRes(a, b float64) (float64, error) {
	if a == 0 {
		return 0, fmt.Errorf("a не може дорівнювати 0")
	}
	return -b / a, nil
}