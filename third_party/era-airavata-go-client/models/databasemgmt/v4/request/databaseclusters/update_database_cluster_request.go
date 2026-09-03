package databaseclusters

import (
	import1 "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/models/databasemgmt/v4/config"
)

// This file holds the request struct for the UpdateDatabaseCluster operation.

type UpdateDatabaseClusterRequest struct {
	// This member is required
	ExtId *string
	// This member is required
	Body *import1.DatabaseCluster
}

