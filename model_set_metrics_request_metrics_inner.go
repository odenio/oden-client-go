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

// checks if the SetMetricsRequestMetricsInner type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &SetMetricsRequestMetricsInner{}

// SetMetricsRequestMetricsInner One metric to create or update. With `id`, updates that metric; without it, `machine` and `name` are required and an existing metric with that name on that machine is updated, otherwise one is created. 
type SetMetricsRequestMetricsInner struct {
	Id *string `json:"id,omitempty"`
	// The tag name (the key the device sends). Required on create; cannot be changed.
	Name *string `json:"name,omitempty"`
	// Defaults to `name` on create.
	DisplayName *string `json:"display_name,omitempty"`
	Machine *SetCalculatedMetricRequestMachine `json:"machine,omitempty"`
	// A unit name such as `kilogram` or `Celsius`; `\"\"` clears the unit.
	Unit *string `json:"unit,omitempty"`
	// Defaults to true on create.
	Visible *bool `json:"visible,omitempty"`
	// Defaults to false on create.
	UseDeltasum *bool `json:"use_deltasum,omitempty"`
	DisplayDecimals *int32 `json:"display_decimals,omitempty"`
	// Defaults to false on create.
	Disabled *bool `json:"disabled,omitempty"`
	Type *MetricType `json:"type,omitempty"`
	// The device-specific tag configuration. Replaces the whole current config when given.
	ProtocolConfig map[string]interface{} `json:"protocol_config,omitempty"`
}

// NewSetMetricsRequestMetricsInner instantiates a new SetMetricsRequestMetricsInner object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewSetMetricsRequestMetricsInner() *SetMetricsRequestMetricsInner {
	this := SetMetricsRequestMetricsInner{}
	return &this
}

// NewSetMetricsRequestMetricsInnerWithDefaults instantiates a new SetMetricsRequestMetricsInner object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewSetMetricsRequestMetricsInnerWithDefaults() *SetMetricsRequestMetricsInner {
	this := SetMetricsRequestMetricsInner{}
	return &this
}

// GetId returns the Id field value if set, zero value otherwise.
func (o *SetMetricsRequestMetricsInner) GetId() string {
	if o == nil || IsNil(o.Id) {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetMetricsRequestMetricsInner) GetIdOk() (*string, bool) {
	if o == nil || IsNil(o.Id) {
		return nil, false
	}
	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *SetMetricsRequestMetricsInner) HasId() bool {
	if o != nil && !IsNil(o.Id) {
		return true
	}

	return false
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *SetMetricsRequestMetricsInner) SetId(v string) {
	o.Id = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *SetMetricsRequestMetricsInner) GetName() string {
	if o == nil || IsNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetMetricsRequestMetricsInner) GetNameOk() (*string, bool) {
	if o == nil || IsNil(o.Name) {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *SetMetricsRequestMetricsInner) HasName() bool {
	if o != nil && !IsNil(o.Name) {
		return true
	}

	return false
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *SetMetricsRequestMetricsInner) SetName(v string) {
	o.Name = &v
}

// GetDisplayName returns the DisplayName field value if set, zero value otherwise.
func (o *SetMetricsRequestMetricsInner) GetDisplayName() string {
	if o == nil || IsNil(o.DisplayName) {
		var ret string
		return ret
	}
	return *o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetMetricsRequestMetricsInner) GetDisplayNameOk() (*string, bool) {
	if o == nil || IsNil(o.DisplayName) {
		return nil, false
	}
	return o.DisplayName, true
}

// HasDisplayName returns a boolean if a field has been set.
func (o *SetMetricsRequestMetricsInner) HasDisplayName() bool {
	if o != nil && !IsNil(o.DisplayName) {
		return true
	}

	return false
}

// SetDisplayName gets a reference to the given string and assigns it to the DisplayName field.
func (o *SetMetricsRequestMetricsInner) SetDisplayName(v string) {
	o.DisplayName = &v
}

// GetMachine returns the Machine field value if set, zero value otherwise.
func (o *SetMetricsRequestMetricsInner) GetMachine() SetCalculatedMetricRequestMachine {
	if o == nil || IsNil(o.Machine) {
		var ret SetCalculatedMetricRequestMachine
		return ret
	}
	return *o.Machine
}

// GetMachineOk returns a tuple with the Machine field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetMetricsRequestMetricsInner) GetMachineOk() (*SetCalculatedMetricRequestMachine, bool) {
	if o == nil || IsNil(o.Machine) {
		return nil, false
	}
	return o.Machine, true
}

// HasMachine returns a boolean if a field has been set.
func (o *SetMetricsRequestMetricsInner) HasMachine() bool {
	if o != nil && !IsNil(o.Machine) {
		return true
	}

	return false
}

// SetMachine gets a reference to the given SetCalculatedMetricRequestMachine and assigns it to the Machine field.
func (o *SetMetricsRequestMetricsInner) SetMachine(v SetCalculatedMetricRequestMachine) {
	o.Machine = &v
}

// GetUnit returns the Unit field value if set, zero value otherwise.
func (o *SetMetricsRequestMetricsInner) GetUnit() string {
	if o == nil || IsNil(o.Unit) {
		var ret string
		return ret
	}
	return *o.Unit
}

// GetUnitOk returns a tuple with the Unit field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetMetricsRequestMetricsInner) GetUnitOk() (*string, bool) {
	if o == nil || IsNil(o.Unit) {
		return nil, false
	}
	return o.Unit, true
}

