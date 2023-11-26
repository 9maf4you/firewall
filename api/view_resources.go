package api

import (
	"github.com/9maf4you/firewall/datasources"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

func CreateResource(c *fiber.Ctx) error {
	c.Accepts("application/json")

	resource := datasources.Resources{}
	err := c.BodyParser(&resource)

	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	}

	logrus.Info(resource)
	id, err := resource.Create()
	if err != nil {
		logrus.Error(err)
		c.JSON(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	} else {
		logrus.Info(id)
		return c.SendStatus(fiber.StatusOK)
	}
}

func DeleteResource(c *fiber.Ctx) error {
	c.Accepts("application/json")
	rid, err := c.ParamsInt("id")
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	}

	resource := datasources.Resources{}
	resource.ID = uint(rid)

	err = resource.Delete()
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	} else {
		return c.SendStatus(fiber.StatusOK)
	}
}

func ListResources(c *fiber.Ctx) error {
	logrus.Info("Q NAME", c.Query("name"))
	if c.Query("name") != "" {
		return c.Next()
	}

	logrus.Info("ListResources")
	resources, err := datasources.ResourcesList()
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusInternalServerError)
	}

	return c.JSON(resources)
}

func GetResourceByName(c *fiber.Ctx) error {
	logrus.Info("GetResourceByName")
	name := c.Query("name")
	logrus.Info("name", name)
	resource := &datasources.Resources{}
	resource.Name = name
	resource, err := resource.GetByName()
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusInternalServerError)
	}

	return c.JSON(resource)
}
