package main

import (
	"context"
	"flag"
	"log"

	"terraform-provider-saleor/provider" // Use your actual module path

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

// Populated by goreleaser during build
var version string = "dev"

func main() {
	var debug bool

	flag.BoolVar(&debug, "debug", false, "set to true to run the provider with support for debuggers like delve")
	flag.Parse()

	opts := providerserver.ServeOpts{
		Address: "registry.terraform.io/your-namespace/saleor", // CHANGE THIS to your desired provider source address
		Debug:   debug,
	}

	err := providerserver.Serve(context.Background(), provider.New(version), opts)
	if err != nil {
		log.Fatal(err.Error())
	}
}
