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

// checks if the OQLGeneratedMetric type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &OQLGeneratedMetric{}

// OQLGeneratedMetric An OQL-generated metric and its configuration. As a `set` body: omit `id` to create, include it to update (omitted fields are preserved). 
type OQLGeneratedMetric struct {
	Id *string `json:"id,omitempty"`
	// The published metric name, `display_name` in snake_case.
	Name *string `json:"name,omitempty"`
	DisplayName *string `json:"display_name,omitempty"`
	Description NullableString `json:"description,omitempty"`
	Label NullableString `json:"label,omitempty"`
	Enabled *bool `json:"enabled,omitempty"`
	// The line of `machine_id`, where the metric is published.
	Line *Line `json:"line,omitempty"`
	MachineId *string `json:"machine_id,omitempty"`
	MacroId *string `json:"macro_id,omitempty"`
	Variables *map[string]string `json:"variables,omitempty"`
	ColumnConfig *map[string]string `json:"column_config,omitempty"`
	Schedule *string `json:"schedule,omitempty"`
	UseDeltasum *bool `json:"use_deltasum,omitempty"`
	DisplayDecimals NullableInt32 `json:"display_decimals,omitempty"`
	UnitId NullableInt32 `json:"unit_id,omitempty"`
}

// NewOQLGeneratedMetric instantiates a new OQLGeneratedMetric object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewOQLGeneratedMetric() *OQLGeneratedMetric {
	this := OQLGeneratedMetric{}
	return &this
}

// NewOQLGeneratedMetricWithDefaults instantiates a new OQLGeneratedMetric object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewOQLGeneratedMetricWithDefaults() *OQLGeneratedMetric {
	this := OQLGeneratedMetric{}
	return &this
}

// GetId returns the Id field value if set, zero value otherwise.
func (o *OQLGeneratedMetric) GetId() string {
	if o == nil || IsNil(o.Id) {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLGeneratedMetric) GetIdOk() (*string, bool) {
	if o == nil || IsNil(o.Id) {
		return nil, false
	}
	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *OQLGeneratedMetric) HasId() bool {
	if o != nil && !IsNil(o.Id) {
		return true
	}

	return false
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *OQLGeneratedMetric) SetId(v string) {
	o.Id = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *OQLGeneratedMetric) GetName() string {
	if o == nil || IsNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLGeneratedMetric) GetNameOk() (*string, bool) {
	if o == nil || IsNil(o.Name) {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *OQLGeneratedMetric) HasName() bool {
	if o != nil && !IsNil(o.Name) {
		return true
	}

	return false
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *OQLGeneratedMetric) SetName(v string) {
	o.Name = &v
}

// GetDisplayName returns the DisplayName field value if set, zero value otherwise.
func (o *OQLGeneratedMetric) GetDisplayName() string {
	if o == nil || IsNil(o.DisplayName) {
		var ret string
		return ret
	}
	return *o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLGeneratedMetric) GetDisplayNameOk() (*string, bool) {
	if o == nil || IsNil(o.DisplayName) {
		return nil, false
	}
	return o.DisplayName, true
}

// HasDisplayName returns a boolean if a field has been set.
func (o *OQLGeneratedMetric) HasDisplayName() bool {
	if o != nil && !IsNil(o.DisplayName) {
		return true
	}

	return false
}

// SetDisplayName gets a reference to the given string and assigns it to the DisplayName field.
func (o *OQLGeneratedMetric) SetDisplayName(v string) {
	o.DisplayName = &v
}

// GetDescription returns the Description field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *OQLGeneratedMetric) GetDescription() string {
	if o == nil || IsNil(o.Description.Get()) {
		var ret string
		return ret
	}
	return *o.Description.Get()
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *OQLGeneratedMetric) GetDescriptionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Description.Get(), o.Description.IsSet()
}

// HasDescription returns a boolean if a field has been set.
func (o *OQLGeneratedMetric) HasDescription() bool {
	if o != nil && o.Description.IsSet() {
		return true
	}

	return false
}

// SetDescription gets a reference to the given NullableString and assigns it to the Description field.
func (o *OQLGeneratedMetric) SetDescription(v string) {
	o.Description.Set(&v)
}
// SetDescriptionNil sets the value for Description to be an explicit nil
func (o *OQLGeneratedMetric) SetDescriptionNil() {
	o.Description.Set(nil)
}

