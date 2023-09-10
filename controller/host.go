package controller

import (
	"os/exec"

	fw "github.com/9maf4you/firewall/firewall"
	"github.com/sirupsen/logrus"
)

func IpSetsApply(ipset *fw.IpSet) {
	if isIpsetExist(ipset) {
		logrus.Errorf("Ipset %s exist", ipset.Name)
		panic("Ipset exist")
	}
	create := exec.Command("ipset", "create", ipset.Name, ipset.Type)
	b, err := create.Output()
	if err != nil {
		logrus.Error(err)
	}
	logrus.Infof("ipset %s has been created %s", ipset.Name, b)

	for _, m := range ipset.Members {
		add := exec.Command("ipset", "add", ipset.Name, m)
		_, err := add.Output()
		if err != nil {
			panic(err)
		} else {
			logrus.Infof("Member %s has been add to %s", m, ipset.Name)
		}

	}

}

func IpSetsDestroy(ipset *fw.IpSet) {
	if isIpsetExist(ipset) {
		create := exec.Command("ipset", "destroy", ipset.Name)
		b, err := create.Output()
		if err != nil {
			logrus.Error(err)
		}
		logrus.Infof("ipset %s has been removed. %s", ipset.Name, b)
	}
}

func isIpsetExist(ipset *fw.IpSet) bool {
	exist := exec.Command("ipset", "-L", ipset.Name)
	if exist.Run() == nil {
		return true
	}
	return false
}
