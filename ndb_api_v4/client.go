package ndb_api_v4

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	sdkapi "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/api"
	sdkclient "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/client"
	sdkconfig "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/models/databasemgmt/v4/config"
	sdkrequest "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/models/databasemgmt/v4/request/databaseclusters"
)

const legacyBasePath = "/era/v0.9"

type databaseClustersService interface {
	CreateDatabaseCluster(context.Context, *sdkrequest.CreateDatabaseClusterRequest, ...map[string]interface{}) (*sdkconfig.CreateDatabaseClusterApiResponse, error)
	UpdateDatabaseCluster(context.Context, *sdkrequest.UpdateDatabaseClusterRequest, ...map[string]interface{}) (*sdkconfig.UpdateDatabaseClusterApiResponse, error)
	ListDatabaseClusters(context.Context, *sdkrequest.ListDatabaseClustersRequest, ...map[string]interface{}) (*sdkconfig.ListDatabaseClustersApiResponse, error)
	GetDatabaseClusterById(context.Context, *sdkrequest.GetDatabaseClusterByIdRequest, ...map[string]interface{}) (*sdkconfig.GetDatabaseClusterApiResponse, error)
	DeleteDatabaseCluster(context.Context, *sdkrequest.DeleteDatabaseClusterRequest, ...map[string]interface{}) (*sdkconfig.DeleteDatabaseClusterApiResponse, error)
}

// Client implements Provider and TaskLinkClient.
type Client struct {
	databases     databaseClustersService
	apiClient     *sdkclient.ApiClient
	baseURL       *url.URL
	authorization string
	httpClient    *http.Client
}

// NewClient constructs an NDB v4 API client from an endpoint URL. A legacy
// /era/v0.9 suffix is removed because generated v4 operations have own base path
func NewClient(endpoint, username, password string, skipTLSVerify bool) (*Client, error) {
	baseURL, err := normalizeEndpoint(endpoint)
	if err != nil {
		return nil, err
	}

	port := 443
	if baseURL.Scheme == "http" {
		port = 80
	}
	if baseURL.Port() != "" {
		port, err = net.LookupPort("tcp", baseURL.Port())
		if err != nil {
			return nil, fmt.Errorf("invalid endpoint port: %w", err)
		}
	}

	host := baseURL.Hostname()
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	authorization := "Basic " + base64.StdEncoding.EncodeToString([]byte(username+":"+password))

	generated := sdkclient.NewApiClient()
	generated.Scheme = baseURL.Scheme
	generated.Host = host
	generated.Port = port
	generated.SetUserName(username)
	generated.SetPassword(password)
	generated.SetVerifySSL(!skipTLSVerify)
	generated.AddDefaultHeader("Authorization", authorization)

	databasesAPI := sdkapi.NewDatabaseClustersApi(generated)
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: skipTLSVerify}

	return &Client{
		databases:     databasesAPI.ServiceClient,
		apiClient:     generated,
		baseURL:       baseURL,
		authorization: authorization,
		httpClient: &http.Client{
			Transport: transport,
			Timeout:   70 * time.Second,
		},
	}, nil
}

func normalizeEndpoint(endpoint string) (*url.URL, error) {
	parsed, err := url.Parse(strings.TrimSpace(endpoint))
	if err != nil {
		return nil, fmt.Errorf("parse endpoint: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, fmt.Errorf("endpoint must use http or https")
	}
	if parsed.Hostname() == "" {
		return nil, fmt.Errorf("endpoint must include a host")
	}
	if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, fmt.Errorf("endpoint must not include user info, query, or fragment")
	}

	path := strings.TrimRight(parsed.EscapedPath(), "/")
	if strings.EqualFold(path, legacyBasePath) {
		path = ""
	}
	if path != "" {
		return nil, fmt.Errorf("unsupported endpoint path %q", parsed.Path)
	}
	parsed.Path = ""
	parsed.RawPath = ""
	return parsed, nil
}
