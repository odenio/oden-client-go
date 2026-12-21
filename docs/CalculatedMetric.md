# CalculatedMetric

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**NumericId** | Pointer to **int32** |  | [optional] [readonly] 
**Name** | Pointer to **string** |  | [optional] 
**DisplayName** | Pointer to **NullableString** |  | [optional] 
**Description** | Pointer to **string** |  | [optional] 
**Visible** | Pointer to **bool** |  | [optional] 
**UseDeltasum** | Pointer to **bool** |  | [optional] 
**UnitId** | Pointer to **NullableInt32** |  | [optional] 
**DisplayDecimals** | Pointer to **NullableInt32** |  | [optional] 
**Formula** | Pointer to **string** |  | [optional] 
**Machine** | Pointer to [**SetCalculatedMetricRequestMachine**](SetCalculatedMetricRequestMachine.md) |  | [optional] 
**Line** | Pointer to [**Line**](Line.md) |  | [optional] 
**Components** | Pointer to [**[]SetCalculatedMetricRequestComponentsInner**](SetCalculatedMetricRequestComponentsInner.md) |  | [optional] 

## Methods

### NewCalculatedMetric

`func NewCalculatedMetric() *CalculatedMetric`

NewCalculatedMetric instantiates a new CalculatedMetric object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCalculatedMetricWithDefaults

`func NewCalculatedMetricWithDefaults() *CalculatedMetric`

NewCalculatedMetricWithDefaults instantiates a new CalculatedMetric object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *CalculatedMetric) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CalculatedMetric) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CalculatedMetric) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *CalculatedMetric) HasId() bool`

HasId returns a boolean if a field has been set.

### GetNumericId

`func (o *CalculatedMetric) GetNumericId() int32`

GetNumericId returns the NumericId field if non-nil, zero value otherwise.

### GetNumericIdOk

`func (o *CalculatedMetric) GetNumericIdOk() (*int32, bool)`

GetNumericIdOk returns a tuple with the NumericId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumericId

`func (o *CalculatedMetric) SetNumericId(v int32)`

SetNumericId sets NumericId field to given value.

### HasNumericId

`func (o *CalculatedMetric) HasNumericId() bool`

HasNumericId returns a boolean if a field has been set.

### GetName

`func (o *CalculatedMetric) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CalculatedMetric) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CalculatedMetric) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *CalculatedMetric) HasName() bool`

HasName returns a boolean if a field has been set.

### GetDisplayName

`func (o *CalculatedMetric) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *CalculatedMetric) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *CalculatedMetric) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *CalculatedMetric) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### SetDisplayNameNil

`func (o *CalculatedMetric) SetDisplayNameNil(b bool)`

 SetDisplayNameNil sets the value for DisplayName to be an explicit nil

### UnsetDisplayName
`func (o *CalculatedMetric) UnsetDisplayName()`

UnsetDisplayName ensures that no value is present for DisplayName, not even an explicit nil
### GetDescription

