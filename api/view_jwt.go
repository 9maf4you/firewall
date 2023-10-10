package api

import (
	"time"

	auth "github.com/9maf4you/firewall/auth_backend"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func login(c *fiber.Ctx) error {
	user := c.FormValue("user")
	pass := c.FormValue("password")

	u := auth.User{Name: user, Password: []byte(pass)}
	err := u.CheckPassword()
	if err != nil {
		return c.SendStatus(fiber.StatusUnauthorized)
	}

	claims := jwt.MapClaims{
		"name":  user,
		"admin": true,
		"exp":   time.Now().Add(time.Hour * 72).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Generate encoded token and send it as response.
	t, err := token.SignedString([]byte("secret"))
	if err != nil {
		return c.SendStatus(fiber.StatusInternalServerError)
	}

	return c.JSON(fiber.Map{"token": t})
}
