package datasources

import (
	"fmt"
	"log"

	transport "github.com/go-openapi/runtime/client"
	"github.com/netbox-community/go-netbox/v3/netbox/client"
	"github.com/netbox-community/go-netbox/v3/netbox/client/virtualization"
	"github.com/sirupsen/logrus"
)

func NetBox() {
	t := transport.New("demo.netbox.dev", client.DefaultBasePath, []string{"https"})

	t.DefaultAuthentication = transport.APIKeyAuth(
		"Authorization",
		"header",
		fmt.Sprintf("Token %v", "864d97c1bcf5af800e181b808cf80f2bd98a30cf"),
	)

	c := client.New(t, nil)
	var status = "active"
	//var pageLimit = int64(100)
	req := virtualization.
		NewVirtualizationVirtualMachinesListParams().
		WithStatus(&status)

	// additional `authInfo` is `nil` because the API token has already been specified in the client
	res, err := c.Virtualization.VirtualizationVirtualMachinesList(req, nil)

	if err != nil {
		log.Fatal(err)
	}
	for _, x := range res.Payload.Results {
		logrus.Infof("%+v", x.Display)
	}

}