`func (o *CalculatedMetric) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *CalculatedMetric) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *CalculatedMetric) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *CalculatedMetric) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetVisible

`func (o *CalculatedMetric) GetVisible() bool`

GetVisible returns the Visible field if non-nil, zero value otherwise.

### GetVisibleOk

`func (o *CalculatedMetric) GetVisibleOk() (*bool, bool)`

GetVisibleOk returns a tuple with the Visible field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisible

`func (o *CalculatedMetric) SetVisible(v bool)`

SetVisible sets Visible field to given value.

### HasVisible

`func (o *CalculatedMetric) HasVisible() bool`

HasVisible returns a boolean if a field has been set.

### GetUseDeltasum

`func (o *CalculatedMetric) GetUseDeltasum() bool`

GetUseDeltasum returns the UseDeltasum field if non-nil, zero value otherwise.

### GetUseDeltasumOk

`func (o *CalculatedMetric) GetUseDeltasumOk() (*bool, bool)`

GetUseDeltasumOk returns a tuple with the UseDeltasum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUseDeltasum

`func (o *CalculatedMetric) SetUseDeltasum(v bool)`

SetUseDeltasum sets UseDeltasum field to given value.

### HasUseDeltasum

`func (o *CalculatedMetric) HasUseDeltasum() bool`

HasUseDeltasum returns a boolean if a field has been set.

### GetUnitId

`func (o *CalculatedMetric) GetUnitId() int32`

GetUnitId returns the UnitId field if non-nil, zero value otherwise.

### GetUnitIdOk

`func (o *CalculatedMetric) GetUnitIdOk() (*int32, bool)`

GetUnitIdOk returns a tuple with the UnitId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnitId

`func (o *CalculatedMetric) SetUnitId(v int32)`

SetUnitId sets UnitId field to given value.

### HasUnitId

`func (o *CalculatedMetric) HasUnitId() bool`

HasUnitId returns a boolean if a field has been set.

### SetUnitIdNil

`func (o *CalculatedMetric) SetUnitIdNil(b bool)`

 SetUnitIdNil sets the value for UnitId to be an explicit nil

### UnsetUnitId
`func (o *CalculatedMetric) UnsetUnitId()`

UnsetUnitId ensures that no value is present for UnitId, not even an explicit nil
### GetDisplayDecimals

`func (o *CalculatedMetric) GetDisplayDecimals() int32`

GetDisplayDecimals returns the DisplayDecimals field if non-nil, zero value otherwise.

### GetDisplayDecimalsOk

`func (o *CalculatedMetric) GetDisplayDecimalsOk() (*int32, bool)`

GetDisplayDecimalsOk returns a tuple with the DisplayDecimals field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayDecimals

`func (o *CalculatedMetric) SetDisplayDecimals(v int32)`

SetDisplayDecimals sets DisplayDecimals field to given value.

### HasDisplayDecimals

`func (o *CalculatedMetric) HasDisplayDecimals() bool`

HasDisplayDecimals returns a boolean if a field has been set.

### SetDisplayDecimalsNil

`func (o *CalculatedMetric) SetDisplayDecimalsNil(b bool)`

 SetDisplayDecimalsNil sets the value for DisplayDecimals to be an explicit nil

### UnsetDisplayDecimals
`func (o *CalculatedMetric) UnsetDisplayDecimals()`

UnsetDisplayDecimals ensures that no value is present for DisplayDecimals, not even an explicit nil
### GetFormula

`func (o *CalculatedMetric) GetFormula() string`

GetFormula returns the Formula field if non-nil, zero value otherwise.

### GetFormulaOk

`func (o *CalculatedMetric) GetFormulaOk() (*string, bool)`

GetFormulaOk returns a tuple with the Formula field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormula

`func (o *CalculatedMetric) SetFormula(v string)`

SetFormula sets Formula field to given value.

### HasFormula

`func (o *CalculatedMetric) HasFormula() bool`

HasFormula returns a boolean if a field has been set.

### GetMachine

`func (o *CalculatedMetric) GetMachine() SetCalculatedMetricRequestMachine`

GetMachine returns the Machine field if non-nil, zero value otherwise.

### GetMachineOk

`func (o *CalculatedMetric) GetMachineOk() (*SetCalculatedMetricRequestMachine, bool)`

GetMachineOk returns a tuple with the Machine field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMachine

`func (o *CalculatedMetric) SetMachine(v SetCalculatedMetricRequestMachine)`

SetMachine sets Machine field to given value.

### HasMachine

`func (o *CalculatedMetric) HasMachine() bool`

HasMachine returns a boolean if a field has been set.

### GetLine

`func (o *CalculatedMetric) GetLine() Line`

GetLine returns the Line field if non-nil, zero value otherwise.

### GetLineOk

`func (o *CalculatedMetric) GetLineOk() (*Line, bool)`

GetLineOk returns a tuple with the Line field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLine

`func (o *CalculatedMetric) SetLine(v Line)`

SetLine sets Line field to given value.

### HasLine

`func (o *CalculatedMetric) HasLine() bool`

HasLine returns a boolean if a field has been set.

### GetComponents

`func (o *CalculatedMetric) GetComponents() []SetCalculatedMetricRequestComponentsInner`

GetComponents returns the Components field if non-nil, zero value otherwise.

### GetComponentsOk

`func (o *CalculatedMetric) GetComponentsOk() (*[]SetCalculatedMetricRequestComponentsInner, bool)`

GetComponentsOk returns a tuple with the Components field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComponents

`func (o *CalculatedMetric) SetComponents(v []SetCalculatedMetricRequestComponentsInner)`

SetComponents sets Components field to given value.

### HasComponents

`func (o *CalculatedMetric) HasComponents() bool`

HasComponents returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


