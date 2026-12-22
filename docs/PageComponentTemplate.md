# PageComponentTemplate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**Description** | Pointer to **string** |  | [optional] 
**Global** | Pointer to **bool** | True for Oden&#39;s templates shared with every organization. Set on create (Oden admins only); cannot be changed on update. | [optional] 
**Config** | Pointer to **interface{}** | The template body, a JSON object, normally &#x60;{\&quot;root_id\&quot;, \&quot;components\&quot;}&#x60;. | [optional] 
**Revision** | Pointer to **int64** |  | [optional] [readonly] 
**UpdatedAt** | Pointer to **time.Time** |  | [optional] [readonly] 
**UpdatedBy** | Pointer to **string** |  | [optional] [readonly] 

## Methods

### NewPageComponentTemplate

`func NewPageComponentTemplate() *PageComponentTemplate`

NewPageComponentTemplate instantiates a new PageComponentTemplate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageComponentTemplateWithDefaults

`func NewPageComponentTemplateWithDefaults() *PageComponentTemplate`

NewPageComponentTemplateWithDefaults instantiates a new PageComponentTemplate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *PageComponentTemplate) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *PageComponentTemplate) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *PageComponentTemplate) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *PageComponentTemplate) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *PageComponentTemplate) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *PageComponentTemplate) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *PageComponentTemplate) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *PageComponentTemplate) HasName() bool`

HasName returns a boolean if a field has been set.

### GetDescription

`func (o *PageComponentTemplate) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *PageComponentTemplate) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *PageComponentTemplate) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *PageComponentTemplate) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetGlobal

`func (o *PageComponentTemplate) GetGlobal() bool`

GetGlobal returns the Global field if non-nil, zero value otherwise.

### GetGlobalOk

`func (o *PageComponentTemplate) GetGlobalOk() (*bool, bool)`

GetGlobalOk returns a tuple with the Global field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGlobal

`func (o *PageComponentTemplate) SetGlobal(v bool)`

SetGlobal sets Global field to given value.

### HasGlobal

`func (o *PageComponentTemplate) HasGlobal() bool`

HasGlobal returns a boolean if a field has been set.

### GetConfig

`func (o *PageComponentTemplate) GetConfig() interface{}`

GetConfig returns the Config field if non-nil, zero value otherwise.

### GetConfigOk

`func (o *PageComponentTemplate) GetConfigOk() (*interface{}, bool)`

GetConfigOk returns a tuple with the Config field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfig

`func (o *PageComponentTemplate) SetConfig(v interface{})`

SetConfig sets Config field to given value.

### HasConfig

`func (o *PageComponentTemplate) HasConfig() bool`

HasConfig returns a boolean if a field has been set.

### SetConfigNil

`func (o *PageComponentTemplate) SetConfigNil(b bool)`

 SetConfigNil sets the value for Config to be an explicit nil

### UnsetConfig
`func (o *PageComponentTemplate) UnsetConfig()`

UnsetConfig ensures that no value is present for Config, not even an explicit nil
### GetRevision

`func (o *PageComponentTemplate) GetRevision() int64`

GetRevision returns the Revision field if non-nil, zero value otherwise.

### GetRevisionOk

`func (o *PageComponentTemplate) GetRevisionOk() (*int64, bool)`

GetRevisionOk returns a tuple with the Revision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRevision

`func (o *PageComponentTemplate) SetRevision(v int64)`

SetRevision sets Revision field to given value.

### HasRevision

`func (o *PageComponentTemplate) HasRevision() bool`

HasRevision returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *PageComponentTemplate) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *PageComponentTemplate) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *PageComponentTemplate) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *PageComponentTemplate) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetUpdatedBy

`func (o *PageComponentTemplate) GetUpdatedBy() string`

GetUpdatedBy returns the UpdatedBy field if non-nil, zero value otherwise.

### GetUpdatedByOk

`func (o *PageComponentTemplate) GetUpdatedByOk() (*string, bool)`

GetUpdatedByOk returns a tuple with the UpdatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedBy

`func (o *PageComponentTemplate) SetUpdatedBy(v string)`

SetUpdatedBy sets UpdatedBy field to given value.

### HasUpdatedBy

`func (o *PageComponentTemplate) HasUpdatedBy() bool`

HasUpdatedBy returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


