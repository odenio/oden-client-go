# WindowedMetric

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**DisplayName** | Pointer to **string** |  | [optional] 
**Description** | Pointer to **string** |  | [optional] 
**Visible** | Pointer to **bool** |  | [optional] 
**UseDeltasum** | Pointer to **bool** |  | [optional] 
**UnitId** | Pointer to **int32** |  | [optional] 
**DisplayDecimals** | Pointer to **int32** |  | [optional] 
**WindowSize** | Pointer to **int32** |  | [optional] 
**WindowSlide** | Pointer to **int32** |  | [optional] 
**TemplateName** | Pointer to **string** |  | [optional] 
**Formula** | Pointer to **string** | A JavaScript expression over the source metrics&#39; &#x60;var_name&#x60;s. | [optional] 
**Revision** | Pointer to **int32** |  | [optional] [readonly] 
**Machine** | Pointer to [**SetCalculatedMetricRequestMachine**](SetCalculatedMetricRequestMachine.md) |  | [optional] 
**Line** | Pointer to [**Line**](Line.md) |  | [optional] 
**SourceMetrics** | Pointer to [**[]WindowedMetricSourceMetricsInner**](WindowedMetricSourceMetricsInner.md) |  | [optional] 

## Methods

### NewWindowedMetric

`func NewWindowedMetric() *WindowedMetric`

NewWindowedMetric instantiates a new WindowedMetric object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWindowedMetricWithDefaults

`func NewWindowedMetricWithDefaults() *WindowedMetric`

NewWindowedMetricWithDefaults instantiates a new WindowedMetric object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *WindowedMetric) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *WindowedMetric) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *WindowedMetric) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *WindowedMetric) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *WindowedMetric) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *WindowedMetric) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *WindowedMetric) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *WindowedMetric) HasName() bool`

HasName returns a boolean if a field has been set.

### GetDisplayName

`func (o *WindowedMetric) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *WindowedMetric) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *WindowedMetric) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *WindowedMetric) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetDescription

