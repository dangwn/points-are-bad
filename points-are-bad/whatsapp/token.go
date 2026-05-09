package whatsapp

import (
	"math/rand"

	"github.com/dangwn/points-are-bad/points-are-bad/config"
)

func createVerificationToken() string {
	b := make([]rune, config.TokenSize)
	n := len(config.Chars)
	for i := range b {
		b[i] = config.Chars[rand.Intn(n)]
	}

	return string(b)
}
