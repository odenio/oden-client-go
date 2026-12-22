# LineAttribute

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AttributeType** | [**AttributeType**](AttributeType.md) |  | 
**Value** | **string** |  | 
**CreatedAt** | Pointer to **time.Time** | When the value was set on the line. | [optional] [readonly] 

## Methods

### NewLineAttribute

`func NewLineAttribute(attributeType AttributeType, value string, ) *LineAttribute`

NewLineAttribute instantiates a new LineAttribute object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLineAttributeWithDefaults

`func NewLineAttributeWithDefaults() *LineAttribute`

NewLineAttributeWithDefaults instantiates a new LineAttribute object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributeType

`func (o *LineAttribute) GetAttributeType() AttributeType`

GetAttributeType returns the AttributeType field if non-nil, zero value otherwise.

### GetAttributeTypeOk

`func (o *LineAttribute) GetAttributeTypeOk() (*AttributeType, bool)`

GetAttributeTypeOk returns a tuple with the AttributeType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributeType

`func (o *LineAttribute) SetAttributeType(v AttributeType)`

SetAttributeType sets AttributeType field to given value.


### GetValue

`func (o *LineAttribute) GetValue() string`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *LineAttribute) GetValueOk() (*string, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *LineAttribute) SetValue(v string)`

SetValue sets Value field to given value.


### GetCreatedAt

`func (o *LineAttribute) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *LineAttribute) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *LineAttribute) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *LineAttribute) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


