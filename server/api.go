package server

import (
	"github.com/9maf4you/firewall/databases"
	fw "github.com/9maf4you/firewall/firewall"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

func AddRule(c *fiber.Ctx) error {
	c.Accepts("application/json")

	rule := fw.Rule{}
	err := c.BodyParser(&rule)
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(422)
	} else {
		logrus.Info(rule)
		databases.CreateRule(rule)
	}

	return c.SendStatus(200)
}

func GetRuleByID(c *fiber.Ctx) error {
	param := struct {
		ID uint `params:"id"`
	}{}
	c.ParamsParser(&param)
	rule, err := databases.GetRulesById(param.ID)
	if err != nil {
		return c.SendStatus(404)
	}
	return c.JSON(rule)
}

func DeleteRuleByID(c *fiber.Ctx) error {
	param := struct {
		ID uint `params:"id"`
	}{}
	c.ParamsParser(&param)
	err := databases.DeleteRuleById(param.ID)
	if err != nil {
		return c.SendStatus(404)
	}
	return c.SendStatus(200)
}

func Api() {
	app := fiber.New()

	app.Post("/api/v1/rule", AddRule)
	app.Get("/api/v1/rule/:id", GetRuleByID)
	app.Delete("/api/v1/rule/:id", DeleteRuleByID)
	app.Listen(":8080")
}
