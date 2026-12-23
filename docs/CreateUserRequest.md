# CreateUserRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Username** | **string** | The user&#39;s email address. | 
**OrgAdmin** | Pointer to **bool** |  | [optional] [default to false]

## Methods

### NewCreateUserRequest

`func NewCreateUserRequest(username string, ) *CreateUserRequest`

NewCreateUserRequest instantiates a new CreateUserRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateUserRequestWithDefaults

`func NewCreateUserRequestWithDefaults() *CreateUserRequest`

NewCreateUserRequestWithDefaults instantiates a new CreateUserRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUsername

`func (o *CreateUserRequest) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *CreateUserRequest) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *CreateUserRequest) SetUsername(v string)`

SetUsername sets Username field to given value.


### GetOrgAdmin

`func (o *CreateUserRequest) GetOrgAdmin() bool`

GetOrgAdmin returns the OrgAdmin field if non-nil, zero value otherwise.

### GetOrgAdminOk

`func (o *CreateUserRequest) GetOrgAdminOk() (*bool, bool)`

GetOrgAdminOk returns a tuple with the OrgAdmin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgAdmin

`func (o *CreateUserRequest) SetOrgAdmin(v bool)`

SetOrgAdmin sets OrgAdmin field to given value.

### HasOrgAdmin

`func (o *CreateUserRequest) HasOrgAdmin() bool`

HasOrgAdmin returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


