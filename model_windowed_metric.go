/*
Oden API

The Oden Private Partner API exposes RESTful API endpoints for clients to get, create and update data on the Oden Platform.  The API is based on the OpenAPI 3.0 specification. ### Current Version The URL, and host, for the current version is [https://api.oden.app/v2](https://api.oden.app/v2).  ### Oden's Data Model - **Organization**: This represents the Organization registered as an Oden customer. An organization has an associated collection of users, factories, lines, etc. This is the entity a specific authentication token is associated with. - **Asset** or **Machinegroup**: Assets, or machinegroups, are collections of machines, which may either be a **Factory** or a **Line**:   - **Factory**: Factories are collections of lines, representing a particular manufacturing location.     - **Line**: Lines are collections of machines, often representing a particular production line. Lines may also have **Products** mapped to them, indicating what is currently being manufactured by the specific line.       - **Machine**: Machines are the physical machines that make up a line - **Product**: Products capture what entities a manufacturer produces - **Interval**: An interval is a period of time that takes place on a manufacturing line and expresses some business concern. It's Oden's way of making metrics aggregatable, traceable, and relatable to a manufacturer.   - **Run**: A run is a production interval that labels a period of production as being work on some single product   - **Batch**: A batch is a production interval that represents a portion of a particular run   - **State**: A state is an interval that tracks the availability or utilization of a line     - **State Category**: A state category describes what state a line is in - such as ex. uptime, downtime, scrapping, etc.     - **State Reason**: A state reason describes why a line is in a particular state - such as \"maintenance\" being a reason for the category \"downtime\".   - **Custom**: A custom interval can track any other type of interval-based data a manufacturer might want to analyze. These are created on a per-factory basis. - **Target**: Targets specify values and upper/lower thresholds for metrics when specific products are running on specific lines - **Scrap/Yield**: Scrap/yield output specifies amount of produced product on a line during either a run or batch interval. Oden will categorize all output as either scrap or yield - as specified by the Scrap Yield Schema for a given factory. If you have other categories, like rework/blocked/off-grade, you must choose between categorizing those amounts as either good or bad production by specifying as scrap or yield. Clients may also add scrap codes (i.e., reasons) to a given Scrap Yield Data entry.   - **Scrap Code**: A scrap code is a code that explains the reason for a scrap/yield raw data input - such as \"Rework\" - **Quality Test**: Quality Tests are results of quality assurance tests done on site, and uploaded to Oden. They may be attached to a single Batch or Run. - **Metric**: Known in factories as \"tags\", metrics are the raw data that is collected by Oden from the machines and devices on the factory floor. - **Metric Group**: Metric groups are metrics that represent the same thing across different lines. They provide common display names for tags and allow labeling groups of tags as measuring key types of data like performance or production. - **Maintenance Work Order**: A maintenance work order can be used to track work orders maintained in MaintainX and associate them with an Oden line.   ### Best Practices Under the current implementation, the Oden API does not rate limit requests from clients.  However, rate limiting will be introduced in the near future and it is recommended that users design their API clients to not exceed a request rate of **one per second**.  ### Schema All v2 API access is over HTTPS and accessed from https://api.oden.app/v2 All data is sent and received as JSON.  API requests with duplicate keys will process only the data for the first key detected and ignore the rest, so it's not recommended. Batching multiple messages in this way is currently not possible.   - Example of duplicate key in JSON: {\"raw_data\":{\"scrap\":\"10\",\"scrap\":\"100\"}}  All timestamps are returned in [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601#Times) format:    `YYYY-MM-DDTHH:MM:SSZ`  All durations are returned in [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601#Times) format with the largest unit of time being the hour:     `PT[n]H[n]M[n]S`  All timestamps sent to the API in POST requests should be in ISO 8601 format. ### HTTP Verbs The ONLY HTTP call type (sometimes called *verb* or *method*) used within Oden's API is **POST**. There are three actions supported via a **POST**; call, search, set, and delete, together supporting CRUD operations;   - **search** requests are used to search for and *read* objects in the Oden Platform       - All Oden Objects may be uniquely identified by some combination of, or a single, parameter.         - Ex a `line` my be identified by either:           - `id`           - `name` AND `factory`   - **set** requests are used to *create* or *update* objects   - **delete** requests are used to *delete* objects. If a delete endpoint is not yet implemented for a given object, users may choose to update the values of a specific entity to null or 0 values.  ### URI Components All endpoints may be accessed with the URI pattern: `https://api.oden.app/v2/{object}/{action}`  Where:   - `object` is the name of the object being requested:        - `factory`, `quality_test`, `interval`, `line`, etc...   - `action` is the name of the action being requested     - `search` , `set` , `delete`  e.g. `https://api.oden.app/v2/factory/search`  # Authentication Clients can authenticate through the v2 API using a Token provided by Oden. Tokens are opaque strings similar to [Bearer](https://swagger.io/docs/specification/authentication/bearer-authentication/) tokens that the client must pass in the [HTTP Authorization request header](https://developer.mozilla.org/en-US/docs/Web/HTTP/Headers/Authorization) in every request. The syntax is as follows:  `Authorization: <type> <credentials>`  Where \\<type\\> is \"Token\" and \\<credentials\\> is the Token string. For example:  `Authorization: Token tokenStringProvidedByOden`  Authenticating with an invalid Token will return `401 Unauthorized Error`.  Authenticating with a Token that is not authorized to read requested data will return `403 Forbidden Error`.  Some endpoints may require requests to be broken out by machinegroup (i.e., line or factory) and the number of requests would scale accordingly. This multiplicity should be taken into consideration when deciding on the frequency the API client makes requests to the Oden endpoints.  To authenticate in this [UI](https://api.oden.app/v2/ui/), click the Lock icon, and copy/paste the token into the Authorize box. 

API version: 2.0.0
Contact: support@oden.io
*/

