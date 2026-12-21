# SearchMetricsRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Line** | [**Line**](Line.md) |  | 
**Id** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** | Exact tag name. | [optional] 
**DisplayName** | Pointer to **string** | Exact display name. | [optional] 
**Machine** | Pointer to [**SetCalculatedMetricRequestMachine**](SetCalculatedMetricRequestMachine.md) |  | [optional] 
**MetricGroup** | Pointer to [**MetricGroup**](MetricGroup.md) |  | [optional] 

## Methods

### NewSearchMetricsRequest

`func NewSearchMetricsRequest(line Line, ) *SearchMetricsRequest`

NewSearchMetricsRequest instantiates a new SearchMetricsRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSearchMetricsRequestWithDefaults

`func NewSearchMetricsRequestWithDefaults() *SearchMetricsRequest`

NewSearchMetricsRequestWithDefaults instantiates a new SearchMetricsRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLine

`func (o *SearchMetricsRequest) GetLine() Line`

GetLine returns the Line field if non-nil, zero value otherwise.

### GetLineOk

`func (o *SearchMetricsRequest) GetLineOk() (*Line, bool)`

GetLineOk returns a tuple with the Line field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLine

`func (o *SearchMetricsRequest) SetLine(v Line)`

SetLine sets Line field to given value.


### GetId

`func (o *SearchMetricsRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SearchMetricsRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SearchMetricsRequest) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SearchMetricsRequest) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *SearchMetricsRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SearchMetricsRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SearchMetricsRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SearchMetricsRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### GetDisplayName

`func (o *SearchMetricsRequest) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *SearchMetricsRequest) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *SearchMetricsRequest) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *SearchMetricsRequest) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetMachine

`func (o *SearchMetricsRequest) GetMachine() SetCalculatedMetricRequestMachine`

GetMachine returns the Machine field if non-nil, zero value otherwise.

### GetMachineOk

`func (o *SearchMetricsRequest) GetMachineOk() (*SetCalculatedMetricRequestMachine, bool)`

GetMachineOk returns a tuple with the Machine field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMachine

`func (o *SearchMetricsRequest) SetMachine(v SetCalculatedMetricRequestMachine)`

SetMachine sets Machine field to given value.

### HasMachine

`func (o *SearchMetricsRequest) HasMachine() bool`

HasMachine returns a boolean if a field has been set.

### GetMetricGroup

`func (o *SearchMetricsRequest) GetMetricGroup() MetricGroup`

GetMetricGroup returns the MetricGroup field if non-nil, zero value otherwise.

### GetMetricGroupOk

`func (o *SearchMetricsRequest) GetMetricGroupOk() (*MetricGroup, bool)`

GetMetricGroupOk returns a tuple with the MetricGroup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricGroup

`func (o *SearchMetricsRequest) SetMetricGroup(v MetricGroup)`

SetMetricGroup sets MetricGroup field to given value.

### HasMetricGroup

`func (o *SearchMetricsRequest) HasMetricGroup() bool`

HasMetricGroup returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


