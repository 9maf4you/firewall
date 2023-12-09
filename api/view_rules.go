package api

import (
	"github.com/9maf4you/firewall/datasources"
	"github.com/sirupsen/logrus"
)

type JsonRules struct {
	SrcGroup    []datasources.Groups       `json:"src_groups"`
	SrcTags     []datasources.Tags         `json:"src_tags"`
	SrcNetGroup []datasources.Netgroups    `json:"src_netgroups"`
	SrcResource []datasources.Resources    `json:"src_resources"`
	SrcNetRes   []datasources.Netresources `json:"src_netresources"`
	Name        string                     `json:"name"`
	DstGroup    []datasources.Groups       `json:"dst_groups"`
	DstTags     []datasources.Tags         `json:"dst_tags"`
	DstNetGroup []datasources.Netgroups    `json:"dst_netgroups"`
	DstResource []datasources.Resources    `json:"dst_resources"`
	DstNetRes   []datasources.Netresources `json:"dst_netresources"`
}

func (r *JsonRules) GetGroupsID() ([]uint, error) {
	var ids []uint
	var err error
	for _, grp := range r.SrcGroup {
		grpid, err := grp.GetByName()
		if err != nil {
			logrus.Error(err)
			return ids, err
		} else {
			ids = append(ids, grpid.ID)
		}

	}
	logrus.Info("IDS: ", ids)
	return ids, err
}
