# SetActionSchemaRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The schema to update. Omit to create. | [optional] 
**Name** | Pointer to **string** | Schema name, unique within your organization. Required on create. | [optional] 
**Inputs** | Pointer to **map[string]interface{}** | Input declarations: key -&gt; &#x60;{\&quot;type\&quot;: \&quot;string\&quot; | \&quot;number\&quot; | \&quot;options\&quot;, \&quot;required\&quot;: &lt;bool&gt;}&#x60;.  | [optional] 
**FormSchema** | Pointer to **map[string]interface{}** | JSON Schema (draft-07) for the operator form. | [optional] 
**UiSchema** | Pointer to **map[string]interface{}** | react-jsonschema-form UI schema. | [optional] 
**WriteTemplate** | Pointer to **map[string]interface{}** | What a submission writes, e.g. &#x60;{\&quot;Reason\&quot;: \&quot;{{formData.reason}}\&quot;, \&quot;At\&quot;: \&quot;{{now}}\&quot;}&#x60;. &#x60;{}&#x60; is spread mode.  | [optional] 
**ExpectedRevision** | Pointer to **int64** | Update only: the revision you last read. The update is a 409 if the schema has changed since.  | [optional] 

## Methods

### NewSetActionSchemaRequest

`func NewSetActionSchemaRequest() *SetActionSchemaRequest`

NewSetActionSchemaRequest instantiates a new SetActionSchemaRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSetActionSchemaRequestWithDefaults

`func NewSetActionSchemaRequestWithDefaults() *SetActionSchemaRequest`

NewSetActionSchemaRequestWithDefaults instantiates a new SetActionSchemaRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SetActionSchemaRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SetActionSchemaRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SetActionSchemaRequest) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SetActionSchemaRequest) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *SetActionSchemaRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SetActionSchemaRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SetActionSchemaRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SetActionSchemaRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### GetInputs

`func (o *SetActionSchemaRequest) GetInputs() map[string]interface{}`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *SetActionSchemaRequest) GetInputsOk() (*map[string]interface{}, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *SetActionSchemaRequest) SetInputs(v map[string]interface{})`

SetInputs sets Inputs field to given value.

### HasInputs

`func (o *SetActionSchemaRequest) HasInputs() bool`

HasInputs returns a boolean if a field has been set.

### GetFormSchema

`func (o *SetActionSchemaRequest) GetFormSchema() map[string]interface{}`

GetFormSchema returns the FormSchema field if non-nil, zero value otherwise.

### GetFormSchemaOk

`func (o *SetActionSchemaRequest) GetFormSchemaOk() (*map[string]interface{}, bool)`

GetFormSchemaOk returns a tuple with the FormSchema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormSchema

`func (o *SetActionSchemaRequest) SetFormSchema(v map[string]interface{})`

SetFormSchema sets FormSchema field to given value.

### HasFormSchema

`func (o *SetActionSchemaRequest) HasFormSchema() bool`

HasFormSchema returns a boolean if a field has been set.

### GetUiSchema

`func (o *SetActionSchemaRequest) GetUiSchema() map[string]interface{}`

GetUiSchema returns the UiSchema field if non-nil, zero value otherwise.

### GetUiSchemaOk

`func (o *SetActionSchemaRequest) GetUiSchemaOk() (*map[string]interface{}, bool)`

GetUiSchemaOk returns a tuple with the UiSchema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUiSchema

`func (o *SetActionSchemaRequest) SetUiSchema(v map[string]interface{})`

SetUiSchema sets UiSchema field to given value.

### HasUiSchema

`func (o *SetActionSchemaRequest) HasUiSchema() bool`

HasUiSchema returns a boolean if a field has been set.

### GetWriteTemplate

`func (o *SetActionSchemaRequest) GetWriteTemplate() map[string]interface{}`

GetWriteTemplate returns the WriteTemplate field if non-nil, zero value otherwise.

### GetWriteTemplateOk

`func (o *SetActionSchemaRequest) GetWriteTemplateOk() (*map[string]interface{}, bool)`

GetWriteTemplateOk returns a tuple with the WriteTemplate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWriteTemplate

`func (o *SetActionSchemaRequest) SetWriteTemplate(v map[string]interface{})`

SetWriteTemplate sets WriteTemplate field to given value.

### HasWriteTemplate

`func (o *SetActionSchemaRequest) HasWriteTemplate() bool`

HasWriteTemplate returns a boolean if a field has been set.

### GetExpectedRevision

`func (o *SetActionSchemaRequest) GetExpectedRevision() int64`

GetExpectedRevision returns the ExpectedRevision field if non-nil, zero value otherwise.

### GetExpectedRevisionOk

`func (o *SetActionSchemaRequest) GetExpectedRevisionOk() (*int64, bool)`

GetExpectedRevisionOk returns a tuple with the ExpectedRevision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpectedRevision

`func (o *SetActionSchemaRequest) SetExpectedRevision(v int64)`

SetExpectedRevision sets ExpectedRevision field to given value.

### HasExpectedRevision

`func (o *SetActionSchemaRequest) HasExpectedRevision() bool`

HasExpectedRevision returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


