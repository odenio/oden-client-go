# SetMachineRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**Line** | [**Line**](Line.md) |  | 
**Name** | Pointer to **string** |  | [optional] 
**Device** | Pointer to [**Device**](Device.md) |  | [optional] 

## Methods

### NewSetMachineRequest

`func NewSetMachineRequest(line Line, ) *SetMachineRequest`

NewSetMachineRequest instantiates a new SetMachineRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSetMachineRequestWithDefaults

`func NewSetMachineRequestWithDefaults() *SetMachineRequest`

NewSetMachineRequestWithDefaults instantiates a new SetMachineRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SetMachineRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SetMachineRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SetMachineRequest) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SetMachineRequest) HasId() bool`

HasId returns a boolean if a field has been set.

### GetLine

`func (o *SetMachineRequest) GetLine() Line`

GetLine returns the Line field if non-nil, zero value otherwise.

### GetLineOk

`func (o *SetMachineRequest) GetLineOk() (*Line, bool)`

GetLineOk returns a tuple with the Line field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLine

`func (o *SetMachineRequest) SetLine(v Line)`

SetLine sets Line field to given value.


### GetName

`func (o *SetMachineRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SetMachineRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SetMachineRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SetMachineRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### GetDevice

`func (o *SetMachineRequest) GetDevice() Device`

GetDevice returns the Device field if non-nil, zero value otherwise.

### GetDeviceOk

`func (o *SetMachineRequest) GetDeviceOk() (*Device, bool)`

GetDeviceOk returns a tuple with the Device field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDevice

`func (o *SetMachineRequest) SetDevice(v Device)`

SetDevice sets Device field to given value.

### HasDevice

`func (o *SetMachineRequest) HasDevice() bool`

HasDevice returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


