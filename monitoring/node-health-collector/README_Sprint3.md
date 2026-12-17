# Sprint 3 -- Kubernetes Pod Failure Detection and Self-Healing

## 1. Sprint overview

Sprint 3 implements the first self-healing capability in the ShopNest
Kubernetes Cluster Health Checker project.

In Sprint 1, we established Kubernetes API access and collected node and
Pod information. In Sprint 2, we exported health and resource metrics to
Prometheus and visualized them in Grafana. Sprint 3 builds on that
foundation: the collector now identifies selected unhealthy Pods and can
request their deletion so that a Kubernetes controller can create
replacements.

The goal is not to blindly restart every unhealthy Pod. Recovery is
deliberately restricted by namespace, failure reason, restart threshold,
controller ownership, cooldown, and Pod UID checks.

**Sprint 3 outcome:** the updated collector was built as image
`shop-nest/node-health-collector:v9`, deployed to the `shop-nest` Kind
cluster, and tested against a deliberately crashing Deployment in the
`shopnest` namespace. The collector requested deletion of the unhealthy
Pod, and its ReplicaSet created a replacement Pod.

------------------------------------------------------------------------

## 2. Why this sprint was needed

A monitoring system that only reports a failing Pod still leaves an
operator to investigate and respond manually. This sprint adds a
controlled recovery action for failure cases where Kubernetes can safely
recreate the Pod.

The implementation addresses these needs:

-   Detect common Pod and container failure conditions.
-   Distinguish a recoverable crash from other unhealthy conditions.
-   Avoid repeated or concurrent recovery attempts.
-   Avoid deleting Pods outside the configured application namespace.
-   Delete only the exact Pod instance that was inspected.
-   Record recovery decisions so that actions can be audited.
-   Verify that a controller such as a ReplicaSet recreates the deleted
    Pod.

### Important Kubernetes concept

Deleting a Pod is not the same as fixing its application. When a Pod is
managed by a Deployment, the Deployment creates a ReplicaSet, and the
ReplicaSet maintains the desired number of Pods. If one of those Pods is
deleted, the ReplicaSet normally creates a replacement.

That is the mechanism used in this sprint. The collector requests Pod
deletion; Kubernetes workload controllers perform the replacement.

------------------------------------------------------------------------

## 3. Scope and recovery policy

### 3.1 Conditions inspected

The Pod health inspection logic examines Pod-level state and container
status information.

  -----------------------------------------------------------------------
  Condition               Detection purpose       Automatic recovery
                                                  policy
  ----------------------- ----------------------- -----------------------
  `CrashLoopBackOff`      Container repeatedly    Eligible when the
                          fails and Kubernetes    restart threshold and
                          backs off restarting it other safety checks
                                                  pass

  Repeated container      Captures repeated       Classified as
  termination with reason failures when the       `CrashLoopBackOff` when
  `Error`                 container is observed   restart count is at
                          in a terminated state   least 3
                          rather than a waiting   
                          state                   

  `Failed` Pod phase      Detects a Pod that has  Eligible only when the
                          entered the Failed      Pod is owned by a
                          phase                   supported controller
                                                  and passes the recovery
                                                  checks

  `Evicted`               Detects a Pod evicted   Recognized as
                          by the kubelet,         unhealthy; recovery
                          commonly due to node    eligibility is subject
                          resource pressure       to the configured
                                                  recoverable-reason
                                                  policy

  Running but not Ready   Detects a Pod that is   Unhealthy, but not
                          running but failing     automatically deleted
                          readiness               by itself

  `OOMKilled`             Detects current or      Detected, but
                          previous container      deliberately excluded
                          termination due to an   from automatic deletion
                          out-of-memory kill      
  -----------------------------------------------------------------------

The exact set of automatically recoverable reasons is defined in
`internal/collector/recovery.go`. Detection and recovery eligibility are
separate decisions: a Pod can be unhealthy without being safe to delete
automatically.

### 3.2 Why OOMKilled is treated differently

An OOMKilled container may indicate that the workload needs a higher
memory limit, a lower memory demand, or an application-level memory fix.
Deleting the Pod without addressing the memory condition may simply
reproduce the failure.

For that reason, Sprint 3 detects OOMKilled and tests that it is not
automatically recoverable. This is a deliberate safety decision, not a
missing detection feature.

### 3.3 Namespace restriction

