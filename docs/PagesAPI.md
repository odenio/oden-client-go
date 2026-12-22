# \PagesAPI

All URIs are relative to *https://api.oden.app*

Method | HTTP request | Description
------------- | ------------- | -------------
[**DeletePage**](PagesAPI.md#DeletePage) | **Post** /v2/page/delete | Delete a page
[**DeletePageComponentTemplate**](PagesAPI.md#DeletePageComponentTemplate) | **Post** /v2/page_component_template/delete | Delete a page component template
[**GetPage**](PagesAPI.md#GetPage) | **Post** /v2/page/get | Get a page&#39;s full configuration
[**PublishPage**](PagesAPI.md#PublishPage) | **Post** /v2/page/publish | Publish a page revision
[**RestorePageRevision**](PagesAPI.md#RestorePageRevision) | **Post** /v2/page_revision/restore | Restore an earlier page revision
[**SearchPageComponentTemplates**](PagesAPI.md#SearchPageComponentTemplates) | **Post** /v2/page_component_template/search | Search page component templates
[**SearchPageRevisions**](PagesAPI.md#SearchPageRevisions) | **Post** /v2/page_revision/search | List a page&#39;s revisions
[**SearchPageTemplates**](PagesAPI.md#SearchPageTemplates) | **Post** /v2/page_template/search | Search page templates
[**SearchPages**](PagesAPI.md#SearchPages) | **Post** /v2/page/search | Search Page Builder pages
[**SetPage**](PagesAPI.md#SetPage) | **Post** /v2/page/set | Create a page, or save a new revision of one
[**SetPageComponentTemplate**](PagesAPI.md#SetPageComponentTemplate) | **Post** /v2/page_component_template/set | Create or update a page component template



## DeletePage

> SearchUnmappedTagsRequestDevicesInner DeletePage(ctx).SearchUnmappedTagsRequestDevicesInner(searchUnmappedTagsRequestDevicesInner).Execute()

Delete a page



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
	resp, r, err := apiClient.PagesAPI.DeletePage(context.Background()).SearchUnmappedTagsRequestDevicesInner(searchUnmappedTagsRequestDevicesInner).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.DeletePage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeletePage`: SearchUnmappedTagsRequestDevicesInner
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.DeletePage`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDeletePageRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchUnmappedTagsRequestDevicesInner** | [**SearchUnmappedTagsRequestDevicesInner**](SearchUnmappedTagsRequestDevicesInner.md) |  | 

### Return type

[**SearchUnmappedTagsRequestDevicesInner**](SearchUnmappedTagsRequestDevicesInner.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeletePageComponentTemplate

> SearchUnmappedTagsRequestDevicesInner DeletePageComponentTemplate(ctx).SearchUnmappedTagsRequestDevicesInner(searchUnmappedTagsRequestDevicesInner).Execute()

Delete a page component template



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
	resp, r, err := apiClient.PagesAPI.DeletePageComponentTemplate(context.Background()).SearchUnmappedTagsRequestDevicesInner(searchUnmappedTagsRequestDevicesInner).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.DeletePageComponentTemplate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeletePageComponentTemplate`: SearchUnmappedTagsRequestDevicesInner
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.DeletePageComponentTemplate`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiDeletePageComponentTemplateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchUnmappedTagsRequestDevicesInner** | [**SearchUnmappedTagsRequestDevicesInner**](SearchUnmappedTagsRequestDevicesInner.md) |  | 

### Return type

[**SearchUnmappedTagsRequestDevicesInner**](SearchUnmappedTagsRequestDevicesInner.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetPage

> Page GetPage(ctx).GetPageRequest(getPageRequest).Execute()

Get a page's full configuration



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
	getPageRequest := *openapiclient.NewGetPageRequest() // GetPageRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PagesAPI.GetPage(context.Background()).GetPageRequest(getPageRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.GetPage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetPage`: Page
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.GetPage`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiGetPageRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **getPageRequest** | [**GetPageRequest**](GetPageRequest.md) |  | 

### Return type

[**Page**](Page.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PublishPage

> Page PublishPage(ctx).PublishPageRequest(publishPageRequest).Execute()

Publish a page revision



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
	publishPageRequest := *openapiclient.NewPublishPageRequest("Id_example") // PublishPageRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PagesAPI.PublishPage(context.Background()).PublishPageRequest(publishPageRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.PublishPage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PublishPage`: Page
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.PublishPage`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPublishPageRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **publishPageRequest** | [**PublishPageRequest**](PublishPageRequest.md) |  | 

### Return type

[**Page**](Page.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RestorePageRevision

> Page RestorePageRevision(ctx).RestorePageRevisionRequest(restorePageRevisionRequest).Execute()

Restore an earlier page revision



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
	restorePageRevisionRequest := *openapiclient.NewRestorePageRevisionRequest("Id_example", int64(123)) // RestorePageRevisionRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PagesAPI.RestorePageRevision(context.Background()).RestorePageRevisionRequest(restorePageRevisionRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.RestorePageRevision``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RestorePageRevision`: Page
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.RestorePageRevision`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiRestorePageRevisionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **restorePageRevisionRequest** | [**RestorePageRevisionRequest**](RestorePageRevisionRequest.md) |  | 

### Return type

[**Page**](Page.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchPageComponentTemplates

> []PageComponentTemplate SearchPageComponentTemplates(ctx).SetCalculatedMetricRequestMachine(setCalculatedMetricRequestMachine).Execute()

Search page component templates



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
	resp, r, err := apiClient.PagesAPI.SearchPageComponentTemplates(context.Background()).SetCalculatedMetricRequestMachine(setCalculatedMetricRequestMachine).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.SearchPageComponentTemplates``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchPageComponentTemplates`: []PageComponentTemplate
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.SearchPageComponentTemplates`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchPageComponentTemplatesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **setCalculatedMetricRequestMachine** | [**SetCalculatedMetricRequestMachine**](SetCalculatedMetricRequestMachine.md) |  | 

### Return type

[**[]PageComponentTemplate**](PageComponentTemplate.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchPageRevisions

> []PageRevision SearchPageRevisions(ctx).SearchPageRevisionsRequest(searchPageRevisionsRequest).Execute()

List a page's revisions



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
	searchPageRevisionsRequest := *openapiclient.NewSearchPageRevisionsRequest("Id_example") // SearchPageRevisionsRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PagesAPI.SearchPageRevisions(context.Background()).SearchPageRevisionsRequest(searchPageRevisionsRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.SearchPageRevisions``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchPageRevisions`: []PageRevision
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.SearchPageRevisions`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchPageRevisionsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchPageRevisionsRequest** | [**SearchPageRevisionsRequest**](SearchPageRevisionsRequest.md) |  | 

### Return type

[**[]PageRevision**](PageRevision.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchPageTemplates

> []PageTemplate SearchPageTemplates(ctx).SetCalculatedMetricRequestMachine(setCalculatedMetricRequestMachine).Execute()

Search page templates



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
	resp, r, err := apiClient.PagesAPI.SearchPageTemplates(context.Background()).SetCalculatedMetricRequestMachine(setCalculatedMetricRequestMachine).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.SearchPageTemplates``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchPageTemplates`: []PageTemplate
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.SearchPageTemplates`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchPageTemplatesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **setCalculatedMetricRequestMachine** | [**SetCalculatedMetricRequestMachine**](SetCalculatedMetricRequestMachine.md) |  | 

### Return type

[**[]PageTemplate**](PageTemplate.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SearchPages

> []Page SearchPages(ctx).SearchPagesRequest(searchPagesRequest).Execute()

Search Page Builder pages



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
	searchPagesRequest := *openapiclient.NewSearchPagesRequest() // SearchPagesRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PagesAPI.SearchPages(context.Background()).SearchPagesRequest(searchPagesRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.SearchPages``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SearchPages`: []Page
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.SearchPages`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSearchPagesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **searchPagesRequest** | [**SearchPagesRequest**](SearchPagesRequest.md) |  | 

### Return type

[**[]Page**](Page.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetPage

> Page SetPage(ctx).SetPageRequest(setPageRequest).Execute()

Create a page, or save a new revision of one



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
	setPageRequest := *openapiclient.NewSetPageRequest() // SetPageRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PagesAPI.SetPage(context.Background()).SetPageRequest(setPageRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.SetPage``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetPage`: Page
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.SetPage`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetPageRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **setPageRequest** | [**SetPageRequest**](SetPageRequest.md) |  | 

### Return type

[**Page**](Page.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SetPageComponentTemplate

> PageComponentTemplate SetPageComponentTemplate(ctx).PageComponentTemplate(pageComponentTemplate).Execute()

Create or update a page component template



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
	pageComponentTemplate := *openapiclient.NewPageComponentTemplate() // PageComponentTemplate | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.PagesAPI.SetPageComponentTemplate(context.Background()).PageComponentTemplate(pageComponentTemplate).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `PagesAPI.SetPageComponentTemplate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SetPageComponentTemplate`: PageComponentTemplate
	fmt.Fprintf(os.Stdout, "Response from `PagesAPI.SetPageComponentTemplate`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSetPageComponentTemplateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageComponentTemplate** | [**PageComponentTemplate**](PageComponentTemplate.md) |  | 

### Return type

[**PageComponentTemplate**](PageComponentTemplate.md)

### Authorization

[APIKeyAuth](../README.md#APIKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

