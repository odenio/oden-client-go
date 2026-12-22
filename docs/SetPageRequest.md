# SetPageRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**Description** | Pointer to **string** | Send an empty string to clear. | [optional] 
**UrlSlug** | Pointer to **string** | The page&#39;s URL path segment, unique within your organization. | [optional] 
**Enabled** | Pointer to **bool** |  | [optional] [default to true]
**Labels** | Pointer to [**[]SetPageRequestLabelsInner**](SetPageRequestLabelsInner.md) | Replaces the page&#39;s labels. Send an empty list to clear. | [optional] 
**Variables** | Pointer to **interface{}** | Page variables (a JSON object). Replaces the current value. | [optional] 
**Config** | Pointer to **interface{}** | Page-level settings (a JSON object). Replaces the current value. | [optional] 
**Components** | Pointer to [**[]SetPageRequestComponentsInner**](SetPageRequestComponentsInner.md) | The whole component tree. Omit to keep the current tree. | [optional] 
**AsDraft** | Pointer to **bool** | Save as an unpublished draft (update only). | [optional] [default to false]
**ExpectedRevision** | Pointer to **int64** | Refuse the write with 409 unless the page&#39;s latest revision is this number (update only). | [optional] 

## Methods

### NewSetPageRequest

`func NewSetPageRequest() *SetPageRequest`

NewSetPageRequest instantiates a new SetPageRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSetPageRequestWithDefaults

`func NewSetPageRequestWithDefaults() *SetPageRequest`

NewSetPageRequestWithDefaults instantiates a new SetPageRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SetPageRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SetPageRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SetPageRequest) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SetPageRequest) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *SetPageRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SetPageRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SetPageRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SetPageRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### GetDescription

`func (o *SetPageRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *SetPageRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *SetPageRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *SetPageRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetUrlSlug

`func (o *SetPageRequest) GetUrlSlug() string`

GetUrlSlug returns the UrlSlug field if non-nil, zero value otherwise.

### GetUrlSlugOk

`func (o *SetPageRequest) GetUrlSlugOk() (*string, bool)`

GetUrlSlugOk returns a tuple with the UrlSlug field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrlSlug

`func (o *SetPageRequest) SetUrlSlug(v string)`

SetUrlSlug sets UrlSlug field to given value.

### HasUrlSlug

`func (o *SetPageRequest) HasUrlSlug() bool`

HasUrlSlug returns a boolean if a field has been set.

### GetEnabled

`func (o *SetPageRequest) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *SetPageRequest) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *SetPageRequest) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *SetPageRequest) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetLabels

`func (o *SetPageRequest) GetLabels() []SetPageRequestLabelsInner`

GetLabels returns the Labels field if non-nil, zero value otherwise.

### GetLabelsOk

`func (o *SetPageRequest) GetLabelsOk() (*[]SetPageRequestLabelsInner, bool)`

GetLabelsOk returns a tuple with the Labels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabels

`func (o *SetPageRequest) SetLabels(v []SetPageRequestLabelsInner)`

SetLabels sets Labels field to given value.

### HasLabels

`func (o *SetPageRequest) HasLabels() bool`

HasLabels returns a boolean if a field has been set.

### GetVariables

`func (o *SetPageRequest) GetVariables() interface{}`

GetVariables returns the Variables field if non-nil, zero value otherwise.

### GetVariablesOk

`func (o *SetPageRequest) GetVariablesOk() (*interface{}, bool)`

GetVariablesOk returns a tuple with the Variables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVariables

`func (o *SetPageRequest) SetVariables(v interface{})`

SetVariables sets Variables field to given value.

### HasVariables

`func (o *SetPageRequest) HasVariables() bool`

HasVariables returns a boolean if a field has been set.

### SetVariablesNil

`func (o *SetPageRequest) SetVariablesNil(b bool)`

 SetVariablesNil sets the value for Variables to be an explicit nil

### UnsetVariables
`func (o *SetPageRequest) UnsetVariables()`

UnsetVariables ensures that no value is present for Variables, not even an explicit nil
### GetConfig

`func (o *SetPageRequest) GetConfig() interface{}`

GetConfig returns the Config field if non-nil, zero value otherwise.

### GetConfigOk

`func (o *SetPageRequest) GetConfigOk() (*interface{}, bool)`

GetConfigOk returns a tuple with the Config field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfig

`func (o *SetPageRequest) SetConfig(v interface{})`

SetConfig sets Config field to given value.

### HasConfig

`func (o *SetPageRequest) HasConfig() bool`

HasConfig returns a boolean if a field has been set.

### SetConfigNil

`func (o *SetPageRequest) SetConfigNil(b bool)`

 SetConfigNil sets the value for Config to be an explicit nil

### UnsetConfig
`func (o *SetPageRequest) UnsetConfig()`

UnsetConfig ensures that no value is present for Config, not even an explicit nil
### GetComponents

`func (o *SetPageRequest) GetComponents() []SetPageRequestComponentsInner`

GetComponents returns the Components field if non-nil, zero value otherwise.

### GetComponentsOk

`func (o *SetPageRequest) GetComponentsOk() (*[]SetPageRequestComponentsInner, bool)`

GetComponentsOk returns a tuple with the Components field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComponents

`func (o *SetPageRequest) SetComponents(v []SetPageRequestComponentsInner)`

SetComponents sets Components field to given value.

### HasComponents

`func (o *SetPageRequest) HasComponents() bool`

HasComponents returns a boolean if a field has been set.

### GetAsDraft

`func (o *SetPageRequest) GetAsDraft() bool`

GetAsDraft returns the AsDraft field if non-nil, zero value otherwise.

### GetAsDraftOk

`func (o *SetPageRequest) GetAsDraftOk() (*bool, bool)`

GetAsDraftOk returns a tuple with the AsDraft field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAsDraft

`func (o *SetPageRequest) SetAsDraft(v bool)`

SetAsDraft sets AsDraft field to given value.

### HasAsDraft

`func (o *SetPageRequest) HasAsDraft() bool`

HasAsDraft returns a boolean if a field has been set.

### GetExpectedRevision

`func (o *SetPageRequest) GetExpectedRevision() int64`

GetExpectedRevision returns the ExpectedRevision field if non-nil, zero value otherwise.

### GetExpectedRevisionOk

`func (o *SetPageRequest) GetExpectedRevisionOk() (*int64, bool)`

GetExpectedRevisionOk returns a tuple with the ExpectedRevision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpectedRevision

`func (o *SetPageRequest) SetExpectedRevision(v int64)`

SetExpectedRevision sets ExpectedRevision field to given value.

### HasExpectedRevision

`func (o *SetPageRequest) HasExpectedRevision() bool`

HasExpectedRevision returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


