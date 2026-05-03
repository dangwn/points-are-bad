package email

import (
	"math/rand"
)

func createRandomString(length int) string {
	b := make([]rune, length)
	numChars := len(chars)
	for i := range b {
		b[i] = chars[rand.Intn(numChars)]
	}
	return string(b)
}

func createVerificationToken() string {
	return createRandomString(tokenSize)
}
