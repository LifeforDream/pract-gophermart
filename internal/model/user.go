package model

// User represents end-user in the system
type User struct {
	// ID is the user's unique ID
	ID string
	// Login is the Login user knows
	Login string
	// PasswordHash is the hash of the password
	// used for authentication
	PasswordHash string
}
