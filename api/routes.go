package api

import (
	"github.com/9maf4you/firewall/middleware"
	"github.com/gofiber/fiber/v2"
)

func InitApp() *fiber.App {
	app := fiber.New()

	//app.Use(middleware.LoggerHello)
	// User's iface //
	// Allowed middleware an user has perm READ for destintation which has the ID

	appAuthzByID := app.Group("/api/v1/rule/:id", middleware.AppAuthzByID)
	appAuthzByID.Get("/api/v1/rule/:id", GetRuleByID)

	// Allowed if an user has perm CREATE for the Destintaion
	appAuthzByDstName := app.Group("/api/v1/rule", middleware.AppAuthzByDstName)
	appAuthzByDstName.Post("/api/v1/rule", AddRule)

	// Allowed if an user has perm DELETE for destintation which has the ID
	appAuthzByID.Delete("/api/v1/rule/:id", DeleteRuleByID)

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
