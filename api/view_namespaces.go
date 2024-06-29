package api

import (
	"github.com/9maf4you/firewall/datasources"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

func CreateNamespace(c *fiber.Ctx) error {
	c.Accepts("application/json")

	ns := datasources.Namespace{}
	err := c.BodyParser(&ns)

	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	}

	logrus.Info(ns)
	id, err := ns.Create()
	if err != nil {
		logrus.Error(err)
		c.JSON(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	} else {
		logrus.Info(id)
		return c.SendStatus(fiber.StatusOK)
	}
}
