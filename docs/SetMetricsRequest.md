# SetMetricsRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Line** | [**Line**](Line.md) |  | 
**Metrics** | [**[]SetMetricsRequestMetricsInner**](SetMetricsRequestMetricsInner.md) |  | 

## Methods

### NewSetMetricsRequest

`func NewSetMetricsRequest(line Line, metrics []SetMetricsRequestMetricsInner, ) *SetMetricsRequest`

NewSetMetricsRequest instantiates a new SetMetricsRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSetMetricsRequestWithDefaults

`func NewSetMetricsRequestWithDefaults() *SetMetricsRequest`

NewSetMetricsRequestWithDefaults instantiates a new SetMetricsRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLine

`func (o *SetMetricsRequest) GetLine() Line`

GetLine returns the Line field if non-nil, zero value otherwise.

### GetLineOk

`func (o *SetMetricsRequest) GetLineOk() (*Line, bool)`

GetLineOk returns a tuple with the Line field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLine

`func (o *SetMetricsRequest) SetLine(v Line)`

SetLine sets Line field to given value.


### GetMetrics

`func (o *SetMetricsRequest) GetMetrics() []SetMetricsRequestMetricsInner`

GetMetrics returns the Metrics field if non-nil, zero value otherwise.

### GetMetricsOk

`func (o *SetMetricsRequest) GetMetricsOk() (*[]SetMetricsRequestMetricsInner, bool)`

GetMetricsOk returns a tuple with the Metrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetrics

`func (o *SetMetricsRequest) SetMetrics(v []SetMetricsRequestMetricsInner)`

SetMetrics sets Metrics field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


