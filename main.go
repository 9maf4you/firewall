package main

import (
	"github.com/9maf4you/firewall/api"
	ds "github.com/9maf4you/firewall/datasources"
	"github.com/9maf4you/firewall/settings"
)

func ListResource(entity ds.YafManager) ([]string, error) {
	return entity.Contains()
}
func main() {
	app := api.InitApp()
	var yafConfig settings.YafConfig
	yafConfig.GetBindPort()
	app.Listen(yafConfig.YafBindPort)

}
