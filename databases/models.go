package databases

import (
	fw "github.com/9maf4you/firewall/firewall"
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

func GetRulesById(id uint) (fw.Rule, error) {
	logrus.Infof("ID %d", id)
	var rule fw.Rule
	err := DB.Debug().Preload("Source").Preload("Destination").
		Table("rules").
		Select("rules.id", "rules.target", "rules.prot", "sources.value", "destinations.value").
		Joins("JOIN      sources ON      sources.rule_id == rules.id").
		Joins("JOIN destinations ON destinations.rule_id == rules.id").
		Where("rules.id = ?", id).
		Find(&rule).Error
	if err != nil {
		logrus.Error(err)
	} else {
		logrus.Info(rule)
	}

	return rule, err
}

func DeleteRuleById(id uint) error {
	err := DB.Debug().Where("id = ?", id).Delete(&fw.Rule{}).Error
	if err != nil {
		logrus.Error(err)
	} else {
		logrus.Infof("Rule with %s has been deleted", err)
	}
	return err
}

func GetRulesByDest(name string) ([]fw.Rule, error) {
	rules := []fw.Rule{}

	err := DB.Debug().Preload("Source").Preload("Destination").
		Table("rules").Select("rules.id", "rules.target", "rules.prot", "sources.value", "destinations.value").
		Joins("left JOIN  sources ON sources.rule_id == rules.id").
		Joins("JOIN destinations ON destinations.rule_id == rules.id").
		Where("destinations.value = ?", name).
		Find(&rules).Error
	if err != nil {
		logrus.Error(err)
		return rules, err
	}
	for _, rule := range rules {
		logrus.Info(rule.ID, rule.Target,
			rule.Source[0].Value,
			rule.Source[1].Value,
			rule.Destination[0].Value, rule.Prot)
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
