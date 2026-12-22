# SearchShiftGroupsRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **int32** |  | [optional] 
**Line** | Pointer to [**Line**](Line.md) |  | [optional] 
**Factory** | Pointer to [**Factory**](Factory.md) |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 

## Methods

### NewSearchShiftGroupsRequest

`func NewSearchShiftGroupsRequest() *SearchShiftGroupsRequest`

NewSearchShiftGroupsRequest instantiates a new SearchShiftGroupsRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSearchShiftGroupsRequestWithDefaults

`func NewSearchShiftGroupsRequestWithDefaults() *SearchShiftGroupsRequest`

NewSearchShiftGroupsRequestWithDefaults instantiates a new SearchShiftGroupsRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SearchShiftGroupsRequest) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SearchShiftGroupsRequest) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SearchShiftGroupsRequest) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *SearchShiftGroupsRequest) HasId() bool`

HasId returns a boolean if a field has been set.

### GetLine

`func (o *SearchShiftGroupsRequest) GetLine() Line`

GetLine returns the Line field if non-nil, zero value otherwise.

### GetLineOk

`func (o *SearchShiftGroupsRequest) GetLineOk() (*Line, bool)`

GetLineOk returns a tuple with the Line field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLine

`func (o *SearchShiftGroupsRequest) SetLine(v Line)`

SetLine sets Line field to given value.

### HasLine

`func (o *SearchShiftGroupsRequest) HasLine() bool`

HasLine returns a boolean if a field has been set.

### GetFactory

`func (o *SearchShiftGroupsRequest) GetFactory() Factory`

GetFactory returns the Factory field if non-nil, zero value otherwise.

### GetFactoryOk

`func (o *SearchShiftGroupsRequest) GetFactoryOk() (*Factory, bool)`

GetFactoryOk returns a tuple with the Factory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFactory

`func (o *SearchShiftGroupsRequest) SetFactory(v Factory)`

SetFactory sets Factory field to given value.

### HasFactory

`func (o *SearchShiftGroupsRequest) HasFactory() bool`

HasFactory returns a boolean if a field has been set.

### GetName

`func (o *SearchShiftGroupsRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SearchShiftGroupsRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SearchShiftGroupsRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SearchShiftGroupsRequest) HasName() bool`

HasName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


