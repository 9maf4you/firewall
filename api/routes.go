package api

import (
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"github.com/gofiber/contrib/casbin"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

func InitApp() *fiber.App {
	app := fiber.New()
	adapter, err := gormadapter.NewAdapter("sqlite3", "test.db")
	if err != nil {
		logrus.Error("problem with adapter")
	}
	authz := casbin.New(casbin.Config{
		ModelFilePath: "./access/model.conf",
		PolicyAdapter: adapter,
		Lookup: func(c *fiber.Ctx) string {
			// fetch authenticated user subject
			return string(c.Request().Header.UserAgent())

		},
	})
	//app.Use(middleware.LoggerHello)
	// User's iface //
	// Allowed middleware an user has perm READ for destintation which has the ID
	app.Get("/api/v1/rule/:id", GetRuleByID)

	// Allowed if an user has perm CREATE for the Destintaion
	app.Post("/api/v1/rule", AddRule)

	// Allowed if an user has perm DELETE for destintation which has the ID
	app.Delete("/api/v1/rule/:id", DeleteRuleByID)

	//Agent's iface
	app.Get("/api/v1/table/:addr", GetTheWholeTable)

	//Temporary
	//app.Get("/api/v1/temp/:dst", GetRulesByDest) // it shouldn't be here

	//Access managment
	app.Post("/api/v1/permission/policy/", AddPolicy)
	app.Post("/api/v1/permission/resource2group/", AddResource2group)
	app.Post("/api/v1/permission/user2role/", AddUser2Role)

	//Test handler
	app.Get("/perm/",
		authz.RequiresPermissions(RetString(),
			casbin.WithValidationRule(
				casbin.AtLeastOneRule)),
		TestPerm)

	app.Get("/role/",
		authz.RequiresRoles([]string{"cloud-ugrp"}),
		TestRole)
	return app
}
