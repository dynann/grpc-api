package main

import (
	"fmt"
	"net/http"

	"math/rand"
	"time"

	"github.com/gofiber/fiber/v2"
)

type User struct {
	Name string `json:"name"`
	Id   int    `json:"id"`
	// Add other fields as needed
}

var users = []User{}

func GetUser(c *fiber.Ctx) error {
	var user User
	if err := c.BodyParser(&user); err != nil {
		return err
	}
	return c.JSON(fiber.Map{"status": http.StatusOK, "list": users})
}

func CreateUser(c *fiber.Ctx) error {
	var user User

	if err := c.BodyParser(&user); err != nil {
		return err
	}
	var seededRand *rand.Rand = rand.New(rand.NewSource(time.Now().UnixNano()))
	user.Id = seededRand.Intn(1000)
	users = append(users, user)
	return c.JSON(fiber.Map{
		"status": "success",
		"data":   user,
	})
}

func GetUserById(c *fiber.Ctx) error {
	id := c.Params("id")
	fmt.Print(id)
	var result User
	for _, user := range users {
		if fmt.Sprint(user.Id) == fmt.Sprint(id) {
			fmt.Print(user)
			result = User{
				Name: user.Name,
				Id:   user.Id,
			}
			break
		}
	}
	return c.JSON(fiber.Map{"status": http.StatusOK, "data": result})
}

func DeleteUser( c *fiber.Ctx) error {
	id := c.Params("id")
	var deletedUser User
	for index, user := range users {
		if fmt.Sprint(user.Id) == fmt.Sprint(id) {
			deletedUser = user	
			users = append(users[:index], users[index+1:]...)
			break
		}
	}
	return c.JSON(fiber.Map{"status": http.StatusOK, "data": deletedUser})
}