The running collector is configured to permit recovery only in the
`shopnest` namespace:

``` go
collector.NewRecoveryManager(
    clients,
    "shopnest",
    // remaining configured arguments
)
```

This prevents the recovery manager from deleting Pods in system and
monitoring namespaces during this project's test deployment.

The configured namespace is a safety boundary for this implementation.
Before using the collector in another environment, review and
deliberately change this setting.

### 3.4 Controller ownership

The collector inspects the Pod's controller owner. The current recovery
implementation supports these controller kinds:

-   ReplicaSet
-   StatefulSet
-   DaemonSet

A Deployment-created Pod is normally owned directly by a ReplicaSet, so
the ReplicaSet is the owner kind seen by the Pod.

Standalone Pods and unsupported controller kinds are not automatically
recovered. Deleting a standalone Pod does not guarantee that another Pod
will be created.

------------------------------------------------------------------------

## 4. Implementation: what changed and why

The implementation is separated into health inspection, recovery
orchestration, and Kubernetes API operations.

### 4.1 `internal/collector/pod_health.go`

**Purpose:** identify unhealthy Pod and container states.

The inspection logic:

-   Checks Pod phase and Pod reason, including `Failed` and `Evicted`.
-   Detects a Running Pod that is not Ready.
-   Inspects regular, init, and ephemeral container statuses.
-   Reads current waiting and termination states.
-   Reads `LastTerminationState` to catch a previous container
    termination.
-   Detects waiting reasons such as `CrashLoopBackOff`,
    `ImagePullBackOff`, `ErrImagePull`, and container
    configuration/creation errors.
-   Detects `OOMKilled` in current and previous termination states.
-   Counts container restarts.
-   Collects unhealthy reasons without duplicate entries.

**Why this mattered during testing:** the first live test showed only
`PodNotReady` in the collector's audit logs even though Kubernetes was
repeatedly restarting the container. `kubectl describe pod` showed the
container's current state as `Terminated`, reason `Error`, with a
restart count of 4. The JSONPath query for `state.waiting.reason`
returned no value because the container was not in a waiting state at
the instant it was inspected.

The detection logic was updated so that a terminated container with
reason `Error` and at least three restarts is also classified as
`CrashLoopBackOff`. Existing OOMKilled handling was preserved. Unit
tests caught a regression during this change; the termination checks
were corrected so OOMKilled continued to be detected and remained
excluded from automatic recovery.

### 4.2 `internal/collector/pod_collector.go`

**Purpose:** combine Kubernetes Pod data, resource metrics, and health
inspection into a Pod report.

The report includes information such as:

-   Namespace and Pod name.
-   CPU and memory usage and requests/limits.
-   CPU and memory utilization.
-   Readiness and Pod phase.
-   Whether the Pod is unhealthy and the reasons.
-   Restart count.
-   Controller owner kind and name.
-   Whether the Pod is a recovery candidate.
-   Pod UID.

**Why this mattered:** the recovery manager needs more than a
Ready/NotReady value. It needs the reason for the failure, the number of
restarts, the owning controller, and the exact Pod identity before it
can make a safe decision.

### 4.3 `internal/collector/recovery.go`

**Purpose:** decide whether an unhealthy Pod should be recovered and
coordinate the recovery attempt.

The recovery manager applies these checks:

1.  The Pod must be marked unhealthy and be a recovery candidate.
2.  Its namespace must match the configured allowed namespace.
3.  Pod name and UID must be available.
4.  The failure reason must be in the recoverable-reason allowlist.
5.  CrashLoopBackOff must meet the configured restart threshold (at
    least 3 restarts in the current implementation).
6.  The Pod must be owned by a supported controller.
7.  The controller identity is used to coordinate cooldown and
    in-progress checks.
8.  The Pod is fetched again immediately before deletion.
9.  The latest Pod UID, health, reason, and owner are checked again.
10. Only then is a deletion request sent to the Kubernetes API.

**Why re-fetch the Pod?** The Pod may have recovered, changed state, or
been replaced between collection and recovery. Rechecking reduces the
chance of acting on stale information.

**Why use cooldown and in-progress tracking?** The collector samples
periodically. Without these controls, it could repeatedly attempt the
same recovery or run overlapping recovery actions for the same
controller.

**Why restrict supported controllers?** A controller-managed Pod can
generally be recreated to maintain the desired replica count. Deleting a
standalone Pod does not provide the same replacement guarantee.

