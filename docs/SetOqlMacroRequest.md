# SetOqlMacroRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The macro to update. Omit to create. | [optional] 
**Name** | Pointer to **string** | The macro&#39;s call signature, e.g. &#x60;line_oee($line_id, $start, $end)&#x60;. Required on create. | [optional] 
**Expansion** | Pointer to **string** | The OQL body, with &#x60;$variable&#x60; placeholders. Required on create. | [optional] 
**Description** | Pointer to **string** | Human-readable description. On update, &#x60;\&quot;\&quot;&#x60; clears it. | [optional] 
**Variables** | Pointer to **interface{}** | Variable definitions, a JSON object. On update, &#x60;null&#x60; clears them. | [optional] 
**Returns** | Pointer to **interface{}** | Return column schema; setting it makes the macro usable as a Page Builder dataset, e.g. &#x60;[{\&quot;name\&quot;: \&quot;value\&quot;, \&quot;type\&quot;: \&quot;number\&quot;, \&quot;index\&quot;: 0}]&#x60;. On update, &#x60;null&#x60; clears it.  | [optional] 
**UpdateFrequency** | Pointer to **interface{}** | Polling interval configuration, a JSON object. On update, &#x60;null&#x60; clears it. | [optional] 
**ForgeEnabled** | Pointer to **bool** | Whether Forge may use the macro. Oden admins only. | [optional] 
**Global** | Pointer to **bool** | Create only: true creates a global macro shared by every organization instead of one in your organization. Oden admins only. Ignored on update; a macro&#39;s owner never changes.  | [optional] 

## Methods

### NewSetOqlMacroRequest

`func NewSetOqlMacroRequest() *SetOqlMacroRequest`

NewSetOqlMacroRequest instantiates a new SetOqlMacroRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSetOqlMacroRequestWithDefaults

`func NewSetOqlMacroRequestWithDefaults() *SetOqlMacroRequest`

NewSetOqlMacroRequestWithDefaults instantiates a new SetOqlMacroRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SetOqlMacroRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SetOqlMacroRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SetOqlMacroRequest) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SetOqlMacroRequest) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *SetOqlMacroRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SetOqlMacroRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SetOqlMacroRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SetOqlMacroRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### GetExpansion

`func (o *SetOqlMacroRequest) GetExpansion() string`

GetExpansion returns the Expansion field if non-nil, zero value otherwise.

### GetExpansionOk

`func (o *SetOqlMacroRequest) GetExpansionOk() (*string, bool)`

GetExpansionOk returns a tuple with the Expansion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpansion

`func (o *SetOqlMacroRequest) SetExpansion(v string)`

SetExpansion sets Expansion field to given value.

### HasExpansion

`func (o *SetOqlMacroRequest) HasExpansion() bool`

HasExpansion returns a boolean if a field has been set.

### GetDescription

`func (o *SetOqlMacroRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *SetOqlMacroRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *SetOqlMacroRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *SetOqlMacroRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetVariables

`func (o *SetOqlMacroRequest) GetVariables() interface{}`

GetVariables returns the Variables field if non-nil, zero value otherwise.

### GetVariablesOk

`func (o *SetOqlMacroRequest) GetVariablesOk() (*interface{}, bool)`

GetVariablesOk returns a tuple with the Variables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVariables

`func (o *SetOqlMacroRequest) SetVariables(v interface{})`

SetVariables sets Variables field to given value.

### HasVariables

`func (o *SetOqlMacroRequest) HasVariables() bool`

HasVariables returns a boolean if a field has been set.

### SetVariablesNil

`func (o *SetOqlMacroRequest) SetVariablesNil(b bool)`

 SetVariablesNil sets the value for Variables to be an explicit nil

### UnsetVariables
`func (o *SetOqlMacroRequest) UnsetVariables()`

UnsetVariables ensures that no value is present for Variables, not even an explicit nil
### GetReturns

`func (o *SetOqlMacroRequest) GetReturns() interface{}`

GetReturns returns the Returns field if non-nil, zero value otherwise.

### GetReturnsOk

`func (o *SetOqlMacroRequest) GetReturnsOk() (*interface{}, bool)`

GetReturnsOk returns a tuple with the Returns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReturns

`func (o *SetOqlMacroRequest) SetReturns(v interface{})`

SetReturns sets Returns field to given value.

### HasReturns

`func (o *SetOqlMacroRequest) HasReturns() bool`

HasReturns returns a boolean if a field has been set.

### SetReturnsNil

`func (o *SetOqlMacroRequest) SetReturnsNil(b bool)`

 SetReturnsNil sets the value for Returns to be an explicit nil

### UnsetReturns
`func (o *SetOqlMacroRequest) UnsetReturns()`

UnsetReturns ensures that no value is present for Returns, not even an explicit nil
### GetUpdateFrequency

`func (o *SetOqlMacroRequest) GetUpdateFrequency() interface{}`

GetUpdateFrequency returns the UpdateFrequency field if non-nil, zero value otherwise.

### GetUpdateFrequencyOk

`func (o *SetOqlMacroRequest) GetUpdateFrequencyOk() (*interface{}, bool)`

GetUpdateFrequencyOk returns a tuple with the UpdateFrequency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdateFrequency

`func (o *SetOqlMacroRequest) SetUpdateFrequency(v interface{})`

SetUpdateFrequency sets UpdateFrequency field to given value.

### HasUpdateFrequency

`func (o *SetOqlMacroRequest) HasUpdateFrequency() bool`

HasUpdateFrequency returns a boolean if a field has been set.

### SetUpdateFrequencyNil

`func (o *SetOqlMacroRequest) SetUpdateFrequencyNil(b bool)`

 SetUpdateFrequencyNil sets the value for UpdateFrequency to be an explicit nil

### UnsetUpdateFrequency
`func (o *SetOqlMacroRequest) UnsetUpdateFrequency()`

UnsetUpdateFrequency ensures that no value is present for UpdateFrequency, not even an explicit nil
### GetForgeEnabled

`func (o *SetOqlMacroRequest) GetForgeEnabled() bool`

GetForgeEnabled returns the ForgeEnabled field if non-nil, zero value otherwise.

### GetForgeEnabledOk

`func (o *SetOqlMacroRequest) GetForgeEnabledOk() (*bool, bool)`

GetForgeEnabledOk returns a tuple with the ForgeEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetForgeEnabled

`func (o *SetOqlMacroRequest) SetForgeEnabled(v bool)`

SetForgeEnabled sets ForgeEnabled field to given value.

### HasForgeEnabled

`func (o *SetOqlMacroRequest) HasForgeEnabled() bool`

HasForgeEnabled returns a boolean if a field has been set.

### GetGlobal

`func (o *SetOqlMacroRequest) GetGlobal() bool`

GetGlobal returns the Global field if non-nil, zero value otherwise.

### GetGlobalOk

`func (o *SetOqlMacroRequest) GetGlobalOk() (*bool, bool)`

GetGlobalOk returns a tuple with the Global field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGlobal

`func (o *SetOqlMacroRequest) SetGlobal(v bool)`

SetGlobal sets Global field to given value.

### HasGlobal

`func (o *SetOqlMacroRequest) HasGlobal() bool`

HasGlobal returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


