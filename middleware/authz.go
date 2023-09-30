package middleware

import (
	permission "github.com/9maf4you/firewall/access"
	"github.com/9maf4you/firewall/databases"
	fw "github.com/9maf4you/firewall/firewall"
	"github.com/gofiber/fiber/v2"
)

// TODO passing params into middleware doesn't work
func AppAuthzByID(c *fiber.Ctx) error {
	ug := c.Context().UserAgent()
	dst, _ := databases.GetDestByID(1)
	permission.ReadPolicy(string(ug), dst, "read")
	return c.SendStatus(fiber.StatusTeapot)
	//return c.Next()
}

// TODO this work just for INPUT, to
func AppAuthzByDstName(c *fiber.Ctx) error {
	ug := c.Context().UserAgent()
	r := fw.Rule{}
	c.BodyParser(&r)
	permission.ReadPolicy(string(ug), r.Destination[0].Value, "delete")
	return c.SendStatus(fiber.StatusTeapot)
}
