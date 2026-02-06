package models

import "time"

type Task struct {
	TaskID        uint       `gorm:"primaryKey" json:"task_id"`
	Taskname      string     `json:"taskname"`
	AssignedTo    uint       `json:"assigned_to"`
	Status        string     `json:"status"` // pending, picked, started, paused, completed
	CreatedAt     time.Time  `json:"created_at"`
	DeletedAt     *time.Time `json:"deleted_at"`
	StartTime     *time.Time `json:"start_time"`
	EndTime       *time.Time `json:"end_time"`
	TotalDuration *float64   `json:"total_duration"` // in seconds
}
