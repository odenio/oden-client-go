# Shift

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **int32** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**Description** | Pointer to **string** |  | [optional] 
**StartHour** | Pointer to **int32** | Hour of day the shift starts, in the factory&#39;s timezone. | [optional] 
**StartMinute** | Pointer to **int32** | Minute of the hour the shift starts. Defaults to 0 for a new shift. | [optional] 
**LengthMinutes** | Pointer to **int32** | Duration of the shift in minutes. | [optional] 
**FirstShift** | Pointer to **bool** | Whether this is the first shift of the day. At most one per group; defaults to false for a new shift. | [optional] 

## Methods

### NewShift

`func NewShift() *Shift`

NewShift instantiates a new Shift object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewShiftWithDefaults

`func NewShiftWithDefaults() *Shift`

NewShiftWithDefaults instantiates a new Shift object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Shift) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Shift) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Shift) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *Shift) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *Shift) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *Shift) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *Shift) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *Shift) HasName() bool`

HasName returns a boolean if a field has been set.

### GetDescription

`func (o *Shift) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *Shift) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *Shift) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *Shift) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetStartHour

`func (o *Shift) GetStartHour() int32`

GetStartHour returns the StartHour field if non-nil, zero value otherwise.

### GetStartHourOk

`func (o *Shift) GetStartHourOk() (*int32, bool)`

GetStartHourOk returns a tuple with the StartHour field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartHour

`func (o *Shift) SetStartHour(v int32)`

SetStartHour sets StartHour field to given value.

### HasStartHour

`func (o *Shift) HasStartHour() bool`

HasStartHour returns a boolean if a field has been set.

### GetStartMinute

`func (o *Shift) GetStartMinute() int32`

GetStartMinute returns the StartMinute field if non-nil, zero value otherwise.

### GetStartMinuteOk

`func (o *Shift) GetStartMinuteOk() (*int32, bool)`

GetStartMinuteOk returns a tuple with the StartMinute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartMinute

`func (o *Shift) SetStartMinute(v int32)`

SetStartMinute sets StartMinute field to given value.

### HasStartMinute

`func (o *Shift) HasStartMinute() bool`

HasStartMinute returns a boolean if a field has been set.

### GetLengthMinutes

`func (o *Shift) GetLengthMinutes() int32`

GetLengthMinutes returns the LengthMinutes field if non-nil, zero value otherwise.

### GetLengthMinutesOk

`func (o *Shift) GetLengthMinutesOk() (*int32, bool)`

GetLengthMinutesOk returns a tuple with the LengthMinutes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLengthMinutes

`func (o *Shift) SetLengthMinutes(v int32)`

SetLengthMinutes sets LengthMinutes field to given value.

### HasLengthMinutes

`func (o *Shift) HasLengthMinutes() bool`

HasLengthMinutes returns a boolean if a field has been set.

### GetFirstShift

`func (o *Shift) GetFirstShift() bool`

GetFirstShift returns the FirstShift field if non-nil, zero value otherwise.

### GetFirstShiftOk

`func (o *Shift) GetFirstShiftOk() (*bool, bool)`

GetFirstShiftOk returns a tuple with the FirstShift field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstShift

`func (o *Shift) SetFirstShift(v bool)`

SetFirstShift sets FirstShift field to given value.

### HasFirstShift

`func (o *Shift) HasFirstShift() bool`

HasFirstShift returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


