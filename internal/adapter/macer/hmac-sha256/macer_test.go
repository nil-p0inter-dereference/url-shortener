package hmacsha256

import (
	"crypto/rand"
	"io"
	"testing"

	"github.com/nil-p0inter-dereference/url-shortener/internal/adapter/macer"
)

func BenchmarkHMACSHA256(b *testing.B) {
	key := make([]byte, macer.MACKeyLen)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		panic(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := New(key, "How much wood would a woodchuck chuck if a woodchuck would chuck wood")
		m.Next()
	}
}
