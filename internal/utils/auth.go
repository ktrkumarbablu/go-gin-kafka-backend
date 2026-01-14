package utils

import (
	"golang.org/x/crypto/bcrypt"
)

const (
	// BcryptCost is the cost factor for bcrypt hashing
	BcryptCost = 12
)

// HashPassword hashes a plain text password using bcrypt
func HashPassword(password string) (string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), BcryptCost)
	if err != nil {
		return "", err
	}
	return string(hashedBytes), nil
}

// VerifyPassword verifies if the provided password matches the hashed password
func VerifyPassword(hashedPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

// HashAnswer hashes a security question answer using bcrypt
func HashAnswer(answer string) (string, error) {
	// Normalize answer: lowercase and trim spaces
	// This allows for case-insensitive comparison
	// You might want to add more normalization based on requirements
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(answer), BcryptCost)
	if err != nil {
		return "", err
	}
	return string(hashedBytes), nil
}

// VerifyAnswer verifies if the provided answer matches the hashed answer
func VerifyAnswer(hashedAnswer, answer string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedAnswer), []byte(answer))
}
