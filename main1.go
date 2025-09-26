package main

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type User struct {
	ID      uint
	Name    string
	Age     int
	Profile Profile
}

type Profile struct {
	ID       uint
	UserID   uint
	Bio      string
	PhotoURL string
}

var database *gorm.DB

func initDb() {
	dsn := fmt.Sprintf("host=localhost port=5432 user=postgres password=12345 dbname=AdvancedDB sslmode=disable")
	var err error
	database, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
	sqlDb, err := database.DB()
	if err != nil {
		log.Fatal(err)
	}
	sqlDb.SetMaxIdleConns(10)
	sqlDb.SetMaxOpenConns(100)
	sqlDb.SetConnMaxLifetime(time.Hour)

	fmt.Println("Database connection established")
}

func insertUserWithProfile(name string, age int, bio, photoURL string) {
	err := database.Transaction(func(tx *gorm.DB) error {
		user := User{
			Name: name,
			Age:  age,
			Profile: Profile{
				Bio:      bio,
				PhotoURL: photoURL,
			},
		}

		if err := tx.Create(&user).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("User created")
}

func queryUsersWithProfile() {
	var users []User
	err := database.Preload("Profile").Find(&users).Error
	if err != nil {
		log.Fatal(err)
	}

	for _, user := range users {
		fmt.Println(user.Name, user.Age, user.Profile.Bio, user.Profile.PhotoURL)
	}
}

func updateUser(userID uint, name string, age int) {
	err := database.Model(&User{}).
		Where("id = ?", userID).
		Updates(User{Name: name, Age: age}).Error
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("User updated")
}

func updateProfile(userID uint, newBio, newPhotoURL string) {
	err := database.Model(&Profile{}).
		Where("user_id = ?", userID).
		Updates(Profile{Bio: newBio, PhotoURL: newPhotoURL}).Error
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("User profile updated")
}

func deleteUser(userID uint) {
	err := database.Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&Profile{}, "user_id = ?", userID).Error; err != nil {
			return err
		}
		if err := tx.Delete(&User{}, "id = ?", userID).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("User deleted")
}

func main() {
	initDb()

	//insertUserWithProfile("Ayan", 19, "I love Vasya", "example.com")
	queryUsersWithProfile()

	//updateUser(1, "John", 30)
	//updateProfile(1, "I love programming", "test.example.com")

	deleteUser(1)
}
