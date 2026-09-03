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
	"fmt"
	"strings"

	"github.com/google/uuid"
	ndbv1alpha1 "github.com/nutanix-cloud-native/ndb-operator/api/v1alpha1"
	ndbv4 "github.com/nutanix-cloud-native/ndb-operator/ndb_api_v4"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/util/retry"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
)

func (r *ContainerDatabaseReconciler) createInput(
	ctx context.Context,
	database *ndbv1alpha1.ContainerDatabase,
) (ndbv4.CreateDatabaseInput, string, error) {
	secret := &corev1.Secret{}
	if err := r.Get(ctx, types.NamespacedName{
		Name:      database.Spec.CredentialsSecretRef.Name,
		Namespace: database.Namespace,
	}, secret); err != nil {
		return ndbv4.CreateDatabaseInput{}, "", err
	}
	usernameKey := database.Spec.CredentialsSecretRef.UsernameKey
	if usernameKey == "" {
		usernameKey = "username"
	}
	passwordKey := database.Spec.CredentialsSecretRef.PasswordKey
	if passwordKey == "" {
		passwordKey = "password"
	}
	username := string(secret.Data[usernameKey])
	password := string(secret.Data[passwordKey])
	if username == "" || password == "" {
		return ndbv4.CreateDatabaseInput{}, "", fmt.Errorf("database username or password is empty")
	}
	// convert size to bytes
	size, exact := database.Spec.Storage.Size.AsInt64()
	if !exact {
		return ndbv4.CreateDatabaseInput{}, "", fmt.Errorf("storage size must resolve to whole bytes")
	}
	readReplicas, syncReplicas := ndbV4ReplicaCounts(database.Spec.Replicas)
	input := ndbv4.CreateDatabaseInput{
		RequestID:              string(database.UID),
		Name:                   database.Name,
		Description:            database.Spec.Description,
		KubernetesClusterExtID: database.Spec.KubernetesClusterRef.ExtID,
		Namespace:              database.Spec.Namespace,
		RequestedIPAddress:     database.Spec.RequestedIP,
		Postgres: ndbv4.PostgresClusterInput{
			DatabaseUsername:               username,
			DatabasePassword:               password,
			AllocatedSizeBytes:             &size,
			ComputeProfileExtID:            database.Spec.Profiles.Compute.ExtID,
			SoftwareProfileExtID:           database.Spec.Profiles.Software.ExtID,
			DatabaseParametersProfileExtID: database.Spec.Profiles.DatabaseParameters.ExtID,
			NumReadReplicas:                &readReplicas,
			NumSyncReplicas:                &syncReplicas,
		},
	}
	if database.Spec.Profiles.Network != nil {
		input.Postgres.NetworkProfileExtID = database.Spec.Profiles.Network.ExtID
	}
	for _, property := range database.Spec.DatabaseProperties {
		input.Postgres.DatabaseProperties = append(input.Postgres.DatabaseProperties, ndbv4.DatabaseProperty{
			Key: property.Key, Value: property.Value,
		})
	}
	return input, secret.ResourceVersion, nil
}

func scaleInput(
	database *ndbv1alpha1.ContainerDatabase,
	observed *ndbv4.Database,
	targetReplicas int32,
) ndbv4.UpdateDatabaseInput {
	return ndbv4.UpdateDatabaseInput{
		RequestID:              operationRequestID(database, containerDatabaseScaleOp, targetReplicas, ""),
		ExtID:                  observed.ExtID,
		ETag:                   observed.ETag,
		Name:                   observed.Name,
		Description:            observed.Description,
		KubernetesClusterExtID: observed.KubernetesClusterExtID,
		Namespace:              observed.Namespace,
		NumReadReplicas:        int(targetReplicas - 1),
	}
}

func ndbV4ReplicaCounts(replicas int32) (readReplicas, syncReplicas int) {
	if replicas < 1 {
		replicas = 1
	}
	readReplicas = int(replicas - 1)
	if replicas > 1 {
		syncReplicas = 1
	}
	return readReplicas, syncReplicas
}

