package handler

import (
	"net/http"
	"database/sql"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"github.com/gin-contrib/sessions"
	"github.com/TwoKrayyz/krayyzchat/database"
)

func Signin(c *gin.Context) {
	type SigninForm struct {
		Username	string	`json:"username" binding:"required"`
		Password	string	`json:"password" binding:"required"`
	}
	
	var signinData SigninForm

	if err := c.ShouldBind(&signinData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"Error binding signinData": err})
		return
	}

	username := signinData.Username
	password := signinData.Password
	var dbUsername string
	var dbPasswordHash string
	var dbUserID string

	db, err := database.Database()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"Error connecting to database with sigin": err})
		return
	}

	result := db.QueryRow("SELECT id, username, password_hash FROM users WHERE username = $1", username).Scan(&dbUserID, &dbUsername, &dbPasswordHash)

	switch result {
		case nil: {
			err := bcrypt.CompareHashAndPassword([]byte(dbPasswordHash), []byte(password))
			if err == nil {
				session := sessions.Default(c)
				session.Set("user_id", dbUserID)
				if err := session.Save(); err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"Something's wrong with session save in signin": err})
					return
				}

				c.JSON(http.StatusOK, gin.H{"redirect": "/me"})
				return
			} else {
				c.JSON(http.StatusUnauthorized, gin.H{"message": "Username or password is incorrect"})
				return
			}
		}
		case sql.ErrNoRows: {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "User needs to sign up"})
			return
		}
		default: {
			c.JSON(http.StatusInternalServerError, gin.H{"error": result})
			return
		}
	}
}