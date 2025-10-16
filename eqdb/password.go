package eqdb

import (
	"crypto/md5"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"strings"
)

const (
	// TAkP-style password hashing constants
	passwordSalt = "eqemu" // Static salt used by TAkP
)

// HashPassword hashes a plaintext password using TAkP-style algorithm
// Based on EQMacEmu implementation: just SHA-1 without salt
func HashPassword(password string) string {
	// Calculate SHA1 hash directly (no salt)
	hash := sha1.Sum([]byte(password))

	// Convert to lowercase hex string
	return strings.ToLower(hex.EncodeToString(hash[:]))
}

// VerifyPassword verifies a plaintext password against a hashed password
func VerifyPassword(plaintext, hashed string) bool {
	// Hash the plaintext password using the same algorithm
	computedHash := HashPassword(plaintext)

	// Compare the hashes
	return computedHash == hashed
}

// HashPasswordLegacy provides a simpler MD5-only version (without XOR)
// This might be useful for compatibility with existing databases
func HashPasswordLegacy(password string) string {
	saltedPassword := password + passwordSalt
	hash := md5.Sum([]byte(saltedPassword))
	return fmt.Sprintf("%x", hash)
}

// VerifyPasswordLegacy verifies against the legacy MD5-only hash
func VerifyPasswordLegacy(plaintext, hashed string) bool {
	computedHash := HashPasswordLegacy(plaintext)
	return computedHash == hashed
}
