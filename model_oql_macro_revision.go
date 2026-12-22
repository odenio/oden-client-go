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

// checks if the OQLMacroRevision type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &OQLMacroRevision{}

// OQLMacroRevision One historical revision of an OQL macro, as listed by `search_oql_macro_revisions`.
type OQLMacroRevision struct {
	Id *string `json:"id,omitempty"`
	Revision *int64 `json:"revision,omitempty"`
	Name *string `json:"name,omitempty"`
	Expansion *string `json:"expansion,omitempty"`
	Description *string `json:"description,omitempty"`
	Variables interface{} `json:"variables,omitempty"`
	Returns interface{} `json:"returns,omitempty"`
	UpdateFrequency interface{} `json:"update_frequency,omitempty"`
	Global *bool `json:"global,omitempty"`
	ForgeEnabled *bool `json:"forge_enabled,omitempty"`
	// When this revision took effect.
	ValidFrom *time.Time `json:"valid_from,omitempty"`
	// When this revision was superseded or the macro deleted; absent on the current revision.
	ValidTo *time.Time `json:"valid_to,omitempty"`
	// True on the revision that records the macro's deletion.
	Deleted *bool `json:"deleted,omitempty"`
	// Username of whoever wrote this revision, when known.
	UpdatedBy *string `json:"updated_by,omitempty"`
}

// NewOQLMacroRevision instantiates a new OQLMacroRevision object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewOQLMacroRevision() *OQLMacroRevision {
	this := OQLMacroRevision{}
	return &this
}

// NewOQLMacroRevisionWithDefaults instantiates a new OQLMacroRevision object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewOQLMacroRevisionWithDefaults() *OQLMacroRevision {
	this := OQLMacroRevision{}
	return &this
}

// GetId returns the Id field value if set, zero value otherwise.
func (o *OQLMacroRevision) GetId() string {
	if o == nil || IsNil(o.Id) {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLMacroRevision) GetIdOk() (*string, bool) {
	if o == nil || IsNil(o.Id) {
		return nil, false
	}
	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *OQLMacroRevision) HasId() bool {
	if o != nil && !IsNil(o.Id) {
		return true
	}

	return false
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *OQLMacroRevision) SetId(v string) {
	o.Id = &v
}

// GetRevision returns the Revision field value if set, zero value otherwise.
func (o *OQLMacroRevision) GetRevision() int64 {
	if o == nil || IsNil(o.Revision) {
		var ret int64
		return ret
	}
	return *o.Revision
}

// GetRevisionOk returns a tuple with the Revision field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLMacroRevision) GetRevisionOk() (*int64, bool) {
	if o == nil || IsNil(o.Revision) {
		return nil, false
	}
	return o.Revision, true
}

// HasRevision returns a boolean if a field has been set.
func (o *OQLMacroRevision) HasRevision() bool {
	if o != nil && !IsNil(o.Revision) {
		return true
	}

	return false
}

// SetRevision gets a reference to the given int64 and assigns it to the Revision field.
func (o *OQLMacroRevision) SetRevision(v int64) {
	o.Revision = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *OQLMacroRevision) GetName() string {
	if o == nil || IsNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLMacroRevision) GetNameOk() (*string, bool) {
	if o == nil || IsNil(o.Name) {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *OQLMacroRevision) HasName() bool {
	if o != nil && !IsNil(o.Name) {
		return true
	}

	return false
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *OQLMacroRevision) SetName(v string) {
	o.Name = &v
}

// GetExpansion returns the Expansion field value if set, zero value otherwise.
func (o *OQLMacroRevision) GetExpansion() string {
	if o == nil || IsNil(o.Expansion) {
		var ret string
		return ret
	}
	return *o.Expansion
}

// GetExpansionOk returns a tuple with the Expansion field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLMacroRevision) GetExpansionOk() (*string, bool) {
	if o == nil || IsNil(o.Expansion) {
		return nil, false
	}
	return o.Expansion, true
}

// HasExpansion returns a boolean if a field has been set.
func (o *OQLMacroRevision) HasExpansion() bool {
	if o != nil && !IsNil(o.Expansion) {
		return true
	}

	return false
}

// SetExpansion gets a reference to the given string and assigns it to the Expansion field.
func (o *OQLMacroRevision) SetExpansion(v string) {
	o.Expansion = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *OQLMacroRevision) GetDescription() string {
	if o == nil || IsNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLMacroRevision) GetDescriptionOk() (*string, bool) {
	if o == nil || IsNil(o.Description) {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *OQLMacroRevision) HasDescription() bool {
	if o != nil && !IsNil(o.Description) {
		return true
	}

	return false
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *OQLMacroRevision) SetDescription(v string) {
	o.Description = &v
}

// GetVariables returns the Variables field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *OQLMacroRevision) GetVariables() interface{} {
	if o == nil {
		var ret interface{}
		return ret
	}
	return o.Variables
}

