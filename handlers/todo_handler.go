package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"todo-app/database"
	"todo-app/models"

	"github.com/gin-gonic/gin"
)

//
// CREATE TODO
//
func CreateTodo(c *gin.Context) {
	var todo models.Todo

	if err := c.ShouldBindJSON(&todo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	query := `
		INSERT INTO todos (title, description, status, due_date)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`

	err := database.DB.QueryRow(
		query,
		todo.Title,
		todo.Description,
		todo.Status,
		todo.DueDate,
	).Scan(
		&todo.ID,
		&todo.CreatedAt,
		&todo.UpdatedAt,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, todo)
}

//
// GET TODOS
//
func GetTodos(c *gin.Context) {
	rows, err := database.DB.Query(`
		SELECT id, title, description, status, due_date, created_at, updated_at
		FROM todos
		ORDER BY id DESC
	`)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	defer rows.Close()

	var todos []models.Todo

	for rows.Next() {
		var todo models.Todo

		err := rows.Scan(
			&todo.ID,
			&todo.Title,
			&todo.Description,
			&todo.Status,
			&todo.DueDate,
			&todo.CreatedAt,
			&todo.UpdatedAt,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		todos = append(todos, todo)
	}

	c.JSON(http.StatusOK, todos)
}

//
// GET TODO BY ID
//
func GetTodoByID(c *gin.Context) {
	id := c.Param("id")

	var todo models.Todo

	query := `
		SELECT id, title, description, status, due_date, created_at, updated_at
		FROM todos
		WHERE id = $1
	`

	err := database.DB.QueryRow(query, id).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Description,
		&todo.Status,
		&todo.DueDate,
		&todo.CreatedAt,
		&todo.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "Todo not found",
			})
			return
		}

	fmt.Println("ERROR :", err)

c.JSON(http.StatusInternalServerError, gin.H{
    "error": err.Error(),
})
	 
		return
	}

	c.JSON(http.StatusOK, todo)
}

//
// UPDATE TODO
//
func UpdateTodo(c *gin.Context) {
	id := c.Param("id")

	var todo models.Todo

	if err := c.ShouldBindJSON(&todo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	query := `
		UPDATE todos
		SET
			title = $1,
			description = $2,
			status = $3,
			due_date = $4,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $5
	`

	result, err := database.DB.Exec(
		query,
		todo.Title,
		todo.Description,
		todo.Status,
		todo.DueDate,
		id,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	rowsAffected, _ := result.RowsAffected()

	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "Todo not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Todo updated successfully",
	})
}

//
// DELETE TODO
//
func DeleteTodo(c *gin.Context) {
	id := c.Param("id")

	result, err := database.DB.Exec(`DELETE FROM todos WHERE id = $1`, id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	rowsAffected, _ := result.RowsAffected()

	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "Todo not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Todo deleted successfully",
	})
}