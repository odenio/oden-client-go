# ActionSchemaRevision

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] [readonly] 
**Revision** | Pointer to **int64** |  | [optional] [readonly] 
**Name** | Pointer to **string** |  | [optional] [readonly] 
**Inputs** | Pointer to **map[string]interface{}** |  | [optional] 
**FormSchema** | Pointer to **map[string]interface{}** |  | [optional] 
**UiSchema** | Pointer to **map[string]interface{}** |  | [optional] 
**WriteTemplate** | Pointer to **map[string]interface{}** |  | [optional] 
**ValidFrom** | Pointer to **time.Time** | When this revision took effect. | [optional] [readonly] 
**ValidTo** | Pointer to **time.Time** | When this revision was superseded or the schema deleted; absent on the current revision. | [optional] [readonly] 
**UpdatedBy** | Pointer to **string** | Username of whoever wrote this revision, when known. | [optional] [readonly] 

## Methods

### NewActionSchemaRevision

`func NewActionSchemaRevision() *ActionSchemaRevision`

NewActionSchemaRevision instantiates a new ActionSchemaRevision object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActionSchemaRevisionWithDefaults

`func NewActionSchemaRevisionWithDefaults() *ActionSchemaRevision`

NewActionSchemaRevisionWithDefaults instantiates a new ActionSchemaRevision object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ActionSchemaRevision) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ActionSchemaRevision) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ActionSchemaRevision) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ActionSchemaRevision) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRevision

`func (o *ActionSchemaRevision) GetRevision() int64`

GetRevision returns the Revision field if non-nil, zero value otherwise.

### GetRevisionOk

`func (o *ActionSchemaRevision) GetRevisionOk() (*int64, bool)`

GetRevisionOk returns a tuple with the Revision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRevision

`func (o *ActionSchemaRevision) SetRevision(v int64)`

SetRevision sets Revision field to given value.

### HasRevision

`func (o *ActionSchemaRevision) HasRevision() bool`

HasRevision returns a boolean if a field has been set.

### GetName

`func (o *ActionSchemaRevision) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ActionSchemaRevision) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ActionSchemaRevision) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ActionSchemaRevision) HasName() bool`

HasName returns a boolean if a field has been set.

### GetInputs

`func (o *ActionSchemaRevision) GetInputs() map[string]interface{}`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ActionSchemaRevision) GetInputsOk() (*map[string]interface{}, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ActionSchemaRevision) SetInputs(v map[string]interface{})`

SetInputs sets Inputs field to given value.

### HasInputs

`func (o *ActionSchemaRevision) HasInputs() bool`

HasInputs returns a boolean if a field has been set.

### GetFormSchema

`func (o *ActionSchemaRevision) GetFormSchema() map[string]interface{}`

GetFormSchema returns the FormSchema field if non-nil, zero value otherwise.

### GetFormSchemaOk

`func (o *ActionSchemaRevision) GetFormSchemaOk() (*map[string]interface{}, bool)`

GetFormSchemaOk returns a tuple with the FormSchema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormSchema

`func (o *ActionSchemaRevision) SetFormSchema(v map[string]interface{})`

SetFormSchema sets FormSchema field to given value.

### HasFormSchema

`func (o *ActionSchemaRevision) HasFormSchema() bool`

HasFormSchema returns a boolean if a field has been set.

### GetUiSchema

`func (o *ActionSchemaRevision) GetUiSchema() map[string]interface{}`

GetUiSchema returns the UiSchema field if non-nil, zero value otherwise.

### GetUiSchemaOk

`func (o *ActionSchemaRevision) GetUiSchemaOk() (*map[string]interface{}, bool)`

GetUiSchemaOk returns a tuple with the UiSchema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUiSchema

`func (o *ActionSchemaRevision) SetUiSchema(v map[string]interface{})`

SetUiSchema sets UiSchema field to given value.

### HasUiSchema

`func (o *ActionSchemaRevision) HasUiSchema() bool`

HasUiSchema returns a boolean if a field has been set.

### GetWriteTemplate

`func (o *ActionSchemaRevision) GetWriteTemplate() map[string]interface{}`

GetWriteTemplate returns the WriteTemplate field if non-nil, zero value otherwise.

### GetWriteTemplateOk

`func (o *ActionSchemaRevision) GetWriteTemplateOk() (*map[string]interface{}, bool)`

GetWriteTemplateOk returns a tuple with the WriteTemplate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWriteTemplate

`func (o *ActionSchemaRevision) SetWriteTemplate(v map[string]interface{})`

SetWriteTemplate sets WriteTemplate field to given value.

### HasWriteTemplate

`func (o *ActionSchemaRevision) HasWriteTemplate() bool`

HasWriteTemplate returns a boolean if a field has been set.

### GetValidFrom

`func (o *ActionSchemaRevision) GetValidFrom() time.Time`

GetValidFrom returns the ValidFrom field if non-nil, zero value otherwise.

### GetValidFromOk

`func (o *ActionSchemaRevision) GetValidFromOk() (*time.Time, bool)`

GetValidFromOk returns a tuple with the ValidFrom field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValidFrom

`func (o *ActionSchemaRevision) SetValidFrom(v time.Time)`

SetValidFrom sets ValidFrom field to given value.

### HasValidFrom

`func (o *ActionSchemaRevision) HasValidFrom() bool`

HasValidFrom returns a boolean if a field has been set.

### GetValidTo

`func (o *ActionSchemaRevision) GetValidTo() time.Time`

GetValidTo returns the ValidTo field if non-nil, zero value otherwise.

### GetValidToOk

`func (o *ActionSchemaRevision) GetValidToOk() (*time.Time, bool)`

GetValidToOk returns a tuple with the ValidTo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValidTo

`func (o *ActionSchemaRevision) SetValidTo(v time.Time)`

SetValidTo sets ValidTo field to given value.

### HasValidTo

`func (o *ActionSchemaRevision) HasValidTo() bool`

HasValidTo returns a boolean if a field has been set.

### GetUpdatedBy

`func (o *ActionSchemaRevision) GetUpdatedBy() string`

GetUpdatedBy returns the UpdatedBy field if non-nil, zero value otherwise.

### GetUpdatedByOk

`func (o *ActionSchemaRevision) GetUpdatedByOk() (*string, bool)`

GetUpdatedByOk returns a tuple with the UpdatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedBy

`func (o *ActionSchemaRevision) SetUpdatedBy(v string)`

SetUpdatedBy sets UpdatedBy field to given value.

### HasUpdatedBy

`func (o *ActionSchemaRevision) HasUpdatedBy() bool`

HasUpdatedBy returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


