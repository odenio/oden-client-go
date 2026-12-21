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

// checks if the CalculatedMetric type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &CalculatedMetric{}

// CalculatedMetric A calculated metric: `formula` evaluated over `components`, each bound to a metric on a machine of the same line. 
type CalculatedMetric struct {
	Id *string `json:"id,omitempty"`
	NumericId *int32 `json:"numeric_id,omitempty"`
	Name *string `json:"name,omitempty"`
	DisplayName NullableString `json:"display_name,omitempty"`
	Description *string `json:"description,omitempty"`
	Visible *bool `json:"visible,omitempty"`
	UseDeltasum *bool `json:"use_deltasum,omitempty"`
	UnitId NullableInt32 `json:"unit_id,omitempty"`
	DisplayDecimals NullableInt32 `json:"display_decimals,omitempty"`
	Formula *string `json:"formula,omitempty"`
	Machine *SetCalculatedMetricRequestMachine `json:"machine,omitempty"`
	Line *Line `json:"line,omitempty"`
	Components []SetCalculatedMetricRequestComponentsInner `json:"components,omitempty"`
}

// NewCalculatedMetric instantiates a new CalculatedMetric object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewCalculatedMetric() *CalculatedMetric {
	this := CalculatedMetric{}
	return &this
}

// NewCalculatedMetricWithDefaults instantiates a new CalculatedMetric object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewCalculatedMetricWithDefaults() *CalculatedMetric {
	this := CalculatedMetric{}
	return &this
}

// GetId returns the Id field value if set, zero value otherwise.
func (o *CalculatedMetric) GetId() string {
	if o == nil || IsNil(o.Id) {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CalculatedMetric) GetIdOk() (*string, bool) {
	if o == nil || IsNil(o.Id) {
		return nil, false
	}
	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *CalculatedMetric) HasId() bool {
	if o != nil && !IsNil(o.Id) {
		return true
	}

	return false
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *CalculatedMetric) SetId(v string) {
	o.Id = &v
}

// GetNumericId returns the NumericId field value if set, zero value otherwise.
func (o *CalculatedMetric) GetNumericId() int32 {
	if o == nil || IsNil(o.NumericId) {
		var ret int32
		return ret
	}
	return *o.NumericId
}

// GetNumericIdOk returns a tuple with the NumericId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CalculatedMetric) GetNumericIdOk() (*int32, bool) {
	if o == nil || IsNil(o.NumericId) {
		return nil, false
	}
	return o.NumericId, true
}

// HasNumericId returns a boolean if a field has been set.
func (o *CalculatedMetric) HasNumericId() bool {
	if o != nil && !IsNil(o.NumericId) {
		return true
	}

	return false
}

// SetNumericId gets a reference to the given int32 and assigns it to the NumericId field.
func (o *CalculatedMetric) SetNumericId(v int32) {
	o.NumericId = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *CalculatedMetric) GetName() string {
	if o == nil || IsNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CalculatedMetric) GetNameOk() (*string, bool) {
	if o == nil || IsNil(o.Name) {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *CalculatedMetric) HasName() bool {
	if o != nil && !IsNil(o.Name) {
		return true
	}

	return false
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *CalculatedMetric) SetName(v string) {
	o.Name = &v
}

// GetDisplayName returns the DisplayName field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *CalculatedMetric) GetDisplayName() string {
	if o == nil || IsNil(o.DisplayName.Get()) {
		var ret string
		return ret
	}
	return *o.DisplayName.Get()
}

// GetDisplayNameOk returns a tuple with the DisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *CalculatedMetric) GetDisplayNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.DisplayName.Get(), o.DisplayName.IsSet()
}

// HasDisplayName returns a boolean if a field has been set.
func (o *CalculatedMetric) HasDisplayName() bool {
	if o != nil && o.DisplayName.IsSet() {
		return true
	}

	return false
}

// SetDisplayName gets a reference to the given NullableString and assigns it to the DisplayName field.
func (o *CalculatedMetric) SetDisplayName(v string) {
	o.DisplayName.Set(&v)
}
// SetDisplayNameNil sets the value for DisplayName to be an explicit nil
func (o *CalculatedMetric) SetDisplayNameNil() {
	o.DisplayName.Set(nil)
}

// UnsetDisplayName ensures that no value is present for DisplayName, not even an explicit nil
func (o *CalculatedMetric) UnsetDisplayName() {
	o.DisplayName.Unset()
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *CalculatedMetric) GetDescription() string {
	if o == nil || IsNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CalculatedMetric) GetDescriptionOk() (*string, bool) {
	if o == nil || IsNil(o.Description) {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *CalculatedMetric) HasDescription() bool {
	if o != nil && !IsNil(o.Description) {
		return true
	}

	return false
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *CalculatedMetric) SetDescription(v string) {
	o.Description = &v
}

// GetVisible returns the Visible field value if set, zero value otherwise.
func (o *CalculatedMetric) GetVisible() bool {
	if o == nil || IsNil(o.Visible) {
		var ret bool
		return ret
	}
	return *o.Visible
}

// GetVisibleOk returns a tuple with the Visible field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CalculatedMetric) GetVisibleOk() (*bool, bool) {
	if o == nil || IsNil(o.Visible) {
		return nil, false
	}
	return o.Visible, true
}

