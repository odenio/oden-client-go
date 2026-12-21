# SearchDevicesRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**Factory** | Pointer to [**Factory**](Factory.md) |  | [optional] 
**DisplayName** | Pointer to **string** |  | [optional] 

## Methods

### NewSearchDevicesRequest

`func NewSearchDevicesRequest() *SearchDevicesRequest`

NewSearchDevicesRequest instantiates a new SearchDevicesRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSearchDevicesRequestWithDefaults

`func NewSearchDevicesRequestWithDefaults() *SearchDevicesRequest`

NewSearchDevicesRequestWithDefaults instantiates a new SearchDevicesRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SearchDevicesRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SearchDevicesRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SearchDevicesRequest) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SearchDevicesRequest) HasId() bool`

HasId returns a boolean if a field has been set.

### GetFactory

`func (o *SearchDevicesRequest) GetFactory() Factory`

GetFactory returns the Factory field if non-nil, zero value otherwise.

### GetFactoryOk

`func (o *SearchDevicesRequest) GetFactoryOk() (*Factory, bool)`

GetFactoryOk returns a tuple with the Factory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFactory

`func (o *SearchDevicesRequest) SetFactory(v Factory)`

SetFactory sets Factory field to given value.

### HasFactory

`func (o *SearchDevicesRequest) HasFactory() bool`

HasFactory returns a boolean if a field has been set.

### GetDisplayName

`func (o *SearchDevicesRequest) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *SearchDevicesRequest) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *SearchDevicesRequest) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *SearchDevicesRequest) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


