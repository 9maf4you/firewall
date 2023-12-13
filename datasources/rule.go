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

	NetGrp2src 	[]Netgroups `gorm:"many2many:netgrp2src;"`
	NetRes2src 	[]Netresources `gorm:"many2many:netres2src;"`
	Res2src 	[]Resources `gorm:"many2many:res2src;"`
	Tags2src 	[]Tags `gorm:"many2many:tags2src;"`

	NetRes2dst 	[]Netresources `gorm:"many2many:netres2dst;"`
	NetGrp2dst 	[]Netgroups `gorm:"many2many:netgrp2dst;"`
	Res2dst 	[]Resources `gorm:"many2many:res2dst;"`
	Tags2dst 	[]Tags `gorm:"many2many:tags2dst;"`
}





func (rule *Rules) Create() {
	rule.Name = "testCreateRule9"
	databases.PGDB.Where("name = ?", rule.Name).Find(&rule)

	var resources []Resources
	databases.PGDB.Where("name in ?", []string{"google.com", "github.com"}).Find(&resources)


	var tags []Tags
	databases.PGDB.Where("name in ?", []string{"runet", "usa"}).Find(&tags)

	//SOURCE Makes association between rule and resources
	errRes2src := databases.PGDB.Model(&rule).Association("Res2src").Append(&resources)
	if errRes2src != nil {
		logrus.Error("Res2src Method Add for Resources error: ", errRes2src)
	} else {
		logrus.Info("PASSED")
	}

	//SOURCE Makes association between rule and tags
	errTags2src := databases.PGDB.Model(&rule).Association("Tags2src").Append(&tags)
	if errTags2src != nil {
		logrus.Error("Tags2src Method Add for Resources error: ", errTags2src)
	} else {
		logrus.Info(" Tags2srcPASSED")
	}

	// TODO do nothing if netresource does not exist
	//SOURCE Makes association between rule and netresources
	var netresources []Netresources
	databases.PGDB.Where("name in ?", []string{"192.168.90.117/32"}).Find(&netresources)
	logrus.Info(netresources)
	errNetGrp2src := databases.PGDB.Model(&rule).Association("NetGrp2src").Append(&netresources)
	if errNetGrp2src != nil {
		logrus.Error("NetGrp2src Method Add for Resources error: ", errNetGrp2src)
	} else {
		logrus.Info("PASSED")
	}


	//Destination Makes association between rule and resources
	var dstResources []Resources
	databases.PGDB.Where("name in ?", []string{"google.com", "github.com"}).Find(&dstResources)
	errRes2dst := databases.PGDB.Model(&rule).Association("Res2dst").Append(&dstResources)
	if errRes2dst != nil {
		logrus.Error("Res2dst Method Add for Resources error: ", errRes2dst)
	} else {
		logrus.Info("res2dst PASSED")
	}

	//Destination Makes association between rule and tags
	var dstTags []Tags
	errFind := databases.PGDB.Where("name in ?", []string{"runet", "usa"}).Find(&dstTags)
	if errFind.Error != nil {
		logrus.Error("Tags2dst Method Add for Resources error: ", errFind.Error)
	}

	errTags2dst := databases.PGDB.Model(&rule).Association("Tags2dst").Append(&dstTags)
	if errTags2dst != nil {
		logrus.Error("Tags2dst Method Add for Resources error: ", errTags2dst)
	} else {
		logrus.Info("tags2dst PASSED")
	}


	//Destination Makes association between rule and netresources
	var dstNetresources []Netresources
	errFindNetRes := databases.PGDB.Where("name in ?", []string{"140.82.0.0/8"}).Find(&dstNetresources)
	if errFindNetRes.Error != nil {
		logrus.Error("NetGrp2dst Method Add for Resources error: ", errFindNetRes.Error)
	}
	errNetGrp2dst := databases.PGDB.Model(&rule).Association("NetRes2dst").Append(&dstNetresources)
	if errNetGrp2dst != nil {
		logrus.Error("NetGrp2dst Method Add for Resources error: ", errNetGrp2dst)
	} else {
		logrus.Info("netgrp2dst PASSED")
	}

	//SOURCE Makes association between rule and netgroups
	var srcNetgroups []Netgroups
	errFindNetGrp := databases.PGDB.Where("name in ?", []string{"cvs-networks"}).Find(&srcNetgroups)
	if errFindNetGrp.Error != nil {
		logrus.Error("NetGrp2dst Method Add for Resources error: ", errFindNetGrp.Error)
	}
	errNetGrp2src = databases.PGDB.Model(&rule).Association("NetGrp2src").Append(&srcNetgroups)
	if errNetGrp2src != nil {
		logrus.Error("NetGrp2dst Method Add for Resources error: ", errNetGrp2src)
	} else {
		logrus.Info("netgrp2dst PASSED")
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
