# Using Pulumi to do BGP on AWS with Talos Linux and Cilium

This repository contains a Pulumi program, written in Golang, that stands up the necessary components for using BGP on AWS with Talos Linux, Kubernetes, and Cilium.

## Prerequisites

Before using the contents of this repository, you will need to ensure you have:

* Pulumi installed and working
* Go (tested with Go 1.25.1) installed and working
* the AWS CLI installed and configured
* `yq` installed (if you want to use it to manage values in YAML files)
* `helm` installed
* `kubectl` installed
* `talosctl` installed

## Contents



## Instructions

These instructions assume you've already installed and configured Pulumi and all necessary dependencies and prerequisites outlined in the "Prerequisites" section. Please refer to the necessary documentation for each tool or program for information on installing or configuring it.

1. Clone this repository into a directory on your local computer.

1. Change into the directory where you cloned this repository.

1. Run `pulumi stack init` to create a new stack.

1. Run `pulumi config set aws:region <region-name>` to set the AWS region where the Pulumi program should create resources. Depending on the configuration of your AWS CLI, you may be able to omit this step.

1. Run `pulumi up` to instantiate the resources on AWS. (Optionally, you can run `pulumi preview` first to see exactly what will be created, but `pulumi up` will also provide a preview and an option to confirm.)

1. When Pulumi finishes running, get the Talos configuration file from the stack output:

    ```bash
    pulumi stack output talosconfig --show-secrets > talosconfig
    ```

    Similarly, retrieve the Kubeconfig needed to access the Talos cluster:

    ```bash
    pulumi stack output kubeconfig --show-secrets > taloskube
    ```

1. Use the retrieved Kubeconfig with Helm to install Cilium onto the Talos cluster. (Note that you must add the Cilium Helm repo before running this command.)

    ```bash
    KUBECONFIG=taloskube helm install cilium cilium/cilium --namespace kube-system -f values.yaml
    ```

    It may take a few minutes before Cilium is fully installed and running; wait for nodes to report "Ready" in the output of `kubectl get nodes` before proceeding.

1. Get the IP address of the Route Server Endpoint created by Pulumi:

    ```bash
    pulumi stack output rsEndpoint
    ```

1. Use the IP address from the previous step to update the Cilium BGP configuration:

    ```bash
    yq -i '.spec.bgpInstances[0].peers[0].peerAddress = "<address-from-previous-step>"' manifests/bgp-cluster.yaml
    ```

    Replace `<address-from-previous-step>` with the IP address of the Route Server Endpoint.

1. Apply the necessary configurations to Cilium:

    ```bash
    export KUBECONFIG=taloskube
    kubectl apply -f manifests/bgp-cluster.yaml
    kubectl apply -f manifests/bgp-advertisement.yaml
    kubectl apply -f manifests/bgp-peer.yaml
    kubectl apply -f manifests/lb-pool.yaml
    kubectl apply -f manifests/test-app.yaml
    ```

## Configuration Values

None. If you wish to create resources in a different AWS region than the default region for the AWS CLI, then use `pulumi config set aws:region <region>` to specify the region Pulumi should use.

## License

This content is licensed under the MIT License.
