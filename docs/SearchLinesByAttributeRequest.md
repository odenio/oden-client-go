# SearchLinesByAttributeRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Conditions** | [**[]SearchLinesByAttributeRequestConditionsInner**](SearchLinesByAttributeRequestConditionsInner.md) |  | 
**Combiner** | Pointer to **string** | &#x60;and&#x60;: every condition must hold. &#x60;or&#x60;: at least one must. | [optional] [default to "and"]

## Methods

### NewSearchLinesByAttributeRequest

`func NewSearchLinesByAttributeRequest(conditions []SearchLinesByAttributeRequestConditionsInner, ) *SearchLinesByAttributeRequest`

NewSearchLinesByAttributeRequest instantiates a new SearchLinesByAttributeRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSearchLinesByAttributeRequestWithDefaults

`func NewSearchLinesByAttributeRequestWithDefaults() *SearchLinesByAttributeRequest`

NewSearchLinesByAttributeRequestWithDefaults instantiates a new SearchLinesByAttributeRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConditions

`func (o *SearchLinesByAttributeRequest) GetConditions() []SearchLinesByAttributeRequestConditionsInner`

GetConditions returns the Conditions field if non-nil, zero value otherwise.

### GetConditionsOk

`func (o *SearchLinesByAttributeRequest) GetConditionsOk() (*[]SearchLinesByAttributeRequestConditionsInner, bool)`

GetConditionsOk returns a tuple with the Conditions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConditions

`func (o *SearchLinesByAttributeRequest) SetConditions(v []SearchLinesByAttributeRequestConditionsInner)`

SetConditions sets Conditions field to given value.


### GetCombiner

`func (o *SearchLinesByAttributeRequest) GetCombiner() string`

GetCombiner returns the Combiner field if non-nil, zero value otherwise.

### GetCombinerOk

`func (o *SearchLinesByAttributeRequest) GetCombinerOk() (*string, bool)`

GetCombinerOk returns a tuple with the Combiner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCombiner

`func (o *SearchLinesByAttributeRequest) SetCombiner(v string)`

SetCombiner sets Combiner field to given value.

### HasCombiner

`func (o *SearchLinesByAttributeRequest) HasCombiner() bool`

HasCombiner returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


