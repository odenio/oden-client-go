# DeleteStateReasonsRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Lines** | [**[]Line**](Line.md) |  | 
**Category** | [**StateCategory**](StateCategory.md) |  | 
**Name** | **string** |  | 

## Methods

### NewDeleteStateReasonsRequest

`func NewDeleteStateReasonsRequest(lines []Line, category StateCategory, name string, ) *DeleteStateReasonsRequest`

NewDeleteStateReasonsRequest instantiates a new DeleteStateReasonsRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeleteStateReasonsRequestWithDefaults

`func NewDeleteStateReasonsRequestWithDefaults() *DeleteStateReasonsRequest`

NewDeleteStateReasonsRequestWithDefaults instantiates a new DeleteStateReasonsRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLines

`func (o *DeleteStateReasonsRequest) GetLines() []Line`

GetLines returns the Lines field if non-nil, zero value otherwise.

### GetLinesOk

`func (o *DeleteStateReasonsRequest) GetLinesOk() (*[]Line, bool)`

GetLinesOk returns a tuple with the Lines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLines

`func (o *DeleteStateReasonsRequest) SetLines(v []Line)`

SetLines sets Lines field to given value.


### GetCategory

`func (o *DeleteStateReasonsRequest) GetCategory() StateCategory`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *DeleteStateReasonsRequest) GetCategoryOk() (*StateCategory, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *DeleteStateReasonsRequest) SetCategory(v StateCategory)`

SetCategory sets Category field to given value.


### GetName

`func (o *DeleteStateReasonsRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *DeleteStateReasonsRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *DeleteStateReasonsRequest) SetName(v string)`

SetName sets Name field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


