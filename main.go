package main

import (
	"github.com/9maf4you/firewall/api"
	ds "github.com/9maf4you/firewall/datasources"
)

func ListResource(entity ds.YafManager) ([]string, error) {
	return entity.Contains()
}
func main() {
	app := api.InitApp()
	app.Listen(":8080")

}
