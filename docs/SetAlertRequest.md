# SetAlertRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**Kind** | Pointer to [**AlertKind**](AlertKind.md) |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**Description** | Pointer to **string** |  | [optional] 
**Active** | Pointer to **bool** |  | [optional] [default to true]
**Category** | Pointer to [**StateCategory**](StateCategory.md) |  | [optional] 
**ReasonName** | Pointer to **string** | State-duration alerts only. Narrows the alert to one state reason; \&quot;\&quot; clears it. | [optional] 
**MetricGroup** | Pointer to [**MetricGroup**](MetricGroup.md) |  | [optional] 
**Bound** | Pointer to [**AlertBound**](AlertBound.md) |  | [optional] 
**Scale** | Pointer to **float64** |  | [optional] [default to 1]
**Offset** | Pointer to **float64** |  | [optional] [default to 0]
**DurationSeconds** | Pointer to **int32** |  | [optional] 
**Lines** | Pointer to [**[]Line**](Line.md) |  | [optional] 
**Subscriptions** | Pointer to [**SetAlertRequestSubscriptions**](SetAlertRequestSubscriptions.md) |  | [optional] 

## Methods

### NewSetAlertRequest

`func NewSetAlertRequest() *SetAlertRequest`

NewSetAlertRequest instantiates a new SetAlertRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSetAlertRequestWithDefaults

`func NewSetAlertRequestWithDefaults() *SetAlertRequest`

NewSetAlertRequestWithDefaults instantiates a new SetAlertRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SetAlertRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SetAlertRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SetAlertRequest) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SetAlertRequest) HasId() bool`

HasId returns a boolean if a field has been set.

### GetKind

`func (o *SetAlertRequest) GetKind() AlertKind`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *SetAlertRequest) GetKindOk() (*AlertKind, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *SetAlertRequest) SetKind(v AlertKind)`

SetKind sets Kind field to given value.

### HasKind

`func (o *SetAlertRequest) HasKind() bool`

HasKind returns a boolean if a field has been set.

### GetName

`func (o *SetAlertRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SetAlertRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SetAlertRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SetAlertRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### GetDescription

`func (o *SetAlertRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *SetAlertRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *SetAlertRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *SetAlertRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetActive

`func (o *SetAlertRequest) GetActive() bool`

GetActive returns the Active field if non-nil, zero value otherwise.

### GetActiveOk

`func (o *SetAlertRequest) GetActiveOk() (*bool, bool)`

GetActiveOk returns a tuple with the Active field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActive

`func (o *SetAlertRequest) SetActive(v bool)`

SetActive sets Active field to given value.

### HasActive

`func (o *SetAlertRequest) HasActive() bool`

HasActive returns a boolean if a field has been set.

### GetCategory

`func (o *SetAlertRequest) GetCategory() StateCategory`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *SetAlertRequest) GetCategoryOk() (*StateCategory, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *SetAlertRequest) SetCategory(v StateCategory)`

SetCategory sets Category field to given value.

### HasCategory

`func (o *SetAlertRequest) HasCategory() bool`

HasCategory returns a boolean if a field has been set.

### GetReasonName

`func (o *SetAlertRequest) GetReasonName() string`

GetReasonName returns the ReasonName field if non-nil, zero value otherwise.

### GetReasonNameOk

`func (o *SetAlertRequest) GetReasonNameOk() (*string, bool)`

GetReasonNameOk returns a tuple with the ReasonName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReasonName

`func (o *SetAlertRequest) SetReasonName(v string)`

SetReasonName sets ReasonName field to given value.

### HasReasonName

`func (o *SetAlertRequest) HasReasonName() bool`

HasReasonName returns a boolean if a field has been set.

### GetMetricGroup

`func (o *SetAlertRequest) GetMetricGroup() MetricGroup`

GetMetricGroup returns the MetricGroup field if non-nil, zero value otherwise.

### GetMetricGroupOk

`func (o *SetAlertRequest) GetMetricGroupOk() (*MetricGroup, bool)`

GetMetricGroupOk returns a tuple with the MetricGroup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricGroup

`func (o *SetAlertRequest) SetMetricGroup(v MetricGroup)`

SetMetricGroup sets MetricGroup field to given value.

### HasMetricGroup

`func (o *SetAlertRequest) HasMetricGroup() bool`

HasMetricGroup returns a boolean if a field has been set.

### GetBound

`func (o *SetAlertRequest) GetBound() AlertBound`

GetBound returns the Bound field if non-nil, zero value otherwise.

### GetBoundOk

`func (o *SetAlertRequest) GetBoundOk() (*AlertBound, bool)`

GetBoundOk returns a tuple with the Bound field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBound

`func (o *SetAlertRequest) SetBound(v AlertBound)`

SetBound sets Bound field to given value.

### HasBound

`func (o *SetAlertRequest) HasBound() bool`

HasBound returns a boolean if a field has been set.

### GetScale

`func (o *SetAlertRequest) GetScale() float64`

GetScale returns the Scale field if non-nil, zero value otherwise.

### GetScaleOk

`func (o *SetAlertRequest) GetScaleOk() (*float64, bool)`

GetScaleOk returns a tuple with the Scale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScale

`func (o *SetAlertRequest) SetScale(v float64)`

SetScale sets Scale field to given value.

### HasScale

`func (o *SetAlertRequest) HasScale() bool`

HasScale returns a boolean if a field has been set.

### GetOffset

`func (o *SetAlertRequest) GetOffset() float64`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *SetAlertRequest) GetOffsetOk() (*float64, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *SetAlertRequest) SetOffset(v float64)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *SetAlertRequest) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetDurationSeconds

`func (o *SetAlertRequest) GetDurationSeconds() int32`

GetDurationSeconds returns the DurationSeconds field if non-nil, zero value otherwise.

### GetDurationSecondsOk

`func (o *SetAlertRequest) GetDurationSecondsOk() (*int32, bool)`

GetDurationSecondsOk returns a tuple with the DurationSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDurationSeconds

`func (o *SetAlertRequest) SetDurationSeconds(v int32)`

SetDurationSeconds sets DurationSeconds field to given value.

### HasDurationSeconds

`func (o *SetAlertRequest) HasDurationSeconds() bool`

HasDurationSeconds returns a boolean if a field has been set.

### GetLines

`func (o *SetAlertRequest) GetLines() []Line`

GetLines returns the Lines field if non-nil, zero value otherwise.

### GetLinesOk

`func (o *SetAlertRequest) GetLinesOk() (*[]Line, bool)`

GetLinesOk returns a tuple with the Lines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLines

`func (o *SetAlertRequest) SetLines(v []Line)`

SetLines sets Lines field to given value.

### HasLines

`func (o *SetAlertRequest) HasLines() bool`

HasLines returns a boolean if a field has been set.

### GetSubscriptions

`func (o *SetAlertRequest) GetSubscriptions() SetAlertRequestSubscriptions`

GetSubscriptions returns the Subscriptions field if non-nil, zero value otherwise.

### GetSubscriptionsOk

`func (o *SetAlertRequest) GetSubscriptionsOk() (*SetAlertRequestSubscriptions, bool)`

GetSubscriptionsOk returns a tuple with the Subscriptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubscriptions

`func (o *SetAlertRequest) SetSubscriptions(v SetAlertRequestSubscriptions)`

SetSubscriptions sets Subscriptions field to given value.

### HasSubscriptions

`func (o *SetAlertRequest) HasSubscriptions() bool`

HasSubscriptions returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


