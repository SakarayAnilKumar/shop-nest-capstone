package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/SakarayAnilKumar/shop-nest-capstone/monitoring/node-health-collector/internal/collector"
	"github.com/SakarayAnilKumar/shop-nest-capstone/monitoring/node-health-collector/internal/exporter"
	kubeclient "github.com/SakarayAnilKumar/shop-nest-capstone/monitoring/node-health-collector/internal/kubernetes"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	ctx := context.Background()

	log.Println("Starting Node Health Collector...")

	// Step 1: Initialize Kubernetes clients.
	clients, err := kubeclient.NewClients()
	if err != nil {
		log.Fatalf("Kubernetes client initialization failed: %v", err)
	}

	log.Println("Connected to Kubernetes successfully!")

	// Step 2: Initialize collectors and exporter.
	nodeCollector := collector.NewNodeCollector(clients)
	podCollector := collector.NewPodCollector(clients)
	metricsExporter := exporter.New()

	recoveryManager := collector.NewRecoveryManager(
		clients,
		"shopnest",
		2*time.Minute,
	)

	// Step 3: Expose Prometheus metrics.
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.HandlerFor(
		metricsExporter.Registry(),
		promhttp.HandlerOpts{},
	))

	server := &http.Server{
		Addr:    ":8081",
		Handler: mux,
	}

	go func() {
		log.Println("Metrics endpoint: http://localhost:8081/metrics")

		if err := server.ListenAndServe(); err != nil &&
			err != http.ErrServerClosed {
			log.Fatalf("Metrics server failed: %v", err)
		}
	}()

	// Step 4: Collect metrics immediately and every 15 seconds.
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		nodeReports, err := nodeCollector.Collect(ctx)
		if err != nil {
			log.Printf("Node collection failed: %v", err)
		} else {
			podReports, podErr := podCollector.Collect(ctx)

			if podErr != nil {
				log.Printf("Pod collection failed: %v", podErr)
			} else {
				for _, report := range podReports {
					if report.Unhealthy {
						log.Printf(
							"Unhealthy Pod detected: namespace=%s pod=%s reasons=%v restarts=%d owner=%s/%s recovery_candidate=%t",
							report.Namespace,
							report.Name,
							report.UnhealthyReasons,
							report.RestartCount,
							report.OwnerKind,
							report.OwnerName,
							report.RecoveryCandidate,
						)
					}
				}
				// Sprint 3: Attempt safe recovery of eligible unhealthy Pods.
				recoveryManager.Recover(ctx, podReports)
				metricsExporter.Update(nodeReports, podReports)

				log.Printf(
					"Metrics updated: %d nodes, %d pods",
					len(nodeReports),
					len(podReports),
				)
			}
		}

		<-ticker.C
	}
}

// func main() {

// 	ctx := context.Background()

// 	log.Println("Starting Node Health Collector...")

// 	// Step 1: Initialize Kubernetes clients.
// 	clients, err := kubeclient.NewClients()
// 	if err != nil {
// 		log.Fatalf("Kubernetes client initialization failed: %v", err)
// 	}

// 	log.Println("Connected to Kubernetes successfully!")

// 	// Step 2: Initialize collectors.
// 	nodeCollector := collector.NewNodeCollector(clients)
// 	podCollector := collector.NewPodCollector(clients)
// 	metricsExporter := exporter.New()
// 	// Step 3: Collect node information.
// 	nodeReports, err := nodeCollector.Collect(ctx)
// 	if err != nil {
// 		log.Fatalf("Node collection failed: %v", err)
// 	}

// 	// Step 4: Collect pod information.
// 	podReports, err := podCollector.Collect(ctx)
// 	if err != nil {
// 		log.Fatalf("Pod collection failed: %v", err)
// 	}
// 	metricsExporter.Update(nodeReports, podReports)

// 	// Step 5: Display reports.
// 	fmt.Println("\n========================================")
// 	fmt.Println("       KUBERNETES NODE HEALTH REPORT")
// 	fmt.Println("========================================")

// 	fmt.Printf("\nTotal Nodes: %d\n", len(nodeReports))

// 	for _, report := range nodeReports {
// 		displayNodeReport(report)
// 	}

