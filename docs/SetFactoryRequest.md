# SetFactoryRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**OrganizationId** | Pointer to **string** | Create only, Oden admins: the organization to create the factory in. Defaults to your own. On update it must match the factory&#39;s organization.  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**SecondaryName** | Pointer to **string** |  | [optional] 
**Timezone** | Pointer to **string** | IANA time zone, e.g. America/New_York | [optional] 
**Visible** | Pointer to **bool** |  | [optional] [default to true]

## Methods

### NewSetFactoryRequest

`func NewSetFactoryRequest() *SetFactoryRequest`

NewSetFactoryRequest instantiates a new SetFactoryRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSetFactoryRequestWithDefaults

`func NewSetFactoryRequestWithDefaults() *SetFactoryRequest`

NewSetFactoryRequestWithDefaults instantiates a new SetFactoryRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SetFactoryRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SetFactoryRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SetFactoryRequest) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SetFactoryRequest) HasId() bool`

HasId returns a boolean if a field has been set.

### GetOrganizationId

`func (o *SetFactoryRequest) GetOrganizationId() string`

GetOrganizationId returns the OrganizationId field if non-nil, zero value otherwise.

### GetOrganizationIdOk

`func (o *SetFactoryRequest) GetOrganizationIdOk() (*string, bool)`

GetOrganizationIdOk returns a tuple with the OrganizationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationId

`func (o *SetFactoryRequest) SetOrganizationId(v string)`

SetOrganizationId sets OrganizationId field to given value.

### HasOrganizationId

`func (o *SetFactoryRequest) HasOrganizationId() bool`

HasOrganizationId returns a boolean if a field has been set.

### GetName

`func (o *SetFactoryRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SetFactoryRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SetFactoryRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SetFactoryRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### GetSecondaryName

`func (o *SetFactoryRequest) GetSecondaryName() string`

GetSecondaryName returns the SecondaryName field if non-nil, zero value otherwise.

### GetSecondaryNameOk

`func (o *SetFactoryRequest) GetSecondaryNameOk() (*string, bool)`

GetSecondaryNameOk returns a tuple with the SecondaryName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecondaryName

`func (o *SetFactoryRequest) SetSecondaryName(v string)`

SetSecondaryName sets SecondaryName field to given value.

### HasSecondaryName

`func (o *SetFactoryRequest) HasSecondaryName() bool`

HasSecondaryName returns a boolean if a field has been set.

### GetTimezone

`func (o *SetFactoryRequest) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *SetFactoryRequest) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *SetFactoryRequest) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.

### HasTimezone

`func (o *SetFactoryRequest) HasTimezone() bool`

HasTimezone returns a boolean if a field has been set.

### GetVisible

`func (o *SetFactoryRequest) GetVisible() bool`

GetVisible returns the Visible field if non-nil, zero value otherwise.

### GetVisibleOk

`func (o *SetFactoryRequest) GetVisibleOk() (*bool, bool)`

GetVisibleOk returns a tuple with the Visible field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisible

`func (o *SetFactoryRequest) SetVisible(v bool)`

SetVisible sets Visible field to given value.

### HasVisible

`func (o *SetFactoryRequest) HasVisible() bool`

HasVisible returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


