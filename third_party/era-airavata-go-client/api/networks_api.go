package api

import (
    "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/client"
	import1 "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/models/databasemgmt/v4/config"
	import5 "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/models/databasemgmt/v4/request/networks"
	"encoding/json"
	"net/http"
    "net/url"
	"strings"
    "context"
)

type NetworksApi struct {
	ApiClient *client.ApiClient
	headersToSkip map[string]bool
	ServiceClient *NetworksServiceApi
}

type NetworksServiceApi struct {
	ApiClient *client.ApiClient
	headersToSkip map[string]bool
}

func NewNetworksApi(apiClient *client.ApiClient) *NetworksApi {
	if apiClient == nil {
		apiClient = client.NewApiClient()
	}

	a := &NetworksApi{
		ApiClient: apiClient,
	}

	headers := []string{ "authorization", "cookie", "host", "user-agent"  }
	a.headersToSkip = make(map[string]bool)
	for _, header := range headers  {
		a.headersToSkip[header] = true
	}

	a.ServiceClient = NewNetworksServiceApi(a.ApiClient)

	return a
}

func NewNetworksServiceApi(apiClient *client.ApiClient) *NetworksServiceApi {
	if apiClient == nil {
		apiClient = client.NewApiClient()
	}

	a := &NetworksServiceApi{
		ApiClient: apiClient,
	}

	headers := []string{ "authorization", "cookie", "host", "user-agent"  }
	a.headersToSkip = make(map[string]bool)
	for _, header := range headers  {
		a.headersToSkip[header] = true
	}

	return a
}


// Create a new database network. The operation is asynchronous and returns a task reference.
//
// Deprecated: This SDK method may not support backward compatibility with recent API updates and is therefore deprecated.
// Use (*NetworksServiceApi).CreateNetwork instead. 
func (api *NetworksApi) CreateNetwork(body *import1.Network, args ...map[string]interface{}) (*import1.CreateNetworkApiResponse, error) {
	if api.ServiceClient == nil {
		api.ServiceClient = NewNetworksServiceApi(api.ApiClient)
	}
	return api.ServiceClient.CreateNetwork(context.Background(), &import5.CreateNetworkRequest{
		Body: body,
	}, args...)
}

// Create a new database network. The operation is asynchronous and returns a task reference.
func (api *NetworksServiceApi) CreateNetwork(ctx context.Context, request *import5.CreateNetworkRequest, args ...map[string]interface{}) (*import1.CreateNetworkApiResponse, error) {
    argMap := make(map[string]interface{})
	if len(args) > 0 {
        argMap = args[0]
    }

    uri := "/api/databasemgmt/v4.1.a1/config/networks"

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


	unmarshalledResp := new(import1.CreateNetworkApiResponse)
	json.Unmarshal(apiClientResponse.([]byte), &unmarshalledResp)
	return unmarshalledResp, err
}

// Delete a database network by its unique identifier
//
// Deprecated: This SDK method may not support backward compatibility with recent API updates and is therefore deprecated.
// Use (*NetworksServiceApi).DeleteNetwork instead. 
func (api *NetworksApi) DeleteNetwork(extId *string, args ...map[string]interface{}) (*import1.DeleteNetworkApiResponse, error) {
	if api.ServiceClient == nil {
		api.ServiceClient = NewNetworksServiceApi(api.ApiClient)
	}
	return api.ServiceClient.DeleteNetwork(context.Background(), &import5.DeleteNetworkRequest{
		ExtId: extId,
	}, args...)
}

// Delete a database network by its unique identifier
func (api *NetworksServiceApi) DeleteNetwork(ctx context.Context, request *import5.DeleteNetworkRequest, args ...map[string]interface{}) (*import1.DeleteNetworkApiResponse, error) {
    argMap := make(map[string]interface{})
	if len(args) > 0 {
        argMap = args[0]
    }

    uri := "/api/databasemgmt/v4.1.a1/config/networks/{extId}"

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


	unmarshalledResp := new(import1.DeleteNetworkApiResponse)
	json.Unmarshal(apiClientResponse.([]byte), &unmarshalledResp)
	return unmarshalledResp, err
}

