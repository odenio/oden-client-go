# SearchLinesByAttributeRequestConditionsInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AttributeType** | [**AttributeType**](AttributeType.md) |  | 
**Value** | **string** |  | 
**Operator** | Pointer to **string** | &#x60;equal&#x60;: the line carries the value. &#x60;not_equal&#x60;: it does not. | [optional] [default to "equal"]

## Methods

### NewSearchLinesByAttributeRequestConditionsInner

`func NewSearchLinesByAttributeRequestConditionsInner(attributeType AttributeType, value string, ) *SearchLinesByAttributeRequestConditionsInner`

NewSearchLinesByAttributeRequestConditionsInner instantiates a new SearchLinesByAttributeRequestConditionsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSearchLinesByAttributeRequestConditionsInnerWithDefaults

`func NewSearchLinesByAttributeRequestConditionsInnerWithDefaults() *SearchLinesByAttributeRequestConditionsInner`

NewSearchLinesByAttributeRequestConditionsInnerWithDefaults instantiates a new SearchLinesByAttributeRequestConditionsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributeType

`func (o *SearchLinesByAttributeRequestConditionsInner) GetAttributeType() AttributeType`

GetAttributeType returns the AttributeType field if non-nil, zero value otherwise.

### GetAttributeTypeOk

`func (o *SearchLinesByAttributeRequestConditionsInner) GetAttributeTypeOk() (*AttributeType, bool)`

GetAttributeTypeOk returns a tuple with the AttributeType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributeType

`func (o *SearchLinesByAttributeRequestConditionsInner) SetAttributeType(v AttributeType)`

SetAttributeType sets AttributeType field to given value.


### GetValue

`func (o *SearchLinesByAttributeRequestConditionsInner) GetValue() string`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *SearchLinesByAttributeRequestConditionsInner) GetValueOk() (*string, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *SearchLinesByAttributeRequestConditionsInner) SetValue(v string)`

SetValue sets Value field to given value.


### GetOperator

`func (o *SearchLinesByAttributeRequestConditionsInner) GetOperator() string`

GetOperator returns the Operator field if non-nil, zero value otherwise.

### GetOperatorOk

`func (o *SearchLinesByAttributeRequestConditionsInner) GetOperatorOk() (*string, bool)`

GetOperatorOk returns a tuple with the Operator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperator

`func (o *SearchLinesByAttributeRequestConditionsInner) SetOperator(v string)`

SetOperator sets Operator field to given value.

### HasOperator

`func (o *SearchLinesByAttributeRequestConditionsInner) HasOperator() bool`

HasOperator returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