// UnsetDescription ensures that no value is present for Description, not even an explicit nil
func (o *OQLGeneratedMetric) UnsetDescription() {
	o.Description.Unset()
}

// GetLabel returns the Label field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *OQLGeneratedMetric) GetLabel() string {
	if o == nil || IsNil(o.Label.Get()) {
		var ret string
		return ret
	}
	return *o.Label.Get()
}

// GetLabelOk returns a tuple with the Label field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *OQLGeneratedMetric) GetLabelOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Label.Get(), o.Label.IsSet()
}

// HasLabel returns a boolean if a field has been set.
func (o *OQLGeneratedMetric) HasLabel() bool {
	if o != nil && o.Label.IsSet() {
		return true
	}

	return false
}

// SetLabel gets a reference to the given NullableString and assigns it to the Label field.
func (o *OQLGeneratedMetric) SetLabel(v string) {
	o.Label.Set(&v)
}
// SetLabelNil sets the value for Label to be an explicit nil
func (o *OQLGeneratedMetric) SetLabelNil() {
	o.Label.Set(nil)
}

// UnsetLabel ensures that no value is present for Label, not even an explicit nil
func (o *OQLGeneratedMetric) UnsetLabel() {
	o.Label.Unset()
}

// GetEnabled returns the Enabled field value if set, zero value otherwise.
func (o *OQLGeneratedMetric) GetEnabled() bool {
	if o == nil || IsNil(o.Enabled) {
		var ret bool
		return ret
	}
	return *o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLGeneratedMetric) GetEnabledOk() (*bool, bool) {
	if o == nil || IsNil(o.Enabled) {
		return nil, false
	}
	return o.Enabled, true
}

// HasEnabled returns a boolean if a field has been set.
func (o *OQLGeneratedMetric) HasEnabled() bool {
	if o != nil && !IsNil(o.Enabled) {
		return true
	}

	return false
}

// SetEnabled gets a reference to the given bool and assigns it to the Enabled field.
func (o *OQLGeneratedMetric) SetEnabled(v bool) {
	o.Enabled = &v
}

// GetLine returns the Line field value if set, zero value otherwise.
func (o *OQLGeneratedMetric) GetLine() Line {
	if o == nil || IsNil(o.Line) {
		var ret Line
		return ret
	}
	return *o.Line
}

// GetLineOk returns a tuple with the Line field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLGeneratedMetric) GetLineOk() (*Line, bool) {
	if o == nil || IsNil(o.Line) {
		return nil, false
	}
	return o.Line, true
}

// HasLine returns a boolean if a field has been set.
func (o *OQLGeneratedMetric) HasLine() bool {
	if o != nil && !IsNil(o.Line) {
		return true
	}

	return false
}

// SetLine gets a reference to the given Line and assigns it to the Line field.
func (o *OQLGeneratedMetric) SetLine(v Line) {
	o.Line = &v
}

// GetMachineId returns the MachineId field value if set, zero value otherwise.
func (o *OQLGeneratedMetric) GetMachineId() string {
	if o == nil || IsNil(o.MachineId) {
		var ret string
		return ret
	}
	return *o.MachineId
}

// GetMachineIdOk returns a tuple with the MachineId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLGeneratedMetric) GetMachineIdOk() (*string, bool) {
	if o == nil || IsNil(o.MachineId) {
		return nil, false
	}
	return o.MachineId, true
}

// HasMachineId returns a boolean if a field has been set.
func (o *OQLGeneratedMetric) HasMachineId() bool {
	if o != nil && !IsNil(o.MachineId) {
		return true
	}

	return false
}

// SetMachineId gets a reference to the given string and assigns it to the MachineId field.
func (o *OQLGeneratedMetric) SetMachineId(v string) {
	o.MachineId = &v
}

// GetMacroId returns the MacroId field value if set, zero value otherwise.
func (o *OQLGeneratedMetric) GetMacroId() string {
	if o == nil || IsNil(o.MacroId) {
		var ret string
		return ret
	}
	return *o.MacroId
}

// GetMacroIdOk returns a tuple with the MacroId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLGeneratedMetric) GetMacroIdOk() (*string, bool) {
	if o == nil || IsNil(o.MacroId) {
		return nil, false
	}
	return o.MacroId, true
}

// HasMacroId returns a boolean if a field has been set.
func (o *OQLGeneratedMetric) HasMacroId() bool {
	if o != nil && !IsNil(o.MacroId) {
		return true
	}

	return false
}

