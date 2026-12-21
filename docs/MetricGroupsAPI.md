# \MetricGroupsAPI

All URIs are relative to *https://api.oden.app*

Method | HTTP request | Description
------------- | ------------- | -------------
[**DeleteMetricGroup**](MetricGroupsAPI.md#DeleteMetricGroup) | **Post** /v2/metric_group/delete | Delete a metric group
[**DeleteMetricGroupMappings**](MetricGroupsAPI.md#DeleteMetricGroupMappings) | **Post** /v2/metric_group_mappings/delete | Unmap metrics from metric groups
[**SearchMetricGroups**](MetricGroupsAPI.md#SearchMetricGroups) | **Post** /v2/metric_group/search | Search metric groups
[**SetMetricGroup**](MetricGroupsAPI.md#SetMetricGroup) | **Post** /v2/metric_group/set | Create or update a metric group
[**SetMetricGroupLabels**](MetricGroupsAPI.md#SetMetricGroupLabels) | **Post** /v2/metric_group_labels/set | Replace a metric group&#39;s labels
[**SetMetricGroupMappings**](MetricGroupsAPI.md#SetMetricGroupMappings) | **Post** /v2/metric_group_mappings/set | Map metrics into metric groups



## DeleteMetricGroup

> MetricGroup DeleteMetricGroup(ctx).DeleteMetricGroupRequest(deleteMetricGroupRequest).Execute()

Delete a metric group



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
	deleteMetricGroupRequest := *openapiclient.NewDeleteMetricGroupRequest(*openapiclient.NewMetricGroup()) // DeleteMetricGroupRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MetricGroupsAPI.DeleteMetricGroup(context.Background()).DeleteMetricGroupRequest(deleteMetricGroupRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricGroupsAPI.DeleteMetricGroup``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteMetricGroup`: MetricGroup
	fmt.Fprintf(os.Stdout, "Response from `MetricGroupsAPI.DeleteMetricGroup`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDeleteMetricGroupRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **deleteMetricGroupRequest** | [**DeleteMetricGroupRequest**](DeleteMetricGroupRequest.md) |  | 

### Return type

[**MetricGroup**](MetricGroup.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteMetricGroupMappings

> []MetricGroupMapping DeleteMetricGroupMappings(ctx).SetMetricGroupMappingsRequest(setMetricGroupMappingsRequest).Execute()

Unmap metrics from metric groups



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
	setMetricGroupMappingsRequest := *openapiclient.NewSetMetricGroupMappingsRequest([]openapiclient.MetricGroupMapping{*openapiclient.NewMetricGroupMapping("MetricId_example", *openapiclient.NewMetricGroup())}) // SetMetricGroupMappingsRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MetricGroupsAPI.DeleteMetricGroupMappings(context.Background()).SetMetricGroupMappingsRequest(setMetricGroupMappingsRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricGroupsAPI.DeleteMetricGroupMappings``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteMetricGroupMappings`: []MetricGroupMapping
	fmt.Fprintf(os.Stdout, "Response from `MetricGroupsAPI.DeleteMetricGroupMappings`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDeleteMetricGroupMappingsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **setMetricGroupMappingsRequest** | [**SetMetricGroupMappingsRequest**](SetMetricGroupMappingsRequest.md) |  | 

### Return type

[**[]MetricGroupMapping**](MetricGroupMapping.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchMetricGroups

> []MetricGroup SearchMetricGroups(ctx).MetricGroup(metricGroup).Execute()

Search metric groups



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
	metricGroup := *openapiclient.NewMetricGroup() // MetricGroup | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MetricGroupsAPI.SearchMetricGroups(context.Background()).MetricGroup(metricGroup).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricGroupsAPI.SearchMetricGroups``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchMetricGroups`: []MetricGroup
	fmt.Fprintf(os.Stdout, "Response from `MetricGroupsAPI.SearchMetricGroups`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchMetricGroupsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **metricGroup** | [**MetricGroup**](MetricGroup.md) |  | 

### Return type

[**[]MetricGroup**](MetricGroup.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetMetricGroup

> MetricGroup SetMetricGroup(ctx).SetMetricGroupRequest(setMetricGroupRequest).Execute()

Create or update a metric group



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
	setMetricGroupRequest := *openapiclient.NewSetMetricGroupRequest() // SetMetricGroupRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MetricGroupsAPI.SetMetricGroup(context.Background()).SetMetricGroupRequest(setMetricGroupRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricGroupsAPI.SetMetricGroup``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetMetricGroup`: MetricGroup
	fmt.Fprintf(os.Stdout, "Response from `MetricGroupsAPI.SetMetricGroup`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetMetricGroupRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **setMetricGroupRequest** | [**SetMetricGroupRequest**](SetMetricGroupRequest.md) |  | 

### Return type

[**MetricGroup**](MetricGroup.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetMetricGroupLabels

> MetricGroup SetMetricGroupLabels(ctx).SetMetricGroupLabelsRequest(setMetricGroupLabelsRequest).Execute()

Replace a metric group's labels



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
	setMetricGroupLabelsRequest := *openapiclient.NewSetMetricGroupLabelsRequest(*openapiclient.NewMetricGroup(), []openapiclient.MetricGroupLabel{*openapiclient.NewMetricGroupLabel("Name_example")}) // SetMetricGroupLabelsRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MetricGroupsAPI.SetMetricGroupLabels(context.Background()).SetMetricGroupLabelsRequest(setMetricGroupLabelsRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricGroupsAPI.SetMetricGroupLabels``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetMetricGroupLabels`: MetricGroup
	fmt.Fprintf(os.Stdout, "Response from `MetricGroupsAPI.SetMetricGroupLabels`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetMetricGroupLabelsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **setMetricGroupLabelsRequest** | [**SetMetricGroupLabelsRequest**](SetMetricGroupLabelsRequest.md) |  | 

### Return type

[**MetricGroup**](MetricGroup.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetMetricGroupMappings

> []MetricGroupMapping SetMetricGroupMappings(ctx).SetMetricGroupMappingsRequest(setMetricGroupMappingsRequest).Execute()

Map metrics into metric groups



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
	setMetricGroupMappingsRequest := *openapiclient.NewSetMetricGroupMappingsRequest([]openapiclient.MetricGroupMapping{*openapiclient.NewMetricGroupMapping("MetricId_example", *openapiclient.NewMetricGroup())}) // SetMetricGroupMappingsRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MetricGroupsAPI.SetMetricGroupMappings(context.Background()).SetMetricGroupMappingsRequest(setMetricGroupMappingsRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MetricGroupsAPI.SetMetricGroupMappings``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetMetricGroupMappings`: []MetricGroupMapping
	fmt.Fprintf(os.Stdout, "Response from `MetricGroupsAPI.SetMetricGroupMappings`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetMetricGroupMappingsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **setMetricGroupMappingsRequest** | [**SetMetricGroupMappingsRequest**](SetMetricGroupMappingsRequest.md) |  | 

### Return type

[**[]MetricGroupMapping**](MetricGroupMapping.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