// Get a database network by its unique identifier
//
// Deprecated: This SDK method may not support backward compatibility with recent API updates and is therefore deprecated.
// Use (*NetworksServiceApi).GetNetworkById instead. 
func (api *NetworksApi) GetNetworkById(extId *string, args ...map[string]interface{}) (*import1.GetNetworkApiResponse, error) {
	if api.ServiceClient == nil {
		api.ServiceClient = NewNetworksServiceApi(api.ApiClient)
	}
	return api.ServiceClient.GetNetworkById(context.Background(), &import5.GetNetworkByIdRequest{
		ExtId: extId,
	}, args...)
}

// Get a database network by its unique identifier
func (api *NetworksServiceApi) GetNetworkById(ctx context.Context, request *import5.GetNetworkByIdRequest, args ...map[string]interface{}) (*import1.GetNetworkApiResponse, error) {
    argMap := make(map[string]interface{})
	if len(args) > 0 {
        argMap = args[0]
    }

    uri := "/api/databasemgmt/v4.1.a1/config/networks/{extId}"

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


	unmarshalledResp := new(import1.GetNetworkApiResponse)
	json.Unmarshal(apiClientResponse.([]byte), &unmarshalledResp)
	return unmarshalledResp, err
}

// List all database networks managed by NDB
//
// Deprecated: This SDK method may not support backward compatibility with recent API updates and is therefore deprecated.
// Use (*NetworksServiceApi).ListNetworks instead. 
func (api *NetworksApi) ListNetworks(page_ *int, limit_ *int, filter_ *string, orderby_ *string, args ...map[string]interface{}) (*import1.ListNetworksApiResponse, error) {
	if api.ServiceClient == nil {
		api.ServiceClient = NewNetworksServiceApi(api.ApiClient)
	}
	return api.ServiceClient.ListNetworks(context.Background(), &import5.ListNetworksRequest{
		Page_: page_,
		Limit_: limit_,
		Filter_: filter_,
		Orderby_: orderby_,
	}, args...)
}

// List all database networks managed by NDB
func (api *NetworksServiceApi) ListNetworks(ctx context.Context, request *import5.ListNetworksRequest, args ...map[string]interface{}) (*import1.ListNetworksApiResponse, error) {
    argMap := make(map[string]interface{})
	if len(args) > 0 {
        argMap = args[0]
    }

    uri := "/api/databasemgmt/v4.1.a1/config/networks"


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


	unmarshalledResp := new(import1.ListNetworksApiResponse)
	json.Unmarshal(apiClientResponse.([]byte), &unmarshalledResp)
	return unmarshalledResp, err
}

// Update an existing database network. For ContainerNetwork, only name, description and isDeprecated fields can be updated.
//
// Deprecated: This SDK method may not support backward compatibility with recent API updates and is therefore deprecated.
// Use (*NetworksServiceApi).UpdateNetwork instead. 
func (api *NetworksApi) UpdateNetwork(extId *string, body *import1.Network, args ...map[string]interface{}) (*import1.UpdateNetworkApiResponse, error) {
	if api.ServiceClient == nil {
		api.ServiceClient = NewNetworksServiceApi(api.ApiClient)
	}
	return api.ServiceClient.UpdateNetwork(context.Background(), &import5.UpdateNetworkRequest{
		ExtId: extId,
		Body: body,
	}, args...)
}

// Update an existing database network. For ContainerNetwork, only name, description and isDeprecated fields can be updated.
func (api *NetworksServiceApi) UpdateNetwork(ctx context.Context, request *import5.UpdateNetworkRequest, args ...map[string]interface{}) (*import1.UpdateNetworkApiResponse, error) {
    argMap := make(map[string]interface{})
	if len(args) > 0 {
        argMap = args[0]
    }

    uri := "/api/databasemgmt/v4.1.a1/config/networks/{extId}"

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


	unmarshalledResp := new(import1.UpdateNetworkApiResponse)
	json.Unmarshal(apiClientResponse.([]byte), &unmarshalledResp)
	return unmarshalledResp, err
}

