package main

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	// Test the hash in the database
	hash := "$2a$10$czog.bzpxc40EczgmPtBvebbPhcAXAdefVwUEkpHP3ij71CrxIgiy"
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("admin123"))
	if err != nil {
		fmt.Println("admin123 does not match database hash")
	} else {
		fmt.Println("admin123 matches database hash")
	}

	// Test the hash in the migration file
	hash2 := "$2a$10$SPI5NnLJfE7SEHeltK1PnOThbNIVACSCN21FOvCSZLHmlcM1ehPoW"
	err2 := bcrypt.CompareHashAndPassword([]byte(hash2), []byte("admin123"))
	if err2 != nil {
		fmt.Println("admin123 does not match migration hash")
	} else {
		fmt.Println("admin123 matches migration hash")
	}

	// Test some other common passwords
	passwords := []string{"admin", "password", "admin@123", "Admin123"}
	for _, pwd := range passwords {
		err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(pwd))
		if err == nil {
			fmt.Printf("Database hash matches password: %s\n", pwd)
		}
	}
}
