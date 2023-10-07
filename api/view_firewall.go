package api

import (
	"github.com/9maf4you/firewall/databases"
	fw "github.com/9maf4you/firewall/firewall"
	"github.com/9maf4you/firewall/server"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

func UpdateAgents() {
	logrus.Debug("Send siganl to agents to update thier rules")
}
func UpdateCache() {
	logrus.Debug("Go to update redis")
}

func AddRule(c *fiber.Ctx) error {
	//defer UpdateAgents()
	//defer UpdateCache()

	c.Accepts("application/json")

	rule := fw.Rule{}
	err := c.BodyParser(&rule)
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	} else {
		//logrus.Info(rule)
		databases.CreateRule(rule)
	}

	return c.SendStatus(200)
}

func GetRuleByID(c *fiber.Ctx) error {

	id, err := c.ParamsInt("id")
	logrus.Infof("PID: %d", id)
	if err != nil {
		return c.SendStatus(fiber.StatusBadRequest)
	}

	rule, err := databases.GetRulesById(uint(id))
	if err != nil {
		return c.SendStatus(fiber.StatusNotFound)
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
	rules, err := server.Serve(param.Name)
	if err != nil {
		return c.SendStatus(404)
	}
	return c.JSON(rules)
}
