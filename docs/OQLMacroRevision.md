# OQLMacroRevision

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**Revision** | Pointer to **int64** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**Expansion** | Pointer to **string** |  | [optional] 
**Description** | Pointer to **string** |  | [optional] 
**Variables** | Pointer to **interface{}** |  | [optional] 
**Returns** | Pointer to **interface{}** |  | [optional] 
**UpdateFrequency** | Pointer to **interface{}** |  | [optional] 
**Global** | Pointer to **bool** |  | [optional] 
**ForgeEnabled** | Pointer to **bool** |  | [optional] 
**ValidFrom** | Pointer to **time.Time** | When this revision took effect. | [optional] 
**ValidTo** | Pointer to **time.Time** | When this revision was superseded or the macro deleted; absent on the current revision. | [optional] 
**Deleted** | Pointer to **bool** | True on the revision that records the macro&#39;s deletion. | [optional] 
**UpdatedBy** | Pointer to **string** | Username of whoever wrote this revision, when known. | [optional] 

## Methods

### NewOQLMacroRevision

`func NewOQLMacroRevision() *OQLMacroRevision`

NewOQLMacroRevision instantiates a new OQLMacroRevision object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOQLMacroRevisionWithDefaults

`func NewOQLMacroRevisionWithDefaults() *OQLMacroRevision`

NewOQLMacroRevisionWithDefaults instantiates a new OQLMacroRevision object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *OQLMacroRevision) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OQLMacroRevision) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OQLMacroRevision) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *OQLMacroRevision) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRevision

`func (o *OQLMacroRevision) GetRevision() int64`

GetRevision returns the Revision field if non-nil, zero value otherwise.

### GetRevisionOk

`func (o *OQLMacroRevision) GetRevisionOk() (*int64, bool)`

GetRevisionOk returns a tuple with the Revision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRevision

`func (o *OQLMacroRevision) SetRevision(v int64)`

SetRevision sets Revision field to given value.

### HasRevision

`func (o *OQLMacroRevision) HasRevision() bool`

HasRevision returns a boolean if a field has been set.

### GetName

`func (o *OQLMacroRevision) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OQLMacroRevision) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OQLMacroRevision) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *OQLMacroRevision) HasName() bool`

HasName returns a boolean if a field has been set.

### GetExpansion

`func (o *OQLMacroRevision) GetExpansion() string`

GetExpansion returns the Expansion field if non-nil, zero value otherwise.

### GetExpansionOk

`func (o *OQLMacroRevision) GetExpansionOk() (*string, bool)`

GetExpansionOk returns a tuple with the Expansion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpansion

`func (o *OQLMacroRevision) SetExpansion(v string)`

SetExpansion sets Expansion field to given value.

### HasExpansion

`func (o *OQLMacroRevision) HasExpansion() bool`

HasExpansion returns a boolean if a field has been set.

### GetDescription

