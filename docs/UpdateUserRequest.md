# UpdateUserRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**OrgAdmin** | **bool** |  | 

## Methods

### NewUpdateUserRequest

`func NewUpdateUserRequest(id string, orgAdmin bool, ) *UpdateUserRequest`

NewUpdateUserRequest instantiates a new UpdateUserRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateUserRequestWithDefaults

`func NewUpdateUserRequestWithDefaults() *UpdateUserRequest`

NewUpdateUserRequestWithDefaults instantiates a new UpdateUserRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *UpdateUserRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *UpdateUserRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *UpdateUserRequest) SetId(v string)`

SetId sets Id field to given value.


### GetOrgAdmin

`func (o *UpdateUserRequest) GetOrgAdmin() bool`

GetOrgAdmin returns the OrgAdmin field if non-nil, zero value otherwise.

### GetOrgAdminOk

`func (o *UpdateUserRequest) GetOrgAdminOk() (*bool, bool)`

GetOrgAdminOk returns a tuple with the OrgAdmin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgAdmin

`func (o *UpdateUserRequest) SetOrgAdmin(v bool)`

SetOrgAdmin sets OrgAdmin field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


