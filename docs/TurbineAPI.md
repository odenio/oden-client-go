# \TurbineAPI

All URIs are relative to *https://api.oden.app*

Method | HTTP request | Description
------------- | ------------- | -------------
[**DeleteOqlGeneratedMetric**](TurbineAPI.md#DeleteOqlGeneratedMetric) | **Post** /v2/oql_generated_metric/delete | Delete an OQL-generated metric
[**DeleteScheduledQuery**](TurbineAPI.md#DeleteScheduledQuery) | **Post** /v2/scheduled_query/delete | Delete a scheduled OQL query
[**SearchOqlGeneratedMetrics**](TurbineAPI.md#SearchOqlGeneratedMetrics) | **Post** /v2/oql_generated_metric/search | Search OQL-generated metrics
[**SearchScheduledQueries**](TurbineAPI.md#SearchScheduledQueries) | **Post** /v2/scheduled_query/search | Search scheduled OQL queries
[**SearchScheduledQueryTasks**](TurbineAPI.md#SearchScheduledQueryTasks) | **Post** /v2/scheduled_query_task/search | Search scheduled query executions
[**SetOqlGeneratedMetric**](TurbineAPI.md#SetOqlGeneratedMetric) | **Post** /v2/oql_generated_metric/set | Create or update an OQL-generated metric
[**SetScheduledQuery**](TurbineAPI.md#SetScheduledQuery) | **Post** /v2/scheduled_query/set | Create or update a scheduled OQL query



## DeleteOqlGeneratedMetric

> OQLGeneratedMetric DeleteOqlGeneratedMetric(ctx).SearchUnmappedTagsRequestDevicesInner(searchUnmappedTagsRequestDevicesInner).Execute()

Delete an OQL-generated metric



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
	searchUnmappedTagsRequestDevicesInner := *openapiclient.NewSearchUnmappedTagsRequestDevicesInner("Id_example") // SearchUnmappedTagsRequestDevicesInner | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TurbineAPI.DeleteOqlGeneratedMetric(context.Background()).SearchUnmappedTagsRequestDevicesInner(searchUnmappedTagsRequestDevicesInner).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TurbineAPI.DeleteOqlGeneratedMetric``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteOqlGeneratedMetric`: OQLGeneratedMetric
	fmt.Fprintf(os.Stdout, "Response from `TurbineAPI.DeleteOqlGeneratedMetric`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDeleteOqlGeneratedMetricRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchUnmappedTagsRequestDevicesInner** | [**SearchUnmappedTagsRequestDevicesInner**](SearchUnmappedTagsRequestDevicesInner.md) |  | 

### Return type

[**OQLGeneratedMetric**](OQLGeneratedMetric.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteScheduledQuery

> ScheduledQuery DeleteScheduledQuery(ctx).SearchUnmappedTagsRequestDevicesInner(searchUnmappedTagsRequestDevicesInner).Execute()

Delete a scheduled OQL query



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
	searchUnmappedTagsRequestDevicesInner := *openapiclient.NewSearchUnmappedTagsRequestDevicesInner("Id_example") // SearchUnmappedTagsRequestDevicesInner | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TurbineAPI.DeleteScheduledQuery(context.Background()).SearchUnmappedTagsRequestDevicesInner(searchUnmappedTagsRequestDevicesInner).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TurbineAPI.DeleteScheduledQuery``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteScheduledQuery`: ScheduledQuery
	fmt.Fprintf(os.Stdout, "Response from `TurbineAPI.DeleteScheduledQuery`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDeleteScheduledQueryRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchUnmappedTagsRequestDevicesInner** | [**SearchUnmappedTagsRequestDevicesInner**](SearchUnmappedTagsRequestDevicesInner.md) |  | 

### Return type

[**ScheduledQuery**](ScheduledQuery.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchOqlGeneratedMetrics

> []OQLGeneratedMetric SearchOqlGeneratedMetrics(ctx).SearchOqlGeneratedMetricsRequest(searchOqlGeneratedMetricsRequest).Execute()

Search OQL-generated metrics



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
	searchOqlGeneratedMetricsRequest := *openapiclient.NewSearchOqlGeneratedMetricsRequest() // SearchOqlGeneratedMetricsRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TurbineAPI.SearchOqlGeneratedMetrics(context.Background()).SearchOqlGeneratedMetricsRequest(searchOqlGeneratedMetricsRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TurbineAPI.SearchOqlGeneratedMetrics``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchOqlGeneratedMetrics`: []OQLGeneratedMetric
	fmt.Fprintf(os.Stdout, "Response from `TurbineAPI.SearchOqlGeneratedMetrics`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchOqlGeneratedMetricsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchOqlGeneratedMetricsRequest** | [**SearchOqlGeneratedMetricsRequest**](SearchOqlGeneratedMetricsRequest.md) |  | 

### Return type

[**[]OQLGeneratedMetric**](OQLGeneratedMetric.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchScheduledQueries

> []ScheduledQuery SearchScheduledQueries(ctx).SearchScheduledQueriesRequest(searchScheduledQueriesRequest).Execute()

Search scheduled OQL queries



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
	searchScheduledQueriesRequest := *openapiclient.NewSearchScheduledQueriesRequest() // SearchScheduledQueriesRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TurbineAPI.SearchScheduledQueries(context.Background()).SearchScheduledQueriesRequest(searchScheduledQueriesRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TurbineAPI.SearchScheduledQueries``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchScheduledQueries`: []ScheduledQuery
	fmt.Fprintf(os.Stdout, "Response from `TurbineAPI.SearchScheduledQueries`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchScheduledQueriesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchScheduledQueriesRequest** | [**SearchScheduledQueriesRequest**](SearchScheduledQueriesRequest.md) |  | 

### Return type

[**[]ScheduledQuery**](ScheduledQuery.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchScheduledQueryTasks

> []ScheduledQueryTask SearchScheduledQueryTasks(ctx).SearchScheduledQueryTasksRequest(searchScheduledQueryTasksRequest).Execute()

Search scheduled query executions



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/odenio/oden-client-go"
)

func main() {
	searchScheduledQueryTasksRequest := *openapiclient.NewSearchScheduledQueryTasksRequest(time.Now(), time.Now()) // SearchScheduledQueryTasksRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TurbineAPI.SearchScheduledQueryTasks(context.Background()).SearchScheduledQueryTasksRequest(searchScheduledQueryTasksRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TurbineAPI.SearchScheduledQueryTasks``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchScheduledQueryTasks`: []ScheduledQueryTask
	fmt.Fprintf(os.Stdout, "Response from `TurbineAPI.SearchScheduledQueryTasks`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchScheduledQueryTasksRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchScheduledQueryTasksRequest** | [**SearchScheduledQueryTasksRequest**](SearchScheduledQueryTasksRequest.md) |  | 

### Return type

[**[]ScheduledQueryTask**](ScheduledQueryTask.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetOqlGeneratedMetric

> OQLGeneratedMetric SetOqlGeneratedMetric(ctx).OQLGeneratedMetric(oQLGeneratedMetric).Execute()

Create or update an OQL-generated metric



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
	oQLGeneratedMetric := *openapiclient.NewOQLGeneratedMetric() // OQLGeneratedMetric | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TurbineAPI.SetOqlGeneratedMetric(context.Background()).OQLGeneratedMetric(oQLGeneratedMetric).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TurbineAPI.SetOqlGeneratedMetric``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetOqlGeneratedMetric`: OQLGeneratedMetric
	fmt.Fprintf(os.Stdout, "Response from `TurbineAPI.SetOqlGeneratedMetric`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetOqlGeneratedMetricRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **oQLGeneratedMetric** | [**OQLGeneratedMetric**](OQLGeneratedMetric.md) |  | 

### Return type

[**OQLGeneratedMetric**](OQLGeneratedMetric.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetScheduledQuery

> ScheduledQuery SetScheduledQuery(ctx).ScheduledQuery(scheduledQuery).Execute()

Create or update a scheduled OQL query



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
	scheduledQuery := *openapiclient.NewScheduledQuery() // ScheduledQuery | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TurbineAPI.SetScheduledQuery(context.Background()).ScheduledQuery(scheduledQuery).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TurbineAPI.SetScheduledQuery``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetScheduledQuery`: ScheduledQuery
	fmt.Fprintf(os.Stdout, "Response from `TurbineAPI.SetScheduledQuery`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetScheduledQueryRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **scheduledQuery** | [**ScheduledQuery**](ScheduledQuery.md) |  | 

### Return type

[**ScheduledQuery**](ScheduledQuery.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

