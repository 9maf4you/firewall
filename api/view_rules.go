package api

import (
	"github.com/9maf4you/firewall/datasources"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

func GetRuleByID(c *fiber.Ctx) error {
	logrus.Info("GetRuleByID")
	c.Accepts("application/json")

	rid, err := c.ParamsInt("id")

	if err != nil {
		logrus.Error(err)
		c.JSON(fiber.Map{"error": "this is not an ID"})
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	}

	rule := datasources.Rules{}
	rule.ID = uint(rid)
	result, err := rule.FindRules()
	if err != nil {
		logrus.Error(err)
		c.JSON(fiber.Map{"error": "Rule not found"})
		return c.SendStatus(fiber.StatusNotFound)
	} else {
		return c.JSON(result)
	}
}