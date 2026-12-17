# ShopNest Capstone --- Kubernetes Cluster Health Checker & Auto-Healing

## Sprint 1 and Sprint 2 Implementation Documentation

**Repository:** https://github.com/SakarayAnilKumar/shop-nest-capstone\
**Component:** `monitoring/node-health-collector`\
**Implementation language:** Go\
**Local Kubernetes environment:** Kind\
**Monitoring stack:** Prometheus, Grafana, Alertmanager\
**Documentation status:** Sprint 1 and Sprint 2 implementation record

------------------------------------------------------------------------

## 1. Project overview

The ShopNest capstone project aims to reduce manual Kubernetes
monitoring and troubleshooting by building a cluster health checker and,
in later sprints, automated recovery capabilities.

The overall project goals are to:

1.  Monitor Kubernetes node health and pod status.
2.  Collect CPU and memory utilization information.
3.  Detect unhealthy or failed workloads.
4.  Introduce automated recovery actions for selected pod failures.
5.  Generate alerts for critical conditions.
6.  Visualize current cluster health and monitoring information.
7.  Maintain logs of automated recovery actions.

This README documents the work completed during **Sprint 1 (foundation
and Kubernetes integration)** and **Sprint 2 (monitoring, metrics,
dashboards, and alert-rule validation)**.

> Scope note: Sprint 1 and Sprint 2 establish the monitoring foundation.
> Automated pod recovery, scaling, external Slack/Teams notifications,
> and a dedicated self-healing audit workflow are later-sprint
> activities and should not be considered completed by this document.

------------------------------------------------------------------------

## 2. Environment and tools

  -----------------------------------------------------------------------
  Component                           Purpose
  ----------------------------------- -----------------------------------
  Go                                  Implements the Kubernetes health
                                      collector and Prometheus exporter

  Kind                                Runs a local multi-node Kubernetes
                                      cluster

  kubectl                             Inspects and manages Kubernetes
                                      resources

  Kubernetes client-go                Allows the Go application to
                                      communicate with the Kubernetes API

  Kubernetes Metrics Server           Supplies node and pod CPU/memory
                                      usage metrics

  Docker                              Builds the collector container
                                      image

  Prometheus                          Scrapes, stores, and evaluates
                                      metrics and alert rules

  Grafana                             Displays metrics in dashboards

  Alertmanager                        Receives and manages firing alerts

  Helm                                Installs and configures Prometheus
                                      and Grafana
  -----------------------------------------------------------------------

### Local environment

The work was carried out on Windows using PowerShell.

Project working directory:

``` powershell
cd C:\Users\sakar\OneDrive\Desktop\Capstoneproject\shop-nest-capstone\monitoring\node-health-collector
```

Kind cluster:

``` text
Cluster: shop-nest
Context: kind-shop-nest
```

Kind nodes observed during implementation:

``` text
shop-nest-control-plane
shop-nest-worker
shop-nest-worker2
```

All three nodes were verified as `Ready`.

### Important local ports

  Service                         Local port Access
  ----------------------------- ------------ ---------------------------------
  Prometheus                            9090 `http://localhost:9090`
  Grafana                               3000 `http://localhost:3000`
  Alertmanager                          9093 `http://localhost:9093`
  Collector test port-forward           8082 `http://localhost:8082/metrics`
  Jenkins (already in use)              8080 Left unchanged

The collector application listens on port `8081` inside its container
and Kubernetes Service. Port `8082` was used on the Windows host for a
local port-forward test. Jenkins' port `8080` was deliberately not
reused.

------------------------------------------------------------------------

# 3. Sprint 1 --- Foundation and Kubernetes integration

## Sprint 1 objective

Sprint 1 established the project structure, local Kubernetes
environment, API access, initial node/pod collection capability, and
containerization/deployment foundation.

The key question addressed in this sprint was:

**Can our Go application connect to the Kubernetes cluster and retrieve
the information needed to assess cluster health?**

## 3.1 Repository and project structure

The collector was developed under:

``` text
monitoring/node-health-collector/
```

The resulting structure includes:

``` text
node-health-collector/
├── Dockerfile
├── go.mod
├── go.sum
├── README.md
├── cmd/
│   └── main.go
├── internal/
│   ├── collector/
│   │   ├── health.go
│   │   ├── health_test.go
│   │   ├── node_collector.go
│   │   ├── pod_collector.go
│   │   ├── utilization.go
│   │   └── utilization_test.go
│   ├── exporter/
│   │   └── exporter.go
│   └── kubernetes/
│       ├── client.go
│       ├── nodes.go
│       └── pods.go
└── k8s/
    ├── job.yaml
    ├── namespace.yaml
    ├── rbac.yaml
    ├── deployment.yaml
    └── service.yaml
```

Some files were added as the implementation evolved. The `cmd` directory
contains the application entry point; `internal/collector` contains
collection and evaluation logic; `internal/kubernetes` contains
Kubernetes client and resource access code; and `internal/exporter`
exposes metrics for Prometheus.

**Why this step was necessary**

A clear structure separates Kubernetes API access, health evaluation,
metrics export, and application startup. This makes the code easier to
test and extend when self-healing actions are introduced in a later
sprint.

## 3.2 Go module and dependencies

