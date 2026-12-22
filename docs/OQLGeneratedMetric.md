# OQLGeneratedMetric

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** | The published metric name, &#x60;display_name&#x60; in snake_case. | [optional] [readonly] 
**DisplayName** | Pointer to **string** |  | [optional] 
**Description** | Pointer to **NullableString** |  | [optional] 
**Label** | Pointer to **NullableString** |  | [optional] 
**Enabled** | Pointer to **bool** |  | [optional] 
**Line** | Pointer to [**Line**](Line.md) | The line of &#x60;machine_id&#x60;, where the metric is published. | [optional] [readonly] 
**MachineId** | Pointer to **string** |  | [optional] 
**MacroId** | Pointer to **string** |  | [optional] 
**Variables** | Pointer to **map[string]string** |  | [optional] 
**ColumnConfig** | Pointer to **map[string]string** |  | [optional] 
**Schedule** | Pointer to **string** |  | [optional] 
**UseDeltasum** | Pointer to **bool** |  | [optional] 
**DisplayDecimals** | Pointer to **NullableInt32** |  | [optional] 
**UnitId** | Pointer to **NullableInt32** |  | [optional] 

## Methods

### NewOQLGeneratedMetric

`func NewOQLGeneratedMetric() *OQLGeneratedMetric`

NewOQLGeneratedMetric instantiates a new OQLGeneratedMetric object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOQLGeneratedMetricWithDefaults

`func NewOQLGeneratedMetricWithDefaults() *OQLGeneratedMetric`

NewOQLGeneratedMetricWithDefaults instantiates a new OQLGeneratedMetric object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *OQLGeneratedMetric) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OQLGeneratedMetric) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OQLGeneratedMetric) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *OQLGeneratedMetric) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *OQLGeneratedMetric) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OQLGeneratedMetric) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OQLGeneratedMetric) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *OQLGeneratedMetric) HasName() bool`

HasName returns a boolean if a field has been set.

### GetDisplayName

`func (o *OQLGeneratedMetric) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *OQLGeneratedMetric) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *OQLGeneratedMetric) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *OQLGeneratedMetric) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetDescription

`func (o *OQLGeneratedMetric) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *OQLGeneratedMetric) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *OQLGeneratedMetric) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *OQLGeneratedMetric) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### SetDescriptionNil

`func (o *OQLGeneratedMetric) SetDescriptionNil(b bool)`

 SetDescriptionNil sets the value for Description to be an explicit nil

### UnsetDescription
`func (o *OQLGeneratedMetric) UnsetDescription()`

UnsetDescription ensures that no value is present for Description, not even an explicit nil
### GetLabel

`func (o *OQLGeneratedMetric) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *OQLGeneratedMetric) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *OQLGeneratedMetric) SetLabel(v string)`

SetLabel sets Label field to given value.

### HasLabel

`func (o *OQLGeneratedMetric) HasLabel() bool`

HasLabel returns a boolean if a field has been set.

### SetLabelNil

`func (o *OQLGeneratedMetric) SetLabelNil(b bool)`

 SetLabelNil sets the value for Label to be an explicit nil

### UnsetLabel
`func (o *OQLGeneratedMetric) UnsetLabel()`

UnsetLabel ensures that no value is present for Label, not even an explicit nil
### GetEnabled

`func (o *OQLGeneratedMetric) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *OQLGeneratedMetric) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *OQLGeneratedMetric) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *OQLGeneratedMetric) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetLine

`func (o *OQLGeneratedMetric) GetLine() Line`

GetLine returns the Line field if non-nil, zero value otherwise.

### GetLineOk

`func (o *OQLGeneratedMetric) GetLineOk() (*Line, bool)`

GetLineOk returns a tuple with the Line field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLine

`func (o *OQLGeneratedMetric) SetLine(v Line)`

SetLine sets Line field to given value.

### HasLine

`func (o *OQLGeneratedMetric) HasLine() bool`

HasLine returns a boolean if a field has been set.

### GetMachineId

`func (o *OQLGeneratedMetric) GetMachineId() string`

GetMachineId returns the MachineId field if non-nil, zero value otherwise.

### GetMachineIdOk

`func (o *OQLGeneratedMetric) GetMachineIdOk() (*string, bool)`

GetMachineIdOk returns a tuple with the MachineId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMachineId

`func (o *OQLGeneratedMetric) SetMachineId(v string)`

SetMachineId sets MachineId field to given value.

### HasMachineId

`func (o *OQLGeneratedMetric) HasMachineId() bool`

HasMachineId returns a boolean if a field has been set.

### GetMacroId

`func (o *OQLGeneratedMetric) GetMacroId() string`

GetMacroId returns the MacroId field if non-nil, zero value otherwise.

### GetMacroIdOk

`func (o *OQLGeneratedMetric) GetMacroIdOk() (*string, bool)`

GetMacroIdOk returns a tuple with the MacroId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMacroId

`func (o *OQLGeneratedMetric) SetMacroId(v string)`

