package api

import (
	"github.com/9maf4you/firewall/datasources"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

func TestPerm(c *fiber.Ctx) error {
	logrus.Info("User is allowed to do action")
	return c.SendStatus(200)
}

func TestRole(c *fiber.Ctx) error {
	logrus.Info("User is allowed to do action")
	return c.SendStatus(200)
}

func RetString() []string {
	return []string{"c-vm-2:read"}
}

func ListResource(c *fiber.Ctx) error {
	name := c.Params("name")
	gr := datasources.YafGroup{Name: name}
	grp, _ := gr.Contains()
	c.
	return nil

}
