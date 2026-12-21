# SetDeviceRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**Factory** | Pointer to [**Factory**](Factory.md) |  | [optional] 
**DisplayName** | Pointer to **string** |  | [optional] 
**EdgeAddress** | Pointer to **string** |  | [optional] 
**Port** | Pointer to **int64** |  | [optional] 
**BatchSize** | Pointer to **int64** |  | [optional] 
**CustomerSlug** | Pointer to **string** | Create only. Defaults to the organization name. | [optional] 
**SiteSlug** | Pointer to **string** | Create only. Defaults to the factory name. | [optional] 

## Methods

### NewSetDeviceRequest

`func NewSetDeviceRequest() *SetDeviceRequest`

NewSetDeviceRequest instantiates a new SetDeviceRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSetDeviceRequestWithDefaults

`func NewSetDeviceRequestWithDefaults() *SetDeviceRequest`

NewSetDeviceRequestWithDefaults instantiates a new SetDeviceRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SetDeviceRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SetDeviceRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SetDeviceRequest) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SetDeviceRequest) HasId() bool`

HasId returns a boolean if a field has been set.

### GetFactory

`func (o *SetDeviceRequest) GetFactory() Factory`

GetFactory returns the Factory field if non-nil, zero value otherwise.

### GetFactoryOk

`func (o *SetDeviceRequest) GetFactoryOk() (*Factory, bool)`

GetFactoryOk returns a tuple with the Factory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFactory

`func (o *SetDeviceRequest) SetFactory(v Factory)`

SetFactory sets Factory field to given value.

### HasFactory

`func (o *SetDeviceRequest) HasFactory() bool`

HasFactory returns a boolean if a field has been set.

### GetDisplayName

`func (o *SetDeviceRequest) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *SetDeviceRequest) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *SetDeviceRequest) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *SetDeviceRequest) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetEdgeAddress

`func (o *SetDeviceRequest) GetEdgeAddress() string`

GetEdgeAddress returns the EdgeAddress field if non-nil, zero value otherwise.

### GetEdgeAddressOk

`func (o *SetDeviceRequest) GetEdgeAddressOk() (*string, bool)`

GetEdgeAddressOk returns a tuple with the EdgeAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEdgeAddress

`func (o *SetDeviceRequest) SetEdgeAddress(v string)`

SetEdgeAddress sets EdgeAddress field to given value.

### HasEdgeAddress

`func (o *SetDeviceRequest) HasEdgeAddress() bool`

HasEdgeAddress returns a boolean if a field has been set.

### GetPort

`func (o *SetDeviceRequest) GetPort() int64`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *SetDeviceRequest) GetPortOk() (*int64, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *SetDeviceRequest) SetPort(v int64)`

SetPort sets Port field to given value.

### HasPort

`func (o *SetDeviceRequest) HasPort() bool`

HasPort returns a boolean if a field has been set.

### GetBatchSize

`func (o *SetDeviceRequest) GetBatchSize() int64`

GetBatchSize returns the BatchSize field if non-nil, zero value otherwise.

### GetBatchSizeOk

`func (o *SetDeviceRequest) GetBatchSizeOk() (*int64, bool)`

GetBatchSizeOk returns a tuple with the BatchSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatchSize

`func (o *SetDeviceRequest) SetBatchSize(v int64)`

SetBatchSize sets BatchSize field to given value.

### HasBatchSize

`func (o *SetDeviceRequest) HasBatchSize() bool`

HasBatchSize returns a boolean if a field has been set.

### GetCustomerSlug

`func (o *SetDeviceRequest) GetCustomerSlug() string`

GetCustomerSlug returns the CustomerSlug field if non-nil, zero value otherwise.

### GetCustomerSlugOk

`func (o *SetDeviceRequest) GetCustomerSlugOk() (*string, bool)`

GetCustomerSlugOk returns a tuple with the CustomerSlug field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerSlug

`func (o *SetDeviceRequest) SetCustomerSlug(v string)`

SetCustomerSlug sets CustomerSlug field to given value.

### HasCustomerSlug

`func (o *SetDeviceRequest) HasCustomerSlug() bool`

HasCustomerSlug returns a boolean if a field has been set.

### GetSiteSlug

`func (o *SetDeviceRequest) GetSiteSlug() string`

GetSiteSlug returns the SiteSlug field if non-nil, zero value otherwise.

### GetSiteSlugOk

`func (o *SetDeviceRequest) GetSiteSlugOk() (*string, bool)`

GetSiteSlugOk returns a tuple with the SiteSlug field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSiteSlug

`func (o *SetDeviceRequest) SetSiteSlug(v string)`

SetSiteSlug sets SiteSlug field to given value.

### HasSiteSlug

`func (o *SetDeviceRequest) HasSiteSlug() bool`

HasSiteSlug returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