func observedReplicas(database *ndbv4.Database) int32 {
	if database == nil {
		return 0
	}
	return int32(database.NumReadReplicas + 1)
}

func databaseMatchesContainerDatabase(
	database *ndbv1alpha1.ContainerDatabase,
	observed *ndbv4.Database,
) bool {
	return observed != nil &&
		observed.Name == database.Name &&
		observed.KubernetesClusterExtID == database.Spec.KubernetesClusterRef.ExtID &&
		observed.Namespace == database.Spec.Namespace
}

func (r *ContainerDatabaseReconciler) providerFor(
	ctx context.Context,
	database *ndbv1alpha1.ContainerDatabase,
) (containerDatabaseProvider, *ndbv1alpha1.ContainerDatabaseProviderSnapshot, error) {
	server := &ndbv1alpha1.NDBServer{}
	if err := r.Get(ctx, types.NamespacedName{Name: database.Spec.NDBRef}, server); err != nil {
		return nil, nil, err
	}
	username, password, _, err := getNDBCredentialsFromSecret(ctx, r.Client, server.Spec.CredentialSecretRef)
	if err != nil {
		return nil, nil, err
	}
	provider, err := r.providerFactory(server.Spec.Server, username, password, server.Spec.SkipCertificateVerification)
	if err != nil {
		return nil, nil, err
	}
	return provider, &ndbv1alpha1.ContainerDatabaseProviderSnapshot{
		Server:                      server.Spec.Server,
		CredentialSecretRef:         server.Spec.CredentialSecretRef,
		SkipCertificateVerification: server.Spec.SkipCertificateVerification,
	}, nil
}

func (r *ContainerDatabaseReconciler) providerFromSnapshot(
	ctx context.Context,
	snapshot *ndbv1alpha1.ContainerDatabaseProviderSnapshot,
) (containerDatabaseProvider, error) {
	if snapshot == nil {
		return nil, fmt.Errorf("no saved NDB provider configuration is available")
	}
	username, password, _, err := getNDBCredentialsFromSecret(ctx, r.Client, snapshot.CredentialSecretRef)
	if err != nil {
		return nil, err
	}
	return r.providerFactory(snapshot.Server, username, password, snapshot.SkipCertificateVerification)
}

func (r *ContainerDatabaseReconciler) patchStatus(
	ctx context.Context,
	database *ndbv1alpha1.ContainerDatabase,
	mutate func(*ndbv1alpha1.ContainerDatabaseStatus),
) error {
	key := client.ObjectKeyFromObject(database)
	firstAttempt := true
	return retry.RetryOnConflict(retry.DefaultRetry, func() error {
		current := database
		if !firstAttempt {
			current = &ndbv1alpha1.ContainerDatabase{}
			if err := r.Get(ctx, key, current); err != nil {
				return err
			}
		}
		firstAttempt = false

		before := current.DeepCopy()
		mutate(&current.Status)
		if equality.Semantic.DeepEqual(before.Status, current.Status) {
			*database = *current.DeepCopy()
			return nil
		}
		if err := r.Status().Patch(ctx, current, client.MergeFrom(before)); err != nil {
			return err
		}
		*database = *current.DeepCopy()
		return nil
	})
}

func (r *ContainerDatabaseReconciler) persistProviderSnapshot(
	ctx context.Context,
	database *ndbv1alpha1.ContainerDatabase,
	snapshot *ndbv1alpha1.ContainerDatabaseProviderSnapshot,
) error {
	if snapshot == nil || equality.Semantic.DeepEqual(database.Status.ProviderSnapshot, snapshot) {
		return nil
	}
	return r.patchStatus(ctx, database, func(status *ndbv1alpha1.ContainerDatabaseStatus) {
		status.ProviderSnapshot = snapshot
	})
}

func operationRequestID(
	database *ndbv1alpha1.ContainerDatabase,
	operation string,
	targetReplicas int32,
	attemptKey string,
) string {
	if operation == containerDatabaseProvisionOp && database.Status.LastRetryToken == "" && attemptKey == "" {
		return string(database.UID)
	}
	return uuid.NewSHA1(uuid.NameSpaceOID, fmt.Appendf(
		nil, "%s:%s:%d:%d:%s:%s", database.UID, operation, database.Generation,
		targetReplicas, database.Status.LastRetryToken, attemptKey,
	)).String()
}

