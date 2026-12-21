# BulkSetTargetsRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Targets** | [**[]Target**](Target.md) |  | 

## Methods

### NewBulkSetTargetsRequest

`func NewBulkSetTargetsRequest(targets []Target, ) *BulkSetTargetsRequest`

NewBulkSetTargetsRequest instantiates a new BulkSetTargetsRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBulkSetTargetsRequestWithDefaults

`func NewBulkSetTargetsRequestWithDefaults() *BulkSetTargetsRequest`

NewBulkSetTargetsRequestWithDefaults instantiates a new BulkSetTargetsRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTargets

`func (o *BulkSetTargetsRequest) GetTargets() []Target`

GetTargets returns the Targets field if non-nil, zero value otherwise.

### GetTargetsOk

`func (o *BulkSetTargetsRequest) GetTargetsOk() (*[]Target, bool)`

GetTargetsOk returns a tuple with the Targets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargets

`func (o *BulkSetTargetsRequest) SetTargets(v []Target)`

SetTargets sets Targets field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


