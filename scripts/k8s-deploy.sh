#!/bin/bash
# Build and deploy to Kubernetes

set -e

REGISTRY="${REGISTRY:-your-registry}"
IMAGE_NAME="survival-server"
IMAGE_TAG="${IMAGE_TAG:-v1.0}"

echo "🔨 Building Docker image..."
docker build -t ${REGISTRY}/${IMAGE_NAME}:${IMAGE_TAG} -f docker/Dockerfile .

echo "📤 Pushing to registry..."
docker push ${REGISTRY}/${IMAGE_NAME}:${IMAGE_TAG}

echo "☸️  Updating Kubernetes manifests..."
sed -i "s|your-registry/survival-server:v1.0|${REGISTRY}/${IMAGE_NAME}:${IMAGE_TAG}|g" k8s/deployment.yaml

echo "🚀 Deploying to Kubernetes..."
kubectl apply -f k8s/deployment.yaml

echo "⏳ Waiting for deployment to be ready..."
kubectl rollout status statefulset/survival-server -n survival-game --timeout=5m

echo "✅ Deployment complete!"
echo ""
echo "Check status:"
echo "  kubectl get pods -n survival-game"
echo "  kubectl logs -f pod/survival-server-0 -n survival-game"
