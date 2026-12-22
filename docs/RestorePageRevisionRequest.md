# RestorePageRevisionRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Revision** | **int64** | The revision whose content to restore. | 
**AsDraft** | Pointer to **bool** | Save the restored content as an unpublished draft. | [optional] [default to false]
**ExpectedRevision** | Pointer to **int64** | Refuse the write with 409 unless the page&#39;s latest revision is this number. | [optional] 

## Methods

### NewRestorePageRevisionRequest

`func NewRestorePageRevisionRequest(id string, revision int64, ) *RestorePageRevisionRequest`

NewRestorePageRevisionRequest instantiates a new RestorePageRevisionRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRestorePageRevisionRequestWithDefaults

`func NewRestorePageRevisionRequestWithDefaults() *RestorePageRevisionRequest`

NewRestorePageRevisionRequestWithDefaults instantiates a new RestorePageRevisionRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *RestorePageRevisionRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RestorePageRevisionRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RestorePageRevisionRequest) SetId(v string)`

SetId sets Id field to given value.


### GetRevision

`func (o *RestorePageRevisionRequest) GetRevision() int64`

GetRevision returns the Revision field if non-nil, zero value otherwise.

### GetRevisionOk

`func (o *RestorePageRevisionRequest) GetRevisionOk() (*int64, bool)`

GetRevisionOk returns a tuple with the Revision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRevision

`func (o *RestorePageRevisionRequest) SetRevision(v int64)`

SetRevision sets Revision field to given value.


### GetAsDraft

`func (o *RestorePageRevisionRequest) GetAsDraft() bool`

GetAsDraft returns the AsDraft field if non-nil, zero value otherwise.

### GetAsDraftOk

`func (o *RestorePageRevisionRequest) GetAsDraftOk() (*bool, bool)`

GetAsDraftOk returns a tuple with the AsDraft field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAsDraft

`func (o *RestorePageRevisionRequest) SetAsDraft(v bool)`

SetAsDraft sets AsDraft field to given value.

### HasAsDraft

`func (o *RestorePageRevisionRequest) HasAsDraft() bool`

HasAsDraft returns a boolean if a field has been set.

### GetExpectedRevision

`func (o *RestorePageRevisionRequest) GetExpectedRevision() int64`

GetExpectedRevision returns the ExpectedRevision field if non-nil, zero value otherwise.

### GetExpectedRevisionOk

`func (o *RestorePageRevisionRequest) GetExpectedRevisionOk() (*int64, bool)`

GetExpectedRevisionOk returns a tuple with the ExpectedRevision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpectedRevision

`func (o *RestorePageRevisionRequest) SetExpectedRevision(v int64)`

SetExpectedRevision sets ExpectedRevision field to given value.

### HasExpectedRevision

`func (o *RestorePageRevisionRequest) HasExpectedRevision() bool`

HasExpectedRevision returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


