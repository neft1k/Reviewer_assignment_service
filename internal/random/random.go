package random

import (
	"math/rand"
	"time"
)

func Shuffle[T any](items []T) {
	if len(items) <= 1 {
		return
	}

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	r.Shuffle(len(items), func(i, j int) {
		items[i], items[j] = items[j], items[i]
	})
}
