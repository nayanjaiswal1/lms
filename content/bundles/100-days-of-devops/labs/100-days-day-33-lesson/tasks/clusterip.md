The Deployment `backend` runs two pods labelled `app=backend`, listening on port `8080`. Create a service named `backend-svc` of type ClusterIP that listens on port `80` and forwards to port `8080` of those pods.

Check that it found the pods: `kubectl get endpoints backend-svc` must list two addresses.
