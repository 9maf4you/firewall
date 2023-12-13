package datasources

import (
	"github.com/9maf4you/firewall/databases"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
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


func FindRules() {
	res := Rules{}
	result := databases.PGDB.Table("rules").
		Preload("NetGrp2src").Preload("NetGrp2dst").
		Preload("Res2src").Preload("Res2dst").
		Preload("Tags2src").Preload("Tags2dst").
		Preload("NetRes2src").Preload("NetRes2dst").
		Where("name = ?", "testCreateRule9").First(&res)
	if result.Error != nil {
		logrus.Error(result.Error)
	} else {
		logrus.Info(res)
	}
}

func init() {
	databases.PGDB.AutoMigrate(&Rules{})

}
