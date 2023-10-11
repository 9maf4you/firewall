package main

import (
	ds "github.com/9maf4you/firewall/datasources"
	"github.com/9maf4you/firewall/settings"
)

func ListResource(entity ds.DataSourceser) ([]string, error) {
	return nil, nil
}

func main() {
	//app := api.InitApp()
	//app.Listen(":8080")
	yafres := ds.YafResource{Value: "Somefqdn"}
	ListResource(yafres)

	nbres := ds.NetBoxResource{Value: "somefqdn"}
	ListResource(nbres)

}

func init() {
	settings.GetJWTSecret()
}
