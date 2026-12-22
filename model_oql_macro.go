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
	"time"
)

// checks if the OQLMacro type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &OQLMacro{}

// OQLMacro An OQL macro: a named, parameterized OQL expansion owned by an organization, or global (no organization) and shared by every organization. 
type OQLMacro struct {
	// The macro id; Page Builder components reference it as `datasetId`.
	Id *string `json:"id,omitempty"`
	// The macro's call signature, e.g. `line_oee($line_id, $start, $end)`.
	Name *string `json:"name,omitempty"`
	// The OQL body, with `$variable` placeholders.
	Expansion *string `json:"expansion,omitempty"`
	Description *string `json:"description,omitempty"`
	// Variable definitions (a JSON object), when set.
	Variables interface{} `json:"variables,omitempty"`
	// Return column schema (JSON), when set. Its presence makes the macro a Page Builder dataset.
	Returns interface{} `json:"returns,omitempty"`
	// Polling interval configuration (JSON), when set.
	UpdateFrequency interface{} `json:"update_frequency,omitempty"`
	// True when the macro has a `returns` schema.
	IsDataset *bool `json:"is_dataset,omitempty"`
	// True for Oden's global macros, which have no organization and are shared by all organizations.
	Global *bool `json:"global,omitempty"`
	ForgeEnabled *bool `json:"forge_enabled,omitempty"`
	// The current revision number; every update increments it.
	Revision *int64 `json:"revision,omitempty"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
	// Username of whoever wrote the current revision, when known.
	UpdatedBy *string `json:"updated_by,omitempty"`
}

// NewOQLMacro instantiates a new OQLMacro object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewOQLMacro() *OQLMacro {
	this := OQLMacro{}
	return &this
}

// NewOQLMacroWithDefaults instantiates a new OQLMacro object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewOQLMacroWithDefaults() *OQLMacro {
	this := OQLMacro{}
	return &this
}

// GetId returns the Id field value if set, zero value otherwise.
func (o *OQLMacro) GetId() string {
	if o == nil || IsNil(o.Id) {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLMacro) GetIdOk() (*string, bool) {
	if o == nil || IsNil(o.Id) {
		return nil, false
	}
	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *OQLMacro) HasId() bool {
	if o != nil && !IsNil(o.Id) {
		return true
	}

	return false
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *OQLMacro) SetId(v string) {
	o.Id = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *OQLMacro) GetName() string {
	if o == nil || IsNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLMacro) GetNameOk() (*string, bool) {
	if o == nil || IsNil(o.Name) {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *OQLMacro) HasName() bool {
	if o != nil && !IsNil(o.Name) {
		return true
	}

	return false
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *OQLMacro) SetName(v string) {
	o.Name = &v
}

// GetExpansion returns the Expansion field value if set, zero value otherwise.
func (o *OQLMacro) GetExpansion() string {
	if o == nil || IsNil(o.Expansion) {
		var ret string
		return ret
	}
	return *o.Expansion
}

// GetExpansionOk returns a tuple with the Expansion field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLMacro) GetExpansionOk() (*string, bool) {
	if o == nil || IsNil(o.Expansion) {
		return nil, false
	}
	return o.Expansion, true
}

// HasExpansion returns a boolean if a field has been set.
func (o *OQLMacro) HasExpansion() bool {
	if o != nil && !IsNil(o.Expansion) {
		return true
	}

	return false
}

// SetExpansion gets a reference to the given string and assigns it to the Expansion field.
func (o *OQLMacro) SetExpansion(v string) {
	o.Expansion = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *OQLMacro) GetDescription() string {
	if o == nil || IsNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLMacro) GetDescriptionOk() (*string, bool) {
	if o == nil || IsNil(o.Description) {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *OQLMacro) HasDescription() bool {
	if o != nil && !IsNil(o.Description) {
		return true
	}

	return false
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *OQLMacro) SetDescription(v string) {
	o.Description = &v
}

// GetVariables returns the Variables field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *OQLMacro) GetVariables() interface{} {
	if o == nil {
		var ret interface{}
		return ret
	}
	return o.Variables
}

// GetVariablesOk returns a tuple with the Variables field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *OQLMacro) GetVariablesOk() (*interface{}, bool) {
	if o == nil || IsNil(o.Variables) {
		return nil, false
	}
	return &o.Variables, true
}

// HasVariables returns a boolean if a field has been set.
func (o *OQLMacro) HasVariables() bool {
	if o != nil && !IsNil(o.Variables) {
		return true
	}

	return false
}

// SetVariables gets a reference to the given interface{} and assigns it to the Variables field.
func (o *OQLMacro) SetVariables(v interface{}) {
	o.Variables = v
}

// GetReturns returns the Returns field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *OQLMacro) GetReturns() interface{} {
	if o == nil {
		var ret interface{}
		return ret
	}
	return o.Returns
}

// GetReturnsOk returns a tuple with the Returns field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *OQLMacro) GetReturnsOk() (*interface{}, bool) {
	if o == nil || IsNil(o.Returns) {
		return nil, false
	}
	return &o.Returns, true
}

// HasReturns returns a boolean if a field has been set.
func (o *OQLMacro) HasReturns() bool {
	if o != nil && !IsNil(o.Returns) {
		return true
	}

	return false
}

// SetReturns gets a reference to the given interface{} and assigns it to the Returns field.
func (o *OQLMacro) SetReturns(v interface{}) {
	o.Returns = v
}

// GetUpdateFrequency returns the UpdateFrequency field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *OQLMacro) GetUpdateFrequency() interface{} {
	if o == nil {
		var ret interface{}
		return ret
	}
	return o.UpdateFrequency
}

// GetUpdateFrequencyOk returns a tuple with the UpdateFrequency field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *OQLMacro) GetUpdateFrequencyOk() (*interface{}, bool) {
	if o == nil || IsNil(o.UpdateFrequency) {
		return nil, false
	}
	return &o.UpdateFrequency, true
}

// HasUpdateFrequency returns a boolean if a field has been set.
func (o *OQLMacro) HasUpdateFrequency() bool {
	if o != nil && !IsNil(o.UpdateFrequency) {
		return true
	}

	return false
}

// SetUpdateFrequency gets a reference to the given interface{} and assigns it to the UpdateFrequency field.
func (o *OQLMacro) SetUpdateFrequency(v interface{}) {
	o.UpdateFrequency = v
}

// GetIsDataset returns the IsDataset field value if set, zero value otherwise.
func (o *OQLMacro) GetIsDataset() bool {
	if o == nil || IsNil(o.IsDataset) {
		var ret bool
		return ret
	}
	return *o.IsDataset
}

// GetIsDatasetOk returns a tuple with the IsDataset field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLMacro) GetIsDatasetOk() (*bool, bool) {
	if o == nil || IsNil(o.IsDataset) {
		return nil, false
	}
	return o.IsDataset, true
}

// HasIsDataset returns a boolean if a field has been set.
func (o *OQLMacro) HasIsDataset() bool {
	if o != nil && !IsNil(o.IsDataset) {
		return true
	}

	return false
}

// SetIsDataset gets a reference to the given bool and assigns it to the IsDataset field.
func (o *OQLMacro) SetIsDataset(v bool) {
	o.IsDataset = &v
}

// GetGlobal returns the Global field value if set, zero value otherwise.
func (o *OQLMacro) GetGlobal() bool {
	if o == nil || IsNil(o.Global) {
		var ret bool
		return ret
	}
	return *o.Global
}

// GetGlobalOk returns a tuple with the Global field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLMacro) GetGlobalOk() (*bool, bool) {
	if o == nil || IsNil(o.Global) {
		return nil, false
	}
	return o.Global, true
}

// HasGlobal returns a boolean if a field has been set.
func (o *OQLMacro) HasGlobal() bool {
	if o != nil && !IsNil(o.Global) {
		return true
	}

	return false
}

// SetGlobal gets a reference to the given bool and assigns it to the Global field.
func (o *OQLMacro) SetGlobal(v bool) {
	o.Global = &v
}

// GetForgeEnabled returns the ForgeEnabled field value if set, zero value otherwise.
func (o *OQLMacro) GetForgeEnabled() bool {
	if o == nil || IsNil(o.ForgeEnabled) {
		var ret bool
		return ret
	}
	return *o.ForgeEnabled
}

// GetForgeEnabledOk returns a tuple with the ForgeEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLMacro) GetForgeEnabledOk() (*bool, bool) {
	if o == nil || IsNil(o.ForgeEnabled) {
		return nil, false
	}
	return o.ForgeEnabled, true
}

// HasForgeEnabled returns a boolean if a field has been set.
func (o *OQLMacro) HasForgeEnabled() bool {
	if o != nil && !IsNil(o.ForgeEnabled) {
		return true
	}

	return false
}

// SetForgeEnabled gets a reference to the given bool and assigns it to the ForgeEnabled field.
func (o *OQLMacro) SetForgeEnabled(v bool) {
	o.ForgeEnabled = &v
}

// GetRevision returns the Revision field value if set, zero value otherwise.
func (o *OQLMacro) GetRevision() int64 {
	if o == nil || IsNil(o.Revision) {
		var ret int64
		return ret
	}
	return *o.Revision
}

// GetRevisionOk returns a tuple with the Revision field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLMacro) GetRevisionOk() (*int64, bool) {
	if o == nil || IsNil(o.Revision) {
		return nil, false
	}
	return o.Revision, true
}

// HasRevision returns a boolean if a field has been set.
func (o *OQLMacro) HasRevision() bool {
	if o != nil && !IsNil(o.Revision) {
		return true
	}

	return false
}

// SetRevision gets a reference to the given int64 and assigns it to the Revision field.
func (o *OQLMacro) SetRevision(v int64) {
	o.Revision = &v
}

// GetCreatedAt returns the CreatedAt field value if set, zero value otherwise.
func (o *OQLMacro) GetCreatedAt() time.Time {
	if o == nil || IsNil(o.CreatedAt) {
		var ret time.Time
		return ret
	}
	return *o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLMacro) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil || IsNil(o.CreatedAt) {
		return nil, false
	}
	return o.CreatedAt, true
}

// HasCreatedAt returns a boolean if a field has been set.
func (o *OQLMacro) HasCreatedAt() bool {
	if o != nil && !IsNil(o.CreatedAt) {
		return true
	}

	return false
}

// SetCreatedAt gets a reference to the given time.Time and assigns it to the CreatedAt field.
func (o *OQLMacro) SetCreatedAt(v time.Time) {
	o.CreatedAt = &v
}

// GetUpdatedAt returns the UpdatedAt field value if set, zero value otherwise.
func (o *OQLMacro) GetUpdatedAt() time.Time {
	if o == nil || IsNil(o.UpdatedAt) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedAt
}

// GetUpdatedAtOk returns a tuple with the UpdatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLMacro) GetUpdatedAtOk() (*time.Time, bool) {
	if o == nil || IsNil(o.UpdatedAt) {
		return nil, false
	}
	return o.UpdatedAt, true
}

// HasUpdatedAt returns a boolean if a field has been set.
func (o *OQLMacro) HasUpdatedAt() bool {
	if o != nil && !IsNil(o.UpdatedAt) {
		return true
	}

	return false
}

// SetUpdatedAt gets a reference to the given time.Time and assigns it to the UpdatedAt field.
func (o *OQLMacro) SetUpdatedAt(v time.Time) {
	o.UpdatedAt = &v
}

// GetUpdatedBy returns the UpdatedBy field value if set, zero value otherwise.
func (o *OQLMacro) GetUpdatedBy() string {
	if o == nil || IsNil(o.UpdatedBy) {
		var ret string
		return ret
	}
	return *o.UpdatedBy
}

// GetUpdatedByOk returns a tuple with the UpdatedBy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLMacro) GetUpdatedByOk() (*string, bool) {
	if o == nil || IsNil(o.UpdatedBy) {
		return nil, false
	}
	return o.UpdatedBy, true
}

// HasUpdatedBy returns a boolean if a field has been set.
func (o *OQLMacro) HasUpdatedBy() bool {
	if o != nil && !IsNil(o.UpdatedBy) {
		return true
	}

	return false
}

// SetUpdatedBy gets a reference to the given string and assigns it to the UpdatedBy field.
func (o *OQLMacro) SetUpdatedBy(v string) {
	o.UpdatedBy = &v
}

func (o OQLMacro) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o OQLMacro) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Id) {
		toSerialize["id"] = o.Id
	}
	if !IsNil(o.Name) {
		toSerialize["name"] = o.Name
	}
	if !IsNil(o.Expansion) {
		toSerialize["expansion"] = o.Expansion
	}
	if !IsNil(o.Description) {
		toSerialize["description"] = o.Description
	}
	if o.Variables != nil {
		toSerialize["variables"] = o.Variables
	}
	if o.Returns != nil {
		toSerialize["returns"] = o.Returns
	}
	if o.UpdateFrequency != nil {
		toSerialize["update_frequency"] = o.UpdateFrequency
	}
	if !IsNil(o.IsDataset) {
		toSerialize["is_dataset"] = o.IsDataset
	}
	if !IsNil(o.Global) {
		toSerialize["global"] = o.Global
	}
	if !IsNil(o.ForgeEnabled) {
		toSerialize["forge_enabled"] = o.ForgeEnabled
	}
	if !IsNil(o.Revision) {
		toSerialize["revision"] = o.Revision
	}
	if !IsNil(o.CreatedAt) {
		toSerialize["created_at"] = o.CreatedAt
	}
	if !IsNil(o.UpdatedAt) {
		toSerialize["updated_at"] = o.UpdatedAt
	}
	if !IsNil(o.UpdatedBy) {
		toSerialize["updated_by"] = o.UpdatedBy
	}
	return toSerialize, nil
}

type NullableOQLMacro struct {
	value *OQLMacro
	isSet bool
}

func (v NullableOQLMacro) Get() *OQLMacro {
	return v.value
}

func (v *NullableOQLMacro) Set(val *OQLMacro) {
	v.value = val
	v.isSet = true
}

func (v NullableOQLMacro) IsSet() bool {
	return v.isSet
}

func (v *NullableOQLMacro) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableOQLMacro(val *OQLMacro) *NullableOQLMacro {
	return &NullableOQLMacro{value: val, isSet: true}
}

func (v NullableOQLMacro) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableOQLMacro) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