The module is:

``` go
module github.com/SakarayAnilKumar/shop-nest-capstone/monitoring/node-health-collector

go 1.27.3

require (
    github.com/prometheus/client_golang v1.25.0
    k8s.io/api v0.37.2
    k8s.io/apimachinery v0.37.2
    k8s.io/client-go v0.37.2
    k8s.io/metrics v0.37.2
)
```

The dependencies provide:

-   `client-go`: Kubernetes API communication.
-   `k8s.io/api` and `k8s.io/apimachinery`: Kubernetes resource types
    and API utilities.
-   `k8s.io/metrics`: access to Kubernetes resource metrics.
-   `prometheus/client_golang`: Prometheus metric registration and
    exposition.

Dependency management and compilation were validated with Go tooling.

``` powershell
go mod tidy
go build ./cmd
```

**Why this step was necessary**

The Go module defines the application identity and pins the libraries
required to communicate with Kubernetes and expose metrics. A
reproducible dependency definition is also required for container builds
and future CI/CD automation.

## 3.3 Kind cluster setup and verification

Kind was selected as the local Kubernetes environment rather than
Minikube.

Verify the active context:

``` powershell
kubectl config current-context
```

Expected context:

``` text
kind-shop-nest
```

Inspect the nodes:

``` powershell
kubectl get nodes -o wide
```

The cluster used during implementation had three nodes:

-   `shop-nest-control-plane`
-   `shop-nest-worker`
-   `shop-nest-worker2`

All were verified in `Ready` status.

**Why this step was necessary**

The project needs a Kubernetes environment in which node and pod health
can be observed and recovery scenarios can eventually be tested. A
multi-node Kind cluster provides a local, repeatable environment without
requiring a managed cloud Kubernetes service.

## 3.4 Kubernetes API client

The application initializes Kubernetes clients using the code under:

``` text
internal/kubernetes/client.go
```

The application uses Kubernetes client libraries to access cluster
resources. The collector is designed to use the in-cluster configuration
when deployed in Kubernetes and the local kubeconfig when run from the
developer environment, as implemented by the client initialization code.

The application startup is under:

``` text
cmd/main.go
```

The main program initializes the clients and then creates node and pod
collectors.

A successful local run produced messages similar to:

``` text
Starting Node Health Collector...
Connected to Kubernetes successfully!
```

Run the collector locally:

``` powershell
go run ./cmd
```

**Why this step was necessary**

The Kubernetes API is the source of truth for node and pod state.
Establishing API connectivity is the foundation for monitoring and later
recovery operations.

## 3.5 Node information collection

The node collector retrieves information including:

-   Node name.
-   Node readiness/status.
-   CPU capacity.
-   Memory capacity.
-   CPU usage.
-   Memory usage.
-   CPU utilization percentage.
-   Memory utilization percentage.
-   CPU health evaluation.
-   Memory health evaluation.
-   Whether metrics are available.

The implementation is primarily in:

``` text
internal/kubernetes/nodes.go
internal/collector/node_collector.go
internal/collector/utilization.go
internal/collector/health.go
```

The collector uses Kubernetes node information for capacity and
readiness and the Kubernetes Metrics API for current resource usage.

**Why this step was necessary**

Node readiness and resource pressure are important signals of cluster
health. Collecting both capacity and actual usage allows the application
to calculate utilization and identify nodes approaching configured
thresholds.

## 3.6 Metrics Server installation and validation

Kubernetes node and pod resource usage was obtained through Metrics
Server.

Validation commands:

``` powershell
kubectl get pods -A | Select-String metrics-server
kubectl get apiservices v1beta1.metrics.k8s.io
kubectl top nodes
kubectl top pods -A
```

The Metrics API was verified as available, and `kubectl top` returned
resource usage.

### Kind TLS note

During setup, Metrics Server initially reported kubelet certificate
verification errors similar to:

``` text
x509: cannot validate certificate for <node-ip>
because it doesn't contain any IP SANs
```

For the local Kind development environment, the kubelet insecure TLS
option was used to work around the certificate issue.

> Security note: `--kubelet-insecure-tls` disables kubelet certificate
> verification. It is a local development workaround, not a production
> configuration. A production cluster should use valid kubelet
> certificates and proper certificate verification.

**Why this step was necessary**

Kubernetes resource specifications provide capacity and requests/limits,
but live CPU and memory consumption requires a metrics source. Metrics
Server makes current resource usage available through the Kubernetes
Metrics API.

## 3.7 Pod information and resource collection

The pod collector retrieves pod-level information, including:

-   Namespace and pod name.
-   Pod phase and readiness.
-   CPU and memory usage.
-   CPU and memory requests.
-   CPU and memory limits.
-   Utilization relative to requests or limits, where configured.

Relevant source files:

``` text
internal/kubernetes/pods.go
internal/collector/pod_collector.go
```

Pod requests and limits are not always defined. The collector therefore
needs to handle missing resource configuration rather than assuming
every container has both values.

**Why this step was necessary**

A node can be healthy while an individual workload is not. Pod-level
status and resource data are needed to identify failed, unready, or
resource-constrained workloads and to support later self-healing
decisions.

## 3.8 Health evaluation and thresholds

The collector evaluates CPU and memory utilization against configured
thresholds.

