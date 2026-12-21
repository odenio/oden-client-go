# MetricGroupLabel

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | What a metric group means for a line. The common ones: &#x60;PERFORMANCE&#x60; (line speed), &#x60;PRODUCTION&#x60; (output count), &#x60;QUALITY&#x60;, &#x60;CYCLE_TIME&#x60;, &#x60;UPTIME&#x60;, &#x60;PROCESS&#x60; (a process variable), &#x60;SET_POINT&#x60;, &#x60;CONTROLLABLE&#x60;, &#x60;MATERIAL&#x60;, &#x60;COST&#x60;.  | 
**Priority** | Pointer to **int32** | Lower wins when several of a line&#39;s groups carry the label. Required for COST, COST_TARGET, CYCLE_TIME, MATERIAL, PERFORMANCE, PRODUCTION and QUALITY.  | [optional] 

## Methods

### NewMetricGroupLabel

`func NewMetricGroupLabel(name string, ) *MetricGroupLabel`

NewMetricGroupLabel instantiates a new MetricGroupLabel object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricGroupLabelWithDefaults

`func NewMetricGroupLabelWithDefaults() *MetricGroupLabel`

NewMetricGroupLabelWithDefaults instantiates a new MetricGroupLabel object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *MetricGroupLabel) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *MetricGroupLabel) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *MetricGroupLabel) SetName(v string)`

SetName sets Name field to given value.


### GetPriority

`func (o *MetricGroupLabel) GetPriority() int32`

GetPriority returns the Priority field if non-nil, zero value otherwise.

### GetPriorityOk

`func (o *MetricGroupLabel) GetPriorityOk() (*int32, bool)`

GetPriorityOk returns a tuple with the Priority field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriority

`func (o *MetricGroupLabel) SetPriority(v int32)`

SetPriority sets Priority field to given value.

### HasPriority

`func (o *MetricGroupLabel) HasPriority() bool`

HasPriority returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


