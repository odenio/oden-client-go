# SearchMetricIntervalTypeMappingsRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MetricId** | Pointer to **string** |  | [optional] 
**Lines** | Pointer to [**[]Line**](Line.md) |  | [optional] 
**Factory** | Pointer to [**Factory**](Factory.md) |  | [optional] 
**IntervalType** | Pointer to [**IntervalType**](IntervalType.md) |  | [optional] 

## Methods

### NewSearchMetricIntervalTypeMappingsRequest

`func NewSearchMetricIntervalTypeMappingsRequest() *SearchMetricIntervalTypeMappingsRequest`

NewSearchMetricIntervalTypeMappingsRequest instantiates a new SearchMetricIntervalTypeMappingsRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSearchMetricIntervalTypeMappingsRequestWithDefaults

`func NewSearchMetricIntervalTypeMappingsRequestWithDefaults() *SearchMetricIntervalTypeMappingsRequest`

NewSearchMetricIntervalTypeMappingsRequestWithDefaults instantiates a new SearchMetricIntervalTypeMappingsRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMetricId

`func (o *SearchMetricIntervalTypeMappingsRequest) GetMetricId() string`

GetMetricId returns the MetricId field if non-nil, zero value otherwise.

### GetMetricIdOk

`func (o *SearchMetricIntervalTypeMappingsRequest) GetMetricIdOk() (*string, bool)`

GetMetricIdOk returns a tuple with the MetricId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricId

`func (o *SearchMetricIntervalTypeMappingsRequest) SetMetricId(v string)`

SetMetricId sets MetricId field to given value.

### HasMetricId

`func (o *SearchMetricIntervalTypeMappingsRequest) HasMetricId() bool`

HasMetricId returns a boolean if a field has been set.

### GetLines

`func (o *SearchMetricIntervalTypeMappingsRequest) GetLines() []Line`

GetLines returns the Lines field if non-nil, zero value otherwise.

### GetLinesOk

`func (o *SearchMetricIntervalTypeMappingsRequest) GetLinesOk() (*[]Line, bool)`

GetLinesOk returns a tuple with the Lines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLines

`func (o *SearchMetricIntervalTypeMappingsRequest) SetLines(v []Line)`

SetLines sets Lines field to given value.

### HasLines

`func (o *SearchMetricIntervalTypeMappingsRequest) HasLines() bool`

HasLines returns a boolean if a field has been set.

### GetFactory

`func (o *SearchMetricIntervalTypeMappingsRequest) GetFactory() Factory`

GetFactory returns the Factory field if non-nil, zero value otherwise.

### GetFactoryOk

`func (o *SearchMetricIntervalTypeMappingsRequest) GetFactoryOk() (*Factory, bool)`

GetFactoryOk returns a tuple with the Factory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFactory

`func (o *SearchMetricIntervalTypeMappingsRequest) SetFactory(v Factory)`

SetFactory sets Factory field to given value.

### HasFactory

`func (o *SearchMetricIntervalTypeMappingsRequest) HasFactory() bool`

HasFactory returns a boolean if a field has been set.

### GetIntervalType

`func (o *SearchMetricIntervalTypeMappingsRequest) GetIntervalType() IntervalType`

GetIntervalType returns the IntervalType field if non-nil, zero value otherwise.

### GetIntervalTypeOk

`func (o *SearchMetricIntervalTypeMappingsRequest) GetIntervalTypeOk() (*IntervalType, bool)`

GetIntervalTypeOk returns a tuple with the IntervalType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntervalType

`func (o *SearchMetricIntervalTypeMappingsRequest) SetIntervalType(v IntervalType)`

SetIntervalType sets IntervalType field to given value.

### HasIntervalType

`func (o *SearchMetricIntervalTypeMappingsRequest) HasIntervalType() bool`

HasIntervalType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