The threshold behavior was tested with examples including:

  Resource        Warning example   Critical example
  ------------- ----------------- ------------------
  Node CPU                    75%                90%
  Node memory                 80%                95%

These values are health-evaluation thresholds used by the collector and
are distinct from the Prometheus alert expressions configured in Sprint
2.

Tests were added for health evaluation and utilization calculations:

``` text
internal/collector/health_test.go
internal/collector/utilization_test.go
```

Run tests:

``` powershell
go test ./...
```

**Why this step was necessary**

Raw percentages alone do not communicate whether a resource is healthy.
Threshold-based evaluation converts measurements into actionable health
states and provides a foundation for alerting and recovery decisions.

## 3.9 Docker image creation

A multi-stage Dockerfile was created to compile the Go application in a
builder image and run the compiled binary in a smaller runtime image.

The Dockerfile uses:

-   A Go Alpine builder stage.
-   Dependency download before source compilation.
-   A static Linux binary build.
-   A smaller Alpine runtime image.
-   CA certificates.
-   A non-root runtime user.

Build the image (use the version/tag currently selected for your
environment):

``` powershell
docker build -t shop-nest/node-health-collector:v3 .
```

**Why this step was necessary**

Containerizing the collector makes it deployable as a Kubernetes
workload and avoids depending on a Go installation inside the cluster. A
multi-stage build reduces the runtime image contents, while a non-root
user improves container security.

## 3.10 Kubernetes manifests and deployment

The Kubernetes resources are maintained under:

``` text
k8s/
```

The project includes manifests for:

-   Namespace.
-   RBAC permissions.
-   Deployment.
-   Service.
-   Job.

The collector was deployed into the `monitoring` namespace. Its Service
exposes port `8081`.

Inspect the resources:

``` powershell
kubectl get pods -n monitoring
kubectl get deployments -n monitoring
kubectl get services -n monitoring
```

The deployed collector was verified as running with one ready replica.

A port-forward was used to verify its metrics endpoint from the host:

``` powershell
kubectl port-forward -n monitoring svc/node-health-collector 8082:8081
```

In another PowerShell terminal:

``` powershell
Invoke-WebRequest http://localhost:8082/metrics
```

The endpoint returned Prometheus-formatted metrics.

**Why this step was necessary**

A Kubernetes Deployment keeps the collector running as a managed
workload. The Service provides a stable in-cluster endpoint that
Prometheus can scrape even if the collector Pod is recreated.

## 3.11 Sprint 1 verification

The following checks were completed during the foundation work:

``` powershell
kubectl get nodes
kubectl top nodes
kubectl top pods -A
go test ./...
go build ./cmd
go run ./cmd
kubectl get pods -n monitoring
```

The Go test suite passed. The collector connected to Kubernetes and
produced node/pod health information. The containerized collector was
deployed to Kind and its metrics endpoint was reachable.

### Sprint 1 outcome

Sprint 1 established:

-   A working Go project structure.
-   Kubernetes API connectivity.
-   Node and pod collection logic.
-   Metrics Server integration.
-   Health and utilization evaluation.
-   Unit tests for core calculations.
-   Docker image creation.
-   Kubernetes deployment resources and a running collector.

------------------------------------------------------------------------

# 4. Sprint 2 --- Monitoring, Prometheus, Grafana, and alert rules

## Sprint 2 objective

Sprint 2 extended the collector into an observable monitoring system.

The key question addressed in this sprint was:

**Can we continuously collect cluster health metrics, visualize them,
and generate alerts when configured conditions are met?**

## 4.1 Prometheus metrics exporter

The collector exposes metrics through its HTTP `/metrics` endpoint using
the Prometheus Go client library.

The exporter implementation is under:

``` text
internal/exporter/exporter.go
```

The collector Service exposes port `8081`.

The metrics endpoint was tested with:

``` powershell
kubectl port-forward -n monitoring svc/node-health-collector 8082:8081
```

Then:

``` powershell
Invoke-WebRequest http://localhost:8082/metrics
```

**Why this step was necessary**

Prometheus collects metrics by scraping HTTP endpoints. Exposing
collector measurements in Prometheus format allows the monitoring
platform to store, query, graph, and evaluate them.

## 4.2 Node metrics exposed

The following custom node metrics were queried successfully in
Prometheus:

  --------------------------------------------------------------------------------
  Metric                                       Meaning
  -------------------------------------------- -----------------------------------
  `shopnest_node_cpu_utilization_percent`      Node CPU utilization percentage

  `shopnest_node_memory_utilization_percent`   Node memory utilization percentage

  `shopnest_node_health_status`                Node CPU/memory health evaluation

  `shopnest_node_ready`                        Node readiness state
  --------------------------------------------------------------------------------

For `shopnest_node_ready`, a value of `1` indicates Ready and `0`
indicates not Ready.

The health-status metric uses labels to distinguish the resource/health
dimension and represents healthy state with value `1` in the observed
output.

Example PromQL queries:

``` promql
shopnest_node_cpu_utilization_percent
```

``` promql
shopnest_node_memory_utilization_percent
```

``` promql
shopnest_node_health_status
```

``` promql
shopnest_node_ready
```

The queries returned series for the three Kind nodes.

