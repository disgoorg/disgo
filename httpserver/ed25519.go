package httpserver

import "crypto/ed25519"

// PublicKey is the type of Ed25519 public keys.
type PublicKey = []byte

// Verifier is used to verify Ed25519 signatures of interaction requests.
//
// See: https://discord.com/developers/docs/interactions/overview#setting-up-an-endpoint-validating-security-request-headers
type Verifier interface {
	// Verify verifies the signature of the message using the public key.
	// It returns true if the signature is valid, false otherwise.
	Verify(publicKey PublicKey, message []byte, sig []byte) bool

	// SignatureSize returns the size, in bytes, of signatures verified by this [Verifier].
	SignatureSize() int
}

// DefaultVerifier is the default implementation of the [Verifier] interface using [crypto/ed25519].
type DefaultVerifier struct{}

// Verify verifies the signature of the message using the [PublicKey].
func (DefaultVerifier) Verify(publicKey PublicKey, message []byte, sig []byte) bool {
	return ed25519.Verify(publicKey, message, sig)
}

// SignatureSize returns [ed25519.SignatureSize].
func (DefaultVerifier) SignatureSize() int {
	return ed25519.SignatureSize
}
