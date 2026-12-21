# SetCalculatedMetricRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Line** | [**Line**](Line.md) |  | 
**Id** | Pointer to **string** |  | [optional] 
**Machine** | Pointer to [**SetCalculatedMetricRequestMachine**](SetCalculatedMetricRequestMachine.md) |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**DisplayName** | Pointer to **string** |  | [optional] 
**Description** | Pointer to **string** |  | [optional] 
**Visible** | Pointer to **bool** | Defaults to false on create. | [optional] 
**UseDeltasum** | Pointer to **bool** | Defaults to false on create. | [optional] 
**UnitId** | Pointer to **int32** | A unit id, as listed by Oden&#39;s units. | [optional] 
**DisplayDecimals** | Pointer to **int32** |  | [optional] 
**Formula** | Pointer to **string** |  | [optional] 
**Components** | Pointer to [**[]SetCalculatedMetricRequestComponentsInner**](SetCalculatedMetricRequestComponentsInner.md) |  | [optional] 

## Methods

### NewSetCalculatedMetricRequest

`func NewSetCalculatedMetricRequest(line Line, ) *SetCalculatedMetricRequest`

NewSetCalculatedMetricRequest instantiates a new SetCalculatedMetricRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSetCalculatedMetricRequestWithDefaults

`func NewSetCalculatedMetricRequestWithDefaults() *SetCalculatedMetricRequest`

NewSetCalculatedMetricRequestWithDefaults instantiates a new SetCalculatedMetricRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLine

`func (o *SetCalculatedMetricRequest) GetLine() Line`

GetLine returns the Line field if non-nil, zero value otherwise.

### GetLineOk

`func (o *SetCalculatedMetricRequest) GetLineOk() (*Line, bool)`

GetLineOk returns a tuple with the Line field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLine

`func (o *SetCalculatedMetricRequest) SetLine(v Line)`

SetLine sets Line field to given value.


### GetId

`func (o *SetCalculatedMetricRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SetCalculatedMetricRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SetCalculatedMetricRequest) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SetCalculatedMetricRequest) HasId() bool`

HasId returns a boolean if a field has been set.

### GetMachine

`func (o *SetCalculatedMetricRequest) GetMachine() SetCalculatedMetricRequestMachine`

GetMachine returns the Machine field if non-nil, zero value otherwise.

### GetMachineOk

`func (o *SetCalculatedMetricRequest) GetMachineOk() (*SetCalculatedMetricRequestMachine, bool)`

GetMachineOk returns a tuple with the Machine field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMachine

`func (o *SetCalculatedMetricRequest) SetMachine(v SetCalculatedMetricRequestMachine)`

SetMachine sets Machine field to given value.

### HasMachine

`func (o *SetCalculatedMetricRequest) HasMachine() bool`

HasMachine returns a boolean if a field has been set.

### GetName

`func (o *SetCalculatedMetricRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SetCalculatedMetricRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SetCalculatedMetricRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SetCalculatedMetricRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### GetDisplayName

`func (o *SetCalculatedMetricRequest) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *SetCalculatedMetricRequest) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *SetCalculatedMetricRequest) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *SetCalculatedMetricRequest) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetDescription

`func (o *SetCalculatedMetricRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *SetCalculatedMetricRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *SetCalculatedMetricRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *SetCalculatedMetricRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetVisible

`func (o *SetCalculatedMetricRequest) GetVisible() bool`

GetVisible returns the Visible field if non-nil, zero value otherwise.

### GetVisibleOk

`func (o *SetCalculatedMetricRequest) GetVisibleOk() (*bool, bool)`

GetVisibleOk returns a tuple with the Visible field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisible

`func (o *SetCalculatedMetricRequest) SetVisible(v bool)`

SetVisible sets Visible field to given value.

### HasVisible

`func (o *SetCalculatedMetricRequest) HasVisible() bool`

HasVisible returns a boolean if a field has been set.

### GetUseDeltasum

`func (o *SetCalculatedMetricRequest) GetUseDeltasum() bool`

GetUseDeltasum returns the UseDeltasum field if non-nil, zero value otherwise.

### GetUseDeltasumOk

`func (o *SetCalculatedMetricRequest) GetUseDeltasumOk() (*bool, bool)`

GetUseDeltasumOk returns a tuple with the UseDeltasum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUseDeltasum

`func (o *SetCalculatedMetricRequest) SetUseDeltasum(v bool)`

SetUseDeltasum sets UseDeltasum field to given value.

### HasUseDeltasum

`func (o *SetCalculatedMetricRequest) HasUseDeltasum() bool`

HasUseDeltasum returns a boolean if a field has been set.

### GetUnitId

`func (o *SetCalculatedMetricRequest) GetUnitId() int32`

GetUnitId returns the UnitId field if non-nil, zero value otherwise.

### GetUnitIdOk

`func (o *SetCalculatedMetricRequest) GetUnitIdOk() (*int32, bool)`

GetUnitIdOk returns a tuple with the UnitId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnitId

`func (o *SetCalculatedMetricRequest) SetUnitId(v int32)`

SetUnitId sets UnitId field to given value.

### HasUnitId

`func (o *SetCalculatedMetricRequest) HasUnitId() bool`

HasUnitId returns a boolean if a field has been set.

### GetDisplayDecimals

`func (o *SetCalculatedMetricRequest) GetDisplayDecimals() int32`

GetDisplayDecimals returns the DisplayDecimals field if non-nil, zero value otherwise.

### GetDisplayDecimalsOk

`func (o *SetCalculatedMetricRequest) GetDisplayDecimalsOk() (*int32, bool)`

GetDisplayDecimalsOk returns a tuple with the DisplayDecimals field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayDecimals

`func (o *SetCalculatedMetricRequest) SetDisplayDecimals(v int32)`

SetDisplayDecimals sets DisplayDecimals field to given value.

### HasDisplayDecimals

`func (o *SetCalculatedMetricRequest) HasDisplayDecimals() bool`

HasDisplayDecimals returns a boolean if a field has been set.

### GetFormula

`func (o *SetCalculatedMetricRequest) GetFormula() string`

GetFormula returns the Formula field if non-nil, zero value otherwise.

### GetFormulaOk

`func (o *SetCalculatedMetricRequest) GetFormulaOk() (*string, bool)`

GetFormulaOk returns a tuple with the Formula field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormula

`func (o *SetCalculatedMetricRequest) SetFormula(v string)`

SetFormula sets Formula field to given value.

### HasFormula

`func (o *SetCalculatedMetricRequest) HasFormula() bool`

HasFormula returns a boolean if a field has been set.

### GetComponents

`func (o *SetCalculatedMetricRequest) GetComponents() []SetCalculatedMetricRequestComponentsInner`

GetComponents returns the Components field if non-nil, zero value otherwise.

### GetComponentsOk

`func (o *SetCalculatedMetricRequest) GetComponentsOk() (*[]SetCalculatedMetricRequestComponentsInner, bool)`

GetComponentsOk returns a tuple with the Components field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComponents

`func (o *SetCalculatedMetricRequest) SetComponents(v []SetCalculatedMetricRequestComponentsInner)`

SetComponents sets Components field to given value.

### HasComponents

`func (o *SetCalculatedMetricRequest) HasComponents() bool`

HasComponents returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


