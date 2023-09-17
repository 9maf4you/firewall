package datasources

import (
	"fmt"
	"net"
	"sync"

	"github.com/sirupsen/logrus"
)

var wg sync.WaitGroup

/*
Represents Low level resolver.
Resolves fqdns to ip-address
*/
func resolve(host string, address chan string) {

	//defer close(address)
	logrus.Infof("Resolving host %s", host)
	ips, err := net.LookupHost(host)
	if err != nil {
		//logrus.Infof("Host %s could not be resolved: %s", host, err)
	} else {
		for _, ip := range ips {
			logrus.Infof("Host %s has an address: %s ", host, ip)
			address <- ip
			//strings(ip)
			//logrus.Infof("After channel")
		}
	}
	wg.Done()
	logrus.Warn("Exited from go")
}

func readResolve(result *[]string, address chan string) {
	defer wg.Done()
	res := *result
	logrus.Info("readResolve")
	for val := range address {
		logrus.Errorf("Reader %s", val)
		res = append(res, <-address)
	}
	result = &res

}

func HostLookup(hosts []string) (*[]string, error) {
	wg.Add(len(hosts) + 1)
	logrus.Errorf("Hosts %d", len(hosts))
	result := &[]string{}
	address := make(chan string)

	logrus.Info("HostLookup")
	for i, host := range hosts {
		go resolve(host, address)
		fmt.Println("Tasks", i)
	}

	go readResolve(result, address)
	/*for val := range address {
		logrus.Infof("Main %s", val)
		result = append(result, <-address)
	}
	*/
	wg.Wait()
	//result = append(result, <-address)

	fmt.Println(result)
	return result, nil
}
