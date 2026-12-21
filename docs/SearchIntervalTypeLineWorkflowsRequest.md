# SearchIntervalTypeLineWorkflowsRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IntervalType** | Pointer to [**IntervalType**](IntervalType.md) |  | [optional] 
**Lines** | Pointer to [**[]Line**](Line.md) |  | [optional] 
**Factory** | Pointer to [**Factory**](Factory.md) |  | [optional] 

## Methods

### NewSearchIntervalTypeLineWorkflowsRequest

`func NewSearchIntervalTypeLineWorkflowsRequest() *SearchIntervalTypeLineWorkflowsRequest`

NewSearchIntervalTypeLineWorkflowsRequest instantiates a new SearchIntervalTypeLineWorkflowsRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSearchIntervalTypeLineWorkflowsRequestWithDefaults

`func NewSearchIntervalTypeLineWorkflowsRequestWithDefaults() *SearchIntervalTypeLineWorkflowsRequest`

NewSearchIntervalTypeLineWorkflowsRequestWithDefaults instantiates a new SearchIntervalTypeLineWorkflowsRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIntervalType

`func (o *SearchIntervalTypeLineWorkflowsRequest) GetIntervalType() IntervalType`

GetIntervalType returns the IntervalType field if non-nil, zero value otherwise.

### GetIntervalTypeOk

`func (o *SearchIntervalTypeLineWorkflowsRequest) GetIntervalTypeOk() (*IntervalType, bool)`

GetIntervalTypeOk returns a tuple with the IntervalType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntervalType

`func (o *SearchIntervalTypeLineWorkflowsRequest) SetIntervalType(v IntervalType)`

SetIntervalType sets IntervalType field to given value.

### HasIntervalType

`func (o *SearchIntervalTypeLineWorkflowsRequest) HasIntervalType() bool`

HasIntervalType returns a boolean if a field has been set.

### GetLines

`func (o *SearchIntervalTypeLineWorkflowsRequest) GetLines() []Line`

GetLines returns the Lines field if non-nil, zero value otherwise.

### GetLinesOk

`func (o *SearchIntervalTypeLineWorkflowsRequest) GetLinesOk() (*[]Line, bool)`

GetLinesOk returns a tuple with the Lines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLines

`func (o *SearchIntervalTypeLineWorkflowsRequest) SetLines(v []Line)`

SetLines sets Lines field to given value.

### HasLines

`func (o *SearchIntervalTypeLineWorkflowsRequest) HasLines() bool`

HasLines returns a boolean if a field has been set.

### GetFactory

`func (o *SearchIntervalTypeLineWorkflowsRequest) GetFactory() Factory`

GetFactory returns the Factory field if non-nil, zero value otherwise.

### GetFactoryOk

`func (o *SearchIntervalTypeLineWorkflowsRequest) GetFactoryOk() (*Factory, bool)`

GetFactoryOk returns a tuple with the Factory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFactory

`func (o *SearchIntervalTypeLineWorkflowsRequest) SetFactory(v Factory)`

SetFactory sets Factory field to given value.

### HasFactory

`func (o *SearchIntervalTypeLineWorkflowsRequest) HasFactory() bool`

HasFactory returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


