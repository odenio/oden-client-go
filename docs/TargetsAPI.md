# \TargetsAPI

All URIs are relative to *https://api.oden.app*

Method | HTTP request | Description
------------- | ------------- | -------------
[**BulkSetTargets**](TargetsAPI.md#BulkSetTargets) | **Post** /v2/targets/set | Create or update many metric targets at once
[**DeleteTarget**](TargetsAPI.md#DeleteTarget) | **Post** /v2/target/delete | Delete a metric target
[**SearchTargets**](TargetsAPI.md#SearchTargets) | **Post** /v2/target/search | Search metric targets
[**SetPerformanceTarget**](TargetsAPI.md#SetPerformanceTarget) | **Post** /v2/performance_target/set | Create or update a line&#39;s performance (rate) target for a product
[**SetTarget**](TargetsAPI.md#SetTarget) | **Post** /v2/target/set | Create or update a metric target



## BulkSetTargets

> []Target BulkSetTargets(ctx).BulkSetTargetsRequest(bulkSetTargetsRequest).Execute()

Create or update many metric targets at once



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
	bulkSetTargetsRequest := *openapiclient.NewBulkSetTargetsRequest([]openapiclient.Target{*openapiclient.NewTarget()}) // BulkSetTargetsRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TargetsAPI.BulkSetTargets(context.Background()).BulkSetTargetsRequest(bulkSetTargetsRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TargetsAPI.BulkSetTargets``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BulkSetTargets`: []Target
	fmt.Fprintf(os.Stdout, "Response from `TargetsAPI.BulkSetTargets`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiBulkSetTargetsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **bulkSetTargetsRequest** | [**BulkSetTargetsRequest**](BulkSetTargetsRequest.md) |  | 

### Return type

[**[]Target**](Target.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteTarget

> Target DeleteTarget(ctx).Target(target).Execute()

Delete a metric target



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
	target := *openapiclient.NewTarget() // Target | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TargetsAPI.DeleteTarget(context.Background()).Target(target).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TargetsAPI.DeleteTarget``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteTarget`: Target
	fmt.Fprintf(os.Stdout, "Response from `TargetsAPI.DeleteTarget`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDeleteTargetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **target** | [**Target**](Target.md) |  | 

### Return type

[**Target**](Target.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchTargets

> []Target SearchTargets(ctx).Target(target).Execute()

Search metric targets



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
	target := *openapiclient.NewTarget() // Target | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TargetsAPI.SearchTargets(context.Background()).Target(target).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TargetsAPI.SearchTargets``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchTargets`: []Target
	fmt.Fprintf(os.Stdout, "Response from `TargetsAPI.SearchTargets`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchTargetsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **target** | [**Target**](Target.md) |  | 

### Return type

[**[]Target**](Target.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetPerformanceTarget

> Target SetPerformanceTarget(ctx).SetPerformanceTargetRequest(setPerformanceTargetRequest).Execute()

Create or update a line's performance (rate) target for a product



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
	setPerformanceTargetRequest := *openapiclient.NewSetPerformanceTargetRequest(*openapiclient.NewLine(), *openapiclient.NewProduct()) // SetPerformanceTargetRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TargetsAPI.SetPerformanceTarget(context.Background()).SetPerformanceTargetRequest(setPerformanceTargetRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TargetsAPI.SetPerformanceTarget``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetPerformanceTarget`: Target
	fmt.Fprintf(os.Stdout, "Response from `TargetsAPI.SetPerformanceTarget`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetPerformanceTargetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **setPerformanceTargetRequest** | [**SetPerformanceTargetRequest**](SetPerformanceTargetRequest.md) |  | 

### Return type

[**Target**](Target.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetTarget

> Target SetTarget(ctx).Target(target).Execute()

Create or update a metric target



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
	target := *openapiclient.NewTarget() // Target | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TargetsAPI.SetTarget(context.Background()).Target(target).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TargetsAPI.SetTarget``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetTarget`: Target
	fmt.Fprintf(os.Stdout, "Response from `TargetsAPI.SetTarget`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetTargetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **target** | [**Target**](Target.md) |  | 

### Return type

[**Target**](Target.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

