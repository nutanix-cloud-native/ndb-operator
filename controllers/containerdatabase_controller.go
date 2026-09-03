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
	"time"

	ndbv1alpha1 "github.com/nutanix-cloud-native/ndb-operator/api/v1alpha1"
	ndbv4 "github.com/nutanix-cloud-native/ndb-operator/ndb_api_v4"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
)

const (
	containerDatabaseRequeueAfter = 15 * time.Second
	containerDatabaseReadyRefresh = 60 * time.Second
	containerDatabaseReadyType    = "Ready"
	containerDatabaseProvisionOp  = "Provision"
	containerDatabaseScaleOp      = "Scale"
	containerDatabaseDeleteOp     = "Delete"
)

// +kubebuilder:rbac:groups="",resources=events,verbs=create;patch
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch
// +kubebuilder:rbac:groups=ndb.nutanix.com,resources=ndbservers,verbs=get;list;watch
// +kubebuilder:rbac:groups=ndb.nutanix.com,resources=containerdatabases,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=ndb.nutanix.com,resources=containerdatabases/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=ndb.nutanix.com,resources=containerdatabases/finalizers,verbs=update
// +kubebuilder:rbac:groups=ndb.nutanix.com,resources=containerdatabases/scale,verbs=get;update;patch

type containerDatabaseProvider interface {
	CreateDatabase(context.Context, ndbv4.CreateDatabaseInput) (*ndbv4.Operation, error)
	UpdateDatabase(context.Context, ndbv4.UpdateDatabaseInput) (*ndbv4.Operation, error)
	ListDatabases(context.Context) ([]ndbv4.Database, error)
	FindDatabaseByName(context.Context, string) (*ndbv4.Database, error)
	GetDatabase(context.Context, string) (*ndbv4.Database, error)
	DeleteDatabase(context.Context, ndbv4.DeleteDatabaseInput) (*ndbv4.Operation, error)
	GetTask(context.Context, string) (*ndbv4.Task, error)
}

type containerDatabaseProviderFactory func(endpoint, username, password string, skipTLSVerification bool) (containerDatabaseProvider, error)

// ContainerDatabaseReconciler reconciles a ContainerDatabase object.
type ContainerDatabaseReconciler struct {
	client.Client
	Scheme          *runtime.Scheme
	recorder        record.EventRecorder
	providerFactory containerDatabaseProviderFactory
}

