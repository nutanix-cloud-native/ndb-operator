package clustermanagement

import (
	import1 "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/models/databasemgmt/v4/config"
)

// This file holds the request struct for the RegisterCluster operation.

type RegisterClusterRequest struct {
	// This member is required
	Body *import1.Cluster
	
	Dryrun_ *bool
}