// SetMacroId gets a reference to the given string and assigns it to the MacroId field.
func (o *OQLGeneratedMetric) SetMacroId(v string) {
	o.MacroId = &v
}

// GetVariables returns the Variables field value if set, zero value otherwise.
func (o *OQLGeneratedMetric) GetVariables() map[string]string {
	if o == nil || IsNil(o.Variables) {
		var ret map[string]string
		return ret
	}
	return *o.Variables
}

// GetVariablesOk returns a tuple with the Variables field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLGeneratedMetric) GetVariablesOk() (*map[string]string, bool) {
	if o == nil || IsNil(o.Variables) {
		return nil, false
	}
	return o.Variables, true
}

// HasVariables returns a boolean if a field has been set.
func (o *OQLGeneratedMetric) HasVariables() bool {
	if o != nil && !IsNil(o.Variables) {
		return true
	}

	return false
}

// SetVariables gets a reference to the given map[string]string and assigns it to the Variables field.
func (o *OQLGeneratedMetric) SetVariables(v map[string]string) {
	o.Variables = &v
}

// GetColumnConfig returns the ColumnConfig field value if set, zero value otherwise.
func (o *OQLGeneratedMetric) GetColumnConfig() map[string]string {
	if o == nil || IsNil(o.ColumnConfig) {
		var ret map[string]string
		return ret
	}
	return *o.ColumnConfig
}

// GetColumnConfigOk returns a tuple with the ColumnConfig field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLGeneratedMetric) GetColumnConfigOk() (*map[string]string, bool) {
	if o == nil || IsNil(o.ColumnConfig) {
		return nil, false
	}
	return o.ColumnConfig, true
}

// HasColumnConfig returns a boolean if a field has been set.
func (o *OQLGeneratedMetric) HasColumnConfig() bool {
	if o != nil && !IsNil(o.ColumnConfig) {
		return true
	}

	return false
}

// SetColumnConfig gets a reference to the given map[string]string and assigns it to the ColumnConfig field.
func (o *OQLGeneratedMetric) SetColumnConfig(v map[string]string) {
	o.ColumnConfig = &v
}

// GetSchedule returns the Schedule field value if set, zero value otherwise.
func (o *OQLGeneratedMetric) GetSchedule() string {
	if o == nil || IsNil(o.Schedule) {
		var ret string
		return ret
	}
	return *o.Schedule
}

// GetScheduleOk returns a tuple with the Schedule field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLGeneratedMetric) GetScheduleOk() (*string, bool) {
	if o == nil || IsNil(o.Schedule) {
		return nil, false
	}
	return o.Schedule, true
}

// HasSchedule returns a boolean if a field has been set.
func (o *OQLGeneratedMetric) HasSchedule() bool {
	if o != nil && !IsNil(o.Schedule) {
		return true
	}

	return false
}

// SetSchedule gets a reference to the given string and assigns it to the Schedule field.
func (o *OQLGeneratedMetric) SetSchedule(v string) {
	o.Schedule = &v
}

// GetUseDeltasum returns the UseDeltasum field value if set, zero value otherwise.
func (o *OQLGeneratedMetric) GetUseDeltasum() bool {
	if o == nil || IsNil(o.UseDeltasum) {
		var ret bool
		return ret
	}
	return *o.UseDeltasum
}

// GetUseDeltasumOk returns a tuple with the UseDeltasum field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLGeneratedMetric) GetUseDeltasumOk() (*bool, bool) {
	if o == nil || IsNil(o.UseDeltasum) {
		return nil, false
	}
	return o.UseDeltasum, true
}

// HasUseDeltasum returns a boolean if a field has been set.
func (o *OQLGeneratedMetric) HasUseDeltasum() bool {
	if o != nil && !IsNil(o.UseDeltasum) {
		return true
	}

	return false
}

// SetUseDeltasum gets a reference to the given bool and assigns it to the UseDeltasum field.
func (o *OQLGeneratedMetric) SetUseDeltasum(v bool) {
	o.UseDeltasum = &v
}

// GetDisplayDecimals returns the DisplayDecimals field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *OQLGeneratedMetric) GetDisplayDecimals() int32 {
	if o == nil || IsNil(o.DisplayDecimals.Get()) {
		var ret int32
		return ret
	}
	return *o.DisplayDecimals.Get()
}

// GetDisplayDecimalsOk returns a tuple with the DisplayDecimals field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *OQLGeneratedMetric) GetDisplayDecimalsOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return o.DisplayDecimals.Get(), o.DisplayDecimals.IsSet()
}

