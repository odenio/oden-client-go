# AlertSubscription

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Email** | Pointer to **string** |  | [optional] 
**AutoSnoozeSeconds** | Pointer to **int32** | After an email is sent, further emails for the same line are held back for this many seconds. | [optional] 
**OncePerViolation** | Pointer to **bool** | When true, at most one email is sent per violation. | [optional] 

## Methods

### NewAlertSubscription

`func NewAlertSubscription() *AlertSubscription`

NewAlertSubscription instantiates a new AlertSubscription object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAlertSubscriptionWithDefaults

`func NewAlertSubscriptionWithDefaults() *AlertSubscription`

NewAlertSubscriptionWithDefaults instantiates a new AlertSubscription object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmail

`func (o *AlertSubscription) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *AlertSubscription) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *AlertSubscription) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *AlertSubscription) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### GetAutoSnoozeSeconds

`func (o *AlertSubscription) GetAutoSnoozeSeconds() int32`

GetAutoSnoozeSeconds returns the AutoSnoozeSeconds field if non-nil, zero value otherwise.

### GetAutoSnoozeSecondsOk

`func (o *AlertSubscription) GetAutoSnoozeSecondsOk() (*int32, bool)`

GetAutoSnoozeSecondsOk returns a tuple with the AutoSnoozeSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoSnoozeSeconds

`func (o *AlertSubscription) SetAutoSnoozeSeconds(v int32)`

SetAutoSnoozeSeconds sets AutoSnoozeSeconds field to given value.

### HasAutoSnoozeSeconds

`func (o *AlertSubscription) HasAutoSnoozeSeconds() bool`

HasAutoSnoozeSeconds returns a boolean if a field has been set.

### GetOncePerViolation

`func (o *AlertSubscription) GetOncePerViolation() bool`

GetOncePerViolation returns the OncePerViolation field if non-nil, zero value otherwise.

### GetOncePerViolationOk

`func (o *AlertSubscription) GetOncePerViolationOk() (*bool, bool)`

GetOncePerViolationOk returns a tuple with the OncePerViolation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOncePerViolation

`func (o *AlertSubscription) SetOncePerViolation(v bool)`

SetOncePerViolation sets OncePerViolation field to given value.

### HasOncePerViolation

`func (o *AlertSubscription) HasOncePerViolation() bool`

HasOncePerViolation returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


