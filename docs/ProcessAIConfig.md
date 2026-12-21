# ProcessAIConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FrontendConfigId** | Pointer to **string** | Id of the stored config. Absent for a legacy config that has not been saved in the stage-based format yet. | [optional] [readonly] 
**Line** | Pointer to [**Line**](Line.md) |  | [optional] 
**Revision** | Pointer to **int64** | Revision number, starting at 0. Pass it to &#x60;set_process_ai_config&#x60; for optimistic concurrency. | [optional] [readonly] 
**ValidFrom** | Pointer to **time.Time** | When this revision became active. | [optional] [readonly] 
**ValidTo** | Pointer to **time.Time** | When this revision was superseded. Absent for the current revision. | [optional] [readonly] 
**UpdatedByUserId** | Pointer to **string** | Id of the user who saved this revision. | [optional] [readonly] 
**UpdatedByUsername** | Pointer to **string** | Username of the user who saved this revision. | [optional] [readonly] 
**Config** | Pointer to **map[string]interface{}** | The full Process AI configuration document. | [optional] 

## Methods

### NewProcessAIConfig

`func NewProcessAIConfig() *ProcessAIConfig`

NewProcessAIConfig instantiates a new ProcessAIConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProcessAIConfigWithDefaults

`func NewProcessAIConfigWithDefaults() *ProcessAIConfig`

NewProcessAIConfigWithDefaults instantiates a new ProcessAIConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFrontendConfigId

`func (o *ProcessAIConfig) GetFrontendConfigId() string`

GetFrontendConfigId returns the FrontendConfigId field if non-nil, zero value otherwise.

### GetFrontendConfigIdOk

`func (o *ProcessAIConfig) GetFrontendConfigIdOk() (*string, bool)`

GetFrontendConfigIdOk returns a tuple with the FrontendConfigId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrontendConfigId

`func (o *ProcessAIConfig) SetFrontendConfigId(v string)`

SetFrontendConfigId sets FrontendConfigId field to given value.

### HasFrontendConfigId

`func (o *ProcessAIConfig) HasFrontendConfigId() bool`

HasFrontendConfigId returns a boolean if a field has been set.

### GetLine

`func (o *ProcessAIConfig) GetLine() Line`

GetLine returns the Line field if non-nil, zero value otherwise.

### GetLineOk

`func (o *ProcessAIConfig) GetLineOk() (*Line, bool)`

GetLineOk returns a tuple with the Line field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLine

`func (o *ProcessAIConfig) SetLine(v Line)`

SetLine sets Line field to given value.

### HasLine

`func (o *ProcessAIConfig) HasLine() bool`

HasLine returns a boolean if a field has been set.

### GetRevision

`func (o *ProcessAIConfig) GetRevision() int64`

GetRevision returns the Revision field if non-nil, zero value otherwise.

### GetRevisionOk

`func (o *ProcessAIConfig) GetRevisionOk() (*int64, bool)`

GetRevisionOk returns a tuple with the Revision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRevision

`func (o *ProcessAIConfig) SetRevision(v int64)`

SetRevision sets Revision field to given value.

### HasRevision

`func (o *ProcessAIConfig) HasRevision() bool`

HasRevision returns a boolean if a field has been set.

### GetValidFrom

`func (o *ProcessAIConfig) GetValidFrom() time.Time`

GetValidFrom returns the ValidFrom field if non-nil, zero value otherwise.

### GetValidFromOk

`func (o *ProcessAIConfig) GetValidFromOk() (*time.Time, bool)`

GetValidFromOk returns a tuple with the ValidFrom field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValidFrom

`func (o *ProcessAIConfig) SetValidFrom(v time.Time)`

SetValidFrom sets ValidFrom field to given value.

### HasValidFrom

`func (o *ProcessAIConfig) HasValidFrom() bool`

HasValidFrom returns a boolean if a field has been set.

### GetValidTo

`func (o *ProcessAIConfig) GetValidTo() time.Time`

GetValidTo returns the ValidTo field if non-nil, zero value otherwise.

### GetValidToOk

`func (o *ProcessAIConfig) GetValidToOk() (*time.Time, bool)`

GetValidToOk returns a tuple with the ValidTo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValidTo

`func (o *ProcessAIConfig) SetValidTo(v time.Time)`

SetValidTo sets ValidTo field to given value.

### HasValidTo

`func (o *ProcessAIConfig) HasValidTo() bool`

HasValidTo returns a boolean if a field has been set.

### GetUpdatedByUserId

`func (o *ProcessAIConfig) GetUpdatedByUserId() string`

GetUpdatedByUserId returns the UpdatedByUserId field if non-nil, zero value otherwise.

### GetUpdatedByUserIdOk

`func (o *ProcessAIConfig) GetUpdatedByUserIdOk() (*string, bool)`

GetUpdatedByUserIdOk returns a tuple with the UpdatedByUserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedByUserId

`func (o *ProcessAIConfig) SetUpdatedByUserId(v string)`

SetUpdatedByUserId sets UpdatedByUserId field to given value.

### HasUpdatedByUserId

`func (o *ProcessAIConfig) HasUpdatedByUserId() bool`

HasUpdatedByUserId returns a boolean if a field has been set.

### GetUpdatedByUsername

`func (o *ProcessAIConfig) GetUpdatedByUsername() string`

GetUpdatedByUsername returns the UpdatedByUsername field if non-nil, zero value otherwise.

### GetUpdatedByUsernameOk

`func (o *ProcessAIConfig) GetUpdatedByUsernameOk() (*string, bool)`

GetUpdatedByUsernameOk returns a tuple with the UpdatedByUsername field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedByUsername

`func (o *ProcessAIConfig) SetUpdatedByUsername(v string)`

SetUpdatedByUsername sets UpdatedByUsername field to given value.

### HasUpdatedByUsername

`func (o *ProcessAIConfig) HasUpdatedByUsername() bool`

HasUpdatedByUsername returns a boolean if a field has been set.

### GetConfig

`func (o *ProcessAIConfig) GetConfig() map[string]interface{}`

GetConfig returns the Config field if non-nil, zero value otherwise.

### GetConfigOk

`func (o *ProcessAIConfig) GetConfigOk() (*map[string]interface{}, bool)`

GetConfigOk returns a tuple with the Config field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfig

`func (o *ProcessAIConfig) SetConfig(v map[string]interface{})`

SetConfig sets Config field to given value.

### HasConfig

`func (o *ProcessAIConfig) HasConfig() bool`

HasConfig returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


