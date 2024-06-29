package api

import (
	"github.com/9maf4you/firewall/middleware"
	"github.com/gofiber/fiber/v2"
)

func InitApp() *fiber.App {
	app := fiber.New()

	//Access managment
	app.Post("/api/v1/permission/policy/", AddPolicy)
	app.Post("/api/v1/permission/resource2group/", AddResource2group)
	app.Post("/api/v1/permission/user2role/", AddUser2Role)

	app.Post("/login", login)
	//app.Use(jwtware.New(jwtware.Config{
	//	SigningKey: jwtware.SigningKey{Key: []byte(settings.YafJwtSecret)},
	//}))

	// User's iface //

	app.Use("/api/v1/rule/:id", middleware.AppAuthzByID)

	// Allowed if a user has perm to READ for destintation which has the ID
	//app.Get("/api/v1/rule/:id", GetRuleByID)

	// Allowed if a user has perm to CREATE for the Destintaion
	//app.Post("/api/v1/rule", AddRule)

	// Allowed if a user has perm to DELETE for destintation which has the ID
	//app.Delete("/api/v1/rule/:id", DeleteRuleByID)

	//Agent's iface
	//app.Get("/api/v1/table/:addr", GetTheWholeTable)

	//Temporary
	//app.Get("/api/v1/temp/:dst", GetRulesByDest) // it shouldn't be here

	//Tags
	// TODO ADD requesting by ID
	app.Post("/api/v1/tags/", CreateTag)
	app.Delete("/api/v1/tags/:id", DeleteTag)
	app.Get("/api/v1/tags/", ListTags, GetTagByName)

	//Resources
	// TODO ADD requesting by ID
	app.Post("/api/v1/resources/", CreateResource)
	app.Delete("/api/v1/resources/:id", DeleteResource)
	app.Get("/api/v1/resources/", ListResources, GetResourceByName)

	//Groups
	// TODO ADD requesting by ID
	app.Post("/api/v1/groups/", CreateGroup)
	app.Delete("/api/v1/groups/:id", DeleteGroup)
	app.Get("/api/v1/groups/", ListGroups, GetGroupByName)
	app.Patch("/api/v1/groups/", AddResources2Group)

	//Netresources
	// TODO ADD requesting by ID
	app.Post("/api/v1/netresources/", CreateNetResource)
	app.Delete("/api/v1/netresources/:id", DeleteNetResource)
	app.Get("/api/v1/netresources/", ListNetResources, GetNetResourceByName)

	//Netgroups
	// TODO ADD requesting by ID
	app.Post("/api/v1/netgroups/", CreateNetgroup)
	app.Delete("/api/v1/netgroups/:id", DeleteNetgroup)
	app.Get("/api/v1/netgroups/", ListNetgroups, GetNetgroupByName)

	//Rules
	app.Get("/api/v1/rules/:id", GetRuleByID)
	app.Post("/api/v1/rules/", CreateRule)
	app.Delete("/api/v1/rules/:id", DeleteRule)

	//Namaspaces
	app.Post("/api/v1/namespaces/", CreateNamespace)

	return app
}
