# User

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Username** | **string** |  | 
**Type** | [**UserType**](UserType.md) |  | 
**OrgAdmin** | **bool** | Whether the user is an organization admin. | 
**Teams** | Pointer to [**[]UserTeam**](UserTeam.md) | The teams the user is in. Not returned when creating a user. | [optional] 
**Factory** | Pointer to [**Factory**](Factory.md) |  | [optional] 

## Methods

### NewUser

`func NewUser(id string, username string, type_ UserType, orgAdmin bool, ) *User`

NewUser instantiates a new User object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUserWithDefaults

`func NewUserWithDefaults() *User`

NewUserWithDefaults instantiates a new User object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *User) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *User) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *User) SetId(v string)`

SetId sets Id field to given value.


### GetUsername

`func (o *User) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *User) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *User) SetUsername(v string)`

SetUsername sets Username field to given value.


### GetType

`func (o *User) GetType() UserType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *User) GetTypeOk() (*UserType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *User) SetType(v UserType)`

SetType sets Type field to given value.


### GetOrgAdmin

`func (o *User) GetOrgAdmin() bool`

GetOrgAdmin returns the OrgAdmin field if non-nil, zero value otherwise.

### GetOrgAdminOk

`func (o *User) GetOrgAdminOk() (*bool, bool)`

GetOrgAdminOk returns a tuple with the OrgAdmin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgAdmin

`func (o *User) SetOrgAdmin(v bool)`

SetOrgAdmin sets OrgAdmin field to given value.


### GetTeams

`func (o *User) GetTeams() []UserTeam`

GetTeams returns the Teams field if non-nil, zero value otherwise.

### GetTeamsOk

`func (o *User) GetTeamsOk() (*[]UserTeam, bool)`

GetTeamsOk returns a tuple with the Teams field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTeams

`func (o *User) SetTeams(v []UserTeam)`

SetTeams sets Teams field to given value.

### HasTeams

`func (o *User) HasTeams() bool`

HasTeams returns a boolean if a field has been set.

### GetFactory

`func (o *User) GetFactory() Factory`

GetFactory returns the Factory field if non-nil, zero value otherwise.

### GetFactoryOk

`func (o *User) GetFactoryOk() (*Factory, bool)`

GetFactoryOk returns a tuple with the Factory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFactory

`func (o *User) SetFactory(v Factory)`

SetFactory sets Factory field to given value.

### HasFactory

`func (o *User) HasFactory() bool`

HasFactory returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


