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

// checks if the ProcessAIConfig type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ProcessAIConfig{}

// ProcessAIConfig One revision of a line's Process AI config.
type ProcessAIConfig struct {
	// Id of the stored config. Absent for a legacy config that has not been saved in the stage-based format yet.
	FrontendConfigId *string `json:"frontend_config_id,omitempty"`
	Line *Line `json:"line,omitempty"`
	// Revision number, starting at 0. Pass it to `set_process_ai_config` for optimistic concurrency.
	Revision *int64 `json:"revision,omitempty"`
	// When this revision became active.
	ValidFrom *time.Time `json:"valid_from,omitempty"`
	// When this revision was superseded. Absent for the current revision.
	ValidTo *time.Time `json:"valid_to,omitempty"`
	// Id of the user who saved this revision.
	UpdatedByUserId *string `json:"updated_by_user_id,omitempty"`
	// Username of the user who saved this revision.
	UpdatedByUsername *string `json:"updated_by_username,omitempty"`
	// The full Process AI configuration document.
	Config map[string]interface{} `json:"config,omitempty"`
}

// NewProcessAIConfig instantiates a new ProcessAIConfig object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewProcessAIConfig() *ProcessAIConfig {
	this := ProcessAIConfig{}
	return &this
}

// NewProcessAIConfigWithDefaults instantiates a new ProcessAIConfig object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewProcessAIConfigWithDefaults() *ProcessAIConfig {
	this := ProcessAIConfig{}
	return &this
}

// GetFrontendConfigId returns the FrontendConfigId field value if set, zero value otherwise.
func (o *ProcessAIConfig) GetFrontendConfigId() string {
	if o == nil || IsNil(o.FrontendConfigId) {
		var ret string
		return ret
	}
	return *o.FrontendConfigId
}

// GetFrontendConfigIdOk returns a tuple with the FrontendConfigId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ProcessAIConfig) GetFrontendConfigIdOk() (*string, bool) {
	if o == nil || IsNil(o.FrontendConfigId) {
		return nil, false
	}
	return o.FrontendConfigId, true
}

// HasFrontendConfigId returns a boolean if a field has been set.
func (o *ProcessAIConfig) HasFrontendConfigId() bool {
	if o != nil && !IsNil(o.FrontendConfigId) {
		return true
	}

	return false
}

// SetFrontendConfigId gets a reference to the given string and assigns it to the FrontendConfigId field.
func (o *ProcessAIConfig) SetFrontendConfigId(v string) {
	o.FrontendConfigId = &v
}

// GetLine returns the Line field value if set, zero value otherwise.
func (o *ProcessAIConfig) GetLine() Line {
	if o == nil || IsNil(o.Line) {
		var ret Line
		return ret
	}
	return *o.Line
}

// GetLineOk returns a tuple with the Line field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ProcessAIConfig) GetLineOk() (*Line, bool) {
	if o == nil || IsNil(o.Line) {
		return nil, false
	}
	return o.Line, true
}

// HasLine returns a boolean if a field has been set.
func (o *ProcessAIConfig) HasLine() bool {
	if o != nil && !IsNil(o.Line) {
		return true
	}

	return false
}

// SetLine gets a reference to the given Line and assigns it to the Line field.
func (o *ProcessAIConfig) SetLine(v Line) {
	o.Line = &v
}

// GetRevision returns the Revision field value if set, zero value otherwise.
func (o *ProcessAIConfig) GetRevision() int64 {
	if o == nil || IsNil(o.Revision) {
		var ret int64
		return ret
	}
	return *o.Revision
}

// GetRevisionOk returns a tuple with the Revision field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ProcessAIConfig) GetRevisionOk() (*int64, bool) {
	if o == nil || IsNil(o.Revision) {
		return nil, false
	}
	return o.Revision, true
}

// HasRevision returns a boolean if a field has been set.
func (o *ProcessAIConfig) HasRevision() bool {
	if o != nil && !IsNil(o.Revision) {
		return true
	}

	return false
}

// SetRevision gets a reference to the given int64 and assigns it to the Revision field.
func (o *ProcessAIConfig) SetRevision(v int64) {
	o.Revision = &v
}

// GetValidFrom returns the ValidFrom field value if set, zero value otherwise.
func (o *ProcessAIConfig) GetValidFrom() time.Time {
	if o == nil || IsNil(o.ValidFrom) {
		var ret time.Time
		return ret
	}
	return *o.ValidFrom
}

// GetValidFromOk returns a tuple with the ValidFrom field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ProcessAIConfig) GetValidFromOk() (*time.Time, bool) {
	if o == nil || IsNil(o.ValidFrom) {
		return nil, false
	}
	return o.ValidFrom, true
}

// HasValidFrom returns a boolean if a field has been set.
func (o *ProcessAIConfig) HasValidFrom() bool {
	if o != nil && !IsNil(o.ValidFrom) {
		return true
	}

	return false
}

// SetValidFrom gets a reference to the given time.Time and assigns it to the ValidFrom field.
func (o *ProcessAIConfig) SetValidFrom(v time.Time) {
	o.ValidFrom = &v
}

// GetValidTo returns the ValidTo field value if set, zero value otherwise.
func (o *ProcessAIConfig) GetValidTo() time.Time {
	if o == nil || IsNil(o.ValidTo) {
		var ret time.Time
		return ret
	}
	return *o.ValidTo
}

