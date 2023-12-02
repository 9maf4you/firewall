package api

import (
	"github.com/9maf4you/firewall/datasources"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

func CreateGroup(c *fiber.Ctx) error {
	c.Accepts("application/json")

	group := datasources.Groups{}
	err := c.BodyParser(&group)

	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	}

	logrus.Info(group)
	id, err := group.Create()
	if err != nil {
		logrus.Error(err)
		c.JSON(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	} else {
		logrus.Info(id)
		return c.SendStatus(fiber.StatusOK)
	}
}

func DeleteGroup(c *fiber.Ctx) error {
	c.Accepts("application/json")
	rid, err := c.ParamsInt("id")
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	}

	group := datasources.Groups{}
	group.ID = uint(rid)

	err = group.Delete()
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	} else {
		return c.SendStatus(fiber.StatusOK)
	}
}

func ListGroups(c *fiber.Ctx) error {
	logrus.Info("Q NAME: ", c.Query("name"))
	if c.Query("name") != "" {
		return c.Next()
	}

	logrus.Info("ListGroups")
	groups, err := datasources.GroupsList()
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	}
	return c.JSON(groups)
}

func GetGroupByName(c *fiber.Ctx) error {
	logrus.Info("GetGroupByName")
	group := &datasources.Groups{}
	group.Name = c.Query("name")

	group, err := group.Read()
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	}
	return c.JSON(group)
}

type Res2Group struct {
	Group     string   `json:"group"`
	Resources []string `json:"resources"`
}

func AddResources2Group(c *fiber.Ctx) error {
	c.Accepts("application/json")
	var r2g Res2Group
	err := c.BodyParser(&r2g)
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	}

	logrus.Info(r2g)
	err = datasources.AddResources2Group(r2g.Group, r2g.Resources)
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	} else {
		return c.SendStatus(fiber.StatusOK)
	}
}
