# ShiftGroup

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **int32** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**Description** | Pointer to **string** |  | [optional] 
**Factory** | Pointer to [**Factory**](Factory.md) |  | [optional] 
**Days** | Pointer to **[]int32** | ISO weekdays, 1 &#x3D; Monday through 7 &#x3D; Sunday. At least one. | [optional] 
**Lines** | Pointer to [**[]Line**](Line.md) | Lines of the group&#39;s factory the group applies to, each by &#x60;id&#x60; or &#x60;name&#x60;. On set, replaces the group&#39;s current lines.  | [optional] 
**Primary** | Pointer to **bool** | Whether this is the primary shift group of its lines. Defaults to false on create. | [optional] 
**Timezone** | Pointer to **string** | The factory&#39;s timezone, in which shift times are expressed. | [optional] [readonly] 
**Shifts** | Pointer to [**[]Shift**](Shift.md) | The group&#39;s shifts, ordered by id. On set, the complete list; existing shifts not listed are deleted.  | [optional] 

## Methods

### NewShiftGroup

`func NewShiftGroup() *ShiftGroup`

NewShiftGroup instantiates a new ShiftGroup object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewShiftGroupWithDefaults

`func NewShiftGroupWithDefaults() *ShiftGroup`

NewShiftGroupWithDefaults instantiates a new ShiftGroup object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ShiftGroup) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ShiftGroup) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ShiftGroup) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *ShiftGroup) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *ShiftGroup) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ShiftGroup) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ShiftGroup) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ShiftGroup) HasName() bool`

HasName returns a boolean if a field has been set.

### GetDescription

`func (o *ShiftGroup) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ShiftGroup) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ShiftGroup) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *ShiftGroup) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetFactory

`func (o *ShiftGroup) GetFactory() Factory`

GetFactory returns the Factory field if non-nil, zero value otherwise.

### GetFactoryOk

`func (o *ShiftGroup) GetFactoryOk() (*Factory, bool)`

GetFactoryOk returns a tuple with the Factory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFactory

`func (o *ShiftGroup) SetFactory(v Factory)`

SetFactory sets Factory field to given value.

### HasFactory

`func (o *ShiftGroup) HasFactory() bool`

HasFactory returns a boolean if a field has been set.

### GetDays

`func (o *ShiftGroup) GetDays() []int32`

GetDays returns the Days field if non-nil, zero value otherwise.

### GetDaysOk

`func (o *ShiftGroup) GetDaysOk() (*[]int32, bool)`

GetDaysOk returns a tuple with the Days field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDays

`func (o *ShiftGroup) SetDays(v []int32)`

SetDays sets Days field to given value.

### HasDays

`func (o *ShiftGroup) HasDays() bool`

HasDays returns a boolean if a field has been set.

### GetLines

`func (o *ShiftGroup) GetLines() []Line`

GetLines returns the Lines field if non-nil, zero value otherwise.

### GetLinesOk

`func (o *ShiftGroup) GetLinesOk() (*[]Line, bool)`

GetLinesOk returns a tuple with the Lines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLines

`func (o *ShiftGroup) SetLines(v []Line)`

SetLines sets Lines field to given value.

### HasLines

`func (o *ShiftGroup) HasLines() bool`

HasLines returns a boolean if a field has been set.

### GetPrimary

`func (o *ShiftGroup) GetPrimary() bool`

GetPrimary returns the Primary field if non-nil, zero value otherwise.

### GetPrimaryOk

`func (o *ShiftGroup) GetPrimaryOk() (*bool, bool)`

GetPrimaryOk returns a tuple with the Primary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrimary

`func (o *ShiftGroup) SetPrimary(v bool)`

SetPrimary sets Primary field to given value.

### HasPrimary

`func (o *ShiftGroup) HasPrimary() bool`

HasPrimary returns a boolean if a field has been set.

### GetTimezone

`func (o *ShiftGroup) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *ShiftGroup) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *ShiftGroup) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.

### HasTimezone

`func (o *ShiftGroup) HasTimezone() bool`

HasTimezone returns a boolean if a field has been set.

### GetShifts

`func (o *ShiftGroup) GetShifts() []Shift`

GetShifts returns the Shifts field if non-nil, zero value otherwise.

### GetShiftsOk

`func (o *ShiftGroup) GetShiftsOk() (*[]Shift, bool)`

GetShiftsOk returns a tuple with the Shifts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShifts

`func (o *ShiftGroup) SetShifts(v []Shift)`

SetShifts sets Shifts field to given value.

### HasShifts

`func (o *ShiftGroup) HasShifts() bool`

HasShifts returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


