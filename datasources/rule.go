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
	//firewall.Matcher
}

func (rule *Rules) Create() {

	databases.PGDB.Transaction(func(tx *gorm.DB) error {
		tx.Begin()

		rule := Rules{Name: "testCreateRule"}
		tx.Create(&rule)
		logrus.Infof("RULE: %s", rule)
		if tx.Error != nil {
			tx.Rollback()
			logrus.Error(tx.Error)
			return tx.Error
		}

		res := Resources{Name: "google.com"}
		_, errRes := res.Read()
		if errRes != nil {
			logrus.Error(errRes)
			return errRes
		}

		err := tx.Debug().Model(&res).
			Association("RulesSrc").Append(&rule)
		if err != nil {
			logrus.Error(err)
			return err
		}
		logrus.Info(rule)
		tx.Commit()
		return nil
	})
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
