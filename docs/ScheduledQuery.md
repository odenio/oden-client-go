# ScheduledQuery

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**Label** | Pointer to **string** |  | [optional] 
**Enabled** | Pointer to **bool** |  | [optional] 
**TaskType** | Pointer to **string** | What a scheduled query does with its result: - &#x60;create_custom_interval&#x60;: starts and ends custom intervals as lines breach - &#x60;create_run_interval&#x60;: starts and ends runs - &#x60;create_custom_interval_bulk&#x60;: writes every returned row as an interval  | [optional] 
**Schedule** | Pointer to **string** | Run cadence as a duration, e.g. &#x60;60s&#x60;. | [optional] 
**Query** | Pointer to **NullableString** | Inline OQL. Null when the scheduled query runs a macro. | [optional] 
**MacroId** | Pointer to **NullableString** | The OQL macro run instead of &#x60;query&#x60;. Null when &#x60;query&#x60; is set. | [optional] 
**Variables** | Pointer to **map[string]string** | Static &#x60;$name&#x60; substitutions applied before execution. | [optional] 
**DefaultValue** | Pointer to **string** |  | [optional] 
**IntervalType** | Pointer to [**IntervalType**](IntervalType.md) |  | [optional] 
**Created** | Pointer to **time.Time** |  | [optional] [readonly] 
**Updated** | Pointer to **time.Time** |  | [optional] [readonly] 

## Methods

### NewScheduledQuery

`func NewScheduledQuery() *ScheduledQuery`

NewScheduledQuery instantiates a new ScheduledQuery object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduledQueryWithDefaults

`func NewScheduledQueryWithDefaults() *ScheduledQuery`

NewScheduledQueryWithDefaults instantiates a new ScheduledQuery object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ScheduledQuery) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ScheduledQuery) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ScheduledQuery) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ScheduledQuery) HasId() bool`

HasId returns a boolean if a field has been set.

### GetLabel

`func (o *ScheduledQuery) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *ScheduledQuery) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *ScheduledQuery) SetLabel(v string)`

SetLabel sets Label field to given value.

### HasLabel

`func (o *ScheduledQuery) HasLabel() bool`

HasLabel returns a boolean if a field has been set.

### GetEnabled

`func (o *ScheduledQuery) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *ScheduledQuery) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *ScheduledQuery) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *ScheduledQuery) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetTaskType

`func (o *ScheduledQuery) GetTaskType() string`

GetTaskType returns the TaskType field if non-nil, zero value otherwise.

### GetTaskTypeOk

`func (o *ScheduledQuery) GetTaskTypeOk() (*string, bool)`

GetTaskTypeOk returns a tuple with the TaskType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaskType

`func (o *ScheduledQuery) SetTaskType(v string)`

SetTaskType sets TaskType field to given value.

### HasTaskType

`func (o *ScheduledQuery) HasTaskType() bool`

HasTaskType returns a boolean if a field has been set.

### GetSchedule

`func (o *ScheduledQuery) GetSchedule() string`

GetSchedule returns the Schedule field if non-nil, zero value otherwise.

### GetScheduleOk

`func (o *ScheduledQuery) GetScheduleOk() (*string, bool)`

GetScheduleOk returns a tuple with the Schedule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchedule

`func (o *ScheduledQuery) SetSchedule(v string)`

SetSchedule sets Schedule field to given value.

### HasSchedule

`func (o *ScheduledQuery) HasSchedule() bool`

HasSchedule returns a boolean if a field has been set.

### GetQuery

`func (o *ScheduledQuery) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *ScheduledQuery) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *ScheduledQuery) SetQuery(v string)`

SetQuery sets Query field to given value.

### HasQuery

`func (o *ScheduledQuery) HasQuery() bool`

HasQuery returns a boolean if a field has been set.

### SetQueryNil

`func (o *ScheduledQuery) SetQueryNil(b bool)`

 SetQueryNil sets the value for Query to be an explicit nil