// Reconcile drives asynchronous PostgreSQL container database provisioning, scaling, and deletion.
func (r *ContainerDatabaseReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	database := &ndbv1alpha1.ContainerDatabase{}
	if err := r.Get(ctx, req.NamespacedName, database); err != nil {
		if apierrors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	if !database.DeletionTimestamp.IsZero() && !controllerutil.ContainsFinalizer(database, ndbv1alpha1.ContainerDatabaseFinalizer) {
		return ctrl.Result{}, nil
	}
	if database.DeletionTimestamp.IsZero() && !controllerutil.ContainsFinalizer(database, ndbv1alpha1.ContainerDatabaseFinalizer) {
		patch := client.MergeFrom(database.DeepCopy())
		controllerutil.AddFinalizer(database, ndbv1alpha1.ContainerDatabaseFinalizer)
		if err := r.Patch(ctx, database, patch); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{}, nil
	}

	deleting := !database.DeletionTimestamp.IsZero()
	if deleting && annotationIsTrue(database, ndbv1alpha1.ContainerDatabaseAbandonAnnotation) {
		return r.abandonDeletion(ctx, database,
			"Database cleanup was explicitly abandoned; the external NDB database may still exist")
	}
	if deleting && !hasExternalOperationEvidence(database) {
		return r.removeFinalizer(ctx, database)
	}
	if deleting {
		if handled, result, err := r.recoverBlockedDeletion(ctx, database); handled {
			return result, err
		}
	}
	if !deleting {
		handled, result, err := r.recoverFailedDatabase(ctx, database)
		if handled {
			return result, err
		}
	}

	provider, snapshot, err := r.providerFor(ctx, database)
	if err != nil && deleting {
		if savedProvider, savedErr := r.providerFromSnapshot(ctx, database.Status.ProviderSnapshot); savedErr == nil {
			provider = savedProvider
			err = nil
		}
	}
	if err != nil {
		return r.waitForDependency(ctx, database, "ProviderConfigurationFailed", err)
	}
	if err := r.persistProviderSnapshot(ctx, database, snapshot); err != nil {
		return ctrl.Result{}, err
	}
	if deleting != !database.DeletionTimestamp.IsZero() {
		return ctrl.Result{Requeue: true}, nil
	}

	if deleting {
		return r.reconcileDelete(ctx, database, provider)
	}
	return r.reconcileProvision(ctx, database, provider)
}

func (r *ContainerDatabaseReconciler) reconcileProvision(
	ctx context.Context,
	database *ndbv1alpha1.ContainerDatabase,
	provider containerDatabaseProvider,
) (ctrl.Result, error) {
	if database.Status.Phase == ndbv1alpha1.ContainerDatabasePhaseFailed {
		return ctrl.Result{}, nil
	}

	if database.Status.ActiveTask != nil {
		switch database.Status.ActiveTask.Operation {
		case containerDatabaseProvisionOp, containerDatabaseScaleOp:
			operation := database.Status.ActiveTask.Operation
			complete, result, err := r.observeTask(ctx, database, provider, false)
			if err != nil {
				return result, err
			}
			if !complete {
				if operation == containerDatabaseScaleOp && database.Status.DatabaseExtID != "" {
					observed, getErr := provider.GetDatabase(ctx, database.Status.DatabaseExtID)
					if getErr != nil {
						return ctrl.Result{}, getErr
					}
					if refreshErr := r.refreshScalingStatus(ctx, database, observed); refreshErr != nil {
						return ctrl.Result{}, refreshErr
					}
				}
				return result, nil
			}
		}
	}

	if database.Status.DatabaseExtID != "" {
		observed, err := provider.GetDatabase(ctx, database.Status.DatabaseExtID)
		if err != nil {
			if ndbv4.IsNotFound(err) {
				return r.fail(ctx, database, "DatabaseNotFound",
					fmt.Errorf("NDB v4 database %q no longer exists", database.Status.DatabaseExtID))
			}
			return ctrl.Result{}, err
		}
		if !databaseMatchesContainerDatabase(database, observed) {
			return r.fail(ctx, database, "DatabaseIdentityConflict",
				fmt.Errorf("NDB database %q does not match Kubernetes cluster %q and namespace %q",
					database.Name, database.Spec.KubernetesClusterRef.ExtID, database.Spec.Namespace))
		}
		return r.publishDatabase(ctx, database, provider, observed)
	}

	if database.Status.ActiveTask != nil {
		observed, err := provider.FindDatabaseByName(ctx, database.Name)
		if err != nil {
			if ndbv4.IsNotFound(err) {
				return ctrl.Result{RequeueAfter: containerDatabaseRequeueAfter}, nil
			}
			return ctrl.Result{}, err
		}
		if !databaseMatchesContainerDatabase(database, observed) {
			return r.fail(ctx, database, "DatabaseIdentityConflict",
				fmt.Errorf("NDB database %q does not match Kubernetes cluster %q and namespace %q",
					database.Name, database.Spec.KubernetesClusterRef.ExtID, database.Spec.Namespace))
		}
		return r.publishDatabase(ctx, database, provider, observed)
	}

	if database.Status.ExternalOperationStarted {
		observed, err := provider.FindDatabaseByName(ctx, database.Name)
		if err == nil {
			if !databaseMatchesContainerDatabase(database, observed) {
				return r.fail(ctx, database, "DatabaseIdentityConflict",
					fmt.Errorf("NDB database %q does not match Kubernetes cluster %q and namespace %q",
						database.Name, database.Spec.KubernetesClusterRef.ExtID, database.Spec.Namespace))
			}
			if patchErr := r.patchStatus(ctx, database, func(status *ndbv1alpha1.ContainerDatabaseStatus) {
				status.DatabaseExtID = observed.ExtID
				status.PendingOperation = nil
			}); patchErr != nil {
				return ctrl.Result{}, patchErr
			}
			return r.publishDatabase(ctx, database, provider, observed)
		}
		if !ndbv4.IsNotFound(err) {
			return ctrl.Result{}, err
		}
	}

	input, inputResourceVersion, err := r.createInput(ctx, database)
	if err != nil {
		return r.waitForDependency(ctx, database, "InvalidCredentials", err)
	}
	if existing := database.Status.PendingOperation; existing != nil &&
		existing.Operation == containerDatabaseProvisionOp &&
		existing.InputResourceVersion != "" &&
		existing.InputResourceVersion != inputResourceVersion {
		if patchErr := r.patchStatus(ctx, database, func(status *ndbv1alpha1.ContainerDatabaseStatus) {
			status.ExternalOperationStarted = true
		}); patchErr != nil {
			return ctrl.Result{}, patchErr
		}
		return r.fail(ctx, database, "ProvisioningInputChanged",
			fmt.Errorf("database credentials Secret changed while provisioning was uncertain; "+
				"set a new %q token after verifying NDB state", ndbv1alpha1.ContainerDatabaseRetryAnnotation))
	}
	targetReplicas := database.Spec.Replicas
	if existing := database.Status.PendingOperation; existing != nil &&
		existing.Operation == containerDatabaseProvisionOp && existing.TargetReplicas > 0 {
		targetReplicas = existing.TargetReplicas
	}
	pending, err := r.ensurePendingOperation(
		ctx, database, containerDatabaseProvisionOp, targetReplicas, "", inputResourceVersion,
	)
	if err != nil {
		return ctrl.Result{}, err
	}
	input, inputResourceVersion, err = r.createInput(ctx, database)
	if err != nil {
		return r.waitForDependency(ctx, database, "InvalidCredentials", err)
	}
	if pending.InputResourceVersion != "" && pending.InputResourceVersion != inputResourceVersion {
		if patchErr := r.patchStatus(ctx, database, func(status *ndbv1alpha1.ContainerDatabaseStatus) {
			status.ExternalOperationStarted = true
		}); patchErr != nil {
			return ctrl.Result{}, patchErr
		}
		return r.fail(ctx, database, "ProvisioningInputChanged",
			fmt.Errorf("database credentials Secret changed while persisting provisioning intent; "+
				"set a new %q token after verifying NDB state", ndbv1alpha1.ContainerDatabaseRetryAnnotation))
	}
	input.RequestID = pending.RequestID
	readReplicas, syncReplicas := ndbV4ReplicaCounts(pending.TargetReplicas)
	input.Postgres.NumReadReplicas = &readReplicas
	input.Postgres.NumSyncReplicas = &syncReplicas
	operation, err := provider.CreateDatabase(ctx, input)
	if err != nil {
		if ndbv4.IsConflict(err) {
			observed, findErr := provider.FindDatabaseByName(ctx, database.Name)
			if findErr == nil {
				if !databaseMatchesContainerDatabase(database, observed) {
					return r.fail(ctx, database, "DatabaseIdentityConflict",
						fmt.Errorf("NDB database %q exists but does not match Kubernetes cluster %q and namespace %q",
							database.Name, database.Spec.KubernetesClusterRef.ExtID, database.Spec.Namespace))
				}
				if patchErr := r.patchStatus(ctx, database, func(status *ndbv1alpha1.ContainerDatabaseStatus) {
					status.DatabaseExtID = observed.ExtID
					status.PendingOperation = nil
					status.ExternalOperationStarted = true
				}); patchErr != nil {
					return ctrl.Result{}, patchErr
				}
				return r.publishDatabase(ctx, database, provider, observed)
			}
			if ndbv4.IsNotFound(findErr) {
				return ctrl.Result{RequeueAfter: containerDatabaseRequeueAfter}, nil
			}
			return ctrl.Result{}, findErr
		}
		if ndbv4.IsTerminal(err) {
			return r.fail(ctx, database, "ProvisioningFailed", err)
		}
		return ctrl.Result{}, err
	}

	task := taskStatus(operation, containerDatabaseProvisionOp)
	if err := r.patchStatus(ctx, database, func(status *ndbv1alpha1.ContainerDatabaseStatus) {
		status.ObservedGeneration = database.Generation
		status.Phase = ndbv1alpha1.ContainerDatabasePhaseProvisioning
		status.ActiveTask = task
		status.PendingOperation = nil
		status.ExternalOperationStarted = true
		setContainerDatabaseCondition(status, metav1.ConditionFalse, "Provisioning",
			"NDB accepted the database provisioning request", database.Generation)
	}); err != nil {
		return ctrl.Result{}, err
	}
	r.recorder.Event(database, corev1.EventTypeNormal, "ProvisioningStarted", "NDB accepted the database provisioning request")
	return ctrl.Result{RequeueAfter: containerDatabaseRequeueAfter}, nil
}

func (r *ContainerDatabaseReconciler) reconcileDelete(
	ctx context.Context,
	database *ndbv1alpha1.ContainerDatabase,
	provider containerDatabaseProvider,
) (ctrl.Result, error) {
	hadProvisionTask := hasProvisionOperation(database)
	if database.Status.ActiveTask != nil {
		switch database.Status.ActiveTask.Operation {
		case containerDatabaseProvisionOp:
			complete, result, err := r.observeTask(ctx, database, provider, true)
			if err != nil || !complete {
				return result, err
			}
		case containerDatabaseScaleOp:
			targetReplicas := database.Status.ActiveTask.TargetReplicas
			complete, result, err := r.observeTask(ctx, database, provider, true)
			if err != nil || !complete {
				return result, err
			}
			observed, getErr := provider.GetDatabase(ctx, database.Status.DatabaseExtID)
			if ndbv4.IsNotFound(getErr) {
				return r.removeFinalizer(ctx, database)
			}
			if getErr != nil {
				return ctrl.Result{}, getErr
			}
			if database.Status.ActiveTask != nil &&
				phaseFromNDBV4Status(observed.Status) != ndbv1alpha1.ContainerDatabasePhaseFailed &&
				observedReplicas(observed) < targetReplicas {
				return ctrl.Result{RequeueAfter: containerDatabaseRequeueAfter}, nil
			}
		case containerDatabaseDeleteOp:
			complete, result, err := r.observeTask(ctx, database, provider, true)
			if err != nil || !complete {
				return result, err
			}
			_, err = provider.GetDatabase(ctx, database.Status.DatabaseExtID)
			if ndbv4.IsNotFound(err) {
				return r.removeFinalizer(ctx, database)
			}
			if err != nil {
				return ctrl.Result{}, err
			}
			return ctrl.Result{RequeueAfter: containerDatabaseRequeueAfter}, nil
		}
		hadProvisionTask = hasProvisionOperation(database)
	}

	if database.Status.DatabaseExtID == "" {
		observed, err := provider.FindDatabaseByName(ctx, database.Name)
		if err != nil {
			if ndbv4.IsNotFound(err) {
				if hadProvisionTask {
					return ctrl.Result{RequeueAfter: containerDatabaseRequeueAfter}, nil
				}
				if database.Status.ExternalOperationStarted {
					return r.waitForDeletionIntervention(ctx, database, "ExternalDatabaseUnconfirmed",
						fmt.Errorf("NDB accepted an earlier provisioning request but no database is currently visible; "+
							"retry after confirming NDB state or set annotation %q=true to abandon cleanup",
							ndbv1alpha1.ContainerDatabaseAbandonAnnotation))
				}
				return r.removeFinalizer(ctx, database)
			}
			return ctrl.Result{}, err
		}
		if !databaseMatchesContainerDatabase(database, observed) {
			return r.waitForDeletionIntervention(ctx, database, "DatabaseIdentityConflict",
				fmt.Errorf("refusing to delete NDB database %q because its Kubernetes cluster or namespace does not match",
					observed.Name))
		}
		if err := r.patchStatus(ctx, database, func(status *ndbv1alpha1.ContainerDatabaseStatus) {
			status.DatabaseExtID = observed.ExtID
			status.Phase = ndbv1alpha1.ContainerDatabasePhaseDeleting
			if status.PendingOperation != nil &&
				status.PendingOperation.Operation == containerDatabaseProvisionOp {
				status.PendingOperation = nil
			}
		}); err != nil {
			return ctrl.Result{}, err
		}
	}

	observed, err := provider.GetDatabase(ctx, database.Status.DatabaseExtID)
	if err != nil {
		if ndbv4.IsNotFound(err) {
			return r.removeFinalizer(ctx, database)
		}
		return ctrl.Result{}, err
	}
	if !databaseMatchesContainerDatabase(database, observed) {
		return r.waitForDeletionIntervention(ctx, database, "DatabaseIdentityConflict",
			fmt.Errorf("refusing to delete NDB database %q because its identity does not match this ContainerDatabase",
				observed.Name))
	}

	if database.Status.PendingOperation != nil &&
		database.Status.PendingOperation.Operation != containerDatabaseDeleteOp {
		if err := r.patchStatus(ctx, database, func(status *ndbv1alpha1.ContainerDatabaseStatus) {
			status.PendingOperation = nil
		}); err != nil {
			return ctrl.Result{}, err
		}
	}
	pending, err := r.ensurePendingOperation(ctx, database, containerDatabaseDeleteOp, 0, observed.ETag, "")
	if err != nil {
		return ctrl.Result{}, err
	}
	operation, err := provider.DeleteDatabase(ctx, ndbv4.DeleteDatabaseInput{
		RequestID: pending.RequestID,
		ExtID:     observed.ExtID,
		ETag:      pending.ETag,
	})
	if err != nil {
		if ndbv4.IsNotFound(err) {
			return r.removeFinalizer(ctx, database)
		}
		if ndbv4.IsConflict(err) {
			if patchErr := r.patchStatus(ctx, database, func(status *ndbv1alpha1.ContainerDatabaseStatus) {
				status.PendingOperation = nil
			}); patchErr != nil {
				return ctrl.Result{}, patchErr
			}
			return r.waitForDeletionIntervention(ctx, database, "DeletionConflict",
				fmt.Errorf("database changed before deletion; retrying with a fresh ETag: %w", err))
		}
		if ndbv4.IsTerminal(err) {
			return r.blockDeletion(ctx, database,
				fmt.Errorf("%w; fix the NDB error and set a new %q token to retry, or set %q=true to abandon cleanup",
					err, ndbv1alpha1.ContainerDatabaseRetryAnnotation,
					ndbv1alpha1.ContainerDatabaseAbandonAnnotation))
		}
		return ctrl.Result{}, err
	}

	if err := r.patchStatus(ctx, database, func(status *ndbv1alpha1.ContainerDatabaseStatus) {
		status.ObservedGeneration = database.Generation
		status.Phase = ndbv1alpha1.ContainerDatabasePhaseDeleting
		status.ActiveTask = taskStatus(operation, containerDatabaseDeleteOp)
		status.PendingOperation = nil
		setContainerDatabaseCondition(status, metav1.ConditionFalse, "Deleting",
			"NDB accepted the database deletion request", database.Generation)
	}); err != nil {
		return ctrl.Result{}, err
	}
	r.recorder.Event(database, corev1.EventTypeNormal, "DeprovisioningStarted", "NDB accepted the database deletion request")
	return ctrl.Result{RequeueAfter: containerDatabaseRequeueAfter}, nil
}

func (r *ContainerDatabaseReconciler) observeTask(
	ctx context.Context,
	database *ndbv1alpha1.ContainerDatabase,
	provider containerDatabaseProvider,
	deleting bool,
) (bool, ctrl.Result, error) {
	activeTask := database.Status.ActiveTask
	if activeTask == nil || activeTask.TaskURI == "" {
		return true, ctrl.Result{}, nil
	}
	task, err := provider.GetTask(ctx, activeTask.TaskURI)
	if err != nil {
		return false, ctrl.Result{}, err
	}
	if err := r.patchStatus(ctx, database, func(status *ndbv1alpha1.ContainerDatabaseStatus) {
		if status.ActiveTask != nil {
			status.ActiveTask.Status = task.Status
		}
	}); err != nil {
		return false, ctrl.Result{}, err
	}

	switch task.State {
	case ndbv4.TaskStateSucceeded:
		return true, ctrl.Result{}, nil
	case ndbv4.TaskStateFailed, ndbv4.TaskStateCanceled:
		taskErr := fmt.Errorf("NDB v4 task %q ended with status %q: %s", activeTask.ExtID, task.Status, task.Message)
		if deleting {
			if err := r.patchStatus(ctx, database, func(status *ndbv1alpha1.ContainerDatabaseStatus) {
				status.Phase = ndbv1alpha1.ContainerDatabasePhaseDeleting
				status.ActiveTask = nil
				setContainerDatabaseCondition(status, metav1.ConditionFalse, "Deleting",
					"An earlier operation failed; continuing database deletion", database.Generation)
			}); err != nil {
				return false, ctrl.Result{}, err
			}
			r.recorder.Event(database, corev1.EventTypeWarning, activeTask.Operation+"Failed", taskErr.Error())
			return true, ctrl.Result{}, nil
		}
		_, err := r.fail(ctx, database, activeTask.Operation+"Failed",
			taskErr)
		return false, ctrl.Result{}, err
	default:
		return false, ctrl.Result{RequeueAfter: containerDatabaseRequeueAfter}, nil
	}
}

func (r *ContainerDatabaseReconciler) refreshScalingStatus(
	ctx context.Context,
	database *ndbv1alpha1.ContainerDatabase,
	observed *ndbv4.Database,
) error {
	return r.patchStatus(ctx, database, func(status *ndbv1alpha1.ContainerDatabaseStatus) {
		status.ObservedGeneration = database.Generation
		status.DatabaseExtID = observed.ExtID
		status.Replicas = observedReplicas(observed)
		status.Phase = ndbv1alpha1.ContainerDatabasePhaseScaling
		status.Connectivity.ReadWrite = serviceConnectivity(observed.ReadWriteService)
		status.Connectivity.ReadOnly = serviceConnectivity(observed.ReadOnlyService)
		setContainerDatabaseCondition(status, metav1.ConditionFalse, "Scaling",
			fmt.Sprintf("Scaling database from %d to %d replicas", status.Replicas, database.Spec.Replicas),
			database.Generation)
	})
}

func (r *ContainerDatabaseReconciler) publishDatabase(
	ctx context.Context,
	database *ndbv1alpha1.ContainerDatabase,
	provider containerDatabaseProvider,
	observed *ndbv4.Database,
) (ctrl.Result, error) {
	phase := phaseFromNDBV4Status(observed.Status)
	wasReady := database.Status.Phase == ndbv1alpha1.ContainerDatabasePhaseReady
	currentReplicas := observedReplicas(observed)
	if pending := database.Status.PendingOperation; pending != nil {
		resolved := pending.Operation == containerDatabaseProvisionOp ||
			(pending.Operation == containerDatabaseScaleOp && currentReplicas >= pending.TargetReplicas)
		if resolved {
			if err := r.patchStatus(ctx, database, func(status *ndbv1alpha1.ContainerDatabaseStatus) {
				status.PendingOperation = nil
			}); err != nil {
				return ctrl.Result{}, err
			}
		}
	}
	connectivityReady := observed.ReadWriteService != nil &&
		observed.ReadWriteService.Name != "" &&
		observed.ReadWriteService.Port > 0
	externalReady := phase == ndbv1alpha1.ContainerDatabasePhaseReady && connectivityReady
	scaleInFlight := database.Status.ActiveTask != nil &&
		database.Status.ActiveTask.Operation == containerDatabaseScaleOp &&
		currentReplicas < database.Status.ActiveTask.TargetReplicas

	if currentReplicas > database.Spec.Replicas {
		return r.fail(ctx, database, "UnsupportedScaleDown",
			fmt.Errorf("database has %d replicas but spec requests %d; scale-down is not supported",
				currentReplicas, database.Spec.Replicas))
	}
	if externalReady && currentReplicas < database.Spec.Replicas && !scaleInFlight {
		return r.submitScale(ctx, database, provider, observed, currentReplicas+1)
	}

	ready := externalReady &&
		currentReplicas == database.Spec.Replicas &&
		!scaleInFlight
	if scaleInFlight || phase == ndbv1alpha1.ContainerDatabasePhaseScaling {
		phase = ndbv1alpha1.ContainerDatabasePhaseScaling
	}
	if phase == ndbv1alpha1.ContainerDatabasePhaseReady && !ready {
		if currentReplicas < database.Spec.Replicas {
			phase = ndbv1alpha1.ContainerDatabasePhaseScaling
		} else {
			phase = ndbv1alpha1.ContainerDatabasePhaseProvisioning
		}
	}
	if err := r.patchStatus(ctx, database, func(status *ndbv1alpha1.ContainerDatabaseStatus) {
		status.ObservedGeneration = database.Generation
		status.DatabaseExtID = observed.ExtID
		status.Replicas = currentReplicas
		status.Phase = phase
		status.Connectivity.ReadWrite = serviceConnectivity(observed.ReadWriteService)
		status.Connectivity.ReadOnly = serviceConnectivity(observed.ReadOnlyService)
		if ready {
			status.ActiveTask = nil
			setContainerDatabaseCondition(status, metav1.ConditionTrue, "Ready",
				fmt.Sprintf("Database and all %d replicas are ready", currentReplicas), database.Generation)
		} else if phase == ndbv1alpha1.ContainerDatabasePhaseFailed {
			status.ActiveTask = nil
			status.PendingOperation = nil
			status.LastRetryToken = retryAnnotationToken(database)
			setContainerDatabaseCondition(status, metav1.ConditionFalse, "DatabaseError",
				"NDB reported the database in an error state", database.Generation)
		} else if phase == ndbv1alpha1.ContainerDatabasePhaseScaling {
			setContainerDatabaseCondition(status, metav1.ConditionFalse, "Scaling",
				fmt.Sprintf("Scaling database from %d to %d replicas", currentReplicas, database.Spec.Replicas),
				database.Generation)
		} else {
			setContainerDatabaseCondition(status, metav1.ConditionFalse, "Provisioning",
				"Waiting for the database and connectivity services to become ready", database.Generation)
		}
	}); err != nil {
		return ctrl.Result{}, err
	}
	if ready {
		if !wasReady {
			r.recorder.Event(database, corev1.EventTypeNormal, "Ready", "Database connectivity is ready")
		}
		return ctrl.Result{RequeueAfter: containerDatabaseReadyRefresh}, nil
	}
	if phase == ndbv1alpha1.ContainerDatabasePhaseFailed {
		return ctrl.Result{}, nil
	}
	return ctrl.Result{RequeueAfter: containerDatabaseRequeueAfter}, nil
}

func (r *ContainerDatabaseReconciler) submitScale(
	ctx context.Context,
	database *ndbv1alpha1.ContainerDatabase,
	provider containerDatabaseProvider,
	observed *ndbv4.Database,
	targetReplicas int32,
) (ctrl.Result, error) {
	pending, err := r.ensurePendingOperation(
		ctx, database, containerDatabaseScaleOp, targetReplicas, observed.ETag, "",
	)
	if err != nil {
		return ctrl.Result{}, err
	}
	input := scaleInput(database, observed, targetReplicas)
	input.RequestID = pending.RequestID
	input.ETag = pending.ETag
	operation, err := provider.UpdateDatabase(ctx, input)
	if err != nil {
		if ndbv4.IsConflict(err) {
			if patchErr := r.patchStatus(ctx, database, func(status *ndbv1alpha1.ContainerDatabaseStatus) {
				status.PendingOperation = nil
			}); patchErr != nil {
				return ctrl.Result{}, patchErr
			}
			return ctrl.Result{RequeueAfter: containerDatabaseRequeueAfter}, nil
		}
		if ndbv4.IsTerminal(err) {
			return r.fail(ctx, database, "ScalingFailed", err)
		}
		return ctrl.Result{}, err
	}

	task := taskStatus(operation, containerDatabaseScaleOp)
	task.TargetReplicas = targetReplicas
	if err := r.patchStatus(ctx, database, func(status *ndbv1alpha1.ContainerDatabaseStatus) {
		status.ObservedGeneration = database.Generation
		status.DatabaseExtID = observed.ExtID
		status.Replicas = observedReplicas(observed)
		status.Phase = ndbv1alpha1.ContainerDatabasePhaseScaling
		status.ActiveTask = task
		status.PendingOperation = nil
		status.Connectivity.ReadWrite = serviceConnectivity(observed.ReadWriteService)
		status.Connectivity.ReadOnly = serviceConnectivity(observed.ReadOnlyService)
		setContainerDatabaseCondition(status, metav1.ConditionFalse, "Scaling",
			fmt.Sprintf("Scaling database from %d to %d replicas", status.Replicas, targetReplicas),
			database.Generation)
	}); err != nil {
		return ctrl.Result{}, err
	}
	r.recorder.Eventf(database, corev1.EventTypeNormal, "ScalingStarted",
		"NDB accepted scaling from %d to %d replicas", observedReplicas(observed), targetReplicas)
	return ctrl.Result{RequeueAfter: containerDatabaseRequeueAfter}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *ContainerDatabaseReconciler) SetupWithManager(mgr ctrl.Manager) error {
	if r.providerFactory == nil {
		r.providerFactory = func(endpoint, username, password string, skipTLSVerification bool) (containerDatabaseProvider, error) {
			return ndbv4.NewClient(endpoint, username, password, skipTLSVerification)
		}
	}
	r.recorder = mgr.GetEventRecorderFor("containerdatabase-controller")
	return ctrl.NewControllerManagedBy(mgr).
		For(&ndbv1alpha1.ContainerDatabase{}).
		Complete(r)
}
