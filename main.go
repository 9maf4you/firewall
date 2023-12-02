package main

import (
	"github.com/9maf4you/firewall/api"
	"github.com/9maf4you/firewall/settings"
)

func main() {
	app := api.InitApp()
	var yafConfig settings.YafConfig
	yafConfig.GetBindPort()
	app.Listen(yafConfig.YafBindPort)

}
