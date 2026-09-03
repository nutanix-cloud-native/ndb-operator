package api

import (
    "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/client"
	import1 "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/models/databasemgmt/v4/config"
	import4 "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/models/databasemgmt/v4/request/databaseclusters"
	"encoding/json"
	"net/http"
    "net/url"
	"strings"
    "context"
)

type DatabaseClustersApi struct {
	ApiClient *client.ApiClient
	headersToSkip map[string]bool
	ServiceClient *DatabaseClustersServiceApi
}

type DatabaseClustersServiceApi struct {
	ApiClient *client.ApiClient
	headersToSkip map[string]bool
}

func NewDatabaseClustersApi(apiClient *client.ApiClient) *DatabaseClustersApi {
	if apiClient == nil {
		apiClient = client.NewApiClient()
	}

	a := &DatabaseClustersApi{
		ApiClient: apiClient,
	}

	headers := []string{ "authorization", "cookie", "host", "user-agent"  }
	a.headersToSkip = make(map[string]bool)
	for _, header := range headers  {
		a.headersToSkip[header] = true
	}

	a.ServiceClient = NewDatabaseClustersServiceApi(a.ApiClient)

	return a
}

func NewDatabaseClustersServiceApi(apiClient *client.ApiClient) *DatabaseClustersServiceApi {
	if apiClient == nil {
		apiClient = client.NewApiClient()
	}

	a := &DatabaseClustersServiceApi{
		ApiClient: apiClient,
	}

	headers := []string{ "authorization", "cookie", "host", "user-agent"  }
	a.headersToSkip = make(map[string]bool)
	for _, header := range headers  {
		a.headersToSkip[header] = true
	}

	return a
}


// Create a new database cluster
//
// Deprecated: This SDK method may not support backward compatibility with recent API updates and is therefore deprecated.
// Use (*DatabaseClustersServiceApi).CreateDatabaseCluster instead. 
func (api *DatabaseClustersApi) CreateDatabaseCluster(body *import1.DatabaseCluster, args ...map[string]interface{}) (*import1.CreateDatabaseClusterApiResponse, error) {
	if api.ServiceClient == nil {
		api.ServiceClient = NewDatabaseClustersServiceApi(api.ApiClient)
	}
	return api.ServiceClient.CreateDatabaseCluster(context.Background(), &import4.CreateDatabaseClusterRequest{
		Body: body,
	}, args...)
}

// Create a new database cluster
func (api *DatabaseClustersServiceApi) CreateDatabaseCluster(ctx context.Context, request *import4.CreateDatabaseClusterRequest, args ...map[string]interface{}) (*import1.CreateDatabaseClusterApiResponse, error) {
    argMap := make(map[string]interface{})
	if len(args) > 0 {
        argMap = args[0]
    }

    uri := "/api/databasemgmt/v4.1.a1/config/databases"

    // verify the required parameter 'body' is set
	if nil == request.Body {
		return nil, client.ReportError("body is required and must be specified")
	}

	headerParams := make(map[string]string)
	queryParams := url.Values{}
	formParams := url.Values{}

	// to determine the Content-Type header 
    contentTypes := []string{"application/json"}

    // to determine the Accept header 
	accepts := []string{"application/json"} 

	// Headers provided explicitly on operation takes precedence
	for headerKey, value := range argMap {
        // Skip platform generated headers
        if !api.headersToSkip[strings.ToLower(headerKey)] {
	        if value != nil {
				if headerValue, headerValueOk := value.(*string); headerValueOk {
					headerParams[headerKey] = *headerValue
				}
	        }
        }
	}


    authNames := []string{}

	apiClientResponse, err := api.ApiClient.CallApiWithContext(ctx, &uri, http.MethodPost, request.Body, queryParams, headerParams, formParams, accepts, contentTypes, authNames)
    if nil != err || nil == apiClientResponse {
    	return nil, err
	}


	unmarshalledResp := new(import1.CreateDatabaseClusterApiResponse)
	json.Unmarshal(apiClientResponse.([]byte), &unmarshalledResp)
	return unmarshalledResp, err
}

// Delete a database cluster by its unique identifier
//
// Deprecated: This SDK method may not support backward compatibility with recent API updates and is therefore deprecated.
// Use (*DatabaseClustersServiceApi).DeleteDatabaseCluster instead. 
func (api *DatabaseClustersApi) DeleteDatabaseCluster(extId *string, args ...map[string]interface{}) (*import1.DeleteDatabaseClusterApiResponse, error) {
	if api.ServiceClient == nil {
		api.ServiceClient = NewDatabaseClustersServiceApi(api.ApiClient)
	}
	return api.ServiceClient.DeleteDatabaseCluster(context.Background(), &import4.DeleteDatabaseClusterRequest{
		ExtId: extId,
	}, args...)
}

