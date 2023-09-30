package middleware

import (
	permission "github.com/9maf4you/firewall/access"
	"github.com/9maf4you/firewall/databases"
	fw "github.com/9maf4you/firewall/firewall"
	"github.com/gofiber/fiber/v2"
)

// TODO passing params into middleware doesn't work
func AppAuthzByID(c *fiber.Ctx) error {
	//return c.Next()
	ug := c.Context().UserAgent()
	dst, _ := databases.GetDestByID(1)
	if permission.ReadPolicy(string(ug), dst, "read") {
		return c.Next()
	} else {
		return c.SendStatus(fiber.StatusForbidden)
	}
}

// TODO this work just for INPUT, to
func AppAuthzByDstName(c *fiber.Ctx) error {
	//return c.Next()
	ug := c.Context().UserAgent()
	r := fw.Rule{}
	c.BodyParser(&r)
	if permission.ReadPolicy(string(ug), r.Destination[0].Value, "delete") {
		return c.Next()
	} else {
		return c.SendStatus(fiber.StatusForbidden)
	}
}
