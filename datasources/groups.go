package datasources

import (
	"errors"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

// TODO CONTRAIN RESTRINCT
type YafGroup struct {
	gorm.Model
	Name     string        `gorm:"index:idx_name,unique" json:"name"`
	Entities []YafResource `gorm:"ForeignKey:YafGroupID" json:"entities"`
}

func (g YafGroup) Contains() ([]string, error) {
	logrus.Info("Contains runs")
	rs := []YafResource{}
	result := db.Debug().
		Select("yaf_resources.name").
		Joins("JOIN yaf_groups ON yaf_resources.yaf_group_id == yaf_groups.id").
		Where("yaf_groups.name = ?", g.Name).
		Find(&rs)

	ents := []string{}
	for _, resource := range rs {
		ents = append(ents, resource.Name)
	}

	return ents, result.Error
}

func (g YafGroup) Create() error {
	//logrus.Info("YAGR", g)
	return db.Create(&g).Debug().Error

}

func (g YafGroup) AddResource2Group(res YafResource) error {
	return errors.New("error")
}

func init() {
	db.AutoMigrate(&YafGroup{})
}
