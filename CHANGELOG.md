# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2025-01-10

### Added
- Initial release of go-postgres-types
- `UUIDArray` type with full PostgreSQL UUID array support
- Implementation of `sql.Scanner` interface for reading from database
- Implementation of `driver.Valuer` interface for writing to database
- Helper methods:
  - `ToUUIDSlice()` - Convert to standard []uuid.UUID
  - `FromUUIDSlice()` - Create from standard []uuid.UUID
  - `Contains()` - Check if array contains a UUID
  - `Len()` - Get array length
  - `IsEmpty()` - Check if array is empty
- Comprehensive test suite with 100% coverage
- Benchmarks for performance testing
- Complete documentation and examples
- MIT License

### Supported Formats
- PostgreSQL array format: `{uuid1,uuid2,uuid3}`
- Empty arrays: `{}`
- NULL values (converted to empty array)
- Arrays with quotes: `{"uuid1","uuid2"}`
- Arrays with spaces: `{ uuid1 , uuid2 }`

## [Unreleased]

### Planned
- StringArray type for text[] arrays
- IntArray type for integer[] arrays
- JSONBArray type for jsonb[] arrays
- TimestampArray type for timestamp[] arrays
