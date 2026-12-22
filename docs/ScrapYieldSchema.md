# ScrapYieldSchema

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**Factory** | Pointer to [**Factory**](Factory.md) |  | [optional] 
**ScrapJsonPath** | Pointer to **string** | Top-level raw_data key holding the scrap amount. | [optional] 
**ScrapConversionFactor** | Pointer to **float64** |  | [optional] 
**ScrapUnit** | Pointer to [**Unit**](Unit.md) |  | [optional] 
**YieldJsonPath** | Pointer to **string** | Top-level raw_data key holding the yield amount. | [optional] 
**YieldConversionFactor** | Pointer to **float64** |  | [optional] 
**YieldUnit** | Pointer to [**Unit**](Unit.md) |  | [optional] 
**ScrapCodeJsonPath** | Pointer to **string** | Top-level raw_data key holding the scrap code; empty when unused. | [optional] 

## Methods

### NewScrapYieldSchema

`func NewScrapYieldSchema() *ScrapYieldSchema`

NewScrapYieldSchema instantiates a new ScrapYieldSchema object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScrapYieldSchemaWithDefaults

`func NewScrapYieldSchemaWithDefaults() *ScrapYieldSchema`

NewScrapYieldSchemaWithDefaults instantiates a new ScrapYieldSchema object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ScrapYieldSchema) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ScrapYieldSchema) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ScrapYieldSchema) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ScrapYieldSchema) HasId() bool`

HasId returns a boolean if a field has been set.

### GetFactory

`func (o *ScrapYieldSchema) GetFactory() Factory`

GetFactory returns the Factory field if non-nil, zero value otherwise.

### GetFactoryOk

`func (o *ScrapYieldSchema) GetFactoryOk() (*Factory, bool)`

GetFactoryOk returns a tuple with the Factory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFactory

`func (o *ScrapYieldSchema) SetFactory(v Factory)`

SetFactory sets Factory field to given value.

### HasFactory

`func (o *ScrapYieldSchema) HasFactory() bool`

HasFactory returns a boolean if a field has been set.

### GetScrapJsonPath

`func (o *ScrapYieldSchema) GetScrapJsonPath() string`

GetScrapJsonPath returns the ScrapJsonPath field if non-nil, zero value otherwise.

### GetScrapJsonPathOk

`func (o *ScrapYieldSchema) GetScrapJsonPathOk() (*string, bool)`

GetScrapJsonPathOk returns a tuple with the ScrapJsonPath field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScrapJsonPath

`func (o *ScrapYieldSchema) SetScrapJsonPath(v string)`

SetScrapJsonPath sets ScrapJsonPath field to given value.

### HasScrapJsonPath

`func (o *ScrapYieldSchema) HasScrapJsonPath() bool`

HasScrapJsonPath returns a boolean if a field has been set.

### GetScrapConversionFactor

`func (o *ScrapYieldSchema) GetScrapConversionFactor() float64`

GetScrapConversionFactor returns the ScrapConversionFactor field if non-nil, zero value otherwise.

### GetScrapConversionFactorOk

`func (o *ScrapYieldSchema) GetScrapConversionFactorOk() (*float64, bool)`

GetScrapConversionFactorOk returns a tuple with the ScrapConversionFactor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScrapConversionFactor

`func (o *ScrapYieldSchema) SetScrapConversionFactor(v float64)`

SetScrapConversionFactor sets ScrapConversionFactor field to given value.

### HasScrapConversionFactor

`func (o *ScrapYieldSchema) HasScrapConversionFactor() bool`

HasScrapConversionFactor returns a boolean if a field has been set.

### GetScrapUnit

`func (o *ScrapYieldSchema) GetScrapUnit() Unit`

GetScrapUnit returns the ScrapUnit field if non-nil, zero value otherwise.

### GetScrapUnitOk

`func (o *ScrapYieldSchema) GetScrapUnitOk() (*Unit, bool)`

GetScrapUnitOk returns a tuple with the ScrapUnit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScrapUnit

`func (o *ScrapYieldSchema) SetScrapUnit(v Unit)`

SetScrapUnit sets ScrapUnit field to given value.

### HasScrapUnit

`func (o *ScrapYieldSchema) HasScrapUnit() bool`

HasScrapUnit returns a boolean if a field has been set.

### GetYieldJsonPath

`func (o *ScrapYieldSchema) GetYieldJsonPath() string`

GetYieldJsonPath returns the YieldJsonPath field if non-nil, zero value otherwise.

### GetYieldJsonPathOk

`func (o *ScrapYieldSchema) GetYieldJsonPathOk() (*string, bool)`

GetYieldJsonPathOk returns a tuple with the YieldJsonPath field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetYieldJsonPath

`func (o *ScrapYieldSchema) SetYieldJsonPath(v string)`

SetYieldJsonPath sets YieldJsonPath field to given value.

### HasYieldJsonPath

`func (o *ScrapYieldSchema) HasYieldJsonPath() bool`

HasYieldJsonPath returns a boolean if a field has been set.

### GetYieldConversionFactor

`func (o *ScrapYieldSchema) GetYieldConversionFactor() float64`

GetYieldConversionFactor returns the YieldConversionFactor field if non-nil, zero value otherwise.

### GetYieldConversionFactorOk

`func (o *ScrapYieldSchema) GetYieldConversionFactorOk() (*float64, bool)`

GetYieldConversionFactorOk returns a tuple with the YieldConversionFactor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetYieldConversionFactor

`func (o *ScrapYieldSchema) SetYieldConversionFactor(v float64)`

SetYieldConversionFactor sets YieldConversionFactor field to given value.

### HasYieldConversionFactor

`func (o *ScrapYieldSchema) HasYieldConversionFactor() bool`

HasYieldConversionFactor returns a boolean if a field has been set.

### GetYieldUnit

`func (o *ScrapYieldSchema) GetYieldUnit() Unit`

GetYieldUnit returns the YieldUnit field if non-nil, zero value otherwise.

### GetYieldUnitOk

`func (o *ScrapYieldSchema) GetYieldUnitOk() (*Unit, bool)`

GetYieldUnitOk returns a tuple with the YieldUnit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetYieldUnit

`func (o *ScrapYieldSchema) SetYieldUnit(v Unit)`

SetYieldUnit sets YieldUnit field to given value.

### HasYieldUnit

`func (o *ScrapYieldSchema) HasYieldUnit() bool`

HasYieldUnit returns a boolean if a field has been set.

### GetScrapCodeJsonPath

`func (o *ScrapYieldSchema) GetScrapCodeJsonPath() string`

GetScrapCodeJsonPath returns the ScrapCodeJsonPath field if non-nil, zero value otherwise.

### GetScrapCodeJsonPathOk

`func (o *ScrapYieldSchema) GetScrapCodeJsonPathOk() (*string, bool)`

GetScrapCodeJsonPathOk returns a tuple with the ScrapCodeJsonPath field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScrapCodeJsonPath

`func (o *ScrapYieldSchema) SetScrapCodeJsonPath(v string)`

SetScrapCodeJsonPath sets ScrapCodeJsonPath field to given value.

### HasScrapCodeJsonPath

`func (o *ScrapYieldSchema) HasScrapCodeJsonPath() bool`

HasScrapCodeJsonPath returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


