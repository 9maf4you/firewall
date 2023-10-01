package middleware

import (
	permission "github.com/9maf4you/firewall/access"
	"github.com/9maf4you/firewall/databases"
	fw "github.com/9maf4you/firewall/firewall"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

func AppAuthzByID(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.SendStatus(fiber.StatusBadRequest)
	}
	ug := c.Context().UserAgent() // TODO fix auth by user agent
	dst, err := databases.GetDestByID(uint(id))
	if err != nil {
		return c.SendStatus(fiber.StatusNotFound)
	}
	if permission.ReadPolicy(string(ug), dst, "read") {
		return nil
	} else {
		return c.SendStatus(fiber.StatusForbidden)
	}
}

// Check if deleting a RULE is possible by DST
// TODO this work just for INPUT, to
func AppAuthzByDstName(c *fiber.Ctx) error {
	ug := c.Context().UserAgent() // TODO fix auth by user agent
	r := fw.Rule{}
	c.BodyParser(&r)
	logrus.Error(r)
	if permission.ReadPolicy(string(ug), r.Destination[0].Value, "delete") {
		return c.Next()
	} else {
		return c.SendStatus(fiber.StatusForbidden)
	}
}