func (r *ContainerDatabaseReconciler) ensurePendingOperation(
	ctx context.Context,
	database *ndbv1alpha1.ContainerDatabase,
	operation string,
	targetReplicas int32,
	attemptKey string,
	inputResourceVersion string,
) (*ndbv1alpha1.ContainerDatabasePendingOperation, error) {
	if pending := database.Status.PendingOperation; pending != nil {
		if pending.Operation != operation || pending.TargetReplicas != targetReplicas {
			return nil, fmt.Errorf(
				"cannot submit %s operation while %s operation is pending",
				operation, pending.Operation,
			)
		}
		return pending, nil
	}

	pending := &ndbv1alpha1.ContainerDatabasePendingOperation{
		Operation:            operation,
		RequestID:            operationRequestID(database, operation, targetReplicas, attemptKey),
		ETag:                 attemptKey,
		InputResourceVersion: inputResourceVersion,
		TargetReplicas:       targetReplicas,
		Generation:           database.Generation,
		StartedAt:            metav1.Now(),
	}
	if err := r.patchStatus(ctx, database, func(status *ndbv1alpha1.ContainerDatabaseStatus) {
		status.PendingOperation = pending
	}); err != nil {
		return nil, err
	}
	if !database.DeletionTimestamp.IsZero() && operation != containerDatabaseDeleteOp {
		return nil, fmt.Errorf("resource entered deletion before %s could be submitted", operation)
	}
	return pending, nil
}

func hasExternalOperationEvidence(database *ndbv1alpha1.ContainerDatabase) bool {
	return database.Status.DatabaseExtID != "" ||
		database.Status.ActiveTask != nil ||
		database.Status.PendingOperation != nil ||
		database.Status.ExternalOperationStarted
}

func hasProvisionOperation(database *ndbv1alpha1.ContainerDatabase) bool {
	return (database.Status.ActiveTask != nil &&
		database.Status.ActiveTask.Operation == containerDatabaseProvisionOp) ||
		(database.Status.PendingOperation != nil &&
			database.Status.PendingOperation.Operation == containerDatabaseProvisionOp)
}

func annotationIsTrue(database *ndbv1alpha1.ContainerDatabase, key string) bool {
	return strings.EqualFold(strings.TrimSpace(database.Annotations[key]), "true")
}

func retryAnnotationToken(database *ndbv1alpha1.ContainerDatabase) string {
	return strings.TrimSpace(database.Annotations[ndbv1alpha1.ContainerDatabaseRetryAnnotation])
}

func (r *ContainerDatabaseReconciler) abandonDeletion(
	ctx context.Context,
	database *ndbv1alpha1.ContainerDatabase,
	message string,
) (ctrl.Result, error) {
	r.recorder.Event(database, corev1.EventTypeWarning, "DeprovisioningAbandoned", message)
	patch := client.MergeFrom(database.DeepCopy())
	controllerutil.RemoveFinalizer(database, ndbv1alpha1.ContainerDatabaseFinalizer)
	if err := r.Patch(ctx, database, patch); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, nil
}

func (r *ContainerDatabaseReconciler) waitForDeletionIntervention(
	ctx context.Context,
	database *ndbv1alpha1.ContainerDatabase,
	reason string,
	err error,
) (ctrl.Result, error) {
	if patchErr := r.patchStatus(ctx, database, func(status *ndbv1alpha1.ContainerDatabaseStatus) {
		status.ObservedGeneration = database.Generation
		status.Phase = ndbv1alpha1.ContainerDatabasePhaseDeleting
		setContainerDatabaseCondition(status, metav1.ConditionFalse, reason, err.Error(), database.Generation)
	}); patchErr != nil {
		return ctrl.Result{}, patchErr
	}
	r.recorder.Event(database, corev1.EventTypeWarning, reason, err.Error())
	return ctrl.Result{RequeueAfter: containerDatabaseReadyRefresh}, nil
}

