package databases

import "gorm.io/gorm"

type Rules struct {
	gorm.Model
	Name string `gorm:"unique"`
}

type Tags struct {
	gorm.Model
	Name     string  `gorm:"unique"`
	RulesSrc []Rules `gorm:"many2many:tags2src;"`
	RulesDst []Rules `gorm:"many2many:tags2dst;"`
}

type Groups struct {
	gorm.Model
	Name     string  `gorm:"unique"`
	RulesSrc []Rules `gorm:"many2many:grp2src;"`
	RulesDst []Rules `gorm:"many2many:grp2dst;"`
}

type Resources struct {
	gorm.Model
	Name     string  `gorm:"unique"`
	Group    Groups  `gorm:"foreignkey:GroupID"`
	GroupID  int     `gorm:"index"`
	Tags     []Tags  `gorm:"many2many:res2tags;"`
	RulesSrc []Rules `gorm:"many2many:res2src;"`
	RulesDst []Rules `gorm:"many2many:res2dst;"`
}

type Netgroups struct {
	gorm.Model
	Name     string  `gorm:"unique"`
	RulesSrc []Rules `gorm:"many2many:netgrp2src;"`
	RulesDst []Rules `gorm:"many2many:netgrp2dst;"`
}

type Netresources struct {
	gorm.Model
	Name       string    `gorm:"unique;type:inet"`
	Netgroup   Netgroups `gorm:"foreignkey:NetgroupID"`
	NetgroupID int       `gorm:"index"`
	RulesSrc   []Rules   `gorm:"many2many:netres2src;"`
	RulesDst   []Rules   `gorm:"many2many:netres2dst;"`
}