**Why this step was necessary**

Node metrics provide visibility into cluster capacity, resource
utilization, and node availability. Prometheus time-series storage also
makes it possible to inspect changes over time.

## 4.3 Pod metrics exposed

The collector exposed pod resource metrics, including:

``` text
shopnest_pod_cpu_usage_millicores
shopnest_pod_cpu_request_millicores
shopnest_pod_cpu_limit_millicores
shopnest_pod_cpu_request_utilization_percent
shopnest_pod_cpu_limit_utilization_percent
shopnest_pod_memory_usage_bytes
shopnest_pod_memory_request_bytes
shopnest_pod_memory_limit_bytes
shopnest_pod_memory_request_utilization_percent
shopnest_pod_memory_limit_utilization_percent
shopnest_pod_health_status
```

Pod readiness and phase metrics were also added:

``` text
shopnest_pod_ready
shopnest_pod_phase
```

The readiness metric identifies whether a pod is ready. The phase metric
is represented as a one-hot series by phase, with a `phase` label.

Example queries:

``` promql
shopnest_pod_ready
```

``` promql
shopnest_pod_phase
```

``` promql
shopnest_pod_cpu_usage_millicores
```

``` promql
shopnest_pod_memory_usage_bytes
```

The readiness query returned 23 pod series in the observed test. The
phase query returned 115 series, corresponding to 23 pods across five
Kubernetes pod phases. A completed Job pod appeared as `Succeeded`, not
`Running`; this confirmed that completed workloads were represented
separately from active pods.

**Why this step was necessary**

Pod-level metrics help distinguish workload problems from node problems.
Readiness and phase metrics are particularly important for detecting
workloads that are not serving traffic or have entered a failed state.

## 4.4 Prometheus installation using Helm

Prometheus was installed with the Prometheus Community Helm chart.

Observed release details:

``` text
Release: prometheus
Namespace: monitoring
Chart: prometheus-31.2.0
Application version: v3.17.0
```

Prometheus components were checked with:

``` powershell
kubectl get pods -n monitoring
kubectl get services -n monitoring
```

The Prometheus server Service was:

``` text
prometheus-server
```

Prometheus UI access:

``` powershell
kubectl port-forward -n monitoring svc/prometheus-server 9090:80
```

Open:

``` text
http://localhost:9090
```

**Why this step was necessary**

Prometheus provides metric scraping, time-series storage, PromQL
queries, and alert-rule evaluation. Helm makes the installation and
configuration repeatable.

## 4.5 Configure Prometheus to scrape the Go collector

The Prometheus Helm values included a scrape configuration for the
collector:

``` yaml
scrapeConfigs:
  node-health-collector:
    enabled: true
    job_name: node-health-collector
    scrape_interval: 15s
    static_configs:
      - targets:
          - node-health-collector.monitoring.svc.cluster.local:8081
```

The target is the Kubernetes Service DNS name, so Prometheus can reach
the collector inside the cluster.

The Prometheus Targets page was checked at:

``` text
http://localhost:9090/targets
```

The collector target showed:

``` text
job: node-health-collector
state: UP
```

The scrape endpoint was:

``` text
http://node-health-collector.monitoring.svc.cluster.local:8081/metrics
```

**Why this step was necessary**

Installing Prometheus alone does not automatically make it collect
custom application metrics. The scrape job tells Prometheus where the
collector endpoint is and how often to request metrics.

## 4.6 Verify metrics with PromQL

The following PromQL queries were run in the Prometheus Graph page:

``` promql
shopnest_node_cpu_utilization_percent
```

``` promql
shopnest_node_memory_utilization_percent
```

``` promql
shopnest_node_health_status
```

``` promql
shopnest_node_ready
```

``` promql
shopnest_pod_ready
```

``` promql
shopnest_pod_phase
```

``` promql
shopnest_pod_cpu_usage_millicores
```

``` promql
shopnest_pod_memory_usage_bytes
```

The node queries returned metrics for the three Kind nodes. Pod queries
returned workload-level series. The collector target remained `UP`.

**Why this step was necessary**

A successful Helm installation or running Pod does not prove that useful
metrics are being collected. PromQL queries verify that the scrape path
and exporter are working and that the expected time series exist.

## 4.7 Grafana installation and Prometheus data source

Grafana was installed using Helm in the `monitoring` namespace.

Observed release details:

``` text
Release: grafana
Namespace: monitoring
Chart: grafana-10.5.15
Application version: 12.3.1
```

The Grafana Service was accessed using:

``` powershell
kubectl port-forward -n monitoring svc/grafana 3000:80
```

Open:

``` text
http://localhost:3000
```

The Prometheus data source URL configured in Grafana was:

``` text
http://prometheus-server.monitoring.svc.cluster.local
```

The Grafana admin password was retrieved from the Kubernetes Secret
rather than hard-coded into this documentation:

``` powershell
$encoded = kubectl get secret grafana -n monitoring -o jsonpath="{.data.admin-password}"
$password = [System.Text.Encoding]::UTF8.GetString([System.Convert]::FromBase64String($encoded))
Write-Host $password
```

**Why this step was necessary**

