/*
Copyright 2022-2026 Nutanix, Inc.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controllers

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ndbv1alpha1 "github.com/nutanix-cloud-native/ndb-operator/api/v1alpha1"
	ndbv4 "github.com/nutanix-cloud-native/ndb-operator/ndb_api_v4"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

type containerDatabaseProviderStub struct {
	createDatabase func(context.Context, ndbv4.CreateDatabaseInput) (*ndbv4.Operation, error)
	getDatabase    func(context.Context, string) (*ndbv4.Database, error)
	deleteDatabase func(context.Context, ndbv4.DeleteDatabaseInput) (*ndbv4.Operation, error)
}

func (s *containerDatabaseProviderStub) CreateDatabase(
	ctx context.Context,
	input ndbv4.CreateDatabaseInput,
) (*ndbv4.Operation, error) {
	if s.createDatabase != nil {
		return s.createDatabase(ctx, input)
	}
	return nil, assert.AnError
}

func (s *containerDatabaseProviderStub) UpdateDatabase(context.Context, ndbv4.UpdateDatabaseInput) (*ndbv4.Operation, error) {
	return nil, assert.AnError
}

func (s *containerDatabaseProviderStub) ListDatabases(context.Context) ([]ndbv4.Database, error) {
	return nil, assert.AnError
}

func (s *containerDatabaseProviderStub) FindDatabaseByName(context.Context, string) (*ndbv4.Database, error) {
	return nil, assert.AnError
}

func (s *containerDatabaseProviderStub) GetDatabase(ctx context.Context, extID string) (*ndbv4.Database, error) {
	return s.getDatabase(ctx, extID)
}

func (s *containerDatabaseProviderStub) DeleteDatabase(
	ctx context.Context,
	input ndbv4.DeleteDatabaseInput,
) (*ndbv4.Operation, error) {
	return s.deleteDatabase(ctx, input)
}

func (s *containerDatabaseProviderStub) GetTask(context.Context, string) (*ndbv4.Task, error) {
	return nil, assert.AnError
}

func newContainerDatabaseTestReconciler(
	t *testing.T,
	objects ...client.Object,
) *ContainerDatabaseReconciler {
	t.Helper()
	scheme := runtime.NewScheme()
	require.NoError(t, ndbv1alpha1.AddToScheme(scheme))
	require.NoError(t, corev1.AddToScheme(scheme))
	k8sClient := fake.NewClientBuilder().
		WithScheme(scheme).
		WithStatusSubresource(&ndbv1alpha1.ContainerDatabase{}).
		WithObjects(objects...).
		Build()
	return &ContainerDatabaseReconciler{
		Client:   k8sClient,
		Scheme:   scheme,
		recorder: record.NewFakeRecorder(10),
	}
}

func deletingContainerDatabase(name string) *ndbv1alpha1.ContainerDatabase {
	now := metav1.Now()
	return &ndbv1alpha1.ContainerDatabase{
		ObjectMeta: metav1.ObjectMeta{
			Name:              name,
			Namespace:         "default",
			UID:               types.UID("test-uid"),
			Generation:        1,
			Finalizers:        []string{ndbv1alpha1.ContainerDatabaseFinalizer},
			DeletionTimestamp: &now,
		},
		Spec: ndbv1alpha1.ContainerDatabaseSpec{NDBRef: "missing-ndb"},
	}
}

func TestOperationRequestIDIsStableAndOperationSpecific(t *testing.T) {
	database := deletingContainerDatabase("postgres")

	deleteID := operationRequestID(database, containerDatabaseDeleteOp, 0, "etag-1")
	assert.Equal(t, deleteID, operationRequestID(database, containerDatabaseDeleteOp, 0, "etag-1"))
	assert.NotEqual(t, deleteID, operationRequestID(database, containerDatabaseDeleteOp, 0, "etag-2"))
	assert.NotEqual(t, deleteID, operationRequestID(database, containerDatabaseScaleOp, 2, ""))
	assert.Equal(t, string(database.UID), operationRequestID(database, containerDatabaseProvisionOp, 0, ""))

	database.Status.LastRetryToken = "retry-1"
	assert.NotEqual(t, string(database.UID),
		operationRequestID(database, containerDatabaseProvisionOp, 0, ""))
}

func TestDatabaseMatchesContainerDatabase(t *testing.T) {
	database := deletingContainerDatabase("postgres")
	database.Spec.KubernetesClusterRef.ExtID = "cluster-id"
	database.Spec.Namespace = "database-namespace"
	observed := &ndbv4.Database{
		Name:                   database.Name,
		KubernetesClusterExtID: "cluster-id",
		Namespace:              "database-namespace",
	}

	assert.True(t, databaseMatchesContainerDatabase(database, observed))
	observed.Namespace = "other-namespace"
	assert.False(t, databaseMatchesContainerDatabase(database, observed))
}

func TestEnsurePendingOperationPersistsStableIntent(t *testing.T) {
	database := deletingContainerDatabase("pending")
	database.DeletionTimestamp = nil
	reconciler := newContainerDatabaseTestReconciler(t, database)
	stored := &ndbv1alpha1.ContainerDatabase{}
	require.NoError(t, reconciler.Get(context.Background(), client.ObjectKeyFromObject(database), stored))

	pending, err := reconciler.ensurePendingOperation(
		context.Background(), stored, containerDatabaseScaleOp, 2, "", "",
	)
	require.NoError(t, err)

	updated := &ndbv1alpha1.ContainerDatabase{}
	require.NoError(t, reconciler.Get(context.Background(), client.ObjectKeyFromObject(database), updated))
	require.NotNil(t, updated.Status.PendingOperation)
	assert.Equal(t, pending.RequestID, updated.Status.PendingOperation.RequestID)
	assert.Equal(t, int32(2), updated.Status.PendingOperation.TargetReplicas)
}

func TestProvisionIntentIsPersistedBeforeCreateCall(t *testing.T) {
	database := deletingContainerDatabase("provision")
	database.DeletionTimestamp = nil
	database.Spec = ndbv1alpha1.ContainerDatabaseSpec{
		NDBRef:               "ndb",
		KubernetesClusterRef: ndbv1alpha1.ExtIDReference{ExtID: "cluster-id"},
		Namespace:            "database-namespace",
		CredentialsSecretRef: ndbv1alpha1.ContainerDatabaseCredentialsSecretReference{Name: "db-credentials"},
		Storage:              ndbv1alpha1.ContainerDatabaseStorage{Size: resource.MustParse("10Gi")},
		Replicas:             1,
	}
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "db-credentials", Namespace: database.Namespace},
		Data: map[string][]byte{
			"username": []byte("postgres"),
			"password": []byte("password"),
		},
	}
	reconciler := newContainerDatabaseTestReconciler(t, database, secret)
	stored := &ndbv1alpha1.ContainerDatabase{}
	require.NoError(t, reconciler.Get(context.Background(), client.ObjectKeyFromObject(database), stored))

	provider := &containerDatabaseProviderStub{
		createDatabase: func(_ context.Context, input ndbv4.CreateDatabaseInput) (*ndbv4.Operation, error) {
			persisted := &ndbv1alpha1.ContainerDatabase{}
			require.NoError(t, reconciler.Get(context.Background(), client.ObjectKeyFromObject(database), persisted))
			require.NotNil(t, persisted.Status.PendingOperation)
			assert.Equal(t, input.RequestID, persisted.Status.PendingOperation.RequestID)
			return &ndbv4.Operation{TaskExtID: "task-id"}, nil
		},
	}

	result, err := reconciler.reconcileProvision(context.Background(), stored, provider)
	require.NoError(t, err)
	assert.Positive(t, result.RequeueAfter)

	updated := &ndbv1alpha1.ContainerDatabase{}
	require.NoError(t, reconciler.Get(context.Background(), client.ObjectKeyFromObject(database), updated))
	assert.Nil(t, updated.Status.PendingOperation)
	require.NotNil(t, updated.Status.ActiveTask)
	assert.True(t, updated.Status.ExternalOperationStarted)
}

func TestReconcileDeleteWithoutExternalEvidenceRemovesFinalizer(t *testing.T) {
	database := deletingContainerDatabase("never-submitted")
	reconciler := newContainerDatabaseTestReconciler(t, database)

	_, err := reconciler.Reconcile(context.Background(), ctrl.Request{
		NamespacedName: client.ObjectKeyFromObject(database),
	})
	require.NoError(t, err)

	stored := &ndbv1alpha1.ContainerDatabase{}
	err = reconciler.Get(context.Background(), client.ObjectKeyFromObject(database), stored)
	assert.True(t, client.IgnoreNotFound(err) == nil)
	if err == nil {
		assert.NotContains(t, stored.Finalizers, ndbv1alpha1.ContainerDatabaseFinalizer)
	}
}

func TestReconcileDeleteWithExternalEvidenceWaitsForProvider(t *testing.T) {
	database := deletingContainerDatabase("submitted")
	database.Status.DatabaseExtID = "database-id"
	reconciler := newContainerDatabaseTestReconciler(t, database)

	result, err := reconciler.Reconcile(context.Background(), ctrl.Request{
		NamespacedName: client.ObjectKeyFromObject(database),
	})
	require.NoError(t, err)
	assert.Positive(t, result.RequeueAfter)

	stored := &ndbv1alpha1.ContainerDatabase{}
	require.NoError(t, reconciler.Get(context.Background(), client.ObjectKeyFromObject(database), stored))
	assert.Contains(t, stored.Finalizers, ndbv1alpha1.ContainerDatabaseFinalizer)
	assert.Equal(t, ndbv1alpha1.ContainerDatabasePhaseDeleting, stored.Status.Phase)
}

func TestReconcileDeleteUsesSavedProviderConfiguration(t *testing.T) {
	database := deletingContainerDatabase("saved-provider")
	database.Status.DatabaseExtID = "database-id"
	database.Status.ProviderSnapshot = &ndbv1alpha1.ContainerDatabaseProviderSnapshot{
		Server: "https://ndb.example.test",
		CredentialSecretRef: ndbv1alpha1.SecretReference{
			Name:      "ndb-credentials",
			Namespace: "ndb-system",
		},
	}
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "ndb-credentials", Namespace: "ndb-system"},
		Data: map[string][]byte{
			"username": []byte("admin"),
			"password": []byte("password"),
		},
	}
	reconciler := newContainerDatabaseTestReconciler(t, database, secret)
	reconciler.providerFactory = func(endpoint, username, password string, _ bool) (containerDatabaseProvider, error) {
		assert.Equal(t, "https://ndb.example.test", endpoint)
		assert.Equal(t, "admin", username)
		assert.Equal(t, "password", password)
		return &containerDatabaseProviderStub{
			getDatabase: func(context.Context, string) (*ndbv4.Database, error) {
				return nil, &ndbv4.APIError{Kind: ndbv4.ErrorKindNotFound, StatusCode: 404}
			},
			deleteDatabase: func(context.Context, ndbv4.DeleteDatabaseInput) (*ndbv4.Operation, error) {
				return nil, assert.AnError
			},
		}, nil
	}

	_, err := reconciler.Reconcile(context.Background(), ctrl.Request{
		NamespacedName: client.ObjectKeyFromObject(database),
	})
	require.NoError(t, err)

	stored := &ndbv1alpha1.ContainerDatabase{}
	err = reconciler.Get(context.Background(), client.ObjectKeyFromObject(database), stored)
	assert.NoError(t, client.IgnoreNotFound(err))
	if err == nil {
		assert.NotContains(t, stored.Finalizers, ndbv1alpha1.ContainerDatabaseFinalizer)
	}
}

func TestFailedDatabaseRequiresNewRetryToken(t *testing.T) {
	database := deletingContainerDatabase("failed")
	database.DeletionTimestamp = nil
	database.Annotations = map[string]string{
		ndbv1alpha1.ContainerDatabaseRetryAnnotation: "retry-1",
	}
	database.Status.Phase = ndbv1alpha1.ContainerDatabasePhaseFailed
	reconciler := newContainerDatabaseTestReconciler(t, database)

	result, err := reconciler.Reconcile(context.Background(), ctrl.Request{
		NamespacedName: client.ObjectKeyFromObject(database),
	})
	require.NoError(t, err)
	assert.True(t, result.Requeue)

	stored := &ndbv1alpha1.ContainerDatabase{}
	require.NoError(t, reconciler.Get(context.Background(), client.ObjectKeyFromObject(database), stored))
	assert.Equal(t, ndbv1alpha1.ContainerDatabasePhasePending, stored.Status.Phase)
	assert.Equal(t, "retry-1", stored.Status.LastRetryToken)
}

func TestDeleteConflictRotatesIntentAndDoesNotFail(t *testing.T) {
	database := deletingContainerDatabase("delete-conflict")
	database.Spec.KubernetesClusterRef.ExtID = "cluster-id"
	database.Spec.Namespace = "database-namespace"
	database.Status.DatabaseExtID = "database-id"
	reconciler := newContainerDatabaseTestReconciler(t, database)
	stored := &ndbv1alpha1.ContainerDatabase{}
	require.NoError(t, reconciler.Get(context.Background(), client.ObjectKeyFromObject(database), stored))

	var deleteInput ndbv4.DeleteDatabaseInput
	provider := &containerDatabaseProviderStub{
		getDatabase: func(context.Context, string) (*ndbv4.Database, error) {
			return &ndbv4.Database{
				ExtID:                  "database-id",
				ETag:                   "etag",
				Name:                   database.Name,
				KubernetesClusterExtID: "cluster-id",
				Namespace:              "database-namespace",
			}, nil
		},
		deleteDatabase: func(_ context.Context, input ndbv4.DeleteDatabaseInput) (*ndbv4.Operation, error) {
			deleteInput = input
			persisted := &ndbv1alpha1.ContainerDatabase{}
			require.NoError(t, reconciler.Get(context.Background(), client.ObjectKeyFromObject(database), persisted))
			require.NotNil(t, persisted.Status.PendingOperation)
			assert.Equal(t, input.RequestID, persisted.Status.PendingOperation.RequestID)
			return nil, &ndbv4.APIError{Kind: ndbv4.ErrorKindConflict, StatusCode: 412, Message: "stale ETag"}
		},
	}

	result, err := reconciler.reconcileDelete(context.Background(), stored, provider)
	require.NoError(t, err)
	assert.Positive(t, result.RequeueAfter)
	assert.NotEmpty(t, deleteInput.RequestID)

	updated := &ndbv1alpha1.ContainerDatabase{}
	require.NoError(t, reconciler.Get(context.Background(), client.ObjectKeyFromObject(database), updated))
	assert.Equal(t, ndbv1alpha1.ContainerDatabasePhaseDeleting, updated.Status.Phase)
	assert.Nil(t, updated.Status.PendingOperation)
}

func TestDeleteRejectsMismatchedExternalIdentity(t *testing.T) {
	database := deletingContainerDatabase("identity-mismatch")
	database.Spec.KubernetesClusterRef.ExtID = "cluster-id"
	database.Spec.Namespace = "database-namespace"
	database.Status.DatabaseExtID = "database-id"
	reconciler := newContainerDatabaseTestReconciler(t, database)
	stored := &ndbv1alpha1.ContainerDatabase{}
	require.NoError(t, reconciler.Get(context.Background(), client.ObjectKeyFromObject(database), stored))

	deleteCalled := false
	provider := &containerDatabaseProviderStub{
		getDatabase: func(context.Context, string) (*ndbv4.Database, error) {
			return &ndbv4.Database{
				ExtID:                  "database-id",
				Name:                   database.Name,
				KubernetesClusterExtID: "different-cluster",
				Namespace:              "database-namespace",
			}, nil
		},
		deleteDatabase: func(context.Context, ndbv4.DeleteDatabaseInput) (*ndbv4.Operation, error) {
			deleteCalled = true
			return nil, assert.AnError
		},
	}

	result, err := reconciler.reconcileDelete(context.Background(), stored, provider)
	require.NoError(t, err)
	assert.Positive(t, result.RequeueAfter)
	assert.False(t, deleteCalled)
}

func TestTerminalDeleteRequiresNewRetryToken(t *testing.T) {
	database := deletingContainerDatabase("terminal-delete")
	database.Spec.KubernetesClusterRef.ExtID = "cluster-id"
	database.Spec.Namespace = "database-namespace"
	database.Status.DatabaseExtID = "database-id"
	reconciler := newContainerDatabaseTestReconciler(t, database)
	stored := &ndbv1alpha1.ContainerDatabase{}
	require.NoError(t, reconciler.Get(context.Background(), client.ObjectKeyFromObject(database), stored))

	provider := &containerDatabaseProviderStub{
		getDatabase: func(context.Context, string) (*ndbv4.Database, error) {
			return &ndbv4.Database{
				ExtID:                  "database-id",
				ETag:                   "etag",
				Name:                   database.Name,
				KubernetesClusterExtID: "cluster-id",
				Namespace:              "database-namespace",
			}, nil
		},
		deleteDatabase: func(context.Context, ndbv4.DeleteDatabaseInput) (*ndbv4.Operation, error) {
			return nil, &ndbv4.APIError{Kind: ndbv4.ErrorKindTerminal, StatusCode: 400, Message: "invalid delete"}
		},
	}

	result, err := reconciler.reconcileDelete(context.Background(), stored, provider)
	require.NoError(t, err)
	assert.False(t, result.Requeue)

	blocked := &ndbv1alpha1.ContainerDatabase{}
	require.NoError(t, reconciler.Get(context.Background(), client.ObjectKeyFromObject(database), blocked))
	assert.Nil(t, blocked.Status.PendingOperation)

	blocked.Annotations = map[string]string{
		ndbv1alpha1.ContainerDatabaseRetryAnnotation: "retry-1",
	}
	require.NoError(t, reconciler.Update(context.Background(), blocked))

	result, err = reconciler.Reconcile(context.Background(), ctrl.Request{
		NamespacedName: client.ObjectKeyFromObject(database),
	})
	require.NoError(t, err)
	assert.True(t, result.Requeue)
	require.NoError(t, reconciler.Get(context.Background(), client.ObjectKeyFromObject(database), blocked))
	assert.Equal(t, "retry-1", blocked.Status.LastRetryToken)
}
