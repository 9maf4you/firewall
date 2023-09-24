package main

import (
	"fmt"

	controller "github.com/9maf4you/firewall/controller"
	fw "github.com/9maf4you/firewall/firewall"
	"github.com/9maf4you/firewall/permission"
	"github.com/9maf4you/firewall/server"
)

func tableTest() {
	t := fw.Table{}
	t.InitTable()
	fmt.Println(t.Name, t.Chains)

	r := fw.Rule{}
	r.InitRule("ACCEPT", "tcp", []fw.Source{}, []fw.Destination{}, []fw.Matcher{})
	t.Chains[0].AddRule(r)
	fmt.Println(t.Chains[0])
}
func old() {
	ipset1 := fw.IpSet{}
	ipset2 := fw.IpSet{}

	ipset1.InitIpSet("goGo", []string{"192.168.90.117"})
	ipset2.InitIpSet("goGo", []string{"10.10.90.117"})

	//ipset = fw.IpSet{Name: "goGo", Members: []string{"192.168.90.117"}}
	controller.IpSetsApply(ipset1.Name, ipset1.Type, ipset1.Members)
	controller.SwapIpSets(&ipset1, &ipset2)
	t1 := fw.Table{}
	t2 := fw.Table{}
	t1.InitTable()
	t2.InitTable()
	//server.Server()
	fmt.Println(server.AddrToFqdn("81.19.82.2"))

}

func main() {
	r := fw.Rule{}
	s := fw.Source{}
	d := fw.Destination{}
	s.InitSource(1, 1, "src1")
	d.InitDestination(1, 1, "dst1")
	srcs := []fw.Source{}
	srcs = append(srcs, s)
	dsts := []fw.Destination{}
	dsts = append(dsts, d)

	r.InitRule(
		fw.ACCEPT,
		"tcp",
		srcs,
		dsts,
		[]fw.Matcher{},
	)
	//databases.CreateRule(r)
	//databases.GetRulesById(2)
	//databases.Pgt()
	//databases.GetRulesByDest()
	//n := []string{"rambler-co.ru", "google.com", "ya.ru"}
	//fmt.Println(datasources.HostLookup(n))
	//datasources.NetBox()
	//view.Http()
	//server.Serve()
	//databases.GetRulesByDest("dst1")
	permission.SavePolicy("cloud-ugrp", "cloud-resource-1", "read")

	permission.SaveUserGroup("nsekachev", "cloud-ugrp")
	permission.SaveUserGroup("asimakov", "cloud-ugrp")

	permission.SaveResourceGroup("c-vm-1", "cloud-resource-1")

	permission.ReadPolicy("nsekachev", "c-vm-1", "read")
	permission.ReadPolicy("cloud-ugrp", "c-vm-1", "read")
	permission.ReadPolicy("asimakov", "c-vm-1", "read")

}
