package datasources

import (
	"github.com/9maf4you/firewall/databases"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"net"
)

type Rules struct {
	gorm.Model
	Name string `gorm:"unique;not null"`
	Res2src []Resources `gorm:"many2many:res2src;"`
	Res2dst []Resources `gorm:"many2many:res2dst;"`
	NetGrp2src []Netgroups `gorm:"many2many:netgrp2src;"`
	NetGrp2dst []Netgroups `gorm:"many2many:netgrp2dst;"`
	Tags2src []Tags `gorm:"many2many:tags2src;"`
	Tags2dst []Tags `gorm:"many2many:tags2dst;"`


	/*
	SrcGroup    []Groups       `json:"src_groups" gorm:"-:all"`
	SrcTags     []Tags         `json:"src_tags" gorm:"-:all"`
	SrcNetGroup []Netgroups    `json:"src_netgroups" gorm:"-:all"`
	SrcResource []Resources    `json:"src_resources" gorm:"-:all"`
	SrcNetRes   []Netresources `json:"src_netresources" gorm:"-:all"`
	DstGroup    []Groups       `json:"dst_groups" gorm:"-:all"`
	DstTags     []Tags         `json:"dst_tags" gorm:"-:all"`
	DstNetGroup []Netgroups    `json:"dst_netgroups" gorm:"-:all"`
	DstResource []Resources    `json:"dst_resources" gorm:"-:all"`
	DstNetRes   []Netresources `json:"dst_netresources" gorm:"-:all"`
	 */
}


func (rule *Rules) Create() {
		rule.Name = "testCreateRule9"
		databases.PGDB.Where("name = ?", rule.Name).Find(&rule)

		var resources []Resources
		databases.PGDB.Where("name in ?", []string{"google.com", "github.com"}).Find(&resources)


		var tags []Tags
		databases.PGDB.Where("name in ?", []string{"runet", "usa"}).Find(&tags)



		//SOURCE Makes association between rule and resources
		err := databases.PGDB.Model(&rule).Association("Res2src").Append(&resources)
		if err != nil {
			logrus.Error("Res2src Method Add for Resources error: ", err.Error)
		} else {
			logrus.Info("PASSED")
		}

		//SOURCE Makes association between rule and tags
		err = databases.PGDB.Model(&rule).Association("Tags2src").Append(&tags)
		if err != nil {
			logrus.Error("Tags2src Method Add for Resources error: ", err.Error)
		} else {
			logrus.Info("PASSED")
		}


}

type results struct {
	RulesID     uint
	SrcGroup    string
	SrcTags     string
	SrcNetGroup string
	SrcResource string
	SrcNetRes   net.IP
	RulesName   string
	DstGroup    string
	DstTags     string
	DstNetGroup string
	DstResource string
	DstNetRes   net.IP
}

func FindRules() {
	res := results{}
	databases.PGDB.Table("rules").
		Select("rules.id as rules_id, src_grp.name as src_group, src_tags.name as src_tags, src_netgrp.name as src_netgrp, src_res.name as src_resource, src_netres.name::inet as src_netres, rules.name as rules_name, dst_grp.name as dst_group, dst_tags.name as dst_tags, dst_netgrp.name as dst_netgrp, dst_res.name as dst_resource, dst_netres.name::inet as dst_netres").
		Joins("LEFT JOIN grp2src on rules.id = grp2src.rules_id").
		Joins("LEFT JOIN res2src on rules.id = res2src.rules_id").
		Joins("LEFT JOIN groups as src_grp on grp2src.groups_id = src_grp.id").
		Joins("LEFT JOIN resources as src_res on res2src.resources_id = src_res.id").
		Joins("LEFT JOIN tags2src on rules.id = tags2src.rules_id").
		Joins("LEFT JOIN tags as src_tags on tags2src.tags_id = src_tags.id").
		Joins("LEFT JOIN netgrp2src on rules.id = netgrp2src.rules_id").
		Joins("LEFT JOIN netgroups as src_netgrp on netgrp2src.netgroups_id = src_netgrp.id").
		Joins("LEFT JOIN netres2src on rules.id = netres2src.rules_id").
		Joins("LEFT JOIN netresources as src_netres on netres2src.netresources_id = src_netres.id").
		Joins("LEFT JOIN grp2dst on rules.id = grp2dst.rules_id").
		Joins("LEFT JOIN groups as dst_grp on grp2dst.rules_id = dst_grp.id").
		Joins("LEFT JOIN res2dst on rules.id = res2dst.rules_id").
		Joins("LEFT JOIN resources as dst_res on res2dst.resources_id = dst_res.id").
		Joins("LEFT JOIN tags2dst on rules.id = tags2dst.rules_id").
		Joins("LEFT JOIN tags as dst_tags on tags2dst.tags_id = dst_tags.id").
		Joins("LEFT JOIN netgrp2dst on rules.id = netgrp2dst.rules_id").
		Joins("LEFT JOIN netgroups as dst_netgrp on netgrp2dst.netgroups_id = dst_netgrp.id").
		Joins("LEFT JOIN netres2dst on rules.id = netres2dst.rules_id").
		Joins("LEFT JOIN netresources as dst_netres on netres2dst.netresources_id = dst_netres.id").
		Where("rules.id IN (?)", []int{1, 2}).Scan(&res)
	logrus.Info(res)
}

func init() {
	databases.PGDB.AutoMigrate(&Rules{})

}
