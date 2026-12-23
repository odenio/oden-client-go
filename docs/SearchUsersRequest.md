# SearchUsersRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**Username** | Pointer to **string** |  | [optional] 
**Type** | Pointer to [**UserType**](UserType.md) |  | [optional] 
**OrgAdmin** | Pointer to **bool** |  | [optional] 

## Methods

### NewSearchUsersRequest

`func NewSearchUsersRequest() *SearchUsersRequest`

NewSearchUsersRequest instantiates a new SearchUsersRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSearchUsersRequestWithDefaults

`func NewSearchUsersRequestWithDefaults() *SearchUsersRequest`

NewSearchUsersRequestWithDefaults instantiates a new SearchUsersRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SearchUsersRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SearchUsersRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SearchUsersRequest) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SearchUsersRequest) HasId() bool`

HasId returns a boolean if a field has been set.

### GetUsername

`func (o *SearchUsersRequest) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *SearchUsersRequest) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *SearchUsersRequest) SetUsername(v string)`

SetUsername sets Username field to given value.

### HasUsername

`func (o *SearchUsersRequest) HasUsername() bool`

HasUsername returns a boolean if a field has been set.

### GetType

`func (o *SearchUsersRequest) GetType() UserType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SearchUsersRequest) GetTypeOk() (*UserType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SearchUsersRequest) SetType(v UserType)`

SetType sets Type field to given value.

### HasType

`func (o *SearchUsersRequest) HasType() bool`

HasType returns a boolean if a field has been set.

### GetOrgAdmin

`func (o *SearchUsersRequest) GetOrgAdmin() bool`

GetOrgAdmin returns the OrgAdmin field if non-nil, zero value otherwise.

### GetOrgAdminOk

`func (o *SearchUsersRequest) GetOrgAdminOk() (*bool, bool)`

GetOrgAdminOk returns a tuple with the OrgAdmin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgAdmin

`func (o *SearchUsersRequest) SetOrgAdmin(v bool)`

SetOrgAdmin sets OrgAdmin field to given value.

### HasOrgAdmin

`func (o *SearchUsersRequest) HasOrgAdmin() bool`

HasOrgAdmin returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


