# GetPageRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**UrlSlug** | Pointer to **string** |  | [optional] 
**Revision** | Pointer to **int64** | A specific revision from the page&#39;s history. | [optional] 
**Draft** | Pointer to **bool** | Return the most recently written revision instead of the active one. | [optional] 

## Methods

### NewGetPageRequest

`func NewGetPageRequest() *GetPageRequest`

NewGetPageRequest instantiates a new GetPageRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetPageRequestWithDefaults

`func NewGetPageRequestWithDefaults() *GetPageRequest`

NewGetPageRequestWithDefaults instantiates a new GetPageRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *GetPageRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *GetPageRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *GetPageRequest) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *GetPageRequest) HasId() bool`

HasId returns a boolean if a field has been set.

### GetUrlSlug

`func (o *GetPageRequest) GetUrlSlug() string`

GetUrlSlug returns the UrlSlug field if non-nil, zero value otherwise.

### GetUrlSlugOk

`func (o *GetPageRequest) GetUrlSlugOk() (*string, bool)`

GetUrlSlugOk returns a tuple with the UrlSlug field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrlSlug

`func (o *GetPageRequest) SetUrlSlug(v string)`

SetUrlSlug sets UrlSlug field to given value.

### HasUrlSlug

`func (o *GetPageRequest) HasUrlSlug() bool`

HasUrlSlug returns a boolean if a field has been set.

### GetRevision

`func (o *GetPageRequest) GetRevision() int64`

GetRevision returns the Revision field if non-nil, zero value otherwise.

### GetRevisionOk

`func (o *GetPageRequest) GetRevisionOk() (*int64, bool)`

GetRevisionOk returns a tuple with the Revision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRevision

`func (o *GetPageRequest) SetRevision(v int64)`

SetRevision sets Revision field to given value.

### HasRevision

`func (o *GetPageRequest) HasRevision() bool`

HasRevision returns a boolean if a field has been set.

### GetDraft

`func (o *GetPageRequest) GetDraft() bool`

GetDraft returns the Draft field if non-nil, zero value otherwise.

### GetDraftOk

`func (o *GetPageRequest) GetDraftOk() (*bool, bool)`

GetDraftOk returns a tuple with the Draft field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDraft

`func (o *GetPageRequest) SetDraft(v bool)`

SetDraft sets Draft field to given value.

### HasDraft

`func (o *GetPageRequest) HasDraft() bool`

HasDraft returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


