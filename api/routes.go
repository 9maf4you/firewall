package api

import (
	"github.com/9maf4you/firewall/middleware"
	"github.com/9maf4you/firewall/settings"
	jwtware "github.com/gofiber/contrib/jwt"
	"github.com/gofiber/fiber/v2"
)

func InitApp() *fiber.App {
	app := fiber.New()
	//Datasource Managment
	app.Post("/api/v1/datasource/:id/groups/", NewGroup)
	app.Post("/api/v1/datasource/:id/resources/", NewResource)
	app.Post("/api/v1/datasource/:id/groups/:yaf_res/:yaf_grp", AddResource2YafGroup)
	//app.Get("/api/v1/datasource/:id/")

	//Access managment
	app.Post("/api/v1/permission/policy/", AddPolicy)
	app.Post("/api/v1/permission/resource2group/", AddResource2group)
	app.Post("/api/v1/permission/user2role/", AddUser2Role)

	app.Post("/login", login)
	app.Use(jwtware.New(jwtware.Config{
		SigningKey: jwtware.SigningKey{Key: []byte(settings.YAF_JWT_SECRET)},
	}))

	// User's iface //

	app.Use("/api/v1/rule/:id", middleware.AppAuthzByID)

	// Allowed if an user has perm to READ for destintation which has the ID
	app.Get("/api/v1/rule/:id", GetRuleByID)

	// Allowed if an user has perm to CREATE for the Destintaion
	app.Post("/api/v1/rule", AddRule)

	// Allowed if an user has perm to DELETE for destintation which has the ID
	app.Delete("/api/v1/rule/:id", DeleteRuleByID)

	//Agent's iface
	app.Get("/api/v1/table/:addr", GetTheWholeTable)

	//Temporary
	//app.Get("/api/v1/temp/:dst", GetRulesByDest) // it shouldn't be here

	return app
}
