package server

import (
	"net"

	fw "github.com/9maf4you/firewall/firewall"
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

func Server(addr ...string) fw.Table {
	t := fw.Table{}
	t.InitTable()
	return t
}
