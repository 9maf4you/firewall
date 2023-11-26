package datasources

import (
	"github.com/9maf4you/firewall/databases"
	"github.com/9maf4you/firewall/firewall"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type Resources struct {
	gorm.Model
	Name     string           `gorm:"unique"`
	Group    Groups           `gorm:"foreignkey:GroupID"`
	GroupID  int              `gorm:"index; default:NULL"`
	Tags     []Tags           `gorm:"many2many:res2tags;"`
	RulesSrc []firewall.Rules `gorm:"many2many:res2src;"`
	RulesDst []firewall.Rules `gorm:"many2many:res2dst;"`
}

func (r Resources) Create() (uint, error) {
	result := databases.PGDB.Create(&r)
	return r.ID, result.Error
}

func (r Resources) Delete() error {
	result := databases.PGDB.Delete(&r)
	return result.Error
}

func (r *Resources) Read() (*Resources, error) {
	result := databases.PGDB.Debug().Find(&r, "name = ?", r.Name)
	if result.RowsAffected == 0 {
		logrus.Warn("Resources not found")
		return &Resources{}, gorm.ErrRecordNotFound
	}
	return r, result.Error
}

func ResourcesList() ([]Resources, error) {
	var resources []Resources
	result := databases.PGDB.Find(&resources)
	return resources, result.Error
}

func init() {
	databases.PGDB.AutoMigrate(&Resources{})
}
