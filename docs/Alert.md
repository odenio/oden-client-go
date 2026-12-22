# Alert

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**Kind** | Pointer to [**AlertKind**](AlertKind.md) |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**Description** | Pointer to **string** |  | [optional] 
**Active** | Pointer to **bool** | False when the alert is disabled and does not fire. | [optional] 
**Category** | Pointer to [**StateCategory**](StateCategory.md) |  | [optional] 
**ReasonName** | Pointer to **string** | State-duration alerts only. The state reason the alert is narrowed to, if any. | [optional] 
**MetricGroup** | Pointer to [**MetricGroup**](MetricGroup.md) |  | [optional] 
**Bound** | Pointer to [**AlertBound**](AlertBound.md) |  | [optional] 
**Scale** | Pointer to **float64** | Target alerts only. Multiplies the target limit. | [optional] 
**Offset** | Pointer to **float64** | Target alerts only. Added to the scaled target limit. | [optional] 
**DurationSeconds** | Pointer to **int32** | How long the condition must hold before the alert fires. | [optional] 
**Lines** | Pointer to [**[]Line**](Line.md) | The lines the alert watches. Omitted for state-duration alerts, except in the response that creates one, because the platform cannot list their lines yet.  | [optional] 
**Subscriptions** | Pointer to [**[]AlertSubscription**](AlertSubscription.md) |  | [optional] 

## Methods

### NewAlert

`func NewAlert() *Alert`

NewAlert instantiates a new Alert object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAlertWithDefaults

`func NewAlertWithDefaults() *Alert`

NewAlertWithDefaults instantiates a new Alert object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Alert) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Alert) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Alert) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *Alert) HasId() bool`

HasId returns a boolean if a field has been set.

### GetKind

`func (o *Alert) GetKind() AlertKind`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *Alert) GetKindOk() (*AlertKind, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *Alert) SetKind(v AlertKind)`

SetKind sets Kind field to given value.

### HasKind

`func (o *Alert) HasKind() bool`

HasKind returns a boolean if a field has been set.

### GetName

`func (o *Alert) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *Alert) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *Alert) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *Alert) HasName() bool`

HasName returns a boolean if a field has been set.

### GetDescription

`func (o *Alert) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *Alert) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *Alert) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *Alert) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetActive

`func (o *Alert) GetActive() bool`

GetActive returns the Active field if non-nil, zero value otherwise.

### GetActiveOk

`func (o *Alert) GetActiveOk() (*bool, bool)`

GetActiveOk returns a tuple with the Active field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActive

`func (o *Alert) SetActive(v bool)`

SetActive sets Active field to given value.

### HasActive

`func (o *Alert) HasActive() bool`

HasActive returns a boolean if a field has been set.

### GetCategory

`func (o *Alert) GetCategory() StateCategory`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *Alert) GetCategoryOk() (*StateCategory, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *Alert) SetCategory(v StateCategory)`

SetCategory sets Category field to given value.

### HasCategory

`func (o *Alert) HasCategory() bool`

HasCategory returns a boolean if a field has been set.

### GetReasonName

`func (o *Alert) GetReasonName() string`

GetReasonName returns the ReasonName field if non-nil, zero value otherwise.

### GetReasonNameOk

`func (o *Alert) GetReasonNameOk() (*string, bool)`

GetReasonNameOk returns a tuple with the ReasonName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReasonName

`func (o *Alert) SetReasonName(v string)`

SetReasonName sets ReasonName field to given value.

### HasReasonName

`func (o *Alert) HasReasonName() bool`

HasReasonName returns a boolean if a field has been set.

### GetMetricGroup

`func (o *Alert) GetMetricGroup() MetricGroup`

GetMetricGroup returns the MetricGroup field if non-nil, zero value otherwise.

### GetMetricGroupOk

`func (o *Alert) GetMetricGroupOk() (*MetricGroup, bool)`

GetMetricGroupOk returns a tuple with the MetricGroup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricGroup

`func (o *Alert) SetMetricGroup(v MetricGroup)`

SetMetricGroup sets MetricGroup field to given value.

### HasMetricGroup

`func (o *Alert) HasMetricGroup() bool`

HasMetricGroup returns a boolean if a field has been set.

### GetBound

`func (o *Alert) GetBound() AlertBound`

GetBound returns the Bound field if non-nil, zero value otherwise.

### GetBoundOk

`func (o *Alert) GetBoundOk() (*AlertBound, bool)`

GetBoundOk returns a tuple with the Bound field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBound

`func (o *Alert) SetBound(v AlertBound)`

SetBound sets Bound field to given value.

### HasBound

`func (o *Alert) HasBound() bool`

HasBound returns a boolean if a field has been set.

### GetScale

`func (o *Alert) GetScale() float64`

GetScale returns the Scale field if non-nil, zero value otherwise.

### GetScaleOk

`func (o *Alert) GetScaleOk() (*float64, bool)`

GetScaleOk returns a tuple with the Scale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScale

`func (o *Alert) SetScale(v float64)`

SetScale sets Scale field to given value.

### HasScale

`func (o *Alert) HasScale() bool`

HasScale returns a boolean if a field has been set.

### GetOffset

`func (o *Alert) GetOffset() float64`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *Alert) GetOffsetOk() (*float64, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *Alert) SetOffset(v float64)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *Alert) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetDurationSeconds

`func (o *Alert) GetDurationSeconds() int32`

GetDurationSeconds returns the DurationSeconds field if non-nil, zero value otherwise.

### GetDurationSecondsOk

`func (o *Alert) GetDurationSecondsOk() (*int32, bool)`

GetDurationSecondsOk returns a tuple with the DurationSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDurationSeconds

`func (o *Alert) SetDurationSeconds(v int32)`

SetDurationSeconds sets DurationSeconds field to given value.

### HasDurationSeconds

`func (o *Alert) HasDurationSeconds() bool`

HasDurationSeconds returns a boolean if a field has been set.

### GetLines

`func (o *Alert) GetLines() []Line`

GetLines returns the Lines field if non-nil, zero value otherwise.

### GetLinesOk

`func (o *Alert) GetLinesOk() (*[]Line, bool)`

GetLinesOk returns a tuple with the Lines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLines

`func (o *Alert) SetLines(v []Line)`

SetLines sets Lines field to given value.

### HasLines

`func (o *Alert) HasLines() bool`

HasLines returns a boolean if a field has been set.

### GetSubscriptions

`func (o *Alert) GetSubscriptions() []AlertSubscription`

GetSubscriptions returns the Subscriptions field if non-nil, zero value otherwise.

### GetSubscriptionsOk

`func (o *Alert) GetSubscriptionsOk() (*[]AlertSubscription, bool)`

GetSubscriptionsOk returns a tuple with the Subscriptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubscriptions

`func (o *Alert) SetSubscriptions(v []AlertSubscription)`

SetSubscriptions sets Subscriptions field to given value.

### HasSubscriptions

`func (o *Alert) HasSubscriptions() bool`

HasSubscriptions returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


