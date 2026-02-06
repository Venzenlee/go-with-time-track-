package handlers

import (
	"net/http"
	"strconv"
	"time"
	"todoapp/config"
	"todoapp/models"

	"github.com/gin-gonic/gin"
)
//@Summary Create a new task 
//@Description Add a new task and assign it to a user 
//@Tags tasks
//@Param task body models.Task true "Task payload"
//@Success 201 {object} models.Task 
//@Failure 400 {object} map[string]string "Invalid input"
//@Router /tasks [post]
func CreateTask(c *gin.Context) {
	var task models.Task
	if err := c.ShouldBindJSON(&task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	task.Status = "pending"
	task.CreatedAt = time.Now()
	config.DB.Create(&task)
	c.JSON(http.StatusOK, task)
}
//@Summary Get all tasks 
//@Description Retrieve a list of all tasks 
//@Tags tasks 
//@Security BearerAuth
//@Success 200 {array} models.Task
//@Router /tasks [get]
func GetTasks(c *gin.Context) {
	role := c.GetString("role")
	userID := c.GetUint("userID")
	var tasks []models.Task
	if role == "employer" {
		config.DB.Where("assigned_to = ?", userID).Find(&tasks)
	} else {
		config.DB.Find(&tasks)
	}
	c.JSON(http.StatusOK, tasks)
}

// @Summary Update the status of a task
// @Description Change the status of a task (pick, start, pause, complete)
// @Tags tasks
// @Param id path int true "Task ID"
// @Param action query string true "Action to perform (pick, start, pause, complete)"
// @Success 200 {object} models.Task
// @Failure 400 {object} map[string]string "Invalid action"
// @Failure 403 {object} map[string]string "Not allowed"
// @Failure 404 {object} map[string]string "Task not found"
// @Router /tasks/{id} [put]
// Update task workflow: pick, start, pause, complete
func UpdateTaskStatus(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var task models.Task
	if err := config.DB.First(&task, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	role := c.GetString("role")
	userID := c.GetUint("userID")
	if role == "employer" && task.AssignedTo != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Not allowed"})
		return
	}

	action := c.Query("action") // pick, start, pause, complete

	switch action {
	case "pick":
		task.Status = "picked"
	case "start":
		now := time.Now()
		task.Status = "started"
		task.StartTime = &now
	case "pause":
		now := time.Now()
		task.Status = "paused"
		task.EndTime = &now
		if task.StartTime != nil {
			dur := now.Sub(*task.StartTime).Seconds()
			task.TotalDuration = &dur
		}
	case "complete":
		now := time.Now()
		task.Status = "completed"
		task.EndTime = &now
		if task.StartTime != nil {
			dur := now.Sub(*task.StartTime).Seconds()
			task.TotalDuration = &dur
		}
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid action"})
		return
	}

	config.DB.Save(&task)
	c.JSON(http.StatusOK, task)
}
 // @Summary Delete a task
// @Description Delete a task by ID (only allowed for employer assigned to the task)
// @Tags tasks
// @Param id path int true "Task ID"
// @Success 200 {object} map[string]string "Deleted"
// @Failure 403 {object} map[string]string "Not allowed"
// @Failure 404 {object} map[string]string "Task not found"
// @Router /tasks/{id} [delete]
func DeleteTask(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	role := c.GetString("role")
	userID := c.GetUint("userID")
	var task models.Task
	if err := config.DB.First(&task, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}
	if role == "employer" && task.AssignedTo != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Not allowed"})
		return
	}
	config.DB.Delete(&task)
	c.JSON(http.StatusOK, gin.H{"message": "Deleted"})
}