// Delete a database cluster by its unique identifier
func (api *DatabaseClustersServiceApi) DeleteDatabaseCluster(ctx context.Context, request *import4.DeleteDatabaseClusterRequest, args ...map[string]interface{}) (*import1.DeleteDatabaseClusterApiResponse, error) {
    argMap := make(map[string]interface{})
	if len(args) > 0 {
        argMap = args[0]
    }

    uri := "/api/databasemgmt/v4.1.a1/config/databases/{extId}"

    // verify the required parameter 'extId' is set
	if nil == request.ExtId {
		return nil, client.ReportError("extId is required and must be specified")
	}

    // Path Params
    uri = strings.Replace(uri, "{"+"extId"+"}", url.PathEscape(client.ParameterToString(*request.ExtId, "")), -1)
	headerParams := make(map[string]string)
	queryParams := url.Values{}
	formParams := url.Values{}

	// to determine the Content-Type header 
    contentTypes := []string{}

    // to determine the Accept header 
	accepts := []string{"application/json"} 

	// Headers provided explicitly on operation takes precedence
	for headerKey, value := range argMap {
        // Skip platform generated headers
        if !api.headersToSkip[strings.ToLower(headerKey)] {
	        if value != nil {
				if headerValue, headerValueOk := value.(*string); headerValueOk {
					headerParams[headerKey] = *headerValue
				}
	        }
        }
	}


    authNames := []string{}

	apiClientResponse, err := api.ApiClient.CallApiWithContext(ctx, &uri, http.MethodDelete, nil, queryParams, headerParams, formParams, accepts, contentTypes, authNames)
    if nil != err || nil == apiClientResponse {
    	return nil, err
	}


	unmarshalledResp := new(import1.DeleteDatabaseClusterApiResponse)
	json.Unmarshal(apiClientResponse.([]byte), &unmarshalledResp)
	return unmarshalledResp, err
}

// Deregister a database cluster from NDB management without deleting the underlying data. The database cluster will no longer be managed by NDB but its data and resources will be preserved.
//
// Deprecated: This SDK method may not support backward compatibility with recent API updates and is therefore deprecated.
// Use (*DatabaseClustersServiceApi).DeregisterDatabaseCluster instead. 
func (api *DatabaseClustersApi) DeregisterDatabaseCluster(extId *string, args ...map[string]interface{}) (*import1.DeregisterDatabaseClusterApiResponse, error) {
	if api.ServiceClient == nil {
		api.ServiceClient = NewDatabaseClustersServiceApi(api.ApiClient)
	}
	return api.ServiceClient.DeregisterDatabaseCluster(context.Background(), &import4.DeregisterDatabaseClusterRequest{
		ExtId: extId,
	}, args...)
}

// Deregister a database cluster from NDB management without deleting the underlying data. The database cluster will no longer be managed by NDB but its data and resources will be preserved.
func (api *DatabaseClustersServiceApi) DeregisterDatabaseCluster(ctx context.Context, request *import4.DeregisterDatabaseClusterRequest, args ...map[string]interface{}) (*import1.DeregisterDatabaseClusterApiResponse, error) {
    argMap := make(map[string]interface{})
	if len(args) > 0 {
        argMap = args[0]
    }

    uri := "/api/databasemgmt/v4.1.a1/config/databases/{extId}/$actions/deregister"

    // verify the required parameter 'extId' is set
	if nil == request.ExtId {
		return nil, client.ReportError("extId is required and must be specified")
	}

    // Path Params
    uri = strings.Replace(uri, "{"+"extId"+"}", url.PathEscape(client.ParameterToString(*request.ExtId, "")), -1)
	headerParams := make(map[string]string)
	queryParams := url.Values{}
	formParams := url.Values{}

	// to determine the Content-Type header 
    contentTypes := []string{}

    // to determine the Accept header 
	accepts := []string{"application/json"} 

	// Headers provided explicitly on operation takes precedence
	for headerKey, value := range argMap {
        // Skip platform generated headers
        if !api.headersToSkip[strings.ToLower(headerKey)] {
	        if value != nil {
				if headerValue, headerValueOk := value.(*string); headerValueOk {
					headerParams[headerKey] = *headerValue
				}
	        }
        }
	}


    authNames := []string{}

	apiClientResponse, err := api.ApiClient.CallApiWithContext(ctx, &uri, http.MethodPost, nil, queryParams, headerParams, formParams, accepts, contentTypes, authNames)
    if nil != err || nil == apiClientResponse {
    	return nil, err
	}


	unmarshalledResp := new(import1.DeregisterDatabaseClusterApiResponse)
	json.Unmarshal(apiClientResponse.([]byte), &unmarshalledResp)
	return unmarshalledResp, err
}

