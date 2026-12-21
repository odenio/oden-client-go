# SetCalculatedMetricRequestComponentsInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**VariableName** | **string** | The variable as it appears in &#x60;formula&#x60;. | 
**MetricName** | **string** | The name of the source metric on &#x60;machine&#x60;. | 
**Machine** | Pointer to [**SetCalculatedMetricRequestMachine**](SetCalculatedMetricRequestMachine.md) |  | [optional] 
**MetricId** | Pointer to **string** | The resolved source metric. Ignored on input. | [optional] [readonly] 

## Methods

### NewSetCalculatedMetricRequestComponentsInner

`func NewSetCalculatedMetricRequestComponentsInner(variableName string, metricName string, ) *SetCalculatedMetricRequestComponentsInner`

NewSetCalculatedMetricRequestComponentsInner instantiates a new SetCalculatedMetricRequestComponentsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSetCalculatedMetricRequestComponentsInnerWithDefaults

`func NewSetCalculatedMetricRequestComponentsInnerWithDefaults() *SetCalculatedMetricRequestComponentsInner`

NewSetCalculatedMetricRequestComponentsInnerWithDefaults instantiates a new SetCalculatedMetricRequestComponentsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetVariableName

`func (o *SetCalculatedMetricRequestComponentsInner) GetVariableName() string`

GetVariableName returns the VariableName field if non-nil, zero value otherwise.

### GetVariableNameOk

`func (o *SetCalculatedMetricRequestComponentsInner) GetVariableNameOk() (*string, bool)`

GetVariableNameOk returns a tuple with the VariableName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVariableName

`func (o *SetCalculatedMetricRequestComponentsInner) SetVariableName(v string)`

SetVariableName sets VariableName field to given value.


### GetMetricName

`func (o *SetCalculatedMetricRequestComponentsInner) GetMetricName() string`

GetMetricName returns the MetricName field if non-nil, zero value otherwise.

### GetMetricNameOk

`func (o *SetCalculatedMetricRequestComponentsInner) GetMetricNameOk() (*string, bool)`

GetMetricNameOk returns a tuple with the MetricName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricName

`func (o *SetCalculatedMetricRequestComponentsInner) SetMetricName(v string)`

SetMetricName sets MetricName field to given value.


### GetMachine

`func (o *SetCalculatedMetricRequestComponentsInner) GetMachine() SetCalculatedMetricRequestMachine`

GetMachine returns the Machine field if non-nil, zero value otherwise.

### GetMachineOk

`func (o *SetCalculatedMetricRequestComponentsInner) GetMachineOk() (*SetCalculatedMetricRequestMachine, bool)`

GetMachineOk returns a tuple with the Machine field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMachine

`func (o *SetCalculatedMetricRequestComponentsInner) SetMachine(v SetCalculatedMetricRequestMachine)`

SetMachine sets Machine field to given value.

### HasMachine

`func (o *SetCalculatedMetricRequestComponentsInner) HasMachine() bool`

HasMachine returns a boolean if a field has been set.

### GetMetricId

`func (o *SetCalculatedMetricRequestComponentsInner) GetMetricId() string`

GetMetricId returns the MetricId field if non-nil, zero value otherwise.

### GetMetricIdOk

`func (o *SetCalculatedMetricRequestComponentsInner) GetMetricIdOk() (*string, bool)`

GetMetricIdOk returns a tuple with the MetricId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricId

`func (o *SetCalculatedMetricRequestComponentsInner) SetMetricId(v string)`

SetMetricId sets MetricId field to given value.

### HasMetricId

`func (o *SetCalculatedMetricRequestComponentsInner) HasMetricId() bool`

HasMetricId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


