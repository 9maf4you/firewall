package api

import (
	"github.com/9maf4you/firewall/datasources"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

func CreateNetResource(c *fiber.Ctx) error {
	c.Accepts("application/json")

	netresource := datasources.Netresources{}
	err := c.BodyParser(&netresource)

	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	}

	logrus.Info(netresource)
	id, err := netresource.Create()
	if err != nil {
		logrus.Error(err)
		c.JSON(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	} else {
		logrus.Info(id)
		return c.SendStatus(fiber.StatusOK)
	}
}

func DeleteNetResource(c *fiber.Ctx) error {
	c.Accepts("application/json")
	rid, err := c.ParamsInt("id")
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	}

	netresource := datasources.Netresources{}
	netresource.ID = uint(rid)

	err = netresource.Delete()
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	} else {
		return c.SendStatus(fiber.StatusOK)
	}
}

func ListNetResources(c *fiber.Ctx) error {
	logrus.Info("Q NAME", c.Query("name"))
	if c.Query("name") != "" {
		return c.Next()
	}

	logrus.Info("ListNetResources")
	netresources, err := datasources.NetresourcesList()
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	}
	return c.JSON(netresources)
}

func GetNetResourceByName(c *fiber.Ctx) error {
	logrus.Info("GetNetResourceByName")
	name := c.Query("name")
	logrus.Info(name)
	netresource := &datasources.Netresources{}
	netresource.Name = name

	netresource, err := netresource.Read()
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	}
	return c.JSON(netresource)
}
