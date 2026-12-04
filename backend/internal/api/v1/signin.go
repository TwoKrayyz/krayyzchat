package v1

import (
	"net/http"
	"database/sql"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"github.com/gin-contrib/sessions"
	"github.com/TwoKrayyz/krayyzchat/internal/database"
)

type SigninRequest struct {
	Username	string	`json:"username" binding:"required"`
	Password	string	`json:"password" binding:"required"`
}

func Signin(c *gin.Context) {
	var dbUsername string
	var dbPasswordHash string
	var dbUserID string
	var request SigninRequest

	db, err := database.Connect()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Error connecting to database with sigin",
			"details": err.Error(),
		})

		return
	}

	if err := c.ShouldBind(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":"Invalid binding",
			"details": err.Error(),
		})

		return
	}

	username := request.Username
	password := request.Password

	result := db.QueryRow(
		"SELECT id, username, password_hash FROM users WHERE username = $1",
		username,
	).Scan(&dbUserID, &dbUsername, &dbPasswordHash)

	switch result {
		case nil: {
			err := bcrypt.CompareHashAndPassword(
				[]byte(dbPasswordHash), []byte(password),
			)
			if err != nil {
				c.JSON(http.StatusUnauthorized, gin.H{
					"error": "Username or password is incorrect",
				})

				return
			}

			session := sessions.Default(c)
			session.Set("user_id", dbUserID)
			if err := session.Save(); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Something's wrong with session save in signin",
					"details": err.Error(),
				})
	
				return
			}

			c.JSON(http.StatusOK, gin.H{
				"redirect": "/me",
			})

			return
		}
		case sql.ErrNoRows: {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Username or password is incorrect",
			})

			return
		}
		default: {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": result.Error(),
			})
			return
		}
	}
}