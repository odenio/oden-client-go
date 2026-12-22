# SearchScheduledQueriesRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**Label** | Pointer to **string** | Exact label. | [optional] 
**Enabled** | Pointer to **bool** |  | [optional] 
**IntervalType** | Pointer to [**IntervalType**](IntervalType.md) |  | [optional] 

## Methods

### NewSearchScheduledQueriesRequest

`func NewSearchScheduledQueriesRequest() *SearchScheduledQueriesRequest`

NewSearchScheduledQueriesRequest instantiates a new SearchScheduledQueriesRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSearchScheduledQueriesRequestWithDefaults

`func NewSearchScheduledQueriesRequestWithDefaults() *SearchScheduledQueriesRequest`

NewSearchScheduledQueriesRequestWithDefaults instantiates a new SearchScheduledQueriesRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SearchScheduledQueriesRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SearchScheduledQueriesRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SearchScheduledQueriesRequest) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SearchScheduledQueriesRequest) HasId() bool`

HasId returns a boolean if a field has been set.

### GetLabel

`func (o *SearchScheduledQueriesRequest) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *SearchScheduledQueriesRequest) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *SearchScheduledQueriesRequest) SetLabel(v string)`

SetLabel sets Label field to given value.

### HasLabel

`func (o *SearchScheduledQueriesRequest) HasLabel() bool`

HasLabel returns a boolean if a field has been set.

### GetEnabled

`func (o *SearchScheduledQueriesRequest) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *SearchScheduledQueriesRequest) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *SearchScheduledQueriesRequest) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *SearchScheduledQueriesRequest) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetIntervalType

`func (o *SearchScheduledQueriesRequest) GetIntervalType() IntervalType`

GetIntervalType returns the IntervalType field if non-nil, zero value otherwise.

### GetIntervalTypeOk

`func (o *SearchScheduledQueriesRequest) GetIntervalTypeOk() (*IntervalType, bool)`

GetIntervalTypeOk returns a tuple with the IntervalType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntervalType

`func (o *SearchScheduledQueriesRequest) SetIntervalType(v IntervalType)`

SetIntervalType sets IntervalType field to given value.

### HasIntervalType

`func (o *SearchScheduledQueriesRequest) HasIntervalType() bool`

HasIntervalType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


