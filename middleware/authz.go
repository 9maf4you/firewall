package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

func LoggerHello(c *fiber.Ctx) error {
	//permission.ReadPolicy()
	param := struct {
		ID uint `params:"id"`
	}{}
	c.ParamsParser(&param)
	pid := c.Params("id")
	logrus.Error("PID: ", pid)
	logrus.Error(c.Context().URI(), c.Params("id"), " param.ID ", param.ID)
	//dst, err := databases.GetDestByID(param.ID)
	//logrus.Warn(dst, err)
	return c.SendStatus(418)
	//return c.Next()
}
