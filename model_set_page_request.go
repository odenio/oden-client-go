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

// checks if the SetPageRequest type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &SetPageRequest{}

// SetPageRequest Create (omit `id`; `name` and `url_slug` required) or save a new revision (with `id`) of a page. On update, omitted fields are preserved, but `components`, when sent, replaces the whole component tree. 
type SetPageRequest struct {
	Id *string `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
	// Send an empty string to clear.
	Description *string `json:"description,omitempty"`
	// The page's URL path segment, unique within your organization.
	UrlSlug *string `json:"url_slug,omitempty"`
	Enabled *bool `json:"enabled,omitempty"`
	// Replaces the page's labels. Send an empty list to clear.
	Labels []SetPageRequestLabelsInner `json:"labels,omitempty"`
	// Page variables (a JSON object). Replaces the current value.
	Variables interface{} `json:"variables,omitempty"`
	// Page-level settings (a JSON object). Replaces the current value.
	Config interface{} `json:"config,omitempty"`
	// The whole component tree. Omit to keep the current tree.
	Components []SetPageRequestComponentsInner `json:"components,omitempty"`
	// Save as an unpublished draft (update only).
	AsDraft *bool `json:"as_draft,omitempty"`
	// Refuse the write with 409 unless the page's latest revision is this number (update only).
	ExpectedRevision *int64 `json:"expected_revision,omitempty"`
}

// NewSetPageRequest instantiates a new SetPageRequest object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewSetPageRequest() *SetPageRequest {
	this := SetPageRequest{}
	var enabled bool = true
	this.Enabled = &enabled
	var asDraft bool = false
	this.AsDraft = &asDraft
	return &this
}

// NewSetPageRequestWithDefaults instantiates a new SetPageRequest object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewSetPageRequestWithDefaults() *SetPageRequest {
	this := SetPageRequest{}
	var enabled bool = true
	this.Enabled = &enabled
	var asDraft bool = false
	this.AsDraft = &asDraft
	return &this
}

// GetId returns the Id field value if set, zero value otherwise.
func (o *SetPageRequest) GetId() string {
	if o == nil || IsNil(o.Id) {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetPageRequest) GetIdOk() (*string, bool) {
	if o == nil || IsNil(o.Id) {
		return nil, false
	}
	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *SetPageRequest) HasId() bool {
	if o != nil && !IsNil(o.Id) {
		return true
	}

	return false
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *SetPageRequest) SetId(v string) {
	o.Id = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *SetPageRequest) GetName() string {
	if o == nil || IsNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetPageRequest) GetNameOk() (*string, bool) {
	if o == nil || IsNil(o.Name) {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *SetPageRequest) HasName() bool {
	if o != nil && !IsNil(o.Name) {
		return true
	}

	return false
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *SetPageRequest) SetName(v string) {
	o.Name = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *SetPageRequest) GetDescription() string {
	if o == nil || IsNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetPageRequest) GetDescriptionOk() (*string, bool) {
	if o == nil || IsNil(o.Description) {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *SetPageRequest) HasDescription() bool {
	if o != nil && !IsNil(o.Description) {
		return true
	}

	return false
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *SetPageRequest) SetDescription(v string) {
	o.Description = &v
}

// GetUrlSlug returns the UrlSlug field value if set, zero value otherwise.
func (o *SetPageRequest) GetUrlSlug() string {
	if o == nil || IsNil(o.UrlSlug) {
		var ret string
		return ret
	}
	return *o.UrlSlug
}

// GetUrlSlugOk returns a tuple with the UrlSlug field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetPageRequest) GetUrlSlugOk() (*string, bool) {
	if o == nil || IsNil(o.UrlSlug) {
		return nil, false
	}
	return o.UrlSlug, true
}

// HasUrlSlug returns a boolean if a field has been set.
func (o *SetPageRequest) HasUrlSlug() bool {
	if o != nil && !IsNil(o.UrlSlug) {
		return true
	}

	return false
}

// SetUrlSlug gets a reference to the given string and assigns it to the UrlSlug field.
func (o *SetPageRequest) SetUrlSlug(v string) {
	o.UrlSlug = &v
}

// GetEnabled returns the Enabled field value if set, zero value otherwise.
func (o *SetPageRequest) GetEnabled() bool {
	if o == nil || IsNil(o.Enabled) {
		var ret bool
		return ret
	}
	return *o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetPageRequest) GetEnabledOk() (*bool, bool) {
	if o == nil || IsNil(o.Enabled) {
		return nil, false
	}
	return o.Enabled, true
}

// HasEnabled returns a boolean if a field has been set.
func (o *SetPageRequest) HasEnabled() bool {
	if o != nil && !IsNil(o.Enabled) {
		return true
	}

	return false
}

// SetEnabled gets a reference to the given bool and assigns it to the Enabled field.
func (o *SetPageRequest) SetEnabled(v bool) {
	o.Enabled = &v
}

// GetLabels returns the Labels field value if set, zero value otherwise.
func (o *SetPageRequest) GetLabels() []SetPageRequestLabelsInner {
	if o == nil || IsNil(o.Labels) {
		var ret []SetPageRequestLabelsInner
		return ret
	}
	return o.Labels
}

// GetLabelsOk returns a tuple with the Labels field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetPageRequest) GetLabelsOk() ([]SetPageRequestLabelsInner, bool) {
	if o == nil || IsNil(o.Labels) {
		return nil, false
	}
	return o.Labels, true
}

// HasLabels returns a boolean if a field has been set.
func (o *SetPageRequest) HasLabels() bool {
	if o != nil && !IsNil(o.Labels) {
		return true
	}

	return false
}

// SetLabels gets a reference to the given []SetPageRequestLabelsInner and assigns it to the Labels field.
func (o *SetPageRequest) SetLabels(v []SetPageRequestLabelsInner) {
	o.Labels = v
}

// GetVariables returns the Variables field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *SetPageRequest) GetVariables() interface{} {
	if o == nil {
		var ret interface{}
		return ret
	}
	return o.Variables
}

// GetVariablesOk returns a tuple with the Variables field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *SetPageRequest) GetVariablesOk() (*interface{}, bool) {
	if o == nil || IsNil(o.Variables) {
		return nil, false
	}
	return &o.Variables, true
}

// HasVariables returns a boolean if a field has been set.
func (o *SetPageRequest) HasVariables() bool {
	if o != nil && !IsNil(o.Variables) {
		return true
	}

	return false
}

// SetVariables gets a reference to the given interface{} and assigns it to the Variables field.
func (o *SetPageRequest) SetVariables(v interface{}) {
	o.Variables = v
}

// GetConfig returns the Config field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *SetPageRequest) GetConfig() interface{} {
	if o == nil {
		var ret interface{}
		return ret
	}
	return o.Config
}

// GetConfigOk returns a tuple with the Config field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *SetPageRequest) GetConfigOk() (*interface{}, bool) {
	if o == nil || IsNil(o.Config) {
		return nil, false
	}
	return &o.Config, true
}

// HasConfig returns a boolean if a field has been set.
func (o *SetPageRequest) HasConfig() bool {
	if o != nil && !IsNil(o.Config) {
		return true
	}

	return false
}

// SetConfig gets a reference to the given interface{} and assigns it to the Config field.
func (o *SetPageRequest) SetConfig(v interface{}) {
	o.Config = v
}

// GetComponents returns the Components field value if set, zero value otherwise.
func (o *SetPageRequest) GetComponents() []SetPageRequestComponentsInner {
	if o == nil || IsNil(o.Components) {
		var ret []SetPageRequestComponentsInner
		return ret
	}
	return o.Components
}

// GetComponentsOk returns a tuple with the Components field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetPageRequest) GetComponentsOk() ([]SetPageRequestComponentsInner, bool) {
	if o == nil || IsNil(o.Components) {
		return nil, false
	}
	return o.Components, true
}

// HasComponents returns a boolean if a field has been set.
func (o *SetPageRequest) HasComponents() bool {
	if o != nil && !IsNil(o.Components) {
		return true
	}

	return false
}

// SetComponents gets a reference to the given []SetPageRequestComponentsInner and assigns it to the Components field.
func (o *SetPageRequest) SetComponents(v []SetPageRequestComponentsInner) {
	o.Components = v
}

// GetAsDraft returns the AsDraft field value if set, zero value otherwise.
func (o *SetPageRequest) GetAsDraft() bool {
	if o == nil || IsNil(o.AsDraft) {
		var ret bool
		return ret
	}
	return *o.AsDraft
}

// GetAsDraftOk returns a tuple with the AsDraft field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetPageRequest) GetAsDraftOk() (*bool, bool) {
	if o == nil || IsNil(o.AsDraft) {
		return nil, false
	}
	return o.AsDraft, true
}

// HasAsDraft returns a boolean if a field has been set.
func (o *SetPageRequest) HasAsDraft() bool {
	if o != nil && !IsNil(o.AsDraft) {
		return true
	}

	return false
}

// SetAsDraft gets a reference to the given bool and assigns it to the AsDraft field.
func (o *SetPageRequest) SetAsDraft(v bool) {
	o.AsDraft = &v
}

// GetExpectedRevision returns the ExpectedRevision field value if set, zero value otherwise.
func (o *SetPageRequest) GetExpectedRevision() int64 {
	if o == nil || IsNil(o.ExpectedRevision) {
		var ret int64
		return ret
	}
	return *o.ExpectedRevision
}

// GetExpectedRevisionOk returns a tuple with the ExpectedRevision field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetPageRequest) GetExpectedRevisionOk() (*int64, bool) {
	if o == nil || IsNil(o.ExpectedRevision) {
		return nil, false
	}
	return o.ExpectedRevision, true
}

// HasExpectedRevision returns a boolean if a field has been set.
func (o *SetPageRequest) HasExpectedRevision() bool {
	if o != nil && !IsNil(o.ExpectedRevision) {
		return true
	}

	return false
}

// SetExpectedRevision gets a reference to the given int64 and assigns it to the ExpectedRevision field.
func (o *SetPageRequest) SetExpectedRevision(v int64) {
	o.ExpectedRevision = &v
}

func (o SetPageRequest) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SetPageRequest) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Id) {
		toSerialize["id"] = o.Id
	}
	if !IsNil(o.Name) {
		toSerialize["name"] = o.Name
	}
	if !IsNil(o.Description) {
		toSerialize["description"] = o.Description
	}
	if !IsNil(o.UrlSlug) {
		toSerialize["url_slug"] = o.UrlSlug
	}
	if !IsNil(o.Enabled) {
		toSerialize["enabled"] = o.Enabled
	}
	if !IsNil(o.Labels) {
		toSerialize["labels"] = o.Labels
	}
	if o.Variables != nil {
		toSerialize["variables"] = o.Variables
	}
	if o.Config != nil {
		toSerialize["config"] = o.Config
	}
	if !IsNil(o.Components) {
		toSerialize["components"] = o.Components
	}
	if !IsNil(o.AsDraft) {
		toSerialize["as_draft"] = o.AsDraft
	}
	if !IsNil(o.ExpectedRevision) {
		toSerialize["expected_revision"] = o.ExpectedRevision
	}
	return toSerialize, nil
}

type NullableSetPageRequest struct {
	value *SetPageRequest
	isSet bool
}

func (v NullableSetPageRequest) Get() *SetPageRequest {
	return v.value
}

func (v *NullableSetPageRequest) Set(val *SetPageRequest) {
	v.value = val
	v.isSet = true
}

func (v NullableSetPageRequest) IsSet() bool {
	return v.isSet
}

func (v *NullableSetPageRequest) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableSetPageRequest(val *SetPageRequest) *NullableSetPageRequest {
	return &NullableSetPageRequest{value: val, isSet: true}
}

func (v NullableSetPageRequest) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableSetPageRequest) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


