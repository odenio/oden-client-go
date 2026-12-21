# SearchMachinesRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Line** | [**Line**](Line.md) |  | 
**Id** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 

## Methods

### NewSearchMachinesRequest

`func NewSearchMachinesRequest(line Line, ) *SearchMachinesRequest`

NewSearchMachinesRequest instantiates a new SearchMachinesRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSearchMachinesRequestWithDefaults

`func NewSearchMachinesRequestWithDefaults() *SearchMachinesRequest`

NewSearchMachinesRequestWithDefaults instantiates a new SearchMachinesRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLine

`func (o *SearchMachinesRequest) GetLine() Line`

GetLine returns the Line field if non-nil, zero value otherwise.

### GetLineOk

`func (o *SearchMachinesRequest) GetLineOk() (*Line, bool)`

GetLineOk returns a tuple with the Line field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLine

`func (o *SearchMachinesRequest) SetLine(v Line)`

SetLine sets Line field to given value.


### GetId

`func (o *SearchMachinesRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SearchMachinesRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SearchMachinesRequest) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SearchMachinesRequest) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *SearchMachinesRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SearchMachinesRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SearchMachinesRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SearchMachinesRequest) HasName() bool`

HasName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


