---
kind: quiz
id_key: 100-days/revision-7/quiz
course: 100-days-of-devops
section: revision-7
section_title: Revision & Test 7
section_position: 42
title: "Test 7: Pods, Deployments, Services, configuration and labels"
position: 1
estimated_minutes: 15
source:
  - original
pass_percentage: 70
duration_minutes: 20
questions:
  - id_key: q1
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A container sets a memory limit of 256Mi and its process grows past it. What happens?"
    options:
      - text: "The container is killed (OOMKilled) and restarted according to the restart policy"
        correct: true
      - text: "The container is throttled to a slower speed"
      - text: "The pod is moved to a bigger node"
      - text: "Nothing, limits are advisory"
    explanation: "Memory cannot be throttled. Going over the limit makes the kernel kill the process, while cpu over the limit is only slowed down."
  - id_key: q2
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "You change only `spec.replicas` of a Deployment from 3 to 5. Which statement is true?"
    options:
      - text: "No new revision and no new ReplicaSet is created; the existing ReplicaSet is scaled"
        correct: true
      - text: "A new revision is created and the old pods are replaced"
      - text: "The Deployment is paused"
      - text: "All pods restart one by one"
    explanation: "Revisions track the pod template. Scaling changes the count of the current ReplicaSet and leaves the template alone."
  - id_key: q3
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A new version is rolled out and its pods start but crash on every request. There is no readiness probe. Why does the rollout still finish?"
    options:
      - text: "Without a readiness probe a pod counts as ready as soon as its containers start, so the rollout proceeds"
        correct: true
      - text: "Kubernetes ignores crashes during a rollout"
        correct: false
      - text: "Rollouts always finish after 10 minutes"
      - text: "The old ReplicaSet is never scaled down"
    explanation: "Readiness is how a rolling update decides it is safe to continue. A probe that checks the application is what stops a bad version early."
  - id_key: q4
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A service has port 80 and targetPort 8080. Pods are ready, endpoints are listed, but connections are refused. What do you check?"
    options:
      - text: "Whether the container really listens on 8080"
        correct: true
      - text: "The service type"
      - text: "The namespace label"
      - text: "The ConfigMap size"
    explanation: "Endpoints prove the selector works. A refused connection to a listed endpoint means nothing listens on the targetPort."
  - id_key: q5
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "An app reads its log level from an environment variable fed by a ConfigMap. You update the ConfigMap. How do you get the app to use the new value?"
    options:
      - text: "Restart or replace the pods, for example with `kubectl rollout restart`, because variables are fixed at container start"
        correct: true
      - text: "Wait, Kubernetes updates the variable in a few seconds"
      - text: "Delete the Secret"
      - text: "Relabel the pod"
    explanation: "Only files from mounted ConfigMaps are refreshed in place. Environment variables need a new container."
  - id_key: q6
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "You need one pod out of a Deployment for debugging, without losing capacity and without deleting it. What is the standard trick?"
    options:
      - text: "Change its label so it no longer matches the selector; the ReplicaSet creates a replacement and the old pod stays for inspection"
        correct: true
      - text: "Scale the Deployment to zero"
      - text: "Delete the ReplicaSet"
      - text: "Add an annotation"
    explanation: "Ownership is by label selector, so a relabelled pod is released while a new one takes its place. Remember to delete the pod when you are done."
  - id_key: q7
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A namespace has a quota of 10 pods and one more pod is created. What happens?"
    options:
      - text: "The API server refuses the creation with an `exceeded quota` error"
        correct: true
      - text: "The pod is created and stays Pending"
      - text: "An older pod is evicted"
      - text: "The quota is raised automatically"
    explanation: "Quota is enforced at admission: the request fails and nothing is created."
  - id_key: q8
    type: subjective
    difficulty: advanced
    points: 4
    prompt: >-
      Scenario: you deploy a web application that needs a database password, a log level and a configuration file. After a release the site returns errors for some users, and the new pods look fine in `kubectl get pods`. Describe how you would package and run the application (Deployment, replicas, resources and QoS, rolling update settings, configuration and secrets and how pods get them), how clients reach it (service type, ports, endpoints) and how you would debug and recover from the bad release (commands, what each one tells you, rollback). Mention labels, namespaces and quotas where they help.
    multiple: false
    options: []
    explanation: "A strong answer covers: a Deployment with several replicas, requests and limits chosen so the QoS class fits (Guaranteed or Burstable for production), a rolling update with maxUnavailable 0 and a readiness probe so bad pods never count as ready, a ConfigMap for the log level and file (mounted as a volume, or env plus a checksum annotation or rollout restart for changes) and a Secret for the password (mounted file, RBAC, encryption at rest, not in git); a ClusterIP service with port and targetPort and an Ingress or LoadBalancer for outside traffic, endpoints checked with kubectl get endpoints; debugging with rollout status and history, get pods --show-labels, describe, events and logs, comparing selector and labels, checking readiness; recovery with rollout undo (to a known revision) and then fixing forward; namespaces per environment with quotas and a LimitRange. Extra credit for pulling one pod out with a label change for inspection."
---