// Get a database cluster by its unique identifier
//
// Deprecated: This SDK method may not support backward compatibility with recent API updates and is therefore deprecated.
// Use (*DatabaseClustersServiceApi).GetDatabaseClusterById instead. 
func (api *DatabaseClustersApi) GetDatabaseClusterById(extId *string, args ...map[string]interface{}) (*import1.GetDatabaseClusterApiResponse, error) {
	if api.ServiceClient == nil {
		api.ServiceClient = NewDatabaseClustersServiceApi(api.ApiClient)
	}
	return api.ServiceClient.GetDatabaseClusterById(context.Background(), &import4.GetDatabaseClusterByIdRequest{
		ExtId: extId,
	}, args...)
}

// Get a database cluster by its unique identifier
func (api *DatabaseClustersServiceApi) GetDatabaseClusterById(ctx context.Context, request *import4.GetDatabaseClusterByIdRequest, args ...map[string]interface{}) (*import1.GetDatabaseClusterApiResponse, error) {
    argMap := make(map[string]interface{})
	if len(args) > 0 {
        argMap = args[0]
    }

    uri := "/api/databasemgmt/v4.1.a1/config/databases/{extId}"

    // verify the required parameter 'extId' is set
	if nil == request.ExtId {
		return nil, client.ReportError("extId is required and must be specified")
	}

    // Path Params
    uri = strings.Replace(uri, "{"+"extId"+"}", url.PathEscape(client.ParameterToString(*request.ExtId, "")), -1)
	headerParams := make(map[string]string)
	queryParams := url.Values{}
	formParams := url.Values{}

	// to determine the Content-Type header 
    contentTypes := []string{}

    // to determine the Accept header 
	accepts := []string{"application/json"} 

	// Headers provided explicitly on operation takes precedence
	for headerKey, value := range argMap {
        // Skip platform generated headers
        if !api.headersToSkip[strings.ToLower(headerKey)] {
	        if value != nil {
				if headerValue, headerValueOk := value.(*string); headerValueOk {
					headerParams[headerKey] = *headerValue
				}
	        }
        }
	}


    authNames := []string{}

	apiClientResponse, err := api.ApiClient.CallApiWithContext(ctx, &uri, http.MethodGet, nil, queryParams, headerParams, formParams, accepts, contentTypes, authNames)
    if nil != err || nil == apiClientResponse {
    	return nil, err
	}


	unmarshalledResp := new(import1.GetDatabaseClusterApiResponse)
	json.Unmarshal(apiClientResponse.([]byte), &unmarshalledResp)
	return unmarshalledResp, err
}

// List all database clusters managed by NDB
//
// Deprecated: This SDK method may not support backward compatibility with recent API updates and is therefore deprecated.
// Use (*DatabaseClustersServiceApi).ListDatabaseClusters instead. 
func (api *DatabaseClustersApi) ListDatabaseClusters(page_ *int, limit_ *int, filter_ *string, orderby_ *string, apply_ *string, args ...map[string]interface{}) (*import1.ListDatabaseClustersApiResponse, error) {
	if api.ServiceClient == nil {
		api.ServiceClient = NewDatabaseClustersServiceApi(api.ApiClient)
	}
	return api.ServiceClient.ListDatabaseClusters(context.Background(), &import4.ListDatabaseClustersRequest{
		Page_: page_,
		Limit_: limit_,
		Filter_: filter_,
		Orderby_: orderby_,
		Apply_: apply_,
	}, args...)
}