SetMacroId sets MacroId field to given value.

### HasMacroId

`func (o *OQLGeneratedMetric) HasMacroId() bool`

HasMacroId returns a boolean if a field has been set.

### GetVariables

`func (o *OQLGeneratedMetric) GetVariables() map[string]string`

GetVariables returns the Variables field if non-nil, zero value otherwise.

### GetVariablesOk

`func (o *OQLGeneratedMetric) GetVariablesOk() (*map[string]string, bool)`

GetVariablesOk returns a tuple with the Variables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVariables

`func (o *OQLGeneratedMetric) SetVariables(v map[string]string)`

SetVariables sets Variables field to given value.

### HasVariables

`func (o *OQLGeneratedMetric) HasVariables() bool`

HasVariables returns a boolean if a field has been set.

### GetColumnConfig

`func (o *OQLGeneratedMetric) GetColumnConfig() map[string]string`

GetColumnConfig returns the ColumnConfig field if non-nil, zero value otherwise.

### GetColumnConfigOk

`func (o *OQLGeneratedMetric) GetColumnConfigOk() (*map[string]string, bool)`

GetColumnConfigOk returns a tuple with the ColumnConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColumnConfig

`func (o *OQLGeneratedMetric) SetColumnConfig(v map[string]string)`

SetColumnConfig sets ColumnConfig field to given value.

### HasColumnConfig

`func (o *OQLGeneratedMetric) HasColumnConfig() bool`

HasColumnConfig returns a boolean if a field has been set.

### GetSchedule

`func (o *OQLGeneratedMetric) GetSchedule() string`

GetSchedule returns the Schedule field if non-nil, zero value otherwise.

### GetScheduleOk

`func (o *OQLGeneratedMetric) GetScheduleOk() (*string, bool)`

GetScheduleOk returns a tuple with the Schedule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchedule

`func (o *OQLGeneratedMetric) SetSchedule(v string)`

SetSchedule sets Schedule field to given value.

### HasSchedule

`func (o *OQLGeneratedMetric) HasSchedule() bool`

HasSchedule returns a boolean if a field has been set.

### GetUseDeltasum

`func (o *OQLGeneratedMetric) GetUseDeltasum() bool`

GetUseDeltasum returns the UseDeltasum field if non-nil, zero value otherwise.

### GetUseDeltasumOk

`func (o *OQLGeneratedMetric) GetUseDeltasumOk() (*bool, bool)`

GetUseDeltasumOk returns a tuple with the UseDeltasum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUseDeltasum

`func (o *OQLGeneratedMetric) SetUseDeltasum(v bool)`

SetUseDeltasum sets UseDeltasum field to given value.

### HasUseDeltasum

`func (o *OQLGeneratedMetric) HasUseDeltasum() bool`

HasUseDeltasum returns a boolean if a field has been set.

### GetDisplayDecimals

`func (o *OQLGeneratedMetric) GetDisplayDecimals() int32`

GetDisplayDecimals returns the DisplayDecimals field if non-nil, zero value otherwise.

### GetDisplayDecimalsOk

`func (o *OQLGeneratedMetric) GetDisplayDecimalsOk() (*int32, bool)`

GetDisplayDecimalsOk returns a tuple with the DisplayDecimals field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayDecimals

`func (o *OQLGeneratedMetric) SetDisplayDecimals(v int32)`

SetDisplayDecimals sets DisplayDecimals field to given value.

### HasDisplayDecimals

`func (o *OQLGeneratedMetric) HasDisplayDecimals() bool`

HasDisplayDecimals returns a boolean if a field has been set.

### SetDisplayDecimalsNil

`func (o *OQLGeneratedMetric) SetDisplayDecimalsNil(b bool)`

 SetDisplayDecimalsNil sets the value for DisplayDecimals to be an explicit nil

### UnsetDisplayDecimals
`func (o *OQLGeneratedMetric) UnsetDisplayDecimals()`

UnsetDisplayDecimals ensures that no value is present for DisplayDecimals, not even an explicit nil
### GetUnitId

`func (o *OQLGeneratedMetric) GetUnitId() int32`

GetUnitId returns the UnitId field if non-nil, zero value otherwise.

### GetUnitIdOk

`func (o *OQLGeneratedMetric) GetUnitIdOk() (*int32, bool)`

GetUnitIdOk returns a tuple with the UnitId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnitId

`func (o *OQLGeneratedMetric) SetUnitId(v int32)`

SetUnitId sets UnitId field to given value.

### HasUnitId

`func (o *OQLGeneratedMetric) HasUnitId() bool`

HasUnitId returns a boolean if a field has been set.

### SetUnitIdNil

`func (o *OQLGeneratedMetric) SetUnitIdNil(b bool)`

 SetUnitIdNil sets the value for UnitId to be an explicit nil

### UnsetUnitId
`func (o *OQLGeneratedMetric) UnsetUnitId()`

UnsetUnitId ensures that no value is present for UnitId, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


