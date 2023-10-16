package main

import (
	ds "github.com/9maf4you/firewall/datasources"
	"github.com/sirupsen/logrus"
)

func ListResource(entity ds.YafManager) ([]string, error) {
	return entity.Contains()
}
func main() {
	//app := api.InitApp()
	//app.Listen(":8080")
	ds.YafGroup{Name: "grp7"}.Create()
	logrus.Error(ds.YafResource{Name: "grp9"}.AddResource2Group(ds.YafGroup{Name: "grp7"}))
}

func init() {
	//settings.GetJWTSecret()
}
