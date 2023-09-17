package datasources

import (
	"net"
	"time"

	"github.com/sirupsen/logrus"
)

/*
Represents Low level resolver.
Resolves fqdns to ip-address
*/
func resolve(host string, result chan string) {
	logrus.Debugf("Resolving host %s", host)
	ips, err := net.LookupHost(host)
	if err != nil {
		logrus.Warnf("Host %s could not be resolved: %s", host, err)
	} else {
		for _, ip := range ips {
			logrus.Debugf("Host %s has an address: %s ", host, ip)
			result <- ip
		}
	}
}

func HostLookup(hosts []string) ([]string, error) {
	result := make(chan string, 4)
	output := []string{}

	for _, fqdn := range hosts {
		go resolve(fqdn, result)
		logrus.Infof("Adds %s into a queue to resolve", fqdn)
	}
	for {
		select {
		case val := <-result:
			output = append(output, val)
		case <-time.After(time.Second * 1):
			return output, nil
		}
	}
}
