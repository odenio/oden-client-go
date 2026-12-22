# Dashboard

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**VersionId** | Pointer to **string** |  | [optional] [readonly] 
**Name** | **string** |  | 
**Description** | Pointer to **NullableString** |  | [optional] 
**NumColumns** | **int32** | Number of layout columns modules are placed in. | 
**Private** | **bool** | A private dashboard is only listed for its creator. | 
**Creator** | Pointer to **string** | Username of the creator. | [optional] [readonly] 
**OrganizationId** | **string** |  | [readonly] 
**Variables** | Pointer to [**[]DashboardVariable**](DashboardVariable.md) |  | [optional] 
**Usergroups** | Pointer to [**[]DashboardUsergroupsInner**](DashboardUsergroupsInner.md) | Teams the dashboard is shared with. Returned by &#x60;search_dashboards&#x60;, &#x60;create_dashboard&#x60; and &#x60;update_dashboard&#x60;.  | [optional] 
**Modules** | Pointer to [**[]DashboardModule**](DashboardModule.md) |  | [optional] 

## Methods

### NewDashboard

`func NewDashboard(id string, name string, numColumns int32, private bool, organizationId string, ) *Dashboard`

NewDashboard instantiates a new Dashboard object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDashboardWithDefaults

`func NewDashboardWithDefaults() *Dashboard`

NewDashboardWithDefaults instantiates a new Dashboard object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Dashboard) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Dashboard) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Dashboard) SetId(v string)`

SetId sets Id field to given value.


### GetVersionId

`func (o *Dashboard) GetVersionId() string`

GetVersionId returns the VersionId field if non-nil, zero value otherwise.

### GetVersionIdOk

`func (o *Dashboard) GetVersionIdOk() (*string, bool)`

GetVersionIdOk returns a tuple with the VersionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersionId

`func (o *Dashboard) SetVersionId(v string)`

SetVersionId sets VersionId field to given value.

### HasVersionId

`func (o *Dashboard) HasVersionId() bool`

HasVersionId returns a boolean if a field has been set.

### GetName

`func (o *Dashboard) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *Dashboard) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *Dashboard) SetName(v string)`

SetName sets Name field to given value.


### GetDescription

`func (o *Dashboard) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *Dashboard) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *Dashboard) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *Dashboard) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### SetDescriptionNil

`func (o *Dashboard) SetDescriptionNil(b bool)`

 SetDescriptionNil sets the value for Description to be an explicit nil

### UnsetDescription
`func (o *Dashboard) UnsetDescription()`

UnsetDescription ensures that no value is present for Description, not even an explicit nil
### GetNumColumns

`func (o *Dashboard) GetNumColumns() int32`

GetNumColumns returns the NumColumns field if non-nil, zero value otherwise.

### GetNumColumnsOk

`func (o *Dashboard) GetNumColumnsOk() (*int32, bool)`

GetNumColumnsOk returns a tuple with the NumColumns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumColumns

`func (o *Dashboard) SetNumColumns(v int32)`

SetNumColumns sets NumColumns field to given value.


### GetPrivate

`func (o *Dashboard) GetPrivate() bool`

GetPrivate returns the Private field if non-nil, zero value otherwise.

### GetPrivateOk

`func (o *Dashboard) GetPrivateOk() (*bool, bool)`

GetPrivateOk returns a tuple with the Private field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivate

`func (o *Dashboard) SetPrivate(v bool)`

SetPrivate sets Private field to given value.


### GetCreator

`func (o *Dashboard) GetCreator() string`

GetCreator returns the Creator field if non-nil, zero value otherwise.

### GetCreatorOk

`func (o *Dashboard) GetCreatorOk() (*string, bool)`

GetCreatorOk returns a tuple with the Creator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreator

`func (o *Dashboard) SetCreator(v string)`

SetCreator sets Creator field to given value.

### HasCreator

`func (o *Dashboard) HasCreator() bool`

HasCreator returns a boolean if a field has been set.

### GetOrganizationId

`func (o *Dashboard) GetOrganizationId() string`

GetOrganizationId returns the OrganizationId field if non-nil, zero value otherwise.

### GetOrganizationIdOk

`func (o *Dashboard) GetOrganizationIdOk() (*string, bool)`

GetOrganizationIdOk returns a tuple with the OrganizationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationId

`func (o *Dashboard) SetOrganizationId(v string)`

SetOrganizationId sets OrganizationId field to given value.


### GetVariables

`func (o *Dashboard) GetVariables() []DashboardVariable`

GetVariables returns the Variables field if non-nil, zero value otherwise.

### GetVariablesOk

`func (o *Dashboard) GetVariablesOk() (*[]DashboardVariable, bool)`

GetVariablesOk returns a tuple with the Variables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVariables

`func (o *Dashboard) SetVariables(v []DashboardVariable)`

SetVariables sets Variables field to given value.

### HasVariables

`func (o *Dashboard) HasVariables() bool`

HasVariables returns a boolean if a field has been set.

### GetUsergroups

`func (o *Dashboard) GetUsergroups() []DashboardUsergroupsInner`

GetUsergroups returns the Usergroups field if non-nil, zero value otherwise.

### GetUsergroupsOk

`func (o *Dashboard) GetUsergroupsOk() (*[]DashboardUsergroupsInner, bool)`

GetUsergroupsOk returns a tuple with the Usergroups field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsergroups

`func (o *Dashboard) SetUsergroups(v []DashboardUsergroupsInner)`

SetUsergroups sets Usergroups field to given value.

### HasUsergroups

`func (o *Dashboard) HasUsergroups() bool`

HasUsergroups returns a boolean if a field has been set.

### GetModules

`func (o *Dashboard) GetModules() []DashboardModule`

GetModules returns the Modules field if non-nil, zero value otherwise.

### GetModulesOk

`func (o *Dashboard) GetModulesOk() (*[]DashboardModule, bool)`

GetModulesOk returns a tuple with the Modules field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModules

`func (o *Dashboard) SetModules(v []DashboardModule)`

SetModules sets Modules field to given value.

### HasModules

`func (o *Dashboard) HasModules() bool`

HasModules returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


