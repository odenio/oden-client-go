# SetMetricsRequestMetricsInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** | The tag name (the key the device sends). Required on create; cannot be changed. | [optional] 
**DisplayName** | Pointer to **string** | Defaults to &#x60;name&#x60; on create. | [optional] 
**Machine** | Pointer to [**SetCalculatedMetricRequestMachine**](SetCalculatedMetricRequestMachine.md) |  | [optional] 
**Unit** | Pointer to **string** | A unit name such as &#x60;kilogram&#x60; or &#x60;Celsius&#x60;; &#x60;\&quot;\&quot;&#x60; clears the unit. | [optional] 
**Visible** | Pointer to **bool** | Defaults to true on create. | [optional] 
**UseDeltasum** | Pointer to **bool** | Defaults to false on create. | [optional] 
**DisplayDecimals** | Pointer to **int32** |  | [optional] 
**Disabled** | Pointer to **bool** | Defaults to false on create. | [optional] 
**Type** | Pointer to [**MetricType**](MetricType.md) |  | [optional] 
**ProtocolConfig** | Pointer to **map[string]interface{}** | The device-specific tag configuration. Replaces the whole current config when given. | [optional] 

## Methods

### NewSetMetricsRequestMetricsInner

`func NewSetMetricsRequestMetricsInner() *SetMetricsRequestMetricsInner`

NewSetMetricsRequestMetricsInner instantiates a new SetMetricsRequestMetricsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSetMetricsRequestMetricsInnerWithDefaults

`func NewSetMetricsRequestMetricsInnerWithDefaults() *SetMetricsRequestMetricsInner`

NewSetMetricsRequestMetricsInnerWithDefaults instantiates a new SetMetricsRequestMetricsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SetMetricsRequestMetricsInner) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SetMetricsRequestMetricsInner) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SetMetricsRequestMetricsInner) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SetMetricsRequestMetricsInner) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *SetMetricsRequestMetricsInner) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SetMetricsRequestMetricsInner) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SetMetricsRequestMetricsInner) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SetMetricsRequestMetricsInner) HasName() bool`

HasName returns a boolean if a field has been set.

### GetDisplayName

`func (o *SetMetricsRequestMetricsInner) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *SetMetricsRequestMetricsInner) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *SetMetricsRequestMetricsInner) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *SetMetricsRequestMetricsInner) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetMachine

`func (o *SetMetricsRequestMetricsInner) GetMachine() SetCalculatedMetricRequestMachine`

GetMachine returns the Machine field if non-nil, zero value otherwise.

### GetMachineOk

`func (o *SetMetricsRequestMetricsInner) GetMachineOk() (*SetCalculatedMetricRequestMachine, bool)`

GetMachineOk returns a tuple with the Machine field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMachine

`func (o *SetMetricsRequestMetricsInner) SetMachine(v SetCalculatedMetricRequestMachine)`

SetMachine sets Machine field to given value.

### HasMachine

`func (o *SetMetricsRequestMetricsInner) HasMachine() bool`

HasMachine returns a boolean if a field has been set.

### GetUnit

`func (o *SetMetricsRequestMetricsInner) GetUnit() string`

GetUnit returns the Unit field if non-nil, zero value otherwise.

### GetUnitOk

`func (o *SetMetricsRequestMetricsInner) GetUnitOk() (*string, bool)`

GetUnitOk returns a tuple with the Unit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnit

`func (o *SetMetricsRequestMetricsInner) SetUnit(v string)`

SetUnit sets Unit field to given value.

### HasUnit

`func (o *SetMetricsRequestMetricsInner) HasUnit() bool`

HasUnit returns a boolean if a field has been set.

### GetVisible

`func (o *SetMetricsRequestMetricsInner) GetVisible() bool`

GetVisible returns the Visible field if non-nil, zero value otherwise.

### GetVisibleOk

`func (o *SetMetricsRequestMetricsInner) GetVisibleOk() (*bool, bool)`

GetVisibleOk returns a tuple with the Visible field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisible

`func (o *SetMetricsRequestMetricsInner) SetVisible(v bool)`

SetVisible sets Visible field to given value.

### HasVisible

`func (o *SetMetricsRequestMetricsInner) HasVisible() bool`

HasVisible returns a boolean if a field has been set.

### GetUseDeltasum

`func (o *SetMetricsRequestMetricsInner) GetUseDeltasum() bool`

GetUseDeltasum returns the UseDeltasum field if non-nil, zero value otherwise.

### GetUseDeltasumOk

`func (o *SetMetricsRequestMetricsInner) GetUseDeltasumOk() (*bool, bool)`

GetUseDeltasumOk returns a tuple with the UseDeltasum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUseDeltasum

`func (o *SetMetricsRequestMetricsInner) SetUseDeltasum(v bool)`

SetUseDeltasum sets UseDeltasum field to given value.

### HasUseDeltasum

`func (o *SetMetricsRequestMetricsInner) HasUseDeltasum() bool`

HasUseDeltasum returns a boolean if a field has been set.

### GetDisplayDecimals

`func (o *SetMetricsRequestMetricsInner) GetDisplayDecimals() int32`

GetDisplayDecimals returns the DisplayDecimals field if non-nil, zero value otherwise.

### GetDisplayDecimalsOk

`func (o *SetMetricsRequestMetricsInner) GetDisplayDecimalsOk() (*int32, bool)`

GetDisplayDecimalsOk returns a tuple with the DisplayDecimals field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayDecimals

`func (o *SetMetricsRequestMetricsInner) SetDisplayDecimals(v int32)`

SetDisplayDecimals sets DisplayDecimals field to given value.

### HasDisplayDecimals

`func (o *SetMetricsRequestMetricsInner) HasDisplayDecimals() bool`

HasDisplayDecimals returns a boolean if a field has been set.

### GetDisabled

`func (o *SetMetricsRequestMetricsInner) GetDisabled() bool`

GetDisabled returns the Disabled field if non-nil, zero value otherwise.

### GetDisabledOk

`func (o *SetMetricsRequestMetricsInner) GetDisabledOk() (*bool, bool)`

GetDisabledOk returns a tuple with the Disabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisabled

`func (o *SetMetricsRequestMetricsInner) SetDisabled(v bool)`

SetDisabled sets Disabled field to given value.

### HasDisabled

`func (o *SetMetricsRequestMetricsInner) HasDisabled() bool`

HasDisabled returns a boolean if a field has been set.

### GetType

`func (o *SetMetricsRequestMetricsInner) GetType() MetricType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SetMetricsRequestMetricsInner) GetTypeOk() (*MetricType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SetMetricsRequestMetricsInner) SetType(v MetricType)`

SetType sets Type field to given value.

### HasType

`func (o *SetMetricsRequestMetricsInner) HasType() bool`

HasType returns a boolean if a field has been set.

### GetProtocolConfig

`func (o *SetMetricsRequestMetricsInner) GetProtocolConfig() map[string]interface{}`

GetProtocolConfig returns the ProtocolConfig field if non-nil, zero value otherwise.

### GetProtocolConfigOk

`func (o *SetMetricsRequestMetricsInner) GetProtocolConfigOk() (*map[string]interface{}, bool)`

GetProtocolConfigOk returns a tuple with the ProtocolConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocolConfig

`func (o *SetMetricsRequestMetricsInner) SetProtocolConfig(v map[string]interface{})`

SetProtocolConfig sets ProtocolConfig field to given value.

### HasProtocolConfig

`func (o *SetMetricsRequestMetricsInner) HasProtocolConfig() bool`

HasProtocolConfig returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


