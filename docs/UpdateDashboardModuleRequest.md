# UpdateDashboardModuleRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Name** | Pointer to **string** |  | [optional] 
**Description** | Pointer to **string** | Send an empty string to clear. | [optional] 
**Statement** | Pointer to **string** |  | [optional] 
**Visualization** | Pointer to **string** |  | [optional] 
**Row** | Pointer to **int32** |  | [optional] 
**Col** | Pointer to **int32** |  | [optional] 
**NumColumns** | Pointer to **int32** |  | [optional] 
**Options** | Pointer to **interface{}** | Visualization options, as a JSON object or a JSON-encoded string. | [optional] 
**Question** | Pointer to **string** | Oden-admin only. Omit to keep; send an empty string to clear. | [optional] 
**Interpretation** | Pointer to **string** | Oden-admin only. Omit to keep; send an empty string to clear. | [optional] 

## Methods

### NewUpdateDashboardModuleRequest

`func NewUpdateDashboardModuleRequest(id string, ) *UpdateDashboardModuleRequest`

NewUpdateDashboardModuleRequest instantiates a new UpdateDashboardModuleRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateDashboardModuleRequestWithDefaults

`func NewUpdateDashboardModuleRequestWithDefaults() *UpdateDashboardModuleRequest`

NewUpdateDashboardModuleRequestWithDefaults instantiates a new UpdateDashboardModuleRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *UpdateDashboardModuleRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *UpdateDashboardModuleRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *UpdateDashboardModuleRequest) SetId(v string)`

SetId sets Id field to given value.


### GetName

`func (o *UpdateDashboardModuleRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *UpdateDashboardModuleRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *UpdateDashboardModuleRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *UpdateDashboardModuleRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### GetDescription

`func (o *UpdateDashboardModuleRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *UpdateDashboardModuleRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *UpdateDashboardModuleRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *UpdateDashboardModuleRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetStatement

`func (o *UpdateDashboardModuleRequest) GetStatement() string`

GetStatement returns the Statement field if non-nil, zero value otherwise.

### GetStatementOk

`func (o *UpdateDashboardModuleRequest) GetStatementOk() (*string, bool)`

GetStatementOk returns a tuple with the Statement field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatement

`func (o *UpdateDashboardModuleRequest) SetStatement(v string)`

SetStatement sets Statement field to given value.

### HasStatement

`func (o *UpdateDashboardModuleRequest) HasStatement() bool`

HasStatement returns a boolean if a field has been set.

### GetVisualization

`func (o *UpdateDashboardModuleRequest) GetVisualization() string`

GetVisualization returns the Visualization field if non-nil, zero value otherwise.

### GetVisualizationOk

`func (o *UpdateDashboardModuleRequest) GetVisualizationOk() (*string, bool)`

GetVisualizationOk returns a tuple with the Visualization field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisualization

`func (o *UpdateDashboardModuleRequest) SetVisualization(v string)`

SetVisualization sets Visualization field to given value.

### HasVisualization

`func (o *UpdateDashboardModuleRequest) HasVisualization() bool`

HasVisualization returns a boolean if a field has been set.

### GetRow

`func (o *UpdateDashboardModuleRequest) GetRow() int32`

GetRow returns the Row field if non-nil, zero value otherwise.

### GetRowOk

`func (o *UpdateDashboardModuleRequest) GetRowOk() (*int32, bool)`

GetRowOk returns a tuple with the Row field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRow

`func (o *UpdateDashboardModuleRequest) SetRow(v int32)`

SetRow sets Row field to given value.

### HasRow

`func (o *UpdateDashboardModuleRequest) HasRow() bool`

HasRow returns a boolean if a field has been set.

### GetCol

`func (o *UpdateDashboardModuleRequest) GetCol() int32`

GetCol returns the Col field if non-nil, zero value otherwise.

### GetColOk

`func (o *UpdateDashboardModuleRequest) GetColOk() (*int32, bool)`

GetColOk returns a tuple with the Col field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCol

`func (o *UpdateDashboardModuleRequest) SetCol(v int32)`

SetCol sets Col field to given value.

### HasCol

`func (o *UpdateDashboardModuleRequest) HasCol() bool`

HasCol returns a boolean if a field has been set.

### GetNumColumns

`func (o *UpdateDashboardModuleRequest) GetNumColumns() int32`

GetNumColumns returns the NumColumns field if non-nil, zero value otherwise.

### GetNumColumnsOk

`func (o *UpdateDashboardModuleRequest) GetNumColumnsOk() (*int32, bool)`

GetNumColumnsOk returns a tuple with the NumColumns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumColumns

`func (o *UpdateDashboardModuleRequest) SetNumColumns(v int32)`

SetNumColumns sets NumColumns field to given value.

### HasNumColumns

`func (o *UpdateDashboardModuleRequest) HasNumColumns() bool`

HasNumColumns returns a boolean if a field has been set.

### GetOptions

`func (o *UpdateDashboardModuleRequest) GetOptions() interface{}`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *UpdateDashboardModuleRequest) GetOptionsOk() (*interface{}, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *UpdateDashboardModuleRequest) SetOptions(v interface{})`

SetOptions sets Options field to given value.

### HasOptions

`func (o *UpdateDashboardModuleRequest) HasOptions() bool`

HasOptions returns a boolean if a field has been set.

### SetOptionsNil

`func (o *UpdateDashboardModuleRequest) SetOptionsNil(b bool)`

 SetOptionsNil sets the value for Options to be an explicit nil

### UnsetOptions
`func (o *UpdateDashboardModuleRequest) UnsetOptions()`

UnsetOptions ensures that no value is present for Options, not even an explicit nil
### GetQuestion

`func (o *UpdateDashboardModuleRequest) GetQuestion() string`

GetQuestion returns the Question field if non-nil, zero value otherwise.

### GetQuestionOk

`func (o *UpdateDashboardModuleRequest) GetQuestionOk() (*string, bool)`

GetQuestionOk returns a tuple with the Question field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuestion

`func (o *UpdateDashboardModuleRequest) SetQuestion(v string)`

SetQuestion sets Question field to given value.

### HasQuestion

`func (o *UpdateDashboardModuleRequest) HasQuestion() bool`

HasQuestion returns a boolean if a field has been set.

### GetInterpretation

`func (o *UpdateDashboardModuleRequest) GetInterpretation() string`

GetInterpretation returns the Interpretation field if non-nil, zero value otherwise.

### GetInterpretationOk

`func (o *UpdateDashboardModuleRequest) GetInterpretationOk() (*string, bool)`

GetInterpretationOk returns a tuple with the Interpretation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterpretation

`func (o *UpdateDashboardModuleRequest) SetInterpretation(v string)`

SetInterpretation sets Interpretation field to given value.

### HasInterpretation

`func (o *UpdateDashboardModuleRequest) HasInterpretation() bool`

HasInterpretation returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


