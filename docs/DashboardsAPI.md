# \DashboardsAPI

All URIs are relative to *https://api.oden.app*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ArchiveDashboard**](DashboardsAPI.md#ArchiveDashboard) | **Post** /v2/dashboard/archive | Archive a dashboard
[**CloneDashboard**](DashboardsAPI.md#CloneDashboard) | **Post** /v2/dashboard/clone | Clone a dashboard into your organization
[**CreateDashboard**](DashboardsAPI.md#CreateDashboard) | **Post** /v2/dashboard/create | Create an empty dashboard
[**CreateDashboardModule**](DashboardsAPI.md#CreateDashboardModule) | **Post** /v2/dashboard_module/create | Add an OQL module to a dashboard
[**DeleteDashboardModule**](DashboardsAPI.md#DeleteDashboardModule) | **Post** /v2/dashboard_module/delete | Delete an OQL dashboard module
[**ExecuteDashboard**](DashboardsAPI.md#ExecuteDashboard) | **Post** /v2/dashboard/execute | Execute a dashboard
[**GetDashboard**](DashboardsAPI.md#GetDashboard) | **Post** /v2/dashboard/get | Get a dashboard and its modules
[**SearchDashboards**](DashboardsAPI.md#SearchDashboards) | **Post** /v2/dashboard/search | List the dashboards you can see
[**UpdateDashboard**](DashboardsAPI.md#UpdateDashboard) | **Post** /v2/dashboard/update | Update a dashboard&#39;s settings
[**UpdateDashboardModule**](DashboardsAPI.md#UpdateDashboardModule) | **Post** /v2/dashboard_module/update | Update an OQL dashboard module



## ArchiveDashboard

> Dashboard ArchiveDashboard(ctx).SearchUnmappedTagsRequestDevicesInner(searchUnmappedTagsRequestDevicesInner).Execute()

Archive a dashboard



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
	resp, r, err := apiClient.DashboardsAPI.ArchiveDashboard(context.Background()).SearchUnmappedTagsRequestDevicesInner(searchUnmappedTagsRequestDevicesInner).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DashboardsAPI.ArchiveDashboard``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ArchiveDashboard`: Dashboard
	fmt.Fprintf(os.Stdout, "Response from `DashboardsAPI.ArchiveDashboard`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiArchiveDashboardRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchUnmappedTagsRequestDevicesInner** | [**SearchUnmappedTagsRequestDevicesInner**](SearchUnmappedTagsRequestDevicesInner.md) |  | 

### Return type

[**Dashboard**](Dashboard.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CloneDashboard

> Dashboard CloneDashboard(ctx).CloneDashboardRequest(cloneDashboardRequest).Execute()

Clone a dashboard into your organization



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
	cloneDashboardRequest := *openapiclient.NewCloneDashboardRequest("SourceDashboardId_example", "Name_example") // CloneDashboardRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DashboardsAPI.CloneDashboard(context.Background()).CloneDashboardRequest(cloneDashboardRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DashboardsAPI.CloneDashboard``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CloneDashboard`: Dashboard
	fmt.Fprintf(os.Stdout, "Response from `DashboardsAPI.CloneDashboard`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCloneDashboardRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **cloneDashboardRequest** | [**CloneDashboardRequest**](CloneDashboardRequest.md) |  | 

### Return type

[**Dashboard**](Dashboard.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateDashboard

> Dashboard CreateDashboard(ctx).CreateDashboardRequest(createDashboardRequest).Execute()

Create an empty dashboard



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
	createDashboardRequest := *openapiclient.NewCreateDashboardRequest("Name_example") // CreateDashboardRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DashboardsAPI.CreateDashboard(context.Background()).CreateDashboardRequest(createDashboardRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DashboardsAPI.CreateDashboard``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateDashboard`: Dashboard
	fmt.Fprintf(os.Stdout, "Response from `DashboardsAPI.CreateDashboard`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateDashboardRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **createDashboardRequest** | [**CreateDashboardRequest**](CreateDashboardRequest.md) |  | 

### Return type

[**Dashboard**](Dashboard.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateDashboardModule

> DashboardModule CreateDashboardModule(ctx).CreateDashboardModuleRequest(createDashboardModuleRequest).Execute()

Add an OQL module to a dashboard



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
	createDashboardModuleRequest := *openapiclient.NewCreateDashboardModuleRequest("DashboardId_example", "Name_example", "Statement_example", "Visualization_example") // CreateDashboardModuleRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DashboardsAPI.CreateDashboardModule(context.Background()).CreateDashboardModuleRequest(createDashboardModuleRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DashboardsAPI.CreateDashboardModule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateDashboardModule`: DashboardModule
	fmt.Fprintf(os.Stdout, "Response from `DashboardsAPI.CreateDashboardModule`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateDashboardModuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **createDashboardModuleRequest** | [**CreateDashboardModuleRequest**](CreateDashboardModuleRequest.md) |  | 

### Return type

[**DashboardModule**](DashboardModule.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteDashboardModule

> DashboardModule DeleteDashboardModule(ctx).SearchUnmappedTagsRequestDevicesInner(searchUnmappedTagsRequestDevicesInner).Execute()

Delete an OQL dashboard module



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
	resp, r, err := apiClient.DashboardsAPI.DeleteDashboardModule(context.Background()).SearchUnmappedTagsRequestDevicesInner(searchUnmappedTagsRequestDevicesInner).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DashboardsAPI.DeleteDashboardModule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteDashboardModule`: DashboardModule
	fmt.Fprintf(os.Stdout, "Response from `DashboardsAPI.DeleteDashboardModule`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDeleteDashboardModuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchUnmappedTagsRequestDevicesInner** | [**SearchUnmappedTagsRequestDevicesInner**](SearchUnmappedTagsRequestDevicesInner.md) |  | 

### Return type

[**DashboardModule**](DashboardModule.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ExecuteDashboard

> []DashboardExecuteResult ExecuteDashboard(ctx).DashboardExecuteRequest(dashboardExecuteRequest).Execute()

Execute a dashboard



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
	dashboardExecuteRequest := *openapiclient.NewDashboardExecuteRequest(*openapiclient.NewSearchUnmappedTagsRequestDevicesInner("Id_example")) // DashboardExecuteRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DashboardsAPI.ExecuteDashboard(context.Background()).DashboardExecuteRequest(dashboardExecuteRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DashboardsAPI.ExecuteDashboard``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExecuteDashboard`: []DashboardExecuteResult
	fmt.Fprintf(os.Stdout, "Response from `DashboardsAPI.ExecuteDashboard`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiExecuteDashboardRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **dashboardExecuteRequest** | [**DashboardExecuteRequest**](DashboardExecuteRequest.md) |  | 

### Return type

[**[]DashboardExecuteResult**](DashboardExecuteResult.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetDashboard

> Dashboard GetDashboard(ctx).GetDashboardRequest(getDashboardRequest).Execute()

Get a dashboard and its modules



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
	getDashboardRequest := *openapiclient.NewGetDashboardRequest(*openapiclient.NewSearchUnmappedTagsRequestDevicesInner("Id_example")) // GetDashboardRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DashboardsAPI.GetDashboard(context.Background()).GetDashboardRequest(getDashboardRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DashboardsAPI.GetDashboard``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetDashboard`: Dashboard
	fmt.Fprintf(os.Stdout, "Response from `DashboardsAPI.GetDashboard`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetDashboardRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **getDashboardRequest** | [**GetDashboardRequest**](GetDashboardRequest.md) |  | 

### Return type

[**Dashboard**](Dashboard.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchDashboards

> []Dashboard SearchDashboards(ctx).SearchDashboardsRequest(searchDashboardsRequest).Execute()

List the dashboards you can see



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
	searchDashboardsRequest := *openapiclient.NewSearchDashboardsRequest() // SearchDashboardsRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DashboardsAPI.SearchDashboards(context.Background()).SearchDashboardsRequest(searchDashboardsRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DashboardsAPI.SearchDashboards``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchDashboards`: []Dashboard
	fmt.Fprintf(os.Stdout, "Response from `DashboardsAPI.SearchDashboards`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchDashboardsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchDashboardsRequest** | [**SearchDashboardsRequest**](SearchDashboardsRequest.md) |  | 

### Return type

[**[]Dashboard**](Dashboard.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateDashboard

> Dashboard UpdateDashboard(ctx).UpdateDashboardRequest(updateDashboardRequest).Execute()

Update a dashboard's settings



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
	updateDashboardRequest := *openapiclient.NewUpdateDashboardRequest("Id_example") // UpdateDashboardRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DashboardsAPI.UpdateDashboard(context.Background()).UpdateDashboardRequest(updateDashboardRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DashboardsAPI.UpdateDashboard``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateDashboard`: Dashboard
	fmt.Fprintf(os.Stdout, "Response from `DashboardsAPI.UpdateDashboard`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUpdateDashboardRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **updateDashboardRequest** | [**UpdateDashboardRequest**](UpdateDashboardRequest.md) |  | 

### Return type

[**Dashboard**](Dashboard.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateDashboardModule

> DashboardModule UpdateDashboardModule(ctx).UpdateDashboardModuleRequest(updateDashboardModuleRequest).Execute()

Update an OQL dashboard module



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
	updateDashboardModuleRequest := *openapiclient.NewUpdateDashboardModuleRequest("Id_example") // UpdateDashboardModuleRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.DashboardsAPI.UpdateDashboardModule(context.Background()).UpdateDashboardModuleRequest(updateDashboardModuleRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DashboardsAPI.UpdateDashboardModule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateDashboardModule`: DashboardModule
	fmt.Fprintf(os.Stdout, "Response from `DashboardsAPI.UpdateDashboardModule`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUpdateDashboardModuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **updateDashboardModuleRequest** | [**UpdateDashboardModuleRequest**](UpdateDashboardModuleRequest.md) |  | 

### Return type

[**DashboardModule**](DashboardModule.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

