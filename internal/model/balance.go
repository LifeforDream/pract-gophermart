package model

// Balance represents User's balance in points
type Balance struct {
	// Current amount of points
	Current float64
	// Withdrawn in all of User's lifetime
	Withdrawn float64
}
