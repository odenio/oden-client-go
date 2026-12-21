# \CalculatedMetricsAPI

All URIs are relative to *https://api.oden.app*

Method | HTTP request | Description
------------- | ------------- | -------------
[**DeleteCalculatedMetric**](CalculatedMetricsAPI.md#DeleteCalculatedMetric) | **Post** /v2/calculated_metric/delete | Delete a calculated metric
[**SearchCalculatedMetrics**](CalculatedMetricsAPI.md#SearchCalculatedMetrics) | **Post** /v2/calculated_metric/search | Search calculated metrics on a line
[**SetCalculatedMetric**](CalculatedMetricsAPI.md#SetCalculatedMetric) | **Post** /v2/calculated_metric/set | Create or update a calculated metric



## DeleteCalculatedMetric

> CalculatedMetric DeleteCalculatedMetric(ctx).DeleteCalculatedMetricRequest(deleteCalculatedMetricRequest).Execute()

Delete a calculated metric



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
	resp, r, err := apiClient.CalculatedMetricsAPI.DeleteCalculatedMetric(context.Background()).DeleteCalculatedMetricRequest(deleteCalculatedMetricRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CalculatedMetricsAPI.DeleteCalculatedMetric``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteCalculatedMetric`: CalculatedMetric
	fmt.Fprintf(os.Stdout, "Response from `CalculatedMetricsAPI.DeleteCalculatedMetric`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDeleteCalculatedMetricRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **deleteCalculatedMetricRequest** | [**DeleteCalculatedMetricRequest**](DeleteCalculatedMetricRequest.md) |  | 

### Return type

[**CalculatedMetric**](CalculatedMetric.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchCalculatedMetrics

> []CalculatedMetric SearchCalculatedMetrics(ctx).SearchCalculatedMetricsRequest(searchCalculatedMetricsRequest).Execute()

Search calculated metrics on a line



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
	resp, r, err := apiClient.CalculatedMetricsAPI.SearchCalculatedMetrics(context.Background()).SearchCalculatedMetricsRequest(searchCalculatedMetricsRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CalculatedMetricsAPI.SearchCalculatedMetrics``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchCalculatedMetrics`: []CalculatedMetric
	fmt.Fprintf(os.Stdout, "Response from `CalculatedMetricsAPI.SearchCalculatedMetrics`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchCalculatedMetricsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchCalculatedMetricsRequest** | [**SearchCalculatedMetricsRequest**](SearchCalculatedMetricsRequest.md) |  | 

### Return type

[**[]CalculatedMetric**](CalculatedMetric.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetCalculatedMetric

> CalculatedMetric SetCalculatedMetric(ctx).SetCalculatedMetricRequest(setCalculatedMetricRequest).Execute()

Create or update a calculated metric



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
	setCalculatedMetricRequest := *openapiclient.NewSetCalculatedMetricRequest(*openapiclient.NewLine()) // SetCalculatedMetricRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CalculatedMetricsAPI.SetCalculatedMetric(context.Background()).SetCalculatedMetricRequest(setCalculatedMetricRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CalculatedMetricsAPI.SetCalculatedMetric``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetCalculatedMetric`: CalculatedMetric
	fmt.Fprintf(os.Stdout, "Response from `CalculatedMetricsAPI.SetCalculatedMetric`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetCalculatedMetricRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **setCalculatedMetricRequest** | [**SetCalculatedMetricRequest**](SetCalculatedMetricRequest.md) |  | 

### Return type

[**CalculatedMetric**](CalculatedMetric.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