Grafana provides a visual interface for interpreting Prometheus metrics.
Connecting it to Prometheus allows dashboard panels to use the same
metrics that are queried and evaluated by Prometheus.

## 4.8 Grafana dashboard

A dashboard named:

``` text
ShopNest Kubernetes Cluster Health
```

was created and saved.

It contains six panels:

  Panel                     Prometheus query
  ------------------------- --------------------------------------------
  Node CPU Utilization      `shopnest_node_cpu_utilization_percent`
  Node Memory Utilization   `shopnest_node_memory_utilization_percent`
  Node Readiness            `shopnest_node_ready`
  Pod Readiness             `shopnest_pod_ready`
  Pod CPU Usage             `shopnest_pod_cpu_usage_millicores`
  Pod Memory Usage          `shopnest_pod_memory_usage_bytes`

The dashboard was reopened and verified to display data.

**Why this step was necessary**

A dashboard makes cluster health easier to understand than running
individual queries. It gives operators a single place to inspect node
utilization, pod readiness, and workload resource consumption.

## 4.9 Prometheus alert rules

The Prometheus Helm values were updated to define alert rules in:

``` yaml
serverFiles:
  alerting_rules.yml:
```

The rules were organized into two groups.

### Node alert group

  ---------------------------------------------------------------------------------------------------------------
  Alert                  Expression                                                     Duration Severity
  ---------------------- ------------------------------------------------- --------------------- ----------------
  `NodeCPUCritical`      `shopnest_node_cpu_utilization_percent > 90`                         2m critical

  `NodeMemoryCritical`   `shopnest_node_memory_utilization_percent > 95`                      2m critical

  `NodeNotReady`         `shopnest_node_ready == 0`                                           1m critical
  ---------------------------------------------------------------------------------------------------------------

### Pod alert group

  ---------------------------------------------------------------------------------------------------
  Alert            Expression                                               Duration Severity
  ---------------- ------------------------------------------- --------------------- ----------------
  `PodNotReady`    Pod readiness is zero while its phase is                       2m warning
                   Pending or Running                                                

  `PodFailed`      `shopnest_pod_phase{phase="Failed"} == 1`                      1m critical
  ---------------------------------------------------------------------------------------------------

The `PodNotReady` expression excludes completed or succeeded pods by
requiring the pod phase to be `Pending` or `Running`:

``` promql
(shopnest_pod_ready == 0)
and on(namespace, pod)
(shopnest_pod_phase{phase=~"Pending|Running"} == 1)
```

The `PodFailed` expression is:

``` promql
shopnest_pod_phase{phase="Failed"} == 1
```

### Apply the Helm configuration

The alert rules were maintained in the local file:

``` text
prometheus-alert-rules.yaml
```

A backup of the existing user-supplied Helm values was created before
applying configuration:

``` powershell
helm get values prometheus -n monitoring -o yaml > prometheus-values-backup.yaml
```

The configuration was applied with:

``` powershell
helm upgrade prometheus prometheus-community/prometheus `
  -n monitoring `
  --version 31.2.0 `
  --reuse-values `
  -f .\prometheus-alert-rules.yaml
```

The Helm upgrade completed successfully. The resulting ConfigMap was
inspected:

``` powershell
kubectl get configmap prometheus-server -n monitoring -o yaml
```

The Prometheus Rules page showed both groups and all five rules:

``` text
shopnest-node-alerts
  NodeCPUCritical
  NodeMemoryCritical
  NodeNotReady

shopnest-pod-alerts
  PodNotReady
  PodFailed
```

All five rules were shown as `inactive` while the cluster was healthy.
This is the expected state when their expressions are not true.

**Why this step was necessary**

Metrics and dashboards provide visibility, but alert rules allow
Prometheus to detect conditions that require attention. The `for`
duration helps prevent alerts from firing on very short-lived spikes.

## 4.10 Alertmanager integration

Alertmanager was running in the `monitoring` namespace.

Its UI was accessed with:

``` powershell
kubectl port-forward -n monitoring svc/prometheus-alertmanager 9093:9093
```

Open:

``` text
http://localhost:9093
```

Initially, Alertmanager showed no alert groups because all five real
alert rules were inactive. This was expected.

### Temporary end-to-end alert test

To verify delivery from Prometheus to Alertmanager, a temporary rule was
added to the alert-rule values file:

``` yaml
- alert: AlertmanagerTest
  expr: vector(1)
  for: 0m
  labels:
    severity: warning
  annotations:
    summary: "Testing Prometheus to Alertmanager integration"
    description: "Temporary test alert."
```

The Helm release was upgraded using the same command shown above.
Alertmanager displayed:

``` text
alertname="AlertmanagerTest"
severity="warning"
```

This confirmed that Prometheus evaluated the test rule and Alertmanager
received the firing alert.

The temporary rule was then removed from the values file and the Helm
upgrade was run again. The alert disappeared from Alertmanager,
confirming cleanup.

> Notification limitation: this test verified alert delivery to
> Alertmanager. It did not verify Slack, Microsoft Teams, email, or
> another external notification receiver. External notification
> configuration remains a later-sprint task.

**Why this step was necessary**

A loaded alert rule does not by itself prove that Alertmanager receives
alerts. The temporary `vector(1)` rule provided a controlled test
without intentionally making a real node or pod unhealthy.

