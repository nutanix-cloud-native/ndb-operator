package ndb_api_v4

import (
	"context"
	"fmt"
	"strings"

	commonconfig "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/models/common/v1/config"
	commonresponse "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/models/common/v1/response"
	sdkconfig "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/models/databasemgmt/v4/config"
	sdkrequest "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/models/databasemgmt/v4/request/databaseclusters"
	prismconfig "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/models/prism/v4/config"
)

// CreateDatabase creates a PostgreSQL database cluster.
func (c *Client) CreateDatabase(ctx context.Context, input CreateDatabaseInput) (*Operation, error) {
	body, err := databaseClusterModel(input)
	if err != nil {
		return nil, err
	}
	headers := map[string]interface{}{}
	if input.RequestID != "" {
		headers["NTNX-Request-Id"] = &input.RequestID
	}
	response, err := c.databases.CreateDatabaseCluster(
		ctx,
		&sdkrequest.CreateDatabaseClusterRequest{Body: body},
		headers,
	)
	if err != nil {
		return nil, NormalizeError(err)
	}
	if response == nil {
		return nil, retryableError("create database returned an empty response after request submission")
	}

	return operationFromResponse(response.GetData(), metadataLinks(response.Metadata))
}

// UpdateDatabase performs one horizontal scale step using the current ETag.
func (c *Client) UpdateDatabase(ctx context.Context, input UpdateDatabaseInput) (*Operation, error) {
	body, err := updateDatabaseClusterModel(input)
	if err != nil {
		return nil, err
	}
	if input.ETag == "" {
		return nil, terminalError("database ETag is required for update")
	}
	headers := map[string]interface{}{"If-Match": &input.ETag}
	if input.RequestID != "" {
		headers["NTNX-Request-Id"] = &input.RequestID
	}
	response, err := c.databases.UpdateDatabaseCluster(
		ctx,
		&sdkrequest.UpdateDatabaseClusterRequest{ExtId: &input.ExtID, Body: body},
		headers,
	)
	if err != nil {
		return nil, NormalizeError(err)
	}
	if response == nil {
		return nil, retryableError("update database returned an empty response after request submission")
	}
	return operationFromResponse(response.GetData(), metadataLinks(response.Metadata))
}

// ListDatabases lists the database clusters returned by the v4 API.
func (c *Client) ListDatabases(ctx context.Context) ([]Database, error) {
	const pageSize = 100
	result := make([]Database, 0)
	for page := 0; ; page++ {
		limit := pageSize
		response, err := c.databases.ListDatabaseClusters(ctx, &sdkrequest.ListDatabaseClustersRequest{
			Page_:  &page,
			Limit_: &limit,
		})
		if err != nil {
			return nil, NormalizeError(err)
		}
		if response == nil {
			return nil, terminalError("list databases returned an empty response")
		}

		clusters, ok := response.GetData().([]sdkconfig.DatabaseCluster)
		if !ok {
			return nil, terminalError(fmt.Sprintf("list databases returned unexpected data type %T", response.GetData()))
		}
		for i := range clusters {
			result = append(result, normalizeDatabase(&clusters[i], ""))
		}
		if len(clusters) < pageSize ||
			(response.Metadata != nil && response.Metadata.TotalAvailableResults != nil &&
				len(result) >= *response.Metadata.TotalAvailableResults) {
			break
		}
	}
	return result, nil
}

// FindDatabaseByName returns the exact name match, or a normalized not-found error.
func (c *Client) FindDatabaseByName(ctx context.Context, name string) (*Database, error) {
	databases, err := c.ListDatabases(ctx)
	if err != nil {
		return nil, err
	}
	for i := range databases {
		if databases[i].Name == name {
			return &databases[i], nil
		}
	}
	return nil, &APIError{
		Kind:       ErrorKindNotFound,
		StatusCode: 404,
		Message:    fmt.Sprintf("database %q was not found", name),
	}
}

// GetDatabase gets a cluster and extracts its response ETag with ApiClient.GetEtag.
func (c *Client) GetDatabase(ctx context.Context, extID string) (*Database, error) {
	if extID == "" {
		return nil, terminalError("database extId is required")
	}
	response, err := c.databases.GetDatabaseClusterById(ctx, &sdkrequest.GetDatabaseClusterByIdRequest{ExtId: &extID})
	if err != nil {
		return nil, NormalizeError(err)
	}
	if response == nil {
		return nil, terminalError("get database returned an empty response")
	}

	cluster, ok := response.GetData().(sdkconfig.DatabaseCluster)
	if !ok {
		return nil, terminalError(fmt.Sprintf("get database returned unexpected data type %T", response.GetData()))
	}
	etag := c.apiClient.GetEtag(response)
	if etag == "" {
		etag = c.apiClient.GetEtag(&cluster)
	}
	result := normalizeDatabase(&cluster, etag)
	return &result, nil
}

