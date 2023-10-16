package api

import (
	"github.com/9maf4you/firewall/datasources"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

func NewGroup(c *fiber.Ctx) error {
	group := c.Params("yaf_grp")
	grp := datasources.YafGroup{Name: group}
	err := c.BodyParser(&grp)
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(400)
	}

	err_res := grp.Create()
	if err_res != nil {
		logrus.Error(err_res)
		return c.SendStatus(fiber.StatusBadRequest)
	} else {
		logrus.Infof("New resource %s has been create", grp.Name)
		return c.SendStatus(fiber.StatusOK)
	}
	return c.SendStatus(200)
}
