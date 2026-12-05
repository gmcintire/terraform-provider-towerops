package main

import (
	"context"
	"log"

	"github.com/gmcintire/terraform-provider-towerops/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

var version = "dev"

var serveProvider = providerserver.Serve
var fatalLog = log.Fatal

func main() {
	opts := providerserver.ServeOpts{
		Address: "registry.terraform.io/gmcintire/towerops",
	}

	err := serveProvider(context.Background(), provider.New(version), opts)
	if err != nil {
		fatalLog(err.Error())
	}
}
