#!/bin/bash
# Builds the fezzibank-webapp image used by the frontend services in the
# SPIRE Envoy tutorials, and optionally loads it into a kind or minikube
# cluster.
#
# Usage: build.sh [kind|minikube]

set -e

DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"

DOCKER_IMAGE="fezzibank-webapp"

echo "Building ${DOCKER_IMAGE}"
docker build --tag "${DOCKER_IMAGE}:latest" "${DIR}"

case $1 in
"minikube")
	echo "Loading image into minikube"
	minikube image load "${DOCKER_IMAGE}:latest";;
"kind")
	echo "Loading image into kind"
	kind load docker-image "${DOCKER_IMAGE}:latest";;
*)
	echo "Image built successfully";;
esac