// 	fmt.Println("\n========================================")
// 	fmt.Println("       KUBERNETES POD HEALTH REPORT")
// 	fmt.Println("========================================")

// 	fmt.Printf("\nTotal Pods with Metrics: %d\n", len(podReports))

// 	for _, report := range podReports {
// 		displayPodReport(report)
// 	}

// 	fmt.Println("\n========================================")
// 	fmt.Println("       COLLECTION COMPLETED")
// 	fmt.Println("========================================")

// 	http.Handle("/metrics", promhttp.HandlerFor(
// 		metricsExporter.Registry(),
// 		promhttp.HandlerOpts{},
// 	))

// 	log.Println("Prometheus metrics available at http://localhost:8081/metrics")

// 	log.Fatal(http.ListenAndServe(":8081", nil))
// }

// displayNodeReport displays processed node information.
func displayNodeReport(report collector.NodeReport) {

	fmt.Println("\n----------------------------------------")
	fmt.Printf("Node Name: %s\n", report.Name)
	fmt.Printf("Node Status: %s\n", report.Status)

	fmt.Printf("CPU Capacity: %s\n", report.CPUCapacity)
	fmt.Printf("Memory Capacity: %s\n", report.MemoryCapacity)

	if !report.MetricsAvailable {
		fmt.Println("Resource Metrics: Not Available")
		fmt.Println("----------------------------------------")
		return
	}

	fmt.Printf("CPU Usage: %s\n", report.CPUUsage)
	fmt.Printf("Memory Usage: %s\n", report.MemoryUsage)

	fmt.Printf("CPU Utilization: %.2f%%\n", report.CPUUtilization)
	fmt.Printf("Memory Utilization: %.2f%%\n", report.MemoryUtilization)

	fmt.Println("\n--- Node Health ---")
	fmt.Printf("CPU Health: %s\n", report.CPUHealth)
	fmt.Printf("Memory Health: %s\n", report.MemoryHealth)

	fmt.Println("----------------------------------------")
}

// displayPodReport displays processed pod information.
func displayPodReport(report collector.PodReport) {

	fmt.Println("\n----------------------------------------")
	fmt.Printf("Namespace: %s\n", report.Namespace)
	fmt.Printf("Pod Name: %s\n", report.Name)

	fmt.Printf("CPU Usage: %dm\n", report.CPUUsageMilli)

	fmt.Printf("Memory Usage: %.2f MiB\n",
		float64(report.MemoryUsageBytes)/(1024*1024))

	fmt.Println("\n--- Resource Requests and Limits ---")

	fmt.Printf("CPU Request: %dm\n", report.CPURequestMilli)
	fmt.Printf("CPU Limit: %dm\n", report.CPULimitMilli)

	fmt.Printf("Memory Request: %.2f MiB\n",
		float64(report.MemoryRequestBytes)/(1024*1024))

	fmt.Printf("Memory Limit: %.2f MiB\n",
		float64(report.MemoryLimitBytes)/(1024*1024))

	fmt.Println("\n--- Resource Utilization ---")

	printUtilization("CPU Request Utilization",
		report.CPUUsageMilli, report.CPURequestMilli)

	printUtilization("CPU Limit Utilization",
		report.CPUUsageMilli, report.CPULimitMilli)

	printUtilization("Memory Request Utilization",
		report.MemoryUsageBytes, report.MemoryRequestBytes)

	printUtilization("Memory Limit Utilization",
		report.MemoryUsageBytes, report.MemoryLimitBytes)

	fmt.Println("\n--- Pod Health ---")

	fmt.Printf("CPU Health: %s (based on %s)\n",
		report.CPUHealth, report.CPUHealthBasis)

	fmt.Printf("Memory Health: %s (based on %s)\n",
		report.MemoryHealth, report.MemoryHealthBasis)

	fmt.Println("----------------------------------------")
}

// printUtilization displays resource utilization safely.
func printUtilization(label string, usage, capacity int64) {

	percentage, valid := collector.CalculateUtilization(
		usage,
		capacity,
	)

	if !valid {
		fmt.Printf("%s: N/A\n", label)
		return
	}

	fmt.Printf("%s: %.2f%%\n", label, percentage)
}
