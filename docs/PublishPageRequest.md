# PublishPageRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Revision** | Pointer to **int64** | The revision to publish. Defaults to the latest revision. | [optional] 

## Methods

### NewPublishPageRequest

`func NewPublishPageRequest(id string, ) *PublishPageRequest`

NewPublishPageRequest instantiates a new PublishPageRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPublishPageRequestWithDefaults

`func NewPublishPageRequestWithDefaults() *PublishPageRequest`

NewPublishPageRequestWithDefaults instantiates a new PublishPageRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *PublishPageRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *PublishPageRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *PublishPageRequest) SetId(v string)`

SetId sets Id field to given value.


### GetRevision

`func (o *PublishPageRequest) GetRevision() int64`

GetRevision returns the Revision field if non-nil, zero value otherwise.

### GetRevisionOk

`func (o *PublishPageRequest) GetRevisionOk() (*int64, bool)`

GetRevisionOk returns a tuple with the Revision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRevision

`func (o *PublishPageRequest) SetRevision(v int64)`

SetRevision sets Revision field to given value.

### HasRevision

`func (o *PublishPageRequest) HasRevision() bool`

HasRevision returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


