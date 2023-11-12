package main

import (
	"github.com/9maf4you/firewall/databases"
	ds "github.com/9maf4you/firewall/datasources"
)

func ListResource(entity ds.YafManager) ([]string, error) {
	return entity.Contains()
}
func main() {
	//app := api.InitApp()
	//app.Listen(":8080")
	databases.MigrateDB()
	databases.FindRules()
}
