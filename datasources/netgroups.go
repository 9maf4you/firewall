package datasources

import (
	"github.com/9maf4you/firewall/databases"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type Netgroups struct {
	gorm.Model `json:"-"`
	Name     string  `gorm:"unique;not null" json:"name"`
	NamespaceID  int `gorm:"unique;default:1"`
	Namespace Namespace
}

func (n *Netgroups) Create() (uint, error) {
	result := databases.PGDB.Create(&n)
	return n.ID, result.Error
}

func (n *Netgroups) Delete() error {
	result := databases.PGDB.Delete(&n)
	return result.Error
}

func (n *Netgroups) GetByName() (*Netgroups, error) {
	result := databases.PGDB.Debug().Find(&n, "name = ?", n.Name)
	if result.RowsAffected == 0 {
		return &Netgroups{}, gorm.ErrRecordNotFound
	}
	return n, result.Error
}

func (n *Netgroups) Read() (*Netgroups, error) {
	result := databases.PGDB.Debug().Find(&n)
	if result.RowsAffected == 0 {
		return &Netgroups{}, gorm.ErrRecordNotFound
	}
	return n, result.Error
}

func NetgroupsList() ([]Netgroups, error) {
	var netgroups []Netgroups
	result := databases.PGDB.Find(&netgroups)
	return netgroups, result.Error
}

func FindNetGroupsByNames(netgroups []Netgroups) ([]Netgroups, error) {
	var ng []Netgroups
	err := databases.PGDB.Find(&ng, "name IN ?", getNamesFromNetgroups(netgroups))
	if err.Error != nil {
		logrus.Error("Method FindNetGroupsByNames error: ", err.Error)
		return ng, err.Error
	}
	return ng, nil
}

func init() {
	err := databases.PGDB.AutoMigrate(&Netgroups{})
	if err != nil {
		logrus.Fatal("Netgroups AutoMigrate error")
		panic(err)
	}
}
