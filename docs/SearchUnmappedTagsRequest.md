# SearchUnmappedTagsRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Factory** | Pointer to [**Factory**](Factory.md) |  | [optional] 
**Devices** | Pointer to [**[]SearchUnmappedTagsRequestDevicesInner**](SearchUnmappedTagsRequestDevicesInner.md) |  | [optional] 

## Methods

### NewSearchUnmappedTagsRequest

`func NewSearchUnmappedTagsRequest() *SearchUnmappedTagsRequest`

NewSearchUnmappedTagsRequest instantiates a new SearchUnmappedTagsRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSearchUnmappedTagsRequestWithDefaults

`func NewSearchUnmappedTagsRequestWithDefaults() *SearchUnmappedTagsRequest`

NewSearchUnmappedTagsRequestWithDefaults instantiates a new SearchUnmappedTagsRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFactory

`func (o *SearchUnmappedTagsRequest) GetFactory() Factory`

GetFactory returns the Factory field if non-nil, zero value otherwise.

### GetFactoryOk

`func (o *SearchUnmappedTagsRequest) GetFactoryOk() (*Factory, bool)`

GetFactoryOk returns a tuple with the Factory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFactory

`func (o *SearchUnmappedTagsRequest) SetFactory(v Factory)`

SetFactory sets Factory field to given value.

### HasFactory

`func (o *SearchUnmappedTagsRequest) HasFactory() bool`

HasFactory returns a boolean if a field has been set.

### GetDevices

`func (o *SearchUnmappedTagsRequest) GetDevices() []SearchUnmappedTagsRequestDevicesInner`

GetDevices returns the Devices field if non-nil, zero value otherwise.

### GetDevicesOk

`func (o *SearchUnmappedTagsRequest) GetDevicesOk() (*[]SearchUnmappedTagsRequestDevicesInner, bool)`

GetDevicesOk returns a tuple with the Devices field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDevices

`func (o *SearchUnmappedTagsRequest) SetDevices(v []SearchUnmappedTagsRequestDevicesInner)`

SetDevices sets Devices field to given value.

### HasDevices

`func (o *SearchUnmappedTagsRequest) HasDevices() bool`

HasDevices returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


