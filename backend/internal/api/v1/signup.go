package v1

import (
	"net/http"
	"database/sql"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"github.com/TwoKrayyz/krayyzchat/internal/database"
)

type SignupRequest struct {
	DisplayName	string	`json:"displayName" binding:"required"`
	Username	string	`json:"username" binding:"required"`
	Email		string	`json:"email" binding:"required"`
	Password	string	`json:"password" binding:"required"`
	DateOfBirth	string	`json:"dateOfBirth" binding:"required"`
}

func Signup(c *gin.Context) {
	var dbUsername string
	var dbPasswordHash string
	var request SignupRequest

	db, err := database.Connect()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Unable to connect to database",
			"details": err.Error(),
		})

		return
	}

	if err := c.ShouldBind(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid binding",
			"details": err.Error(),
		})

		return
	}

	displayName := request.DisplayName
	username := request.Username
	email := request.Email
	password := request.Password
	dateOfBirth := request.DateOfBirth

	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(password), bcrypt.DefaultCost,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Couldn't hash password",
			"details": err.Error(),
		})

		return
	}

	result := db.QueryRow(
		"SELECT username, password_hash FROM users WHERE username = $1",
		username,
	).Scan(&dbUsername, &dbPasswordHash)

	switch result {
		case nil:
			c.JSON(http.StatusConflict, gin.H{
				"error": "User already exists",
			})

			return
		case sql.ErrNoRows:
			result, err := db.Exec(
				"INSERT INTO users (display_name, username, email, password_hash, date_of_birth) VALUES ($1, $2, $3, $4, $5)",
				displayName,
				username,
				email,
				passwordHash,
				dateOfBirth,
			)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Failed to execute database",
					"details": err.Error(),
				})

				return
			}

			if _, err := result.RowsAffected(); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Couldn't get affected rows",
					"details": err.Error(),
				})

				return 
			}

			c.JSON(http.StatusCreated, gin.H{
				"redirect": "/me",
			})

			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "Something's wrong with database result",
				"details": err,
			})
		
			return
	}
}