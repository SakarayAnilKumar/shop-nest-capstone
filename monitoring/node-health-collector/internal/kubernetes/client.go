package kubernetes

import (
	"fmt"

	k8s "k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"

	metricsclient "k8s.io/metrics/pkg/client/clientset/versioned"
)

// Clients holds Kubernetes API clients.
type Clients struct {
	Core    *k8s.Clientset
	Metrics *metricsclient.Clientset
}

// NewClients initializes Kubernetes and Metrics API clients.
func NewClients() (*Clients, error) {

	// First try in-cluster configuration.
	config, err := rest.InClusterConfig()

	// If running locally, fall back to kubeconfig.
	if err != nil {
		config, err = clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
			clientcmd.NewDefaultClientConfigLoadingRules(),
			&clientcmd.ConfigOverrides{},
		).ClientConfig()

		if err != nil {
			return nil, fmt.Errorf(
				"failed to load Kubernetes configuration: %w", err,
			)
		}
	}

	// Initialize Kubernetes client.
	coreClient, err := k8s.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to create Kubernetes client: %w", err,
		)
	}

	// Initialize Metrics API client.
	metricsClient, err := metricsclient.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to create Metrics client: %w", err,
		)
	}

	return &Clients{
		Core:    coreClient,
		Metrics: metricsClient,
	}, nil
}
