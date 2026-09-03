// Package ndb_api_v4 provides a controller-facing wrapper around the generated
// NDB v4 API database management SDK.
package ndb_api_v4

import "context"

// Provider is the database API surface needed by a controller.
type Provider interface {
	CreateDatabase(context.Context, CreateDatabaseInput) (*Operation, error)
	UpdateDatabase(context.Context, UpdateDatabaseInput) (*Operation, error)
	ListDatabases(context.Context) ([]Database, error)
	FindDatabaseByName(context.Context, string) (*Database, error)
	GetDatabase(context.Context, string) (*Database, error)
	DeleteDatabase(context.Context, DeleteDatabaseInput) (*Operation, error)
}

// TaskLinkClient follows a task URL returned in response metadata.
type TaskLinkClient interface {
	GetTask(context.Context, string) (*Task, error)
}

// CreateDatabaseInput is independent of the generated SDK models.
type CreateDatabaseInput struct {
	RequestID              string
	Name                   string
	Description            string
	KubernetesClusterExtID string
	Namespace              string
	DatabaseVersion        string
	RequestedIPAddress     string
	Postgres               PostgresClusterInput
}

// UpdateDatabaseInput describes one horizontal scale step for an existing
// PostgreSQL database cluster.
type UpdateDatabaseInput struct {
	RequestID              string
	ExtID                  string
	ETag                   string
	Name                   string
	Description            string
	KubernetesClusterExtID string
	Namespace              string
	NumReadReplicas        int
}

// DeleteDatabaseInput identifies a database deletion and its concurrency and
// idempotency tokens.
type DeleteDatabaseInput struct {
	RequestID string
	ExtID     string
	ETag      string
}

// PostgresClusterInput describes a PostgreSQL container database cluster.
type PostgresClusterInput struct {
	DatabaseUsername               string
	DatabasePassword               string
	AllocatedSizeBytes             *int64
	ComputeProfileExtID            string
	SoftwareProfileExtID           string
	DatabaseParametersProfileExtID string
	NetworkProfileExtID            string
	DatabaseEdition                string
	NumReadReplicas                *int
	NumSyncReplicas                *int
	DatabaseProperties             []DatabaseProperty
}

// DatabaseProperty is a PostgreSQL configuration key/value pair.
type DatabaseProperty struct {
	Key   string
	Value string
}

// Database is the normalized database representation returned to controllers.
type Database struct {
	ExtID                  string
	ETag                   string
	Name                   string
	Description            string
	Status                 string
	DatabaseStatus         string
	DatabaseVersion        string
	Namespace              string
	KubernetesClusterExtID string
	NumReadReplicas        int
	NumSyncReplicas        int
	ReadWriteService       *KubernetesServiceResource
	ReadOnlyService        *KubernetesServiceResource
	Links                  []Link
}

// KubernetesServiceResource is a normalized Kubernetes service endpoint.
type KubernetesServiceResource struct {
	Name string
	Host string
	Port int
	Type string
}

// Link is response metadata supplied by the API.
type Link struct {
	Rel  string
	Href string
}

// Operation describes an asynchronous create, update, or delete request.
type Operation struct {
	TaskExtID string
	Links     []Link
}

// TaskState is a conservative classification of a linked task response.
type TaskState string

const (
	TaskStateUnknown    TaskState = "UNKNOWN"
	TaskStateInProgress TaskState = "IN_PROGRESS"
	TaskStateSucceeded  TaskState = "SUCCEEDED"
	TaskStateFailed     TaskState = "FAILED"
	TaskStateCanceled   TaskState = "CANCELED"
)

// Task contains only fields safely discoverable from a generic task response.
type Task struct {
	ExtID   string
	Status  string
	State   TaskState
	Message string
}
