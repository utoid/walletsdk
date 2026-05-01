package id

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewIdFromTimestamp(t *testing.T) {
	t.Run("basic creation", func(t *testing.T) {
		now := time.Now().UTC()
		category := byte(1)

		id := NewIdFromTimestamp(now, category)

		// Verify the timestamp is correctly set
		timestamp := id.Timestamp()
		assert.Equal(t, now.Unix(), timestamp.Unix(), "Timestamp should match")

		// Verify the category is correctly set
		assert.Equal(t, category, id.Category(), "Category should match")
	})

	t.Run("different timestamps produce different IDs", func(t *testing.T) {
		t1 := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
		t2 := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)

		id1 := NewIdFromTimestamp(t1, 1)
		id2 := NewIdFromTimestamp(t2, 1)

		assert.NotEqual(t, id1, id2, "Different timestamps should produce different IDs")
	})

	t.Run("same timestamps produce different IDs due to counter", func(t *testing.T) {
		now := time.Now().UTC()

		id1 := NewIdFromTimestamp(now, 1)
		id2 := NewIdFromTimestamp(now, 1)

		assert.NotEqual(t, id1, id2, "Same timestamp should produce different IDs due to counter")
	})

	t.Run("different categories produce different IDs", func(t *testing.T) {
		now := time.Now().UTC()

		id1 := NewIdFromTimestamp(now, 1)
		id2 := NewIdFromTimestamp(now, 2)

		assert.NotEqual(t, id1, id2, "Different categories should produce different IDs")
	})
}

func TestID_Timestamp(t *testing.T) {
	t.Run("extract correct timestamp", func(t *testing.T) {
		expectedTime := time.Date(2024, 5, 15, 10, 30, 45, 0, time.UTC)
		id := NewIdFromTimestamp(expectedTime, 5)

		actualTime := id.Timestamp()

		assert.Equal(t, expectedTime.Unix(), actualTime.Unix(), "Timestamp should match")
		assert.Equal(t, time.UTC, actualTime.Location(), "Timestamp should be in UTC")
	})

	t.Run("timestamp is zero for NilID", func(t *testing.T) {
		timestamp := NilID.Timestamp()
		assert.Equal(t, int64(0), timestamp.Unix(), "NilID should have zero Unix timestamp")
	})
}

func TestID_String(t *testing.T) {
	t.Run("string representation is hex", func(t *testing.T) {
		id := NewIdFromTimestamp(time.Now().UTC(), 1)
		str := id.String()

		// Hex string should be 24 characters (12 bytes * 2)
		assert.Len(t, str, 24, "Hex string should be 24 characters")

		// Verify it's valid hex
		_, err := IDFromString(str)
		assert.NoError(t, err, "String should be valid hex ID")
	})

	t.Run("NilID string representation", func(t *testing.T) {
		str := NilID.String()
		assert.Len(t, str, 24, "NilID hex string should be 24 characters")
	})
}

func TestID_Category(t *testing.T) {
	t.Run("extract correct category", func(t *testing.T) {
		categories := []byte{0, 1, 2, 127, 255}

		for _, cat := range categories {
			id := NewIdFromTimestamp(time.Now().UTC(), cat)
			assert.Equal(t, cat, id.Category(), "Category should match")
		}
	})
}

func TestIDFromString(t *testing.T) {
	t.Run("valid hex string", func(t *testing.T) {
		originalID := NewIdFromTimestamp(time.Now().UTC(), 7)
		idStr := originalID.String()

		decodedID, err := IDFromString(idStr)

		require.NoError(t, err, "Should decode valid hex string")
		assert.Equal(t, originalID, decodedID, "Decoded ID should match original")
	})

	t.Run("invalid length", func(t *testing.T) {
		invalidStrings := []string{
			"abc123",                    // Too short
			"abcdef0123456789abcdef012", // Too short (23 chars)
			"",                          // Empty
			"abcdef0123456789abcdef01234567", // Too long (32 chars)
		}

		for _, s := range invalidStrings {
			_, err := IDFromString(s)
			assert.Error(t, err, "Should return error for invalid length: %s", s)
			assert.Equal(t, ErrInvalidIDHex, err, "Should return ErrInvalidIDHex")
		}
	})

	t.Run("invalid hex characters", func(t *testing.T) {
		// Right length but invalid hex
		invalidHex := "xxxxxxxxxxxxxxxxxxxxxxxx"

		_, err := IDFromString(invalidHex)
		assert.Error(t, err, "Should return error for invalid hex characters")
	})

	t.Run("round trip", func(t *testing.T) {
		originalID := NewIdFromTimestamp(time.Now().UTC(), 42)

		// Encode to string
		idStr := originalID.String()

		// Decode from string
		decodedID, err := IDFromString(idStr)
		require.NoError(t, err)

		// Verify all properties match
		assert.Equal(t, originalID, decodedID, "ID should match after round trip")
		assert.Equal(t, originalID.Timestamp(), decodedID.Timestamp(), "Timestamp should match")
		assert.Equal(t, originalID.Category(), decodedID.Category(), "Category should match")
	})
}

func TestNilID(t *testing.T) {
	t.Run("NilID is zero value", func(t *testing.T) {
		var id ID
		assert.Equal(t, NilID, id, "Zero value ID should equal NilID")
	})

	t.Run("NilID has zero timestamp", func(t *testing.T) {
		timestamp := NilID.Timestamp()
		assert.Equal(t, int64(0), timestamp.Unix(), "NilID should have zero Unix timestamp")
	})

	t.Run("NilID has zero category", func(t *testing.T) {
		category := NilID.Category()
		assert.Equal(t, byte(0), category, "NilID should have zero category")
	})
}

func TestID_Uniqueness(t *testing.T) {
	t.Run("multiple IDs are unique", func(t *testing.T) {
		ids := make(map[ID]bool)
		now := time.Now().UTC()

		// Generate 100 IDs and verify they're all unique
		for i := 0; i < 100; i++ {
			id := NewIdFromTimestamp(now, 1)
			if ids[id] {
				t.Errorf("Duplicate ID generated: %s", id.String())
			}
			ids[id] = true
		}

		assert.Equal(t, 100, len(ids), "Should generate 100 unique IDs")
	})
}

func TestID_WithKnownValues(t *testing.T) {
	t.Run("timestamp extraction", func(t *testing.T) {
		// Create an ID with a specific timestamp
		testTime := time.Date(2024, 12, 25, 0, 0, 0, 0, time.UTC)
		id := NewIdFromTimestamp(testTime, 99)

		assert.Equal(t, testTime.Unix(), id.Timestamp().Unix())
		assert.Equal(t, byte(99), id.Category())
		assert.Len(t, id.String(), 24)
	})
}
