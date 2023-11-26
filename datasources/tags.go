package datasources

import (
	"errors"
	"github.com/9maf4you/firewall/databases"
	"github.com/9maf4you/firewall/firewall"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type Tags struct {
	gorm.Model
	Name     string           `gorm:"unique;not null" json:"name"`
	RulesSrc []firewall.Rules `gorm:"many2many:tags2src;"`
	RulesDst []firewall.Rules `gorm:"many2many:tags2dst;"`
}

func (t Tags) Create() (uint, error) {
	result := databases.PGDB.Create(&t)
	return t.ID, result.Error
}

func (t Tags) Delete() error {
	logrus.Info(t)
	result := databases.PGDB.Delete(&t)
	return result.Error
}

func (t Tags) Read() (Tags, error) {
	result := databases.PGDB.Find(&t, "name = ?", t.Name)
	if result.RowsAffected == 0 {
		return Tags{}, errors.New("not found")
	}
	return t, result.Error
}

func TagsList() ([]Tags, error) {
	var tags []Tags
	result := databases.PGDB.Omit("DeletedAt").Find(&tags)
	return tags, result.Error
}

func init() {
	databases.PGDB.AutoMigrate(&Tags{})
}
