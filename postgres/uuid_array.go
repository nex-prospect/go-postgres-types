package postgres

import (
	"database/sql/driver"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// UUIDArray is a custom type for handling PostgreSQL UUID arrays.
//
// PostgreSQL stores UUID arrays in the format {uuid1,uuid2,uuid3}, but Go's
// standard []uuid.UUID type cannot scan this format directly when using
// db.Raw().Scan() or similar methods with GORM/database/sql.
//
// This type implements sql.Scanner and driver.Valuer interfaces to handle
// the conversion automatically.
//
// Example usage:
//
//	type User struct {
//	    ID      uuid.UUID         `json:"id"`
//	    TagIDs  postgres.UUIDArray `json:"tag_ids"`
//	}
//
//	// In SQL query:
//	// SELECT id, COALESCE(array_agg(tag_id), ARRAY[]::uuid[]) as tag_ids
//	// FROM users LEFT JOIN user_tags ON ...
//
//	var user User
//	err := db.Raw(query).Scan(&user).Error
type UUIDArray []uuid.UUID

// Scan implements the sql.Scanner interface for UUIDArray.
//
// It handles multiple input formats:
//   - PostgreSQL array format: {uuid1,uuid2,uuid3}
//   - String representation: same as above
//   - []interface{} with string or []byte elements
//   - nil (returns empty array)
//
// The method properly handles:
//   - Empty arrays: {} or ""
//   - Single UUIDs: {uuid}
//   - Multiple UUIDs: {uuid1,uuid2,uuid3}
//   - UUIDs with or without quotes: {"uuid"} or {uuid}
func (a *UUIDArray) Scan(value interface{}) error {
	if value == nil {
		*a = UUIDArray{}
		return nil
	}

	switch v := value.(type) {
	case []byte:
		return a.scanBytes(v)
	case string:
		return a.scanBytes([]byte(v))
	case []interface{}:
		return a.scanArray(v)
	default:
		return fmt.Errorf("unsupported type for UUIDArray: %T", value)
	}
}

// scanBytes handles PostgreSQL's byte/string array format: {uuid1,uuid2,uuid3}
func (a *UUIDArray) scanBytes(bytes []byte) error {
	str := string(bytes)

	// Handle empty array: {} or empty string
	str = strings.Trim(str, "{}")
	if str == "" {
		*a = UUIDArray{}
		return nil
	}

	// Split by comma and parse each UUID
	parts := strings.Split(str, ",")
	uuids := make([]uuid.UUID, 0, len(parts))

	for _, part := range parts {
		// Clean up the string (remove spaces and quotes)
		part = strings.Trim(part, " \"")
		if part == "" {
			continue
		}

		// Parse UUID
		parsed, err := uuid.Parse(part)
		if err != nil {
			return fmt.Errorf("failed to parse UUID '%s': %w", part, err)
		}
		uuids = append(uuids, parsed)
	}

	*a = uuids
	return nil
}

// scanArray handles []interface{} input (less common but supported)
func (a *UUIDArray) scanArray(arr []interface{}) error {
	uuids := make([]uuid.UUID, 0, len(arr))

	for _, item := range arr {
		switch v := item.(type) {
		case string:
			parsed, err := uuid.Parse(v)
			if err != nil {
				return fmt.Errorf("failed to parse UUID '%s': %w", v, err)
			}
			uuids = append(uuids, parsed)
		case []byte:
			str := string(v)
			str = strings.Trim(str, "\"")
			parsed, err := uuid.Parse(str)
			if err != nil {
				return fmt.Errorf("failed to parse UUID '%s': %w", str, err)
			}
			uuids = append(uuids, parsed)
		default:
			return fmt.Errorf("unsupported type in array: %T", item)
		}
	}

	*a = uuids
	return nil
}

// Value implements the driver.Valuer interface for UUIDArray.
//
// It converts the Go slice to PostgreSQL array format: {uuid1,uuid2,uuid3}
//
// This is useful when inserting or updating records with UUID arrays:
//
//	db.Exec("UPDATE users SET tag_ids = ? WHERE id = ?", uuidArray, userID)
//
// Returns:
//   - Empty array as "{}"
//   - Single UUID as {"uuid"}
//   - Multiple UUIDs as {"uuid1","uuid2","uuid3"}
func (a UUIDArray) Value() (driver.Value, error) {
	if a == nil || len(a) == 0 {
		return "{}", nil
	}

	// Convert UUIDs to strings with quotes
	uuids := make([]string, len(a))
	for i, u := range a {
		uuids[i] = fmt.Sprintf("\"%s\"", u.String())
	}

	// Return PostgreSQL array format
	return fmt.Sprintf("{%s}", strings.Join(uuids, ",")), nil
}

// ToUUIDSlice converts UUIDArray to a regular []uuid.UUID slice.
// This is useful when you need to work with the standard uuid.UUID slice type.
func (a UUIDArray) ToUUIDSlice() []uuid.UUID {
	if a == nil {
		return nil
	}
	return []uuid.UUID(a)
}

// FromUUIDSlice creates a UUIDArray from a []uuid.UUID slice.
// This is useful when converting from standard uuid.UUID slices.
func FromUUIDSlice(slice []uuid.UUID) UUIDArray {
	if slice == nil {
		return nil
	}
	return UUIDArray(slice)
}

// Contains checks if the array contains a specific UUID.
func (a UUIDArray) Contains(target uuid.UUID) bool {
	for _, id := range a {
		if id == target {
			return true
		}
	}
	return false
}

// Len returns the length of the array.
func (a UUIDArray) Len() int {
	return len(a)
}

// IsEmpty returns true if the array is nil or has zero length.
func (a UUIDArray) IsEmpty() bool {
	return len(a) == 0
}
