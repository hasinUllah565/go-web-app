# Install Argo CD

## 1. Install Argo CD Using Manifests

```bash
kubectl create namespace argocd

kubectl apply -n argocd --server-side --force-conflicts -f https://raw.githubusercontent.com/argoproj/argo-cd/stable/manifests/install.yaml
```

## 2. Access the Argo CD UI (LoadBalancer Service)

Change the Argo CD server Service type to `LoadBalancer`:

**Linux:**
```bash
kubectl patch svc argocd-server -n argocd -p '{"spec": {"type": "LoadBalancer"}}'
```

**Windows (PowerShell):**
```powershell
kubectl patch svc argocd-server -n argocd -p '{\"spec\": {\"type\": \"LoadBalancer\"}}'
```

## 3. Get the LoadBalancer Service IP

```bash
kubectl get svc argocd-server -n argocd
```

To get only the external IP:

```bash
kubectl get svc argocd-server -n argocd -o=jsonpath='{.status.loadBalancer.ingress[0].ip}'
```

**Note:** A LoadBalancer IP is assigned only when your Kubernetes environment has a LoadBalancer implementation. In Minikube, you may need `minikube tunnel` to make it available.

---

## Definitions

**GitOps:** GitOps is a way of managing and deploying applications where Git acts as the single source of truth. The desired state of the infrastructure and applications is stored in a Git repository, and automation keeps the actual environment synchronized with that desired state.

**Argo CD:** Argo CD is a declarative GitOps continuous delivery tool for Kubernetes. It monitors Git repositories, compares the desired state stored in Git with the actual state of the Kubernetes cluster, and synchronizes the cluster to match the desired state.
