package datasources

import (
	"github.com/9maf4you/firewall/databases"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Rules struct {
	gorm.Model
	Target string `json:"target"`

	Grp2src    []Groups       `gorm:"many2many:grp2src;"`
	NetGrp2src []Netgroups    `gorm:"many2many:netgrp2src;" json:"src_netgroups"`
	NetRes2src []Netresources `gorm:"many2many:netres2src;" json:"src_netresources"`
	Res2src    []Resources    `gorm:"many2many:res2src;" json:"src_resources"`
	Tags2src   []Tags         `gorm:"many2many:tags2src;" json:"src_tags"`

	Grp2dst    []Groups       `gorm:"many2many:grp2dst;"`
	NetRes2dst []Netresources `gorm:"many2many:netres2dst;" json:"dst_netresources"`
	NetGrp2dst []Netgroups    `gorm:"many2many:netgrp2dst;" json:"dst_netgroups"`
	Res2dst    []Resources    `gorm:"many2many:res2dst;" json:"dst_resources"`
	Tags2dst   []Tags         `gorm:"many2many:tags2dst;" json:"dst_tags"`

	Prot string  `json:"prot"`
	Opt  string  `json:"opt"`
	Port []int16 `gorm:"type:smallint[]" json:"port"`
	//Matchers string `json:"matchers"`// json with name key value

	Name    string `gorm:"unique;not null" json:"name"`
	Comment string `json:"comment"`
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

func (rule *Rules) FindRules() (*Rules, error) {
	result := databases.PGDB.Table("rules").
		Preload(clause.Associations).
		Where("id = ?", rule.ID).First(&rule)

	if result.RowsAffected == 0 {
		logrus.Error("No rule with id: ", rule.ID)
		return rule, result.Error
	}

	if result.Error != nil {
		logrus.Error(result.Error)
	} else {
		logrus.Info("findRules PASSED")
	}
	return rule, nil
}

func init() {
	err := databases.PGDB.AutoMigrate(&Rules{})
	if err != nil {
		logrus.Fatal("AutoMigrate error for Rules", err)
	}
}
