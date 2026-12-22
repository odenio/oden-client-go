# CreateDashboardRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** |  | 
**Description** | Pointer to **string** |  | [optional] 
**Private** | Pointer to **bool** |  | [optional] [default to false]
**NumColumns** | Pointer to **int32** |  | [optional] [default to 2]
**Variables** | Pointer to [**[]DashboardVariable**](DashboardVariable.md) |  | [optional] 
**UsergroupIds** | Pointer to **[]string** | User groups (teams) of your organization to attach. | [optional] 

## Methods

### NewCreateDashboardRequest

`func NewCreateDashboardRequest(name string, ) *CreateDashboardRequest`

NewCreateDashboardRequest instantiates a new CreateDashboardRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateDashboardRequestWithDefaults

`func NewCreateDashboardRequestWithDefaults() *CreateDashboardRequest`

NewCreateDashboardRequestWithDefaults instantiates a new CreateDashboardRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *CreateDashboardRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CreateDashboardRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CreateDashboardRequest) SetName(v string)`

SetName sets Name field to given value.


### GetDescription

`func (o *CreateDashboardRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *CreateDashboardRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *CreateDashboardRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *CreateDashboardRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetPrivate

`func (o *CreateDashboardRequest) GetPrivate() bool`

GetPrivate returns the Private field if non-nil, zero value otherwise.

### GetPrivateOk

`func (o *CreateDashboardRequest) GetPrivateOk() (*bool, bool)`

GetPrivateOk returns a tuple with the Private field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivate

`func (o *CreateDashboardRequest) SetPrivate(v bool)`

SetPrivate sets Private field to given value.

### HasPrivate

`func (o *CreateDashboardRequest) HasPrivate() bool`

HasPrivate returns a boolean if a field has been set.

### GetNumColumns

`func (o *CreateDashboardRequest) GetNumColumns() int32`

GetNumColumns returns the NumColumns field if non-nil, zero value otherwise.

### GetNumColumnsOk

`func (o *CreateDashboardRequest) GetNumColumnsOk() (*int32, bool)`

GetNumColumnsOk returns a tuple with the NumColumns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumColumns

`func (o *CreateDashboardRequest) SetNumColumns(v int32)`

SetNumColumns sets NumColumns field to given value.

### HasNumColumns

`func (o *CreateDashboardRequest) HasNumColumns() bool`

HasNumColumns returns a boolean if a field has been set.

### GetVariables

`func (o *CreateDashboardRequest) GetVariables() []DashboardVariable`

GetVariables returns the Variables field if non-nil, zero value otherwise.

### GetVariablesOk

`func (o *CreateDashboardRequest) GetVariablesOk() (*[]DashboardVariable, bool)`

GetVariablesOk returns a tuple with the Variables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVariables

`func (o *CreateDashboardRequest) SetVariables(v []DashboardVariable)`

SetVariables sets Variables field to given value.

### HasVariables

`func (o *CreateDashboardRequest) HasVariables() bool`

HasVariables returns a boolean if a field has been set.

### GetUsergroupIds

`func (o *CreateDashboardRequest) GetUsergroupIds() []string`

GetUsergroupIds returns the UsergroupIds field if non-nil, zero value otherwise.

### GetUsergroupIdsOk

`func (o *CreateDashboardRequest) GetUsergroupIdsOk() (*[]string, bool)`

GetUsergroupIdsOk returns a tuple with the UsergroupIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsergroupIds

`func (o *CreateDashboardRequest) SetUsergroupIds(v []string)`

SetUsergroupIds sets UsergroupIds field to given value.

### HasUsergroupIds

`func (o *CreateDashboardRequest) HasUsergroupIds() bool`

HasUsergroupIds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


