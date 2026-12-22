# CloneDashboardRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SourceDashboardId** | **string** |  | 
**Name** | **string** |  | 
**Description** | Pointer to **string** | Copied from the source when omitted. | [optional] 
**Private** | Pointer to **bool** |  | [optional] [default to false]
**NumColumns** | Pointer to **int32** | Copied from the source when omitted. | [optional] 
**Variables** | Pointer to [**[]DashboardVariable**](DashboardVariable.md) | Copied from the source when omitted. | [optional] 
**UsergroupIds** | Pointer to **[]string** | User groups (teams) of your organization to attach. | [optional] 
**ModuleNameReplacements** | Pointer to **map[string]string** | New module names keyed by the exact source module name. | [optional] 

## Methods

### NewCloneDashboardRequest

`func NewCloneDashboardRequest(sourceDashboardId string, name string, ) *CloneDashboardRequest`

NewCloneDashboardRequest instantiates a new CloneDashboardRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloneDashboardRequestWithDefaults

`func NewCloneDashboardRequestWithDefaults() *CloneDashboardRequest`

NewCloneDashboardRequestWithDefaults instantiates a new CloneDashboardRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSourceDashboardId

`func (o *CloneDashboardRequest) GetSourceDashboardId() string`

GetSourceDashboardId returns the SourceDashboardId field if non-nil, zero value otherwise.

### GetSourceDashboardIdOk

`func (o *CloneDashboardRequest) GetSourceDashboardIdOk() (*string, bool)`

GetSourceDashboardIdOk returns a tuple with the SourceDashboardId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceDashboardId

`func (o *CloneDashboardRequest) SetSourceDashboardId(v string)`

SetSourceDashboardId sets SourceDashboardId field to given value.


### GetName

`func (o *CloneDashboardRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CloneDashboardRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CloneDashboardRequest) SetName(v string)`

SetName sets Name field to given value.


### GetDescription

`func (o *CloneDashboardRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *CloneDashboardRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *CloneDashboardRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *CloneDashboardRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetPrivate

`func (o *CloneDashboardRequest) GetPrivate() bool`

GetPrivate returns the Private field if non-nil, zero value otherwise.

### GetPrivateOk

`func (o *CloneDashboardRequest) GetPrivateOk() (*bool, bool)`

GetPrivateOk returns a tuple with the Private field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivate

`func (o *CloneDashboardRequest) SetPrivate(v bool)`

SetPrivate sets Private field to given value.

### HasPrivate

`func (o *CloneDashboardRequest) HasPrivate() bool`

HasPrivate returns a boolean if a field has been set.

### GetNumColumns

`func (o *CloneDashboardRequest) GetNumColumns() int32`

GetNumColumns returns the NumColumns field if non-nil, zero value otherwise.

### GetNumColumnsOk

`func (o *CloneDashboardRequest) GetNumColumnsOk() (*int32, bool)`

GetNumColumnsOk returns a tuple with the NumColumns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumColumns

`func (o *CloneDashboardRequest) SetNumColumns(v int32)`

SetNumColumns sets NumColumns field to given value.

### HasNumColumns

`func (o *CloneDashboardRequest) HasNumColumns() bool`

HasNumColumns returns a boolean if a field has been set.

### GetVariables

`func (o *CloneDashboardRequest) GetVariables() []DashboardVariable`

GetVariables returns the Variables field if non-nil, zero value otherwise.

### GetVariablesOk

`func (o *CloneDashboardRequest) GetVariablesOk() (*[]DashboardVariable, bool)`

GetVariablesOk returns a tuple with the Variables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVariables

`func (o *CloneDashboardRequest) SetVariables(v []DashboardVariable)`

SetVariables sets Variables field to given value.

### HasVariables

`func (o *CloneDashboardRequest) HasVariables() bool`

HasVariables returns a boolean if a field has been set.

### GetUsergroupIds

`func (o *CloneDashboardRequest) GetUsergroupIds() []string`

GetUsergroupIds returns the UsergroupIds field if non-nil, zero value otherwise.

### GetUsergroupIdsOk

`func (o *CloneDashboardRequest) GetUsergroupIdsOk() (*[]string, bool)`

GetUsergroupIdsOk returns a tuple with the UsergroupIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsergroupIds

`func (o *CloneDashboardRequest) SetUsergroupIds(v []string)`

SetUsergroupIds sets UsergroupIds field to given value.

### HasUsergroupIds

`func (o *CloneDashboardRequest) HasUsergroupIds() bool`

HasUsergroupIds returns a boolean if a field has been set.

### GetModuleNameReplacements

`func (o *CloneDashboardRequest) GetModuleNameReplacements() map[string]string`

GetModuleNameReplacements returns the ModuleNameReplacements field if non-nil, zero value otherwise.

### GetModuleNameReplacementsOk

`func (o *CloneDashboardRequest) GetModuleNameReplacementsOk() (*map[string]string, bool)`

GetModuleNameReplacementsOk returns a tuple with the ModuleNameReplacements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModuleNameReplacements

`func (o *CloneDashboardRequest) SetModuleNameReplacements(v map[string]string)`

SetModuleNameReplacements sets ModuleNameReplacements field to given value.

### HasModuleNameReplacements

`func (o *CloneDashboardRequest) HasModuleNameReplacements() bool`

HasModuleNameReplacements returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


