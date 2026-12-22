# \ShiftsAPI

All URIs are relative to *https://api.oden.app*

Method | HTTP request | Description
------------- | ------------- | -------------
[**DeleteShiftGroup**](ShiftsAPI.md#DeleteShiftGroup) | **Post** /v2/shift_group/delete | Delete a shift group and its shifts
[**SearchShiftGroups**](ShiftsAPI.md#SearchShiftGroups) | **Post** /v2/shift_group/search | Search shift groups by id, line, or factory
[**SetShiftGroup**](ShiftsAPI.md#SetShiftGroup) | **Post** /v2/shift_group/set | Create or update a shift group, its lines, and its shifts



## DeleteShiftGroup

> DeleteShiftGroup200Response DeleteShiftGroup(ctx).DeleteShiftGroupRequest(deleteShiftGroupRequest).Execute()

Delete a shift group and its shifts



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
	deleteShiftGroupRequest := *openapiclient.NewDeleteShiftGroupRequest(int32(123)) // DeleteShiftGroupRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ShiftsAPI.DeleteShiftGroup(context.Background()).DeleteShiftGroupRequest(deleteShiftGroupRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ShiftsAPI.DeleteShiftGroup``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteShiftGroup`: DeleteShiftGroup200Response
	fmt.Fprintf(os.Stdout, "Response from `ShiftsAPI.DeleteShiftGroup`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDeleteShiftGroupRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **deleteShiftGroupRequest** | [**DeleteShiftGroupRequest**](DeleteShiftGroupRequest.md) |  | 

### Return type

[**DeleteShiftGroup200Response**](DeleteShiftGroup200Response.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchShiftGroups

> []ShiftGroup SearchShiftGroups(ctx).SearchShiftGroupsRequest(searchShiftGroupsRequest).Execute()

Search shift groups by id, line, or factory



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
	searchShiftGroupsRequest := *openapiclient.NewSearchShiftGroupsRequest() // SearchShiftGroupsRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ShiftsAPI.SearchShiftGroups(context.Background()).SearchShiftGroupsRequest(searchShiftGroupsRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ShiftsAPI.SearchShiftGroups``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchShiftGroups`: []ShiftGroup
	fmt.Fprintf(os.Stdout, "Response from `ShiftsAPI.SearchShiftGroups`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchShiftGroupsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchShiftGroupsRequest** | [**SearchShiftGroupsRequest**](SearchShiftGroupsRequest.md) |  | 

### Return type

[**[]ShiftGroup**](ShiftGroup.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetShiftGroup

> ShiftGroup SetShiftGroup(ctx).ShiftGroup(shiftGroup).Execute()

Create or update a shift group, its lines, and its shifts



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
	shiftGroup := *openapiclient.NewShiftGroup() // ShiftGroup | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ShiftsAPI.SetShiftGroup(context.Background()).ShiftGroup(shiftGroup).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ShiftsAPI.SetShiftGroup``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetShiftGroup`: ShiftGroup
	fmt.Fprintf(os.Stdout, "Response from `ShiftsAPI.SetShiftGroup`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetShiftGroupRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **shiftGroup** | [**ShiftGroup**](ShiftGroup.md) |  | 

### Return type

[**ShiftGroup**](ShiftGroup.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

