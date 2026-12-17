package collector

import (
	"context"
	"log"
	"sync"
	"time"

	kubeclient "github.com/SakarayAnilKumar/shop-nest-capstone/monitoring/node-health-collector/internal/kubernetes"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type RecoveryManager struct {
	client           *kubeclient.Clients
	allowedNamespace string
	cooldown         time.Duration

	mu           sync.Mutex
	lastRecovery map[string]time.Time
	inProgress   map[string]bool
}

func NewRecoveryManager(
	client *kubeclient.Clients,
	allowedNamespace string,
	cooldown time.Duration,
) *RecoveryManager {
	return &RecoveryManager{
		client:           client,
		allowedNamespace: allowedNamespace,
		cooldown:         cooldown,
		lastRecovery:     make(map[string]time.Time),
		inProgress:       make(map[string]bool),
	}
}

// Recover processes detected unhealthy Pods and safely deletes eligible ones.
func (r *RecoveryManager) Recover(
	ctx context.Context,
	reports []PodReport,
) {
	for _, report := range reports {
		if !report.Unhealthy || !report.RecoveryCandidate {
			continue
		}

		if report.Namespace != r.allowedNamespace {
			log.Printf(
				"RECOVERY AUDIT: skipped namespace not allowed namespace=%s pod=%s",
				report.Namespace, report.Name,
			)
			continue
		}

		if report.UID == "" || report.Name == "" {
			log.Printf(
				"RECOVERY AUDIT: skipped missing Pod identity namespace=%s pod=%s",
				report.Namespace, report.Name,
			)
			continue
		}

		if !hasRecoverableReason(report.UnhealthyReasons) {
			log.Printf(
				"RECOVERY AUDIT: skipped no recoverable reason namespace=%s pod=%s reasons=%v",
				report.Namespace, report.Name, report.UnhealthyReasons,
			)
			continue
		}

		if containsReason(report.UnhealthyReasons, "CrashLoopBackOff") &&
			report.RestartCount < 3 {
			log.Printf(
				"RECOVERY AUDIT: skipped restart threshold not reached namespace=%s pod=%s restarts=%d",
				report.Namespace, report.Name, report.RestartCount,
			)
			continue
		}

		if !supportedController(report.OwnerKind) || report.OwnerName == "" {
			log.Printf(
				"RECOVERY AUDIT: skipped unsupported controller namespace=%s pod=%s owner=%s/%s",
				report.Namespace, report.Name, report.OwnerKind, report.OwnerName,
			)
			continue
		}

		controllerKey := report.Namespace + "/" +
			report.OwnerKind + "/" + report.OwnerName

		if !r.beginRecovery(controllerKey) {
			log.Printf(
				"RECOVERY AUDIT: skipped cooldown or recovery already in progress namespace=%s pod=%s owner=%s",
				report.Namespace, report.Name, controllerKey,
			)
			continue
		}

		// Cooldown is committed only if deletion succeeds.
		success := r.recoverPod(ctx, report)

		r.finishRecovery(controllerKey, success)
	}
}

// recoverPod rechecks the Pod and requests UID-protected deletion.
// It returns true only when Kubernetes accepts the deletion request.
func (r *RecoveryManager) recoverPod(
	ctx context.Context,
	report PodReport,
) bool {
	current, err := r.client.Core.CoreV1().
		Pods(report.Namespace).
		Get(ctx, report.Name, metav1.GetOptions{})

	if err != nil {
		log.Printf(
			"RECOVERY AUDIT: recheck failed namespace=%s pod=%s error=%v",
			report.Namespace, report.Name, err,
		)
		return false
	}

	if string(current.UID) != report.UID {
		log.Printf(
			"RECOVERY AUDIT: skipped because Pod UID changed namespace=%s pod=%s",
			report.Namespace, report.Name,
		)
		return false
	}

	unhealthy, reasons, restartCount, ownerKind, ownerName, candidate :=
		inspectPodHealth(*current)

	if !unhealthy || !candidate ||
		ownerKind != report.OwnerKind ||
		ownerName != report.OwnerName ||
		!hasRecoverableReason(reasons) {
		log.Printf(
			"RECOVERY AUDIT: skipped because Pod is no longer eligible namespace=%s pod=%s",
			report.Namespace, report.Name,
		)
		return false
	}

	if containsReason(reasons, "CrashLoopBackOff") && restartCount < 3 {
		log.Printf(
			"RECOVERY AUDIT: skipped restart threshold no longer met namespace=%s pod=%s restarts=%d",
			report.Namespace, report.Name, restartCount,
		)
		return false
	}

	if !supportedController(ownerKind) {
		log.Printf(
			"RECOVERY AUDIT: skipped unsupported controller namespace=%s pod=%s owner=%s",
			report.Namespace, report.Name, ownerKind,
		)
		return false
	}

	err = r.client.DeletePodIfUID(
		ctx,
		report.Namespace,
		report.Name,
		current.UID,
	)

	if err != nil {
		log.Printf(
			"RECOVERY AUDIT: deletion failed namespace=%s pod=%s reasons=%v error=%v",
			report.Namespace, report.Name, reasons, err,
		)
		return false
	}

	log.Printf(
		"RECOVERY AUDIT: deletion requested namespace=%s pod=%s uid=%s reasons=%v owner=%s/%s",
		report.Namespace,
		report.Name,
		current.UID,
		reasons,
		ownerKind,
		ownerName,
	)

	return true
}

// beginRecovery prevents recovery during cooldown or another active attempt.
func (r *RecoveryManager) beginRecovery(key string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.inProgress[key] {
		return false
	}

	if last, exists := r.lastRecovery[key]; exists &&
		time.Since(last) < r.cooldown {
		return false
	}

	r.inProgress[key] = true
	return true
}

// finishRecovery releases the active attempt and commits cooldown on success.
func (r *RecoveryManager) finishRecovery(key string, success bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.inProgress, key)

	if success {
		r.lastRecovery[key] = time.Now()
	}
}

func hasRecoverableReason(reasons []string) bool {
	return containsReason(reasons, "CrashLoopBackOff") ||
		containsReason(reasons, "Evicted") ||
		containsReason(reasons, "PodFailed")
}

func containsReason(reasons []string, target string) bool {
	for _, reason := range reasons {
		if reason == target {
			return true
		}
	}
	return false
}

func supportedController(kind string) bool {
	switch kind {
	case "ReplicaSet", "StatefulSet", "DaemonSet":
		return true
	default:
		return false
	}
}
