package controller

import (
	"errors"
	"os/exec"

	fw "github.com/9maf4you/firewall/firewall"
	"github.com/sirupsen/logrus"
)

func IpSetsApply(name string, itype string, members []string) error {

	if isIpsetExist(name) {
		logrus.Errorf("Ipset %s exist", name)
		return errors.New("ipset already exist")
	}
	create := exec.Command("ipset", "create", name, itype)
	b, err := create.Output()
	if err != nil {
		logrus.Error(err)
		return errors.New("cannot create ipset")
	}
	logrus.Infof("ipset %s has been created %s", name, b)

	for _, m := range members {
		add := exec.Command("ipset", "add", name, m)
		_, err := add.Output()
		if err != nil {
			panic(err)
		} else {
			logrus.Infof("Member %s has been add to %s", m, name)
		}

	}
	return nil
}

func IpSetsDestroy(name string) {
	if isIpsetExist(name) {
		create := exec.Command("ipset", "destroy", name)
		b, err := create.Output()
		if err != nil {
			logrus.Error(err)
		}
		logrus.Infof("ipset %s has been removed. %s", name, b)
	}
}

func isIpsetExist(name string) bool {
	exist := exec.Command("ipset", "-L", name)
	if exist.Run() == nil {
		return true
	}
	return false
}

func SwapIpSets(old *fw.IpSet, new *fw.IpSet) error {
	defer IpSetsDestroy(new.SwapName)

	merror := errors.New("failed swapping ipsets")

	logrus.Info("Swapping ipsets")
	IpSetsApply(new.SwapName, new.Type, new.Members)

	swap := exec.Command("ipset", "swap", old.Name, new.SwapName)

	s, err := swap.Output()
	if err != nil {
		logrus.Error(s, err)
		return merror
	}

	return nil
}
