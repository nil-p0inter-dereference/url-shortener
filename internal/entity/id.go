package entity

// ID is calculated from the input "long" URL. This allows not storing state.
// To prevent a "malicious actor" from iterating over IDs, one could use a hash,
// but a hash is predictable, so an additional unknown key is required.
// For this purpose, given the requirement to use only native Go libraries, it is easiest to use a MAC, which in Go is HMAC based on SHA256.
// However, SHA256 is long, which does not fit the URL shortening task, so we use only part of it, taking into account the probability of collisions.
// We decided to use 72 bits, because the collision resistance of a hash with length 72 bits is
// 2^36, i.e., we can store ~68 billion URLs with a sufficiently low probability of collisions.
// To insert these 72 bits into the URL, they must be encoded in an appropriate encoding.
// The densest encoding for suitable symbols for this task is Base64.
// 72 bits are also good because when encoded in Base64 there is no room left for padding.
// Therefore, there is no need to use more complex decoding functions that require zero padding bits.
type ID string