`func (o *OQLMacroRevision) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *OQLMacroRevision) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *OQLMacroRevision) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *OQLMacroRevision) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetVariables

`func (o *OQLMacroRevision) GetVariables() interface{}`

GetVariables returns the Variables field if non-nil, zero value otherwise.

### GetVariablesOk

`func (o *OQLMacroRevision) GetVariablesOk() (*interface{}, bool)`

GetVariablesOk returns a tuple with the Variables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVariables

`func (o *OQLMacroRevision) SetVariables(v interface{})`

SetVariables sets Variables field to given value.

### HasVariables

`func (o *OQLMacroRevision) HasVariables() bool`

HasVariables returns a boolean if a field has been set.

### SetVariablesNil

`func (o *OQLMacroRevision) SetVariablesNil(b bool)`

 SetVariablesNil sets the value for Variables to be an explicit nil

### UnsetVariables
`func (o *OQLMacroRevision) UnsetVariables()`

UnsetVariables ensures that no value is present for Variables, not even an explicit nil
### GetReturns

`func (o *OQLMacroRevision) GetReturns() interface{}`

GetReturns returns the Returns field if non-nil, zero value otherwise.

### GetReturnsOk

`func (o *OQLMacroRevision) GetReturnsOk() (*interface{}, bool)`

GetReturnsOk returns a tuple with the Returns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReturns

`func (o *OQLMacroRevision) SetReturns(v interface{})`

SetReturns sets Returns field to given value.

### HasReturns

`func (o *OQLMacroRevision) HasReturns() bool`

HasReturns returns a boolean if a field has been set.

### SetReturnsNil

`func (o *OQLMacroRevision) SetReturnsNil(b bool)`

 SetReturnsNil sets the value for Returns to be an explicit nil

### UnsetReturns
`func (o *OQLMacroRevision) UnsetReturns()`

UnsetReturns ensures that no value is present for Returns, not even an explicit nil
### GetUpdateFrequency

`func (o *OQLMacroRevision) GetUpdateFrequency() interface{}`

GetUpdateFrequency returns the UpdateFrequency field if non-nil, zero value otherwise.

### GetUpdateFrequencyOk

`func (o *OQLMacroRevision) GetUpdateFrequencyOk() (*interface{}, bool)`

GetUpdateFrequencyOk returns a tuple with the UpdateFrequency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdateFrequency

`func (o *OQLMacroRevision) SetUpdateFrequency(v interface{})`

SetUpdateFrequency sets UpdateFrequency field to given value.

### HasUpdateFrequency

`func (o *OQLMacroRevision) HasUpdateFrequency() bool`

HasUpdateFrequency returns a boolean if a field has been set.

### SetUpdateFrequencyNil

`func (o *OQLMacroRevision) SetUpdateFrequencyNil(b bool)`

 SetUpdateFrequencyNil sets the value for UpdateFrequency to be an explicit nil

### UnsetUpdateFrequency
`func (o *OQLMacroRevision) UnsetUpdateFrequency()`

UnsetUpdateFrequency ensures that no value is present for UpdateFrequency, not even an explicit nil
### GetGlobal

`func (o *OQLMacroRevision) GetGlobal() bool`

GetGlobal returns the Global field if non-nil, zero value otherwise.

### GetGlobalOk

`func (o *OQLMacroRevision) GetGlobalOk() (*bool, bool)`

GetGlobalOk returns a tuple with the Global field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGlobal

`func (o *OQLMacroRevision) SetGlobal(v bool)`

SetGlobal sets Global field to given value.

### HasGlobal

`func (o *OQLMacroRevision) HasGlobal() bool`

HasGlobal returns a boolean if a field has been set.

### GetForgeEnabled

`func (o *OQLMacroRevision) GetForgeEnabled() bool`

GetForgeEnabled returns the ForgeEnabled field if non-nil, zero value otherwise.

### GetForgeEnabledOk

`func (o *OQLMacroRevision) GetForgeEnabledOk() (*bool, bool)`

GetForgeEnabledOk returns a tuple with the ForgeEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetForgeEnabled

`func (o *OQLMacroRevision) SetForgeEnabled(v bool)`

SetForgeEnabled sets ForgeEnabled field to given value.

### HasForgeEnabled

`func (o *OQLMacroRevision) HasForgeEnabled() bool`

HasForgeEnabled returns a boolean if a field has been set.

### GetValidFrom

`func (o *OQLMacroRevision) GetValidFrom() time.Time`

GetValidFrom returns the ValidFrom field if non-nil, zero value otherwise.

### GetValidFromOk

`func (o *OQLMacroRevision) GetValidFromOk() (*time.Time, bool)`

GetValidFromOk returns a tuple with the ValidFrom field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValidFrom

`func (o *OQLMacroRevision) SetValidFrom(v time.Time)`

SetValidFrom sets ValidFrom field to given value.

### HasValidFrom

`func (o *OQLMacroRevision) HasValidFrom() bool`

HasValidFrom returns a boolean if a field has been set.

### GetValidTo

`func (o *OQLMacroRevision) GetValidTo() time.Time`

GetValidTo returns the ValidTo field if non-nil, zero value otherwise.

### GetValidToOk

`func (o *OQLMacroRevision) GetValidToOk() (*time.Time, bool)`

GetValidToOk returns a tuple with the ValidTo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValidTo

`func (o *OQLMacroRevision) SetValidTo(v time.Time)`

SetValidTo sets ValidTo field to given value.

### HasValidTo

`func (o *OQLMacroRevision) HasValidTo() bool`

HasValidTo returns a boolean if a field has been set.

### GetDeleted

`func (o *OQLMacroRevision) GetDeleted() bool`

GetDeleted returns the Deleted field if non-nil, zero value otherwise.

### GetDeletedOk

`func (o *OQLMacroRevision) GetDeletedOk() (*bool, bool)`

GetDeletedOk returns a tuple with the Deleted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeleted

`func (o *OQLMacroRevision) SetDeleted(v bool)`

SetDeleted sets Deleted field to given value.

### HasDeleted

`func (o *OQLMacroRevision) HasDeleted() bool`

HasDeleted returns a boolean if a field has been set.

### GetUpdatedBy

`func (o *OQLMacroRevision) GetUpdatedBy() string`

GetUpdatedBy returns the UpdatedBy field if non-nil, zero value otherwise.

### GetUpdatedByOk

`func (o *OQLMacroRevision) GetUpdatedByOk() (*string, bool)`

GetUpdatedByOk returns a tuple with the UpdatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedBy

`func (o *OQLMacroRevision) SetUpdatedBy(v string)`

SetUpdatedBy sets UpdatedBy field to given value.

### HasUpdatedBy

`func (o *OQLMacroRevision) HasUpdatedBy() bool`

HasUpdatedBy returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


