# SetPerformanceTargetRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Line** | [**Line**](Line.md) |  | 
**Product** | [**Product**](Product.md) |  | 
**TargetValue** | Pointer to **float64** | The target rate. Required; a request without it is rejected with 400. | [optional] 
**Lsl** | Pointer to **float64** | Lower specification limit. Defaults to 90% of &#x60;target_value&#x60;. | [optional] 
**Usl** | Pointer to **float64** | Upper specification limit. Defaults to 110% of &#x60;target_value&#x60;. | [optional] 

## Methods

### NewSetPerformanceTargetRequest

`func NewSetPerformanceTargetRequest(line Line, product Product, ) *SetPerformanceTargetRequest`

NewSetPerformanceTargetRequest instantiates a new SetPerformanceTargetRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSetPerformanceTargetRequestWithDefaults

`func NewSetPerformanceTargetRequestWithDefaults() *SetPerformanceTargetRequest`

NewSetPerformanceTargetRequestWithDefaults instantiates a new SetPerformanceTargetRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLine

`func (o *SetPerformanceTargetRequest) GetLine() Line`

GetLine returns the Line field if non-nil, zero value otherwise.

### GetLineOk

`func (o *SetPerformanceTargetRequest) GetLineOk() (*Line, bool)`

GetLineOk returns a tuple with the Line field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLine

`func (o *SetPerformanceTargetRequest) SetLine(v Line)`

SetLine sets Line field to given value.


### GetProduct

`func (o *SetPerformanceTargetRequest) GetProduct() Product`

GetProduct returns the Product field if non-nil, zero value otherwise.

### GetProductOk

`func (o *SetPerformanceTargetRequest) GetProductOk() (*Product, bool)`

GetProductOk returns a tuple with the Product field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProduct

`func (o *SetPerformanceTargetRequest) SetProduct(v Product)`

SetProduct sets Product field to given value.


### GetTargetValue

`func (o *SetPerformanceTargetRequest) GetTargetValue() float64`

GetTargetValue returns the TargetValue field if non-nil, zero value otherwise.

### GetTargetValueOk

`func (o *SetPerformanceTargetRequest) GetTargetValueOk() (*float64, bool)`

GetTargetValueOk returns a tuple with the TargetValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetValue

`func (o *SetPerformanceTargetRequest) SetTargetValue(v float64)`

SetTargetValue sets TargetValue field to given value.

### HasTargetValue

`func (o *SetPerformanceTargetRequest) HasTargetValue() bool`

HasTargetValue returns a boolean if a field has been set.

### GetLsl

`func (o *SetPerformanceTargetRequest) GetLsl() float64`

GetLsl returns the Lsl field if non-nil, zero value otherwise.

### GetLslOk

`func (o *SetPerformanceTargetRequest) GetLslOk() (*float64, bool)`

GetLslOk returns a tuple with the Lsl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLsl

`func (o *SetPerformanceTargetRequest) SetLsl(v float64)`

SetLsl sets Lsl field to given value.

### HasLsl

`func (o *SetPerformanceTargetRequest) HasLsl() bool`

HasLsl returns a boolean if a field has been set.

### GetUsl

`func (o *SetPerformanceTargetRequest) GetUsl() float64`

GetUsl returns the Usl field if non-nil, zero value otherwise.

### GetUslOk

`func (o *SetPerformanceTargetRequest) GetUslOk() (*float64, bool)`

GetUslOk returns a tuple with the Usl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsl

`func (o *SetPerformanceTargetRequest) SetUsl(v float64)`

SetUsl sets Usl field to given value.

### HasUsl

`func (o *SetPerformanceTargetRequest) HasUsl() bool`

HasUsl returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


