# Line

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**SecondaryName** | Pointer to **string** |  | [optional] 
**Factory** | Pointer to [**Factory**](Factory.md) |  | [optional] 
**Visible** | Pointer to **bool** | Hidden lines are kept but not shown to users. | [optional] 
**WorkflowRuns** | Pointer to [**WorkflowMode**](WorkflowMode.md) |  | [optional] 
**WorkflowBatches** | Pointer to [**WorkflowMode**](WorkflowMode.md) |  | [optional] 
**WorkflowStates** | Pointer to [**WorkflowMode**](WorkflowMode.md) |  | [optional] 
**Match** | Pointer to [**Match**](Match.md) |  | [optional] [default to UNIQUE]

## Methods

### NewLine

`func NewLine() *Line`

NewLine instantiates a new Line object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLineWithDefaults

`func NewLineWithDefaults() *Line`

NewLineWithDefaults instantiates a new Line object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Line) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Line) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Line) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *Line) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *Line) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *Line) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *Line) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *Line) HasName() bool`

HasName returns a boolean if a field has been set.

### GetSecondaryName

`func (o *Line) GetSecondaryName() string`

GetSecondaryName returns the SecondaryName field if non-nil, zero value otherwise.

### GetSecondaryNameOk

`func (o *Line) GetSecondaryNameOk() (*string, bool)`

GetSecondaryNameOk returns a tuple with the SecondaryName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecondaryName

`func (o *Line) SetSecondaryName(v string)`

SetSecondaryName sets SecondaryName field to given value.

### HasSecondaryName

`func (o *Line) HasSecondaryName() bool`

HasSecondaryName returns a boolean if a field has been set.

### GetFactory

`func (o *Line) GetFactory() Factory`

GetFactory returns the Factory field if non-nil, zero value otherwise.

### GetFactoryOk

`func (o *Line) GetFactoryOk() (*Factory, bool)`

GetFactoryOk returns a tuple with the Factory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFactory

`func (o *Line) SetFactory(v Factory)`

SetFactory sets Factory field to given value.

### HasFactory

`func (o *Line) HasFactory() bool`

HasFactory returns a boolean if a field has been set.

### GetVisible

`func (o *Line) GetVisible() bool`

GetVisible returns the Visible field if non-nil, zero value otherwise.

### GetVisibleOk

`func (o *Line) GetVisibleOk() (*bool, bool)`

GetVisibleOk returns a tuple with the Visible field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisible

`func (o *Line) SetVisible(v bool)`

SetVisible sets Visible field to given value.

### HasVisible

`func (o *Line) HasVisible() bool`

HasVisible returns a boolean if a field has been set.

### GetWorkflowRuns

`func (o *Line) GetWorkflowRuns() WorkflowMode`

GetWorkflowRuns returns the WorkflowRuns field if non-nil, zero value otherwise.

### GetWorkflowRunsOk

`func (o *Line) GetWorkflowRunsOk() (*WorkflowMode, bool)`

GetWorkflowRunsOk returns a tuple with the WorkflowRuns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkflowRuns

`func (o *Line) SetWorkflowRuns(v WorkflowMode)`

SetWorkflowRuns sets WorkflowRuns field to given value.

### HasWorkflowRuns

`func (o *Line) HasWorkflowRuns() bool`

HasWorkflowRuns returns a boolean if a field has been set.

### GetWorkflowBatches

`func (o *Line) GetWorkflowBatches() WorkflowMode`

GetWorkflowBatches returns the WorkflowBatches field if non-nil, zero value otherwise.

### GetWorkflowBatchesOk

`func (o *Line) GetWorkflowBatchesOk() (*WorkflowMode, bool)`

GetWorkflowBatchesOk returns a tuple with the WorkflowBatches field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkflowBatches

`func (o *Line) SetWorkflowBatches(v WorkflowMode)`

SetWorkflowBatches sets WorkflowBatches field to given value.

### HasWorkflowBatches

`func (o *Line) HasWorkflowBatches() bool`

HasWorkflowBatches returns a boolean if a field has been set.

### GetWorkflowStates

`func (o *Line) GetWorkflowStates() WorkflowMode`

GetWorkflowStates returns the WorkflowStates field if non-nil, zero value otherwise.

### GetWorkflowStatesOk

`func (o *Line) GetWorkflowStatesOk() (*WorkflowMode, bool)`

GetWorkflowStatesOk returns a tuple with the WorkflowStates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkflowStates

`func (o *Line) SetWorkflowStates(v WorkflowMode)`

SetWorkflowStates sets WorkflowStates field to given value.

### HasWorkflowStates

`func (o *Line) HasWorkflowStates() bool`

HasWorkflowStates returns a boolean if a field has been set.

### GetMatch

`func (o *Line) GetMatch() Match`

GetMatch returns the Match field if non-nil, zero value otherwise.

### GetMatchOk

`func (o *Line) GetMatchOk() (*Match, bool)`

GetMatchOk returns a tuple with the Match field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMatch

`func (o *Line) SetMatch(v Match)`

SetMatch sets Match field to given value.

### HasMatch

`func (o *Line) HasMatch() bool`

HasMatch returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


