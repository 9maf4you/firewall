package datasources

import (
	"errors"
	"github.com/9maf4you/firewall/databases"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Rules struct {
	gorm.Model
	//Chain []TrafikKind `gorm:"many2many:rules2chains;"`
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
	//Port []int32 `gorm:"type:integer[]" json:"port"` // TODO errors here.
	//Matchers string `json:"matchers"`// json with name key value

	Name    string `json:"name"`
	Comment string `json:"comment"`
}

func (rule *Rules) Create() error {
	//Resources for Source
	srcResResult, err := FindResourcesByNames(rule.Res2src)
	if err != nil {
		return err
	}

	if len(srcResResult) != len(rule.Res2src) {
		logrus.Error("One of resources does not exist")
		return errors.New("One of resources does not exist")
	}

	rule.Res2src = srcResResult


	//Resources for Destination
	dstResResult, err := FindResourcesByNames(rule.Res2dst)
	if err != nil {
		return err
	}

	if len(dstResResult) != len(rule.Res2dst) {
		logrus.Error("One of resources does not exist")
		return errors.New("one of resources does not exist")
	}

	rule.Res2dst = dstResResult


	//Netresources for Source
	srcNetResResult, err := FindNetResourcesByNames(rule.NetRes2src)
	if err != nil {
		return err
	}

	if len(srcNetResResult) != len(rule.NetRes2src) {
		logrus.Error("One of netresources does not exist")
		return errors.New("one of netresources does not exist")
	}
	rule.NetRes2src = srcNetResResult

	//Netresources for Destination
	dstNetResResult, err := FindNetResourcesByNames(rule.NetRes2dst)
	if err != nil {
		return err
	}

	if len(dstNetResResult) != len(rule.NetRes2dst) {
		logrus.Error("One of netresources does not exist")
		return errors.New("one of netresources does not exist")
	}

	rule.NetRes2dst = dstNetResResult


	//Netgroups for Source
	srcNetGrpResult, err := FindNetGroupsByNames(rule.NetGrp2src)
	if err != nil {
		return err

	}

	if len(srcNetGrpResult) != len(rule.NetGrp2src) {
		logrus.Error("One of netgroups does not exist")
		return errors.New("one of netgroups does not exist")
	}
	rule.NetGrp2src = srcNetGrpResult

	//Netgroups for Destination
	dstNetGrpResult, err := FindNetGroupsByNames(rule.NetGrp2dst)
	if err != nil {
		return err
	}

	if len(dstNetGrpResult) != len(rule.NetGrp2dst) {
		logrus.Error("One of netgroups does not exist")
		return errors.New("one of netgroups does not exist")
	}

	rule.NetGrp2dst = dstNetGrpResult

	//Tags for Source
	srcTagsResult, err := FindTagsByNames(rule.Tags2src)
	if err != nil {
		return err
	}

	if len(srcTagsResult) != len(rule.Tags2src) {
		logrus.Error("One of tags does not exist")
		return errors.New("one of tags does not exist")
	}
	rule.Tags2src = srcTagsResult

	//Tags for Destination
	dstTagsResult, err := FindTagsByNames(rule.Tags2dst)
	if err != nil {
		return err
	}

	if len(dstTagsResult) != len(rule.Tags2dst) {
		logrus.Error("One of tags does not exist")
		return errors.New("one of tags does not exist")
	}

	rule.Tags2dst = dstTagsResult

	//Groups for Source
	srcGrpResult, err := FindGroupsByNames(rule.Grp2src)
	if err != nil {
		return err
	}

	if len(srcGrpResult) != len(rule.Grp2src) {
		logrus.Error("One of groups does not exist")
		return errors.New("one of groups does not exist")
	}
	rule.Grp2src = srcGrpResult

	//Groups for Destination
	dstGrpResult, err := FindGroupsByNames(rule.Grp2dst)
	if err != nil {
		return err
	}

	if len(dstGrpResult) != len(rule.Grp2dst) {
		logrus.Error("One of groups does not exist")
		return errors.New("one of groups does not exist")
	}

	rule.Grp2dst = dstGrpResult



	//Create rule first

	if databases.PGDB.Debug().Create(&rule).Error != nil {
		logrus.Error("Create rule error: ", databases.PGDB.Error)
		return databases.PGDB.Error
	}




	databases.PGDB.Model(&rule).Association("Res2src").Append(&rule.Res2src)
	databases.PGDB.Model(&rule).Association("Res2dst").Append(&rule.Res2dst)
	databases.PGDB.Model(&rule).Association("NetRes2src").Append(&rule.NetRes2src)
	databases.PGDB.Model(&rule).Association("NetRes2dst").Append(&rule.NetRes2dst)
	databases.PGDB.Model(&rule).Association("NetGrp2src").Append(&rule.NetGrp2src)
	databases.PGDB.Model(&rule).Association("NetGrp2dst").Append(&rule.NetGrp2dst)
	databases.PGDB.Model(&rule).Association("Tags2src").Append(&rule.Tags2src)
	databases.PGDB.Model(&rule).Association("Tags2dst").Append(&rule.Tags2dst)
	databases.PGDB.Model(&rule).Association("Grp2src").Append(&rule.Grp2src)
	databases.PGDB.Model(&rule).Association("Grp2dst").Append(&rule.Grp2dst)
	return nil
}

func (rule *Rules) FindRules() (*Rules, error) {
	result := databases.PGDB.Debug().Table("rules").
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


func DeleteRule(id uint) error {
	rule := Rules{}
	rule.ID = id
	result := databases.PGDB.Debug().Delete(&rule)
	if result.Error != nil {
		logrus.Error("Delete rule error: ", result.Error)
		return result.Error
	}
	return nil
}
func init() {
	err := databases.PGDB.AutoMigrate(&Rules{})
	if err != nil {
		logrus.Fatal("AutoMigrate error for Rules", err)
	}
}
