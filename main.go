package main

import (
	"log"

	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

type InfraDetails struct {
	azNumber              int
	cpInstanceIps         pulumi.StringArray
	cpInstancePrivateIps  pulumi.StringArray
	keyName               pulumi.StringInput
	kubeconfig            pulumi.StringInput
	natPublicIp           pulumi.StringInput
	natSecGroupId         pulumi.StringInput
	privateRouteTableId   pulumi.StringInput
	privateSubnetIds      pulumi.StringArray
	publicRouteTableId    pulumi.StringInput
	publicSubnetIds       pulumi.StringArray
	routeServerEndpoint   pulumi.StringInput
	talosconfig           pulumi.StringInput
	vpcId                 pulumi.StringInput
	wkrInstanceIps        pulumi.StringArray
	wkrInstancePrivateIps pulumi.StringArray
}

func main() {
	pulumi.Run(func(ctx *pulumi.Context) error {
		// Define a variable for the user's public IP address (used in security groups)
		var inboundAllowedIPs pulumi.StringArray
		inboundAllowedIPs = append(inboundAllowedIPs, pulumi.String("170.203.215.207/32"))

		// Define a new variable to hold infrastructure details
		var details InfraDetails

		// Create a new VPC, subnets, route tables, and public route
		// Private route will be created later with the NAT instance
		details, err := buildInfrastructure(ctx, details)
		if err != nil {
			log.Printf("error building infrastructure: %s", err.Error())
		}

		// Create the NAT instance, security group, and route for private subnets
		details, err = buildNat(ctx, details, inboundAllowedIPs)
		if err != nil {
			log.Printf("error building NAT instance: %s", err.Error())
		}

		// Build a Kubernetes cluster
		details, err = buildTalosCluster(ctx, details, "10.0.0.0/16", inboundAllowedIPs)
		if err != nil {
			log.Printf("error creating Kubernetes cluster: %s", err.Error())
		}

		// Create the VPC Route Server and associated components
		details, err = buildRouting(ctx, details)
		if err != nil {
			log.Printf("error creating routing infrastructure: %s", err.Error())
		}

		// Export values from the stack
		ctx.Export("kubeconfig", details.kubeconfig)
		ctx.Export("talosconfig", details.talosconfig)
		ctx.Export("vpcId", details.vpcId)
		ctx.Export("rsEndpoint", details.routeServerEndpoint)

		return nil
	})
}
