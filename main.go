package main

import (
	"fmt"

	fw "github.com/9maf4you/firewall/firewall"
	controller "github.com/9maf4you/firewall/controller"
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
	fw.IpSet{Name: "go Go", Type: has}
	controller.IpSetsApply()
	
}
