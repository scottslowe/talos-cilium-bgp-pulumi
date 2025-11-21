package main

import (
	"log"

	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/ec2"
	"github.com/pulumi/pulumi-tls/sdk/v4/go/tls"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// Builds base infrastructure when called
func buildNat(ctx *pulumi.Context, z InfraDetails, cidr pulumi.StringArray) (InfraDetails, error) {
	// Create an SSH key for the NAT instance
	// Docs: https://www.pulumi.com/registry/packages/tls/api-docs/privatekey/
	natSshKey, err := tls.NewPrivateKey(ctx, "nat-ssh-key", &tls.PrivateKeyArgs{
		Algorithm: pulumi.String("ED25519"),
	})
	if err != nil {
		log.Printf("error creating SSH key: %s", err.Error())
	}

	// Create an AWS key pair and store the name of the key pair
	// Docs: https://www.pulumi.com/registry/packages/aws/api-docs/ec2/keypair/
	natKeyPair, err := ec2.NewKeyPair(ctx, "nat-key-pair", &ec2.KeyPairArgs{
		PublicKey: natSshKey.PublicKeyOpenssh,
	})
	if err != nil {
		log.Printf("error creating AWS key pair: %s", err.Error())
	} else {
		z.keyName = natKeyPair.KeyName
	}

	// Create a security group for the NAT instance
	// Docs: https://www.pulumi.com/registry/packages/aws/api-docs/ec2/securitygroup/
	natSg, err := ec2.NewSecurityGroup(ctx, "nat-sg", &ec2.SecurityGroupArgs{
		VpcId: z.vpcId,
		Egress: ec2.SecurityGroupEgressArray{
			ec2.SecurityGroupEgressArgs{
				Protocol:   pulumi.String("-1"),
				FromPort:   pulumi.Int(0),
				ToPort:     pulumi.Int(0),
				CidrBlocks: pulumi.StringArray{pulumi.String("0.0.0.0/0")},
			},
		},
		Ingress: ec2.SecurityGroupIngressArray{
			ec2.SecurityGroupIngressArgs{
				Protocol:   pulumi.String("-1"),
				FromPort:   pulumi.Int(0),
				ToPort:     pulumi.Int(0),
				CidrBlocks: pulumi.StringArray{pulumi.String("10.0.0.0/16")},
			},
			ec2.SecurityGroupIngressArgs{
				Protocol:   pulumi.String("tcp"),
				FromPort:   pulumi.Int(22),
				ToPort:     pulumi.Int(22),
				CidrBlocks: cidr,
			},
		},
	})
	if err != nil {
		log.Printf("error creating security group: %s", err.Error())
		return z, err
	}
	z.natSecGroupId = natSg.ID()

	// Get AMI ID for the fck-nat instance
	// Docs: https://www.pulumi.com/registry/packages/aws/api-docs/ec2/getami/
	natAmi, err := ec2.LookupAmi(ctx, &ec2.LookupAmiArgs{
		Owners:     []string{"568608671756"},
		MostRecent: pulumi.BoolRef(true),
		Filters: []ec2.GetAmiFilter{
			{Name: "name", Values: []string{"fck-nat-al2023-*"}},
			{Name: "root-device-type", Values: []string{"ebs"}},
			{Name: "virtualization-type", Values: []string{"hvm"}},
			{Name: "architecture", Values: []string{"arm64"}},
		},
	})
	if err != nil {
		log.Printf("error looking up NAT AMI: %s", err.Error())
		return z, err
	}

	// Launch a NAT instance
	// Docs: https://www.pulumi.com/registry/packages/aws/api-docs/ec2/instance/
	natInstance, err := ec2.NewInstance(ctx, "nat-instance", &ec2.InstanceArgs{
		Ami:                      pulumi.String(natAmi.Id),
		InstanceType:             pulumi.String("t4g.nano"),
		AssociatePublicIpAddress: pulumi.Bool(true),
		KeyName:                  z.keyName,
		SourceDestCheck:          pulumi.BoolPtr(false),
		SubnetId:                 z.publicSubnetIds[0],
		VpcSecurityGroupIds:      pulumi.StringArray{natSg.ID()},
		Tags: pulumi.StringMap{
			"Name":    pulumi.String("nat-instance"),
			"Project": pulumi.String("vpc-route-server"),
		},
	})
	if err != nil {
		log.Printf("error launching instance: %s", err.Error())
		return z, err
	}
	z.natPublicIp = natInstance.PublicIp

	// Create a route in the route table for the private subnets
	// Docs: https://www.pulumi.com/registry/packages/aws/api-docs/ec2/route/
	_, err = ec2.NewRoute(ctx, "nat-route", &ec2.RouteArgs{
		DestinationCidrBlock: pulumi.String("0.0.0.0/0"),
		NetworkInterfaceId:   natInstance.PrimaryNetworkInterfaceId.ToStringOutput(),
		RouteTableId:         z.privateRouteTableId,
	})
	if err != nil {
		log.Printf("error creating routes for private subnets: %s", err.Error())
		return z, err
	}

	// Uncomment the following lines for additional outputs that may be useful for troubleshooting/diagnostics
	// ctx.Export("natPublicIp", z.natPublicIp)
	// ctx.Export("natPrivateIp", natInstance.PrivateIp)
	// ctx.Export("natInstanceId", natInstance.ID())
	// ctx.Export("natAmiId", pulumi.String(natAmi.Id))

	// Return to the calling function
	return z, err
}
