package datasources

import (
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

// TODO CONTRAIN RESTRINCT
type YafGroup struct {
	gorm.Model
	Name     string        `gorm:"index:idx_yaf_group_name,unique" json:"name"`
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
	return db.Create(&g).Debug().Error

}

// TODO если сабквари вернет пустоту yaf_group_id удалится
func (g YafGroup) AddResource2Group(r YafResource) error {
	db.Debug().Model(r).
		Where("name = ?", r.Name).
		Update("yaf_group_id",
			db.Table("yaf_groups").
				Select("id").
				Where("name = ?", g.Name))
	return nil
}

func init() {
	db.AutoMigrate(&YafGroup{})
}
