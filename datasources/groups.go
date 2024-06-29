package datasources

import (
	"github.com/9maf4you/firewall/databases"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type Groups struct {
	gorm.Model
	Name     string  `gorm:"unique;not null" json:"name"`
	NamespaceID  int `gorm:"unique;default:1"`
	Namespace Namespace
	//Grp2src []Rules `gorm:"many2many:grp2src;"`
	//Grp2dst []Rules `gorm:"many2many:grp2dst;"`
}

func (g *Groups) Create() (uint, error) {
	result := databases.PGDB.Create(&g)
	return g.ID, result.Error
}

func (g *Groups) Delete() error {
	result := databases.PGDB.Delete(&g)
	return result.Error
}

func (g *Groups) GetByName() (*Groups, error) {
	result := databases.PGDB.Debug().Find(&g, "name = ?", g.Name)
	if result.RowsAffected == 0 {
		return &Groups{}, gorm.ErrRecordNotFound
	}
	return g, result.Error
}

func (g *Groups) Read() (*Groups, error) {
	result := databases.PGDB.Debug().Find(&g)
	if result.RowsAffected == 0 {
		return &Groups{}, gorm.ErrRecordNotFound
	}
	return g, result.Error
}

func GroupsList() ([]Groups, error) {
	var groups []Groups
	result := databases.PGDB.Find(&groups)
	return groups, result.Error
}

func FindGroupsByNames(groups []Groups) ([]Groups, error) {
	var g []Groups
	result := databases.PGDB.Debug().Find(&g, "name IN ?", getNamesFromGroups(groups))
	return groups, result.Error
}

func init() {
	err := databases.PGDB.AutoMigrate(&Groups{})
	if err != nil {
		logrus.Fatal("Groups AutoMigrate error")
		panic(err)
	}
}
