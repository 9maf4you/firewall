package datasources

import (
	"github.com/9maf4you/firewall/databases"
	"github.com/9maf4you/firewall/firewall"
	"gorm.io/gorm"
)

type Netgroups struct {
	gorm.Model
	Name     string           `gorm:"unique;not null" json:"name"`
	RulesSrc []firewall.Rules `gorm:"many2many:netgrp2src;"`
	RulesDst []firewall.Rules `gorm:"many2many:netgrp2dst;"`
}

func (n *Netgroups) Create() (uint, error) {
	result := databases.PGDB.Create(&n)
	return n.ID, result.Error
}

func (n *Netgroups) Delete() error {
	result := databases.PGDB.Delete(&n)
	return result.Error
}

func (n *Netgroups) GetByName() (*Netgroups, error) {
	result := databases.PGDB.Debug().Find(&n, "name = ?", n.Name)
	if result.RowsAffected == 0 {
		return &Netgroups{}, gorm.ErrRecordNotFound
	}
	return n, result.Error
}

func (n *Netgroups) Read() (*Netgroups, error) {
	result := databases.PGDB.Debug().Find(&n)
	if result.RowsAffected == 0 {
		return &Netgroups{}, gorm.ErrRecordNotFound
	}
	return n, result.Error
}

func NetgroupsList() ([]Netgroups, error) {
	var netgroups []Netgroups
	result := databases.PGDB.Find(&netgroups)
	return netgroups, result.Error
}

func init() {
	databases.PGDB.AutoMigrate(&Netgroups{})
}
