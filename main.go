package main

import (
	"github.com/9maf4you/firewall/api"
	ds "github.com/9maf4you/firewall/datasources"
	"github.com/9maf4you/firewall/settings"
)

func ListResource(entity ds.DataSourceser) ([]string, error) {
	return nil, nil
}

func main() {
	app := api.InitApp()
	app.Listen(":8080")
}

func init() {
	settings.GetJWTSecret()
}
