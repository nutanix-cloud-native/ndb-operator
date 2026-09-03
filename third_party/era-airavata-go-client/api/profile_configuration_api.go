package api

import (
    "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/client"
	import1 "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/models/databasemgmt/v4/config"
	import6 "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/models/databasemgmt/v4/request/profileconfiguration"
	"encoding/json"
	"net/http"
    "net/url"
	"strings"
    "context"
)

type ProfileConfigurationApi struct {
	ApiClient *client.ApiClient
	headersToSkip map[string]bool
	ServiceClient *ProfileConfigurationServiceApi
}

type ProfileConfigurationServiceApi struct {
	ApiClient *client.ApiClient
	headersToSkip map[string]bool
}

func NewProfileConfigurationApi(apiClient *client.ApiClient) *ProfileConfigurationApi {
	if apiClient == nil {
		apiClient = client.NewApiClient()
	}

	a := &ProfileConfigurationApi{
		ApiClient: apiClient,
	}

	headers := []string{ "authorization", "cookie", "host", "user-agent"  }
	a.headersToSkip = make(map[string]bool)
	for _, header := range headers  {
		a.headersToSkip[header] = true
	}

	a.ServiceClient = NewProfileConfigurationServiceApi(a.ApiClient)

	return a
}

func NewProfileConfigurationServiceApi(apiClient *client.ApiClient) *ProfileConfigurationServiceApi {
	if apiClient == nil {
		apiClient = client.NewApiClient()
	}

	a := &ProfileConfigurationServiceApi{
		ApiClient: apiClient,
	}

	headers := []string{ "authorization", "cookie", "host", "user-agent"  }
	a.headersToSkip = make(map[string]bool)
	for _, header := range headers  {
		a.headersToSkip[header] = true
	}

	return a
}


// Create a new database profile or validate profile configuration using dry-run mode. When $dryRun=true, the API performs validation only and returns a task reference. When $dryRun=false, the API creates the profile and returns the full resource.
//
// Deprecated: This SDK method may not support backward compatibility with recent API updates and is therefore deprecated.
// Use (*ProfileConfigurationServiceApi).CreateProfile instead. 
func (api *ProfileConfigurationApi) CreateProfile(body *import1.Profile, dryrun_ *bool, args ...map[string]interface{}) (*import1.CreateProfileApiResponse, error) {
	if api.ServiceClient == nil {
		api.ServiceClient = NewProfileConfigurationServiceApi(api.ApiClient)
	}
	return api.ServiceClient.CreateProfile(context.Background(), &import6.CreateProfileRequest{
		Body: body,
		Dryrun_: dryrun_,
	}, args...)
}

// Create a new database profile or validate profile configuration using dry-run mode. When $dryRun=true, the API performs validation only and returns a task reference. When $dryRun=false, the API creates the profile and returns the full resource.
func (api *ProfileConfigurationServiceApi) CreateProfile(ctx context.Context, request *import6.CreateProfileRequest, args ...map[string]interface{}) (*import1.CreateProfileApiResponse, error) {
    argMap := make(map[string]interface{})
	if len(args) > 0 {
        argMap = args[0]
    }

    uri := "/api/databasemgmt/v4.1.a1/config/profiles"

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


	unmarshalledResp := new(import1.CreateProfileApiResponse)
	json.Unmarshal(apiClientResponse.([]byte), &unmarshalledResp)
	return unmarshalledResp, err
}

// Delete a database profile by its unique identifier
//
// Deprecated: This SDK method may not support backward compatibility with recent API updates and is therefore deprecated.
// Use (*ProfileConfigurationServiceApi).DeleteProfile instead. 
func (api *ProfileConfigurationApi) DeleteProfile(extId *string, args ...map[string]interface{}) (*import1.DeleteProfileApiResponse, error) {
	if api.ServiceClient == nil {
		api.ServiceClient = NewProfileConfigurationServiceApi(api.ApiClient)
	}
	return api.ServiceClient.DeleteProfile(context.Background(), &import6.DeleteProfileRequest{
		ExtId: extId,
	}, args...)
}

// Delete a database profile by its unique identifier
func (api *ProfileConfigurationServiceApi) DeleteProfile(ctx context.Context, request *import6.DeleteProfileRequest, args ...map[string]interface{}) (*import1.DeleteProfileApiResponse, error) {
    argMap := make(map[string]interface{})
	if len(args) > 0 {
        argMap = args[0]
    }

    uri := "/api/databasemgmt/v4.1.a1/config/profiles/{extId}"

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


	unmarshalledResp := new(import1.DeleteProfileApiResponse)
	json.Unmarshal(apiClientResponse.([]byte), &unmarshalledResp)
	return unmarshalledResp, err
}

