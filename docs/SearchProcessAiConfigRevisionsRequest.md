# SearchProcessAiConfigRevisionsRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Line** | [**Line**](Line.md) |  | 
**Limit** | Pointer to **int32** | Maximum number of revisions to return, newest first. | [optional] [default to 10]

## Methods

### NewSearchProcessAiConfigRevisionsRequest

`func NewSearchProcessAiConfigRevisionsRequest(line Line, ) *SearchProcessAiConfigRevisionsRequest`

NewSearchProcessAiConfigRevisionsRequest instantiates a new SearchProcessAiConfigRevisionsRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSearchProcessAiConfigRevisionsRequestWithDefaults

`func NewSearchProcessAiConfigRevisionsRequestWithDefaults() *SearchProcessAiConfigRevisionsRequest`

NewSearchProcessAiConfigRevisionsRequestWithDefaults instantiates a new SearchProcessAiConfigRevisionsRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLine

`func (o *SearchProcessAiConfigRevisionsRequest) GetLine() Line`

GetLine returns the Line field if non-nil, zero value otherwise.

### GetLineOk

`func (o *SearchProcessAiConfigRevisionsRequest) GetLineOk() (*Line, bool)`

GetLineOk returns a tuple with the Line field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLine

`func (o *SearchProcessAiConfigRevisionsRequest) SetLine(v Line)`

SetLine sets Line field to given value.


### GetLimit

`func (o *SearchProcessAiConfigRevisionsRequest) GetLimit() int32`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *SearchProcessAiConfigRevisionsRequest) GetLimitOk() (*int32, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *SearchProcessAiConfigRevisionsRequest) SetLimit(v int32)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *SearchProcessAiConfigRevisionsRequest) HasLimit() bool`

HasLimit returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


