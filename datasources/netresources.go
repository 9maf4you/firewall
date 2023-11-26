package datasources

import (
	"github.com/9maf4you/firewall/databases"
	"gorm.io/gorm"
)

type Netresources struct {
	gorm.Model
	Name       string    `gorm:"unique;type:inet"`
	Netgroup   Netgroups `gorm:"foreignkey:NetgroupID"`
	NetgroupID int       `gorm:"index"`
	RulesSrc   []Rules   `gorm:"many2many:netres2src;"`
	RulesDst   []Rules   `gorm:"many2many:netres2dst;"`
}

func init() {
	databases.PGDB.AutoMigrate(&Netresources{})
}