// GetVariablesOk returns a tuple with the Variables field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *OQLMacroRevision) GetVariablesOk() (*interface{}, bool) {
	if o == nil || IsNil(o.Variables) {
		return nil, false
	}
	return &o.Variables, true
}

// HasVariables returns a boolean if a field has been set.
func (o *OQLMacroRevision) HasVariables() bool {
	if o != nil && !IsNil(o.Variables) {
		return true
	}

	return false
}

// SetVariables gets a reference to the given interface{} and assigns it to the Variables field.
func (o *OQLMacroRevision) SetVariables(v interface{}) {
	o.Variables = v
}

// GetReturns returns the Returns field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *OQLMacroRevision) GetReturns() interface{} {
	if o == nil {
		var ret interface{}
		return ret
	}
	return o.Returns
}

// GetReturnsOk returns a tuple with the Returns field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *OQLMacroRevision) GetReturnsOk() (*interface{}, bool) {
	if o == nil || IsNil(o.Returns) {
		return nil, false
	}
	return &o.Returns, true
}

// HasReturns returns a boolean if a field has been set.
func (o *OQLMacroRevision) HasReturns() bool {
	if o != nil && !IsNil(o.Returns) {
		return true
	}

	return false
}

// SetReturns gets a reference to the given interface{} and assigns it to the Returns field.
func (o *OQLMacroRevision) SetReturns(v interface{}) {
	o.Returns = v
}

// GetUpdateFrequency returns the UpdateFrequency field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *OQLMacroRevision) GetUpdateFrequency() interface{} {
	if o == nil {
		var ret interface{}
		return ret
	}
	return o.UpdateFrequency
}

// GetUpdateFrequencyOk returns a tuple with the UpdateFrequency field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *OQLMacroRevision) GetUpdateFrequencyOk() (*interface{}, bool) {
	if o == nil || IsNil(o.UpdateFrequency) {
		return nil, false
	}
	return &o.UpdateFrequency, true
}

// HasUpdateFrequency returns a boolean if a field has been set.
func (o *OQLMacroRevision) HasUpdateFrequency() bool {
	if o != nil && !IsNil(o.UpdateFrequency) {
		return true
	}

	return false
}

// SetUpdateFrequency gets a reference to the given interface{} and assigns it to the UpdateFrequency field.
func (o *OQLMacroRevision) SetUpdateFrequency(v interface{}) {
	o.UpdateFrequency = v
}

// GetGlobal returns the Global field value if set, zero value otherwise.
func (o *OQLMacroRevision) GetGlobal() bool {
	if o == nil || IsNil(o.Global) {
		var ret bool
		return ret
	}
	return *o.Global
}

// GetGlobalOk returns a tuple with the Global field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLMacroRevision) GetGlobalOk() (*bool, bool) {
	if o == nil || IsNil(o.Global) {
		return nil, false
	}
	return o.Global, true
}

// HasGlobal returns a boolean if a field has been set.
func (o *OQLMacroRevision) HasGlobal() bool {
	if o != nil && !IsNil(o.Global) {
		return true
	}

	return false
}

// SetGlobal gets a reference to the given bool and assigns it to the Global field.
func (o *OQLMacroRevision) SetGlobal(v bool) {
	o.Global = &v
}

// GetForgeEnabled returns the ForgeEnabled field value if set, zero value otherwise.
func (o *OQLMacroRevision) GetForgeEnabled() bool {
	if o == nil || IsNil(o.ForgeEnabled) {
		var ret bool
		return ret
	}
	return *o.ForgeEnabled
}

// GetForgeEnabledOk returns a tuple with the ForgeEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLMacroRevision) GetForgeEnabledOk() (*bool, bool) {
	if o == nil || IsNil(o.ForgeEnabled) {
		return nil, false
	}
	return o.ForgeEnabled, true
}

// HasForgeEnabled returns a boolean if a field has been set.
func (o *OQLMacroRevision) HasForgeEnabled() bool {
	if o != nil && !IsNil(o.ForgeEnabled) {
		return true
	}

	return false
}

// SetForgeEnabled gets a reference to the given bool and assigns it to the ForgeEnabled field.
func (o *OQLMacroRevision) SetForgeEnabled(v bool) {
	o.ForgeEnabled = &v
}

// GetValidFrom returns the ValidFrom field value if set, zero value otherwise.
func (o *OQLMacroRevision) GetValidFrom() time.Time {
	if o == nil || IsNil(o.ValidFrom) {
		var ret time.Time
		return ret
	}
	return *o.ValidFrom
}

// GetValidFromOk returns a tuple with the ValidFrom field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLMacroRevision) GetValidFromOk() (*time.Time, bool) {
	if o == nil || IsNil(o.ValidFrom) {
		return nil, false
	}
	return o.ValidFrom, true
}

