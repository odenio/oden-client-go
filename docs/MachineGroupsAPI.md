# \MachineGroupsAPI

All URIs are relative to *https://api.oden.app*

Method | HTTP request | Description
------------- | ------------- | -------------
[**SearchDevices**](MachineGroupsAPI.md#SearchDevices) | **Post** /v2/device/search | Search devices
[**SearchFactories**](MachineGroupsAPI.md#SearchFactories) | **Post** /v2/factory/search | Search factories
[**SearchLines**](MachineGroupsAPI.md#SearchLines) | **Post** /v2/line/search | Search production lines
[**SearchMachines**](MachineGroupsAPI.md#SearchMachines) | **Post** /v2/machine/search | List the machines on a line
[**SetDevice**](MachineGroupsAPI.md#SetDevice) | **Post** /v2/device/set | Create or update a device
[**SetFactory**](MachineGroupsAPI.md#SetFactory) | **Post** /v2/factory/set | Create or update a factory
[**SetLine**](MachineGroupsAPI.md#SetLine) | **Post** /v2/line/set | Create or update a production line
[**SetMachine**](MachineGroupsAPI.md#SetMachine) | **Post** /v2/machine/set | Create or update a machine on a line



## SearchDevices

> []Device SearchDevices(ctx).SearchDevicesRequest(searchDevicesRequest).Execute()

Search devices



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
	searchDevicesRequest := *openapiclient.NewSearchDevicesRequest() // SearchDevicesRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MachineGroupsAPI.SearchDevices(context.Background()).SearchDevicesRequest(searchDevicesRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MachineGroupsAPI.SearchDevices``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchDevices`: []Device
	fmt.Fprintf(os.Stdout, "Response from `MachineGroupsAPI.SearchDevices`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchDevicesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchDevicesRequest** | [**SearchDevicesRequest**](SearchDevicesRequest.md) |  | 

### Return type

[**[]Device**](Device.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchFactories

> []Factory SearchFactories(ctx).Factory(factory).Execute()

Search factories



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
	factory := *openapiclient.NewFactory() // Factory | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MachineGroupsAPI.SearchFactories(context.Background()).Factory(factory).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MachineGroupsAPI.SearchFactories``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchFactories`: []Factory
	fmt.Fprintf(os.Stdout, "Response from `MachineGroupsAPI.SearchFactories`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchFactoriesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **factory** | [**Factory**](Factory.md) |  | 

### Return type

[**[]Factory**](Factory.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchLines

> []Line SearchLines(ctx).Line(line).Execute()

Search production lines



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
	line := *openapiclient.NewLine() // Line | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MachineGroupsAPI.SearchLines(context.Background()).Line(line).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MachineGroupsAPI.SearchLines``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchLines`: []Line
	fmt.Fprintf(os.Stdout, "Response from `MachineGroupsAPI.SearchLines`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchLinesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **line** | [**Line**](Line.md) |  | 

### Return type

[**[]Line**](Line.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchMachines

> []Machine SearchMachines(ctx).SearchMachinesRequest(searchMachinesRequest).Execute()

List the machines on a line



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
	searchMachinesRequest := *openapiclient.NewSearchMachinesRequest(*openapiclient.NewLine()) // SearchMachinesRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MachineGroupsAPI.SearchMachines(context.Background()).SearchMachinesRequest(searchMachinesRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MachineGroupsAPI.SearchMachines``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchMachines`: []Machine
	fmt.Fprintf(os.Stdout, "Response from `MachineGroupsAPI.SearchMachines`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchMachinesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchMachinesRequest** | [**SearchMachinesRequest**](SearchMachinesRequest.md) |  | 

### Return type

[**[]Machine**](Machine.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetDevice

> Device SetDevice(ctx).SetDeviceRequest(setDeviceRequest).Execute()

Create or update a device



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
	setDeviceRequest := *openapiclient.NewSetDeviceRequest() // SetDeviceRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MachineGroupsAPI.SetDevice(context.Background()).SetDeviceRequest(setDeviceRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MachineGroupsAPI.SetDevice``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetDevice`: Device
	fmt.Fprintf(os.Stdout, "Response from `MachineGroupsAPI.SetDevice`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetDeviceRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **setDeviceRequest** | [**SetDeviceRequest**](SetDeviceRequest.md) |  | 

### Return type

[**Device**](Device.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetFactory

> Factory SetFactory(ctx).SetFactoryRequest(setFactoryRequest).Execute()

Create or update a factory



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
	setFactoryRequest := *openapiclient.NewSetFactoryRequest() // SetFactoryRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MachineGroupsAPI.SetFactory(context.Background()).SetFactoryRequest(setFactoryRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MachineGroupsAPI.SetFactory``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetFactory`: Factory
	fmt.Fprintf(os.Stdout, "Response from `MachineGroupsAPI.SetFactory`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetFactoryRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **setFactoryRequest** | [**SetFactoryRequest**](SetFactoryRequest.md) |  | 

### Return type

[**Factory**](Factory.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetLine

> Line SetLine(ctx).SetLineRequest(setLineRequest).Execute()

Create or update a production line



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
	setLineRequest := *openapiclient.NewSetLineRequest() // SetLineRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MachineGroupsAPI.SetLine(context.Background()).SetLineRequest(setLineRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MachineGroupsAPI.SetLine``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetLine`: Line
	fmt.Fprintf(os.Stdout, "Response from `MachineGroupsAPI.SetLine`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetLineRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **setLineRequest** | [**SetLineRequest**](SetLineRequest.md) |  | 

### Return type

[**Line**](Line.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetMachine

> Machine SetMachine(ctx).SetMachineRequest(setMachineRequest).Execute()

Create or update a machine on a line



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
	setMachineRequest := *openapiclient.NewSetMachineRequest(*openapiclient.NewLine()) // SetMachineRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.MachineGroupsAPI.SetMachine(context.Background()).SetMachineRequest(setMachineRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MachineGroupsAPI.SetMachine``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetMachine`: Machine
	fmt.Fprintf(os.Stdout, "Response from `MachineGroupsAPI.SetMachine`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetMachineRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **setMachineRequest** | [**SetMachineRequest**](SetMachineRequest.md) |  | 

### Return type

[**Machine**](Machine.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

