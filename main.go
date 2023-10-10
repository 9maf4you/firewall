package main

import (
	"github.com/9maf4you/firewall/api"
	"github.com/9maf4you/firewall/settings"
)

func main() {
	app := api.InitApp()
	app.Listen(":8080")

}

func init() {
	settings.GetJWTSecret()
}
