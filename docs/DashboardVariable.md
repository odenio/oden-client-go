# DashboardVariable

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Label** | **string** |  | 
**Oql** | **string** |  | 
**Description** | Pointer to **NullableString** |  | [optional] 

## Methods

### NewDashboardVariable

`func NewDashboardVariable(label string, oql string, ) *DashboardVariable`

NewDashboardVariable instantiates a new DashboardVariable object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDashboardVariableWithDefaults

`func NewDashboardVariableWithDefaults() *DashboardVariable`

NewDashboardVariableWithDefaults instantiates a new DashboardVariable object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLabel

`func (o *DashboardVariable) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *DashboardVariable) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *DashboardVariable) SetLabel(v string)`

SetLabel sets Label field to given value.


### GetOql

`func (o *DashboardVariable) GetOql() string`

GetOql returns the Oql field if non-nil, zero value otherwise.

### GetOqlOk

`func (o *DashboardVariable) GetOqlOk() (*string, bool)`

GetOqlOk returns a tuple with the Oql field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOql

`func (o *DashboardVariable) SetOql(v string)`

SetOql sets Oql field to given value.


### GetDescription

`func (o *DashboardVariable) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *DashboardVariable) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *DashboardVariable) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *DashboardVariable) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### SetDescriptionNil

`func (o *DashboardVariable) SetDescriptionNil(b bool)`

 SetDescriptionNil sets the value for Description to be an explicit nil

### UnsetDescription
`func (o *DashboardVariable) UnsetDescription()`

UnsetDescription ensures that no value is present for Description, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


