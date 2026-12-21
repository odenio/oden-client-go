# SetIntervalTypeLineWorkflowsRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IntervalType** | [**IntervalType**](IntervalType.md) |  | 
**Workflows** | [**[]SetIntervalTypeLineWorkflowsRequestWorkflowsInner**](SetIntervalTypeLineWorkflowsRequestWorkflowsInner.md) |  | 

## Methods

### NewSetIntervalTypeLineWorkflowsRequest

`func NewSetIntervalTypeLineWorkflowsRequest(intervalType IntervalType, workflows []SetIntervalTypeLineWorkflowsRequestWorkflowsInner, ) *SetIntervalTypeLineWorkflowsRequest`

NewSetIntervalTypeLineWorkflowsRequest instantiates a new SetIntervalTypeLineWorkflowsRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSetIntervalTypeLineWorkflowsRequestWithDefaults

`func NewSetIntervalTypeLineWorkflowsRequestWithDefaults() *SetIntervalTypeLineWorkflowsRequest`

NewSetIntervalTypeLineWorkflowsRequestWithDefaults instantiates a new SetIntervalTypeLineWorkflowsRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIntervalType

`func (o *SetIntervalTypeLineWorkflowsRequest) GetIntervalType() IntervalType`

GetIntervalType returns the IntervalType field if non-nil, zero value otherwise.

### GetIntervalTypeOk

`func (o *SetIntervalTypeLineWorkflowsRequest) GetIntervalTypeOk() (*IntervalType, bool)`

GetIntervalTypeOk returns a tuple with the IntervalType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntervalType

`func (o *SetIntervalTypeLineWorkflowsRequest) SetIntervalType(v IntervalType)`

SetIntervalType sets IntervalType field to given value.


### GetWorkflows

`func (o *SetIntervalTypeLineWorkflowsRequest) GetWorkflows() []SetIntervalTypeLineWorkflowsRequestWorkflowsInner`

GetWorkflows returns the Workflows field if non-nil, zero value otherwise.

### GetWorkflowsOk

`func (o *SetIntervalTypeLineWorkflowsRequest) GetWorkflowsOk() (*[]SetIntervalTypeLineWorkflowsRequestWorkflowsInner, bool)`

GetWorkflowsOk returns a tuple with the Workflows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkflows

`func (o *SetIntervalTypeLineWorkflowsRequest) SetWorkflows(v []SetIntervalTypeLineWorkflowsRequestWorkflowsInner)`

SetWorkflows sets Workflows field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


