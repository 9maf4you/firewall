package datasources

import (
	"errors"
	"github.com/9maf4you/firewall/databases"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type Tags struct {
	gorm.Model `json:"-"`
	Name     string  `gorm:"unique;not null" json:"name"`
	NamespaceID  int `gorm:"unique;default:1"`
	Namespace Namespace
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

func FindTagsByNames(tags []Tags) ([]Tags, error) {
	var result []Tags
	err := databases.PGDB.Debug().Find(&result, "name IN ?", getNamesFromTags(tags)).Error
	if err != nil {
		logrus.Error("FindTagsByNames error: ", err.Error())
		return result, err
	}
	return result, nil
}

func init() {
	err := databases.PGDB.AutoMigrate(&Tags{})
		if err != nil {
		logrus.Fatal("Tags AutoMigrate error")
		panic(err)
	}
}
