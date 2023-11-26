package api

import (
	"github.com/9maf4you/firewall/datasources"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

func CreateTag(c *fiber.Ctx) error {
	c.Accepts("application/json")

	tag := datasources.Tags{}
	err := c.BodyParser(&tag)

	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	}

	logrus.Info(tag)
	id, err := tag.Create()
	if err != nil {
		logrus.Error(err)
		c.JSON(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	} else {
		logrus.Info(id)
		return c.SendStatus(fiber.StatusOK)
	}
}

func DeleteTag(c *fiber.Ctx) error {
	c.Accepts("application/json")
	tid, err := c.ParamsInt("id")
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	}

	tag := datasources.Tags{}
	tag.ID = uint(tid)

	err = tag.Delete()
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	} else {
		return c.SendStatus(fiber.StatusOK)
	}
}

func ListTags(c *fiber.Ctx) error {
	logrus.Info("Q NAME", c.Query("name"))
	if c.Query("name") != "" {
		return c.Next()
	}

	logrus.Info("ListTags")
	tags, err := datasources.TagsList()
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusInternalServerError)
	}

	return c.JSON(tags)

}

func GetTagByName(c *fiber.Ctx) error {
	logrus.Info("GetTagByName")
	tag := datasources.Tags{}
	tag.Name = c.Query("name")
	rtag, err := tag.GetByName()
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusInternalServerError)
	}
	return c.JSON(rtag)
}