## 4.11 Sprint 2 verification commands

Useful checks performed during Sprint 2:

``` powershell
kubectl get pods -n monitoring
kubectl get services -n monitoring
kubectl get configmap prometheus-server -n monitoring -o yaml
kubectl get apiservices v1beta1.metrics.k8s.io
kubectl top nodes
kubectl top pods -A
```

Application tests:

``` powershell
go test ./...
go build ./cmd
```

Prometheus and Grafana access:

``` powershell
kubectl port-forward -n monitoring svc/prometheus-server 9090:80
kubectl port-forward -n monitoring svc/grafana 3000:80
kubectl port-forward -n monitoring svc/prometheus-alertmanager 9093:9093
```

Only run one port-forward command per terminal session; keep that
terminal open while using the corresponding UI.

### Sprint 2 outcome

Sprint 2 established and verified:

-   Prometheus metrics exporter.
-   Node and pod metrics in Prometheus.
-   Prometheus scraping the collector successfully.
-   PromQL query validation.
-   Grafana connected to Prometheus.
-   A saved six-panel cluster health dashboard.
-   Five node/pod alert rules loaded in Prometheus.
-   End-to-end Prometheus-to-Alertmanager alert delivery using a
    temporary test rule.
-   Removal of the temporary test alert.

------------------------------------------------------------------------

# 5. Architecture after Sprint 2

The monitoring data flow is:

``` text
             Kind Kubernetes Cluster
          (3 nodes and pod workloads)
                       |
                       v
            Go Node Health Collector
          (Kubernetes API + Metrics API)
                       |
                       v
              Prometheus Exporter
                 /metrics :8081
                       |
                       v
                  Prometheus
             (scrape, store, evaluate)
                  /         \
                 v           v
              Grafana    Alertmanager
             Dashboard   Alert management
```

### Component responsibilities

  -----------------------------------------------------------------------
  Component                           Responsibility
  ----------------------------------- -----------------------------------
  Kind                                Local Kubernetes cluster used for
                                      implementation and testing

  Metrics Server                      Supplies current Kubernetes
                                      resource usage

  Go collector                        Reads Kubernetes resources,
                                      calculates utilization/health, and
                                      exports metrics

  Prometheus                          Scrapes and stores metrics,
                                      evaluates alert rules

  Grafana                             Visualizes metrics in the cluster
                                      health dashboard

  Alertmanager                        Receives and manages alerts
                                      generated by Prometheus
  -----------------------------------------------------------------------

------------------------------------------------------------------------

# 6. Current completion status

## Sprint 1

  Work item                                   Status
  ------------------------------------------- -----------
  Project structure and Go module             Completed
  Kind cluster and Kubernetes access          Completed
  Node information collection                 Completed
  Pod information collection                  Completed
  Metrics Server integration                  Completed
  Health/utilization calculations and tests   Completed
  Docker image and Kubernetes deployment      Completed
  Collector metrics endpoint verification     Completed

## Sprint 2

  Work item                              Status
  -------------------------------------- -----------
  Node and pod monitoring metrics        Completed
  Prometheus installation and scraping   Completed
  PromQL metric verification             Completed
  Grafana installation and data source   Completed
  Six-panel Grafana dashboard            Completed
  Five Prometheus alert rules            Completed
  Alertmanager delivery test             Passed
  Temporary test alert cleanup           Completed

**Sprint 1 and Sprint 2 are complete based on the implementation and
validation performed.**

------------------------------------------------------------------------

# 7. Work intentionally left for later sprints

The following capabilities are part of the overall capstone plan but are
not claimed as completed in Sprint 1 or Sprint 2.

  Planned work                                            Sprint
  ------------------------------------------------------- ----------
  Detect and recover failed Pods                          Sprint 3
  Handle CrashLoopBackOff and Evicted Pods                Sprint 3
  Record self-healing actions in audit logs               Sprint 3
  Test recovery behavior through failure simulation       Sprint 3
  HPA and node/workload scaling experiments               Sprint 4
  Resource balancing and simulated load                   Sprint 4
  Slack/Teams notification receiver configuration         Sprint 5
  Severity-based notification testing and documentation   Sprint 5
  Final dashboard/documentation/testing improvements      Sprint 6

Alertmanager is installed and receives alerts, but external notification
delivery is not yet configured.

------------------------------------------------------------------------

# 8. Operational notes and troubleshooting

## Check cluster nodes

``` powershell
kubectl get nodes -o wide
```

## Check monitoring workloads

``` powershell
kubectl get pods -n monitoring
```

## Check resource metrics

``` powershell
kubectl top nodes
kubectl top pods -A
```

If `kubectl top` reports that metrics are unavailable, inspect Metrics
Server:

``` powershell
kubectl get pods -A | Select-String metrics-server
kubectl get apiservices v1beta1.metrics.k8s.io
```

## Check collector logs

``` powershell
kubectl logs deployment/node-health-collector -n monitoring
```

## Check Prometheus targets

Open:

``` text
http://localhost:9090/targets
```

Confirm the `node-health-collector` target is `UP`.

## Check Prometheus alert rules

Open:

``` text
http://localhost:9090/rules
```

Confirm both alert groups and five intended rules are present.

## Check firing alerts

