package datasources

import (
	"gorm.io/gorm"
)

type YafResource struct {
	gorm.Model
	Type       uint   //ip network vlan fqdn
	Name       string `gorm:"index:idx_name,unique"`
	YafGroupID uint
}

func (r YafResource) Contained(entity string) ([]string, error) {
	return nil, nil
}

func (r YafResource) Contains() ([]string, error) {
	return nil, nil
}

func (r YafResource) Create() error {
	return db.Create(&r).Debug().Error
}

// TODO если сабквари вернет пустоту yaf_group_id удалится
func (r YafResource) AddResource2Group(group YafGroup) error {
	db.Debug().Model(r).
		Where("name = ?", r.Name).
		Update("yaf_group_id",
			db.Table("yaf_groups").
				Select("id").
				Where("name = ?", group.Name))
	return nil
}

func init() {
	db.AutoMigrate(&YafResource{})
}
