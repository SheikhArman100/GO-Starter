package main

import (
	"fmt"
	"log"
	"my-project/internal/config"
	"my-project/internal/database"
	"my-project/internal/logger"
	"my-project/internal/model"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	// 1. Load config
	cfg := config.Load()

	// 2. Init loggers
	if err := logger.InitLoggers(); err != nil {
		log.Fatalf("Failed to initialize loggers: %v", err)
	}

	// 3. Init database
	dbService := database.New(cfg.DB)
	db := dbService.DB()

	// 4. Define users to seed
	password := "123456"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("Failed to hash password: %v", err)
	}

	users := []model.User{
		{
			Name:        "Sheikh Arman",
			Email:       "sheikharman@softograph.com",
			PhoneNumber: "1234567890",
			Password:    string(hashedPassword),
			Role:        model.RoleAdmin,
			IsVerified:  true,
		},
		{
			Name:        "Sheikh Abir",
			Email:       "sheikharman@gmail.com",
			PhoneNumber: "1234567891",
			Password:    string(hashedPassword),
			Role:        model.RoleUser,
			IsVerified:  true,
		},
		{
			Name:        "Test User 2",
			Email:       "user2@example.com",
			PhoneNumber: "1234567892",
			Password:    string(hashedPassword),
			Role:        model.RoleUser,
			IsVerified:  true,
		},
		{
			Name:        "Test User 3",
			Email:       "user3@example.com",
			PhoneNumber: "1234567893",
			Password:    string(hashedPassword),
			Role:        model.RoleUser,
			IsVerified:  true,
		},
		{
			Name:        "Test User 4",
			Email:       "user4@example.com",
			PhoneNumber: "1234567894",
			Password:    string(hashedPassword),
			Role:        model.RoleUser,
			IsVerified:  true,
		},
	}

	// 5. Seed users
	fmt.Println("Seeding users...")
	for _, user := range users {
		var existingUser model.User
		if err := db.Where("email = ?", user.Email).First(&existingUser).Error; err == nil {
			fmt.Printf("User with email %s already exists, skipping...\n", user.Email)
			continue
		}

		if err := db.Create(&user).Error; err != nil {
			log.Printf("Failed to seed user %s: %v", user.Email, err)
		} else {
			fmt.Printf("Seeded user: %s\n", user.Email)
		}
	}

	fmt.Println("Seeding completed!")
}
