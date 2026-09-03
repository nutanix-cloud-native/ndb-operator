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

package v1alpha1

import (
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const ContainerDatabaseFinalizer = "containerdatabase.ndb.nutanix.com/finalizer"

const (
	ContainerDatabaseRetryAnnotation   = "containerdatabase.ndb.nutanix.com/retry"
	ContainerDatabaseAbandonAnnotation = "containerdatabase.ndb.nutanix.com/abandon"
)

type ContainerDatabasePhase string

const (
	ContainerDatabasePhasePending      ContainerDatabasePhase = "Pending"
	ContainerDatabasePhaseProvisioning ContainerDatabasePhase = "Provisioning"
	ContainerDatabasePhaseReady        ContainerDatabasePhase = "Ready"
	ContainerDatabasePhaseScaling      ContainerDatabasePhase = "Scaling"
	ContainerDatabasePhaseDeleting     ContainerDatabasePhase = "Deleting"
	ContainerDatabasePhaseFailed       ContainerDatabasePhase = "Failed"
)

// ExtIDReference identifies an NDB resource by external ID.
type ExtIDReference struct {
	// +kubebuilder:validation:Required
	ExtID string `json:"extId"`
}

// ContainerDatabaseCredentialsSecretReference identifies a Secret in the
// ContainerDatabase namespace and the keys containing PostgreSQL credentials.
type ContainerDatabaseCredentialsSecretReference struct {
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`
	// +kubebuilder:default=username
	// +optional
	UsernameKey string `json:"usernameKey,omitempty"`
	// +kubebuilder:default=password
	// +optional
	PasswordKey string `json:"passwordKey,omitempty"`
}

type ContainerDatabaseStorage struct {
	// +kubebuilder:validation:Required
	Size resource.Quantity `json:"size"`
}

type ContainerDatabaseProfiles struct {
	Software           ExtIDReference  `json:"software"`
	Compute            ExtIDReference  `json:"compute"`
	DatabaseParameters ExtIDReference  `json:"databaseParameters"`
	Network            *ExtIDReference `json:"network,omitempty"`
}

type ContainerDatabaseProperty struct {
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=253
	Key string `json:"key"`
	// +kubebuilder:validation:MaxLength=4096
	Value string `json:"value"`
}

// ContainerDatabaseSpec defines an NDB v4 API PostgreSQL database.
// +kubebuilder:validation:XValidation:rule="self.replicas >= oldSelf.replicas",message="scale-down is not supported; replicas may only be increased"
type ContainerDatabaseSpec struct {
	// NDBRef is the name of the NDBServer used for provisioning.
	// +kubebuilder:validation:MinLength=1
	NDBRef string `json:"ndbRef"`
	// +kubebuilder:validation:MaxLength=1024
	// +optional
	Description          string         `json:"description,omitempty"`
	KubernetesClusterRef ExtIDReference `json:"kubernetesClusterRef"`
	// Namespace is the namespace in the referenced Kubernetes cluster in which
	// the PostgreSQL database is provisioned.
	// +kubebuilder:validation:MinLength=1
	Namespace            string                                      `json:"namespace"`
	CredentialsSecretRef ContainerDatabaseCredentialsSecretReference `json:"credentialsSecretRef"`
	Storage              ContainerDatabaseStorage                    `json:"storage"`
	Profiles             ContainerDatabaseProfiles                   `json:"profiles"`
	// RequestedIP is an optional address requested from the network profile.
	// +optional
	RequestedIP string `json:"requestedIP,omitempty"`
	// Replicas is the desired total number of PostgreSQL instances, including
	// the primary. Existing databases can only be scaled up.
	// +kubebuilder:default=1
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=3
	// +optional
	Replicas int32 `json:"replicas,omitempty"`
	// +listType=map
	// +listMapKey=key
	// +kubebuilder:validation:MaxItems=500
	// +optional
	DatabaseProperties []ContainerDatabaseProperty `json:"databaseProperties,omitempty"`
}

type ContainerDatabaseTaskStatus struct {
	ExtID          string `json:"extId,omitempty"`
	Operation      string `json:"operation,omitempty"`
	Status         string `json:"status,omitempty"`
	TaskURI        string `json:"taskUri,omitempty"`
	TargetReplicas int32  `json:"targetReplicas,omitempty"`
}

// ContainerDatabasePendingOperation records durable intent before an external
// NDB mutation is submitted.
type ContainerDatabasePendingOperation struct {
	Operation            string      `json:"operation"`
	RequestID            string      `json:"requestId"`
	ETag                 string      `json:"etag,omitempty"`
	InputResourceVersion string      `json:"inputResourceVersion,omitempty"`
	TargetReplicas       int32       `json:"targetReplicas,omitempty"`
	Generation           int64       `json:"generation"`
	StartedAt            metav1.Time `json:"startedAt"`
}

// ContainerDatabaseProviderSnapshot retains the non-secret NDB connection
// configuration needed to clean up a database if its NDBServer is removed.
type ContainerDatabaseProviderSnapshot struct {
	Server                      string          `json:"server"`
	CredentialSecretRef         SecretReference `json:"credentialSecretRef"`
	SkipCertificateVerification bool            `json:"skipCertificateVerification,omitempty"`
}

type ContainerDatabaseServiceConnectivity struct {
	ServiceName string `json:"serviceName,omitempty"`
	Host        string `json:"host,omitempty"`
	Endpoint    string `json:"endpoint,omitempty"`
	Port        int32  `json:"port,omitempty"`
}

type ContainerDatabaseConnectivityStatus struct {
	ReadWrite *ContainerDatabaseServiceConnectivity `json:"readWrite,omitempty"`
	ReadOnly  *ContainerDatabaseServiceConnectivity `json:"readOnly,omitempty"`
}

// ContainerDatabaseStatus defines the observed state of ContainerDatabase.
type ContainerDatabaseStatus struct {
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// +kubebuilder:validation:Enum=Pending;Provisioning;Ready;Scaling;Deleting;Failed
	Phase                    ContainerDatabasePhase              `json:"phase,omitempty"`
	DatabaseExtID            string                              `json:"databaseExtId,omitempty"`
	Replicas                 int32                               `json:"replicas,omitempty"`
	ActiveTask               *ContainerDatabaseTaskStatus        `json:"activeTask,omitempty"`
	PendingOperation         *ContainerDatabasePendingOperation  `json:"pendingOperation,omitempty"`
	ProviderSnapshot         *ContainerDatabaseProviderSnapshot  `json:"providerSnapshot,omitempty"`
	ExternalOperationStarted bool                                `json:"externalOperationStarted,omitempty"`
	LastRetryToken           string                              `json:"lastRetryToken,omitempty"`
	Connectivity             ContainerDatabaseConnectivityStatus `json:"connectivity,omitempty"`
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:subresource:scale:specpath=.spec.replicas,statuspath=.status.replicas
// +kubebuilder:resource:scope=Namespaced,shortName={"cdb","cdbs"}
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`
// +kubebuilder:printcolumn:name="Desired",type=integer,JSONPath=`.spec.replicas`
// +kubebuilder:printcolumn:name="Current",type=integer,JSONPath=`.status.replicas`
// +kubebuilder:printcolumn:name="Read/Write Endpoint",type=string,JSONPath=`.status.connectivity.readWrite.endpoint`
// ContainerDatabase is the Schema for the containerdatabases API.
type ContainerDatabase struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ContainerDatabaseSpec   `json:"spec,omitempty"`
	Status ContainerDatabaseStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
// ContainerDatabaseList contains a list of ContainerDatabase.
type ContainerDatabaseList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ContainerDatabase `json:"items"`
}

func init() {
	SchemeBuilder.Register(&ContainerDatabase{}, &ContainerDatabaseList{})
}
