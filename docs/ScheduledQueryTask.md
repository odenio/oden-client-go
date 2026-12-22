# ScheduledQueryTask

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] [readonly] 
**ScheduledQueryId** | Pointer to **string** |  | [optional] [readonly] 
**Status** | Pointer to [**ScheduledQueryTaskStatus**](ScheduledQueryTaskStatus.md) |  | [optional] 
**Timestamp** | Pointer to **time.Time** | The scheduled time the execution covers. | [optional] [readonly] 
**Metadata** | Pointer to **string** | Execution details as recorded by Turbine; for a failed task, the error. | [optional] [readonly] 
**Retries** | Pointer to **int32** |  | [optional] [readonly] 

## Methods

### NewScheduledQueryTask

`func NewScheduledQueryTask() *ScheduledQueryTask`

NewScheduledQueryTask instantiates a new ScheduledQueryTask object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduledQueryTaskWithDefaults

`func NewScheduledQueryTaskWithDefaults() *ScheduledQueryTask`

NewScheduledQueryTaskWithDefaults instantiates a new ScheduledQueryTask object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ScheduledQueryTask) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ScheduledQueryTask) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ScheduledQueryTask) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ScheduledQueryTask) HasId() bool`

HasId returns a boolean if a field has been set.

### GetScheduledQueryId

`func (o *ScheduledQueryTask) GetScheduledQueryId() string`

GetScheduledQueryId returns the ScheduledQueryId field if non-nil, zero value otherwise.

### GetScheduledQueryIdOk

`func (o *ScheduledQueryTask) GetScheduledQueryIdOk() (*string, bool)`

GetScheduledQueryIdOk returns a tuple with the ScheduledQueryId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduledQueryId

`func (o *ScheduledQueryTask) SetScheduledQueryId(v string)`

SetScheduledQueryId sets ScheduledQueryId field to given value.

### HasScheduledQueryId

`func (o *ScheduledQueryTask) HasScheduledQueryId() bool`

HasScheduledQueryId returns a boolean if a field has been set.

### GetStatus

`func (o *ScheduledQueryTask) GetStatus() ScheduledQueryTaskStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ScheduledQueryTask) GetStatusOk() (*ScheduledQueryTaskStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ScheduledQueryTask) SetStatus(v ScheduledQueryTaskStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *ScheduledQueryTask) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetTimestamp

`func (o *ScheduledQueryTask) GetTimestamp() time.Time`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *ScheduledQueryTask) GetTimestampOk() (*time.Time, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *ScheduledQueryTask) SetTimestamp(v time.Time)`

SetTimestamp sets Timestamp field to given value.

### HasTimestamp

`func (o *ScheduledQueryTask) HasTimestamp() bool`

HasTimestamp returns a boolean if a field has been set.

### GetMetadata

`func (o *ScheduledQueryTask) GetMetadata() string`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *ScheduledQueryTask) GetMetadataOk() (*string, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *ScheduledQueryTask) SetMetadata(v string)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *ScheduledQueryTask) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetRetries

`func (o *ScheduledQueryTask) GetRetries() int32`

GetRetries returns the Retries field if non-nil, zero value otherwise.

### GetRetriesOk

`func (o *ScheduledQueryTask) GetRetriesOk() (*int32, bool)`

GetRetriesOk returns a tuple with the Retries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRetries

`func (o *ScheduledQueryTask) SetRetries(v int32)`

SetRetries sets Retries field to given value.

### HasRetries

`func (o *ScheduledQueryTask) HasRetries() bool`

HasRetries returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


