# SearchDashboardsRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**NameContains** | Pointer to **string** | Case-insensitive substring of the dashboard name. | [optional] 

## Methods

### NewSearchDashboardsRequest

`func NewSearchDashboardsRequest() *SearchDashboardsRequest`

NewSearchDashboardsRequest instantiates a new SearchDashboardsRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSearchDashboardsRequestWithDefaults

`func NewSearchDashboardsRequestWithDefaults() *SearchDashboardsRequest`

NewSearchDashboardsRequestWithDefaults instantiates a new SearchDashboardsRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetNameContains

`func (o *SearchDashboardsRequest) GetNameContains() string`

GetNameContains returns the NameContains field if non-nil, zero value otherwise.

### GetNameContainsOk

`func (o *SearchDashboardsRequest) GetNameContainsOk() (*string, bool)`

GetNameContainsOk returns a tuple with the NameContains field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNameContains

`func (o *SearchDashboardsRequest) SetNameContains(v string)`

SetNameContains sets NameContains field to given value.

### HasNameContains

`func (o *SearchDashboardsRequest) HasNameContains() bool`

HasNameContains returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


