package server

import (
	"github.com/9maf4you/firewall/databases"
	fw "github.com/9maf4you/firewall/firewall"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

func UpdateAgents() {
	logrus.Warn("Send siganl to agents to update thier rules")
}
func UpdateCache() {
	logrus.Warn("Go to update redis")
}

func AddRule(c *fiber.Ctx) error {
	defer UpdateAgents()
	defer UpdateCache()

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

func GetTheWholeTable(c *fiber.Ctx) error {
	param := struct {
		Name string `params:"addr"`
	}{}
	c.ParamsParser(&param)
	rules, err := Server(param.Name)
	if err != nil {
		return c.SendStatus(500)
	}
	return c.JSON(rules)
}

func Serve() {
	app := fiber.New()

	//User's iface
	app.Get("/api/v1/rule/:id", GetRuleByID)
	app.Post("/api/v1/rule", AddRule)
	app.Delete("/api/v1/rule/:id", DeleteRuleByID)

	//Agent's iface
	app.Get("/api/v1/table/:addr", GetTheWholeTable)

	//Temporary
	//app.Get("/api/v1/temp/:dst", GetRulesByDest) // it shouldn't be here

	app.Listen(":8080")
}