func (r *ContainerDatabaseReconciler) blockDeletion(
	ctx context.Context,
	database *ndbv1alpha1.ContainerDatabase,
	err error,
) (ctrl.Result, error) {
	if patchErr := r.patchStatus(ctx, database, func(status *ndbv1alpha1.ContainerDatabaseStatus) {
		status.ObservedGeneration = database.Generation
		status.Phase = ndbv1alpha1.ContainerDatabasePhaseDeleting
		status.PendingOperation = nil
		status.LastRetryToken = retryAnnotationToken(database)
		setContainerDatabaseCondition(status, metav1.ConditionFalse, "DeprovisioningFailed",
			err.Error(), database.Generation)
	}); patchErr != nil {
		return ctrl.Result{}, patchErr
	}
	r.recorder.Event(database, corev1.EventTypeWarning, "DeprovisioningFailed", err.Error())
	return ctrl.Result{}, nil
}

func (r *ContainerDatabaseReconciler) recoverBlockedDeletion(
	ctx context.Context,
	database *ndbv1alpha1.ContainerDatabase,
) (bool, ctrl.Result, error) {
	condition := meta.FindStatusCondition(database.Status.Conditions, containerDatabaseReadyType)
	if condition == nil || condition.Reason != "DeprovisioningFailed" {
		return false, ctrl.Result{}, nil
	}
	retryToken := retryAnnotationToken(database)
	if retryToken == "" || retryToken == database.Status.LastRetryToken {
		return true, ctrl.Result{}, nil
	}
	if err := r.patchStatus(ctx, database, func(status *ndbv1alpha1.ContainerDatabaseStatus) {
		status.LastRetryToken = retryToken
		setContainerDatabaseCondition(status, metav1.ConditionFalse, "DeletionRetryRequested",
			"Retrying the failed database deletion", database.Generation)
	}); err != nil {
		return true, ctrl.Result{}, err
	}
	r.recorder.Event(database, corev1.EventTypeNormal, "DeletionRetryRequested",
		"Retrying the failed database deletion")
	return true, ctrl.Result{Requeue: true}, nil
}

func (r *ContainerDatabaseReconciler) recoverFailedDatabase(
	ctx context.Context,
	database *ndbv1alpha1.ContainerDatabase,
) (bool, ctrl.Result, error) {
	if database.Status.Phase != ndbv1alpha1.ContainerDatabasePhaseFailed {
		return false, ctrl.Result{}, nil
	}
	retryToken := retryAnnotationToken(database)
	if retryToken == "" || retryToken == database.Status.LastRetryToken {
		return true, ctrl.Result{}, nil
	}
	if err := r.patchStatus(ctx, database, func(status *ndbv1alpha1.ContainerDatabaseStatus) {
		status.ObservedGeneration = database.Generation
		status.Phase = ndbv1alpha1.ContainerDatabasePhasePending
		status.ActiveTask = nil
		status.PendingOperation = nil
		status.LastRetryToken = retryToken
		setContainerDatabaseCondition(status, metav1.ConditionFalse, "RetryRequested",
			"Retrying the failed database operation", database.Generation)
	}); err != nil {
		return true, ctrl.Result{}, err
	}
	r.recorder.Event(database, corev1.EventTypeNormal, "RetryRequested", "Retrying the failed database operation")
	return true, ctrl.Result{Requeue: true}, nil
}

func (r *ContainerDatabaseReconciler) fail(
	ctx context.Context,
	database *ndbv1alpha1.ContainerDatabase,
	reason string,
	err error,
) (ctrl.Result, error) {
	patchErr := r.patchStatus(ctx, database, func(status *ndbv1alpha1.ContainerDatabaseStatus) {
		status.ObservedGeneration = database.Generation
		status.Phase = ndbv1alpha1.ContainerDatabasePhaseFailed
		status.ActiveTask = nil
		status.PendingOperation = nil
		status.LastRetryToken = retryAnnotationToken(database)
		setContainerDatabaseCondition(status, metav1.ConditionFalse, reason, err.Error(), database.Generation)
	})
	if patchErr != nil {
		return ctrl.Result{}, patchErr
	}
	r.recorder.Event(database, corev1.EventTypeWarning, reason, err.Error())
	return ctrl.Result{}, nil
}

