package email

import (
	"math/rand"
)

// Creates a random string of letters of a given length
func createRandomString(length int) string {
	b := make([]rune, length)
	numChars := len(CHARS)

	for i := range b {
		b[i] = CHARS[rand.Intn(numChars)]
	}
	return string(b)
}

// Creates a verification token
func createVerificationToken() string {
	return createRandomString(TOKEN_SIZE)
}
