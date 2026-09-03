package api

import (
    "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/client"
	import1 "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/models/databasemgmt/v4/config"
	import2 "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/models/databasemgmt/v4/request/clustermanagement"
	"encoding/json"
	"net/http"
    "net/url"
	"strings"
    "context"
)

type ClusterManagementApi struct {
	ApiClient *client.ApiClient
	headersToSkip map[string]bool
	ServiceClient *ClusterManagementServiceApi
}

type ClusterManagementServiceApi struct {
	ApiClient *client.ApiClient
	headersToSkip map[string]bool
}

func NewClusterManagementApi(apiClient *client.ApiClient) *ClusterManagementApi {
	if apiClient == nil {
		apiClient = client.NewApiClient()
	}

	a := &ClusterManagementApi{
		ApiClient: apiClient,
	}

	headers := []string{ "authorization", "cookie", "host", "user-agent"  }
	a.headersToSkip = make(map[string]bool)
	for _, header := range headers  {
		a.headersToSkip[header] = true
	}

	a.ServiceClient = NewClusterManagementServiceApi(a.ApiClient)

	return a
}

func NewClusterManagementServiceApi(apiClient *client.ApiClient) *ClusterManagementServiceApi {
	if apiClient == nil {
		apiClient = client.NewApiClient()
	}

	a := &ClusterManagementServiceApi{
		ApiClient: apiClient,
	}

	headers := []string{ "authorization", "cookie", "host", "user-agent"  }
	a.headersToSkip = make(map[string]bool)
	for _, header := range headers  {
		a.headersToSkip[header] = true
	}

	return a
}


// Delete Cluster managed by NDB
//
// Deprecated: This SDK method may not support backward compatibility with recent API updates and is therefore deprecated.
// Use (*ClusterManagementServiceApi).DeleteCluster instead. 
func (api *ClusterManagementApi) DeleteCluster(extId *string, args ...map[string]interface{}) (*import1.DeleteClusterApiResponse, error) {
	if api.ServiceClient == nil {
		api.ServiceClient = NewClusterManagementServiceApi(api.ApiClient)
	}
	return api.ServiceClient.DeleteCluster(context.Background(), &import2.DeleteClusterRequest{
		ExtId: extId,
	}, args...)
}

// Delete Cluster managed by NDB
func (api *ClusterManagementServiceApi) DeleteCluster(ctx context.Context, request *import2.DeleteClusterRequest, args ...map[string]interface{}) (*import1.DeleteClusterApiResponse, error) {
    argMap := make(map[string]interface{})
	if len(args) > 0 {
        argMap = args[0]
    }

    uri := "/api/databasemgmt/v4.1.a1/config/clusters/{extId}"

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


	unmarshalledResp := new(import1.DeleteClusterApiResponse)
	json.Unmarshal(apiClientResponse.([]byte), &unmarshalledResp)
	return unmarshalledResp, err
}

// Get Cluster managed by NDB
//
// Deprecated: This SDK method may not support backward compatibility with recent API updates and is therefore deprecated.
// Use (*ClusterManagementServiceApi).GetClusterById instead. 
func (api *ClusterManagementApi) GetClusterById(extId *string, args ...map[string]interface{}) (*import1.GetClusterApiResponse, error) {
	if api.ServiceClient == nil {
		api.ServiceClient = NewClusterManagementServiceApi(api.ApiClient)
	}
	return api.ServiceClient.GetClusterById(context.Background(), &import2.GetClusterByIdRequest{
		ExtId: extId,
	}, args...)
}

// Get Cluster managed by NDB
func (api *ClusterManagementServiceApi) GetClusterById(ctx context.Context, request *import2.GetClusterByIdRequest, args ...map[string]interface{}) (*import1.GetClusterApiResponse, error) {
    argMap := make(map[string]interface{})
	if len(args) > 0 {
        argMap = args[0]
    }

    uri := "/api/databasemgmt/v4.1.a1/config/clusters/{extId}"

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


	unmarshalledResp := new(import1.GetClusterApiResponse)
	json.Unmarshal(apiClientResponse.([]byte), &unmarshalledResp)
	return unmarshalledResp, err
}

