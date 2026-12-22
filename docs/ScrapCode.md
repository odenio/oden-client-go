# ScrapCode

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] [readonly] 
**Code** | Pointer to **string** | The code as it appears in scrap/yield raw data. | [optional] 
**DisplayName** | Pointer to **string** |  | [optional] 
**Factory** | Pointer to [**Factory**](Factory.md) |  | [optional] 

## Methods

### NewScrapCode

`func NewScrapCode() *ScrapCode`

NewScrapCode instantiates a new ScrapCode object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScrapCodeWithDefaults

`func NewScrapCodeWithDefaults() *ScrapCode`

NewScrapCodeWithDefaults instantiates a new ScrapCode object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ScrapCode) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ScrapCode) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ScrapCode) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ScrapCode) HasId() bool`

HasId returns a boolean if a field has been set.

### GetCode

`func (o *ScrapCode) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *ScrapCode) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *ScrapCode) SetCode(v string)`

SetCode sets Code field to given value.

### HasCode

`func (o *ScrapCode) HasCode() bool`

HasCode returns a boolean if a field has been set.

### GetDisplayName

`func (o *ScrapCode) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *ScrapCode) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *ScrapCode) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *ScrapCode) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetFactory

`func (o *ScrapCode) GetFactory() Factory`

GetFactory returns the Factory field if non-nil, zero value otherwise.

### GetFactoryOk

`func (o *ScrapCode) GetFactoryOk() (*Factory, bool)`

GetFactoryOk returns a tuple with the Factory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFactory

`func (o *ScrapCode) SetFactory(v Factory)`

SetFactory sets Factory field to given value.

### HasFactory

`func (o *ScrapCode) HasFactory() bool`

HasFactory returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


