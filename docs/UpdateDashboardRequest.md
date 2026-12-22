# UpdateDashboardRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Name** | Pointer to **string** |  | [optional] 
**Description** | Pointer to **string** | Send an empty string to clear. | [optional] 
**Private** | Pointer to **bool** |  | [optional] 
**NumColumns** | Pointer to **int32** |  | [optional] 
**Variables** | Pointer to [**[]DashboardVariable**](DashboardVariable.md) |  | [optional] 
**UsergroupIds** | Pointer to **[]string** | The complete new set of teams; omit to keep the current teams, send an empty list to detach them all.  | [optional] 

## Methods

### NewUpdateDashboardRequest

`func NewUpdateDashboardRequest(id string, ) *UpdateDashboardRequest`

NewUpdateDashboardRequest instantiates a new UpdateDashboardRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateDashboardRequestWithDefaults

`func NewUpdateDashboardRequestWithDefaults() *UpdateDashboardRequest`

NewUpdateDashboardRequestWithDefaults instantiates a new UpdateDashboardRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *UpdateDashboardRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *UpdateDashboardRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *UpdateDashboardRequest) SetId(v string)`

SetId sets Id field to given value.


### GetName

`func (o *UpdateDashboardRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *UpdateDashboardRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *UpdateDashboardRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *UpdateDashboardRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### GetDescription

`func (o *UpdateDashboardRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *UpdateDashboardRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *UpdateDashboardRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *UpdateDashboardRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetPrivate

`func (o *UpdateDashboardRequest) GetPrivate() bool`

GetPrivate returns the Private field if non-nil, zero value otherwise.

### GetPrivateOk

`func (o *UpdateDashboardRequest) GetPrivateOk() (*bool, bool)`

GetPrivateOk returns a tuple with the Private field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivate

`func (o *UpdateDashboardRequest) SetPrivate(v bool)`

SetPrivate sets Private field to given value.

### HasPrivate

`func (o *UpdateDashboardRequest) HasPrivate() bool`

HasPrivate returns a boolean if a field has been set.

### GetNumColumns

`func (o *UpdateDashboardRequest) GetNumColumns() int32`

GetNumColumns returns the NumColumns field if non-nil, zero value otherwise.

### GetNumColumnsOk

`func (o *UpdateDashboardRequest) GetNumColumnsOk() (*int32, bool)`

GetNumColumnsOk returns a tuple with the NumColumns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumColumns

`func (o *UpdateDashboardRequest) SetNumColumns(v int32)`

SetNumColumns sets NumColumns field to given value.

### HasNumColumns

`func (o *UpdateDashboardRequest) HasNumColumns() bool`

HasNumColumns returns a boolean if a field has been set.

### GetVariables

`func (o *UpdateDashboardRequest) GetVariables() []DashboardVariable`

GetVariables returns the Variables field if non-nil, zero value otherwise.

### GetVariablesOk

`func (o *UpdateDashboardRequest) GetVariablesOk() (*[]DashboardVariable, bool)`

GetVariablesOk returns a tuple with the Variables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVariables

`func (o *UpdateDashboardRequest) SetVariables(v []DashboardVariable)`

SetVariables sets Variables field to given value.

### HasVariables

`func (o *UpdateDashboardRequest) HasVariables() bool`

HasVariables returns a boolean if a field has been set.

### GetUsergroupIds

`func (o *UpdateDashboardRequest) GetUsergroupIds() []string`

GetUsergroupIds returns the UsergroupIds field if non-nil, zero value otherwise.

### GetUsergroupIdsOk

`func (o *UpdateDashboardRequest) GetUsergroupIdsOk() (*[]string, bool)`

GetUsergroupIdsOk returns a tuple with the UsergroupIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsergroupIds

`func (o *UpdateDashboardRequest) SetUsergroupIds(v []string)`

SetUsergroupIds sets UsergroupIds field to given value.

### HasUsergroupIds

`func (o *UpdateDashboardRequest) HasUsergroupIds() bool`

HasUsergroupIds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


