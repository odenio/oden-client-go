# \LineAttributesAPI

All URIs are relative to *https://api.oden.app*

Method | HTTP request | Description
------------- | ------------- | -------------
[**DeleteAttributeType**](LineAttributesAPI.md#DeleteAttributeType) | **Post** /v2/attribute_type/delete | Delete a line attribute type
[**DeleteLineAttributes**](LineAttributesAPI.md#DeleteLineAttributes) | **Post** /v2/line_attributes/delete | Remove attribute values from a line
[**SearchAttributeTypes**](LineAttributesAPI.md#SearchAttributeTypes) | **Post** /v2/attribute_type/search | Search line attribute types
[**SearchLineAttributes**](LineAttributesAPI.md#SearchLineAttributes) | **Post** /v2/line_attributes/search | Get the attribute values set on lines
[**SearchLinesByAttribute**](LineAttributesAPI.md#SearchLinesByAttribute) | **Post** /v2/line/search_by_attributes | Find lines by attribute value
[**SetAttributeType**](LineAttributesAPI.md#SetAttributeType) | **Post** /v2/attribute_type/set | Create or update a line attribute type
[**SetLineAttributes**](LineAttributesAPI.md#SetLineAttributes) | **Post** /v2/line_attributes/set | Set attribute values on a line



## DeleteAttributeType

> AttributeType DeleteAttributeType(ctx).AttributeType(attributeType).Execute()

Delete a line attribute type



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
	attributeType := *openapiclient.NewAttributeType() // AttributeType | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LineAttributesAPI.DeleteAttributeType(context.Background()).AttributeType(attributeType).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LineAttributesAPI.DeleteAttributeType``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteAttributeType`: AttributeType
	fmt.Fprintf(os.Stdout, "Response from `LineAttributesAPI.DeleteAttributeType`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDeleteAttributeTypeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **attributeType** | [**AttributeType**](AttributeType.md) |  | 

### Return type

[**AttributeType**](AttributeType.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteLineAttributes

> SearchLineAttributes200ResponseInner DeleteLineAttributes(ctx).DeleteLineAttributesRequest(deleteLineAttributesRequest).Execute()

Remove attribute values from a line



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
	deleteLineAttributesRequest := *openapiclient.NewDeleteLineAttributesRequest(*openapiclient.NewLine(), []openapiclient.LineAttribute{*openapiclient.NewLineAttribute(*openapiclient.NewAttributeType(), "Value_example")}) // DeleteLineAttributesRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LineAttributesAPI.DeleteLineAttributes(context.Background()).DeleteLineAttributesRequest(deleteLineAttributesRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LineAttributesAPI.DeleteLineAttributes``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteLineAttributes`: SearchLineAttributes200ResponseInner
	fmt.Fprintf(os.Stdout, "Response from `LineAttributesAPI.DeleteLineAttributes`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDeleteLineAttributesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **deleteLineAttributesRequest** | [**DeleteLineAttributesRequest**](DeleteLineAttributesRequest.md) |  | 

### Return type

[**SearchLineAttributes200ResponseInner**](SearchLineAttributes200ResponseInner.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchAttributeTypes

> []AttributeType SearchAttributeTypes(ctx).SetCalculatedMetricRequestMachine(setCalculatedMetricRequestMachine).Execute()

Search line attribute types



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
	resp, r, err := apiClient.LineAttributesAPI.SearchAttributeTypes(context.Background()).SetCalculatedMetricRequestMachine(setCalculatedMetricRequestMachine).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LineAttributesAPI.SearchAttributeTypes``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchAttributeTypes`: []AttributeType
	fmt.Fprintf(os.Stdout, "Response from `LineAttributesAPI.SearchAttributeTypes`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchAttributeTypesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **setCalculatedMetricRequestMachine** | [**SetCalculatedMetricRequestMachine**](SetCalculatedMetricRequestMachine.md) |  | 

### Return type

[**[]AttributeType**](AttributeType.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchLineAttributes

> []SearchLineAttributes200ResponseInner SearchLineAttributes(ctx).SearchLineAttributesRequest(searchLineAttributesRequest).Execute()

Get the attribute values set on lines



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
	searchLineAttributesRequest := *openapiclient.NewSearchLineAttributesRequest([]openapiclient.Line{*openapiclient.NewLine()}) // SearchLineAttributesRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LineAttributesAPI.SearchLineAttributes(context.Background()).SearchLineAttributesRequest(searchLineAttributesRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LineAttributesAPI.SearchLineAttributes``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchLineAttributes`: []SearchLineAttributes200ResponseInner
	fmt.Fprintf(os.Stdout, "Response from `LineAttributesAPI.SearchLineAttributes`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchLineAttributesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchLineAttributesRequest** | [**SearchLineAttributesRequest**](SearchLineAttributesRequest.md) |  | 

### Return type

[**[]SearchLineAttributes200ResponseInner**](SearchLineAttributes200ResponseInner.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchLinesByAttribute

> []Line SearchLinesByAttribute(ctx).SearchLinesByAttributeRequest(searchLinesByAttributeRequest).Execute()

Find lines by attribute value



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
	searchLinesByAttributeRequest := *openapiclient.NewSearchLinesByAttributeRequest([]openapiclient.SearchLinesByAttributeRequestConditionsInner{*openapiclient.NewSearchLinesByAttributeRequestConditionsInner(*openapiclient.NewAttributeType(), "Value_example")}) // SearchLinesByAttributeRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LineAttributesAPI.SearchLinesByAttribute(context.Background()).SearchLinesByAttributeRequest(searchLinesByAttributeRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LineAttributesAPI.SearchLinesByAttribute``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchLinesByAttribute`: []Line
	fmt.Fprintf(os.Stdout, "Response from `LineAttributesAPI.SearchLinesByAttribute`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchLinesByAttributeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchLinesByAttributeRequest** | [**SearchLinesByAttributeRequest**](SearchLinesByAttributeRequest.md) |  | 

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


## SetAttributeType

> AttributeType SetAttributeType(ctx).AttributeType(attributeType).Execute()

Create or update a line attribute type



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
	attributeType := *openapiclient.NewAttributeType() // AttributeType | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LineAttributesAPI.SetAttributeType(context.Background()).AttributeType(attributeType).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LineAttributesAPI.SetAttributeType``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetAttributeType`: AttributeType
	fmt.Fprintf(os.Stdout, "Response from `LineAttributesAPI.SetAttributeType`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetAttributeTypeRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **attributeType** | [**AttributeType**](AttributeType.md) |  | 

### Return type

[**AttributeType**](AttributeType.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetLineAttributes

> SearchLineAttributes200ResponseInner SetLineAttributes(ctx).SetLineAttributesRequest(setLineAttributesRequest).Execute()

Set attribute values on a line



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
	setLineAttributesRequest := *openapiclient.NewSetLineAttributesRequest(*openapiclient.NewLine(), []openapiclient.LineAttribute{*openapiclient.NewLineAttribute(*openapiclient.NewAttributeType(), "Value_example")}) // SetLineAttributesRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.LineAttributesAPI.SetLineAttributes(context.Background()).SetLineAttributesRequest(setLineAttributesRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `LineAttributesAPI.SetLineAttributes``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetLineAttributes`: SearchLineAttributes200ResponseInner
	fmt.Fprintf(os.Stdout, "Response from `LineAttributesAPI.SetLineAttributes`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetLineAttributesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **setLineAttributesRequest** | [**SetLineAttributesRequest**](SetLineAttributesRequest.md) |  | 

### Return type

[**SearchLineAttributes200ResponseInner**](SearchLineAttributes200ResponseInner.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

