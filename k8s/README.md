# Run the project in kubernetes

The kubernetes APIs are running on Kind cluster.

Services are installed into the cluster using helm.

Custom services are deployed using a custom helm chart.

## Creation and configuration of a cluster:

Run the: `./setup.sh install` bash script

## Deletion of cluster and services:

Run the: `./setup.sh delete` bash script

## Portforwarding services:

Reader service: `kubectl port-forward svc/reader 9000:9000`
Jaeger service: `kubectl port-forward svc/jaeger 16686:16686`