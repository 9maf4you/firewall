package datasources

import (
	"github.com/9maf4you/firewall/databases"
	"gorm.io/gorm"
)

type Netgroups struct {
	gorm.Model
	Name     string  `gorm:"unique"`
	RulesSrc []Rules `gorm:"many2many:netgrp2src;"`
	RulesDst []Rules `gorm:"many2many:netgrp2dst;"`
}

func init() {
	databases.PGDB.AutoMigrate(&Netgroups{})
}
