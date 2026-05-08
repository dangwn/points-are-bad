package email

import (
	"math/rand"

	c "github.com/dangwn/points-are-bad/points-are-bad/config"
)

func createRandomString(length int) string {
	b := make([]rune, length)
	numChars := len(c.Chars)
	for i := range b {
		b[i] = c.Chars[rand.Intn(numChars)]
	}
	return string(b)
}

func createVerificationToken() string {
	return createRandomString(c.TokenSize)
}
