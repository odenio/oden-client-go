# \ProcessAIAPI

All URIs are relative to *https://api.oden.app*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetProcessAiConfig**](ProcessAIAPI.md#GetProcessAiConfig) | **Post** /v2/process_ai_config/search | Get the Process AI config for a line
[**SearchProcessAiConfigRevisions**](ProcessAIAPI.md#SearchProcessAiConfigRevisions) | **Post** /v2/process_ai_config_revisions/search | List revisions of a line&#39;s Process AI config
[**SetProcessAiConfig**](ProcessAIAPI.md#SetProcessAiConfig) | **Post** /v2/process_ai_config/set | Save and publish a line&#39;s Process AI config



## GetProcessAiConfig

> ProcessAIConfig GetProcessAiConfig(ctx).GetProcessAiConfigRequest(getProcessAiConfigRequest).Execute()

Get the Process AI config for a line



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/odenio/oden-client-go"
)

func main() {
	getProcessAiConfigRequest := *openapiclient.NewGetProcessAiConfigRequest(*openapiclient.NewLine()) // GetProcessAiConfigRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ProcessAIAPI.GetProcessAiConfig(context.Background()).GetProcessAiConfigRequest(getProcessAiConfigRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ProcessAIAPI.GetProcessAiConfig``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetProcessAiConfig`: ProcessAIConfig
	fmt.Fprintf(os.Stdout, "Response from `ProcessAIAPI.GetProcessAiConfig`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetProcessAiConfigRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **getProcessAiConfigRequest** | [**GetProcessAiConfigRequest**](GetProcessAiConfigRequest.md) |  | 

### Return type

[**ProcessAIConfig**](ProcessAIConfig.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchProcessAiConfigRevisions

> []ProcessAIConfig SearchProcessAiConfigRevisions(ctx).SearchProcessAiConfigRevisionsRequest(searchProcessAiConfigRevisionsRequest).Execute()

List revisions of a line's Process AI config



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/odenio/oden-client-go"
)

func main() {
	searchProcessAiConfigRevisionsRequest := *openapiclient.NewSearchProcessAiConfigRevisionsRequest(*openapiclient.NewLine()) // SearchProcessAiConfigRevisionsRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ProcessAIAPI.SearchProcessAiConfigRevisions(context.Background()).SearchProcessAiConfigRevisionsRequest(searchProcessAiConfigRevisionsRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ProcessAIAPI.SearchProcessAiConfigRevisions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchProcessAiConfigRevisions`: []ProcessAIConfig
	fmt.Fprintf(os.Stdout, "Response from `ProcessAIAPI.SearchProcessAiConfigRevisions`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchProcessAiConfigRevisionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchProcessAiConfigRevisionsRequest** | [**SearchProcessAiConfigRevisionsRequest**](SearchProcessAiConfigRevisionsRequest.md) |  | 

### Return type

[**[]ProcessAIConfig**](ProcessAIConfig.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetProcessAiConfig

> ProcessAIConfig SetProcessAiConfig(ctx).SetProcessAiConfigRequest(setProcessAiConfigRequest).Execute()

Save and publish a line's Process AI config



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/odenio/oden-client-go"
)

func main() {
	setProcessAiConfigRequest := *openapiclient.NewSetProcessAiConfigRequest(*openapiclient.NewLine(), map[string]interface{}{"key": interface{}(123)}) // SetProcessAiConfigRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ProcessAIAPI.SetProcessAiConfig(context.Background()).SetProcessAiConfigRequest(setProcessAiConfigRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ProcessAIAPI.SetProcessAiConfig``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetProcessAiConfig`: ProcessAIConfig
	fmt.Fprintf(os.Stdout, "Response from `ProcessAIAPI.SetProcessAiConfig`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetProcessAiConfigRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **setProcessAiConfigRequest** | [**SetProcessAiConfigRequest**](SetProcessAiConfigRequest.md) |  | 

### Return type

[**ProcessAIConfig**](ProcessAIConfig.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