// HasDisplayDecimals returns a boolean if a field has been set.
func (o *OQLGeneratedMetric) HasDisplayDecimals() bool {
	if o != nil && o.DisplayDecimals.IsSet() {
		return true
	}

	return false
}

// SetDisplayDecimals gets a reference to the given NullableInt32 and assigns it to the DisplayDecimals field.
func (o *OQLGeneratedMetric) SetDisplayDecimals(v int32) {
	o.DisplayDecimals.Set(&v)
}
// SetDisplayDecimalsNil sets the value for DisplayDecimals to be an explicit nil
func (o *OQLGeneratedMetric) SetDisplayDecimalsNil() {
	o.DisplayDecimals.Set(nil)
}

// UnsetDisplayDecimals ensures that no value is present for DisplayDecimals, not even an explicit nil
func (o *OQLGeneratedMetric) UnsetDisplayDecimals() {
	o.DisplayDecimals.Unset()
}

// GetUnitId returns the UnitId field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *OQLGeneratedMetric) GetUnitId() int32 {
	if o == nil || IsNil(o.UnitId.Get()) {
		var ret int32
		return ret
	}
	return *o.UnitId.Get()
}

// GetUnitIdOk returns a tuple with the UnitId field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *OQLGeneratedMetric) GetUnitIdOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return o.UnitId.Get(), o.UnitId.IsSet()
}

// HasUnitId returns a boolean if a field has been set.
func (o *OQLGeneratedMetric) HasUnitId() bool {
	if o != nil && o.UnitId.IsSet() {
		return true
	}

	return false
}

// SetUnitId gets a reference to the given NullableInt32 and assigns it to the UnitId field.
func (o *OQLGeneratedMetric) SetUnitId(v int32) {
	o.UnitId.Set(&v)
}
// SetUnitIdNil sets the value for UnitId to be an explicit nil
func (o *OQLGeneratedMetric) SetUnitIdNil() {
	o.UnitId.Set(nil)
}

// UnsetUnitId ensures that no value is present for UnitId, not even an explicit nil
func (o *OQLGeneratedMetric) UnsetUnitId() {
	o.UnitId.Unset()
}

func (o OQLGeneratedMetric) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o OQLGeneratedMetric) ToMap() (map[string]interface{}, error) {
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
	if o.Description.IsSet() {
		toSerialize["description"] = o.Description.Get()
	}
	if o.Label.IsSet() {
		toSerialize["label"] = o.Label.Get()
	}
	if !IsNil(o.Enabled) {
		toSerialize["enabled"] = o.Enabled
	}
	if !IsNil(o.Line) {
		toSerialize["line"] = o.Line
	}
	if !IsNil(o.MachineId) {
		toSerialize["machine_id"] = o.MachineId
	}
	if !IsNil(o.MacroId) {
		toSerialize["macro_id"] = o.MacroId
	}
	if !IsNil(o.Variables) {
		toSerialize["variables"] = o.Variables
	}
	if !IsNil(o.ColumnConfig) {
		toSerialize["column_config"] = o.ColumnConfig
	}
	if !IsNil(o.Schedule) {
		toSerialize["schedule"] = o.Schedule
	}
	if !IsNil(o.UseDeltasum) {
		toSerialize["use_deltasum"] = o.UseDeltasum
	}
	if o.DisplayDecimals.IsSet() {
		toSerialize["display_decimals"] = o.DisplayDecimals.Get()
	}
	if o.UnitId.IsSet() {
		toSerialize["unit_id"] = o.UnitId.Get()
	}
	return toSerialize, nil
}

type NullableOQLGeneratedMetric struct {
	value *OQLGeneratedMetric
	isSet bool
}

func (v NullableOQLGeneratedMetric) Get() *OQLGeneratedMetric {
	return v.value
}

func (v *NullableOQLGeneratedMetric) Set(val *OQLGeneratedMetric) {
	v.value = val
	v.isSet = true
}

func (v NullableOQLGeneratedMetric) IsSet() bool {
	return v.isSet
}

func (v *NullableOQLGeneratedMetric) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableOQLGeneratedMetric(val *OQLGeneratedMetric) *NullableOQLGeneratedMetric {
	return &NullableOQLGeneratedMetric{value: val, isSet: true}
}

func (v NullableOQLGeneratedMetric) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableOQLGeneratedMetric) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


