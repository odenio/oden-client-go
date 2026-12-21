# SetMetricGroupRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The group to update. Omit to create. | [optional] 
**Name** | Pointer to **string** | Display name. Required on create. | [optional] 
**Description** | Pointer to **string** |  | [optional] 
**UnitKindOfQuantity** | Pointer to **string** | What the group measures. A metric can only be mapped into a group whose kind matches the kind of the metric&#39;s unit.  | [optional] 

## Methods

### NewSetMetricGroupRequest

`func NewSetMetricGroupRequest() *SetMetricGroupRequest`

NewSetMetricGroupRequest instantiates a new SetMetricGroupRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSetMetricGroupRequestWithDefaults

`func NewSetMetricGroupRequestWithDefaults() *SetMetricGroupRequest`

NewSetMetricGroupRequestWithDefaults instantiates a new SetMetricGroupRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SetMetricGroupRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SetMetricGroupRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SetMetricGroupRequest) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SetMetricGroupRequest) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *SetMetricGroupRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SetMetricGroupRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SetMetricGroupRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SetMetricGroupRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### GetDescription

`func (o *SetMetricGroupRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *SetMetricGroupRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *SetMetricGroupRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *SetMetricGroupRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetUnitKindOfQuantity

`func (o *SetMetricGroupRequest) GetUnitKindOfQuantity() string`

GetUnitKindOfQuantity returns the UnitKindOfQuantity field if non-nil, zero value otherwise.

### GetUnitKindOfQuantityOk

`func (o *SetMetricGroupRequest) GetUnitKindOfQuantityOk() (*string, bool)`

GetUnitKindOfQuantityOk returns a tuple with the UnitKindOfQuantity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnitKindOfQuantity

`func (o *SetMetricGroupRequest) SetUnitKindOfQuantity(v string)`

SetUnitKindOfQuantity sets UnitKindOfQuantity field to given value.

### HasUnitKindOfQuantity

`func (o *SetMetricGroupRequest) HasUnitKindOfQuantity() bool`

HasUnitKindOfQuantity returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


