# UpdateStateReasonsRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Lines** | [**[]Line**](Line.md) |  | 
**Category** | [**StateCategory**](StateCategory.md) |  | 
**Name** | **string** | The reason&#39;s current name. | 
**NewName** | Pointer to **string** | Rename the reason to this. | [optional] 
**Active** | Pointer to **bool** | Activate (true) or deactivate (false) the reason. Omit to keep each line&#39;s current value. | [optional] 

## Methods

### NewUpdateStateReasonsRequest

`func NewUpdateStateReasonsRequest(lines []Line, category StateCategory, name string, ) *UpdateStateReasonsRequest`

NewUpdateStateReasonsRequest instantiates a new UpdateStateReasonsRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateStateReasonsRequestWithDefaults

`func NewUpdateStateReasonsRequestWithDefaults() *UpdateStateReasonsRequest`

NewUpdateStateReasonsRequestWithDefaults instantiates a new UpdateStateReasonsRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLines

`func (o *UpdateStateReasonsRequest) GetLines() []Line`

GetLines returns the Lines field if non-nil, zero value otherwise.

### GetLinesOk

`func (o *UpdateStateReasonsRequest) GetLinesOk() (*[]Line, bool)`

GetLinesOk returns a tuple with the Lines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLines

`func (o *UpdateStateReasonsRequest) SetLines(v []Line)`

SetLines sets Lines field to given value.


### GetCategory

`func (o *UpdateStateReasonsRequest) GetCategory() StateCategory`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *UpdateStateReasonsRequest) GetCategoryOk() (*StateCategory, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *UpdateStateReasonsRequest) SetCategory(v StateCategory)`

SetCategory sets Category field to given value.


### GetName

`func (o *UpdateStateReasonsRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *UpdateStateReasonsRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *UpdateStateReasonsRequest) SetName(v string)`

SetName sets Name field to given value.


### GetNewName

`func (o *UpdateStateReasonsRequest) GetNewName() string`

GetNewName returns the NewName field if non-nil, zero value otherwise.

### GetNewNameOk

`func (o *UpdateStateReasonsRequest) GetNewNameOk() (*string, bool)`

GetNewNameOk returns a tuple with the NewName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNewName

`func (o *UpdateStateReasonsRequest) SetNewName(v string)`

SetNewName sets NewName field to given value.

### HasNewName

`func (o *UpdateStateReasonsRequest) HasNewName() bool`

HasNewName returns a boolean if a field has been set.

### GetActive

`func (o *UpdateStateReasonsRequest) GetActive() bool`

GetActive returns the Active field if non-nil, zero value otherwise.

### GetActiveOk

`func (o *UpdateStateReasonsRequest) GetActiveOk() (*bool, bool)`

GetActiveOk returns a tuple with the Active field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActive

`func (o *UpdateStateReasonsRequest) SetActive(v bool)`

SetActive sets Active field to given value.

### HasActive

`func (o *UpdateStateReasonsRequest) HasActive() bool`

HasActive returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


