package datasources

import (
	"gorm.io/gorm"
)

type YafResource struct {
	gorm.Model
	Type       uint   //ip network vlan fqdn
	Name       string `gorm:"index:idx_yaf_resource_name,unique"`
	YafGroupID uint
}

func (r YafResource) Contained() ([]string, error) {
	grps := []YafGroup{}
	result := db.Debug().
		Select("yaf_groups.name").
		Joins("JOIN yaf_resources ON yaf_resources.yaf_group_id == yaf_groups.id").
		Where("yaf_resources.name = ?", r.Name).
		Find(&grps)

	list := []string{}
	for _, grp := range grps {
		list = append(list, grp.Name)
	}
	return list, result.Error
}

func (r YafResource) Contains() ([]string, error) {
	return nil, nil
}

func (r YafResource) Create() error {
	return db.Create(&r).Debug().Error
}

func init() {
	db.AutoMigrate(&YafResource{})
}