// HasUnit returns a boolean if a field has been set.
func (o *SetMetricsRequestMetricsInner) HasUnit() bool {
	if o != nil && !IsNil(o.Unit) {
		return true
	}

	return false
}

// SetUnit gets a reference to the given string and assigns it to the Unit field.
func (o *SetMetricsRequestMetricsInner) SetUnit(v string) {
	o.Unit = &v
}

// GetVisible returns the Visible field value if set, zero value otherwise.
func (o *SetMetricsRequestMetricsInner) GetVisible() bool {
	if o == nil || IsNil(o.Visible) {
		var ret bool
		return ret
	}
	return *o.Visible
}

// GetVisibleOk returns a tuple with the Visible field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetMetricsRequestMetricsInner) GetVisibleOk() (*bool, bool) {
	if o == nil || IsNil(o.Visible) {
		return nil, false
	}
	return o.Visible, true
}

// HasVisible returns a boolean if a field has been set.
func (o *SetMetricsRequestMetricsInner) HasVisible() bool {
	if o != nil && !IsNil(o.Visible) {
		return true
	}

	return false
}

// SetVisible gets a reference to the given bool and assigns it to the Visible field.
func (o *SetMetricsRequestMetricsInner) SetVisible(v bool) {
	o.Visible = &v
}

// GetUseDeltasum returns the UseDeltasum field value if set, zero value otherwise.
func (o *SetMetricsRequestMetricsInner) GetUseDeltasum() bool {
	if o == nil || IsNil(o.UseDeltasum) {
		var ret bool
		return ret
	}
	return *o.UseDeltasum
}

// GetUseDeltasumOk returns a tuple with the UseDeltasum field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetMetricsRequestMetricsInner) GetUseDeltasumOk() (*bool, bool) {
	if o == nil || IsNil(o.UseDeltasum) {
		return nil, false
	}
	return o.UseDeltasum, true
}

// HasUseDeltasum returns a boolean if a field has been set.
func (o *SetMetricsRequestMetricsInner) HasUseDeltasum() bool {
	if o != nil && !IsNil(o.UseDeltasum) {
		return true
	}

	return false
}

// SetUseDeltasum gets a reference to the given bool and assigns it to the UseDeltasum field.
func (o *SetMetricsRequestMetricsInner) SetUseDeltasum(v bool) {
	o.UseDeltasum = &v
}

// GetDisplayDecimals returns the DisplayDecimals field value if set, zero value otherwise.
func (o *SetMetricsRequestMetricsInner) GetDisplayDecimals() int32 {
	if o == nil || IsNil(o.DisplayDecimals) {
		var ret int32
		return ret
	}
	return *o.DisplayDecimals
}

// GetDisplayDecimalsOk returns a tuple with the DisplayDecimals field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetMetricsRequestMetricsInner) GetDisplayDecimalsOk() (*int32, bool) {
	if o == nil || IsNil(o.DisplayDecimals) {
		return nil, false
	}
	return o.DisplayDecimals, true
}

// HasDisplayDecimals returns a boolean if a field has been set.
func (o *SetMetricsRequestMetricsInner) HasDisplayDecimals() bool {
	if o != nil && !IsNil(o.DisplayDecimals) {
		return true
	}

	return false
}

// SetDisplayDecimals gets a reference to the given int32 and assigns it to the DisplayDecimals field.
func (o *SetMetricsRequestMetricsInner) SetDisplayDecimals(v int32) {
	o.DisplayDecimals = &v
}

// GetDisabled returns the Disabled field value if set, zero value otherwise.
func (o *SetMetricsRequestMetricsInner) GetDisabled() bool {
	if o == nil || IsNil(o.Disabled) {
		var ret bool
		return ret
	}
	return *o.Disabled
}

