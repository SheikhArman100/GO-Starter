package types

// UserSearchFields defines the fields that can be searched for users
var UserSearchFields = []string{"name", "email", "phone_number"}

// UserFilters defines the filters for listing users
type UserFilters struct {
	CommonFilters
	Role       *string `form:"role"`
	IsVerified *bool   `form:"isVerified"`
}
