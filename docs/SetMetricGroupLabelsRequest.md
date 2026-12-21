# SetMetricGroupLabelsRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MetricGroup** | [**MetricGroup**](MetricGroup.md) |  | 
**Labels** | [**[]MetricGroupLabel**](MetricGroupLabel.md) | The complete new label set. Each label name may appear once. | 

## Methods

### NewSetMetricGroupLabelsRequest

`func NewSetMetricGroupLabelsRequest(metricGroup MetricGroup, labels []MetricGroupLabel, ) *SetMetricGroupLabelsRequest`

NewSetMetricGroupLabelsRequest instantiates a new SetMetricGroupLabelsRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSetMetricGroupLabelsRequestWithDefaults

`func NewSetMetricGroupLabelsRequestWithDefaults() *SetMetricGroupLabelsRequest`

NewSetMetricGroupLabelsRequestWithDefaults instantiates a new SetMetricGroupLabelsRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMetricGroup

`func (o *SetMetricGroupLabelsRequest) GetMetricGroup() MetricGroup`

GetMetricGroup returns the MetricGroup field if non-nil, zero value otherwise.

### GetMetricGroupOk

`func (o *SetMetricGroupLabelsRequest) GetMetricGroupOk() (*MetricGroup, bool)`

GetMetricGroupOk returns a tuple with the MetricGroup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricGroup

`func (o *SetMetricGroupLabelsRequest) SetMetricGroup(v MetricGroup)`

SetMetricGroup sets MetricGroup field to given value.


### GetLabels

`func (o *SetMetricGroupLabelsRequest) GetLabels() []MetricGroupLabel`

GetLabels returns the Labels field if non-nil, zero value otherwise.

### GetLabelsOk

`func (o *SetMetricGroupLabelsRequest) GetLabelsOk() (*[]MetricGroupLabel, bool)`

GetLabelsOk returns a tuple with the Labels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabels

`func (o *SetMetricGroupLabelsRequest) SetLabels(v []MetricGroupLabel)`

SetLabels sets Labels field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