// DeleteDatabase deletes a cluster using the supplied ETag and stable request ID.
func (c *Client) DeleteDatabase(ctx context.Context, input DeleteDatabaseInput) (*Operation, error) {
	if input.ExtID == "" {
		return nil, terminalError("database extId is required")
	}
	if input.ETag == "" {
		return nil, terminalError("database ETag is required for delete")
	}

	headers := map[string]interface{}{"If-Match": &input.ETag}
	if input.RequestID != "" {
		headers["NTNX-Request-Id"] = &input.RequestID
	}
	response, err := c.databases.DeleteDatabaseCluster(
		ctx,
		&sdkrequest.DeleteDatabaseClusterRequest{ExtId: &input.ExtID},
		headers,
	)
	if err != nil {
		return nil, NormalizeError(err)
	}
	if response == nil {
		return &Operation{}, nil
	}
	return operationFromResponse(response.GetData(), metadataLinks(response.Metadata))
}

func databaseClusterModel(input CreateDatabaseInput) (*sdkconfig.DatabaseCluster, error) {
	if input.Name == "" || input.KubernetesClusterExtID == "" || input.Namespace == "" {
		return nil, terminalError("name, kubernetes cluster extId, and namespace are required")
	}

	postgres := sdkconfig.NewContainerPostgresCluster()
	postgres.DatabaseUsername = stringPointer(input.Postgres.DatabaseUsername)
	postgres.DatabasePassword = stringPointer(input.Postgres.DatabasePassword)
	postgres.AllocatedSizeBytes = input.Postgres.AllocatedSizeBytes
	postgres.ComputeProfile = profileReference(input.Postgres.ComputeProfileExtID)
	postgres.SoftwareProfile = profileReference(input.Postgres.SoftwareProfileExtID)
	postgres.DatabaseParametersProfile = profileReference(input.Postgres.DatabaseParametersProfileExtID)
	postgres.NetworkProfile = profileReference(input.Postgres.NetworkProfileExtID)
	postgres.DatabaseEdition = stringPointer(input.Postgres.DatabaseEdition)
	postgres.NumReadReplicas = input.Postgres.NumReadReplicas
	postgres.NumSyncReplicas = input.Postgres.NumSyncReplicas
	for _, property := range input.Postgres.DatabaseProperties {
		pair := commonconfig.NewKVPair()
		pair.Name = &property.Key
		if err := pair.SetValue(property.Value); err != nil {
			return nil, terminalError(fmt.Sprintf("set database property %q: %v", property.Key, err))
		}
		postgres.DatabaseProperties = append(postgres.DatabaseProperties, *pair)
	}

	engineDetails := sdkconfig.NewOneOfContainerDbClusterEngineDetails()
	if err := engineDetails.SetValue(*postgres); err != nil {
		return nil, terminalError(fmt.Sprintf("set PostgreSQL engine details: %v", err))
	}

	container := sdkconfig.NewContainerDbCluster()
	container.DatabaseVersion = stringPointer(input.DatabaseVersion)
	container.EngineDetails = engineDetails
	container.KubernetesCluster = sdkconfig.NewKubernetesClusterReference()
	container.KubernetesCluster.ExtId = &input.KubernetesClusterExtID
	container.Namespace = &input.Namespace
	container.RequestedIpAddress = stringPointer(input.RequestedIPAddress)

	clusterDetails := sdkconfig.NewOneOfDatabaseClusterClusterDetails()
	if err := clusterDetails.SetValue(*container); err != nil {
		return nil, terminalError(fmt.Sprintf("set database cluster details: %v", err))
	}

	cluster := sdkconfig.NewDatabaseCluster()
	cluster.Name = &input.Name
	cluster.Description = stringPointer(input.Description)
	cluster.ClusterDetails = clusterDetails
	return cluster, nil
}

