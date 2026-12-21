# Device

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**DisplayName** | Pointer to **string** |  | [optional] 
**Factory** | Pointer to [**Factory**](Factory.md) |  | [optional] 
**EdgeAddress** | Pointer to **string** |  | [optional] 
**Port** | Pointer to **int64** |  | [optional] 
**BatchSize** | Pointer to **int64** |  | [optional] 
**CustomerSlug** | Pointer to **string** |  | [optional] [readonly] 
**SiteSlug** | Pointer to **string** |  | [optional] [readonly] 

## Methods

### NewDevice

`func NewDevice() *Device`

NewDevice instantiates a new Device object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeviceWithDefaults

`func NewDeviceWithDefaults() *Device`

NewDeviceWithDefaults instantiates a new Device object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Device) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Device) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Device) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *Device) HasId() bool`

HasId returns a boolean if a field has been set.

### GetDisplayName

`func (o *Device) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *Device) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *Device) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *Device) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetFactory

`func (o *Device) GetFactory() Factory`

GetFactory returns the Factory field if non-nil, zero value otherwise.

### GetFactoryOk

`func (o *Device) GetFactoryOk() (*Factory, bool)`

GetFactoryOk returns a tuple with the Factory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFactory

`func (o *Device) SetFactory(v Factory)`

SetFactory sets Factory field to given value.

### HasFactory

`func (o *Device) HasFactory() bool`

HasFactory returns a boolean if a field has been set.

### GetEdgeAddress

`func (o *Device) GetEdgeAddress() string`

GetEdgeAddress returns the EdgeAddress field if non-nil, zero value otherwise.

### GetEdgeAddressOk

`func (o *Device) GetEdgeAddressOk() (*string, bool)`

GetEdgeAddressOk returns a tuple with the EdgeAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEdgeAddress

`func (o *Device) SetEdgeAddress(v string)`

SetEdgeAddress sets EdgeAddress field to given value.

### HasEdgeAddress

`func (o *Device) HasEdgeAddress() bool`

HasEdgeAddress returns a boolean if a field has been set.

### GetPort

`func (o *Device) GetPort() int64`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *Device) GetPortOk() (*int64, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *Device) SetPort(v int64)`

SetPort sets Port field to given value.

### HasPort

`func (o *Device) HasPort() bool`

HasPort returns a boolean if a field has been set.

### GetBatchSize

`func (o *Device) GetBatchSize() int64`

GetBatchSize returns the BatchSize field if non-nil, zero value otherwise.

### GetBatchSizeOk

`func (o *Device) GetBatchSizeOk() (*int64, bool)`

GetBatchSizeOk returns a tuple with the BatchSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatchSize

`func (o *Device) SetBatchSize(v int64)`

SetBatchSize sets BatchSize field to given value.

### HasBatchSize

`func (o *Device) HasBatchSize() bool`

HasBatchSize returns a boolean if a field has been set.

### GetCustomerSlug

`func (o *Device) GetCustomerSlug() string`

GetCustomerSlug returns the CustomerSlug field if non-nil, zero value otherwise.

### GetCustomerSlugOk

`func (o *Device) GetCustomerSlugOk() (*string, bool)`

GetCustomerSlugOk returns a tuple with the CustomerSlug field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerSlug

`func (o *Device) SetCustomerSlug(v string)`

SetCustomerSlug sets CustomerSlug field to given value.

### HasCustomerSlug

`func (o *Device) HasCustomerSlug() bool`

HasCustomerSlug returns a boolean if a field has been set.

### GetSiteSlug

`func (o *Device) GetSiteSlug() string`

GetSiteSlug returns the SiteSlug field if non-nil, zero value otherwise.

### GetSiteSlugOk

`func (o *Device) GetSiteSlugOk() (*string, bool)`

GetSiteSlugOk returns a tuple with the SiteSlug field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSiteSlug

`func (o *Device) SetSiteSlug(v string)`

SetSiteSlug sets SiteSlug field to given value.

### HasSiteSlug

`func (o *Device) HasSiteSlug() bool`

HasSiteSlug returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


