package main

// Checking the commit to git.

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

// global Database pointer for handlers to use
var db *sql.DB

type Task struct {
	ID               int    `json:"id"`
	Description      string `json:"description"`
	CreatedTimestamp string `json:"createdTimestamp"`
}

// TODO: Implement API Error Handling
// type ErrorResponse struct {
// 	Error   string `json:"error"`
// 	Message string `json:"message"`
// 	Detail  string `json:"detail"`
// }

func sendError(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}

func getHealth(c *gin.Context) {
	err := db.Ping()

	if err != nil {
		log.Printf("Error pinging MySQL database: %s\n", err.Error())
		sendError(c, http.StatusInternalServerError, "database not reachable")
		return
	}

	log.Println("Successful ping")
	c.JSON(http.StatusOK, gin.H{
		"message": "Database connected successfully",
	})
}

func getTasks(c *gin.Context) {

	// Query Task Table
	rows, err := db.Query("SELECT id, description, created_timestamp FROM Tasks")
	if err != nil {
		log.Printf("Error querying Task table: %s\n", err.Error())
		sendError(c, http.StatusInternalServerError, "could not fetch tasks")
		return
	}
	defer rows.Close()

	tasks := []Task{}
	for rows.Next() {
		var task Task
		err := rows.Scan(&task.ID, &task.Description, &task.CreatedTimestamp)
		if err != nil {
			log.Printf("Error converting rows: %s\n", err.Error())
			sendError(c, http.StatusInternalServerError, "could not fetch tasks")
			return
		}
		tasks = append(tasks, task)
	}

	// did the loop stop because of an error?
	if err := rows.Err(); err != nil {
		log.Printf("Error reading rows: %s\n", err)
		sendError(c, http.StatusInternalServerError, "could not fetch tasks")
		return
	}

	// Return response
	c.JSON(http.StatusOK, tasks)
}

// POST fn to create a task.
func createTask(c *gin.Context) {
	// reading the json input
	var input Task
	err := c.ShouldBindJSON(&input)
	if err != nil {
		log.Printf("Bad JSON error: %s\n", err.Error())
		sendError(c, http.StatusBadRequest, "invalid JSON")
		return
	}

	input.Description = strings.TrimSpace(input.Description)
	if input.Description == "" {
		log.Println("description is empty")
		sendError(c, http.StatusBadRequest, "description is required")
		return
	}

	if utf8.RuneCountInString(input.Description) > 255 {
		sendError(c, http.StatusBadRequest, "description must be 255 characters or less")
		return
	}

	result, err := db.Exec("INSERT INTO Tasks (description) VALUES (?)", input.Description)
	if err != nil {
		log.Printf("Error inserting the task: %s\n", err.Error())
		sendError(c, http.StatusInternalServerError, "could not create task")
		return
	}

	id, err := result.LastInsertId()
	if err != nil {
		log.Printf("Reading ID Failed: %s\n", err.Error())
		sendError(c, http.StatusInternalServerError, "could not create task")
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": id})

}

func getTaskById(c *gin.Context) {
	idText := c.Param("id")

	id, err := strconv.Atoi(idText)

	if err != nil {
		log.Printf("Id conversion to string failed: %s", err.Error())
		sendError(c, http.StatusBadRequest, "id must be a number")
		return

	}

	var task Task
	err = db.QueryRow("SELECT id, description, created_timestamp FROM Tasks WHERE id = ?", id).
		Scan(&task.ID, &task.Description, &task.CreatedTimestamp)
	if errors.Is(err, sql.ErrNoRows) {
		sendError(c, http.StatusNotFound, "task not found")
		return
	}
	if err != nil {
		log.Printf("Error fetching the row from db: %s\n", err)
		sendError(c, http.StatusInternalServerError, "could not fetch task")
		return
	}

	c.JSON(http.StatusOK, task)

}

func deleteTask(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		sendError(c, http.StatusBadRequest, "invalid id")
		return
	}

	result, err := db.Exec("DELETE FROM Tasks WHERE id = ?", id)
	if err != nil {
		log.Printf("Error deleting the task: %s\n", err)
		sendError(c, http.StatusInternalServerError, "could not delete task")
		return
	}

	count, err := result.RowsAffected()
	if err != nil {
		log.Printf("Error reading rows affected: %s\n", err)
		sendError(c, http.StatusInternalServerError, "could not delete task")
		return
	}
	if count == 0 {
		sendError(c, http.StatusNotFound, "task not found")
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Task deleted successfully"})
}

func main() {
	router := gin.Default()

	// Get MYSQL variables
	username := os.Getenv("MYSQL_USER")
	password := os.Getenv("MYSQL_PASSWORD")
	host := os.Getenv("MYSQL_HOST")
	port := os.Getenv("MYSQL_PORT")
	database := os.Getenv("MYSQL_DATABASE")

	log.Println("Attempting to open MySQL connection")

	// Establish DB connection.
	// Format: USER:PASSWORD@tcp(HOST:PORT)/DATABASE
	conn, err := sql.Open("mysql", fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", username, password, host, port, database))

	if err != nil {
		log.Fatalf("Error opening MySQL connection: %s", err.Error())
	}

	db = conn

	router.GET("/health", getHealth)
	router.GET("/tasks", getTasks)
	router.POST("/tasks", createTask)
	router.GET("/tasks/:id", getTaskById)
	router.DELETE("/tasks/:id", deleteTask)

	err = router.Run(":8090")

	if err != nil {
		log.Fatal(err)
	}
}
