# CreateDashboardModuleRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DashboardId** | **string** |  | 
**Name** | **string** |  | 
**Description** | Pointer to **string** |  | [optional] 
**Statement** | **string** | The module&#39;s OQL. | 
**Visualization** | **string** |  | 
**Row** | Pointer to **int32** |  | [optional] [default to 0]
**Col** | Pointer to **int32** |  | [optional] [default to 0]
**NumColumns** | Pointer to **int32** |  | [optional] [default to 1]
**Options** | Pointer to **interface{}** | Visualization options, as a JSON object or a JSON-encoded string. | [optional] 
**Question** | Pointer to **string** | Oden-admin only. | [optional] 
**Interpretation** | Pointer to **string** | Oden-admin only. | [optional] 

## Methods

### NewCreateDashboardModuleRequest

`func NewCreateDashboardModuleRequest(dashboardId string, name string, statement string, visualization string, ) *CreateDashboardModuleRequest`

NewCreateDashboardModuleRequest instantiates a new CreateDashboardModuleRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateDashboardModuleRequestWithDefaults

`func NewCreateDashboardModuleRequestWithDefaults() *CreateDashboardModuleRequest`

NewCreateDashboardModuleRequestWithDefaults instantiates a new CreateDashboardModuleRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDashboardId

`func (o *CreateDashboardModuleRequest) GetDashboardId() string`

GetDashboardId returns the DashboardId field if non-nil, zero value otherwise.

### GetDashboardIdOk

`func (o *CreateDashboardModuleRequest) GetDashboardIdOk() (*string, bool)`

GetDashboardIdOk returns a tuple with the DashboardId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDashboardId

`func (o *CreateDashboardModuleRequest) SetDashboardId(v string)`

SetDashboardId sets DashboardId field to given value.


### GetName

`func (o *CreateDashboardModuleRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CreateDashboardModuleRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CreateDashboardModuleRequest) SetName(v string)`

SetName sets Name field to given value.


### GetDescription

`func (o *CreateDashboardModuleRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *CreateDashboardModuleRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *CreateDashboardModuleRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *CreateDashboardModuleRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetStatement

`func (o *CreateDashboardModuleRequest) GetStatement() string`

GetStatement returns the Statement field if non-nil, zero value otherwise.

### GetStatementOk

`func (o *CreateDashboardModuleRequest) GetStatementOk() (*string, bool)`

GetStatementOk returns a tuple with the Statement field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatement

`func (o *CreateDashboardModuleRequest) SetStatement(v string)`

SetStatement sets Statement field to given value.


### GetVisualization

`func (o *CreateDashboardModuleRequest) GetVisualization() string`

GetVisualization returns the Visualization field if non-nil, zero value otherwise.

### GetVisualizationOk

`func (o *CreateDashboardModuleRequest) GetVisualizationOk() (*string, bool)`

GetVisualizationOk returns a tuple with the Visualization field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisualization

`func (o *CreateDashboardModuleRequest) SetVisualization(v string)`

SetVisualization sets Visualization field to given value.


### GetRow

`func (o *CreateDashboardModuleRequest) GetRow() int32`

GetRow returns the Row field if non-nil, zero value otherwise.

### GetRowOk

`func (o *CreateDashboardModuleRequest) GetRowOk() (*int32, bool)`

GetRowOk returns a tuple with the Row field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRow

`func (o *CreateDashboardModuleRequest) SetRow(v int32)`

SetRow sets Row field to given value.

### HasRow

`func (o *CreateDashboardModuleRequest) HasRow() bool`

HasRow returns a boolean if a field has been set.

### GetCol

`func (o *CreateDashboardModuleRequest) GetCol() int32`

GetCol returns the Col field if non-nil, zero value otherwise.

### GetColOk

`func (o *CreateDashboardModuleRequest) GetColOk() (*int32, bool)`

GetColOk returns a tuple with the Col field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCol

`func (o *CreateDashboardModuleRequest) SetCol(v int32)`

SetCol sets Col field to given value.

### HasCol

`func (o *CreateDashboardModuleRequest) HasCol() bool`

HasCol returns a boolean if a field has been set.

### GetNumColumns

`func (o *CreateDashboardModuleRequest) GetNumColumns() int32`

GetNumColumns returns the NumColumns field if non-nil, zero value otherwise.

### GetNumColumnsOk

`func (o *CreateDashboardModuleRequest) GetNumColumnsOk() (*int32, bool)`

GetNumColumnsOk returns a tuple with the NumColumns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumColumns

`func (o *CreateDashboardModuleRequest) SetNumColumns(v int32)`

SetNumColumns sets NumColumns field to given value.

### HasNumColumns

`func (o *CreateDashboardModuleRequest) HasNumColumns() bool`

HasNumColumns returns a boolean if a field has been set.

### GetOptions

`func (o *CreateDashboardModuleRequest) GetOptions() interface{}`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *CreateDashboardModuleRequest) GetOptionsOk() (*interface{}, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *CreateDashboardModuleRequest) SetOptions(v interface{})`

SetOptions sets Options field to given value.

### HasOptions

`func (o *CreateDashboardModuleRequest) HasOptions() bool`

HasOptions returns a boolean if a field has been set.

### SetOptionsNil

`func (o *CreateDashboardModuleRequest) SetOptionsNil(b bool)`

 SetOptionsNil sets the value for Options to be an explicit nil

### UnsetOptions
`func (o *CreateDashboardModuleRequest) UnsetOptions()`

UnsetOptions ensures that no value is present for Options, not even an explicit nil
### GetQuestion

`func (o *CreateDashboardModuleRequest) GetQuestion() string`

GetQuestion returns the Question field if non-nil, zero value otherwise.

### GetQuestionOk

`func (o *CreateDashboardModuleRequest) GetQuestionOk() (*string, bool)`

GetQuestionOk returns a tuple with the Question field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuestion

`func (o *CreateDashboardModuleRequest) SetQuestion(v string)`

SetQuestion sets Question field to given value.

### HasQuestion

`func (o *CreateDashboardModuleRequest) HasQuestion() bool`

HasQuestion returns a boolean if a field has been set.

### GetInterpretation

`func (o *CreateDashboardModuleRequest) GetInterpretation() string`

GetInterpretation returns the Interpretation field if non-nil, zero value otherwise.

### GetInterpretationOk

`func (o *CreateDashboardModuleRequest) GetInterpretationOk() (*string, bool)`

GetInterpretationOk returns a tuple with the Interpretation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterpretation

`func (o *CreateDashboardModuleRequest) SetInterpretation(v string)`

SetInterpretation sets Interpretation field to given value.

### HasInterpretation

`func (o *CreateDashboardModuleRequest) HasInterpretation() bool`

HasInterpretation returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


