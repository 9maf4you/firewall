package api

import (
	"github.com/gofiber/fiber/v2"
)

func InitApp() *fiber.App {
	app := fiber.New()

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
	return app
}