// HasVisible returns a boolean if a field has been set.
func (o *CalculatedMetric) HasVisible() bool {
	if o != nil && !IsNil(o.Visible) {
		return true
	}

	return false
}

// SetVisible gets a reference to the given bool and assigns it to the Visible field.
func (o *CalculatedMetric) SetVisible(v bool) {
	o.Visible = &v
}

// GetUseDeltasum returns the UseDeltasum field value if set, zero value otherwise.
func (o *CalculatedMetric) GetUseDeltasum() bool {
	if o == nil || IsNil(o.UseDeltasum) {
		var ret bool
		return ret
	}
	return *o.UseDeltasum
}

// GetUseDeltasumOk returns a tuple with the UseDeltasum field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CalculatedMetric) GetUseDeltasumOk() (*bool, bool) {
	if o == nil || IsNil(o.UseDeltasum) {
		return nil, false
	}
	return o.UseDeltasum, true
}

// HasUseDeltasum returns a boolean if a field has been set.
func (o *CalculatedMetric) HasUseDeltasum() bool {
	if o != nil && !IsNil(o.UseDeltasum) {
		return true
	}

	return false
}

// SetUseDeltasum gets a reference to the given bool and assigns it to the UseDeltasum field.
func (o *CalculatedMetric) SetUseDeltasum(v bool) {
	o.UseDeltasum = &v
}

// GetUnitId returns the UnitId field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *CalculatedMetric) GetUnitId() int32 {
	if o == nil || IsNil(o.UnitId.Get()) {
		var ret int32
		return ret
	}
	return *o.UnitId.Get()
}

// GetUnitIdOk returns a tuple with the UnitId field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *CalculatedMetric) GetUnitIdOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return o.UnitId.Get(), o.UnitId.IsSet()
}

// HasUnitId returns a boolean if a field has been set.
func (o *CalculatedMetric) HasUnitId() bool {
	if o != nil && o.UnitId.IsSet() {
		return true
	}

	return false
}

// SetUnitId gets a reference to the given NullableInt32 and assigns it to the UnitId field.
func (o *CalculatedMetric) SetUnitId(v int32) {
	o.UnitId.Set(&v)
}
// SetUnitIdNil sets the value for UnitId to be an explicit nil
func (o *CalculatedMetric) SetUnitIdNil() {
	o.UnitId.Set(nil)
}

// UnsetUnitId ensures that no value is present for UnitId, not even an explicit nil
func (o *CalculatedMetric) UnsetUnitId() {
	o.UnitId.Unset()
}

// GetDisplayDecimals returns the DisplayDecimals field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *CalculatedMetric) GetDisplayDecimals() int32 {
	if o == nil || IsNil(o.DisplayDecimals.Get()) {
		var ret int32
		return ret
	}
	return *o.DisplayDecimals.Get()
}

// GetDisplayDecimalsOk returns a tuple with the DisplayDecimals field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *CalculatedMetric) GetDisplayDecimalsOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return o.DisplayDecimals.Get(), o.DisplayDecimals.IsSet()
}

// HasDisplayDecimals returns a boolean if a field has been set.
func (o *CalculatedMetric) HasDisplayDecimals() bool {
	if o != nil && o.DisplayDecimals.IsSet() {
		return true
	}

	return false
}

// SetDisplayDecimals gets a reference to the given NullableInt32 and assigns it to the DisplayDecimals field.
func (o *CalculatedMetric) SetDisplayDecimals(v int32) {
	o.DisplayDecimals.Set(&v)
}
// SetDisplayDecimalsNil sets the value for DisplayDecimals to be an explicit nil
func (o *CalculatedMetric) SetDisplayDecimalsNil() {
	o.DisplayDecimals.Set(nil)
}

// UnsetDisplayDecimals ensures that no value is present for DisplayDecimals, not even an explicit nil
func (o *CalculatedMetric) UnsetDisplayDecimals() {
	o.DisplayDecimals.Unset()
}

// GetFormula returns the Formula field value if set, zero value otherwise.
func (o *CalculatedMetric) GetFormula() string {
	if o == nil || IsNil(o.Formula) {
		var ret string
		return ret
	}
	return *o.Formula
}

// GetFormulaOk returns a tuple with the Formula field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CalculatedMetric) GetFormulaOk() (*string, bool) {
	if o == nil || IsNil(o.Formula) {
		return nil, false
	}
	return o.Formula, true
}

