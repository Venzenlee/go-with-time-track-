package models

type Role struct {
	Role   string `json:"role"`
	UserID uint   `gorm:"unique" json:"user_id"` // tied to user
}
