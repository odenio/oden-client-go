# SetLineRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**SecondaryName** | Pointer to **string** |  | [optional] 
**Factory** | Pointer to [**Factory**](Factory.md) |  | [optional] 
**Visible** | Pointer to **bool** |  | [optional] [default to true]
**WorkflowRuns** | Pointer to [**WorkflowMode**](WorkflowMode.md) |  | [optional] 
**WorkflowBatches** | Pointer to [**WorkflowMode**](WorkflowMode.md) |  | [optional] 
**WorkflowStates** | Pointer to [**WorkflowMode**](WorkflowMode.md) |  | [optional] 

## Methods

### NewSetLineRequest

`func NewSetLineRequest() *SetLineRequest`

NewSetLineRequest instantiates a new SetLineRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSetLineRequestWithDefaults

`func NewSetLineRequestWithDefaults() *SetLineRequest`

NewSetLineRequestWithDefaults instantiates a new SetLineRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SetLineRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SetLineRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SetLineRequest) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SetLineRequest) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *SetLineRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SetLineRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SetLineRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SetLineRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### GetSecondaryName

`func (o *SetLineRequest) GetSecondaryName() string`

GetSecondaryName returns the SecondaryName field if non-nil, zero value otherwise.

### GetSecondaryNameOk

`func (o *SetLineRequest) GetSecondaryNameOk() (*string, bool)`

GetSecondaryNameOk returns a tuple with the SecondaryName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecondaryName

`func (o *SetLineRequest) SetSecondaryName(v string)`

SetSecondaryName sets SecondaryName field to given value.

### HasSecondaryName

`func (o *SetLineRequest) HasSecondaryName() bool`

HasSecondaryName returns a boolean if a field has been set.

### GetFactory

`func (o *SetLineRequest) GetFactory() Factory`

GetFactory returns the Factory field if non-nil, zero value otherwise.

### GetFactoryOk

`func (o *SetLineRequest) GetFactoryOk() (*Factory, bool)`

GetFactoryOk returns a tuple with the Factory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFactory

`func (o *SetLineRequest) SetFactory(v Factory)`

SetFactory sets Factory field to given value.

### HasFactory

`func (o *SetLineRequest) HasFactory() bool`

HasFactory returns a boolean if a field has been set.

### GetVisible

`func (o *SetLineRequest) GetVisible() bool`

GetVisible returns the Visible field if non-nil, zero value otherwise.

### GetVisibleOk

`func (o *SetLineRequest) GetVisibleOk() (*bool, bool)`

GetVisibleOk returns a tuple with the Visible field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisible

`func (o *SetLineRequest) SetVisible(v bool)`

SetVisible sets Visible field to given value.

### HasVisible

`func (o *SetLineRequest) HasVisible() bool`

HasVisible returns a boolean if a field has been set.

### GetWorkflowRuns

`func (o *SetLineRequest) GetWorkflowRuns() WorkflowMode`

GetWorkflowRuns returns the WorkflowRuns field if non-nil, zero value otherwise.

### GetWorkflowRunsOk

`func (o *SetLineRequest) GetWorkflowRunsOk() (*WorkflowMode, bool)`

GetWorkflowRunsOk returns a tuple with the WorkflowRuns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkflowRuns

`func (o *SetLineRequest) SetWorkflowRuns(v WorkflowMode)`

SetWorkflowRuns sets WorkflowRuns field to given value.

### HasWorkflowRuns

`func (o *SetLineRequest) HasWorkflowRuns() bool`

HasWorkflowRuns returns a boolean if a field has been set.

### GetWorkflowBatches

`func (o *SetLineRequest) GetWorkflowBatches() WorkflowMode`

GetWorkflowBatches returns the WorkflowBatches field if non-nil, zero value otherwise.

### GetWorkflowBatchesOk

`func (o *SetLineRequest) GetWorkflowBatchesOk() (*WorkflowMode, bool)`

GetWorkflowBatchesOk returns a tuple with the WorkflowBatches field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkflowBatches

`func (o *SetLineRequest) SetWorkflowBatches(v WorkflowMode)`

SetWorkflowBatches sets WorkflowBatches field to given value.

### HasWorkflowBatches

`func (o *SetLineRequest) HasWorkflowBatches() bool`

HasWorkflowBatches returns a boolean if a field has been set.

### GetWorkflowStates

`func (o *SetLineRequest) GetWorkflowStates() WorkflowMode`

GetWorkflowStates returns the WorkflowStates field if non-nil, zero value otherwise.

### GetWorkflowStatesOk

`func (o *SetLineRequest) GetWorkflowStatesOk() (*WorkflowMode, bool)`

GetWorkflowStatesOk returns a tuple with the WorkflowStates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkflowStates

`func (o *SetLineRequest) SetWorkflowStates(v WorkflowMode)`

SetWorkflowStates sets WorkflowStates field to given value.

### HasWorkflowStates

`func (o *SetLineRequest) HasWorkflowStates() bool`

HasWorkflowStates returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


