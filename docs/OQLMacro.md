# OQLMacro

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The macro id; Page Builder components reference it as &#x60;datasetId&#x60;. | [optional] 
**Name** | Pointer to **string** | The macro&#39;s call signature, e.g. &#x60;line_oee($line_id, $start, $end)&#x60;. | [optional] 
**Expansion** | Pointer to **string** | The OQL body, with &#x60;$variable&#x60; placeholders. | [optional] 
**Description** | Pointer to **string** |  | [optional] 
**Variables** | Pointer to **interface{}** | Variable definitions (a JSON object), when set. | [optional] 
**Returns** | Pointer to **interface{}** | Return column schema (JSON), when set. Its presence makes the macro a Page Builder dataset. | [optional] 
**UpdateFrequency** | Pointer to **interface{}** | Polling interval configuration (JSON), when set. | [optional] 
**IsDataset** | Pointer to **bool** | True when the macro has a &#x60;returns&#x60; schema. | [optional] [readonly] 
**Global** | Pointer to **bool** | True for Oden&#39;s global macros, which have no organization and are shared by all organizations. | [optional] 
**ForgeEnabled** | Pointer to **bool** |  | [optional] 
**Revision** | Pointer to **int64** | The current revision number; every update increments it. | [optional] [readonly] 
**CreatedAt** | Pointer to **time.Time** |  | [optional] [readonly] 
**UpdatedAt** | Pointer to **time.Time** |  | [optional] [readonly] 
**UpdatedBy** | Pointer to **string** | Username of whoever wrote the current revision, when known. | [optional] [readonly] 

## Methods

### NewOQLMacro

`func NewOQLMacro() *OQLMacro`

NewOQLMacro instantiates a new OQLMacro object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOQLMacroWithDefaults

`func NewOQLMacroWithDefaults() *OQLMacro`

NewOQLMacroWithDefaults instantiates a new OQLMacro object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *OQLMacro) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OQLMacro) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OQLMacro) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *OQLMacro) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *OQLMacro) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OQLMacro) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OQLMacro) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *OQLMacro) HasName() bool`

HasName returns a boolean if a field has been set.

### GetExpansion

`func (o *OQLMacro) GetExpansion() string`

GetExpansion returns the Expansion field if non-nil, zero value otherwise.

### GetExpansionOk

`func (o *OQLMacro) GetExpansionOk() (*string, bool)`

GetExpansionOk returns a tuple with the Expansion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpansion

`func (o *OQLMacro) SetExpansion(v string)`

SetExpansion sets Expansion field to given value.

### HasExpansion

`func (o *OQLMacro) HasExpansion() bool`

HasExpansion returns a boolean if a field has been set.

### GetDescription

`func (o *OQLMacro) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *OQLMacro) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *OQLMacro) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *OQLMacro) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetVariables

`func (o *OQLMacro) GetVariables() interface{}`

GetVariables returns the Variables field if non-nil, zero value otherwise.

### GetVariablesOk

`func (o *OQLMacro) GetVariablesOk() (*interface{}, bool)`

GetVariablesOk returns a tuple with the Variables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVariables

`func (o *OQLMacro) SetVariables(v interface{})`

SetVariables sets Variables field to given value.

### HasVariables

`func (o *OQLMacro) HasVariables() bool`

HasVariables returns a boolean if a field has been set.

### SetVariablesNil

`func (o *OQLMacro) SetVariablesNil(b bool)`

 SetVariablesNil sets the value for Variables to be an explicit nil

### UnsetVariables
`func (o *OQLMacro) UnsetVariables()`

UnsetVariables ensures that no value is present for Variables, not even an explicit nil
### GetReturns

`func (o *OQLMacro) GetReturns() interface{}`

GetReturns returns the Returns field if non-nil, zero value otherwise.

### GetReturnsOk

`func (o *OQLMacro) GetReturnsOk() (*interface{}, bool)`

GetReturnsOk returns a tuple with the Returns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReturns

`func (o *OQLMacro) SetReturns(v interface{})`

SetReturns sets Returns field to given value.

### HasReturns

`func (o *OQLMacro) HasReturns() bool`

HasReturns returns a boolean if a field has been set.

### SetReturnsNil

`func (o *OQLMacro) SetReturnsNil(b bool)`

 SetReturnsNil sets the value for Returns to be an explicit nil

### UnsetReturns
`func (o *OQLMacro) UnsetReturns()`

