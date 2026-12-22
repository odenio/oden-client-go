# \ActionSchemasAPI

All URIs are relative to *https://api.oden.app*

Method | HTTP request | Description
------------- | ------------- | -------------
[**DeleteActionSchema**](ActionSchemasAPI.md#DeleteActionSchema) | **Post** /v2/action_schema/delete | Delete an action schema
[**RestoreActionSchemaRevision**](ActionSchemasAPI.md#RestoreActionSchemaRevision) | **Post** /v2/action_schema_revision/restore | Restore an action schema to an earlier revision
[**SearchActionSchemaRevisions**](ActionSchemasAPI.md#SearchActionSchemaRevisions) | **Post** /v2/action_schema_revision/search | List an action schema&#39;s revisions
[**SearchActionSchemas**](ActionSchemasAPI.md#SearchActionSchemas) | **Post** /v2/action_schema/search | Search action schemas
[**SetActionSchema**](ActionSchemasAPI.md#SetActionSchema) | **Post** /v2/action_schema/set | Create or update an action schema



## DeleteActionSchema

> ActionSchema DeleteActionSchema(ctx).SearchUnmappedTagsRequestDevicesInner(searchUnmappedTagsRequestDevicesInner).Execute()

Delete an action schema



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
	resp, r, err := apiClient.ActionSchemasAPI.DeleteActionSchema(context.Background()).SearchUnmappedTagsRequestDevicesInner(searchUnmappedTagsRequestDevicesInner).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ActionSchemasAPI.DeleteActionSchema``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteActionSchema`: ActionSchema
	fmt.Fprintf(os.Stdout, "Response from `ActionSchemasAPI.DeleteActionSchema`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDeleteActionSchemaRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchUnmappedTagsRequestDevicesInner** | [**SearchUnmappedTagsRequestDevicesInner**](SearchUnmappedTagsRequestDevicesInner.md) |  | 

### Return type

[**ActionSchema**](ActionSchema.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RestoreActionSchemaRevision

> ActionSchema RestoreActionSchemaRevision(ctx).RestoreActionSchemaRevisionRequest(restoreActionSchemaRevisionRequest).Execute()

Restore an action schema to an earlier revision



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
	restoreActionSchemaRevisionRequest := *openapiclient.NewRestoreActionSchemaRevisionRequest("Id_example", int64(123)) // RestoreActionSchemaRevisionRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ActionSchemasAPI.RestoreActionSchemaRevision(context.Background()).RestoreActionSchemaRevisionRequest(restoreActionSchemaRevisionRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ActionSchemasAPI.RestoreActionSchemaRevision``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RestoreActionSchemaRevision`: ActionSchema
	fmt.Fprintf(os.Stdout, "Response from `ActionSchemasAPI.RestoreActionSchemaRevision`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiRestoreActionSchemaRevisionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **restoreActionSchemaRevisionRequest** | [**RestoreActionSchemaRevisionRequest**](RestoreActionSchemaRevisionRequest.md) |  | 

### Return type

[**ActionSchema**](ActionSchema.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchActionSchemaRevisions

> []ActionSchemaRevision SearchActionSchemaRevisions(ctx).SearchOqlMacroRevisionsRequest(searchOqlMacroRevisionsRequest).Execute()

List an action schema's revisions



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
	resp, r, err := apiClient.ActionSchemasAPI.SearchActionSchemaRevisions(context.Background()).SearchOqlMacroRevisionsRequest(searchOqlMacroRevisionsRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ActionSchemasAPI.SearchActionSchemaRevisions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchActionSchemaRevisions`: []ActionSchemaRevision
	fmt.Fprintf(os.Stdout, "Response from `ActionSchemasAPI.SearchActionSchemaRevisions`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchActionSchemaRevisionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchOqlMacroRevisionsRequest** | [**SearchOqlMacroRevisionsRequest**](SearchOqlMacroRevisionsRequest.md) |  | 

### Return type

[**[]ActionSchemaRevision**](ActionSchemaRevision.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchActionSchemas

> []ActionSchema SearchActionSchemas(ctx).SetCalculatedMetricRequestMachine(setCalculatedMetricRequestMachine).Execute()

Search action schemas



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
	setCalculatedMetricRequestMachine := *openapiclient.NewSetCalculatedMetricRequestMachine() // SetCalculatedMetricRequestMachine | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ActionSchemasAPI.SearchActionSchemas(context.Background()).SetCalculatedMetricRequestMachine(setCalculatedMetricRequestMachine).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ActionSchemasAPI.SearchActionSchemas``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchActionSchemas`: []ActionSchema
	fmt.Fprintf(os.Stdout, "Response from `ActionSchemasAPI.SearchActionSchemas`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchActionSchemasRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **setCalculatedMetricRequestMachine** | [**SetCalculatedMetricRequestMachine**](SetCalculatedMetricRequestMachine.md) |  | 

### Return type

[**[]ActionSchema**](ActionSchema.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetActionSchema

> ActionSchema SetActionSchema(ctx).SetActionSchemaRequest(setActionSchemaRequest).Execute()

Create or update an action schema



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
	setActionSchemaRequest := *openapiclient.NewSetActionSchemaRequest() // SetActionSchemaRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ActionSchemasAPI.SetActionSchema(context.Background()).SetActionSchemaRequest(setActionSchemaRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ActionSchemasAPI.SetActionSchema``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetActionSchema`: ActionSchema
	fmt.Fprintf(os.Stdout, "Response from `ActionSchemasAPI.SetActionSchema`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetActionSchemaRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **setActionSchemaRequest** | [**SetActionSchemaRequest**](SetActionSchemaRequest.md) |  | 

### Return type

[**ActionSchema**](ActionSchema.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

