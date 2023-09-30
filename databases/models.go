package databases

import (
	fw "github.com/9maf4you/firewall/firewall"
	"github.com/go-openapi/errors"
	"github.com/sirupsen/logrus"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var (
	DB *gorm.DB
)

func CreateRule(rule fw.Rule) {
	res := DB.Debug().Create(&rule)
	if res.Error != nil {
		logrus.Errorf("Adding to DB %s", res.Error)
	} else {
		logrus.Info("Rules added")
	}
}

func GetDestByID(id uint) (string, error) {
	d := fw.Destination{}
	res := DB.Debug().Table("destinations").Where("rule_id = ?", id).First(&d)
	if res.RowsAffected == 0 {
		logrus.Error(errors.New(1, "No such id"))
	}
	return d.Value, nil
}

func GetRulesById(id uint) (fw.Rule, error) {
	logrus.Infof("ID %d", id)
	var rule fw.Rule
	tx := DB.Debug().Preload("Source").
		Preload("Destination").
		Table("rules").
		Select("rules.id", "rules.target", "rules.prot", "sources.value", "destinations.value").
		Joins("JOIN      sources ON      sources.rule_id == rules.id").
		Joins("JOIN destinations ON destinations.rule_id == rules.id").
		Where("rules.id = ?", id).
		Find(&rule)
	if tx.RowsAffected == 0 {
		return rule, errors.New(1, "not found")
	}
	if tx.Error != nil {
		logrus.Error(tx.Error)
	} else {
		logrus.Info(rule)
	}

	return rule, tx.Error
}

func DeleteRuleById(id uint) error {
	var rule fw.Rule
	err := DB.Debug().Where("id = ?", id).Delete(&rule).Error
	if err != nil {
		logrus.Error(err)
	} else {
		logrus.Info(rule)
		logrus.Infof("Rule with %d has been deleted", id)
	}
	return err
}

func GetRulesByDest(name string) ([]fw.Rule, error) {
	rules := []fw.Rule{}

	result := DB.Debug().Preload("Source").Preload("Destination").
		Table("rules").Select("rules.id", "rules.target", "rules.prot", "sources.value", "destinations.value").
		Joins("left JOIN  sources ON sources.rule_id == rules.id").
		Joins("JOIN destinations ON destinations.rule_id == rules.id").
		Where("destinations.value = ?", name).
		Find(&rules)

	if result.RowsAffected == 0 {
		return nil, errors.New(1, "No such a destination")
	}

	rows, err := result.Rows()
	logrus.Error("GetRulesByDest", err)

	for rows.Next() {
		r := fw.Rule{}
		if rows.Scan(r) == nil {
			rules = append(rules, r)
			logrus.Warn(rules)
		}
		logrus.Warn(rules)

	}

	if err != nil {
		logrus.Error(err)
		return rules, err
	}

	return rules, nil
}

func init() {
	db, err := gorm.Open(sqlite.Open("test.db"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}
	db.AutoMigrate(&fw.Source{})
	db.AutoMigrate(&fw.Destination{})
	db.AutoMigrate(&fw.Rule{})
	db.AutoMigrate(&fw.Matcher{})

	DB = db

}
