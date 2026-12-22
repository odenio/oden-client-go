# DashboardModule

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**DashboardId** | **string** |  | 
**Name** | **string** |  | 
**Description** | Pointer to **NullableString** |  | [optional] 
**Statement** | **string** | The module&#39;s OQL. | 
**Visualization** | **string** | Visualization type, e.g. &#x60;table&#x60;, &#x60;line_chart&#x60;, &#x60;bar&#x60;. | 
**Row** | **int32** |  | 
**Col** | **int32** | 0-based column. | 
**NumColumns** | **int32** | Columns the module spans. | 
**Options** | Pointer to **interface{}** | Visualization options (any JSON value, usually an object). | [optional] 
**Question** | Pointer to **NullableString** | Oden-admin only. | [optional] 
**Interpretation** | Pointer to **NullableString** | Oden-admin only. | [optional] 

## Methods

### NewDashboardModule

`func NewDashboardModule(id string, dashboardId string, name string, statement string, visualization string, row int32, col int32, numColumns int32, ) *DashboardModule`

NewDashboardModule instantiates a new DashboardModule object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDashboardModuleWithDefaults

`func NewDashboardModuleWithDefaults() *DashboardModule`

NewDashboardModuleWithDefaults instantiates a new DashboardModule object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *DashboardModule) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DashboardModule) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DashboardModule) SetId(v string)`

SetId sets Id field to given value.


### GetDashboardId

`func (o *DashboardModule) GetDashboardId() string`

GetDashboardId returns the DashboardId field if non-nil, zero value otherwise.

### GetDashboardIdOk

`func (o *DashboardModule) GetDashboardIdOk() (*string, bool)`

GetDashboardIdOk returns a tuple with the DashboardId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDashboardId

`func (o *DashboardModule) SetDashboardId(v string)`

SetDashboardId sets DashboardId field to given value.


### GetName

`func (o *DashboardModule) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *DashboardModule) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *DashboardModule) SetName(v string)`

SetName sets Name field to given value.


### GetDescription

`func (o *DashboardModule) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *DashboardModule) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *DashboardModule) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *DashboardModule) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### SetDescriptionNil

`func (o *DashboardModule) SetDescriptionNil(b bool)`

 SetDescriptionNil sets the value for Description to be an explicit nil

### UnsetDescription
`func (o *DashboardModule) UnsetDescription()`

UnsetDescription ensures that no value is present for Description, not even an explicit nil
### GetStatement

`func (o *DashboardModule) GetStatement() string`

GetStatement returns the Statement field if non-nil, zero value otherwise.

### GetStatementOk

`func (o *DashboardModule) GetStatementOk() (*string, bool)`

GetStatementOk returns a tuple with the Statement field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatement

`func (o *DashboardModule) SetStatement(v string)`

SetStatement sets Statement field to given value.


### GetVisualization

`func (o *DashboardModule) GetVisualization() string`

GetVisualization returns the Visualization field if non-nil, zero value otherwise.

### GetVisualizationOk

`func (o *DashboardModule) GetVisualizationOk() (*string, bool)`

GetVisualizationOk returns a tuple with the Visualization field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisualization

`func (o *DashboardModule) SetVisualization(v string)`

SetVisualization sets Visualization field to given value.


### GetRow

`func (o *DashboardModule) GetRow() int32`

GetRow returns the Row field if non-nil, zero value otherwise.

### GetRowOk

`func (o *DashboardModule) GetRowOk() (*int32, bool)`

GetRowOk returns a tuple with the Row field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRow

`func (o *DashboardModule) SetRow(v int32)`

SetRow sets Row field to given value.


### GetCol

`func (o *DashboardModule) GetCol() int32`

GetCol returns the Col field if non-nil, zero value otherwise.

### GetColOk

`func (o *DashboardModule) GetColOk() (*int32, bool)`

GetColOk returns a tuple with the Col field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCol

`func (o *DashboardModule) SetCol(v int32)`

SetCol sets Col field to given value.


### GetNumColumns

`func (o *DashboardModule) GetNumColumns() int32`

GetNumColumns returns the NumColumns field if non-nil, zero value otherwise.

### GetNumColumnsOk

`func (o *DashboardModule) GetNumColumnsOk() (*int32, bool)`

GetNumColumnsOk returns a tuple with the NumColumns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumColumns

`func (o *DashboardModule) SetNumColumns(v int32)`

SetNumColumns sets NumColumns field to given value.


### GetOptions

`func (o *DashboardModule) GetOptions() interface{}`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *DashboardModule) GetOptionsOk() (*interface{}, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *DashboardModule) SetOptions(v interface{})`

SetOptions sets Options field to given value.

### HasOptions

`func (o *DashboardModule) HasOptions() bool`

HasOptions returns a boolean if a field has been set.

### SetOptionsNil

`func (o *DashboardModule) SetOptionsNil(b bool)`

 SetOptionsNil sets the value for Options to be an explicit nil

### UnsetOptions
`func (o *DashboardModule) UnsetOptions()`

UnsetOptions ensures that no value is present for Options, not even an explicit nil
### GetQuestion

`func (o *DashboardModule) GetQuestion() string`

GetQuestion returns the Question field if non-nil, zero value otherwise.

### GetQuestionOk

`func (o *DashboardModule) GetQuestionOk() (*string, bool)`

GetQuestionOk returns a tuple with the Question field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuestion

`func (o *DashboardModule) SetQuestion(v string)`

SetQuestion sets Question field to given value.

### HasQuestion

`func (o *DashboardModule) HasQuestion() bool`

HasQuestion returns a boolean if a field has been set.

### SetQuestionNil

`func (o *DashboardModule) SetQuestionNil(b bool)`

 SetQuestionNil sets the value for Question to be an explicit nil

### UnsetQuestion
`func (o *DashboardModule) UnsetQuestion()`

UnsetQuestion ensures that no value is present for Question, not even an explicit nil
### GetInterpretation

`func (o *DashboardModule) GetInterpretation() string`

GetInterpretation returns the Interpretation field if non-nil, zero value otherwise.

### GetInterpretationOk

`func (o *DashboardModule) GetInterpretationOk() (*string, bool)`

GetInterpretationOk returns a tuple with the Interpretation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterpretation

`func (o *DashboardModule) SetInterpretation(v string)`

SetInterpretation sets Interpretation field to given value.

### HasInterpretation

`func (o *DashboardModule) HasInterpretation() bool`

HasInterpretation returns a boolean if a field has been set.

### SetInterpretationNil

`func (o *DashboardModule) SetInterpretationNil(b bool)`

 SetInterpretationNil sets the value for Interpretation to be an explicit nil

### UnsetInterpretation
`func (o *DashboardModule) UnsetInterpretation()`

UnsetInterpretation ensures that no value is present for Interpretation, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


