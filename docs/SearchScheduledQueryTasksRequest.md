# SearchScheduledQueryTasksRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ScheduledQuery** | Pointer to [**SearchUnmappedTagsRequestDevicesInner**](SearchUnmappedTagsRequestDevicesInner.md) |  | [optional] 
**Start** | **time.Time** |  | 
**End** | **time.Time** | Exclusive; at most 24 hours after &#x60;start&#x60;. | 
**Status** | Pointer to [**[]ScheduledQueryTaskStatus**](ScheduledQueryTaskStatus.md) | Defaults to &#x60;[failed]&#x60;. | [optional] 

## Methods

### NewSearchScheduledQueryTasksRequest

`func NewSearchScheduledQueryTasksRequest(start time.Time, end time.Time, ) *SearchScheduledQueryTasksRequest`

NewSearchScheduledQueryTasksRequest instantiates a new SearchScheduledQueryTasksRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSearchScheduledQueryTasksRequestWithDefaults

`func NewSearchScheduledQueryTasksRequestWithDefaults() *SearchScheduledQueryTasksRequest`

NewSearchScheduledQueryTasksRequestWithDefaults instantiates a new SearchScheduledQueryTasksRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetScheduledQuery

`func (o *SearchScheduledQueryTasksRequest) GetScheduledQuery() SearchUnmappedTagsRequestDevicesInner`

GetScheduledQuery returns the ScheduledQuery field if non-nil, zero value otherwise.

### GetScheduledQueryOk

`func (o *SearchScheduledQueryTasksRequest) GetScheduledQueryOk() (*SearchUnmappedTagsRequestDevicesInner, bool)`

GetScheduledQueryOk returns a tuple with the ScheduledQuery field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledQuery

`func (o *SearchScheduledQueryTasksRequest) SetScheduledQuery(v SearchUnmappedTagsRequestDevicesInner)`

SetScheduledQuery sets ScheduledQuery field to given value.

### HasScheduledQuery

`func (o *SearchScheduledQueryTasksRequest) HasScheduledQuery() bool`

HasScheduledQuery returns a boolean if a field has been set.

### GetStart

`func (o *SearchScheduledQueryTasksRequest) GetStart() time.Time`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *SearchScheduledQueryTasksRequest) GetStartOk() (*time.Time, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *SearchScheduledQueryTasksRequest) SetStart(v time.Time)`

SetStart sets Start field to given value.


### GetEnd

`func (o *SearchScheduledQueryTasksRequest) GetEnd() time.Time`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *SearchScheduledQueryTasksRequest) GetEndOk() (*time.Time, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *SearchScheduledQueryTasksRequest) SetEnd(v time.Time)`

SetEnd sets End field to given value.


### GetStatus

`func (o *SearchScheduledQueryTasksRequest) GetStatus() []ScheduledQueryTaskStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *SearchScheduledQueryTasksRequest) GetStatusOk() (*[]ScheduledQueryTaskStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *SearchScheduledQueryTasksRequest) SetStatus(v []ScheduledQueryTaskStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *SearchScheduledQueryTasksRequest) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


