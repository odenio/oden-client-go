# RestoreOqlMacroRevisionRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Revision** | **int64** | The revision number to restore, from &#x60;search_oql_macro_revisions&#x60;. | 

## Methods

### NewRestoreOqlMacroRevisionRequest

`func NewRestoreOqlMacroRevisionRequest(id string, revision int64, ) *RestoreOqlMacroRevisionRequest`

NewRestoreOqlMacroRevisionRequest instantiates a new RestoreOqlMacroRevisionRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRestoreOqlMacroRevisionRequestWithDefaults

`func NewRestoreOqlMacroRevisionRequestWithDefaults() *RestoreOqlMacroRevisionRequest`

NewRestoreOqlMacroRevisionRequestWithDefaults instantiates a new RestoreOqlMacroRevisionRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *RestoreOqlMacroRevisionRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RestoreOqlMacroRevisionRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RestoreOqlMacroRevisionRequest) SetId(v string)`

SetId sets Id field to given value.


### GetRevision

`func (o *RestoreOqlMacroRevisionRequest) GetRevision() int64`

GetRevision returns the Revision field if non-nil, zero value otherwise.

### GetRevisionOk

`func (o *RestoreOqlMacroRevisionRequest) GetRevisionOk() (*int64, bool)`

GetRevisionOk returns a tuple with the Revision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRevision

`func (o *RestoreOqlMacroRevisionRequest) SetRevision(v int64)`

SetRevision sets Revision field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