Open:

``` text
http://localhost:9090/alerts
```

## Check Alertmanager

Open:

``` text
http://localhost:9093
```

## Check Grafana

Open:

``` text
http://localhost:3000
```

Open the saved dashboard:

``` text
ShopNest Kubernetes Cluster Health
```

## Port-forward reminders

If the browser cannot reach a service, check whether its port-forward
process is still running. Port-forwarding stops when its terminal
process is closed.

Use separate PowerShell terminals for concurrently accessed services.
The local port `8080` is reserved for the existing Jenkins service and
should not be used for this monitoring stack.

## Helm configuration caution

Prometheus was installed and configured through Helm. Make future
configuration changes in the Helm values file and apply them with
`helm upgrade`; avoid manually editing the generated `prometheus-server`
ConfigMap because Helm manages it.

------------------------------------------------------------------------

# 9. Suggested evidence for capstone submission

Capture screenshots or retain command output for:

1.  `kubectl get nodes` showing all three Kind nodes Ready.
2.  `kubectl top nodes` and `kubectl top pods -A`.
3.  Successful Go collector output.
4.  Successful `go test ./...`.
5.  Collector Deployment and Service running in `monitoring`.
6.  Collector `/metrics` endpoint returning metrics.
7.  Prometheus Targets page showing `node-health-collector` as `UP`.
8.  Prometheus Graph results for node and pod metrics.
9.  Grafana dashboard with all six panels populated.
10. Prometheus Rules page showing all five alert rules.
11. Alertmanager showing the temporary `AlertmanagerTest` during the
    integration test.
12. Alertmanager after the temporary test alert was removed.

These artifacts demonstrate both implementation and validation, which
are important for the capstone evaluation.

------------------------------------------------------------------------

## 10. Final summary

By the end of Sprint 2, the project has a working Kubernetes monitoring
foundation:

-   The Go collector communicates with Kubernetes and gathers node and
    pod health/resource information.
-   The collector exports custom Prometheus metrics.
-   Prometheus scrapes the collector and evaluates five alert rules.
-   Grafana displays node and pod metrics in a saved dashboard.
-   Alertmanager receives firing alerts, as verified by a temporary
    controlled test.

The next development milestone is **Sprint 3 --- Automated Pod
Self-Healing**, where the project will begin taking controlled
corrective actions instead of only detecting and reporting unhealthy
conditions.


---

# 11. Restart and recovery runbook (Windows + Kind)

Use this checklist after restarting Windows or Docker Desktop. The Kubernetes resources installed in the existing Kind cluster normally remain in the cluster; you usually do **not** need to reinstall Prometheus, Grafana, Alertmanager, Metrics Server, or the collector.

> Important: Start Docker Desktop before running the Kubernetes commands. Do not create a new Kind cluster unless the existing `shop-nest` cluster is genuinely missing and you intentionally want to rebuild it.

## 11.1 Start Docker Desktop

1. Open Docker Desktop from the Windows Start menu.
2. Wait until Docker Desktop reports that its engine is running.
3. Open PowerShell.

Verify Docker:

```powershell
docker info
```

If this command fails, Docker Desktop is not ready. Resolve that first.

## 11.2 Go to the project directory

```powershell
cd C:\Users\sakar\OneDrive\Desktop\Capstoneproject\shop-nest-capstone\monitoring\node-health-collector
```

## 11.3 Confirm the existing Kind cluster

```powershell
kind get clusters
```

Expected cluster:

```text
shop-nest
```

If it exists, select its kubectl context:

```powershell
kubectl config use-context kind-shop-nest
kubectl config current-context
```

Expected context:

```text
kind-shop-nest
```

If `shop-nest` is not listed, stop here and investigate before creating another cluster. Recreating it produces a fresh cluster and does not automatically restore the resources and data from the previous cluster.

## 11.4 Wait for the Kubernetes nodes

```powershell
kubectl get nodes -o wide
```

Expected node names:

```text
shop-nest-control-plane
shop-nest-worker
shop-nest-worker2
```

All nodes should eventually show `Ready`.

If they are still starting, wait a short time and run the command again:

```powershell
kubectl get nodes
```

If a node remains NotReady, inspect it:

```powershell
kubectl describe nodes
```

## 11.5 Check Metrics Server

```powershell
kubectl get deployment metrics-server -n kube-system
kubectl get apiservices v1beta1.metrics.k8s.io
```

The Metrics API should show `Available=True`.

Then test:

```powershell
kubectl top nodes
kubectl top pods -A
```

If metrics are temporarily unavailable immediately after startup, wait briefly and retry. If the issue persists, inspect Metrics Server:

```powershell
kubectl get pods -n kube-system | Select-String metrics-server
kubectl logs deployment/metrics-server -n kube-system --tail=100
```

The local Kind setup previously used `--kubelet-insecure-tls` to work around Kind kubelet certificate verification. This is a local-development workaround only; do not copy it into a production cluster.

## 11.6 Check the monitoring namespace

```powershell
kubectl get namespace monitoring
kubectl get pods -n monitoring
kubectl get deployments -n monitoring
kubectl get services -n monitoring
```

Wait for the main deployments to become ready:

