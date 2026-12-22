# PageComponent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**ParentId** | Pointer to **NullableString** | The parent component; null for a root. | [optional] 
**Type** | **string** | Component type, e.g. &#x60;grid&#x60;, &#x60;gridTile&#x60;, &#x60;value&#x60;, &#x60;lineChart&#x60;, &#x60;bar&#x60;, &#x60;sidebar&#x60;, &#x60;alarms&#x60;, &#x60;text&#x60;, &#x60;collection&#x60;, &#x60;button&#x60;. | 
**Parameters** | Pointer to **interface{}** | The component&#39;s settings (a JSON object). Datasets are bound with &#x60;dataset.datasetId&#x60; (an OQL macro id). | [optional] 

## Methods

### NewPageComponent

`func NewPageComponent(id string, type_ string, ) *PageComponent`

NewPageComponent instantiates a new PageComponent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageComponentWithDefaults

`func NewPageComponentWithDefaults() *PageComponent`

NewPageComponentWithDefaults instantiates a new PageComponent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *PageComponent) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *PageComponent) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *PageComponent) SetId(v string)`

SetId sets Id field to given value.


### GetParentId

`func (o *PageComponent) GetParentId() string`

GetParentId returns the ParentId field if non-nil, zero value otherwise.

### GetParentIdOk

`func (o *PageComponent) GetParentIdOk() (*string, bool)`

GetParentIdOk returns a tuple with the ParentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentId

`func (o *PageComponent) SetParentId(v string)`

SetParentId sets ParentId field to given value.

### HasParentId

`func (o *PageComponent) HasParentId() bool`

HasParentId returns a boolean if a field has been set.

### SetParentIdNil

`func (o *PageComponent) SetParentIdNil(b bool)`

 SetParentIdNil sets the value for ParentId to be an explicit nil

### UnsetParentId
`func (o *PageComponent) UnsetParentId()`

UnsetParentId ensures that no value is present for ParentId, not even an explicit nil
### GetType

`func (o *PageComponent) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *PageComponent) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *PageComponent) SetType(v string)`

SetType sets Type field to given value.


### GetParameters

`func (o *PageComponent) GetParameters() interface{}`

GetParameters returns the Parameters field if non-nil, zero value otherwise.

### GetParametersOk

`func (o *PageComponent) GetParametersOk() (*interface{}, bool)`

GetParametersOk returns a tuple with the Parameters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParameters

`func (o *PageComponent) SetParameters(v interface{})`

SetParameters sets Parameters field to given value.

### HasParameters

`func (o *PageComponent) HasParameters() bool`

HasParameters returns a boolean if a field has been set.

### SetParametersNil

`func (o *PageComponent) SetParametersNil(b bool)`

 SetParametersNil sets the value for Parameters to be an explicit nil

### UnsetParameters
`func (o *PageComponent) UnsetParameters()`

UnsetParameters ensures that no value is present for Parameters, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