// HasValidFrom returns a boolean if a field has been set.
func (o *OQLMacroRevision) HasValidFrom() bool {
	if o != nil && !IsNil(o.ValidFrom) {
		return true
	}

	return false
}

// SetValidFrom gets a reference to the given time.Time and assigns it to the ValidFrom field.
func (o *OQLMacroRevision) SetValidFrom(v time.Time) {
	o.ValidFrom = &v
}

// GetValidTo returns the ValidTo field value if set, zero value otherwise.
func (o *OQLMacroRevision) GetValidTo() time.Time {
	if o == nil || IsNil(o.ValidTo) {
		var ret time.Time
		return ret
	}
	return *o.ValidTo
}

// GetValidToOk returns a tuple with the ValidTo field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLMacroRevision) GetValidToOk() (*time.Time, bool) {
	if o == nil || IsNil(o.ValidTo) {
		return nil, false
	}
	return o.ValidTo, true
}

// HasValidTo returns a boolean if a field has been set.
func (o *OQLMacroRevision) HasValidTo() bool {
	if o != nil && !IsNil(o.ValidTo) {
		return true
	}

	return false
}

// SetValidTo gets a reference to the given time.Time and assigns it to the ValidTo field.
func (o *OQLMacroRevision) SetValidTo(v time.Time) {
	o.ValidTo = &v
}

// GetDeleted returns the Deleted field value if set, zero value otherwise.
func (o *OQLMacroRevision) GetDeleted() bool {
	if o == nil || IsNil(o.Deleted) {
		var ret bool
		return ret
	}
	return *o.Deleted
}

// GetDeletedOk returns a tuple with the Deleted field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLMacroRevision) GetDeletedOk() (*bool, bool) {
	if o == nil || IsNil(o.Deleted) {
		return nil, false
	}
	return o.Deleted, true
}

// HasDeleted returns a boolean if a field has been set.
func (o *OQLMacroRevision) HasDeleted() bool {
	if o != nil && !IsNil(o.Deleted) {
		return true
	}

	return false
}

// SetDeleted gets a reference to the given bool and assigns it to the Deleted field.
func (o *OQLMacroRevision) SetDeleted(v bool) {
	o.Deleted = &v
}

// GetUpdatedBy returns the UpdatedBy field value if set, zero value otherwise.
func (o *OQLMacroRevision) GetUpdatedBy() string {
	if o == nil || IsNil(o.UpdatedBy) {
		var ret string
		return ret
	}
	return *o.UpdatedBy
}

// GetUpdatedByOk returns a tuple with the UpdatedBy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OQLMacroRevision) GetUpdatedByOk() (*string, bool) {
	if o == nil || IsNil(o.UpdatedBy) {
		return nil, false
	}
	return o.UpdatedBy, true
}

// HasUpdatedBy returns a boolean if a field has been set.
func (o *OQLMacroRevision) HasUpdatedBy() bool {
	if o != nil && !IsNil(o.UpdatedBy) {
		return true
	}

	return false
}

// SetUpdatedBy gets a reference to the given string and assigns it to the UpdatedBy field.
func (o *OQLMacroRevision) SetUpdatedBy(v string) {
	o.UpdatedBy = &v
}

func (o OQLMacroRevision) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o OQLMacroRevision) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Id) {
		toSerialize["id"] = o.Id
	}
	if !IsNil(o.Revision) {
		toSerialize["revision"] = o.Revision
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
	if !IsNil(o.Global) {
		toSerialize["global"] = o.Global
	}
	if !IsNil(o.ForgeEnabled) {
		toSerialize["forge_enabled"] = o.ForgeEnabled
	}
	if !IsNil(o.ValidFrom) {
		toSerialize["valid_from"] = o.ValidFrom
	}
	if !IsNil(o.ValidTo) {
		toSerialize["valid_to"] = o.ValidTo
	}
	if !IsNil(o.Deleted) {
		toSerialize["deleted"] = o.Deleted
	}
	if !IsNil(o.UpdatedBy) {
		toSerialize["updated_by"] = o.UpdatedBy
	}
	return toSerialize, nil
}

type NullableOQLMacroRevision struct {
	value *OQLMacroRevision
	isSet bool
}

func (v NullableOQLMacroRevision) Get() *OQLMacroRevision {
	return v.value
}

func (v *NullableOQLMacroRevision) Set(val *OQLMacroRevision) {
	v.value = val
	v.isSet = true
}

func (v NullableOQLMacroRevision) IsSet() bool {
	return v.isSet
}

func (v *NullableOQLMacroRevision) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableOQLMacroRevision(val *OQLMacroRevision) *NullableOQLMacroRevision {
	return &NullableOQLMacroRevision{value: val, isSet: true}
}

func (v NullableOQLMacroRevision) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableOQLMacroRevision) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