`func (o *WindowedMetric) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *WindowedMetric) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *WindowedMetric) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *WindowedMetric) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetVisible

`func (o *WindowedMetric) GetVisible() bool`

GetVisible returns the Visible field if non-nil, zero value otherwise.

### GetVisibleOk

`func (o *WindowedMetric) GetVisibleOk() (*bool, bool)`

GetVisibleOk returns a tuple with the Visible field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisible

`func (o *WindowedMetric) SetVisible(v bool)`

SetVisible sets Visible field to given value.

### HasVisible

`func (o *WindowedMetric) HasVisible() bool`

HasVisible returns a boolean if a field has been set.

### GetUseDeltasum

`func (o *WindowedMetric) GetUseDeltasum() bool`

GetUseDeltasum returns the UseDeltasum field if non-nil, zero value otherwise.

### GetUseDeltasumOk

`func (o *WindowedMetric) GetUseDeltasumOk() (*bool, bool)`

GetUseDeltasumOk returns a tuple with the UseDeltasum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUseDeltasum

`func (o *WindowedMetric) SetUseDeltasum(v bool)`

SetUseDeltasum sets UseDeltasum field to given value.

### HasUseDeltasum

`func (o *WindowedMetric) HasUseDeltasum() bool`

HasUseDeltasum returns a boolean if a field has been set.

### GetUnitId

`func (o *WindowedMetric) GetUnitId() int32`

GetUnitId returns the UnitId field if non-nil, zero value otherwise.

### GetUnitIdOk

`func (o *WindowedMetric) GetUnitIdOk() (*int32, bool)`

GetUnitIdOk returns a tuple with the UnitId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnitId

`func (o *WindowedMetric) SetUnitId(v int32)`

SetUnitId sets UnitId field to given value.

### HasUnitId

`func (o *WindowedMetric) HasUnitId() bool`

HasUnitId returns a boolean if a field has been set.

### GetDisplayDecimals

`func (o *WindowedMetric) GetDisplayDecimals() int32`

GetDisplayDecimals returns the DisplayDecimals field if non-nil, zero value otherwise.

### GetDisplayDecimalsOk

`func (o *WindowedMetric) GetDisplayDecimalsOk() (*int32, bool)`

GetDisplayDecimalsOk returns a tuple with the DisplayDecimals field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayDecimals

`func (o *WindowedMetric) SetDisplayDecimals(v int32)`

SetDisplayDecimals sets DisplayDecimals field to given value.

### HasDisplayDecimals

`func (o *WindowedMetric) HasDisplayDecimals() bool`

HasDisplayDecimals returns a boolean if a field has been set.

### GetWindowSize

`func (o *WindowedMetric) GetWindowSize() int32`

GetWindowSize returns the WindowSize field if non-nil, zero value otherwise.

### GetWindowSizeOk

`func (o *WindowedMetric) GetWindowSizeOk() (*int32, bool)`

GetWindowSizeOk returns a tuple with the WindowSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWindowSize

`func (o *WindowedMetric) SetWindowSize(v int32)`

SetWindowSize sets WindowSize field to given value.

### HasWindowSize

`func (o *WindowedMetric) HasWindowSize() bool`

HasWindowSize returns a boolean if a field has been set.

### GetWindowSlide

`func (o *WindowedMetric) GetWindowSlide() int32`

GetWindowSlide returns the WindowSlide field if non-nil, zero value otherwise.

### GetWindowSlideOk

`func (o *WindowedMetric) GetWindowSlideOk() (*int32, bool)`

GetWindowSlideOk returns a tuple with the WindowSlide field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWindowSlide

`func (o *WindowedMetric) SetWindowSlide(v int32)`

SetWindowSlide sets WindowSlide field to given value.

### HasWindowSlide

`func (o *WindowedMetric) HasWindowSlide() bool`

HasWindowSlide returns a boolean if a field has been set.

### GetTemplateName

`func (o *WindowedMetric) GetTemplateName() string`

GetTemplateName returns the TemplateName field if non-nil, zero value otherwise.

### GetTemplateNameOk

`func (o *WindowedMetric) GetTemplateNameOk() (*string, bool)`

GetTemplateNameOk returns a tuple with the TemplateName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplateName

`func (o *WindowedMetric) SetTemplateName(v string)`

SetTemplateName sets TemplateName field to given value.

### HasTemplateName

`func (o *WindowedMetric) HasTemplateName() bool`

HasTemplateName returns a boolean if a field has been set.

### GetFormula

`func (o *WindowedMetric) GetFormula() string`

GetFormula returns the Formula field if non-nil, zero value otherwise.

### GetFormulaOk

`func (o *WindowedMetric) GetFormulaOk() (*string, bool)`

GetFormulaOk returns a tuple with the Formula field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormula

`func (o *WindowedMetric) SetFormula(v string)`

SetFormula sets Formula field to given value.

### HasFormula

`func (o *WindowedMetric) HasFormula() bool`

HasFormula returns a boolean if a field has been set.

### GetRevision

`func (o *WindowedMetric) GetRevision() int32`

GetRevision returns the Revision field if non-nil, zero value otherwise.

### GetRevisionOk

`func (o *WindowedMetric) GetRevisionOk() (*int32, bool)`

GetRevisionOk returns a tuple with the Revision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRevision

`func (o *WindowedMetric) SetRevision(v int32)`

SetRevision sets Revision field to given value.

### HasRevision

`func (o *WindowedMetric) HasRevision() bool`

HasRevision returns a boolean if a field has been set.

### GetMachine

`func (o *WindowedMetric) GetMachine() SetCalculatedMetricRequestMachine`

GetMachine returns the Machine field if non-nil, zero value otherwise.

### GetMachineOk

`func (o *WindowedMetric) GetMachineOk() (*SetCalculatedMetricRequestMachine, bool)`

GetMachineOk returns a tuple with the Machine field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMachine

`func (o *WindowedMetric) SetMachine(v SetCalculatedMetricRequestMachine)`

SetMachine sets Machine field to given value.

### HasMachine

`func (o *WindowedMetric) HasMachine() bool`

HasMachine returns a boolean if a field has been set.

### GetLine

`func (o *WindowedMetric) GetLine() Line`

GetLine returns the Line field if non-nil, zero value otherwise.

### GetLineOk

`func (o *WindowedMetric) GetLineOk() (*Line, bool)`

GetLineOk returns a tuple with the Line field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLine

`func (o *WindowedMetric) SetLine(v Line)`

SetLine sets Line field to given value.

### HasLine

`func (o *WindowedMetric) HasLine() bool`

HasLine returns a boolean if a field has been set.

### GetSourceMetrics

`func (o *WindowedMetric) GetSourceMetrics() []WindowedMetricSourceMetricsInner`

GetSourceMetrics returns the SourceMetrics field if non-nil, zero value otherwise.

### GetSourceMetricsOk

`func (o *WindowedMetric) GetSourceMetricsOk() (*[]WindowedMetricSourceMetricsInner, bool)`

GetSourceMetricsOk returns a tuple with the SourceMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceMetrics

`func (o *WindowedMetric) SetSourceMetrics(v []WindowedMetricSourceMetricsInner)`

SetSourceMetrics sets SourceMetrics field to given value.

### HasSourceMetrics

`func (o *WindowedMetric) HasSourceMetrics() bool`

HasSourceMetrics returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