// Code generated by OpenAPI Generator (https://openapi-generator.tech); DO NOT EDIT.

package oden

import (
	"encoding/json"
)

// checks if the WindowedMetric type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &WindowedMetric{}

// WindowedMetric A windowed metric (deprecated: read and delete only). Exactly one of `template_name` and `formula` is set. 
type WindowedMetric struct {
	Id *string `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
	DisplayName *string `json:"display_name,omitempty"`
	Description *string `json:"description,omitempty"`
	Visible *bool `json:"visible,omitempty"`
	UseDeltasum *bool `json:"use_deltasum,omitempty"`
	UnitId *int32 `json:"unit_id,omitempty"`
	DisplayDecimals *int32 `json:"display_decimals,omitempty"`
	WindowSize *int32 `json:"window_size,omitempty"`
	WindowSlide *int32 `json:"window_slide,omitempty"`
	TemplateName *string `json:"template_name,omitempty"`
	// A JavaScript expression over the source metrics' `var_name`s.
	Formula *string `json:"formula,omitempty"`
	Revision *int32 `json:"revision,omitempty"`
	Machine *SetCalculatedMetricRequestMachine `json:"machine,omitempty"`
	Line *Line `json:"line,omitempty"`
	SourceMetrics []WindowedMetricSourceMetricsInner `json:"source_metrics,omitempty"`
}

// NewWindowedMetric instantiates a new WindowedMetric object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewWindowedMetric() *WindowedMetric {
	this := WindowedMetric{}
	return &this
}

// NewWindowedMetricWithDefaults instantiates a new WindowedMetric object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewWindowedMetricWithDefaults() *WindowedMetric {
	this := WindowedMetric{}
	return &this
}

// GetId returns the Id field value if set, zero value otherwise.
func (o *WindowedMetric) GetId() string {
	if o == nil || IsNil(o.Id) {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *WindowedMetric) GetIdOk() (*string, bool) {
	if o == nil || IsNil(o.Id) {
		return nil, false
	}
	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *WindowedMetric) HasId() bool {
	if o != nil && !IsNil(o.Id) {
		return true
	}

	return false
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *WindowedMetric) SetId(v string) {
	o.Id = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *WindowedMetric) GetName() string {
	if o == nil || IsNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *WindowedMetric) GetNameOk() (*string, bool) {
	if o == nil || IsNil(o.Name) {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *WindowedMetric) HasName() bool {
	if o != nil && !IsNil(o.Name) {
		return true
	}

	return false
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *WindowedMetric) SetName(v string) {
	o.Name = &v
}

// GetDisplayName returns the DisplayName field value if set, zero value otherwise.
func (o *WindowedMetric) GetDisplayName() string {
	if o == nil || IsNil(o.DisplayName) {
		var ret string
		return ret
	}
	return *o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *WindowedMetric) GetDisplayNameOk() (*string, bool) {
	if o == nil || IsNil(o.DisplayName) {
		return nil, false
	}
	return o.DisplayName, true
}

// HasDisplayName returns a boolean if a field has been set.
func (o *WindowedMetric) HasDisplayName() bool {
	if o != nil && !IsNil(o.DisplayName) {
		return true
	}

	return false
}

// SetDisplayName gets a reference to the given string and assigns it to the DisplayName field.
func (o *WindowedMetric) SetDisplayName(v string) {
	o.DisplayName = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *WindowedMetric) GetDescription() string {
	if o == nil || IsNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *WindowedMetric) GetDescriptionOk() (*string, bool) {
	if o == nil || IsNil(o.Description) {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *WindowedMetric) HasDescription() bool {
	if o != nil && !IsNil(o.Description) {
		return true
	}

	return false
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *WindowedMetric) SetDescription(v string) {
	o.Description = &v
}

// GetVisible returns the Visible field value if set, zero value otherwise.
func (o *WindowedMetric) GetVisible() bool {
	if o == nil || IsNil(o.Visible) {
		var ret bool
		return ret
	}
	return *o.Visible
}

// GetVisibleOk returns a tuple with the Visible field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *WindowedMetric) GetVisibleOk() (*bool, bool) {
	if o == nil || IsNil(o.Visible) {
		return nil, false
	}
	return o.Visible, true
}

// HasVisible returns a boolean if a field has been set.
func (o *WindowedMetric) HasVisible() bool {
	if o != nil && !IsNil(o.Visible) {
		return true
	}

	return false
}

// SetVisible gets a reference to the given bool and assigns it to the Visible field.
func (o *WindowedMetric) SetVisible(v bool) {
	o.Visible = &v
}

// GetUseDeltasum returns the UseDeltasum field value if set, zero value otherwise.
func (o *WindowedMetric) GetUseDeltasum() bool {
	if o == nil || IsNil(o.UseDeltasum) {
		var ret bool
		return ret
	}
	return *o.UseDeltasum
}

// GetUseDeltasumOk returns a tuple with the UseDeltasum field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *WindowedMetric) GetUseDeltasumOk() (*bool, bool) {
	if o == nil || IsNil(o.UseDeltasum) {
		return nil, false
	}
	return o.UseDeltasum, true
}

// HasUseDeltasum returns a boolean if a field has been set.
func (o *WindowedMetric) HasUseDeltasum() bool {
	if o != nil && !IsNil(o.UseDeltasum) {
		return true
	}

	return false
}

// SetUseDeltasum gets a reference to the given bool and assigns it to the UseDeltasum field.
func (o *WindowedMetric) SetUseDeltasum(v bool) {
	o.UseDeltasum = &v
}

// GetUnitId returns the UnitId field value if set, zero value otherwise.
func (o *WindowedMetric) GetUnitId() int32 {
	if o == nil || IsNil(o.UnitId) {
		var ret int32
		return ret
	}
	return *o.UnitId
}

// GetUnitIdOk returns a tuple with the UnitId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *WindowedMetric) GetUnitIdOk() (*int32, bool) {
	if o == nil || IsNil(o.UnitId) {
		return nil, false
	}
	return o.UnitId, true
}

// HasUnitId returns a boolean if a field has been set.
func (o *WindowedMetric) HasUnitId() bool {
	if o != nil && !IsNil(o.UnitId) {
		return true
	}

	return false
}

// SetUnitId gets a reference to the given int32 and assigns it to the UnitId field.
func (o *WindowedMetric) SetUnitId(v int32) {
	o.UnitId = &v
}

// GetDisplayDecimals returns the DisplayDecimals field value if set, zero value otherwise.
func (o *WindowedMetric) GetDisplayDecimals() int32 {
	if o == nil || IsNil(o.DisplayDecimals) {
		var ret int32
		return ret
	}
	return *o.DisplayDecimals
}

// GetDisplayDecimalsOk returns a tuple with the DisplayDecimals field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *WindowedMetric) GetDisplayDecimalsOk() (*int32, bool) {
	if o == nil || IsNil(o.DisplayDecimals) {
		return nil, false
	}
	return o.DisplayDecimals, true
}

// HasDisplayDecimals returns a boolean if a field has been set.
func (o *WindowedMetric) HasDisplayDecimals() bool {
	if o != nil && !IsNil(o.DisplayDecimals) {
		return true
	}

	return false
}

// SetDisplayDecimals gets a reference to the given int32 and assigns it to the DisplayDecimals field.
func (o *WindowedMetric) SetDisplayDecimals(v int32) {
	o.DisplayDecimals = &v
}

// GetWindowSize returns the WindowSize field value if set, zero value otherwise.
func (o *WindowedMetric) GetWindowSize() int32 {
	if o == nil || IsNil(o.WindowSize) {
		var ret int32
		return ret
	}
	return *o.WindowSize
}

// GetWindowSizeOk returns a tuple with the WindowSize field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *WindowedMetric) GetWindowSizeOk() (*int32, bool) {
	if o == nil || IsNil(o.WindowSize) {
		return nil, false
	}
	return o.WindowSize, true
}

// HasWindowSize returns a boolean if a field has been set.
func (o *WindowedMetric) HasWindowSize() bool {
	if o != nil && !IsNil(o.WindowSize) {
		return true
	}

	return false
}

// SetWindowSize gets a reference to the given int32 and assigns it to the WindowSize field.
func (o *WindowedMetric) SetWindowSize(v int32) {
	o.WindowSize = &v
}

// GetWindowSlide returns the WindowSlide field value if set, zero value otherwise.
func (o *WindowedMetric) GetWindowSlide() int32 {
	if o == nil || IsNil(o.WindowSlide) {
		var ret int32
		return ret
	}
	return *o.WindowSlide
}

// GetWindowSlideOk returns a tuple with the WindowSlide field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *WindowedMetric) GetWindowSlideOk() (*int32, bool) {
	if o == nil || IsNil(o.WindowSlide) {
		return nil, false
	}
	return o.WindowSlide, true
}

// HasWindowSlide returns a boolean if a field has been set.
func (o *WindowedMetric) HasWindowSlide() bool {
	if o != nil && !IsNil(o.WindowSlide) {
		return true
	}

	return false
}

// SetWindowSlide gets a reference to the given int32 and assigns it to the WindowSlide field.
func (o *WindowedMetric) SetWindowSlide(v int32) {
	o.WindowSlide = &v
}

// GetTemplateName returns the TemplateName field value if set, zero value otherwise.
func (o *WindowedMetric) GetTemplateName() string {
	if o == nil || IsNil(o.TemplateName) {
		var ret string
		return ret
	}
	return *o.TemplateName
}

// GetTemplateNameOk returns a tuple with the TemplateName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *WindowedMetric) GetTemplateNameOk() (*string, bool) {
	if o == nil || IsNil(o.TemplateName) {
		return nil, false
	}
	return o.TemplateName, true
}

// HasTemplateName returns a boolean if a field has been set.
func (o *WindowedMetric) HasTemplateName() bool {
	if o != nil && !IsNil(o.TemplateName) {
		return true
	}

	return false
}

// SetTemplateName gets a reference to the given string and assigns it to the TemplateName field.
func (o *WindowedMetric) SetTemplateName(v string) {
	o.TemplateName = &v
}

// GetFormula returns the Formula field value if set, zero value otherwise.
func (o *WindowedMetric) GetFormula() string {
	if o == nil || IsNil(o.Formula) {
		var ret string
		return ret
	}
	return *o.Formula
}

// GetFormulaOk returns a tuple with the Formula field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *WindowedMetric) GetFormulaOk() (*string, bool) {
	if o == nil || IsNil(o.Formula) {
		return nil, false
	}
	return o.Formula, true
}

// HasFormula returns a boolean if a field has been set.
func (o *WindowedMetric) HasFormula() bool {
	if o != nil && !IsNil(o.Formula) {
		return true
	}

	return false
}

// SetFormula gets a reference to the given string and assigns it to the Formula field.
func (o *WindowedMetric) SetFormula(v string) {
	o.Formula = &v
}

// GetRevision returns the Revision field value if set, zero value otherwise.
func (o *WindowedMetric) GetRevision() int32 {
	if o == nil || IsNil(o.Revision) {
		var ret int32
		return ret
	}
	return *o.Revision
}

// GetRevisionOk returns a tuple with the Revision field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *WindowedMetric) GetRevisionOk() (*int32, bool) {
	if o == nil || IsNil(o.Revision) {
		return nil, false
	}
	return o.Revision, true
}

// HasRevision returns a boolean if a field has been set.
func (o *WindowedMetric) HasRevision() bool {
	if o != nil && !IsNil(o.Revision) {
		return true
	}

	return false
}

// SetRevision gets a reference to the given int32 and assigns it to the Revision field.
func (o *WindowedMetric) SetRevision(v int32) {
	o.Revision = &v
}

// GetMachine returns the Machine field value if set, zero value otherwise.
func (o *WindowedMetric) GetMachine() SetCalculatedMetricRequestMachine {
	if o == nil || IsNil(o.Machine) {
		var ret SetCalculatedMetricRequestMachine
		return ret
	}
	return *o.Machine
}

// GetMachineOk returns a tuple with the Machine field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *WindowedMetric) GetMachineOk() (*SetCalculatedMetricRequestMachine, bool) {
	if o == nil || IsNil(o.Machine) {
		return nil, false
	}
	return o.Machine, true
}

// HasMachine returns a boolean if a field has been set.
func (o *WindowedMetric) HasMachine() bool {
	if o != nil && !IsNil(o.Machine) {
		return true
	}

	return false
}

// SetMachine gets a reference to the given SetCalculatedMetricRequestMachine and assigns it to the Machine field.
func (o *WindowedMetric) SetMachine(v SetCalculatedMetricRequestMachine) {
	o.Machine = &v
}

// GetLine returns the Line field value if set, zero value otherwise.
func (o *WindowedMetric) GetLine() Line {
	if o == nil || IsNil(o.Line) {
		var ret Line
		return ret
	}
	return *o.Line
}

// GetLineOk returns a tuple with the Line field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *WindowedMetric) GetLineOk() (*Line, bool) {
	if o == nil || IsNil(o.Line) {
		return nil, false
	}
	return o.Line, true
}

// HasLine returns a boolean if a field has been set.
func (o *WindowedMetric) HasLine() bool {
	if o != nil && !IsNil(o.Line) {
		return true
	}

	return false
}

// SetLine gets a reference to the given Line and assigns it to the Line field.
func (o *WindowedMetric) SetLine(v Line) {
	o.Line = &v
}

// GetSourceMetrics returns the SourceMetrics field value if set, zero value otherwise.
func (o *WindowedMetric) GetSourceMetrics() []WindowedMetricSourceMetricsInner {
	if o == nil || IsNil(o.SourceMetrics) {
		var ret []WindowedMetricSourceMetricsInner
		return ret
	}
	return o.SourceMetrics
}

// GetSourceMetricsOk returns a tuple with the SourceMetrics field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *WindowedMetric) GetSourceMetricsOk() ([]WindowedMetricSourceMetricsInner, bool) {
	if o == nil || IsNil(o.SourceMetrics) {
		return nil, false
	}
	return o.SourceMetrics, true
}

// HasSourceMetrics returns a boolean if a field has been set.
func (o *WindowedMetric) HasSourceMetrics() bool {
	if o != nil && !IsNil(o.SourceMetrics) {
		return true
	}

	return false
}

// SetSourceMetrics gets a reference to the given []WindowedMetricSourceMetricsInner and assigns it to the SourceMetrics field.
func (o *WindowedMetric) SetSourceMetrics(v []WindowedMetricSourceMetricsInner) {
	o.SourceMetrics = v
}

func (o WindowedMetric) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o WindowedMetric) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Id) {
		toSerialize["id"] = o.Id
	}
	if !IsNil(o.Name) {
		toSerialize["name"] = o.Name
	}
	if !IsNil(o.DisplayName) {
		toSerialize["display_name"] = o.DisplayName
	}
	if !IsNil(o.Description) {
		toSerialize["description"] = o.Description
	}
	if !IsNil(o.Visible) {
		toSerialize["visible"] = o.Visible
	}
	if !IsNil(o.UseDeltasum) {
		toSerialize["use_deltasum"] = o.UseDeltasum
	}
	if !IsNil(o.UnitId) {
		toSerialize["unit_id"] = o.UnitId
	}
	if !IsNil(o.DisplayDecimals) {
		toSerialize["display_decimals"] = o.DisplayDecimals
	}
	if !IsNil(o.WindowSize) {
		toSerialize["window_size"] = o.WindowSize
	}
	if !IsNil(o.WindowSlide) {
		toSerialize["window_slide"] = o.WindowSlide
	}
	if !IsNil(o.TemplateName) {
		toSerialize["template_name"] = o.TemplateName
	}
	if !IsNil(o.Formula) {
		toSerialize["formula"] = o.Formula
	}
	if !IsNil(o.Revision) {
		toSerialize["revision"] = o.Revision
	}
	if !IsNil(o.Machine) {
		toSerialize["machine"] = o.Machine
	}
	if !IsNil(o.Line) {
		toSerialize["line"] = o.Line
	}
	if !IsNil(o.SourceMetrics) {
		toSerialize["source_metrics"] = o.SourceMetrics
	}
	return toSerialize, nil
}

type NullableWindowedMetric struct {
	value *WindowedMetric
	isSet bool
}

func (v NullableWindowedMetric) Get() *WindowedMetric {
	return v.value
}

func (v *NullableWindowedMetric) Set(val *WindowedMetric) {
	v.value = val
	v.isSet = true
}

func (v NullableWindowedMetric) IsSet() bool {
	return v.isSet
}

func (v *NullableWindowedMetric) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableWindowedMetric(val *WindowedMetric) *NullableWindowedMetric {
	return &NullableWindowedMetric{value: val, isSet: true}
}

func (v NullableWindowedMetric) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableWindowedMetric) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


