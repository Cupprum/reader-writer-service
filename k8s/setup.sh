#!/usr/bin/env bash

set -e
set -o pipefail


create_cluster() {
    echo "Creating kind cluster..."
    kind create cluster --config kind-config.yaml
    echo "Cluster created"
}

deploy_services() {
    echo "Deploying services..."

    echo "Building local Docker images..."
    docker build --build-arg APP_NAME=reader -t reader:local ../services
    docker build --build-arg APP_NAME=writer -t writer:local ../services

    echo "Loading images into kind cluster..."
    kind load docker-image localhost/reader:local
    kind load docker-image localhost/writer:local

    echo "Adding Helm repositories..."
    helm repo add bitnami https://charts.bitnami.com/bitnami
    helm repo add jaegertracing https://jaegertracing.github.io/helm-charts
    helm repo update

    echo "Deploying Redis..."
    helm upgrade --install redis bitnami/redis \
    --set architecture=standalone \
    --set auth.enabled=false

    echo "Deploying Jaeger..."
    helm upgrade --install jaeger jaegertracing/jaeger \
    --set provisionDataStore.cassandra=false \
    --set allInOne.enabled=true \
    --set storage.type=memory

    echo "Deploying custom Reader service..."
    helm upgrade --install reader ./service-chart -f ./values/reader.yaml

    echo "Deploying custom Writer service..."
    helm upgrade --install writer ./service-chart -f ./values/writer.yaml

    echo "Services deployed"
}

delete_services() {
    echo "Deleting Helm releases..."

    RELEASES=("reader" "writer" "jaeger" "redis")

    for RELEASE in "${RELEASES[@]}"; do
        if helm status $RELEASE >/dev/null 2>&1; then
            echo "Uninstalling $RELEASE..."
            helm uninstall $RELEASE
        else
            echo "Release '$RELEASE' not found, skipping."
        fi
    done

    echo "Services deleted"
}

delete_cluster() {
    echo "Deleting kind cluster..."
    kind delete cluster
    echo "Cluster deleted"
}

case "$1" in
    "install")
        create_cluster
        deploy_services
        ;;
    "delete")
        delete_services
        delete_cluster
        ;;
    *) 
        echo "Usage: $0 {install|delete}"
        exit 1 
        ;;
esac