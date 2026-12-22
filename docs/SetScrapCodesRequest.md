# SetScrapCodesRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Factory** | [**Factory**](Factory.md) |  | 
**ScrapCodes** | [**[]SetScrapCodesRequestScrapCodesInner**](SetScrapCodesRequestScrapCodesInner.md) |  | 

## Methods

### NewSetScrapCodesRequest

`func NewSetScrapCodesRequest(factory Factory, scrapCodes []SetScrapCodesRequestScrapCodesInner, ) *SetScrapCodesRequest`

NewSetScrapCodesRequest instantiates a new SetScrapCodesRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSetScrapCodesRequestWithDefaults

`func NewSetScrapCodesRequestWithDefaults() *SetScrapCodesRequest`

NewSetScrapCodesRequestWithDefaults instantiates a new SetScrapCodesRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFactory

`func (o *SetScrapCodesRequest) GetFactory() Factory`

GetFactory returns the Factory field if non-nil, zero value otherwise.

### GetFactoryOk

`func (o *SetScrapCodesRequest) GetFactoryOk() (*Factory, bool)`

GetFactoryOk returns a tuple with the Factory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFactory

`func (o *SetScrapCodesRequest) SetFactory(v Factory)`

SetFactory sets Factory field to given value.


### GetScrapCodes

`func (o *SetScrapCodesRequest) GetScrapCodes() []SetScrapCodesRequestScrapCodesInner`

GetScrapCodes returns the ScrapCodes field if non-nil, zero value otherwise.

### GetScrapCodesOk

`func (o *SetScrapCodesRequest) GetScrapCodesOk() (*[]SetScrapCodesRequestScrapCodesInner, bool)`

GetScrapCodesOk returns a tuple with the ScrapCodes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScrapCodes

`func (o *SetScrapCodesRequest) SetScrapCodes(v []SetScrapCodesRequestScrapCodesInner)`

SetScrapCodes sets ScrapCodes field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


