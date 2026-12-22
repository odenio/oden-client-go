# SearchOqlMacrosRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** | Exact macro name, including its parameter signature. | [optional] 
**NameContains** | Pointer to **string** | Case-insensitive substring of the macro name. | [optional] 

## Methods

### NewSearchOqlMacrosRequest

`func NewSearchOqlMacrosRequest() *SearchOqlMacrosRequest`

NewSearchOqlMacrosRequest instantiates a new SearchOqlMacrosRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSearchOqlMacrosRequestWithDefaults

`func NewSearchOqlMacrosRequestWithDefaults() *SearchOqlMacrosRequest`

NewSearchOqlMacrosRequestWithDefaults instantiates a new SearchOqlMacrosRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SearchOqlMacrosRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SearchOqlMacrosRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SearchOqlMacrosRequest) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SearchOqlMacrosRequest) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *SearchOqlMacrosRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SearchOqlMacrosRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SearchOqlMacrosRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SearchOqlMacrosRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### GetNameContains

`func (o *SearchOqlMacrosRequest) GetNameContains() string`

GetNameContains returns the NameContains field if non-nil, zero value otherwise.

### GetNameContainsOk

`func (o *SearchOqlMacrosRequest) GetNameContainsOk() (*string, bool)`

GetNameContainsOk returns a tuple with the NameContains field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNameContains

`func (o *SearchOqlMacrosRequest) SetNameContains(v string)`

SetNameContains sets NameContains field to given value.

### HasNameContains

`func (o *SearchOqlMacrosRequest) HasNameContains() bool`

HasNameContains returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