// List Clusters managed by NDB
//
// Deprecated: This SDK method may not support backward compatibility with recent API updates and is therefore deprecated.
// Use (*ClusterManagementServiceApi).ListClusters instead. 
func (api *ClusterManagementApi) ListClusters(page_ *int, limit_ *int, filter_ *string, orderby_ *string, apply_ *string, args ...map[string]interface{}) (*import1.ListClustersApiResponse, error) {
	if api.ServiceClient == nil {
		api.ServiceClient = NewClusterManagementServiceApi(api.ApiClient)
	}
	return api.ServiceClient.ListClusters(context.Background(), &import2.ListClustersRequest{
		Page_: page_,
		Limit_: limit_,
		Filter_: filter_,
		Orderby_: orderby_,
		Apply_: apply_,
	}, args...)
}

// List Clusters managed by NDB
func (api *ClusterManagementServiceApi) ListClusters(ctx context.Context, request *import2.ListClustersRequest, args ...map[string]interface{}) (*import1.ListClustersApiResponse, error) {
    argMap := make(map[string]interface{})
	if len(args) > 0 {
        argMap = args[0]
    }

    uri := "/api/databasemgmt/v4.1.a1/config/clusters"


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


	unmarshalledResp := new(import1.ListClustersApiResponse)
	json.Unmarshal(apiClientResponse.([]byte), &unmarshalledResp)
	return unmarshalledResp, err
}

// Register Cluster managed by NDB
//
// Deprecated: This SDK method may not support backward compatibility with recent API updates and is therefore deprecated.
// Use (*ClusterManagementServiceApi).RegisterCluster instead. 
func (api *ClusterManagementApi) RegisterCluster(body *import1.Cluster, dryrun_ *bool, args ...map[string]interface{}) (*import1.RegisterClusterApiResponse, error) {
	if api.ServiceClient == nil {
		api.ServiceClient = NewClusterManagementServiceApi(api.ApiClient)
	}
	return api.ServiceClient.RegisterCluster(context.Background(), &import2.RegisterClusterRequest{
		Body: body,
		Dryrun_: dryrun_,
	}, args...)
}

// Register Cluster managed by NDB
func (api *ClusterManagementServiceApi) RegisterCluster(ctx context.Context, request *import2.RegisterClusterRequest, args ...map[string]interface{}) (*import1.RegisterClusterApiResponse, error) {
    argMap := make(map[string]interface{})
	if len(args) > 0 {
        argMap = args[0]
    }

    uri := "/api/databasemgmt/v4.1.a1/config/clusters"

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

    // Query Params
	if request.Dryrun_ != nil {
          queryParams.Add("$dryrun", client.ParameterToString(*request.Dryrun_, ""))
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

	apiClientResponse, err := api.ApiClient.CallApiWithContext(ctx, &uri, http.MethodPost, request.Body, queryParams, headerParams, formParams, accepts, contentTypes, authNames)
    if nil != err || nil == apiClientResponse {
    	return nil, err
	}


	unmarshalledResp := new(import1.RegisterClusterApiResponse)
	json.Unmarshal(apiClientResponse.([]byte), &unmarshalledResp)
	return unmarshalledResp, err
}

// Update Cluster managed by NDB
//
// Deprecated: This SDK method may not support backward compatibility with recent API updates and is therefore deprecated.
// Use (*ClusterManagementServiceApi).UpdateCluster instead. 
func (api *ClusterManagementApi) UpdateCluster(extId *string, body *import1.Cluster, args ...map[string]interface{}) (*import1.UpdateClusterApiResponse, error) {
	if api.ServiceClient == nil {
		api.ServiceClient = NewClusterManagementServiceApi(api.ApiClient)
	}
	return api.ServiceClient.UpdateCluster(context.Background(), &import2.UpdateClusterRequest{
		ExtId: extId,
		Body: body,
	}, args...)
}

// Update Cluster managed by NDB
func (api *ClusterManagementServiceApi) UpdateCluster(ctx context.Context, request *import2.UpdateClusterRequest, args ...map[string]interface{}) (*import1.UpdateClusterApiResponse, error) {
    argMap := make(map[string]interface{})
	if len(args) > 0 {
        argMap = args[0]
    }

    uri := "/api/databasemgmt/v4.1.a1/config/clusters/{extId}"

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


	unmarshalledResp := new(import1.UpdateClusterApiResponse)
	json.Unmarshal(apiClientResponse.([]byte), &unmarshalledResp)
	return unmarshalledResp, err
}

