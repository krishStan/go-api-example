package main

// Checking the commit to git.

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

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

func getHealth(c *gin.Context) {
	err := db.Ping()

	if err != nil {
		log.Printf("Error pinging MySQL database: %s\n", err.Error())
		c.Writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	log.Println("Successful ping")
	c.Writer.WriteHeader(http.StatusOK)
}

func getTasks(c *gin.Context) {
	log.Println("Attempting query to Task table")

	// Query Task Table
	rows, err := db.Query("SELECT id, description, created_timestamp FROM Tasks")
	if err != nil {
		log.Printf("Error querying Task table: %s\n", err.Error())
		c.Writer.WriteHeader(http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var task Task
		err := rows.Scan(&task.ID, &task.Description, &task.CreatedTimestamp)
		if err != nil {
			log.Printf("Error converting rows: %s\n", err.Error())
			c.Writer.WriteHeader(http.StatusInternalServerError)
			return
		}
		tasks = append(tasks, task)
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
		c.Writer.WriteHeader(http.StatusBadRequest)
		return
	}

	if input.Description == "" {
		log.Println("description is empty")
		c.Writer.WriteHeader(http.StatusBadRequest)
		return
	}

	result, err := db.Exec("INSERT INTO Tasks (description) VALUE (?)", input.Description)
	if err != nil {
		log.Printf("Error inserting the task: %s\n", err.Error())
		c.Writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	id, err := result.LastInsertId()
	if err != nil {
		log.Printf("Reading ID Failed: %s\n", err.Error())
		c.Writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": id})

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

	err = router.Run(":8090")

	if err != nil {
		log.Fatal(err)
	}
}
