# MetricGroupMapping

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MetricId** | **string** |  | 
**MetricGroup** | [**MetricGroup**](MetricGroup.md) |  | 
**LineId** | Pointer to **string** | The line the metric is on. | [optional] [readonly] 
**Changed** | Pointer to **bool** | False when the mapping was already in the requested state. | [optional] [readonly] 

## Methods

### NewMetricGroupMapping

`func NewMetricGroupMapping(metricId string, metricGroup MetricGroup, ) *MetricGroupMapping`

NewMetricGroupMapping instantiates a new MetricGroupMapping object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricGroupMappingWithDefaults

`func NewMetricGroupMappingWithDefaults() *MetricGroupMapping`

NewMetricGroupMappingWithDefaults instantiates a new MetricGroupMapping object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMetricId

`func (o *MetricGroupMapping) GetMetricId() string`

GetMetricId returns the MetricId field if non-nil, zero value otherwise.

### GetMetricIdOk

`func (o *MetricGroupMapping) GetMetricIdOk() (*string, bool)`

GetMetricIdOk returns a tuple with the MetricId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricId

`func (o *MetricGroupMapping) SetMetricId(v string)`

SetMetricId sets MetricId field to given value.


### GetMetricGroup

`func (o *MetricGroupMapping) GetMetricGroup() MetricGroup`

GetMetricGroup returns the MetricGroup field if non-nil, zero value otherwise.

### GetMetricGroupOk

`func (o *MetricGroupMapping) GetMetricGroupOk() (*MetricGroup, bool)`

GetMetricGroupOk returns a tuple with the MetricGroup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricGroup

`func (o *MetricGroupMapping) SetMetricGroup(v MetricGroup)`

SetMetricGroup sets MetricGroup field to given value.


### GetLineId

`func (o *MetricGroupMapping) GetLineId() string`

GetLineId returns the LineId field if non-nil, zero value otherwise.

### GetLineIdOk

`func (o *MetricGroupMapping) GetLineIdOk() (*string, bool)`

GetLineIdOk returns a tuple with the LineId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLineId

`func (o *MetricGroupMapping) SetLineId(v string)`

SetLineId sets LineId field to given value.

### HasLineId

`func (o *MetricGroupMapping) HasLineId() bool`

HasLineId returns a boolean if a field has been set.

### GetChanged

`func (o *MetricGroupMapping) GetChanged() bool`

GetChanged returns the Changed field if non-nil, zero value otherwise.

### GetChangedOk

`func (o *MetricGroupMapping) GetChangedOk() (*bool, bool)`

GetChangedOk returns a tuple with the Changed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChanged

`func (o *MetricGroupMapping) SetChanged(v bool)`

SetChanged sets Changed field to given value.

### HasChanged

`func (o *MetricGroupMapping) HasChanged() bool`

HasChanged returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


