package models

import "time"

type User struct {
	UserID    uint      `gorm:"primaryKey" json:"user_id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Password  string    `json:"-"` // hashed password
	CreatedAt time.Time `json:"created_at"`
	Tasks     []Task    `gorm:"foreignKey:AssignedTo" json:"tasks"`
	Role      Role      `gorm:"foreignKey:UserID" json:"role"`
}
