package main

import (
	ds "github.com/9maf4you/firewall/datasources"
)

func main() {
	rule := ds.Rules{Name: "testrule6"}

	rule.Res2src = append(rule.Res2src, ds.Resources{Name: "github.com"})
	rule.Res2dst = append(rule.Res2dst, ds.Resources{Name: "github.com"})
	rule.NetRes2dst = append(rule.NetRes2dst, ds.Netresources{Name: "10.10.0.0/8"})
  	rule.NetRes2src = append(rule.NetRes2src, ds.Netresources{Name: "10.10.10.10/24"})
	rule.NetGrp2src = append(rule.NetGrp2src, ds.Netgroups{Name: "internal-networks"})
	rule.NetGrp2dst = append(rule.NetGrp2dst, ds.Netgroups{Name: "cvs-networks"})
	rule.Tags2src = append(rule.Tags2src, ds.Tags{Name: "runet"})
	rule.Tags2dst = append(rule.Tags2dst, ds.Tags{Name: "usa"})
	rule.Grp2src = append(rule.Grp2src, ds.Groups{Name: "vsc"})
	rule.Grp2dst = append(rule.Grp2dst, ds.Groups{Name: "fronend"})
	rule.Create()
}
