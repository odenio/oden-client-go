# ActionSchema

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The schema id; Page Builder buttons reference it as &#x60;actionSchemaId&#x60;. | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**OrganizationId** | Pointer to **string** |  | [optional] [readonly] 
**Inputs** | Pointer to **map[string]interface{}** | Input declarations, key -&gt; &#x60;{type, required}&#x60;. | [optional] 
**FormSchema** | Pointer to **map[string]interface{}** | JSON Schema (draft-07) for the operator form. | [optional] 
**UiSchema** | Pointer to **map[string]interface{}** | react-jsonschema-form UI schema. | [optional] 
**WriteTemplate** | Pointer to **map[string]interface{}** | What a submission writes; &#x60;{}&#x60; is spread mode. | [optional] 
**Revision** | Pointer to **int64** | The current revision number, from 0; every update increments it. | [optional] [readonly] 
**UpdatedAt** | Pointer to **time.Time** | When the current revision was written. | [optional] [readonly] 
**UpdatedBy** | Pointer to **string** | Username of whoever wrote the current revision, when known. | [optional] [readonly] 

## Methods

### NewActionSchema

`func NewActionSchema() *ActionSchema`

NewActionSchema instantiates a new ActionSchema object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActionSchemaWithDefaults

`func NewActionSchemaWithDefaults() *ActionSchema`

NewActionSchemaWithDefaults instantiates a new ActionSchema object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ActionSchema) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ActionSchema) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ActionSchema) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ActionSchema) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *ActionSchema) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ActionSchema) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ActionSchema) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ActionSchema) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOrganizationId

`func (o *ActionSchema) GetOrganizationId() string`

GetOrganizationId returns the OrganizationId field if non-nil, zero value otherwise.

### GetOrganizationIdOk

`func (o *ActionSchema) GetOrganizationIdOk() (*string, bool)`

GetOrganizationIdOk returns a tuple with the OrganizationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationId

`func (o *ActionSchema) SetOrganizationId(v string)`

SetOrganizationId sets OrganizationId field to given value.

### HasOrganizationId

`func (o *ActionSchema) HasOrganizationId() bool`

HasOrganizationId returns a boolean if a field has been set.

### GetInputs

`func (o *ActionSchema) GetInputs() map[string]interface{}`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ActionSchema) GetInputsOk() (*map[string]interface{}, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ActionSchema) SetInputs(v map[string]interface{})`

SetInputs sets Inputs field to given value.

### HasInputs

`func (o *ActionSchema) HasInputs() bool`

HasInputs returns a boolean if a field has been set.

### GetFormSchema

`func (o *ActionSchema) GetFormSchema() map[string]interface{}`

GetFormSchema returns the FormSchema field if non-nil, zero value otherwise.

### GetFormSchemaOk

`func (o *ActionSchema) GetFormSchemaOk() (*map[string]interface{}, bool)`

GetFormSchemaOk returns a tuple with the FormSchema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormSchema

`func (o *ActionSchema) SetFormSchema(v map[string]interface{})`

SetFormSchema sets FormSchema field to given value.

### HasFormSchema

`func (o *ActionSchema) HasFormSchema() bool`

HasFormSchema returns a boolean if a field has been set.

### GetUiSchema

`func (o *ActionSchema) GetUiSchema() map[string]interface{}`

GetUiSchema returns the UiSchema field if non-nil, zero value otherwise.

### GetUiSchemaOk

`func (o *ActionSchema) GetUiSchemaOk() (*map[string]interface{}, bool)`

GetUiSchemaOk returns a tuple with the UiSchema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUiSchema

`func (o *ActionSchema) SetUiSchema(v map[string]interface{})`

SetUiSchema sets UiSchema field to given value.

### HasUiSchema

`func (o *ActionSchema) HasUiSchema() bool`

HasUiSchema returns a boolean if a field has been set.

### GetWriteTemplate

`func (o *ActionSchema) GetWriteTemplate() map[string]interface{}`

GetWriteTemplate returns the WriteTemplate field if non-nil, zero value otherwise.

### GetWriteTemplateOk

`func (o *ActionSchema) GetWriteTemplateOk() (*map[string]interface{}, bool)`

GetWriteTemplateOk returns a tuple with the WriteTemplate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWriteTemplate

`func (o *ActionSchema) SetWriteTemplate(v map[string]interface{})`

SetWriteTemplate sets WriteTemplate field to given value.

### HasWriteTemplate

`func (o *ActionSchema) HasWriteTemplate() bool`

HasWriteTemplate returns a boolean if a field has been set.

### GetRevision

`func (o *ActionSchema) GetRevision() int64`

GetRevision returns the Revision field if non-nil, zero value otherwise.

### GetRevisionOk

`func (o *ActionSchema) GetRevisionOk() (*int64, bool)`

GetRevisionOk returns a tuple with the Revision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRevision

`func (o *ActionSchema) SetRevision(v int64)`

SetRevision sets Revision field to given value.

### HasRevision

`func (o *ActionSchema) HasRevision() bool`

HasRevision returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *ActionSchema) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *ActionSchema) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *ActionSchema) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *ActionSchema) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetUpdatedBy

`func (o *ActionSchema) GetUpdatedBy() string`

GetUpdatedBy returns the UpdatedBy field if non-nil, zero value otherwise.

### GetUpdatedByOk

`func (o *ActionSchema) GetUpdatedByOk() (*string, bool)`

GetUpdatedByOk returns a tuple with the UpdatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedBy

`func (o *ActionSchema) SetUpdatedBy(v string)`

SetUpdatedBy sets UpdatedBy field to given value.

### HasUpdatedBy

`func (o *ActionSchema) HasUpdatedBy() bool`

HasUpdatedBy returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


