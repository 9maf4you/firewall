package datasources

import (
	"github.com/9maf4you/firewall/databases"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

var (
	db = databases.DB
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

type YafResource struct {
	gorm.Model
	Type       uint   //ip network vlan fqdn
	Name       string `gorm:"index:idx_name,unique"`
	YafGroupID uint
}

func (r YafResource) Contained(entity string) ([]string, error) {
	return nil, nil
}

func (r YafResource) Contains(entity string) ([]string, error) {
	return nil, nil
}

func (r YafResource) IsHoster(entity string) (bool, error) {
	return true, nil
}

func init() {
	db.AutoMigrate(&YafGroup{})
	db.AutoMigrate(&YafResource{})
}
