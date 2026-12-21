# SetProcessAiConfigRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Line** | [**Line**](Line.md) |  | 
**Config** | **map[string]interface{}** | The full Process AI configuration document. Replaces the current config. | 
**Revision** | Pointer to **int64** | The revision you read. When set, the save fails with 409 if the line&#39;s current revision is different. Omit when the line has no config yet.  | [optional] 

## Methods

### NewSetProcessAiConfigRequest

`func NewSetProcessAiConfigRequest(line Line, config map[string]interface{}, ) *SetProcessAiConfigRequest`

NewSetProcessAiConfigRequest instantiates a new SetProcessAiConfigRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSetProcessAiConfigRequestWithDefaults

`func NewSetProcessAiConfigRequestWithDefaults() *SetProcessAiConfigRequest`

NewSetProcessAiConfigRequestWithDefaults instantiates a new SetProcessAiConfigRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLine

`func (o *SetProcessAiConfigRequest) GetLine() Line`

GetLine returns the Line field if non-nil, zero value otherwise.

### GetLineOk

`func (o *SetProcessAiConfigRequest) GetLineOk() (*Line, bool)`

GetLineOk returns a tuple with the Line field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLine

`func (o *SetProcessAiConfigRequest) SetLine(v Line)`

SetLine sets Line field to given value.


### GetConfig

`func (o *SetProcessAiConfigRequest) GetConfig() map[string]interface{}`

GetConfig returns the Config field if non-nil, zero value otherwise.

### GetConfigOk

`func (o *SetProcessAiConfigRequest) GetConfigOk() (*map[string]interface{}, bool)`

GetConfigOk returns a tuple with the Config field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfig

`func (o *SetProcessAiConfigRequest) SetConfig(v map[string]interface{})`

SetConfig sets Config field to given value.


### GetRevision

`func (o *SetProcessAiConfigRequest) GetRevision() int64`

GetRevision returns the Revision field if non-nil, zero value otherwise.

### GetRevisionOk

`func (o *SetProcessAiConfigRequest) GetRevisionOk() (*int64, bool)`

GetRevisionOk returns a tuple with the Revision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRevision

`func (o *SetProcessAiConfigRequest) SetRevision(v int64)`

SetRevision sets Revision field to given value.

### HasRevision

`func (o *SetProcessAiConfigRequest) HasRevision() bool`

HasRevision returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


