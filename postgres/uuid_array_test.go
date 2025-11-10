package postgres

import (
	"database/sql/driver"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUUIDArray_Scan(t *testing.T) {
	tests := []struct {
		name        string
		input       interface{}
		expected    UUIDArray
		expectError bool
	}{
		{
			name:     "nil value",
			input:    nil,
			expected: UUIDArray{},
		},
		{
			name:     "empty byte array",
			input:    []byte("{}"),
			expected: UUIDArray{},
		},
		{
			name:     "empty string",
			input:    "",
			expected: UUIDArray{},
		},
		{
			name:  "single UUID as bytes",
			input: []byte("{550e8400-e29b-41d4-a716-446655440000}"),
			expected: UUIDArray{
				uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
			},
		},
		{
			name:  "single UUID as string",
			input: "{550e8400-e29b-41d4-a716-446655440000}",
			expected: UUIDArray{
				uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
			},
		},
		{
			name:  "multiple UUIDs as bytes",
			input: []byte("{550e8400-e29b-41d4-a716-446655440000,6ba7b810-9dad-11d1-80b4-00c04fd430c8}"),
			expected: UUIDArray{
				uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8"),
			},
		},
		{
			name:  "multiple UUIDs with quotes",
			input: []byte(`{"550e8400-e29b-41d4-a716-446655440000","6ba7b810-9dad-11d1-80b4-00c04fd430c8"}`),
			expected: UUIDArray{
				uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8"),
			},
		},
		{
			name:  "UUIDs with spaces",
			input: []byte("{ 550e8400-e29b-41d4-a716-446655440000 , 6ba7b810-9dad-11d1-80b4-00c04fd430c8 }"),
			expected: UUIDArray{
				uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8"),
			},
		},
		{
			name: "interface slice with strings",
			input: []interface{}{
				"550e8400-e29b-41d4-a716-446655440000",
				"6ba7b810-9dad-11d1-80b4-00c04fd430c8",
			},
			expected: UUIDArray{
				uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8"),
			},
		},
		{
			name: "interface slice with bytes",
			input: []interface{}{
				[]byte("550e8400-e29b-41d4-a716-446655440000"),
				[]byte("6ba7b810-9dad-11d1-80b4-00c04fd430c8"),
			},
			expected: UUIDArray{
				uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8"),
			},
		},
		{
			name:        "invalid UUID",
			input:       []byte("{invalid-uuid}"),
			expectError: true,
		},
		{
			name:        "unsupported type",
			input:       12345,
			expectError: true,
		},
		{
			name: "interface slice with unsupported type",
			input: []interface{}{
				123,
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var arr UUIDArray
			err := arr.Scan(tt.input)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expected, arr)
			}
		})
	}
}