// GetDisabledOk returns a tuple with the Disabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetMetricsRequestMetricsInner) GetDisabledOk() (*bool, bool) {
	if o == nil || IsNil(o.Disabled) {
		return nil, false
	}
	return o.Disabled, true
}

// HasDisabled returns a boolean if a field has been set.
func (o *SetMetricsRequestMetricsInner) HasDisabled() bool {
	if o != nil && !IsNil(o.Disabled) {
		return true
	}

	return false
}

// SetDisabled gets a reference to the given bool and assigns it to the Disabled field.
func (o *SetMetricsRequestMetricsInner) SetDisabled(v bool) {
	o.Disabled = &v
}

// GetType returns the Type field value if set, zero value otherwise.
func (o *SetMetricsRequestMetricsInner) GetType() MetricType {
	if o == nil || IsNil(o.Type) {
		var ret MetricType
		return ret
	}
	return *o.Type
}

// GetTypeOk returns a tuple with the Type field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetMetricsRequestMetricsInner) GetTypeOk() (*MetricType, bool) {
	if o == nil || IsNil(o.Type) {
		return nil, false
	}
	return o.Type, true
}

// HasType returns a boolean if a field has been set.
func (o *SetMetricsRequestMetricsInner) HasType() bool {
	if o != nil && !IsNil(o.Type) {
		return true
	}

	return false
}

// SetType gets a reference to the given MetricType and assigns it to the Type field.
func (o *SetMetricsRequestMetricsInner) SetType(v MetricType) {
	o.Type = &v
}

// GetProtocolConfig returns the ProtocolConfig field value if set, zero value otherwise.
func (o *SetMetricsRequestMetricsInner) GetProtocolConfig() map[string]interface{} {
	if o == nil || IsNil(o.ProtocolConfig) {
		var ret map[string]interface{}
		return ret
	}
	return o.ProtocolConfig
}

// GetProtocolConfigOk returns a tuple with the ProtocolConfig field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetMetricsRequestMetricsInner) GetProtocolConfigOk() (map[string]interface{}, bool) {
	if o == nil || IsNil(o.ProtocolConfig) {
		return map[string]interface{}{}, false
	}
	return o.ProtocolConfig, true
}

// HasProtocolConfig returns a boolean if a field has been set.
func (o *SetMetricsRequestMetricsInner) HasProtocolConfig() bool {
	if o != nil && !IsNil(o.ProtocolConfig) {
		return true
	}

	return false
}

// SetProtocolConfig gets a reference to the given map[string]interface{} and assigns it to the ProtocolConfig field.
func (o *SetMetricsRequestMetricsInner) SetProtocolConfig(v map[string]interface{}) {
	o.ProtocolConfig = v
}

func (o SetMetricsRequestMetricsInner) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SetMetricsRequestMetricsInner) ToMap() (map[string]interface{}, error) {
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
	if !IsNil(o.Machine) {
		toSerialize["machine"] = o.Machine
	}
	if !IsNil(o.Unit) {
		toSerialize["unit"] = o.Unit
	}
	if !IsNil(o.Visible) {
		toSerialize["visible"] = o.Visible
	}
	if !IsNil(o.UseDeltasum) {
		toSerialize["use_deltasum"] = o.UseDeltasum
	}
	if !IsNil(o.DisplayDecimals) {
		toSerialize["display_decimals"] = o.DisplayDecimals
	}
	if !IsNil(o.Disabled) {
		toSerialize["disabled"] = o.Disabled
	}
	if !IsNil(o.Type) {
		toSerialize["type"] = o.Type
	}
	if !IsNil(o.ProtocolConfig) {
		toSerialize["protocol_config"] = o.ProtocolConfig
	}
	return toSerialize, nil
}

type NullableSetMetricsRequestMetricsInner struct {
	value *SetMetricsRequestMetricsInner
	isSet bool
}

func (v NullableSetMetricsRequestMetricsInner) Get() *SetMetricsRequestMetricsInner {
	return v.value
}

func (v *NullableSetMetricsRequestMetricsInner) Set(val *SetMetricsRequestMetricsInner) {
	v.value = val
	v.isSet = true
}

func (v NullableSetMetricsRequestMetricsInner) IsSet() bool {
	return v.isSet
}

func (v *NullableSetMetricsRequestMetricsInner) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableSetMetricsRequestMetricsInner(val *SetMetricsRequestMetricsInner) *NullableSetMetricsRequestMetricsInner {
	return &NullableSetMetricsRequestMetricsInner{value: val, isSet: true}
}

func (v NullableSetMetricsRequestMetricsInner) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableSetMetricsRequestMetricsInner) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


