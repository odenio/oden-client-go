# DeleteMetricsRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Line** | [**Line**](Line.md) |  | 
**Ids** | **[]string** |  | 

## Methods

### NewDeleteMetricsRequest

`func NewDeleteMetricsRequest(line Line, ids []string, ) *DeleteMetricsRequest`

NewDeleteMetricsRequest instantiates a new DeleteMetricsRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeleteMetricsRequestWithDefaults

`func NewDeleteMetricsRequestWithDefaults() *DeleteMetricsRequest`

NewDeleteMetricsRequestWithDefaults instantiates a new DeleteMetricsRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLine

`func (o *DeleteMetricsRequest) GetLine() Line`

GetLine returns the Line field if non-nil, zero value otherwise.

### GetLineOk

`func (o *DeleteMetricsRequest) GetLineOk() (*Line, bool)`

GetLineOk returns a tuple with the Line field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLine

`func (o *DeleteMetricsRequest) SetLine(v Line)`

SetLine sets Line field to given value.


### GetIds

`func (o *DeleteMetricsRequest) GetIds() []string`

GetIds returns the Ids field if non-nil, zero value otherwise.

### GetIdsOk

`func (o *DeleteMetricsRequest) GetIdsOk() (*[]string, bool)`

GetIdsOk returns a tuple with the Ids field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIds

`func (o *DeleteMetricsRequest) SetIds(v []string)`

SetIds sets Ids field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


