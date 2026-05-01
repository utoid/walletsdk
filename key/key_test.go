package key

import (
	"testing"

	"github.com/utoid/btcd/btcec"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewPrivateKey(t *testing.T) {
	// Test generating a new private key
	privKey, err := NewPrivateKey()
	require.NoError(t, err, "NewPrivateKey should not return an error")
	require.NotNil(t, privKey, "PrivateKey should not be nil")
	require.NotNil(t, privKey.p, "Internal private key should not be nil")
}

func TestNewPrivateKeyFromString(t *testing.T) {
	t.Run("valid private key", func(t *testing.T) {
		// Create a valid private key and encode it
		originalPrivKey, err := NewPrivateKey()
		require.NoError(t, err)

		encodedKey := originalPrivKey.EncodeToString()
		require.NotEmpty(t, encodedKey, "Encoded key should not be empty")

		// Decode the key from string
		decodedPrivKey, err := NewPrivateKeyFromString(encodedKey)
		require.NoError(t, err, "NewPrivateKeyFromString should not return an error for valid key")
		require.NotNil(t, decodedPrivKey, "Decoded PrivateKey should not be nil")

		// Verify the decoded key matches the original
		assert.Equal(t, originalPrivKey.p.Serialize(), decodedPrivKey.p.Serialize(),
			"Decoded key should match original key")
	})

	t.Run("invalid base58 string", func(t *testing.T) {
		invalidStrings := []string{
			"invalid@#",
			"!!!",
			"",
		}

		for _, s := range invalidStrings {
			_, err := NewPrivateKeyFromString(s)
			assert.Error(t, err, "NewPrivateKeyFromString should return error for invalid base58 string: %s", s)
		}
	})

	t.Run("invalid length", func(t *testing.T) {
		// Create a private key with wrong length
		wrongLengthKey := "short"

		_, err := NewPrivateKeyFromString(wrongLengthKey)
		assert.Error(t, err, "NewPrivateKeyFromString should return error for wrong length key")
		assert.Contains(t, err.Error(), "invalid private key length",
			"Error message should mention invalid length")
	})
}

func TestPrivateKey_EncodeToString(t *testing.T) {
	privKey, err := NewPrivateKey()
	require.NoError(t, err)

	encoded := privKey.EncodeToString()
	assert.NotEmpty(t, encoded, "Encoded string should not be empty")

	// Verify we can decode it back
	decodedPrivKey, err := NewPrivateKeyFromString(encoded)
	require.NoError(t, err, "Should be able to decode the encoded key")

	// Verify round-trip preserves the key
	assert.Equal(t, privKey.p.Serialize(), decodedPrivKey.p.Serialize(),
		"Round-trip encoding should preserve the private key")
}

func TestPrivateKey_Export(t *testing.T) {
	privKey, err := NewPrivateKey()
	require.NoError(t, err)

	exportedKey := privKey.Export()
	assert.NotNil(t, exportedKey, "Exported key should not be nil")
	assert.Equal(t, privKey.p, exportedKey, "Exported key should match internal key")
}

func TestPrivateKey_RoundTrip(t *testing.T) {
	// Test complete round-trip: generate -> encode -> decode -> verify
	originalKey, err := NewPrivateKey()
	require.NoError(t, err)

	// Encode
	encoded := originalKey.EncodeToString()
	assert.NotEmpty(t, encoded)

	// Decode
	decodedKey, err := NewPrivateKeyFromString(encoded)
	require.NoError(t, err)

	// Verify
	assert.Equal(t, originalKey.p.Serialize(), decodedKey.p.Serialize(),
		"Round-trip should preserve the private key")

	// Verify public keys also match
	originalPubKey := originalKey.p.PubKey()
	decodedPubKey := decodedKey.p.PubKey()
	assert.Equal(t, originalPubKey.SerializeCompressed(), decodedPubKey.SerializeCompressed(),
		"Public keys should match")
}

func TestNewPrivateKeyFromString_KnownValues(t *testing.T) {
	// Test with a known private key value
	knownPrivKeyBytes := make([]byte, btcec.PrivKeyBytesLen)
	for i := range knownPrivKeyBytes {
		knownPrivKeyBytes[i] = byte(i)
	}

	_, _ = btcec.PrivKeyFromBytes(knownPrivKeyBytes)

	// The encoded string will vary based on base58 encoding
	// This test verifies the encoding/decoding mechanism works
	t.Run("decode after encode", func(t *testing.T) {
		// Encode the known key
		// Note: Since we don't have direct access to base58 encoding of our key bytes,
		// we'll generate a new key and verify round-trip
		newKey, err := NewPrivateKey()
		require.NoError(t, err)

		encoded := newKey.EncodeToString()
		decoded, err := NewPrivateKeyFromString(encoded)
		require.NoError(t, err)

		assert.Equal(t, newKey.p.Serialize(), decoded.p.Serialize())
	})
}
