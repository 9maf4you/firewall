package datasources

import (
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type YafGroup struct {
	gorm.Model
	Name     string        `gorm:"index:idx_name,unique"`
	Entities []YafResource `gorm:"ForeignKey:YafGroupID"`
}

func (g *YafGroup) Contains() ([]YafResource, error) {
	logrus.Info("Contains runs")
	rs := []YafResource{}
	result := db.Debug().
		Select("yaf_resources.name").
		Joins("JOIN yaf_groups ON yaf_resources.yaf_group_id == yaf_groups.id").
		Where("yaf_groups.name = ?", g.Name).
		Find(&rs)
	return rs, result.Error
}

func (g *YafGroup) Add() ([]string, error) {
	db.Create(&g).Debug()
	return nil, nil
}

func init() {
	db.AutoMigrate(&YafGroup{})
	db.AutoMigrate(&YafResource{})
}
