package datasources

import (
	"github.com/9maf4you/firewall/databases"
	"gorm.io/gorm"
)

type Groups struct {
	gorm.Model
	Name     string  `gorm:"unique"`
	RulesSrc []Rules `gorm:"many2many:grp2src;"`
	RulesDst []Rules `gorm:"many2many:grp2dst;"`
}

func init() {
	databases.PGDB.AutoMigrate(&Groups{})
}
