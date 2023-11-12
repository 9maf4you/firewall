package databases

import (
	"fmt"
	"github.com/9maf4you/firewall/settings"
	"github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"net"
)

var (
	PGDB *gorm.DB
)

func MigrateDB() {
	PGDB.AutoMigrate(
		&Rules{},
		&Tags{},
		&Groups{},
		&Resources{},
		&Netgroups{},
		&Netresources{},
	)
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

func FindIds() {
	subquery1 := PGDB.Table("resources").
		Select("rules.id as id").
		Joins("JOIN groups ON resources.group_id = groups.id").
		Joins("JOIN grp2dst ON groups.id = grp2dst.groups_id").
		Joins("JOIN rules ON rules.id = grp2dst.rules_id").
		Where("resources.name = 'github.com'")

	// Subquery 2
	subquery2 := PGDB.Table("resources").
		Select("rules.id as id").
		Joins("JOIN res2dst ON resources.id = res2dst.resources_id").
		Joins("JOIN rules ON res2dst.rules_id = rules.id").
		Where("resources.name = 'github.com'")

	// Subquery 3
	subquery3 := PGDB.Table("resources").
		Select("rules.id").
		Joins("JOIN res2tags ON resources.id = res2tags.resources_id").
		Joins("JOIN tags ON res2tags.tags_id = tags.id").
		Joins("JOIN tags2dst ON tags.id = tags2dst.tags_id").
		Joins("JOIN rules ON tags2dst.rules_id = rules.id").
		Where("resources.name = 'github.com'")

	// Subquery 4
	subquery4 := PGDB.Table("netresources").
		Select("rules.id as id").
		Joins("JOIN netres2dst ON netresources.id = netres2dst.rules_id").
		Joins("JOIN rules ON netres2dst.rules_id = rules.id").
		Where("netresources.name >>= '140.82.121.4'::inet")

	// Subquery 5
	subquery5 := PGDB.Table("netresources").
		Select("r.id").
		Joins("JOIN netgroups ON netresources.netgroup_id = netgroups.id").
		Joins("JOIN netgrp2dst n2d ON netgroups.id = n2d.netgroups_id").
		Joins("JOIN rules r ON n2d.rules_id = r.id").
		Where("netresources.name && '140.82.121.4'::inet")

	// Combine all subqueries using UNION
	query := subquery1
	Union(subquery2).
		Union(subquery3).
		Union(subquery4).
		Union(subquery5)

}
func FindRules() {
	res := results{}
	PGDB.Table("rules").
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

// https://github.com/jackc/pgx
func init() {
	Dsn := fmt.Sprintf("host=localhost user=%s password=%s port=5432 sslmode=disable",
		settings.DBConf.YafDbUser,
		settings.DBConf.YafDbPassword)
	logrus.Warn("DNS IS ", Dsn)
	db, err := gorm.Open(postgres.Open(Dsn), &gorm.Config{})
	if err != nil {
		logrus.Fatal("Connection to database failed")
	} else {
		PGDB = db
		MigrateDB()
	}

}
