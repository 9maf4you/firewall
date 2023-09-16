package databases

import (
	"fmt"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var (
	Connect *gorm.DB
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

	res := Connect.Create(&Rule{Source: srcs, Destination: dsts, Target: "DROP", Prot: "tcp"})
	fmt.Println(res.Error)

}

func GetRulesById(id int) {
	var rule Rule
	Connect.First(&rule, id)
	fmt.Println(rule)
}

func init() {
	db, err := gorm.Open(sqlite.Open("test.db"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}
	db.AutoMigrate(&Source{})
	db.AutoMigrate(&Destination{})
	db.AutoMigrate(&Rule{})

	Connect = db

}
