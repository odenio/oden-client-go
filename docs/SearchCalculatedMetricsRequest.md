# SearchCalculatedMetricsRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Line** | [**Line**](Line.md) |  | 
**Name** | Pointer to **string** | Return only the calculated metric with exactly this name. | [optional] 

## Methods

### NewSearchCalculatedMetricsRequest

`func NewSearchCalculatedMetricsRequest(line Line, ) *SearchCalculatedMetricsRequest`

NewSearchCalculatedMetricsRequest instantiates a new SearchCalculatedMetricsRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSearchCalculatedMetricsRequestWithDefaults

`func NewSearchCalculatedMetricsRequestWithDefaults() *SearchCalculatedMetricsRequest`

NewSearchCalculatedMetricsRequestWithDefaults instantiates a new SearchCalculatedMetricsRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLine

`func (o *SearchCalculatedMetricsRequest) GetLine() Line`

GetLine returns the Line field if non-nil, zero value otherwise.

### GetLineOk

`func (o *SearchCalculatedMetricsRequest) GetLineOk() (*Line, bool)`

GetLineOk returns a tuple with the Line field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLine

`func (o *SearchCalculatedMetricsRequest) SetLine(v Line)`

SetLine sets Line field to given value.


### GetName

`func (o *SearchCalculatedMetricsRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SearchCalculatedMetricsRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SearchCalculatedMetricsRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SearchCalculatedMetricsRequest) HasName() bool`

HasName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


