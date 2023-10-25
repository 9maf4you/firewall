package api

import (
	"github.com/9maf4you/firewall/datasources"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

func NewResource(c *fiber.Ctx) error {
	c.Accepts("application/json")
	resource := datasources.YafResource{}
	err := c.BodyParser(&resource)
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(422)
	}

	err_res := resource.Create()
	if err_res != nil {
		logrus.Error(err_res)
		return c.SendStatus(fiber.StatusBadRequest)
	} else {
		logrus.Infof("New resource %s has been create", resource.Name)
		return c.SendStatus(fiber.StatusOK)
	}
}

func AddResource2YafGroup(c *fiber.Ctx) error {
	logrus.Info("AddResource2YafGroup")
	group := c.Params("yaf_grp")

	resource := datasources.YafResource{}
	c.BodyParser(&resource)
	logrus.Info(resource.Name, " GROUP ", group)
	if resource.Name == "" || group == "" {
		return c.SendStatus(fiber.StatusBadRequest)
	}

	grp := datasources.YafGroup{Name: group}
	err_res := grp.AddResource2Group(resource)
	if err_res != nil {
		logrus.Error(err_res)
		return c.SendStatus(fiber.StatusBadRequest)
	} else {
		logrus.Infof("New resource %s has been added to %s", resource.Name, group)
		return c.SendStatus(fiber.StatusOK)
	}
}
