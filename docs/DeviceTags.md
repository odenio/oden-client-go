# DeviceTags

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Device** | [**DeviceTagsDevice**](DeviceTagsDevice.md) |  | 
**Factory** | [**Factory**](Factory.md) |  | 
**UnmappedTags** | **[]string** | Streaming tag names with no active metric mapped to them, sorted. | [readonly] 
**ObservedTagCount** | **int32** | Number of tags in the device&#39;s message this hour. | [readonly] 
**MappedTagCount** | **int32** | How many of the observed tags are mapped to a metric (&#x60;observed_tag_count&#x60; minus unmapped). | [readonly] 
**HasRecentMessage** | **bool** | False when the device sent no telemetry this hour, in which case the tag lists are empty because nothing was observed, not because everything is mapped.  | [readonly] 

## Methods

### NewDeviceTags

`func NewDeviceTags(device DeviceTagsDevice, factory Factory, unmappedTags []string, observedTagCount int32, mappedTagCount int32, hasRecentMessage bool, ) *DeviceTags`

NewDeviceTags instantiates a new DeviceTags object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeviceTagsWithDefaults

`func NewDeviceTagsWithDefaults() *DeviceTags`

NewDeviceTagsWithDefaults instantiates a new DeviceTags object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDevice

`func (o *DeviceTags) GetDevice() DeviceTagsDevice`

GetDevice returns the Device field if non-nil, zero value otherwise.

### GetDeviceOk

`func (o *DeviceTags) GetDeviceOk() (*DeviceTagsDevice, bool)`

GetDeviceOk returns a tuple with the Device field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDevice

`func (o *DeviceTags) SetDevice(v DeviceTagsDevice)`

SetDevice sets Device field to given value.


### GetFactory

`func (o *DeviceTags) GetFactory() Factory`

GetFactory returns the Factory field if non-nil, zero value otherwise.

### GetFactoryOk

`func (o *DeviceTags) GetFactoryOk() (*Factory, bool)`

GetFactoryOk returns a tuple with the Factory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFactory

`func (o *DeviceTags) SetFactory(v Factory)`

SetFactory sets Factory field to given value.


### GetUnmappedTags

`func (o *DeviceTags) GetUnmappedTags() []string`

GetUnmappedTags returns the UnmappedTags field if non-nil, zero value otherwise.

### GetUnmappedTagsOk

`func (o *DeviceTags) GetUnmappedTagsOk() (*[]string, bool)`

GetUnmappedTagsOk returns a tuple with the UnmappedTags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnmappedTags

`func (o *DeviceTags) SetUnmappedTags(v []string)`

SetUnmappedTags sets UnmappedTags field to given value.


### GetObservedTagCount

`func (o *DeviceTags) GetObservedTagCount() int32`

GetObservedTagCount returns the ObservedTagCount field if non-nil, zero value otherwise.

### GetObservedTagCountOk

`func (o *DeviceTags) GetObservedTagCountOk() (*int32, bool)`

GetObservedTagCountOk returns a tuple with the ObservedTagCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObservedTagCount

`func (o *DeviceTags) SetObservedTagCount(v int32)`

SetObservedTagCount sets ObservedTagCount field to given value.


### GetMappedTagCount

`func (o *DeviceTags) GetMappedTagCount() int32`

GetMappedTagCount returns the MappedTagCount field if non-nil, zero value otherwise.

### GetMappedTagCountOk

`func (o *DeviceTags) GetMappedTagCountOk() (*int32, bool)`

GetMappedTagCountOk returns a tuple with the MappedTagCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMappedTagCount

`func (o *DeviceTags) SetMappedTagCount(v int32)`

SetMappedTagCount sets MappedTagCount field to given value.


### GetHasRecentMessage

`func (o *DeviceTags) GetHasRecentMessage() bool`

GetHasRecentMessage returns the HasRecentMessage field if non-nil, zero value otherwise.

### GetHasRecentMessageOk

`func (o *DeviceTags) GetHasRecentMessageOk() (*bool, bool)`

GetHasRecentMessageOk returns a tuple with the HasRecentMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasRecentMessage

`func (o *DeviceTags) SetHasRecentMessage(v bool)`

SetHasRecentMessage sets HasRecentMessage field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


