package handler

import (
	"log"
	"fmt"
	"net/http"
	"database/sql"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"github.com/TwoKrayyz/krayyzchat/database"
)

func Signup(c *gin.Context) {
	type SignupForm struct {
		DisplayName	string	`json:"displayName" binding:"required"`
		Username	string	`json:"username" binding:"required"`
		Email		string	`json:"email" binding:"required"`
		Password	string	`json:"password" binding:"required"`
		DateOfBirth	string	`json:"dateOfBirth" binding:"required"`
	}

	var signupData SignupForm

	err := c.ShouldBind(&signupData)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Having trouble binding to signupForm:", "error": err.Error()})
	}

	displayName := signupData.DisplayName
	username := signupData.Username
	email := signupData.Email
	password := signupData.Password
	dateOfBirth := signupData.DateOfBirth

	db, err := database.Database()
	if err != nil {
		log.Fatal("Error with database connection in signup:", err)
	}

	var dbUsername string
	var dbPasswordHash string

	result := db.QueryRow("SELECT username, password_hash FROM users WHERE username = $1", username).Scan(&dbUsername, &dbPasswordHash)

	switch result {
		case nil:
			c.JSON(http.StatusFound, gin.H{"message": "User already exists!"})
		case sql.ErrNoRows:
			passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
			if err != nil {
				log.Fatal("Problem hashing password:", err)
			}

			result, err := db.Exec("INSERT INTO users (display_name, username, email, password_hash, date_of_birth) VALUES ($1, $2, $3, $4, $5)", displayName, username, email, passwordHash, dateOfBirth)
			if err != nil {
				log.Fatal("Error when putting a user in database for signup", err)
			}

			rows, err := result.RowsAffected()
			if err != nil {
				log.Fatal("Error with signup effected database rows:", err)
			}

			fmt.Println("Rows Effected:", rows)

			c.JSON(http.StatusCreated, gin.H{"message": "user created!"})

		default:
			log.Fatal("Error with database when searching for user in signup:", result)
	}
}