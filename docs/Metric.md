# Metric

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] [readonly] 
**Name** | Pointer to **string** | The tag name (the key the device sends). | [optional] 
**DisplayName** | Pointer to **string** |  | [optional] 
**Kind** | Pointer to **string** | How a metric is produced. Only &#x60;raw&#x60; metrics (tags read from a device) can be written through this API. | [optional] [readonly] 
**Line** | Pointer to [**Line**](Line.md) |  | [optional] 
**Machine** | Pointer to [**SetCalculatedMetricRequestMachine**](SetCalculatedMetricRequestMachine.md) |  | [optional] 
**DeviceId** | Pointer to **string** |  | [optional] [readonly] 
**Unit** | Pointer to [**Unit**](Unit.md) |  | [optional] 
**Visible** | Pointer to **bool** |  | [optional] 
**UseDeltasum** | Pointer to **bool** |  | [optional] 
**DisplayDecimals** | Pointer to **int32** |  | [optional] 
**Disabled** | Pointer to **bool** |  | [optional] 
**Type** | Pointer to [**MetricType**](MetricType.md) |  | [optional] 
**ProtocolConfig** | Pointer to **map[string]interface{}** | The device-specific tag configuration. Not set for non-raw metrics. | [optional] 

## Methods

### NewMetric

`func NewMetric() *Metric`

NewMetric instantiates a new Metric object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricWithDefaults

`func NewMetricWithDefaults() *Metric`

NewMetricWithDefaults instantiates a new Metric object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Metric) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Metric) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Metric) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *Metric) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *Metric) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *Metric) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *Metric) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *Metric) HasName() bool`

HasName returns a boolean if a field has been set.

### GetDisplayName

`func (o *Metric) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *Metric) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *Metric) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *Metric) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetKind

`func (o *Metric) GetKind() string`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *Metric) GetKindOk() (*string, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *Metric) SetKind(v string)`

SetKind sets Kind field to given value.

### HasKind

`func (o *Metric) HasKind() bool`

HasKind returns a boolean if a field has been set.

### GetLine

`func (o *Metric) GetLine() Line`

GetLine returns the Line field if non-nil, zero value otherwise.

### GetLineOk

`func (o *Metric) GetLineOk() (*Line, bool)`

GetLineOk returns a tuple with the Line field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLine

`func (o *Metric) SetLine(v Line)`

SetLine sets Line field to given value.

### HasLine

`func (o *Metric) HasLine() bool`

HasLine returns a boolean if a field has been set.

### GetMachine

`func (o *Metric) GetMachine() SetCalculatedMetricRequestMachine`

GetMachine returns the Machine field if non-nil, zero value otherwise.

### GetMachineOk

`func (o *Metric) GetMachineOk() (*SetCalculatedMetricRequestMachine, bool)`

GetMachineOk returns a tuple with the Machine field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMachine

`func (o *Metric) SetMachine(v SetCalculatedMetricRequestMachine)`

SetMachine sets Machine field to given value.

### HasMachine

`func (o *Metric) HasMachine() bool`

HasMachine returns a boolean if a field has been set.

### GetDeviceId

`func (o *Metric) GetDeviceId() string`

GetDeviceId returns the DeviceId field if non-nil, zero value otherwise.

### GetDeviceIdOk

`func (o *Metric) GetDeviceIdOk() (*string, bool)`

GetDeviceIdOk returns a tuple with the DeviceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceId

`func (o *Metric) SetDeviceId(v string)`

SetDeviceId sets DeviceId field to given value.

### HasDeviceId

`func (o *Metric) HasDeviceId() bool`

HasDeviceId returns a boolean if a field has been set.

### GetUnit

`func (o *Metric) GetUnit() Unit`

GetUnit returns the Unit field if non-nil, zero value otherwise.

### GetUnitOk

`func (o *Metric) GetUnitOk() (*Unit, bool)`

GetUnitOk returns a tuple with the Unit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnit

`func (o *Metric) SetUnit(v Unit)`

SetUnit sets Unit field to given value.

### HasUnit

`func (o *Metric) HasUnit() bool`

HasUnit returns a boolean if a field has been set.

### GetVisible

`func (o *Metric) GetVisible() bool`

GetVisible returns the Visible field if non-nil, zero value otherwise.

### GetVisibleOk

`func (o *Metric) GetVisibleOk() (*bool, bool)`

GetVisibleOk returns a tuple with the Visible field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisible

`func (o *Metric) SetVisible(v bool)`

SetVisible sets Visible field to given value.

### HasVisible

`func (o *Metric) HasVisible() bool`

HasVisible returns a boolean if a field has been set.

### GetUseDeltasum

`func (o *Metric) GetUseDeltasum() bool`

GetUseDeltasum returns the UseDeltasum field if non-nil, zero value otherwise.

### GetUseDeltasumOk

`func (o *Metric) GetUseDeltasumOk() (*bool, bool)`

GetUseDeltasumOk returns a tuple with the UseDeltasum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUseDeltasum

`func (o *Metric) SetUseDeltasum(v bool)`

SetUseDeltasum sets UseDeltasum field to given value.

### HasUseDeltasum

`func (o *Metric) HasUseDeltasum() bool`

HasUseDeltasum returns a boolean if a field has been set.

### GetDisplayDecimals

`func (o *Metric) GetDisplayDecimals() int32`

GetDisplayDecimals returns the DisplayDecimals field if non-nil, zero value otherwise.

### GetDisplayDecimalsOk

`func (o *Metric) GetDisplayDecimalsOk() (*int32, bool)`

GetDisplayDecimalsOk returns a tuple with the DisplayDecimals field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayDecimals

`func (o *Metric) SetDisplayDecimals(v int32)`

SetDisplayDecimals sets DisplayDecimals field to given value.

### HasDisplayDecimals

`func (o *Metric) HasDisplayDecimals() bool`

HasDisplayDecimals returns a boolean if a field has been set.

### GetDisabled

`func (o *Metric) GetDisabled() bool`

GetDisabled returns the Disabled field if non-nil, zero value otherwise.

### GetDisabledOk

`func (o *Metric) GetDisabledOk() (*bool, bool)`

GetDisabledOk returns a tuple with the Disabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisabled

`func (o *Metric) SetDisabled(v bool)`

SetDisabled sets Disabled field to given value.

### HasDisabled

`func (o *Metric) HasDisabled() bool`

HasDisabled returns a boolean if a field has been set.

### GetType

`func (o *Metric) GetType() MetricType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Metric) GetTypeOk() (*MetricType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Metric) SetType(v MetricType)`

SetType sets Type field to given value.

### HasType

`func (o *Metric) HasType() bool`

HasType returns a boolean if a field has been set.

### GetProtocolConfig

`func (o *Metric) GetProtocolConfig() map[string]interface{}`

GetProtocolConfig returns the ProtocolConfig field if non-nil, zero value otherwise.

### GetProtocolConfigOk

`func (o *Metric) GetProtocolConfigOk() (*map[string]interface{}, bool)`

GetProtocolConfigOk returns a tuple with the ProtocolConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocolConfig

`func (o *Metric) SetProtocolConfig(v map[string]interface{})`

SetProtocolConfig sets ProtocolConfig field to given value.

### HasProtocolConfig

`func (o *Metric) HasProtocolConfig() bool`

HasProtocolConfig returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


