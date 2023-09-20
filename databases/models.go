package databases

import (
	"fmt"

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
	err := DB.Debug().First(&rule, id).Error
	logrus.Info(rule)
	return rule, err
}

func DeleteRuleById(id uint) error {
	return DB.Debug().Where("id = ?", id).Delete(&fw.Rule{}).Error
}

func GetRulesByDest() {
	//d := Destination{}
	//DB.Where("Value = ?", "destgrp-1").Find(&d)
	//fmt.Println(d)
	rules := []fw.Rule{}
	//db.Table("employee").Select("department.id, employee.department_id, employeeContact.employee_id").
	//Joins("JOIN department on department.id = employee.department_id").
	//Joins("JOIN employeeContact on employeeContact.id = employee.id").Find(&results).Error

	err := DB.Debug().Preload("Source").Preload("Destination").Table("rules").Select("rules.id", "rules.target", "rules.prot", "sources.value", "destinations.value").
		Joins("left JOIN  sources ON sources.rule_id == rules.id").
		Joins("JOIN destinations ON destinations.rule_id == rules.id").Where("destinations.value = ?", "destgrp-1").Find(&rules)
	fmt.Println(err)
	//fmt.Println(rules, len(rules))
	for _, rule := range rules {
		fmt.Println(rule.ID, rule.Target, rule.Source[0].Value, rule.Source[1].Value, rule.Destination[0].Value, rule.Prot)
	}

	//select rules.id, sources.value, destinations.value, rules.target from rules
	//JOIN sources ON sources.rule_id == rules.id
	//JOIN destinations ON destinations.rule_id == rules.id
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
