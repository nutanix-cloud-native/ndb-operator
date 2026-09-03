package ndb_api_v4

import (
	"context"
	"testing"

	sdkconfig "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/models/databasemgmt/v4/config"
	sdkrequest "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/models/databasemgmt/v4/request/databaseclusters"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type deleteCaptureService struct {
	databaseClustersService
	request *sdkrequest.DeleteDatabaseClusterRequest
	headers map[string]interface{}
}

func (s *deleteCaptureService) CreateDatabaseCluster(
	_ context.Context,
	_ *sdkrequest.CreateDatabaseClusterRequest,
	_ ...map[string]interface{},
) (*sdkconfig.CreateDatabaseClusterApiResponse, error) {
	return nil, nil
}

func (s *deleteCaptureService) DeleteDatabaseCluster(
	_ context.Context,
	request *sdkrequest.DeleteDatabaseClusterRequest,
	args ...map[string]interface{},
) (*sdkconfig.DeleteDatabaseClusterApiResponse, error) {
	s.request = request
	if len(args) > 0 {
		s.headers = args[0]
	}
	return nil, nil
}

func TestDeleteDatabaseSendsConcurrencyAndIdempotencyHeaders(t *testing.T) {
	service := &deleteCaptureService{}
	client := &Client{databases: service}

	operation, err := client.DeleteDatabase(context.Background(), DeleteDatabaseInput{
		RequestID: "stable-request-id",
		ExtID:     "database-id",
		ETag:      "database-etag",
	})
	require.NoError(t, err)
	require.NotNil(t, operation)
	require.NotNil(t, service.request)
	assert.Equal(t, "database-id", *service.request.ExtId)
	assert.Equal(t, "stable-request-id", *service.headers["NTNX-Request-Id"].(*string))
	assert.Equal(t, "database-etag", *service.headers["If-Match"].(*string))
}

func TestCreateEmptyResponseIsRecoverable(t *testing.T) {
	client := &Client{databases: &deleteCaptureService{}}

	_, err := client.CreateDatabase(context.Background(), CreateDatabaseInput{
		RequestID:              "stable-request-id",
		Name:                   "database",
		KubernetesClusterExtID: "cluster-id",
		Namespace:              "database-namespace",
		Postgres: PostgresClusterInput{
			DatabaseUsername: "postgres",
			DatabasePassword: "password",
		},
	})
	require.Error(t, err)
	assert.True(t, IsRetryable(err))
	assert.False(t, IsTerminal(err))
}