### 4.4 `internal/kubernetes/pods.go`

**Purpose:** provide Kubernetes Pod operations used by the collector and
recovery manager.

The `DeletePodIfUID` operation validates that namespace, name, and UID
are present, then sends a Pod deletion request with a Kubernetes UID
precondition.

The UID precondition ensures the delete request targets the same Pod
instance that was inspected. If a Pod with the same name has been
replaced with a different UID, the precondition prevents the request
from deleting that newer instance.

### 4.5 `internal/kubernetes/client.go`

The Kubernetes client wrapper uses interfaces for the Core and Metrics
clients. This allows unit tests to inject fake Kubernetes clients rather
than requiring a live cluster for every test.

The production constructor still creates the real Kubernetes clients.

### 4.6 RBAC and deployment configuration

The collector runs using the `node-health-collector` ServiceAccount in
the `monitoring` namespace.

The required permissions include reading Nodes, Pods, and metrics,
reading Events, and deleting Pods. The delete permission is necessary
for the recovery feature. Permissions were checked using
`kubectl auth can-i`.

The collector Deployment uses the ServiceAccount and exposes its metrics
endpoint on port `8081`.

------------------------------------------------------------------------

## 5. Tests added and validation performed

### 5.1 Unit tests

The following areas were tested:

  -----------------------------------------------------------------------
  Test area                           What it verifies
  ----------------------------------- -----------------------------------
  Pod health inspection               Detects unhealthy Pod and container
                                      states

  Current OOMKilled                   Detects OOMKilled in the current
                                      termination state

  Previous OOMKilled                  Detects OOMKilled in
                                      `LastTerminationState`

  OOMKilled recovery policy           Confirms OOMKilled is not
                                      automatically recoverable

  Evicted Pod                         Detects the Evicted condition

  Recovery namespace restriction      Skips recovery outside the allowed
                                      namespace

  Allowed namespace recovery          Allows an eligible Pod in the
                                      configured namespace to proceed

  Restart threshold                   Prevents recovery before the
                                      required restart count

  Cooldown                            Prevents repeated attempts during
                                      the cooldown interval

  Concurrent attempts                 Prevents overlapping recovery
                                      attempts

  Failed recovery                     Does not start a
                                      successful-recovery cooldown

  UID precondition                    Verifies the delete request
                                      includes the expected UID
                                      precondition

  Missing identity                    Rejects deletion when namespace,
                                      name, or UID is missing
  -----------------------------------------------------------------------

The Kubernetes fake-client test verifies that the UID precondition is
included in the delete request. It does not simulate the API server
enforcing that precondition against a concurrent Pod replacement; that
behavior is provided by Kubernetes.

### 5.2 Local build and test commands

Run these commands from the `monitoring/node-health-collector`
directory:

``` powershell
go build ./...
go test -count=1 ./internal/collector
go test -count=1 ./...
```

**Observed final result on 17 December 2026:**

``` text
?    .../cmd                 [no test files]
ok   .../internal/collector  0.344s
?    .../internal/exporter   [no test files]
ok   .../internal/kubernetes 0.287s
```

All packages with tests passed.

The race detector was not run successfully in the Windows environment
because enabling CGO required a C compiler (`gcc`) that was not
installed. This did not prevent the normal build and test suite from
passing.

------------------------------------------------------------------------

## 6. Build and deploy the updated collector

The collector was rebuilt after the container failure-detection change.

### 6.1 Build image

``` powershell
docker buildx build --builder desktop-linux --progress=plain --load -t shop-nest/node-health-collector:v9 .
```

The build was retried without `--no-cache` after an earlier BuildKit
connection error (`Unavailable` / `EOF`) during Go compilation. The
successful image was loaded into the local Docker image store.

### 6.2 Load image into the Kind cluster

``` powershell
kind load docker-image shop-nest/node-health-collector:v9 --name shop-nest
```

### 6.3 Update Deployment

``` powershell
kubectl set image deployment/node-health-collector node-health-collector=shop-nest/node-health-collector:v9 -n monitoring
kubectl rollout status deployment/node-health-collector -n monitoring
```

### 6.4 Verify Deployment

``` powershell
kubectl get deployment node-health-collector -n monitoring -o jsonpath="{.spec.template.spec.containers[0].image}"
kubectl get pods -n monitoring -l app=node-health-collector -o wide
kubectl logs deployment/node-health-collector -n monitoring --since=2m
```

