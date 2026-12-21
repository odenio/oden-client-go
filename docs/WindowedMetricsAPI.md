# \WindowedMetricsAPI

All URIs are relative to *https://api.oden.app*

Method | HTTP request | Description
------------- | ------------- | -------------
[**DeleteWindowedMetric**](WindowedMetricsAPI.md#DeleteWindowedMetric) | **Post** /v2/windowed_metric/delete | Delete a windowed metric
[**SearchWindowedMetricTemplateFunctions**](WindowedMetricsAPI.md#SearchWindowedMetricTemplateFunctions) | **Post** /v2/windowed_metric_template_function/search | List windowed metric template functions
[**SearchWindowedMetrics**](WindowedMetricsAPI.md#SearchWindowedMetrics) | **Post** /v2/windowed_metric/search | Search windowed metrics on a line



## DeleteWindowedMetric

> WindowedMetric DeleteWindowedMetric(ctx).DeleteCalculatedMetricRequest(deleteCalculatedMetricRequest).Execute()

Delete a windowed metric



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
	deleteCalculatedMetricRequest := *openapiclient.NewDeleteCalculatedMetricRequest(*openapiclient.NewLine(), "Id_example") // DeleteCalculatedMetricRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.WindowedMetricsAPI.DeleteWindowedMetric(context.Background()).DeleteCalculatedMetricRequest(deleteCalculatedMetricRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `WindowedMetricsAPI.DeleteWindowedMetric``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteWindowedMetric`: WindowedMetric
	fmt.Fprintf(os.Stdout, "Response from `WindowedMetricsAPI.DeleteWindowedMetric`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDeleteWindowedMetricRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **deleteCalculatedMetricRequest** | [**DeleteCalculatedMetricRequest**](DeleteCalculatedMetricRequest.md) |  | 

### Return type

[**WindowedMetric**](WindowedMetric.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchWindowedMetricTemplateFunctions

> []WindowedMetricTemplateFunction SearchWindowedMetricTemplateFunctions(ctx).SearchWindowedMetricTemplateFunctionsRequest(searchWindowedMetricTemplateFunctionsRequest).Execute()

List windowed metric template functions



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
	searchWindowedMetricTemplateFunctionsRequest := *openapiclient.NewSearchWindowedMetricTemplateFunctionsRequest() // SearchWindowedMetricTemplateFunctionsRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.WindowedMetricsAPI.SearchWindowedMetricTemplateFunctions(context.Background()).SearchWindowedMetricTemplateFunctionsRequest(searchWindowedMetricTemplateFunctionsRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `WindowedMetricsAPI.SearchWindowedMetricTemplateFunctions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchWindowedMetricTemplateFunctions`: []WindowedMetricTemplateFunction
	fmt.Fprintf(os.Stdout, "Response from `WindowedMetricsAPI.SearchWindowedMetricTemplateFunctions`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchWindowedMetricTemplateFunctionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchWindowedMetricTemplateFunctionsRequest** | [**SearchWindowedMetricTemplateFunctionsRequest**](SearchWindowedMetricTemplateFunctionsRequest.md) |  | 

### Return type

[**[]WindowedMetricTemplateFunction**](WindowedMetricTemplateFunction.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchWindowedMetrics

> []WindowedMetric SearchWindowedMetrics(ctx).SearchCalculatedMetricsRequest(searchCalculatedMetricsRequest).Execute()

Search windowed metrics on a line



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
	searchCalculatedMetricsRequest := *openapiclient.NewSearchCalculatedMetricsRequest(*openapiclient.NewLine()) // SearchCalculatedMetricsRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.WindowedMetricsAPI.SearchWindowedMetrics(context.Background()).SearchCalculatedMetricsRequest(searchCalculatedMetricsRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `WindowedMetricsAPI.SearchWindowedMetrics``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchWindowedMetrics`: []WindowedMetric
	fmt.Fprintf(os.Stdout, "Response from `WindowedMetricsAPI.SearchWindowedMetrics`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchWindowedMetricsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchCalculatedMetricsRequest** | [**SearchCalculatedMetricsRequest**](SearchCalculatedMetricsRequest.md) |  | 

### Return type

[**[]WindowedMetric**](WindowedMetric.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