```powershell
kubectl rollout status deployment/node-health-collector -n monitoring --timeout=180s
kubectl rollout status deployment/prometheus-server -n monitoring --timeout=180s
kubectl rollout status deployment/grafana -n monitoring --timeout=180s
```

Alertmanager is deployed as a StatefulSet in this installation. Check it with:

```powershell
kubectl get statefulset -n monitoring
kubectl get pods -n monitoring | Select-String alertmanager
```

If any Pod is not Running/Ready, inspect its details and logs rather than reinstalling the Helm release immediately:

```powershell
kubectl describe pod <pod-name> -n monitoring
kubectl logs <pod-name> -n monitoring --all-containers=true --tail=100
```

Replace `<pod-name>` with the actual Pod name from `kubectl get pods`.

## 11.7 Verify the collector endpoint

Check the collector:

```powershell
kubectl get deployment node-health-collector -n monitoring
kubectl get service node-health-collector -n monitoring
kubectl logs deployment/node-health-collector -n monitoring --tail=100
```

Start a port-forward in its own PowerShell window:

```powershell
kubectl port-forward -n monitoring svc/node-health-collector 8082:8081
```

Keep this window open. In another PowerShell window, run:

```powershell
Invoke-WebRequest http://localhost:8082/metrics
```

A successful response should contain Prometheus-formatted metrics, including the `shopnest_...` metric families.

## 11.8 Reopen Prometheus

In a separate PowerShell window:

```powershell
kubectl port-forward -n monitoring svc/prometheus-server 9090:80
```

Keep the window open and visit:

- Prometheus home: `http://localhost:9090`
- Targets: `http://localhost:9090/targets`
- Rules: `http://localhost:9090/rules`
- Alerts: `http://localhost:9090/alerts`

On Targets, verify that the `node-health-collector` job is `UP`.

On Rules, verify that the node and pod alert groups and five intended alert rules are loaded.

## 11.9 Reopen Grafana

In another PowerShell window:

```powershell
kubectl port-forward -n monitoring svc/grafana 3000:80
```

Visit:

```text
http://localhost:3000
```

Open the saved dashboard:

```text
ShopNest Kubernetes Cluster Health
```

If Grafana asks you to log in, use the admin credentials configured during installation. If the password is not available locally, retrieve it from the Kubernetes Secret:

```powershell
$encoded = kubectl get secret grafana -n monitoring -o jsonpath="{.data.admin-password}"
$password = [System.Text.Encoding]::UTF8.GetString([System.Convert]::FromBase64String($encoded))
Write-Host $password
```

Do not commit the password or place it in the README.

## 11.10 Reopen Alertmanager

In another PowerShell window:

```powershell
kubectl port-forward -n monitoring svc/prometheus-alertmanager 9093:9093
```

Visit:

```text
http://localhost:9093
```

It is normal for Alertmanager to show no alert groups when no alert is firing.

## 11.11 Quick health check after restart

Run these commands from the project directory:

```powershell
kubectl config current-context
kubectl get nodes
kubectl get pods -n monitoring
kubectl top nodes
kubectl top pods -A
```

Then confirm:

1. The three Kind nodes are `Ready`.
2. The collector, Prometheus, Grafana, and Alertmanager Pods are Ready.
3. Metrics Server is available and `kubectl top` works.
4. Prometheus Targets shows the collector as `UP`.
5. Prometheus Rules shows the five intended rules.
6. Grafana dashboard panels display current data.

## 11.12 Port-forward reminders

Port-forward processes do not survive a Windows restart and must be started again. Keep each port-forward running in its own PowerShell window while using that service.

| Service | Command | Browser URL |
|---|---|---|
| Collector | `kubectl port-forward -n monitoring svc/node-health-collector 8082:8081` | `http://localhost:8082/metrics` |
| Prometheus | `kubectl port-forward -n monitoring svc/prometheus-server 9090:80` | `http://localhost:9090` |
| Grafana | `kubectl port-forward -n monitoring svc/grafana 3000:80` | `http://localhost:3000` |
| Alertmanager | `kubectl port-forward -n monitoring svc/prometheus-alertmanager 9093:9093` | `http://localhost:9093` |

Jenkins uses local port `8080`; this monitoring setup does not require that port.

## 11.13 If the cluster exists but monitoring Pods do not recover

Do not immediately reinstall the Helm charts or recreate the cluster. First collect diagnostic output:

```powershell
kubectl get nodes
kubectl get pods -n monitoring -o wide
kubectl get events -n monitoring --sort-by=.lastTimestamp
kubectl get deployments,statefulsets,services -n monitoring
helm list -n monitoring
```

Use the Pod's `describe` output and logs to identify the cause. Preserve the existing cluster and Helm values while troubleshooting.

### One-minute restart checklist

- [ ] Docker Desktop engine is running.
- [ ] Existing `shop-nest` Kind cluster is present.
- [ ] kubectl context is `kind-shop-nest`.
- [ ] All three nodes are `Ready`.
- [ ] Metrics Server is available; `kubectl top nodes` works.
- [ ] Monitoring Pods are Ready.
- [ ] Collector target is `UP` in Prometheus.
- [ ] Prometheus rules are loaded.
- [ ] Grafana dashboard displays data.
- [ ] Port-forwards are running for the UIs being used.