**Observed deployment result:**

-   Image: `shop-nest/node-health-collector:v9`
-   Desired replicas: 1
-   Updated replicas: 1
-   Available replicas: 1
-   Collector Pod: Running
-   Restarts: 0

The Deployment reported `NewReplicaSetAvailable` and
`MinimumReplicasAvailable`.

------------------------------------------------------------------------

## 7. Live recovery integration test in Kind

A controlled failure was created in the `shopnest` namespace. The test
container deliberately exits with status 1. This is a test workload, not
a production application.

### 7.1 Create the test Deployment

``` powershell
@'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: recovery-test
  namespace: shopnest
spec:
  replicas: 1
  selector:
    matchLabels:
      app: recovery-test
  template:
    metadata:
      labels:
        app: recovery-test
    spec:
      containers:
      - name: crash-container
        image: busybox:1.36
        command: ["/bin/sh", "-c", "exit 1"]
'@ | kubectl apply -f -
```

The Deployment creates a Pod managed by a ReplicaSet. The container
exits immediately, causing Kubernetes to restart it and eventually apply
CrashLoopBackOff backoff behavior.

### 7.2 Observe the failure

``` powershell
kubectl get pods -n shopnest -w
```

Inspect the Pod when needed:

``` powershell
kubectl describe pod <pod-name> -n shopnest
```

During the first test, the collector initially recorded only
`PodNotReady`. The Pod description showed:

-   Container state: `Terminated`
-   Termination reason: `Error`
-   Exit code: `1`
-   Restart count: 4
-   BackOff events from the kubelet

This evidence led to the detection correction described in Section 4.1.

### 7.3 Inspect recovery audit logs

``` powershell
kubectl logs deployment/node-health-collector -n monitoring --since=5m |
    Select-String "RECOVERY AUDIT"
```

The successful v9 test produced this audit entry:

``` text
RECOVERY AUDIT: deletion requested
namespace=shopnest
pod=recovery-test-8bdff674c-mc66x
uid=9206c34b-6bf3-4dc3-813b-47d7299d52cf
reasons=[CrashLoopBackOff PodNotReady]
owner=ReplicaSet/recovery-test-8bdff674c
```

This is the key evidence that the recovery manager approved the Pod and
that the Kubernetes API accepted the deletion request.

Other audit entries included expected safety decisions, such as:

-   `skipped namespace not allowed` for Pods outside `shopnest`.
-   `skipped restart threshold not reached` before the restart threshold
    was met.
-   `skipped no recoverable reason` when the collector observed only
    `PodNotReady`.

These skip messages demonstrate that recovery is conditional rather than
indiscriminate.

### 7.4 Verify replacement

After the deletion request, the Pod name changed:

``` text
Old Pod: recovery-test-8bdff674c-mc66x
New Pod: recovery-test-8bdff674c-g59bs
```

The new Pod was created by the same ReplicaSet. This confirms that
Kubernetes replaced the deleted Pod to maintain the Deployment's desired
replica count.

The replacement Pod also entered a failure state because the test
command deliberately exits with status 1. This is expected: the
collector demonstrated Pod replacement, not application repair. The
recovery cooldown also prevents immediate repeated recovery attempts for
the same controller.

### 7.5 Clean up the test workload

After collecting the evidence, the test Deployment was deleted:

``` powershell
kubectl delete deployment recovery-test -n shopnest
```

Final verification:

``` powershell
kubectl get pods -n shopnest
```

Observed result:

``` text
No resources found in shopnest namespace.
```

The test workload was cleaned up; the namespace itself was retained.

------------------------------------------------------------------------

## 8. Architecture and end-to-end flow

``` text
Kubernetes API
     |
     v
Pod Collector
     |
     v
Pod Health Inspection
     |
     v
Unhealthy Pod Report
     |
     v
Recovery Manager
     |
     +--> Allowed namespace?
     |
     +--> Recoverable reason?
     |
     +--> Restart threshold met?
     |
     +--> Supported controller?
     |
     +--> Cooldown / in-progress check?
     |
     +--> Re-fetch Pod and validate UID?
     |
     v
Delete Pod with UID precondition
     |
     v
Kubernetes ReplicaSet / StatefulSet / DaemonSet
     |
     v
Replacement Pod created
     |
     v
Recovery audit log
```

