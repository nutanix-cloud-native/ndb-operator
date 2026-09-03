package api

import (
    "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/client"
	import1 "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/models/databasemgmt/v4/config"
	import3 "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/models/databasemgmt/v4/request/credentials"
	"encoding/json"
	"net/http"
    "net/url"
	"strings"
    "context"
)

type CredentialsApi struct {
	ApiClient *client.ApiClient
	headersToSkip map[string]bool
	ServiceClient *CredentialsServiceApi
}

type CredentialsServiceApi struct {
	ApiClient *client.ApiClient
	headersToSkip map[string]bool
}

func NewCredentialsApi(apiClient *client.ApiClient) *CredentialsApi {
	if apiClient == nil {
		apiClient = client.NewApiClient()
	}

	a := &CredentialsApi{
		ApiClient: apiClient,
	}

	headers := []string{ "authorization", "cookie", "host", "user-agent"  }
	a.headersToSkip = make(map[string]bool)
	for _, header := range headers  {
		a.headersToSkip[header] = true
	}

	a.ServiceClient = NewCredentialsServiceApi(a.ApiClient)

	return a
}

func NewCredentialsServiceApi(apiClient *client.ApiClient) *CredentialsServiceApi {
	if apiClient == nil {
		apiClient = client.NewApiClient()
	}

	a := &CredentialsServiceApi{
		ApiClient: apiClient,
	}

	headers := []string{ "authorization", "cookie", "host", "user-agent"  }
	a.headersToSkip = make(map[string]bool)
	for _, header := range headers  {
		a.headersToSkip[header] = true
	}

	return a
}


// Validate the supplied Kubernetes cluster credentials.
//
// Deprecated: This SDK method may not support backward compatibility with recent API updates and is therefore deprecated.
// Use (*CredentialsServiceApi).ValidateCredentials instead. 
func (api *CredentialsApi) ValidateCredentials(body *import1.ValidateCredentialsSpec, args ...map[string]interface{}) (*import1.ValidateCredentialsApiResponse, error) {
	if api.ServiceClient == nil {
		api.ServiceClient = NewCredentialsServiceApi(api.ApiClient)
	}
	return api.ServiceClient.ValidateCredentials(context.Background(), &import3.ValidateCredentialsRequest{
		Body: body,
	}, args...)
}

// Validate the supplied Kubernetes cluster credentials.
func (api *CredentialsServiceApi) ValidateCredentials(ctx context.Context, request *import3.ValidateCredentialsRequest, args ...map[string]interface{}) (*import1.ValidateCredentialsApiResponse, error) {
    argMap := make(map[string]interface{})
	if len(args) > 0 {
        argMap = args[0]
    }

    uri := "/api/databasemgmt/v4.1.a1/config/credentials/$actions/validate"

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


	unmarshalledResp := new(import1.ValidateCredentialsApiResponse)
	json.Unmarshal(apiClientResponse.([]byte), &unmarshalledResp)
	return unmarshalledResp, err
}

