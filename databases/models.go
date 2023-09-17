package databases

import (
	"fmt"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var (
	DB *gorm.DB
)

type Table struct {
	ID     int
	Input  int
	Output int
}

type Source struct {
	gorm.Model
	RuleID     uint
	DataSource int
	Type       int //ip, network, vlan, group, tags, etc
	Value      string
}

type Destination struct {
	gorm.Model
	RuleID     uint
	DataSource int
	Type       int //ip, network, vlan, group, tags, etc
	Value      string
}

type Rule struct {
	gorm.Model
	ID          uint `gorm:"primary_key"`
	Target      string
	Source      []Source      `gorm:"ForeignKey:RuleID"`
	Destination []Destination `gorm:"ForeignKey:RuleID"`
	Prot        string
	Opt         int
}

func CreateRule() {
	srcs := []Source{}
	srcs = append(srcs, Source{DataSource: 1, Type: 1, Value: "groupname"})
	srcs = append(srcs, Source{DataSource: 1, Type: 1, Value: "groupname2"})

	dsts := []Destination{}
	dsts = append(dsts, Destination{DataSource: 1, Type: 1, Value: "destgrp-1"})

	res := DB.Create(&Rule{Source: srcs, Destination: dsts, Target: "DROP", Prot: "tcp"})
	fmt.Println(res.Error)

}

func GetRulesById(id int) (Rule, error) {
	var rule Rule
	err := DB.First(&rule, id).Error
	return rule, err
}

func GetRulesByDest() {
	//d := Destination{}
	//DB.Where("Value = ?", "destgrp-1").Find(&d)
	//fmt.Println(d)
	rules := []Rule{}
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
	db.AutoMigrate(&Source{})
	db.AutoMigrate(&Destination{})
	db.AutoMigrate(&Rule{})

	DB = db

}
