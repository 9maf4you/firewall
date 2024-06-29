package datasources

import (
	"github.com/9maf4you/firewall/databases"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type Namespace struct {
	gorm.Model `json:"-"`
	Name     string  `gorm:"unique;not null" json:"name"`
}

func (ns *Namespace) Create() (uint, error) {
	result := databases.PGDB.Create(&ns)
	return ns.ID, result.Error
}

func (ns *Namespace) Delete() (error) {
	result := databases.PGDB.Delete(&ns)
	return result.Error
}

func init() {
	err := databases.PGDB.AutoMigrate(&Namespace{})
	if err != nil {
		logrus.Fatal("Namespace Automigrate failed")
	}
	
	ns := Namespace{Name: "default"}
	id, err := ns.Create()
	logrus.Info("default NS result: ID: %s err: %s", id, err)
}