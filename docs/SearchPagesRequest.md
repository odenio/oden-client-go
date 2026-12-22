# SearchPagesRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** | Case-insensitive substring of the page name. | [optional] 
**UrlSlug** | Pointer to **string** |  | [optional] 
**Label** | Pointer to **string** | Matches pages carrying this label value (in any group). | [optional] 
**Enabled** | Pointer to **bool** |  | [optional] 

## Methods

### NewSearchPagesRequest

`func NewSearchPagesRequest() *SearchPagesRequest`

NewSearchPagesRequest instantiates a new SearchPagesRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSearchPagesRequestWithDefaults

`func NewSearchPagesRequestWithDefaults() *SearchPagesRequest`

NewSearchPagesRequestWithDefaults instantiates a new SearchPagesRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SearchPagesRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SearchPagesRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SearchPagesRequest) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SearchPagesRequest) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *SearchPagesRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SearchPagesRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SearchPagesRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SearchPagesRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### GetUrlSlug

`func (o *SearchPagesRequest) GetUrlSlug() string`

GetUrlSlug returns the UrlSlug field if non-nil, zero value otherwise.

### GetUrlSlugOk

`func (o *SearchPagesRequest) GetUrlSlugOk() (*string, bool)`

GetUrlSlugOk returns a tuple with the UrlSlug field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrlSlug

`func (o *SearchPagesRequest) SetUrlSlug(v string)`

SetUrlSlug sets UrlSlug field to given value.

### HasUrlSlug

`func (o *SearchPagesRequest) HasUrlSlug() bool`

HasUrlSlug returns a boolean if a field has been set.

### GetLabel

`func (o *SearchPagesRequest) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *SearchPagesRequest) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *SearchPagesRequest) SetLabel(v string)`

SetLabel sets Label field to given value.

### HasLabel

`func (o *SearchPagesRequest) HasLabel() bool`

HasLabel returns a boolean if a field has been set.

### GetEnabled

`func (o *SearchPagesRequest) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *SearchPagesRequest) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *SearchPagesRequest) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *SearchPagesRequest) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


