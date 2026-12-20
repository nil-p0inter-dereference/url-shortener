package utils

import (
	"math/rand"
	"strconv"
)

func RandString() string {
	return strconv.Itoa(rand.Int())
}
