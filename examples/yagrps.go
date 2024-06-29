package examples

import (
	ds "github.com/9maf4you/firewall/datasources"
	"github.com/sirupsen/logrus"
)

func ListResource(entity ds.YafManager) ([]string, error) {
	return entity.Contains()
}
func YgrpCreate() {
	yrs := []ds.YafResource{}
	yrs = append(yrs, ds.YafResource{Name: "dst5"})
	yrs = append(yrs, ds.YafResource{Name: "dst4"})
	ygr := ds.YafGroup{Name: "grp7", Entities: yrs}
	logrus.Error(ygr.Create())
}
