package datasources

import (
	"github.com/9maf4you/firewall/databases"
	"github.com/9maf4you/firewall/firewall"
	"gorm.io/gorm"
)

type Groups struct {
	gorm.Model
	Name     string           `gorm:"unique;not null" json:"name"`
	RulesSrc []firewall.Rules `gorm:"many2many:grp2src;"`
	RulesDst []firewall.Rules `gorm:"many2many:grp2dst;"`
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

func init() {
	databases.PGDB.AutoMigrate(&Groups{})
}