func updateDatabaseClusterModel(input UpdateDatabaseInput) (*sdkconfig.DatabaseCluster, error) {
	if input.ExtID == "" || input.Name == "" || input.KubernetesClusterExtID == "" || input.Namespace == "" {
		return nil, terminalError("extId, name, kubernetes cluster extId, and namespace are required for update")
	}
	if input.NumReadReplicas < 1 || input.NumReadReplicas > 2 {
		return nil, terminalError("horizontal scale update requires numReadReplicas between 1 and 2")
	}

	postgres := sdkconfig.NewContainerPostgresCluster()
	postgres.NumReadReplicas = &input.NumReadReplicas

	engineDetails := sdkconfig.NewOneOfContainerDbClusterEngineDetails()
	if err := engineDetails.SetValue(*postgres); err != nil {
		return nil, terminalError(fmt.Sprintf("set PostgreSQL update details: %v", err))
	}

	container := sdkconfig.NewContainerDbCluster()
	container.EngineDetails = engineDetails
	container.KubernetesCluster = sdkconfig.NewKubernetesClusterReference()
	container.KubernetesCluster.ExtId = &input.KubernetesClusterExtID
	container.Namespace = &input.Namespace

	clusterDetails := sdkconfig.NewOneOfDatabaseClusterClusterDetails()
	if err := clusterDetails.SetValue(*container); err != nil {
		return nil, terminalError(fmt.Sprintf("set database cluster update details: %v", err))
	}

	cluster := sdkconfig.NewDatabaseCluster()
	cluster.Name = &input.Name
	cluster.Description = &input.Description
	cluster.ClusterDetails = clusterDetails
	return cluster, nil
}

func profileReference(extID string) *sdkconfig.Profile {
	if extID == "" {
		return nil
	}
	profile := sdkconfig.NewProfile()
	profile.ExtId = &extID
	return profile
}

func stringPointer(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func operationFromResponse(data interface{}, links []Link) (*Operation, error) {
	var task *prismconfig.TaskReference
	switch typed := data.(type) {
	case prismconfig.TaskReference:
		task = &typed
	case *prismconfig.TaskReference:
		task = typed
	default:
		return nil, retryableError(fmt.Sprintf(
			"operation returned unexpected data type %T after request submission", data,
		))
	}
	return &Operation{
		TaskExtID: value(task.ExtId),
		Links:     links,
	}, nil
}

func normalizeDatabase(cluster *sdkconfig.DatabaseCluster, etag string) Database {
	result := Database{
		ExtID:       value(cluster.ExtId),
		ETag:        etag,
		Name:        value(cluster.Name),
		Description: value(cluster.Description),
		Links:       apiLinks(cluster.Links),
	}
	if cluster.Status != nil {
		result.Status = cluster.Status.GetName()
	}

	container, ok := cluster.GetClusterDetails().(sdkconfig.ContainerDbCluster)
	if !ok {
		return result
	}
	result.DatabaseVersion = value(container.DatabaseVersion)
	result.Namespace = value(container.Namespace)
	if container.KubernetesCluster != nil {
		result.KubernetesClusterExtID = value(container.KubernetesCluster.ExtId)
	}

	postgres, ok := container.GetEngineDetails().(sdkconfig.ContainerPostgresCluster)
	if !ok {
		return result
	}
	result.DatabaseStatus = value(postgres.DatabaseStatus)
	if postgres.NumReadReplicas != nil {
		result.NumReadReplicas = *postgres.NumReadReplicas
	}
	if postgres.NumSyncReplicas != nil {
		result.NumSyncReplicas = *postgres.NumSyncReplicas
	}
	result.ReadWriteService = normalizeService(postgres.ReadWriteEndpoint)
	result.ReadOnlyService = normalizeService(postgres.ReadOnlyEndpoint)
	return result
}

func normalizeService(service *sdkconfig.KubernetesServiceResource) *KubernetesServiceResource {
	if service == nil {
		return nil
	}
	result := &KubernetesServiceResource{
		Name: value(service.Name),
	}
	if service.Host != nil {
		result.Host = value(service.Host.Value)
	}
	if service.Port != nil {
		result.Port = *service.Port
	}
	if service.Type != nil {
		result.Type = normalizeServiceType(service.Type.GetName())
	}
	return result
}

func normalizeServiceType(serviceType string) string {
	switch strings.ToUpper(serviceType) {
	case "CLUSTER_IP":
		return "ClusterIP"
	case "NODE_PORT":
		return "NodePort"
	case "LOAD_BALANCER":
		return "LoadBalancer"
	case "EXTERNAL_NAME":
		return "ExternalName"
	default:
		return serviceType
	}
}

func metadataLinks(metadata *commonresponse.ApiResponseMetadata) []Link {
	if metadata == nil {
		return nil
	}
	return apiLinks(metadata.Links)
}

func apiLinks(links []commonresponse.ApiLink) []Link {
	result := make([]Link, 0, len(links))
	for i := range links {
		result = append(result, Link{
			Rel:  value(links[i].Rel),
			Href: value(links[i].Href),
		})
	}
	return result
}

func value(pointer *string) string {
	if pointer == nil {
		return ""
	}
	return *pointer
}