The flow separates observation from action. The collector gathers state,
the health inspector classifies it, and the recovery manager applies
safety policy before making a Kubernetes API request.

------------------------------------------------------------------------

## 9. Useful operational commands

Run these from PowerShell.

### Check collector status

``` powershell
kubectl get deployment node-health-collector -n monitoring
kubectl get pods -n monitoring -l app=node-health-collector
```

### Check collector logs

``` powershell
kubectl logs deployment/node-health-collector -n monitoring --since=10m
```

### Filter recovery audit logs

``` powershell
kubectl logs deployment/node-health-collector -n monitoring --since=10m |
    Select-String "RECOVERY AUDIT"
```

### Check ServiceAccount permissions

``` powershell
kubectl auth can-i get pods --as=system:serviceaccount:monitoring:node-health-collector -n shopnest
kubectl auth can-i delete pods --as=system:serviceaccount:monitoring:node-health-collector -n shopnest
kubectl auth can-i list nodes --as=system:serviceaccount:monitoring:node-health-collector
```

### Check deployed image

``` powershell
kubectl get deployment node-health-collector -n monitoring -o jsonpath="{.spec.template.spec.containers[0].image}"
```

------------------------------------------------------------------------

## 10. Limitations and follow-up work

Sprint 3 provides a tested recovery path, but it is not a universal
Kubernetes auto-healing solution.

1.  **Application defects are not fixed by Pod replacement.** If the
    application always exits, the replacement will fail too. The live
    test intentionally demonstrated this.
2.  **OOMKilled is detected but not automatically recovered.** Resource
    tuning or application investigation is needed.
3.  **Only configured namespaces are eligible.** The current allowed
    namespace is `shopnest`.
4.  **Only supported controller kinds are eligible.** Standalone Pods
    and unsupported owner kinds are intentionally excluded.
5.  **Evicted detection is unit-tested; live Evicted-Pod recovery has
    not yet been demonstrated.** A separate controlled integration test
    can be added if required.
6.  **Node remediation is not implemented in this sprint.** Node scaling
    and broader resource management belong to later project work.
7.  **The race detector was not completed on the Windows workstation**
    because a C compiler was unavailable. Normal Go build and tests
    passed.
8.  **Cooldown is an in-memory control.** It resets when the collector
    process restarts. A persistent recovery history would be a future
    enhancement if cross-restart cooldown enforcement is required.

------------------------------------------------------------------------

## 11. Sprint 3 completion summary

### Completed and verified

-   [x] Pod health inspection for relevant Pod and container states.
-   [x] CrashLoopBackOff classification, including repeated terminated
    `Error` state.
-   [x] OOMKilled and Evicted detection logic.
-   [x] Separation of unhealthy detection from recovery eligibility.
-   [x] Recovery namespace restriction.
-   [x] Restart threshold enforcement.
-   [x] Supported-controller checks.
-   [x] Cooldown and in-progress protection.
-   [x] Re-fetch and revalidation before deletion.
-   [x] UID-preconditioned Pod deletion.
-   [x] Unit tests for health, recovery policy, cooldown, concurrency,
    and Kubernetes delete arguments.
-   [x] Full Go test suite passed.
-   [x] Updated image v9 deployed successfully to Kind.
-   [x] Live CrashLoopBackOff recovery test passed: deletion requested
    and replacement Pod observed.
-   [x] Test Deployment removed and namespace verified empty.

### Completion statement

Sprint 3's core Pod failure-detection and controller-based recovery
workflow has been implemented and validated in the local Kind cluster.
The integration test confirmed that the collector detected a repeatedly
crashing Pod in the permitted namespace, requested deletion with its Pod
identity, and Kubernetes recreated a replacement through the owning
ReplicaSet.

Evicted-Pod live recovery, broader controller coverage, persistent
recovery history, and node-level remediation remain follow-up items
rather than claims of completed integration testing.

------------------------------------------------------------------------

## 12. Relationship to the next sprint

Sprint 4 builds on the metrics and health data established in Sprints 1
and 2 and the recovery workflow from Sprint 3. Its focus is resource
optimization and scaling, including Horizontal Pod Autoscaler (HPA),
CPU/memory-driven scaling, controlled load testing, and
scale-up/scale-down verification.

Do not treat Pod deletion/replacement as a substitute for HPA. Pod
recovery restores a failed replica; HPA changes the desired replica
count in response to resource metrics.
