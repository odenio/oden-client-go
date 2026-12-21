# SetMetricIntervalTypeMappingRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MetricId** | **string** |  | 
**IntervalType** | [**IntervalType**](IntervalType.md) |  | 

## Methods

### NewSetMetricIntervalTypeMappingRequest

`func NewSetMetricIntervalTypeMappingRequest(metricId string, intervalType IntervalType, ) *SetMetricIntervalTypeMappingRequest`

NewSetMetricIntervalTypeMappingRequest instantiates a new SetMetricIntervalTypeMappingRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSetMetricIntervalTypeMappingRequestWithDefaults

`func NewSetMetricIntervalTypeMappingRequestWithDefaults() *SetMetricIntervalTypeMappingRequest`

NewSetMetricIntervalTypeMappingRequestWithDefaults instantiates a new SetMetricIntervalTypeMappingRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMetricId

`func (o *SetMetricIntervalTypeMappingRequest) GetMetricId() string`

GetMetricId returns the MetricId field if non-nil, zero value otherwise.

### GetMetricIdOk

`func (o *SetMetricIntervalTypeMappingRequest) GetMetricIdOk() (*string, bool)`

GetMetricIdOk returns a tuple with the MetricId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricId

`func (o *SetMetricIntervalTypeMappingRequest) SetMetricId(v string)`

SetMetricId sets MetricId field to given value.


### GetIntervalType

`func (o *SetMetricIntervalTypeMappingRequest) GetIntervalType() IntervalType`

GetIntervalType returns the IntervalType field if non-nil, zero value otherwise.

### GetIntervalTypeOk

`func (o *SetMetricIntervalTypeMappingRequest) GetIntervalTypeOk() (*IntervalType, bool)`

GetIntervalTypeOk returns a tuple with the IntervalType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntervalType

`func (o *SetMetricIntervalTypeMappingRequest) SetIntervalType(v IntervalType)`

SetIntervalType sets IntervalType field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


