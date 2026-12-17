package kubernetes

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	metricsv1beta1 "k8s.io/metrics/pkg/apis/metrics/v1beta1"
)

// ListPods retrieves pod specifications across all namespaces.
func (c *Clients) ListPods(
	ctx context.Context,
) ([]corev1.Pod, error) {

	pods, err := c.Core.CoreV1().Pods("").List(
		ctx,
		metav1.ListOptions{},
	)

	if err != nil {
		return nil, fmt.Errorf("failed to retrieve pods: %w", err)
	}

	return pods.Items, nil
}

// ListPodMetrics retrieves live CPU and memory usage
// for pods across all namespaces.
func (c *Clients) ListPodMetrics(
	ctx context.Context,
) ([]metricsv1beta1.PodMetrics, error) {

	podMetrics, err := c.Metrics.MetricsV1beta1().
		PodMetricses("").
		List(ctx, metav1.ListOptions{})

	if err != nil {
		return nil, fmt.Errorf("failed to retrieve pod metrics: %w", err)
	}

	return podMetrics.Items, nil
}

// DeletePodIfUID deletes a Pod only if its UID still matches
// the Pod that was inspected by the collector.
func (c *Clients) DeletePodIfUID(
	ctx context.Context,
	namespace string,
	name string,
	uid types.UID,
) error {
	if namespace == "" || name == "" || uid == "" {
		return fmt.Errorf("namespace, pod name, and UID are required")
	}

	uidPrecondition := uid

	err := c.Core.CoreV1().Pods(namespace).Delete(
		ctx,
		name,
		metav1.DeleteOptions{
			Preconditions: &metav1.Preconditions{
				UID: &uidPrecondition,
			},
		},
	)

	if err != nil {
		return fmt.Errorf(
			"failed to delete pod %s/%s: %w",
			namespace,
			name,
			err,
		)
	}

	return nil
}
