package api

import (
	"github.com/9maf4you/firewall/datasources"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

func NewGroup(c *fiber.Ctx) error {
	c.Accepts("application/json")
	grp := datasources.YafGroup{}
	err := c.BodyParser(&grp)
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(400)
	}

	grp.Create()

	return c.SendStatus(200)
}
