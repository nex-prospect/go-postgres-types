package main

import (
	"fmt"
	"log"

	"github.com/YOUR_USERNAME/go-postgres-types/postgres"
	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// User represents a user with multiple tags
type User struct {
	ID     uuid.UUID         `json:"id" gorm:"type:uuid;primary_key"`
	Name   string            `json:"name"`
	Email  string            `json:"email"`
	TagIDs postgres.UUIDArray `json:"tag_ids" gorm:"-"` // Not a DB column, populated via raw queries
}

// Tag represents a tag that can be assigned to users
type Tag struct {
	ID   uuid.UUID `json:"id" gorm:"type:uuid;primary_key"`
	Name string    `json:"name"`
}

// UserTag is the junction table
type UserTag struct {
	UserID uuid.UUID `gorm:"type:uuid;primaryKey"`
	TagID  uuid.UUID `gorm:"type:uuid;primaryKey"`
}

func main() {
	// Connect to database
	dsn := "host=localhost user=postgres password=postgres dbname=testdb port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Auto migrate tables
	if err := db.AutoMigrate(&User{}, &Tag{}, &UserTag{}); err != nil {
		log.Fatal("Failed to migrate:", err)
	}

	// Example 1: Fetch users with their tags using raw SQL with array aggregation
	fmt.Println("=== Example 1: Fetch Users with Tags (Raw SQL) ===")
	users, err := getUsersWithTags(db)
	if err != nil {
		log.Fatal("Failed to fetch users:", err)
	}

	for _, user := range users {
		fmt.Printf("User: %s, Email: %s, Tags: %d\n", user.Name, user.Email, user.TagIDs.Len())
		if !user.TagIDs.IsEmpty() {
			fmt.Printf("  Tag IDs: %v\n", user.TagIDs)
		}
	}

	// Example 2: Check if user has a specific tag
	fmt.Println("\n=== Example 2: Check if User has Tag ===")
	if len(users) > 0 && !users[0].TagIDs.IsEmpty() {
		targetTag := users[0].TagIDs[0]
		if users[0].TagIDs.Contains(targetTag) {
			fmt.Printf("User %s has tag %s\n", users[0].Name, targetTag)
		}
	}

	// Example 3: Update user tags
	fmt.Println("\n=== Example 3: Update User Tags ===")
	if len(users) > 0 {
		newTags := postgres.UUIDArray{
			uuid.New(),
			uuid.New(),
		}
		if err := updateUserTags(db, users[0].ID, newTags); err != nil {
			log.Printf("Failed to update tags: %v\n", err)
		} else {
			fmt.Printf("Updated tags for user %s\n", users[0].Name)
		}
	}

	// Example 4: Complex query with multiple CTEs
	fmt.Println("\n=== Example 4: Complex Query with CTEs ===")
	usersWithStats, err := getUsersWithStatsAndTags(db)
	if err != nil {
		log.Fatal("Failed to fetch users with stats:", err)
	}

	for _, user := range usersWithStats {
		fmt.Printf("User: %s, Tags: %d\n", user.Name, user.TagIDs.Len())
	}
}

// getUsersWithTags demonstrates fetching users with their tags using array aggregation
func getUsersWithTags(db *gorm.DB) ([]User, error) {
	var users []User

	query := `
		WITH user_tags_agg AS (
			SELECT
				user_id,
				array_agg(tag_id) as tag_ids
			FROM user_tags
			GROUP BY user_id
		)
		SELECT
			u.id,
			u.name,
			u.email,
			COALESCE(uta.tag_ids, ARRAY[]::uuid[]) as tag_ids
		FROM users u
		LEFT JOIN user_tags_agg uta ON u.id = uta.user_id
		ORDER BY u.name
	`

	err := db.Raw(query).Scan(&users).Error
	return users, err
}

// getUsersWithStatsAndTags demonstrates a more complex query
func getUsersWithStatsAndTags(db *gorm.DB) ([]User, error) {
	var users []User

	query := `
		WITH user_tags_agg AS (
			SELECT
				user_id,
				array_agg(tag_id) FILTER (WHERE tag_id IS NOT NULL) as tag_ids
			FROM user_tags
			GROUP BY user_id
		),
		user_stats AS (
			SELECT
				id,
				name,
				email
			FROM users
			WHERE email IS NOT NULL
		)
		SELECT
			us.id,
			us.name,
			us.email,
			COALESCE(uta.tag_ids, ARRAY[]::uuid[]) as tag_ids
		FROM user_stats us
		LEFT JOIN user_tags_agg uta ON us.id = uta.user_id
		ORDER BY us.name
	`

	err := db.Raw(query).Scan(&users).Error
	return users, err
}

// updateUserTags demonstrates updating user tags
func updateUserTags(db *gorm.DB, userID uuid.UUID, tags postgres.UUIDArray) error {
	// First, delete existing tags
	if err := db.Where("user_id = ?", userID).Delete(&UserTag{}).Error; err != nil {
		return err
	}

	// Then, insert new tags
	for _, tagID := range tags {
		userTag := UserTag{
			UserID: userID,
			TagID:  tagID,
		}
		if err := db.Create(&userTag).Error; err != nil {
			return err
		}
	}

	return nil
}

// Example helper functions

// ConvertToRegularSlice shows how to convert to []uuid.UUID
func ConvertToRegularSlice(arr postgres.UUIDArray) []uuid.UUID {
	return arr.ToUUIDSlice()
}

// ConvertFromRegularSlice shows how to convert from []uuid.UUID
func ConvertFromRegularSlice(slice []uuid.UUID) postgres.UUIDArray {
	return postgres.FromUUIDSlice(slice)
}

// FilterUsers demonstrates filtering users by tag
func FilterUsers(users []User, tagID uuid.UUID) []User {
	var filtered []User
	for _, user := range users {
		if user.TagIDs.Contains(tagID) {
			filtered = append(filtered, user)
		}
	}
	return filtered
}
