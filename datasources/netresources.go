package datasources

import (
	"github.com/9maf4you/firewall/databases"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type Netresources struct {
	gorm.Model `json:"-"`
	Name       string    `gorm:"unique;type:inet;not null" json:"name"`
	Netgroup   Netgroups `gorm:"foreignkey:NetgroupID" json:"-"`
	NetgroupID int       `gorm:"index;default:NULL" json:"-"`
	NamespaceID  int `gorm:"unique;default:1"`
	Namespace Namespace
}

func (n *Netresources) Create() (uint, error) {
	result := databases.PGDB.Create(&n)
	return n.ID, result.Error
}

func (n *Netresources) Delete() error {
	result := databases.PGDB.Delete(&n)
	return result.Error
}

// Read searches for a record by ID
func (n *Netresources) Read() (*Netresources, error) {
	result := databases.PGDB.Find(&n)
	if result.RowsAffected == 0 {
		return &Netresources{}, gorm.ErrRecordNotFound
	}
	return n, result.Error
}

func (n *Netresources) GetByName() (*Netresources, error) {
	result := databases.PGDB.Debug().Find(&n, "name = ?", n.Name)
	if result.RowsAffected == 0 {
		return &Netresources{}, gorm.ErrRecordNotFound
	}
	return n, result.Error
}

func NetresourcesList() ([]Netresources, error) {
	var netresources []Netresources
	result := databases.PGDB.Find(&netresources)
	return netresources, result.Error
}

func FindNetResourcesByNames(netresources []Netresources) ([]Netresources, error) {
	var result []Netresources
	err := databases.PGDB.Debug().Find(&result, "name IN ?", getNamesFromNetResources(netresources)).Error
	if err != nil {
		logrus.Error("FindNetResourcesByNames error: ", err.Error())
		return result, err
	}
	return result, nil
}

func init() {
	err := databases.PGDB.AutoMigrate(&Netresources{})
		if err != nil {
		logrus.Fatal("Netresources AutoMigrate error")
		panic(err)
	}
}
