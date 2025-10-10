package db

import (
	"fmt"
	"log"
	"os"

	"ccsp-futa-alumni/models"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Init() error {
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASSWORD")
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	name := os.Getenv("DB_NAME")

	if user == "" || pass == "" || host == "" || port == "" || name == "" {
		log.Println("DB env not fully set; using defaults from .env.example")
		user = "root"
		pass = "root"
		host = "db"
		port = "3306"
		name = "ccsp_alumni"
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&multiStatements=true", user, pass, host, port, name)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return err
	}
	DB = db

	// Auto migrate
	if err := DB.AutoMigrate(&models.User{}); err != nil {
		return err
	}
	return nil
}

func CreateDefaultUser() error {
	// default admin user
	email := "test@gmail.com"
	pass := "12345678"
	var u models.User
	res := DB.Where("email = ?", email).First(&u)
	if res.Error == nil {
		// exists
		return nil
	}
	if res.Error != nil && res.Error != gorm.ErrRecordNotFound {
		return res.Error
	}
	// create
	user := models.User{
		Email:    email,
		Password: models.HashPassword(pass),
		Role:     "admin",
	}
	if err := DB.Create(&user).Error; err != nil {
		return err
	}
	return nil
}
