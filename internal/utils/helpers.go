package utils

import (
	"crypto/rand"
	"fmt"
	"time"
)

func GenerateID() string {
	timestamp := time.Now().Unix()
	randomBytes := make([]byte, 4)
	rand.Read(randomBytes)
	return fmt.Sprintf("%d_%x", timestamp, randomBytes)
}