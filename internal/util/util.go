package util

import (
	"math/rand"
	"time"
)

func RandInit(min int, max int) int {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	return r.Intn(max-min) + min
}
