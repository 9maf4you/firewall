package api

import (
	authz "github.com/9maf4you/firewall/access"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

// TODO add validation
func AddPolicy(c *fiber.Ctx) error {
	c.Accepts("application/json")
	policy := authz.Policy{}
	err := c.BodyParser(&policy)
	if err != nil {
		logrus.Error(policy, err)
		return c.SendStatus(422)
	} else {
		logrus.Info(policy)
	}

	err = authz.AddPolicy(policy.Subject, policy.Object, policy.Action)
	if err != nil {
		logrus.Error(err)

		return c.SendStatus(422)
	} else {
		logrus.Info("Policy has been addded")
	}

	return c.SendStatus(200)
}

// TODO add validation
func AddResource2group(c *fiber.Ctx) error {
	c.Accepts("application/json")
	rg := authz.ResourceGroup{}
	err := c.BodyParser(&rg)
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(422)
	} else {
		logrus.Info(rg)
	}

	err = authz.AddResource2group(rg.Resource, rg.Group)
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(422)
	} else {
		logrus.Infof("Resouce %s has been added to %s", rg.Resource, rg.Group)
	}

	return c.SendStatus(200)
}

// TODO add validation
func AddUser2Role(c *fiber.Ctx) error {
	c.Accepts("application/json")
	r := authz.Role{}
	err := c.BodyParser(&r)
	if err != nil {
		logrus.Error(r, err)
		return c.SendStatus(422)
	} else {
		logrus.Info(r)
	}

	err = authz.AddUser2Role(r.User, r.Role)
	if err != nil {
		logrus.Error(err)
		return c.SendStatus(422)
	} else {
		logrus.Infof("User %s has been added to %s", r.User, r.Role)
	}

	return c.SendStatus(200)
}
