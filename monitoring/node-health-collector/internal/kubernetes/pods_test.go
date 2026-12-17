package kubernetes

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"
)

func TestDeletePodIfUIDUsesUIDPrecondition(t *testing.T) {
	fakeCore := fake.NewSimpleClientset(
		&corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{
				Namespace: "sprint3-test",
				Name:      "test-pod",
				UID:       types.UID("original-uid"),
			},
		},
	)

	clients := &Clients{
		Core: fakeCore,
	}

	err := clients.DeletePodIfUID(
		context.Background(),
		"sprint3-test",
		"test-pod",
		types.UID("original-uid"),
	)

	if err != nil {
		t.Fatalf("expected deletion request to succeed: %v", err)
	}

	actions := fakeCore.Actions()

	if len(actions) != 1 {
		t.Fatalf("expected 1 API action, got %d", len(actions))
	}

	deleteAction, ok := actions[0].(k8stesting.DeleteAction)
	if !ok {
		t.Fatal("expected a delete action")
	}

	options := deleteAction.GetDeleteOptions()

	if options.Preconditions == nil || options.Preconditions.UID == nil {
		t.Fatal("expected UID precondition to be set")
	}

	if *options.Preconditions.UID != types.UID("original-uid") {
		t.Fatalf(
			"expected UID original-uid, got %s",
			*options.Preconditions.UID,
		)
	}
}

func TestDeletePodIfUIDRejectsMissingIdentity(t *testing.T) {
	tests := []struct {
		name      string
		namespace string
		podName   string
		uid       types.UID
	}{
		{"missing namespace", "", "test-pod", "uid-1"},
		{"missing pod name", "sprint3-test", "", "uid-1"},
		{"missing UID", "sprint3-test", "test-pod", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeCore := fake.NewSimpleClientset()
			clients := &Clients{Core: fakeCore}

			err := clients.DeletePodIfUID(
				context.Background(),
				tt.namespace,
				tt.podName,
				tt.uid,
			)

			if err == nil {
				t.Fatal("expected an error for missing identity")
			}

			if len(fakeCore.Actions()) != 0 {
				t.Fatal("expected no Kubernetes API action")
			}
		})
	}
}
