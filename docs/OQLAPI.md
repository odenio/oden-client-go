# \OQLAPI

All URIs are relative to *https://api.oden.app*

Method | HTTP request | Description
------------- | ------------- | -------------
[**DeleteOqlMacro**](OQLAPI.md#DeleteOqlMacro) | **Post** /v2/oql_macro/delete | Delete an OQL macro
[**RestoreOqlMacroRevision**](OQLAPI.md#RestoreOqlMacroRevision) | **Post** /v2/oql_macro_revision/restore | Restore an OQL macro to an earlier revision
[**RunOqlQuery**](OQLAPI.md#RunOqlQuery) | **Post** /v2/oql/query | Run an OQL query
[**SearchOqlMacroRevisions**](OQLAPI.md#SearchOqlMacroRevisions) | **Post** /v2/oql_macro_revision/search | List an OQL macro&#39;s revisions
[**SearchOqlMacros**](OQLAPI.md#SearchOqlMacros) | **Post** /v2/oql_macro/search | Search OQL macros
[**SetOqlMacro**](OQLAPI.md#SetOqlMacro) | **Post** /v2/oql_macro/set | Create or update an OQL macro



## DeleteOqlMacro

> OQLMacro DeleteOqlMacro(ctx).SearchUnmappedTagsRequestDevicesInner(searchUnmappedTagsRequestDevicesInner).Execute()

Delete an OQL macro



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
	resp, r, err := apiClient.OQLAPI.DeleteOqlMacro(context.Background()).SearchUnmappedTagsRequestDevicesInner(searchUnmappedTagsRequestDevicesInner).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OQLAPI.DeleteOqlMacro``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteOqlMacro`: OQLMacro
	fmt.Fprintf(os.Stdout, "Response from `OQLAPI.DeleteOqlMacro`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDeleteOqlMacroRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchUnmappedTagsRequestDevicesInner** | [**SearchUnmappedTagsRequestDevicesInner**](SearchUnmappedTagsRequestDevicesInner.md) |  | 

### Return type

[**OQLMacro**](OQLMacro.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RestoreOqlMacroRevision

> OQLMacro RestoreOqlMacroRevision(ctx).RestoreOqlMacroRevisionRequest(restoreOqlMacroRevisionRequest).Execute()

Restore an OQL macro to an earlier revision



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
	restoreOqlMacroRevisionRequest := *openapiclient.NewRestoreOqlMacroRevisionRequest("Id_example", int64(123)) // RestoreOqlMacroRevisionRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OQLAPI.RestoreOqlMacroRevision(context.Background()).RestoreOqlMacroRevisionRequest(restoreOqlMacroRevisionRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OQLAPI.RestoreOqlMacroRevision``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RestoreOqlMacroRevision`: OQLMacro
	fmt.Fprintf(os.Stdout, "Response from `OQLAPI.RestoreOqlMacroRevision`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiRestoreOqlMacroRevisionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **restoreOqlMacroRevisionRequest** | [**RestoreOqlMacroRevisionRequest**](RestoreOqlMacroRevisionRequest.md) |  | 

### Return type

[**OQLMacro**](OQLMacro.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RunOqlQuery

> RunOqlQuery(ctx).OQLQuery(oQLQuery).Format(format).Execute()

Run an OQL query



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
	oQLQuery := *openapiclient.NewOQLQuery("Query_example") // OQLQuery | 
	format := "format_example" // string | Format of the response. Can be `json`, `jsonextended` or `csv`. If unspecified, defaults to `jsonextended`.  (optional) (default to "json")

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.OQLAPI.RunOqlQuery(context.Background()).OQLQuery(oQLQuery).Format(format).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OQLAPI.RunOqlQuery``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiRunOqlQueryRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **oQLQuery** | [**OQLQuery**](OQLQuery.md) |  | 
 **format** | **string** | Format of the response. Can be &#x60;json&#x60;, &#x60;jsonextended&#x60; or &#x60;csv&#x60;. If unspecified, defaults to &#x60;jsonextended&#x60;.  | [default to &quot;json&quot;]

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


## SearchOqlMacroRevisions

> []OQLMacroRevision SearchOqlMacroRevisions(ctx).SearchOqlMacroRevisionsRequest(searchOqlMacroRevisionsRequest).Execute()

List an OQL macro's revisions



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
	searchOqlMacroRevisionsRequest := *openapiclient.NewSearchOqlMacroRevisionsRequest("Id_example") // SearchOqlMacroRevisionsRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OQLAPI.SearchOqlMacroRevisions(context.Background()).SearchOqlMacroRevisionsRequest(searchOqlMacroRevisionsRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OQLAPI.SearchOqlMacroRevisions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchOqlMacroRevisions`: []OQLMacroRevision
	fmt.Fprintf(os.Stdout, "Response from `OQLAPI.SearchOqlMacroRevisions`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchOqlMacroRevisionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchOqlMacroRevisionsRequest** | [**SearchOqlMacroRevisionsRequest**](SearchOqlMacroRevisionsRequest.md) |  | 

### Return type

[**[]OQLMacroRevision**](OQLMacroRevision.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchOqlMacros

> []OQLMacro SearchOqlMacros(ctx).SearchOqlMacrosRequest(searchOqlMacrosRequest).Execute()

Search OQL macros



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
	searchOqlMacrosRequest := *openapiclient.NewSearchOqlMacrosRequest() // SearchOqlMacrosRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OQLAPI.SearchOqlMacros(context.Background()).SearchOqlMacrosRequest(searchOqlMacrosRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OQLAPI.SearchOqlMacros``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchOqlMacros`: []OQLMacro
	fmt.Fprintf(os.Stdout, "Response from `OQLAPI.SearchOqlMacros`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchOqlMacrosRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchOqlMacrosRequest** | [**SearchOqlMacrosRequest**](SearchOqlMacrosRequest.md) |  | 

### Return type

[**[]OQLMacro**](OQLMacro.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetOqlMacro

> OQLMacro SetOqlMacro(ctx).SetOqlMacroRequest(setOqlMacroRequest).Execute()

Create or update an OQL macro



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
	setOqlMacroRequest := *openapiclient.NewSetOqlMacroRequest() // SetOqlMacroRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OQLAPI.SetOqlMacro(context.Background()).SetOqlMacroRequest(setOqlMacroRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OQLAPI.SetOqlMacro``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetOqlMacro`: OQLMacro
	fmt.Fprintf(os.Stdout, "Response from `OQLAPI.SetOqlMacro`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetOqlMacroRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **setOqlMacroRequest** | [**SetOqlMacroRequest**](SetOqlMacroRequest.md) |  | 

### Return type

[**OQLMacro**](OQLMacro.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

