package server

import (
	"net"

	"github.com/9maf4you/firewall/databases"
	ds "github.com/9maf4you/firewall/datasources"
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

func ListResource(entity ds.YafManager) ([]string, error) {
	return nil, nil
}

// get Rules from a DB
func GetRules(entity string) {

}

// Main function for agents to return rules
func Serve(addr string) (fw.Table, error) {

	t := fw.Table{}
	t.InitTable()
	//do something ... such as resolving ip to fqdn
	//ask datasource where fqdn is contained...
	// and so on.
	rules, err := databases.GetRulesByDest(addr)
	logrus.Error(rules)
	if err == nil {
		for _, rule := range rules {
			logrus.Error(rule)
			t.Chains[0].AddRule(rule)
		}
	} else {
		logrus.Error("Package Server; func Serve()")
		return t, err
	}
	return t, err
}
