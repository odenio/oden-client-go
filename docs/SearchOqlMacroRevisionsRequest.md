# SearchOqlMacroRevisionsRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The macro whose revisions to list. | 
**Limit** | Pointer to **int32** | Maximum number of revisions to return, newest first. | [optional] [default to 20]

## Methods

### NewSearchOqlMacroRevisionsRequest

`func NewSearchOqlMacroRevisionsRequest(id string, ) *SearchOqlMacroRevisionsRequest`

NewSearchOqlMacroRevisionsRequest instantiates a new SearchOqlMacroRevisionsRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSearchOqlMacroRevisionsRequestWithDefaults

`func NewSearchOqlMacroRevisionsRequestWithDefaults() *SearchOqlMacroRevisionsRequest`

NewSearchOqlMacroRevisionsRequestWithDefaults instantiates a new SearchOqlMacroRevisionsRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SearchOqlMacroRevisionsRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SearchOqlMacroRevisionsRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SearchOqlMacroRevisionsRequest) SetId(v string)`

SetId sets Id field to given value.


### GetLimit

`func (o *SearchOqlMacroRevisionsRequest) GetLimit() int32`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *SearchOqlMacroRevisionsRequest) GetLimitOk() (*int32, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *SearchOqlMacroRevisionsRequest) SetLimit(v int32)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *SearchOqlMacroRevisionsRequest) HasLimit() bool`

HasLimit returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


