# WindowedMetricTemplateFunction

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** |  | [optional] 
**Variables** | Pointer to **[]string** | The variables the function takes, in order. | [optional] 
**Descriptions** | Pointer to **[]string** | A description of each variable, in the same order as &#x60;variables&#x60;. | [optional] 

## Methods

### NewWindowedMetricTemplateFunction

`func NewWindowedMetricTemplateFunction() *WindowedMetricTemplateFunction`

NewWindowedMetricTemplateFunction instantiates a new WindowedMetricTemplateFunction object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWindowedMetricTemplateFunctionWithDefaults

`func NewWindowedMetricTemplateFunctionWithDefaults() *WindowedMetricTemplateFunction`

NewWindowedMetricTemplateFunctionWithDefaults instantiates a new WindowedMetricTemplateFunction object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *WindowedMetricTemplateFunction) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *WindowedMetricTemplateFunction) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *WindowedMetricTemplateFunction) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *WindowedMetricTemplateFunction) HasName() bool`

HasName returns a boolean if a field has been set.

### GetVariables

`func (o *WindowedMetricTemplateFunction) GetVariables() []string`

GetVariables returns the Variables field if non-nil, zero value otherwise.

### GetVariablesOk

`func (o *WindowedMetricTemplateFunction) GetVariablesOk() (*[]string, bool)`

GetVariablesOk returns a tuple with the Variables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVariables

`func (o *WindowedMetricTemplateFunction) SetVariables(v []string)`

SetVariables sets Variables field to given value.

### HasVariables

`func (o *WindowedMetricTemplateFunction) HasVariables() bool`

HasVariables returns a boolean if a field has been set.

### GetDescriptions

`func (o *WindowedMetricTemplateFunction) GetDescriptions() []string`

GetDescriptions returns the Descriptions field if non-nil, zero value otherwise.

### GetDescriptionsOk

`func (o *WindowedMetricTemplateFunction) GetDescriptionsOk() (*[]string, bool)`

GetDescriptionsOk returns a tuple with the Descriptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescriptions

`func (o *WindowedMetricTemplateFunction) SetDescriptions(v []string)`

SetDescriptions sets Descriptions field to given value.

### HasDescriptions

`func (o *WindowedMetricTemplateFunction) HasDescriptions() bool`

HasDescriptions returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