// GetValidToOk returns a tuple with the ValidTo field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ProcessAIConfig) GetValidToOk() (*time.Time, bool) {
	if o == nil || IsNil(o.ValidTo) {
		return nil, false
	}
	return o.ValidTo, true
}

// HasValidTo returns a boolean if a field has been set.
func (o *ProcessAIConfig) HasValidTo() bool {
	if o != nil && !IsNil(o.ValidTo) {
		return true
	}

	return false
}

// SetValidTo gets a reference to the given time.Time and assigns it to the ValidTo field.
func (o *ProcessAIConfig) SetValidTo(v time.Time) {
	o.ValidTo = &v
}

// GetUpdatedByUserId returns the UpdatedByUserId field value if set, zero value otherwise.
func (o *ProcessAIConfig) GetUpdatedByUserId() string {
	if o == nil || IsNil(o.UpdatedByUserId) {
		var ret string
		return ret
	}
	return *o.UpdatedByUserId
}

// GetUpdatedByUserIdOk returns a tuple with the UpdatedByUserId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ProcessAIConfig) GetUpdatedByUserIdOk() (*string, bool) {
	if o == nil || IsNil(o.UpdatedByUserId) {
		return nil, false
	}
	return o.UpdatedByUserId, true
}

// HasUpdatedByUserId returns a boolean if a field has been set.
func (o *ProcessAIConfig) HasUpdatedByUserId() bool {
	if o != nil && !IsNil(o.UpdatedByUserId) {
		return true
	}

	return false
}

// SetUpdatedByUserId gets a reference to the given string and assigns it to the UpdatedByUserId field.
func (o *ProcessAIConfig) SetUpdatedByUserId(v string) {
	o.UpdatedByUserId = &v
}

// GetUpdatedByUsername returns the UpdatedByUsername field value if set, zero value otherwise.
func (o *ProcessAIConfig) GetUpdatedByUsername() string {
	if o == nil || IsNil(o.UpdatedByUsername) {
		var ret string
		return ret
	}
	return *o.UpdatedByUsername
}

// GetUpdatedByUsernameOk returns a tuple with the UpdatedByUsername field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ProcessAIConfig) GetUpdatedByUsernameOk() (*string, bool) {
	if o == nil || IsNil(o.UpdatedByUsername) {
		return nil, false
	}
	return o.UpdatedByUsername, true
}

// HasUpdatedByUsername returns a boolean if a field has been set.
func (o *ProcessAIConfig) HasUpdatedByUsername() bool {
	if o != nil && !IsNil(o.UpdatedByUsername) {
		return true
	}

	return false
}

// SetUpdatedByUsername gets a reference to the given string and assigns it to the UpdatedByUsername field.
func (o *ProcessAIConfig) SetUpdatedByUsername(v string) {
	o.UpdatedByUsername = &v
}

// GetConfig returns the Config field value if set, zero value otherwise.
func (o *ProcessAIConfig) GetConfig() map[string]interface{} {
	if o == nil || IsNil(o.Config) {
		var ret map[string]interface{}
		return ret
	}
	return o.Config
}

// GetConfigOk returns a tuple with the Config field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ProcessAIConfig) GetConfigOk() (map[string]interface{}, bool) {
	if o == nil || IsNil(o.Config) {
		return map[string]interface{}{}, false
	}
	return o.Config, true
}

// HasConfig returns a boolean if a field has been set.
func (o *ProcessAIConfig) HasConfig() bool {
	if o != nil && !IsNil(o.Config) {
		return true
	}

	return false
}

// SetConfig gets a reference to the given map[string]interface{} and assigns it to the Config field.
func (o *ProcessAIConfig) SetConfig(v map[string]interface{}) {
	o.Config = v
}

func (o ProcessAIConfig) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ProcessAIConfig) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.FrontendConfigId) {
		toSerialize["frontend_config_id"] = o.FrontendConfigId
	}
	if !IsNil(o.Line) {
		toSerialize["line"] = o.Line
	}
	if !IsNil(o.Revision) {
		toSerialize["revision"] = o.Revision
	}
	if !IsNil(o.ValidFrom) {
		toSerialize["valid_from"] = o.ValidFrom
	}
	if !IsNil(o.ValidTo) {
		toSerialize["valid_to"] = o.ValidTo
	}
	if !IsNil(o.UpdatedByUserId) {
		toSerialize["updated_by_user_id"] = o.UpdatedByUserId
	}
	if !IsNil(o.UpdatedByUsername) {
		toSerialize["updated_by_username"] = o.UpdatedByUsername
	}
	if !IsNil(o.Config) {
		toSerialize["config"] = o.Config
	}
	return toSerialize, nil
}

type NullableProcessAIConfig struct {
	value *ProcessAIConfig
	isSet bool
}

func (v NullableProcessAIConfig) Get() *ProcessAIConfig {
	return v.value
}

func (v *NullableProcessAIConfig) Set(val *ProcessAIConfig) {
	v.value = val
	v.isSet = true
}

func (v NullableProcessAIConfig) IsSet() bool {
	return v.isSet
}

func (v *NullableProcessAIConfig) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableProcessAIConfig(val *ProcessAIConfig) *NullableProcessAIConfig {
	return &NullableProcessAIConfig{value: val, isSet: true}
}

func (v NullableProcessAIConfig) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableProcessAIConfig) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


