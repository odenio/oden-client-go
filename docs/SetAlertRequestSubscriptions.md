# SetAlertRequestSubscriptions

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Emails** | Pointer to **[]string** |  | [optional] 
**AutoSnoozeSeconds** | Pointer to **int32** |  | [optional] 
**OncePerViolation** | Pointer to **bool** |  | [optional] 

## Methods

### NewSetAlertRequestSubscriptions

`func NewSetAlertRequestSubscriptions() *SetAlertRequestSubscriptions`

NewSetAlertRequestSubscriptions instantiates a new SetAlertRequestSubscriptions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSetAlertRequestSubscriptionsWithDefaults

`func NewSetAlertRequestSubscriptionsWithDefaults() *SetAlertRequestSubscriptions`

NewSetAlertRequestSubscriptionsWithDefaults instantiates a new SetAlertRequestSubscriptions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmails

`func (o *SetAlertRequestSubscriptions) GetEmails() []string`

GetEmails returns the Emails field if non-nil, zero value otherwise.

### GetEmailsOk

`func (o *SetAlertRequestSubscriptions) GetEmailsOk() (*[]string, bool)`

GetEmailsOk returns a tuple with the Emails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmails

`func (o *SetAlertRequestSubscriptions) SetEmails(v []string)`

SetEmails sets Emails field to given value.

### HasEmails

`func (o *SetAlertRequestSubscriptions) HasEmails() bool`

HasEmails returns a boolean if a field has been set.

### GetAutoSnoozeSeconds

`func (o *SetAlertRequestSubscriptions) GetAutoSnoozeSeconds() int32`

GetAutoSnoozeSeconds returns the AutoSnoozeSeconds field if non-nil, zero value otherwise.

### GetAutoSnoozeSecondsOk

`func (o *SetAlertRequestSubscriptions) GetAutoSnoozeSecondsOk() (*int32, bool)`

GetAutoSnoozeSecondsOk returns a tuple with the AutoSnoozeSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoSnoozeSeconds

`func (o *SetAlertRequestSubscriptions) SetAutoSnoozeSeconds(v int32)`

SetAutoSnoozeSeconds sets AutoSnoozeSeconds field to given value.

### HasAutoSnoozeSeconds

`func (o *SetAlertRequestSubscriptions) HasAutoSnoozeSeconds() bool`

HasAutoSnoozeSeconds returns a boolean if a field has been set.

### GetOncePerViolation

`func (o *SetAlertRequestSubscriptions) GetOncePerViolation() bool`

GetOncePerViolation returns the OncePerViolation field if non-nil, zero value otherwise.

### GetOncePerViolationOk

`func (o *SetAlertRequestSubscriptions) GetOncePerViolationOk() (*bool, bool)`

GetOncePerViolationOk returns a tuple with the OncePerViolation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOncePerViolation

`func (o *SetAlertRequestSubscriptions) SetOncePerViolation(v bool)`

SetOncePerViolation sets OncePerViolation field to given value.

### HasOncePerViolation

`func (o *SetAlertRequestSubscriptions) HasOncePerViolation() bool`

HasOncePerViolation returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


