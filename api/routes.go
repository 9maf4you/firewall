package api

import (
	"github.com/gofiber/fiber/v2"
)

func InitApp() *fiber.App {
	app := fiber.New()
	/*
		authz := casbin.New(casbin.Config{
			ModelFilePath: "./access/model.conf",
			PolicyAdapter: gormadapter.NewAdapter("sqlite3", "test.db"),
			Lookup: func(c *fiber.Ctx) string {
				// fetch authenticated user subject
				return string(c.Request().Header.UserAgent())

			},
		})
	*/

	//User's iface
	app.Get("/api/v1/rule/:id", GetRuleByID)
	app.Post("/api/v1/rule", AddRule)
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
	//app.Get("/test/", Handler)
	return app
}
