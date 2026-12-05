package main

import (
	"context"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/towerops/terraform-provider-towerops/internal/provider"
)

var version = "dev"

var serveProvider = providerserver.Serve
var fatalLog = log.Fatal

func main() {
	opts := providerserver.ServeOpts{
		Address: "registry.terraform.io/towerops/towerops",
	}

	err := serveProvider(context.Background(), provider.New(version), opts)
	if err != nil {
		fatalLog(err.Error())
	}
}