### UnsetQuery
`func (o *ScheduledQuery) UnsetQuery()`

UnsetQuery ensures that no value is present for Query, not even an explicit nil
### GetMacroId

`func (o *ScheduledQuery) GetMacroId() string`

GetMacroId returns the MacroId field if non-nil, zero value otherwise.

### GetMacroIdOk

`func (o *ScheduledQuery) GetMacroIdOk() (*string, bool)`

GetMacroIdOk returns a tuple with the MacroId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMacroId

`func (o *ScheduledQuery) SetMacroId(v string)`

SetMacroId sets MacroId field to given value.

### HasMacroId

`func (o *ScheduledQuery) HasMacroId() bool`

HasMacroId returns a boolean if a field has been set.

### SetMacroIdNil

`func (o *ScheduledQuery) SetMacroIdNil(b bool)`

 SetMacroIdNil sets the value for MacroId to be an explicit nil

### UnsetMacroId
`func (o *ScheduledQuery) UnsetMacroId()`

UnsetMacroId ensures that no value is present for MacroId, not even an explicit nil
### GetVariables

`func (o *ScheduledQuery) GetVariables() map[string]string`

GetVariables returns the Variables field if non-nil, zero value otherwise.

### GetVariablesOk

`func (o *ScheduledQuery) GetVariablesOk() (*map[string]string, bool)`

GetVariablesOk returns a tuple with the Variables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVariables

`func (o *ScheduledQuery) SetVariables(v map[string]string)`

SetVariables sets Variables field to given value.

### HasVariables

`func (o *ScheduledQuery) HasVariables() bool`

HasVariables returns a boolean if a field has been set.

### GetDefaultValue

`func (o *ScheduledQuery) GetDefaultValue() string`

GetDefaultValue returns the DefaultValue field if non-nil, zero value otherwise.

### GetDefaultValueOk

`func (o *ScheduledQuery) GetDefaultValueOk() (*string, bool)`

GetDefaultValueOk returns a tuple with the DefaultValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultValue

`func (o *ScheduledQuery) SetDefaultValue(v string)`

SetDefaultValue sets DefaultValue field to given value.

### HasDefaultValue

`func (o *ScheduledQuery) HasDefaultValue() bool`

HasDefaultValue returns a boolean if a field has been set.

### GetIntervalType

`func (o *ScheduledQuery) GetIntervalType() IntervalType`

GetIntervalType returns the IntervalType field if non-nil, zero value otherwise.

### GetIntervalTypeOk

`func (o *ScheduledQuery) GetIntervalTypeOk() (*IntervalType, bool)`

GetIntervalTypeOk returns a tuple with the IntervalType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntervalType

`func (o *ScheduledQuery) SetIntervalType(v IntervalType)`

SetIntervalType sets IntervalType field to given value.

### HasIntervalType

`func (o *ScheduledQuery) HasIntervalType() bool`

HasIntervalType returns a boolean if a field has been set.

### GetCreated

`func (o *ScheduledQuery) GetCreated() time.Time`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *ScheduledQuery) GetCreatedOk() (*time.Time, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *ScheduledQuery) SetCreated(v time.Time)`

SetCreated sets Created field to given value.

### HasCreated

`func (o *ScheduledQuery) HasCreated() bool`

HasCreated returns a boolean if a field has been set.

### GetUpdated

`func (o *ScheduledQuery) GetUpdated() time.Time`

GetUpdated returns the Updated field if non-nil, zero value otherwise.

### GetUpdatedOk

`func (o *ScheduledQuery) GetUpdatedOk() (*time.Time, bool)`

GetUpdatedOk returns a tuple with the Updated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdated

`func (o *ScheduledQuery) SetUpdated(v time.Time)`

SetUpdated sets Updated field to given value.

### HasUpdated

`func (o *ScheduledQuery) HasUpdated() bool`

HasUpdated returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