func (r *ContainerDatabaseReconciler) waitForDependency(
	ctx context.Context,
	database *ndbv1alpha1.ContainerDatabase,
	reason string,
	err error,
) (ctrl.Result, error) {
	patchErr := r.patchStatus(ctx, database, func(status *ndbv1alpha1.ContainerDatabaseStatus) {
		status.ObservedGeneration = database.Generation
		if database.DeletionTimestamp.IsZero() {
			status.Phase = ndbv1alpha1.ContainerDatabasePhasePending
		} else {
			status.Phase = ndbv1alpha1.ContainerDatabasePhaseDeleting
		}
		setContainerDatabaseCondition(status, metav1.ConditionFalse, reason, err.Error(), database.Generation)
	})
	if patchErr != nil {
		return ctrl.Result{}, patchErr
	}
	return ctrl.Result{RequeueAfter: containerDatabaseRequeueAfter}, nil
}

func (r *ContainerDatabaseReconciler) removeFinalizer(
	ctx context.Context,
	database *ndbv1alpha1.ContainerDatabase,
) (ctrl.Result, error) {
	patch := client.MergeFrom(database.DeepCopy())
	controllerutil.RemoveFinalizer(database, ndbv1alpha1.ContainerDatabaseFinalizer)
	if err := r.Patch(ctx, database, patch); err != nil {
		return ctrl.Result{}, err
	}
	r.recorder.Event(database, corev1.EventTypeNormal, "DeprovisioningCompleted", "Database deprovisioning completed")
	return ctrl.Result{}, nil
}

func taskStatus(operation *ndbv4.Operation, operationName string) *ndbv1alpha1.ContainerDatabaseTaskStatus {
	status := &ndbv1alpha1.ContainerDatabaseTaskStatus{Operation: operationName}
	if operation == nil {
		return status
	}
	status.ExtID = operation.TaskExtID
	for _, link := range operation.Links {
		rel := strings.ToLower(link.Rel)
		if strings.Contains(rel, "task") || strings.Contains(strings.ToLower(link.Href), "/tasks/") {
			status.TaskURI = link.Href
			break
		}
	}
	return status
}

func serviceConnectivity(service *ndbv4.KubernetesServiceResource) *ndbv1alpha1.ContainerDatabaseServiceConnectivity {
	if service == nil {
		return nil
	}
	endpoint := service.Host
	if endpoint == "" {
		endpoint = service.Name
	}
	return &ndbv1alpha1.ContainerDatabaseServiceConnectivity{
		ServiceName: service.Name,
		Host:        service.Host,
		Endpoint:    endpoint,
		Port:        int32(service.Port),
	}
}

func phaseFromNDBV4Status(status string) ndbv1alpha1.ContainerDatabasePhase {
	switch strings.ToUpper(status) {
	case "READY":
		return ndbv1alpha1.ContainerDatabasePhaseReady
	case "ERROR":
		return ndbv1alpha1.ContainerDatabasePhaseFailed
	case "DELETING", "DELETED":
		return ndbv1alpha1.ContainerDatabasePhaseDeleting
	case "UPDATING":
		return ndbv1alpha1.ContainerDatabasePhaseScaling
	default:
		return ndbv1alpha1.ContainerDatabasePhaseProvisioning
	}
}

func setContainerDatabaseCondition(
	status *ndbv1alpha1.ContainerDatabaseStatus,
	conditionStatus metav1.ConditionStatus,
	reason, message string,
	generation int64,
) {
	meta.SetStatusCondition(&status.Conditions, metav1.Condition{
		Type:               containerDatabaseReadyType,
		Status:             conditionStatus,
		ObservedGeneration: generation,
		Reason:             reason,
		Message:            message,
	})
}
