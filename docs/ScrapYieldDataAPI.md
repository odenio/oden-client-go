# \ScrapYieldDataAPI

All URIs are relative to *https://api.oden.app*

Method | HTTP request | Description
------------- | ------------- | -------------
[**DeleteScrapYield**](ScrapYieldDataAPI.md#DeleteScrapYield) | **Post** /v2/scrap_yield/delete | Delete a scrap/yield record
[**DeleteScrapYieldSchema**](ScrapYieldDataAPI.md#DeleteScrapYieldSchema) | **Post** /v2/scrap_yield_schema/delete | Delete a factory&#39;s scrap/yield schema
[**SearchScrapCodes**](ScrapYieldDataAPI.md#SearchScrapCodes) | **Post** /v2/scrap_code/search | Search a factory&#39;s scrap codes
[**SearchScrapYield**](ScrapYieldDataAPI.md#SearchScrapYield) | **Post** /v2/scrap_yield/search | Search scrap/yield records
[**SearchScrapYieldSchemas**](ScrapYieldDataAPI.md#SearchScrapYieldSchemas) | **Post** /v2/scrap_yield_schema/search | Get a factory&#39;s scrap/yield schema
[**SetScrapCodes**](ScrapYieldDataAPI.md#SetScrapCodes) | **Post** /v2/scrap_codes/set | Create scrap codes for a factory
[**SetScrapYield**](ScrapYieldDataAPI.md#SetScrapYield) | **Post** /v2/scrap_yield/set | Create or update a scrap/yield record
[**SetScrapYieldSchema**](ScrapYieldDataAPI.md#SetScrapYieldSchema) | **Post** /v2/scrap_yield_schema/set | Create or update a factory&#39;s scrap/yield schema



## DeleteScrapYield

> DeleteScrapYield(ctx).SearchScrapYieldRequest(searchScrapYieldRequest).Execute()

Delete a scrap/yield record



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
	searchScrapYieldRequest := *openapiclient.NewSearchScrapYieldRequest(*openapiclient.NewInterval(*openapiclient.NewIntervalType(), *openapiclient.NewLine())) // SearchScrapYieldRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.ScrapYieldDataAPI.DeleteScrapYield(context.Background()).SearchScrapYieldRequest(searchScrapYieldRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScrapYieldDataAPI.DeleteScrapYield``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDeleteScrapYieldRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchScrapYieldRequest** | [**SearchScrapYieldRequest**](SearchScrapYieldRequest.md) |  | 

### Return type

 (empty response body)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteScrapYieldSchema

> ScrapYieldSchema DeleteScrapYieldSchema(ctx).ScrapYieldSchema(scrapYieldSchema).Execute()

Delete a factory's scrap/yield schema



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
	scrapYieldSchema := *openapiclient.NewScrapYieldSchema() // ScrapYieldSchema | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ScrapYieldDataAPI.DeleteScrapYieldSchema(context.Background()).ScrapYieldSchema(scrapYieldSchema).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScrapYieldDataAPI.DeleteScrapYieldSchema``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteScrapYieldSchema`: ScrapYieldSchema
	fmt.Fprintf(os.Stdout, "Response from `ScrapYieldDataAPI.DeleteScrapYieldSchema`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDeleteScrapYieldSchemaRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **scrapYieldSchema** | [**ScrapYieldSchema**](ScrapYieldSchema.md) |  | 

### Return type

[**ScrapYieldSchema**](ScrapYieldSchema.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchScrapCodes

> []ScrapCode SearchScrapCodes(ctx).SearchScrapCodesRequest(searchScrapCodesRequest).Execute()

Search a factory's scrap codes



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
	searchScrapCodesRequest := *openapiclient.NewSearchScrapCodesRequest(*openapiclient.NewFactory()) // SearchScrapCodesRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ScrapYieldDataAPI.SearchScrapCodes(context.Background()).SearchScrapCodesRequest(searchScrapCodesRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScrapYieldDataAPI.SearchScrapCodes``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchScrapCodes`: []ScrapCode
	fmt.Fprintf(os.Stdout, "Response from `ScrapYieldDataAPI.SearchScrapCodes`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchScrapCodesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchScrapCodesRequest** | [**SearchScrapCodesRequest**](SearchScrapCodesRequest.md) |  | 

### Return type

[**[]ScrapCode**](ScrapCode.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchScrapYield

> SearchScrapYield(ctx).SearchScrapYieldRequest(searchScrapYieldRequest).Execute()

Search scrap/yield records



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
	searchScrapYieldRequest := *openapiclient.NewSearchScrapYieldRequest(*openapiclient.NewInterval(*openapiclient.NewIntervalType(), *openapiclient.NewLine())) // SearchScrapYieldRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.ScrapYieldDataAPI.SearchScrapYield(context.Background()).SearchScrapYieldRequest(searchScrapYieldRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScrapYieldDataAPI.SearchScrapYield``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchScrapYieldRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchScrapYieldRequest** | [**SearchScrapYieldRequest**](SearchScrapYieldRequest.md) |  | 

### Return type

 (empty response body)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchScrapYieldSchemas

> []ScrapYieldSchema SearchScrapYieldSchemas(ctx).ScrapYieldSchema(scrapYieldSchema).Execute()

Get a factory's scrap/yield schema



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
	scrapYieldSchema := *openapiclient.NewScrapYieldSchema() // ScrapYieldSchema | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ScrapYieldDataAPI.SearchScrapYieldSchemas(context.Background()).ScrapYieldSchema(scrapYieldSchema).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScrapYieldDataAPI.SearchScrapYieldSchemas``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchScrapYieldSchemas`: []ScrapYieldSchema
	fmt.Fprintf(os.Stdout, "Response from `ScrapYieldDataAPI.SearchScrapYieldSchemas`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchScrapYieldSchemasRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **scrapYieldSchema** | [**ScrapYieldSchema**](ScrapYieldSchema.md) |  | 

### Return type

[**[]ScrapYieldSchema**](ScrapYieldSchema.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetScrapCodes

> []ScrapCode SetScrapCodes(ctx).SetScrapCodesRequest(setScrapCodesRequest).Execute()

Create scrap codes for a factory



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
	setScrapCodesRequest := *openapiclient.NewSetScrapCodesRequest(*openapiclient.NewFactory(), []openapiclient.SetScrapCodesRequestScrapCodesInner{*openapiclient.NewSetScrapCodesRequestScrapCodesInner("Code_example")}) // SetScrapCodesRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ScrapYieldDataAPI.SetScrapCodes(context.Background()).SetScrapCodesRequest(setScrapCodesRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScrapYieldDataAPI.SetScrapCodes``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetScrapCodes`: []ScrapCode
	fmt.Fprintf(os.Stdout, "Response from `ScrapYieldDataAPI.SetScrapCodes`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetScrapCodesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **setScrapCodesRequest** | [**SetScrapCodesRequest**](SetScrapCodesRequest.md) |  | 

### Return type

[**[]ScrapCode**](ScrapCode.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetScrapYield

> SetScrapYield(ctx).SetScrapYieldRequest(setScrapYieldRequest).Pattern(pattern).Execute()

Create or update a scrap/yield record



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
	setScrapYieldRequest := *openapiclient.NewSetScrapYieldRequest(*openapiclient.NewScrapYieldData(), *openapiclient.NewInterval(*openapiclient.NewIntervalType(), *openapiclient.NewLine())) // SetScrapYieldRequest | 
	pattern := "pattern_example" // string | Optional pattern type to use for matching: - `exact` for exact match - `contains` for the string to be contained in the query - `regex` to match based on a regular expression  (optional) (default to "exact")

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.ScrapYieldDataAPI.SetScrapYield(context.Background()).SetScrapYieldRequest(setScrapYieldRequest).Pattern(pattern).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScrapYieldDataAPI.SetScrapYield``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetScrapYieldRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **setScrapYieldRequest** | [**SetScrapYieldRequest**](SetScrapYieldRequest.md) |  | 
 **pattern** | **string** | Optional pattern type to use for matching: - &#x60;exact&#x60; for exact match - &#x60;contains&#x60; for the string to be contained in the query - &#x60;regex&#x60; to match based on a regular expression  | [default to &quot;exact&quot;]

### Return type

 (empty response body)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetScrapYieldSchema

> ScrapYieldSchema SetScrapYieldSchema(ctx).ScrapYieldSchema(scrapYieldSchema).Execute()

Create or update a factory's scrap/yield schema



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
	scrapYieldSchema := *openapiclient.NewScrapYieldSchema() // ScrapYieldSchema | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ScrapYieldDataAPI.SetScrapYieldSchema(context.Background()).ScrapYieldSchema(scrapYieldSchema).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ScrapYieldDataAPI.SetScrapYieldSchema``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetScrapYieldSchema`: ScrapYieldSchema
	fmt.Fprintf(os.Stdout, "Response from `ScrapYieldDataAPI.SetScrapYieldSchema`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetScrapYieldSchemaRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **scrapYieldSchema** | [**ScrapYieldSchema**](ScrapYieldSchema.md) |  | 

### Return type

[**ScrapYieldSchema**](ScrapYieldSchema.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

