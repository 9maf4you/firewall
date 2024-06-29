package api

import (
	"github.com/9maf4you/firewall/datasources"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

func CreateNetgroup(c *fiber.Ctx) error {
	c.Accepts("application/json")

	netgroup := datasources.Netgroups{}
	err := c.BodyParser(&netgroup)

	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	}

	logrus.Info(netgroup)
	id, err := netgroup.Create()
	if err != nil {
		logrus.Error(err)
		c.JSON(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	} else {
		logrus.Info(id)
		return c.SendStatus(fiber.StatusOK)
	}
}
func DeleteNetgroup(c *fiber.Ctx) error {
	c.Accepts("application/json")
	rid, err := c.ParamsInt("id")
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	}

	netgroup := datasources.Netgroups{}
	netgroup.ID = uint(rid)

	err = netgroup.Delete()
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	} else {
		return c.SendStatus(fiber.StatusOK)
	}
}

func ListNetgroups(c *fiber.Ctx) error {
	logrus.Info("Q NAME: ", c.Query("name"))
	if c.Query("name") != "" {
		return c.Next()
	}

	logrus.Info("ListNetgroups")
	netgroups, err := datasources.NetgroupsList()
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	} else {
		return c.JSON(netgroups)
	}
}

func GetNetgroupByName(c *fiber.Ctx) error {
	logrus.Info("GetNetgroupByName")
	netgroup := datasources.Netgroups{}
	netgroup.Name = c.Query("name")

	result, err := netgroup.GetByName()
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	} else {
		return c.JSON(result)
	}
}
