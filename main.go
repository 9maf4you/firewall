package main

import (
	"github.com/9maf4you/firewall/datasources"
)

func main() {
	// пока ломается на создании связей
	/*
	//var grps []datasources.Groups
	grps := datasources.Groups{Name: "vsc"}
	//grps = append(grps, g)

	//var tgs []datasources.Tags
	tgs := datasources.Tags{Name: "usa"}
	//tgs = append(tgs, t)

	//var ngs []datasources.Netgroups
	ngs := datasources.Netgroups{Name: "cvs-networks"}
	//ngs = append(ngs, n)

	var rs []datasources.Resources
	r := datasources.Resources{Name: "google.com"}
	rs = append(rs, r)

	//var nrs datasources.Netresources
	nrs := datasources.Netresources{Name: "140.82.0.0/8"}
	//nrs = append(nrs, nr)
	*/

	rule := datasources.Rules{
		Name:        "testCreateRule9",
		/*
		SrcGroup:    grps,
		SrcTags:     tgs,
		SrcNetGroup: ngs,
		SrcResource: rs,
		SrcNetRes:   nrs,
		DstGroup:    grps,
		DstTags:     tgs,
		DstNetGroup: ngs,
		DstResource: rs,
		DstNetRes:   nrs,*/
	}
	rule.Create()



}