// List all database clusters managed by NDB
func (api *DatabaseClustersServiceApi) ListDatabaseClusters(ctx context.Context, request *import4.ListDatabaseClustersRequest, args ...map[string]interface{}) (*import1.ListDatabaseClustersApiResponse, error) {
    argMap := make(map[string]interface{})
	if len(args) > 0 {
        argMap = args[0]
    }

    uri := "/api/databasemgmt/v4.1.a1/config/databases"


	headerParams := make(map[string]string)
	queryParams := url.Values{}
	formParams := url.Values{}

	// to determine the Content-Type header 
    contentTypes := []string{}

    // to determine the Accept header 
	accepts := []string{"application/json"} 

    // Query Params
	if request.Page_ != nil {
          queryParams.Add("$page", client.ParameterToString(*request.Page_, ""))
	}
	if request.Limit_ != nil {
          queryParams.Add("$limit", client.ParameterToString(*request.Limit_, ""))
	}
	if request.Filter_ != nil {
          queryParams.Add("$filter", client.ParameterToString(*request.Filter_, ""))
	}
	if request.Orderby_ != nil {
          queryParams.Add("$orderby", client.ParameterToString(*request.Orderby_, ""))
	}
	if request.Apply_ != nil {
          queryParams.Add("$apply", client.ParameterToString(*request.Apply_, ""))
	}
	// Headers provided explicitly on operation takes precedence
	for headerKey, value := range argMap {
        // Skip platform generated headers
        if !api.headersToSkip[strings.ToLower(headerKey)] {
	        if value != nil {
				if headerValue, headerValueOk := value.(*string); headerValueOk {
					headerParams[headerKey] = *headerValue
				}
	        }
        }
	}


    authNames := []string{}

	apiClientResponse, err := api.ApiClient.CallApiWithContext(ctx, &uri, http.MethodGet, nil, queryParams, headerParams, formParams, accepts, contentTypes, authNames)
    if nil != err || nil == apiClientResponse {
    	return nil, err
	}


	unmarshalledResp := new(import1.ListDatabaseClustersApiResponse)
	json.Unmarshal(apiClientResponse.([]byte), &unmarshalledResp)
	return unmarshalledResp, err
}

// Update an existing database cluster. Name and description can be updated. For ContainerPostgresClusterDetails, update of allocatedSizeBytes will initiate storage expansion operation, update of numReadReplicas and numSyncReplicas will initiate horizontal scaling operation, update of databaseConfiguration will initiate database configuration update.
//
// Deprecated: This SDK method may not support backward compatibility with recent API updates and is therefore deprecated.
// Use (*DatabaseClustersServiceApi).UpdateDatabaseCluster instead. 
func (api *DatabaseClustersApi) UpdateDatabaseCluster(extId *string, body *import1.DatabaseCluster, args ...map[string]interface{}) (*import1.UpdateDatabaseClusterApiResponse, error) {
	if api.ServiceClient == nil {
		api.ServiceClient = NewDatabaseClustersServiceApi(api.ApiClient)
	}
	return api.ServiceClient.UpdateDatabaseCluster(context.Background(), &import4.UpdateDatabaseClusterRequest{
		ExtId: extId,
		Body: body,
	}, args...)
}

// Update an existing database cluster. Name and description can be updated. For ContainerPostgresClusterDetails, update of allocatedSizeBytes will initiate storage expansion operation, update of numReadReplicas and numSyncReplicas will initiate horizontal scaling operation, update of databaseConfiguration will initiate database configuration update.
func (api *DatabaseClustersServiceApi) UpdateDatabaseCluster(ctx context.Context, request *import4.UpdateDatabaseClusterRequest, args ...map[string]interface{}) (*import1.UpdateDatabaseClusterApiResponse, error) {
    argMap := make(map[string]interface{})
	if len(args) > 0 {
        argMap = args[0]
    }

    uri := "/api/databasemgmt/v4.1.a1/config/databases/{extId}"

    // verify the required parameter 'extId' is set
	if nil == request.ExtId {
		return nil, client.ReportError("extId is required and must be specified")
	}
    // verify the required parameter 'body' is set
	if nil == request.Body {
		return nil, client.ReportError("body is required and must be specified")
	}

    // Path Params
    uri = strings.Replace(uri, "{"+"extId"+"}", url.PathEscape(client.ParameterToString(*request.ExtId, "")), -1)
	headerParams := make(map[string]string)
	queryParams := url.Values{}
	formParams := url.Values{}

	// to determine the Content-Type header 
    contentTypes := []string{"application/json"}

    // to determine the Accept header 
	accepts := []string{"application/json"} 

	// Headers provided explicitly on operation takes precedence
	for headerKey, value := range argMap {
        // Skip platform generated headers
        if !api.headersToSkip[strings.ToLower(headerKey)] {
	        if value != nil {
				if headerValue, headerValueOk := value.(*string); headerValueOk {
					headerParams[headerKey] = *headerValue
				}
	        }
        }
	}


    authNames := []string{}

	apiClientResponse, err := api.ApiClient.CallApiWithContext(ctx, &uri, http.MethodPut, request.Body, queryParams, headerParams, formParams, accepts, contentTypes, authNames)
    if nil != err || nil == apiClientResponse {
    	return nil, err
	}


	unmarshalledResp := new(import1.UpdateDatabaseClusterApiResponse)
	json.Unmarshal(apiClientResponse.([]byte), &unmarshalledResp)
	return unmarshalledResp, err
}

