# DeleteCalculatedMetricRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Line** | [**Line**](Line.md) |  | 
**Id** | **string** |  | 

## Methods

### NewDeleteCalculatedMetricRequest

`func NewDeleteCalculatedMetricRequest(line Line, id string, ) *DeleteCalculatedMetricRequest`

NewDeleteCalculatedMetricRequest instantiates a new DeleteCalculatedMetricRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeleteCalculatedMetricRequestWithDefaults

`func NewDeleteCalculatedMetricRequestWithDefaults() *DeleteCalculatedMetricRequest`

NewDeleteCalculatedMetricRequestWithDefaults instantiates a new DeleteCalculatedMetricRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLine

`func (o *DeleteCalculatedMetricRequest) GetLine() Line`

GetLine returns the Line field if non-nil, zero value otherwise.

### GetLineOk

`func (o *DeleteCalculatedMetricRequest) GetLineOk() (*Line, bool)`

GetLineOk returns a tuple with the Line field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLine

`func (o *DeleteCalculatedMetricRequest) SetLine(v Line)`

SetLine sets Line field to given value.


### GetId

`func (o *DeleteCalculatedMetricRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DeleteCalculatedMetricRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DeleteCalculatedMetricRequest) SetId(v string)`

SetId sets Id field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


