# Page

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] [readonly] 
**Name** | Pointer to **string** |  | [optional] 
**Description** | Pointer to **string** |  | [optional] 
**UrlSlug** | Pointer to **string** |  | [optional] 
**Enabled** | Pointer to **bool** |  | [optional] 
**Labels** | Pointer to [**[]SetPageRequestLabelsInner**](SetPageRequestLabelsInner.md) |  | [optional] 
**Revision** | Pointer to **int64** |  | [optional] [readonly] 
**Status** | Pointer to [**PageRevisionStatus**](PageRevisionStatus.md) |  | [optional] 
**UpdatedAt** | Pointer to **time.Time** | When this revision was written. | [optional] [readonly] 
**UpdatedBy** | Pointer to **string** | Username of whoever wrote this revision. | [optional] [readonly] 
**Variables** | Pointer to **interface{}** | Page variables (a JSON object), e.g. the line a page is scoped to. Null when unset. | [optional] 
**Config** | Pointer to **interface{}** | Page-level settings (a JSON object), e.g. &#x60;{\&quot;canvas\&quot;:{\&quot;width\&quot;:1920,\&quot;height\&quot;:1080,\&quot;fontBase\&quot;:16}}&#x60;. Null when unset. | [optional] 
**Components** | Pointer to [**[]PageComponent**](PageComponent.md) |  | [optional] 

## Methods

### NewPage

`func NewPage() *Page`

NewPage instantiates a new Page object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageWithDefaults

`func NewPageWithDefaults() *Page`

NewPageWithDefaults instantiates a new Page object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Page) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Page) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Page) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *Page) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *Page) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *Page) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *Page) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *Page) HasName() bool`

HasName returns a boolean if a field has been set.

### GetDescription

`func (o *Page) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *Page) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *Page) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *Page) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetUrlSlug

`func (o *Page) GetUrlSlug() string`

GetUrlSlug returns the UrlSlug field if non-nil, zero value otherwise.

### GetUrlSlugOk

`func (o *Page) GetUrlSlugOk() (*string, bool)`

GetUrlSlugOk returns a tuple with the UrlSlug field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrlSlug

`func (o *Page) SetUrlSlug(v string)`

SetUrlSlug sets UrlSlug field to given value.

### HasUrlSlug

`func (o *Page) HasUrlSlug() bool`

HasUrlSlug returns a boolean if a field has been set.

### GetEnabled

`func (o *Page) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *Page) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *Page) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *Page) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetLabels

`func (o *Page) GetLabels() []SetPageRequestLabelsInner`

GetLabels returns the Labels field if non-nil, zero value otherwise.

### GetLabelsOk

`func (o *Page) GetLabelsOk() (*[]SetPageRequestLabelsInner, bool)`

GetLabelsOk returns a tuple with the Labels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabels

`func (o *Page) SetLabels(v []SetPageRequestLabelsInner)`

SetLabels sets Labels field to given value.

### HasLabels

`func (o *Page) HasLabels() bool`

HasLabels returns a boolean if a field has been set.

### GetRevision

`func (o *Page) GetRevision() int64`

GetRevision returns the Revision field if non-nil, zero value otherwise.

### GetRevisionOk

`func (o *Page) GetRevisionOk() (*int64, bool)`

GetRevisionOk returns a tuple with the Revision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRevision

`func (o *Page) SetRevision(v int64)`

SetRevision sets Revision field to given value.

### HasRevision

`func (o *Page) HasRevision() bool`

HasRevision returns a boolean if a field has been set.

### GetStatus

`func (o *Page) GetStatus() PageRevisionStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *Page) GetStatusOk() (*PageRevisionStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *Page) SetStatus(v PageRevisionStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *Page) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *Page) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *Page) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *Page) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *Page) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetUpdatedBy

`func (o *Page) GetUpdatedBy() string`

GetUpdatedBy returns the UpdatedBy field if non-nil, zero value otherwise.

### GetUpdatedByOk

`func (o *Page) GetUpdatedByOk() (*string, bool)`

GetUpdatedByOk returns a tuple with the UpdatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedBy

`func (o *Page) SetUpdatedBy(v string)`

SetUpdatedBy sets UpdatedBy field to given value.

### HasUpdatedBy

`func (o *Page) HasUpdatedBy() bool`

HasUpdatedBy returns a boolean if a field has been set.

### GetVariables

`func (o *Page) GetVariables() interface{}`

GetVariables returns the Variables field if non-nil, zero value otherwise.

### GetVariablesOk

`func (o *Page) GetVariablesOk() (*interface{}, bool)`

GetVariablesOk returns a tuple with the Variables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVariables

`func (o *Page) SetVariables(v interface{})`

SetVariables sets Variables field to given value.

### HasVariables

`func (o *Page) HasVariables() bool`

HasVariables returns a boolean if a field has been set.

### SetVariablesNil

`func (o *Page) SetVariablesNil(b bool)`

 SetVariablesNil sets the value for Variables to be an explicit nil

### UnsetVariables
`func (o *Page) UnsetVariables()`

UnsetVariables ensures that no value is present for Variables, not even an explicit nil
### GetConfig

`func (o *Page) GetConfig() interface{}`

GetConfig returns the Config field if non-nil, zero value otherwise.

### GetConfigOk

`func (o *Page) GetConfigOk() (*interface{}, bool)`

GetConfigOk returns a tuple with the Config field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfig

`func (o *Page) SetConfig(v interface{})`

SetConfig sets Config field to given value.

### HasConfig

`func (o *Page) HasConfig() bool`

HasConfig returns a boolean if a field has been set.

### SetConfigNil

`func (o *Page) SetConfigNil(b bool)`

 SetConfigNil sets the value for Config to be an explicit nil

### UnsetConfig
`func (o *Page) UnsetConfig()`

UnsetConfig ensures that no value is present for Config, not even an explicit nil
### GetComponents

`func (o *Page) GetComponents() []PageComponent`

GetComponents returns the Components field if non-nil, zero value otherwise.

### GetComponentsOk

`func (o *Page) GetComponentsOk() (*[]PageComponent, bool)`

GetComponentsOk returns a tuple with the Components field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComponents

`func (o *Page) SetComponents(v []PageComponent)`

SetComponents sets Components field to given value.

### HasComponents

`func (o *Page) HasComponents() bool`

HasComponents returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


