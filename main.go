package main

import (
	"fmt"

	controller "github.com/9maf4you/firewall/controller"
	fw "github.com/9maf4you/firewall/firewall"
)

func tableTest() {
	t := fw.Table{}
	t.InitTable()
	fmt.Println(t.Name, t.Chains)

	r := fw.Rule{}
	s := []fw.Source{}
	d := []fw.Destination{}
	r.InitRule("ACCEPT", "tcp", s, d)
	t.Chains[0].AddRule(&r)
	fmt.Println(t.Chains[0])
}
func main() {
	ipset := fw.IpSet{}
	ipset.InitIpSet("goGo", []string{"192.168.90.117"})
	//ipset = fw.IpSet{Name: "goGo", Members: []string{"192.168.90.117"}}
	controller.IpSetsDestroy(&ipset)
	controller.IpSetsApply(&ipset)
}
