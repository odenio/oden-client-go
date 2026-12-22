# \AlertsAPI

All URIs are relative to *https://api.oden.app*

Method | HTTP request | Description
------------- | ------------- | -------------
[**DisableAlert**](AlertsAPI.md#DisableAlert) | **Post** /v2/alert/disable | Disable a threshold alert
[**SearchAlerts**](AlertsAPI.md#SearchAlerts) | **Post** /v2/alert/search | Search threshold alerts
[**SetAlert**](AlertsAPI.md#SetAlert) | **Post** /v2/alert/set | Create or update a threshold alert



## DisableAlert

> Alert DisableAlert(ctx).SearchUnmappedTagsRequestDevicesInner(searchUnmappedTagsRequestDevicesInner).Execute()

Disable a threshold alert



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
	resp, r, err := apiClient.AlertsAPI.DisableAlert(context.Background()).SearchUnmappedTagsRequestDevicesInner(searchUnmappedTagsRequestDevicesInner).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AlertsAPI.DisableAlert``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DisableAlert`: Alert
	fmt.Fprintf(os.Stdout, "Response from `AlertsAPI.DisableAlert`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDisableAlertRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchUnmappedTagsRequestDevicesInner** | [**SearchUnmappedTagsRequestDevicesInner**](SearchUnmappedTagsRequestDevicesInner.md) |  | 

### Return type

[**Alert**](Alert.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchAlerts

> []Alert SearchAlerts(ctx).SearchAlertsRequest(searchAlertsRequest).Execute()

Search threshold alerts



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
	searchAlertsRequest := *openapiclient.NewSearchAlertsRequest() // SearchAlertsRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AlertsAPI.SearchAlerts(context.Background()).SearchAlertsRequest(searchAlertsRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AlertsAPI.SearchAlerts``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchAlerts`: []Alert
	fmt.Fprintf(os.Stdout, "Response from `AlertsAPI.SearchAlerts`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchAlertsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchAlertsRequest** | [**SearchAlertsRequest**](SearchAlertsRequest.md) |  | 

### Return type

[**[]Alert**](Alert.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetAlert

> Alert SetAlert(ctx).SetAlertRequest(setAlertRequest).Execute()

Create or update a threshold alert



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
	setAlertRequest := *openapiclient.NewSetAlertRequest() // SetAlertRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AlertsAPI.SetAlert(context.Background()).SetAlertRequest(setAlertRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AlertsAPI.SetAlert``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetAlert`: Alert
	fmt.Fprintf(os.Stdout, "Response from `AlertsAPI.SetAlert`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetAlertRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **setAlertRequest** | [**SetAlertRequest**](SetAlertRequest.md) |  | 

### Return type

[**Alert**](Alert.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