// HasFormula returns a boolean if a field has been set.
func (o *CalculatedMetric) HasFormula() bool {
	if o != nil && !IsNil(o.Formula) {
		return true
	}

	return false
}

// SetFormula gets a reference to the given string and assigns it to the Formula field.
func (o *CalculatedMetric) SetFormula(v string) {
	o.Formula = &v
}

// GetMachine returns the Machine field value if set, zero value otherwise.
func (o *CalculatedMetric) GetMachine() SetCalculatedMetricRequestMachine {
	if o == nil || IsNil(o.Machine) {
		var ret SetCalculatedMetricRequestMachine
		return ret
	}
	return *o.Machine
}

// GetMachineOk returns a tuple with the Machine field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CalculatedMetric) GetMachineOk() (*SetCalculatedMetricRequestMachine, bool) {
	if o == nil || IsNil(o.Machine) {
		return nil, false
	}
	return o.Machine, true
}

// HasMachine returns a boolean if a field has been set.
func (o *CalculatedMetric) HasMachine() bool {
	if o != nil && !IsNil(o.Machine) {
		return true
	}

	return false
}

// SetMachine gets a reference to the given SetCalculatedMetricRequestMachine and assigns it to the Machine field.
func (o *CalculatedMetric) SetMachine(v SetCalculatedMetricRequestMachine) {
	o.Machine = &v
}

// GetLine returns the Line field value if set, zero value otherwise.
func (o *CalculatedMetric) GetLine() Line {
	if o == nil || IsNil(o.Line) {
		var ret Line
		return ret
	}
	return *o.Line
}

// GetLineOk returns a tuple with the Line field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CalculatedMetric) GetLineOk() (*Line, bool) {
	if o == nil || IsNil(o.Line) {
		return nil, false
	}
	return o.Line, true
}

// HasLine returns a boolean if a field has been set.
func (o *CalculatedMetric) HasLine() bool {
	if o != nil && !IsNil(o.Line) {
		return true
	}

	return false
}

// SetLine gets a reference to the given Line and assigns it to the Line field.
func (o *CalculatedMetric) SetLine(v Line) {
	o.Line = &v
}

// GetComponents returns the Components field value if set, zero value otherwise.
func (o *CalculatedMetric) GetComponents() []SetCalculatedMetricRequestComponentsInner {
	if o == nil || IsNil(o.Components) {
		var ret []SetCalculatedMetricRequestComponentsInner
		return ret
	}
	return o.Components
}

// GetComponentsOk returns a tuple with the Components field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CalculatedMetric) GetComponentsOk() ([]SetCalculatedMetricRequestComponentsInner, bool) {
	if o == nil || IsNil(o.Components) {
		return nil, false
	}
	return o.Components, true
}

// HasComponents returns a boolean if a field has been set.
func (o *CalculatedMetric) HasComponents() bool {
	if o != nil && !IsNil(o.Components) {
		return true
	}

	return false
}

// SetComponents gets a reference to the given []SetCalculatedMetricRequestComponentsInner and assigns it to the Components field.
func (o *CalculatedMetric) SetComponents(v []SetCalculatedMetricRequestComponentsInner) {
	o.Components = v
}

func (o CalculatedMetric) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CalculatedMetric) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Id) {
		toSerialize["id"] = o.Id
	}
	if !IsNil(o.NumericId) {
		toSerialize["numeric_id"] = o.NumericId
	}
	if !IsNil(o.Name) {
		toSerialize["name"] = o.Name
	}
	if o.DisplayName.IsSet() {
		toSerialize["display_name"] = o.DisplayName.Get()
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
	if o.UnitId.IsSet() {
		toSerialize["unit_id"] = o.UnitId.Get()
	}
	if o.DisplayDecimals.IsSet() {
		toSerialize["display_decimals"] = o.DisplayDecimals.Get()
	}
	if !IsNil(o.Formula) {
		toSerialize["formula"] = o.Formula
	}
	if !IsNil(o.Machine) {
		toSerialize["machine"] = o.Machine
	}
	if !IsNil(o.Line) {
		toSerialize["line"] = o.Line
	}
	if !IsNil(o.Components) {
		toSerialize["components"] = o.Components
	}
	return toSerialize, nil
}

type NullableCalculatedMetric struct {
	value *CalculatedMetric
	isSet bool
}

func (v NullableCalculatedMetric) Get() *CalculatedMetric {
	return v.value
}

func (v *NullableCalculatedMetric) Set(val *CalculatedMetric) {
	v.value = val
	v.isSet = true
}

func (v NullableCalculatedMetric) IsSet() bool {
	return v.isSet
}

func (v *NullableCalculatedMetric) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableCalculatedMetric(val *CalculatedMetric) *NullableCalculatedMetric {
	return &NullableCalculatedMetric{value: val, isSet: true}
}

func (v NullableCalculatedMetric) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableCalculatedMetric) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


