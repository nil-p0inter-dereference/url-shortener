package macer

const (
	MACKeyLen     = 16
	MACLen        = 9
	MaxCollisions = 3
)

type NewMACer func(key []byte, longURL string) MACer

type MACer interface {
	Next() (rawID []byte)
}