func TestUUIDArray_Value(t *testing.T) {
	tests := []struct {
		name     string
		input    UUIDArray
		expected driver.Value
	}{
		{
			name:     "nil array",
			input:    nil,
			expected: "{}",
		},
		{
			name:     "empty array",
			input:    UUIDArray{},
			expected: "{}",
		},
		{
			name: "single UUID",
			input: UUIDArray{
				uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
			},
			expected: `{"550e8400-e29b-41d4-a716-446655440000"}`,
		},
		{
			name: "multiple UUIDs",
			input: UUIDArray{
				uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8"),
			},
			expected: `{"550e8400-e29b-41d4-a716-446655440000","6ba7b810-9dad-11d1-80b4-00c04fd430c8"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value, err := tt.input.Value()
			require.NoError(t, err)
			assert.Equal(t, tt.expected, value)
		})
	}
}

func TestUUIDArray_RoundTrip(t *testing.T) {
	original := UUIDArray{
		uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
		uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8"),
		uuid.MustParse("7c9e6679-7425-40de-944b-e07fc1f90ae7"),
	}

	// Convert to PostgreSQL format
	value, err := original.Value()
	require.NoError(t, err)

	// Scan back from PostgreSQL format
	var scanned UUIDArray
	err = scanned.Scan(value)
	require.NoError(t, err)

	// Should match original
	assert.Equal(t, original, scanned)
}

func TestUUIDArray_ToUUIDSlice(t *testing.T) {
	tests := []struct {
		name     string
		input    UUIDArray
		expected []uuid.UUID
	}{
		{
			name:     "nil array",
			input:    nil,
			expected: nil,
		},
		{
			name:     "empty array",
			input:    UUIDArray{},
			expected: []uuid.UUID{},
		},
		{
			name: "with UUIDs",
			input: UUIDArray{
				uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8"),
			},
			expected: []uuid.UUID{
				uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8"),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.input.ToUUIDSlice()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestFromUUIDSlice(t *testing.T) {
	tests := []struct {
		name     string
		input    []uuid.UUID
		expected UUIDArray
	}{
		{
			name:     "nil slice",
			input:    nil,
			expected: nil,
		},
		{
			name:     "empty slice",
			input:    []uuid.UUID{},
			expected: UUIDArray{},
		},
		{
			name: "with UUIDs",
			input: []uuid.UUID{
				uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8"),
			},
			expected: UUIDArray{
				uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8"),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FromUUIDSlice(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestUUIDArray_Contains(t *testing.T) {
	arr := UUIDArray{
		uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
		uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8"),
	}

	tests := []struct {
		name     string
		target   uuid.UUID
		expected bool
	}{
		{
			name:     "contains first UUID",
			target:   uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
			expected: true,
		},
		{
			name:     "contains second UUID",
			target:   uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8"),
			expected: true,
		},
		{
			name:     "does not contain UUID",
			target:   uuid.MustParse("7c9e6679-7425-40de-944b-e07fc1f90ae7"),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := arr.Contains(tt.target)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestUUIDArray_Len(t *testing.T) {
	tests := []struct {
		name     string
		input    UUIDArray
		expected int
	}{
		{
			name:     "nil array",
			input:    nil,
			expected: 0,
		},
		{
			name:     "empty array",
			input:    UUIDArray{},
			expected: 0,
		},
		{
			name: "single UUID",
			input: UUIDArray{
				uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
			},
			expected: 1,
		},
		{
			name: "multiple UUIDs",
			input: UUIDArray{
				uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8"),
				uuid.MustParse("7c9e6679-7425-40de-944b-e07fc1f90ae7"),
			},
			expected: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.input.Len()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestUUIDArray_IsEmpty(t *testing.T) {
	tests := []struct {
		name     string
		input    UUIDArray
		expected bool
	}{
		{
			name:     "nil array",
			input:    nil,
			expected: true,
		},
		{
			name:     "empty array",
			input:    UUIDArray{},
			expected: true,
		},
		{
			name: "with UUIDs",
			input: UUIDArray{
				uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.input.IsEmpty()
			assert.Equal(t, tt.expected, result)
		})
	}
}

// Benchmark tests
func BenchmarkUUIDArray_Scan_Empty(b *testing.B) {
	input := []byte("{}")
	var arr UUIDArray

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = arr.Scan(input)
	}
}

func BenchmarkUUIDArray_Scan_Single(b *testing.B) {
	input := []byte("{550e8400-e29b-41d4-a716-446655440000}")
	var arr UUIDArray

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = arr.Scan(input)
	}
}

func BenchmarkUUIDArray_Scan_Multiple(b *testing.B) {
	input := []byte("{550e8400-e29b-41d4-a716-446655440000,6ba7b810-9dad-11d1-80b4-00c04fd430c8,7c9e6679-7425-40de-944b-e07fc1f90ae7}")
	var arr UUIDArray

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = arr.Scan(input)
	}
}

func BenchmarkUUIDArray_Value_Multiple(b *testing.B) {
	arr := UUIDArray{
		uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
		uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8"),
		uuid.MustParse("7c9e6679-7425-40de-944b-e07fc1f90ae7"),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = arr.Value()
	}
}
