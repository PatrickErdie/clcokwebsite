# Clock Website

A project to help me learn kubernetes and how to host to external ip

# Prerecrrusites 

1. Have Kubernetes and Docker install
2. Install Minikube (make sure it has kubectl)

# Run

1. Copy repo
2. Add 127.0.0.1 clock.com to Windows/system32/drivers/etc/hosts (Use Notepad as admin on windows)
3. run kubectl apply -f ./k8s/deployment.yaml in this folder
4. run minikube start
5. run minikube addons enable ingress
6. run minikube tunnel
7. open clock.com on browser