package server

import (
	"encoding/json"
	"fmt"
	"net"

	fw "github.com/9maf4you/firewall/firewall"
	"github.com/sirupsen/logrus"
)

func AddrToFqdn(addr string) ([]string, error) {
	return net.LookupAddr(addr)
}

// Is ip address ( fqdn ) a hoster or vm on a host )
func IsHoster(fqdn string) bool {
	return true
}

// Returns TOP level of container in which entities a fqdn is contained.
func Contained(fqdn string) ([]string, error) {
	return []string{}, nil
}

// Resolves entities to fqdns
func Contains(entity string) ([]string, error) {
	return []string{}, nil
}

// get Rules from a DB
func GetRules(entity string) {

}

func ToJson() {
	t := fw.Table{}
	t.InitTable()
	d, err := json.Marshal(t)
	if err != nil {
		logrus.Error(err)
	} else {
		fmt.Println(string(d))
	}
}
