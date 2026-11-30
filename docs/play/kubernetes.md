---
description: Prepare a disposable local Kubernetes cluster and play Checkout on Call and Checkout Routing.
audience: players and contributors
status: current
---

# Kubernetes labs

**Checkout on Call** (missions 43–45) teaches Pod discovery, application logs,
and Deployment scaling. **Checkout Routing** (missions 46–47) starts with the
Pods behind a Service. In the boss mission, a release has left the Service
with an obsolete selector. Compare its selector with the Pods’ app labels and
restore both API Pods as ready backends.
Each mission starts in a fresh single-node kind cluster with its own checkout
namespace. Allow about a minute to prepare a stage or restart it.

## Local setup

Install kind v0.33.0, kubectl compatible with Kubernetes 1.35, and a local Docker
engine supporting platform-specific image export (Docker API 1.48 or newer).
Start the engine and preload the kind node and BusyBox fixture images.

```sh
docker pull kindest/node:v1.35.8@sha256:07b2536e30b803ed61d1677a79df6115f798ce64c80f9e22f6ed45afd09323c0
docker pull docker.io/library/busybox@sha256:73aaf090f3d85aa34ee199857f03fa3a95c8ede2ffd4cc2cdb5b94e566b11662
opsquest doctor
opsquest play --track kubernetes --world 1
```

The node image comes from the [kind v0.33.0 release](https://github.com/kubernetes-sigs/kind/releases/tag/v0.33.0).
Use `opsquest map --track kubernetes --ids` to see all five stages. Start Checkout Routing
with `opsquest play --track kubernetes --world 2` or jump to its boss with
`opsquest play --once 47`.

## Commands in the lab

| Command | Result |
| --- | --- |
| `kubectl get pods` | List Pod names and phases. Routing missions also show each Pod’s app label. |
| `kubectl get pods -l app=LABEL` | Select Pods with a fixture app label. The long flag is `--selector`. |
| `kubectl logs POD` | Read the last ten lines of a named fixture Pod, up to 1 KiB |
| `kubectl get deployments` | Compare desired and ready replica counts |
| `kubectl scale deployment/NAME --replicas=N` | Set a fixture Deployment to one, two, or three replicas |
| `kubectl get services` | In Checkout Routing, show the checkout Service and its current app selector |
| `kubectl set selector service/checkout app=LABEL` | In the repair mission, set the selector to a declared app label |

After a selector change, run `kubectl get services` to inspect the selector.
If endpoints are still updating, type `status` to recheck readiness. The repair completes when the controller publishes
exactly the expected ready Pods in the Service’s EndpointSlices.

Use `help kubectl` to recall the syntax. After scaling, run
`kubectl get deployments` to inspect replica counts. You can also type
`status` to finish the mission once the rollout is ready. Completion checks
read the current generation, desired count, and updated and ready replicas.

Quitting or restarting closes the cluster. If OpsQuest is forcibly killed,
starting another Kubernetes mission on the same local Docker endpoint retries
cleanup using the saved attempt identity. The shared image cache remains
available for later missions.
