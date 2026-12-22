# SetLineAttributesRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Line** | [**Line**](Line.md) |  | 
**Attributes** | [**[]LineAttribute**](LineAttribute.md) |  | 
**Mode** | Pointer to **string** | How values already on the line are treated: - &#x60;replace_types&#x60;: replace the line&#39;s values of each mentioned type; keep other types - &#x60;replace_all&#x60;: the sent list becomes the line&#39;s complete set - &#x60;add&#x60;: add the values; remove nothing  | [optional] [default to "replace_types"]

## Methods

### NewSetLineAttributesRequest

`func NewSetLineAttributesRequest(line Line, attributes []LineAttribute, ) *SetLineAttributesRequest`

NewSetLineAttributesRequest instantiates a new SetLineAttributesRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSetLineAttributesRequestWithDefaults

`func NewSetLineAttributesRequestWithDefaults() *SetLineAttributesRequest`

NewSetLineAttributesRequestWithDefaults instantiates a new SetLineAttributesRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLine

`func (o *SetLineAttributesRequest) GetLine() Line`

GetLine returns the Line field if non-nil, zero value otherwise.

### GetLineOk

`func (o *SetLineAttributesRequest) GetLineOk() (*Line, bool)`

GetLineOk returns a tuple with the Line field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLine

`func (o *SetLineAttributesRequest) SetLine(v Line)`

SetLine sets Line field to given value.


### GetAttributes

`func (o *SetLineAttributesRequest) GetAttributes() []LineAttribute`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *SetLineAttributesRequest) GetAttributesOk() (*[]LineAttribute, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *SetLineAttributesRequest) SetAttributes(v []LineAttribute)`

SetAttributes sets Attributes field to given value.


### GetMode

`func (o *SetLineAttributesRequest) GetMode() string`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *SetLineAttributesRequest) GetModeOk() (*string, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *SetLineAttributesRequest) SetMode(v string)`

SetMode sets Mode field to given value.

### HasMode

`func (o *SetLineAttributesRequest) HasMode() bool`

HasMode returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


