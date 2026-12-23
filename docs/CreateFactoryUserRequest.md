# CreateFactoryUserRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Username** | **string** |  | 
**Password** | **string** |  | 
**Factory** | [**Factory**](Factory.md) |  | 

## Methods

### NewCreateFactoryUserRequest

`func NewCreateFactoryUserRequest(type_ string, username string, password string, factory Factory, ) *CreateFactoryUserRequest`

NewCreateFactoryUserRequest instantiates a new CreateFactoryUserRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateFactoryUserRequestWithDefaults

`func NewCreateFactoryUserRequestWithDefaults() *CreateFactoryUserRequest`

NewCreateFactoryUserRequestWithDefaults instantiates a new CreateFactoryUserRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *CreateFactoryUserRequest) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CreateFactoryUserRequest) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CreateFactoryUserRequest) SetType(v string)`

SetType sets Type field to given value.


### GetUsername

`func (o *CreateFactoryUserRequest) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *CreateFactoryUserRequest) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *CreateFactoryUserRequest) SetUsername(v string)`

SetUsername sets Username field to given value.


### GetPassword

`func (o *CreateFactoryUserRequest) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *CreateFactoryUserRequest) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *CreateFactoryUserRequest) SetPassword(v string)`

SetPassword sets Password field to given value.


### GetFactory

`func (o *CreateFactoryUserRequest) GetFactory() Factory`

GetFactory returns the Factory field if non-nil, zero value otherwise.

### GetFactoryOk

`func (o *CreateFactoryUserRequest) GetFactoryOk() (*Factory, bool)`

GetFactoryOk returns a tuple with the Factory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFactory

`func (o *CreateFactoryUserRequest) SetFactory(v Factory)`

SetFactory sets Factory field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