UnsetReturns ensures that no value is present for Returns, not even an explicit nil
### GetUpdateFrequency

`func (o *OQLMacro) GetUpdateFrequency() interface{}`

GetUpdateFrequency returns the UpdateFrequency field if non-nil, zero value otherwise.

### GetUpdateFrequencyOk

`func (o *OQLMacro) GetUpdateFrequencyOk() (*interface{}, bool)`

GetUpdateFrequencyOk returns a tuple with the UpdateFrequency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdateFrequency

`func (o *OQLMacro) SetUpdateFrequency(v interface{})`

SetUpdateFrequency sets UpdateFrequency field to given value.

### HasUpdateFrequency

`func (o *OQLMacro) HasUpdateFrequency() bool`

HasUpdateFrequency returns a boolean if a field has been set.

### SetUpdateFrequencyNil

`func (o *OQLMacro) SetUpdateFrequencyNil(b bool)`

 SetUpdateFrequencyNil sets the value for UpdateFrequency to be an explicit nil

### UnsetUpdateFrequency
`func (o *OQLMacro) UnsetUpdateFrequency()`

UnsetUpdateFrequency ensures that no value is present for UpdateFrequency, not even an explicit nil
### GetIsDataset

`func (o *OQLMacro) GetIsDataset() bool`

GetIsDataset returns the IsDataset field if non-nil, zero value otherwise.

### GetIsDatasetOk

`func (o *OQLMacro) GetIsDatasetOk() (*bool, bool)`

GetIsDatasetOk returns a tuple with the IsDataset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDataset

`func (o *OQLMacro) SetIsDataset(v bool)`

SetIsDataset sets IsDataset field to given value.

### HasIsDataset

`func (o *OQLMacro) HasIsDataset() bool`

HasIsDataset returns a boolean if a field has been set.

### GetGlobal

`func (o *OQLMacro) GetGlobal() bool`

GetGlobal returns the Global field if non-nil, zero value otherwise.

### GetGlobalOk

`func (o *OQLMacro) GetGlobalOk() (*bool, bool)`

GetGlobalOk returns a tuple with the Global field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGlobal

`func (o *OQLMacro) SetGlobal(v bool)`

SetGlobal sets Global field to given value.

### HasGlobal

`func (o *OQLMacro) HasGlobal() bool`

HasGlobal returns a boolean if a field has been set.

### GetForgeEnabled

`func (o *OQLMacro) GetForgeEnabled() bool`

GetForgeEnabled returns the ForgeEnabled field if non-nil, zero value otherwise.

### GetForgeEnabledOk

`func (o *OQLMacro) GetForgeEnabledOk() (*bool, bool)`

GetForgeEnabledOk returns a tuple with the ForgeEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetForgeEnabled

`func (o *OQLMacro) SetForgeEnabled(v bool)`

SetForgeEnabled sets ForgeEnabled field to given value.

### HasForgeEnabled

`func (o *OQLMacro) HasForgeEnabled() bool`

HasForgeEnabled returns a boolean if a field has been set.

### GetRevision

`func (o *OQLMacro) GetRevision() int64`

GetRevision returns the Revision field if non-nil, zero value otherwise.

### GetRevisionOk

`func (o *OQLMacro) GetRevisionOk() (*int64, bool)`

GetRevisionOk returns a tuple with the Revision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRevision

`func (o *OQLMacro) SetRevision(v int64)`

SetRevision sets Revision field to given value.

### HasRevision

`func (o *OQLMacro) HasRevision() bool`

HasRevision returns a boolean if a field has been set.

### GetCreatedAt

`func (o *OQLMacro) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *OQLMacro) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *OQLMacro) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *OQLMacro) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *OQLMacro) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *OQLMacro) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *OQLMacro) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *OQLMacro) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetUpdatedBy

`func (o *OQLMacro) GetUpdatedBy() string`

GetUpdatedBy returns the UpdatedBy field if non-nil, zero value otherwise.

### GetUpdatedByOk

`func (o *OQLMacro) GetUpdatedByOk() (*string, bool)`

GetUpdatedByOk returns a tuple with the UpdatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedBy

`func (o *OQLMacro) SetUpdatedBy(v string)`

SetUpdatedBy sets UpdatedBy field to given value.

### HasUpdatedBy

`func (o *OQLMacro) HasUpdatedBy() bool`

HasUpdatedBy returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