// Get a database profile by its unique identifier
//
// Deprecated: This SDK method may not support backward compatibility with recent API updates and is therefore deprecated.
// Use (*ProfileConfigurationServiceApi).GetProfileById instead. 
func (api *ProfileConfigurationApi) GetProfileById(extId *string, args ...map[string]interface{}) (*import1.GetProfileApiResponse, error) {
	if api.ServiceClient == nil {
		api.ServiceClient = NewProfileConfigurationServiceApi(api.ApiClient)
	}
	return api.ServiceClient.GetProfileById(context.Background(), &import6.GetProfileByIdRequest{
		ExtId: extId,
	}, args...)
}

// Get a database profile by its unique identifier
func (api *ProfileConfigurationServiceApi) GetProfileById(ctx context.Context, request *import6.GetProfileByIdRequest, args ...map[string]interface{}) (*import1.GetProfileApiResponse, error) {
    argMap := make(map[string]interface{})
	if len(args) > 0 {
        argMap = args[0]
    }

    uri := "/api/databasemgmt/v4.1.a1/config/profiles/{extId}"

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


	unmarshalledResp := new(import1.GetProfileApiResponse)
	json.Unmarshal(apiClientResponse.([]byte), &unmarshalledResp)
	return unmarshalledResp, err
}

// List all database profiles managed by NDB
//
// Deprecated: This SDK method may not support backward compatibility with recent API updates and is therefore deprecated.
// Use (*ProfileConfigurationServiceApi).ListProfiles instead. 
func (api *ProfileConfigurationApi) ListProfiles(page_ *int, limit_ *int, filter_ *string, orderby_ *string, args ...map[string]interface{}) (*import1.ListProfilesApiResponse, error) {
	if api.ServiceClient == nil {
		api.ServiceClient = NewProfileConfigurationServiceApi(api.ApiClient)
	}
	return api.ServiceClient.ListProfiles(context.Background(), &import6.ListProfilesRequest{
		Page_: page_,
		Limit_: limit_,
		Filter_: filter_,
		Orderby_: orderby_,
	}, args...)
}

// List all database profiles managed by NDB
func (api *ProfileConfigurationServiceApi) ListProfiles(ctx context.Context, request *import6.ListProfilesRequest, args ...map[string]interface{}) (*import1.ListProfilesApiResponse, error) {
    argMap := make(map[string]interface{})
	if len(args) > 0 {
        argMap = args[0]
    }

    uri := "/api/databasemgmt/v4.1.a1/config/profiles"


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


	unmarshalledResp := new(import1.ListProfilesApiResponse)
	json.Unmarshal(apiClientResponse.([]byte), &unmarshalledResp)
	return unmarshalledResp, err
}

// Update an existing database profile. Only name, description, isPublished, and isDeprecated fields can be updated.
//
// Deprecated: This SDK method may not support backward compatibility with recent API updates and is therefore deprecated.
// Use (*ProfileConfigurationServiceApi).UpdateProfile instead. 
func (api *ProfileConfigurationApi) UpdateProfile(extId *string, body *import1.Profile, args ...map[string]interface{}) (*import1.UpdateProfileApiResponse, error) {
	if api.ServiceClient == nil {
		api.ServiceClient = NewProfileConfigurationServiceApi(api.ApiClient)
	}
	return api.ServiceClient.UpdateProfile(context.Background(), &import6.UpdateProfileRequest{
		ExtId: extId,
		Body: body,
	}, args...)
}

// Update an existing database profile. Only name, description, isPublished, and isDeprecated fields can be updated.
func (api *ProfileConfigurationServiceApi) UpdateProfile(ctx context.Context, request *import6.UpdateProfileRequest, args ...map[string]interface{}) (*import1.UpdateProfileApiResponse, error) {
    argMap := make(map[string]interface{})
	if len(args) > 0 {
        argMap = args[0]
    }

    uri := "/api/databasemgmt/v4.1.a1/config/profiles/{extId}"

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


	unmarshalledResp := new(import1.UpdateProfileApiResponse)
	json.Unmarshal(apiClientResponse.([]byte), &unmarshalledResp)
	return unmarshalledResp, err
}

