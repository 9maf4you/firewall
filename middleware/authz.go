package middleware

import (
	permission "github.com/9maf4you/firewall/access"
	"github.com/9maf4you/firewall/databases"
	fw "github.com/9maf4you/firewall/firewall"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/sirupsen/logrus"
)

func AppAuthzByID(c *fiber.Ctx) error {
	logrus.Info("STARTS AppAuthzByID")
	defer logrus.Info("STOPS AppAuthzByID")

	action := ""
	switch string(c.Context().Request.Header.Method()) {
	case "GET":
		action = "read"
	case "POST":
		action = "create"
	case "DELETE":
		action = "delete"
	default:
		return c.SendStatus(fiber.StatusMethodNotAllowed)
	}

	id, err := c.ParamsInt("id")
	if err != nil {
		return c.SendStatus(fiber.StatusBadRequest)
	}

	dst, err := databases.GetDestByID(uint(id))
	if err != nil {
		return c.SendStatus(fiber.StatusNotFound)
	}

	if permission.ReadPolicy(getUser(c), dst, action) {
		return c.Next()
	} else {
		return c.SendStatus(fiber.StatusForbidden)
	}
}

// Check if deleting a RULE is possible by DST
// TODO this work just for INPUT, to
func AppAuthzByDstName(c *fiber.Ctx) error {
	action := ""
	switch string(c.Context().Request.Header.Method()) {
	case "GET":
		action = "read"
	case "POST":
		action = "create"
	case "DELETE":
		action = "delete"
	default:
		return c.SendStatus(fiber.StatusMethodNotAllowed)
	}

	r := fw.Rule{}
	c.BodyParser(&r)
	logrus.Error(r)
	if permission.ReadPolicy(getUser(c), r.Destination[0].Value, action) {
		return c.Next()
	} else {
		return c.SendStatus(fiber.StatusForbidden)
	}
}

func getUser(c *fiber.Ctx) string {
	user := c.Locals("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)
	username := claims["name"].(string)
	logrus.Infof("Current user is: %s", username)
	return username
}
