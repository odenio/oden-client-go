# SetPageRequestComponentsInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**ParentId** | Pointer to **NullableString** | The &#x60;id&#x60; of another component in the same request; null or omitted for a root. | [optional] 
**Type** | **string** |  | 
**Parameters** | Pointer to **interface{}** | The component&#39;s settings (a JSON object). Defaults to &#x60;{}&#x60;. | [optional] 

## Methods

### NewSetPageRequestComponentsInner

`func NewSetPageRequestComponentsInner(type_ string, ) *SetPageRequestComponentsInner`

NewSetPageRequestComponentsInner instantiates a new SetPageRequestComponentsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSetPageRequestComponentsInnerWithDefaults

`func NewSetPageRequestComponentsInnerWithDefaults() *SetPageRequestComponentsInner`

NewSetPageRequestComponentsInnerWithDefaults instantiates a new SetPageRequestComponentsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SetPageRequestComponentsInner) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SetPageRequestComponentsInner) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SetPageRequestComponentsInner) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SetPageRequestComponentsInner) HasId() bool`

HasId returns a boolean if a field has been set.

### GetParentId

`func (o *SetPageRequestComponentsInner) GetParentId() string`

GetParentId returns the ParentId field if non-nil, zero value otherwise.

### GetParentIdOk

`func (o *SetPageRequestComponentsInner) GetParentIdOk() (*string, bool)`

GetParentIdOk returns a tuple with the ParentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentId

`func (o *SetPageRequestComponentsInner) SetParentId(v string)`

SetParentId sets ParentId field to given value.

### HasParentId

`func (o *SetPageRequestComponentsInner) HasParentId() bool`

HasParentId returns a boolean if a field has been set.

### SetParentIdNil

`func (o *SetPageRequestComponentsInner) SetParentIdNil(b bool)`

 SetParentIdNil sets the value for ParentId to be an explicit nil

### UnsetParentId
`func (o *SetPageRequestComponentsInner) UnsetParentId()`

UnsetParentId ensures that no value is present for ParentId, not even an explicit nil
### GetType

`func (o *SetPageRequestComponentsInner) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SetPageRequestComponentsInner) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SetPageRequestComponentsInner) SetType(v string)`

SetType sets Type field to given value.


### GetParameters

`func (o *SetPageRequestComponentsInner) GetParameters() interface{}`

GetParameters returns the Parameters field if non-nil, zero value otherwise.

### GetParametersOk

`func (o *SetPageRequestComponentsInner) GetParametersOk() (*interface{}, bool)`

GetParametersOk returns a tuple with the Parameters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParameters

`func (o *SetPageRequestComponentsInner) SetParameters(v interface{})`

SetParameters sets Parameters field to given value.

### HasParameters

`func (o *SetPageRequestComponentsInner) HasParameters() bool`

HasParameters returns a boolean if a field has been set.

### SetParametersNil

`func (o *SetPageRequestComponentsInner) SetParametersNil(b bool)`

 SetParametersNil sets the value for Parameters to be an explicit nil

### UnsetParameters
`func (o *SetPageRequestComponentsInner) UnsetParameters()`

UnsetParameters ensures that no value is present for Parameters, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


