# Product

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**OutputMultiplier** | Pointer to **int64** | How many units of output one production cycle of this product yields (for example, 4 for a four-cavity mold). Used when counting output. Only read by &#x60;product/set&#x60;; ignored by search and delete.  | [optional] 
**Match** | Pointer to [**Match**](Match.md) |  | [optional] [default to UNIQUE]

## Methods

### NewProduct

`func NewProduct() *Product`

NewProduct instantiates a new Product object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProductWithDefaults

`func NewProductWithDefaults() *Product`

NewProductWithDefaults instantiates a new Product object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Product) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Product) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Product) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *Product) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *Product) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *Product) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *Product) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *Product) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOutputMultiplier

`func (o *Product) GetOutputMultiplier() int64`

GetOutputMultiplier returns the OutputMultiplier field if non-nil, zero value otherwise.

### GetOutputMultiplierOk

`func (o *Product) GetOutputMultiplierOk() (*int64, bool)`

GetOutputMultiplierOk returns a tuple with the OutputMultiplier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutputMultiplier

`func (o *Product) SetOutputMultiplier(v int64)`

SetOutputMultiplier sets OutputMultiplier field to given value.

### HasOutputMultiplier

`func (o *Product) HasOutputMultiplier() bool`

HasOutputMultiplier returns a boolean if a field has been set.

### GetMatch

`func (o *Product) GetMatch() Match`

GetMatch returns the Match field if non-nil, zero value otherwise.

### GetMatchOk

`func (o *Product) GetMatchOk() (*Match, bool)`

GetMatchOk returns a tuple with the Match field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMatch

`func (o *Product) SetMatch(v Match)`

SetMatch sets Match field to given value.

### HasMatch

`func (o *Product) HasMatch() bool`

HasMatch returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


