# \MetricsAPI

All URIs are relative to *https://api.oden.app*

Method | HTTP request | Description
------------- | ------------- | -------------
[**DeleteMetrics**](MetricsAPI.md#DeleteMetrics) | **Post** /v2/metrics/delete | Delete raw metrics from a line
[**SearchMetrics**](MetricsAPI.md#SearchMetrics) | **Post** /v2/metrics/search | Search metrics on a line
[**SearchUnmappedTags**](MetricsAPI.md#SearchUnmappedTags) | **Post** /v2/unmapped_tag/search | Search the unmapped tags devices are streaming
[**SetMetrics**](MetricsAPI.md#SetMetrics) | **Post** /v2/metrics/set | Create or update raw metrics on a line



## DeleteMetrics

> []Metric DeleteMetrics(ctx).DeleteMetricsRequest(deleteMetricsRequest).Execute()

Delete raw metrics from a line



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
	deleteMetricsRequest := *openapiclient.NewDeleteMetricsRequest(*openapiclient.NewLine(), []string{"Ids_example"}) // DeleteMetricsRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MetricsAPI.DeleteMetrics(context.Background()).DeleteMetricsRequest(deleteMetricsRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricsAPI.DeleteMetrics``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteMetrics`: []Metric
	fmt.Fprintf(os.Stdout, "Response from `MetricsAPI.DeleteMetrics`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDeleteMetricsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **deleteMetricsRequest** | [**DeleteMetricsRequest**](DeleteMetricsRequest.md) |  | 

### Return type

[**[]Metric**](Metric.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchMetrics

> []Metric SearchMetrics(ctx).SearchMetricsRequest(searchMetricsRequest).Execute()

Search metrics on a line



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
	searchMetricsRequest := *openapiclient.NewSearchMetricsRequest(*openapiclient.NewLine()) // SearchMetricsRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MetricsAPI.SearchMetrics(context.Background()).SearchMetricsRequest(searchMetricsRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricsAPI.SearchMetrics``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchMetrics`: []Metric
	fmt.Fprintf(os.Stdout, "Response from `MetricsAPI.SearchMetrics`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchMetricsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchMetricsRequest** | [**SearchMetricsRequest**](SearchMetricsRequest.md) |  | 

### Return type

[**[]Metric**](Metric.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchUnmappedTags

> []DeviceTags SearchUnmappedTags(ctx).SearchUnmappedTagsRequest(searchUnmappedTagsRequest).Execute()

Search the unmapped tags devices are streaming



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
	searchUnmappedTagsRequest := *openapiclient.NewSearchUnmappedTagsRequest() // SearchUnmappedTagsRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MetricsAPI.SearchUnmappedTags(context.Background()).SearchUnmappedTagsRequest(searchUnmappedTagsRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricsAPI.SearchUnmappedTags``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchUnmappedTags`: []DeviceTags
	fmt.Fprintf(os.Stdout, "Response from `MetricsAPI.SearchUnmappedTags`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchUnmappedTagsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchUnmappedTagsRequest** | [**SearchUnmappedTagsRequest**](SearchUnmappedTagsRequest.md) |  | 

### Return type

[**[]DeviceTags**](DeviceTags.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetMetrics

> []Metric SetMetrics(ctx).SetMetricsRequest(setMetricsRequest).Execute()

Create or update raw metrics on a line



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
	setMetricsRequest := *openapiclient.NewSetMetricsRequest(*openapiclient.NewLine(), []openapiclient.SetMetricsRequestMetricsInner{*openapiclient.NewSetMetricsRequestMetricsInner()}) // SetMetricsRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MetricsAPI.SetMetrics(context.Background()).SetMetricsRequest(setMetricsRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricsAPI.SetMetrics``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetMetrics`: []Metric
	fmt.Fprintf(os.Stdout, "Response from `MetricsAPI.SetMetrics`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetMetricsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **setMetricsRequest** | [**SetMetricsRequest**](SetMetricsRequest.md) |  | 

### Return type

[**[]Metric**](Metric.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

