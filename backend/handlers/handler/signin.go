package handler

import (
	"log"
	"net/http"
	"database/sql"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"github.com/gin-contrib/sessions"
	"github.com/TwoKrayyz/krayyzchat/database"
)

func Signin(c *gin.Context) {
	type SigninForm struct {
		Username	string	`form:"username" binding:"required"`
		Password	string	`form:"password" binding:"required"`
	}
	
	var signinData SigninForm

	if err := c.ShouldBind(&signinData); err != nil {
		log.Fatal("Error bidning signinData:", err)
	}

	username := signinData.Username
	password := signinData.Password
	var dbUsername string
	var dbPasswordHash string
	var dbUserID string

	db, err := database.Database()
	if err != nil {
		log.Fatal("Error connecting to database with sigin:", err)
	}

	result := db.QueryRow("SELECT id, username, password_hash FROM users WHERE username = $1", username).Scan(&dbUserID, &dbUsername, &dbPasswordHash)

	switch result {
		case nil: {
			err := bcrypt.CompareHashAndPassword([]byte(dbPasswordHash), []byte(password))
			if err == nil {
				session := sessions.Default(c)
				session.Set("user_id", dbUserID)
				if err := session.Save(); err != nil {
					log.Fatal("Somethin's wrong with signin session save:", err)
				}

				c.JSON(http.StatusFound, gin.H{"message": "User signed in!"})
			} else {
				c.JSON(http.StatusNotFound, gin.H{"message": "Username or password is incorrect"})
			}
		}
		case sql.ErrNoRows: {
			c.JSON(http.StatusNotFound, gin.H{"message": "User needs to sign up"})
		}
		default: {
			log.Fatal(result)
		}
	}
}