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

// checks if the SetAlertRequest type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &SetAlertRequest{}

// SetAlertRequest Create (omit `id`) or update (with `id`; omitted fields are kept) a threshold alert. `lines` and `subscriptions` only add. 
type SetAlertRequest struct {
	Id *string `json:"id,omitempty"`
	Kind *AlertKind `json:"kind,omitempty"`
	Name *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	Active *bool `json:"active,omitempty"`
	Category *StateCategory `json:"category,omitempty"`
	// State-duration alerts only. Narrows the alert to one state reason; \"\" clears it.
	ReasonName *string `json:"reason_name,omitempty"`
	MetricGroup *MetricGroup `json:"metric_group,omitempty"`
	Bound *AlertBound `json:"bound,omitempty"`
	Scale *float64 `json:"scale,omitempty"`
	Offset *float64 `json:"offset,omitempty"`
	DurationSeconds *int32 `json:"duration_seconds,omitempty"`
	Lines []Line `json:"lines,omitempty"`
	Subscriptions *SetAlertRequestSubscriptions `json:"subscriptions,omitempty"`
}

// NewSetAlertRequest instantiates a new SetAlertRequest object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewSetAlertRequest() *SetAlertRequest {
	this := SetAlertRequest{}
	var active bool = true
	this.Active = &active
	var scale float64 = 1
	this.Scale = &scale
	var offset float64 = 0
	this.Offset = &offset
	return &this
}

// NewSetAlertRequestWithDefaults instantiates a new SetAlertRequest object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewSetAlertRequestWithDefaults() *SetAlertRequest {
	this := SetAlertRequest{}
	var active bool = true
	this.Active = &active
	var scale float64 = 1
	this.Scale = &scale
	var offset float64 = 0
	this.Offset = &offset
	return &this
}

// GetId returns the Id field value if set, zero value otherwise.
func (o *SetAlertRequest) GetId() string {
	if o == nil || IsNil(o.Id) {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetAlertRequest) GetIdOk() (*string, bool) {
	if o == nil || IsNil(o.Id) {
		return nil, false
	}
	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *SetAlertRequest) HasId() bool {
	if o != nil && !IsNil(o.Id) {
		return true
	}

	return false
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *SetAlertRequest) SetId(v string) {
	o.Id = &v
}

// GetKind returns the Kind field value if set, zero value otherwise.
func (o *SetAlertRequest) GetKind() AlertKind {
	if o == nil || IsNil(o.Kind) {
		var ret AlertKind
		return ret
	}
	return *o.Kind
}

// GetKindOk returns a tuple with the Kind field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetAlertRequest) GetKindOk() (*AlertKind, bool) {
	if o == nil || IsNil(o.Kind) {
		return nil, false
	}
	return o.Kind, true
}

// HasKind returns a boolean if a field has been set.
func (o *SetAlertRequest) HasKind() bool {
	if o != nil && !IsNil(o.Kind) {
		return true
	}

	return false
}

// SetKind gets a reference to the given AlertKind and assigns it to the Kind field.
func (o *SetAlertRequest) SetKind(v AlertKind) {
	o.Kind = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *SetAlertRequest) GetName() string {
	if o == nil || IsNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetAlertRequest) GetNameOk() (*string, bool) {
	if o == nil || IsNil(o.Name) {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *SetAlertRequest) HasName() bool {
	if o != nil && !IsNil(o.Name) {
		return true
	}

	return false
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *SetAlertRequest) SetName(v string) {
	o.Name = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *SetAlertRequest) GetDescription() string {
	if o == nil || IsNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetAlertRequest) GetDescriptionOk() (*string, bool) {
	if o == nil || IsNil(o.Description) {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *SetAlertRequest) HasDescription() bool {
	if o != nil && !IsNil(o.Description) {
		return true
	}

	return false
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *SetAlertRequest) SetDescription(v string) {
	o.Description = &v
}

// GetActive returns the Active field value if set, zero value otherwise.
func (o *SetAlertRequest) GetActive() bool {
	if o == nil || IsNil(o.Active) {
		var ret bool
		return ret
	}
	return *o.Active
}

// GetActiveOk returns a tuple with the Active field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetAlertRequest) GetActiveOk() (*bool, bool) {
	if o == nil || IsNil(o.Active) {
		return nil, false
	}
	return o.Active, true
}

// HasActive returns a boolean if a field has been set.
func (o *SetAlertRequest) HasActive() bool {
	if o != nil && !IsNil(o.Active) {
		return true
	}

	return false
}

// SetActive gets a reference to the given bool and assigns it to the Active field.
func (o *SetAlertRequest) SetActive(v bool) {
	o.Active = &v
}

// GetCategory returns the Category field value if set, zero value otherwise.
func (o *SetAlertRequest) GetCategory() StateCategory {
	if o == nil || IsNil(o.Category) {
		var ret StateCategory
		return ret
	}
	return *o.Category
}

// GetCategoryOk returns a tuple with the Category field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetAlertRequest) GetCategoryOk() (*StateCategory, bool) {
	if o == nil || IsNil(o.Category) {
		return nil, false
	}
	return o.Category, true
}

// HasCategory returns a boolean if a field has been set.
func (o *SetAlertRequest) HasCategory() bool {
	if o != nil && !IsNil(o.Category) {
		return true
	}

	return false
}

// SetCategory gets a reference to the given StateCategory and assigns it to the Category field.
func (o *SetAlertRequest) SetCategory(v StateCategory) {
	o.Category = &v
}

// GetReasonName returns the ReasonName field value if set, zero value otherwise.
func (o *SetAlertRequest) GetReasonName() string {
	if o == nil || IsNil(o.ReasonName) {
		var ret string
		return ret
	}
	return *o.ReasonName
}

// GetReasonNameOk returns a tuple with the ReasonName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetAlertRequest) GetReasonNameOk() (*string, bool) {
	if o == nil || IsNil(o.ReasonName) {
		return nil, false
	}
	return o.ReasonName, true
}

// HasReasonName returns a boolean if a field has been set.
func (o *SetAlertRequest) HasReasonName() bool {
	if o != nil && !IsNil(o.ReasonName) {
		return true
	}

	return false
}

// SetReasonName gets a reference to the given string and assigns it to the ReasonName field.
func (o *SetAlertRequest) SetReasonName(v string) {
	o.ReasonName = &v
}

// GetMetricGroup returns the MetricGroup field value if set, zero value otherwise.
func (o *SetAlertRequest) GetMetricGroup() MetricGroup {
	if o == nil || IsNil(o.MetricGroup) {
		var ret MetricGroup
		return ret
	}
	return *o.MetricGroup
}

// GetMetricGroupOk returns a tuple with the MetricGroup field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetAlertRequest) GetMetricGroupOk() (*MetricGroup, bool) {
	if o == nil || IsNil(o.MetricGroup) {
		return nil, false
	}
	return o.MetricGroup, true
}

// HasMetricGroup returns a boolean if a field has been set.
func (o *SetAlertRequest) HasMetricGroup() bool {
	if o != nil && !IsNil(o.MetricGroup) {
		return true
	}

	return false
}

// SetMetricGroup gets a reference to the given MetricGroup and assigns it to the MetricGroup field.
func (o *SetAlertRequest) SetMetricGroup(v MetricGroup) {
	o.MetricGroup = &v
}

// GetBound returns the Bound field value if set, zero value otherwise.
func (o *SetAlertRequest) GetBound() AlertBound {
	if o == nil || IsNil(o.Bound) {
		var ret AlertBound
		return ret
	}
	return *o.Bound
}

// GetBoundOk returns a tuple with the Bound field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetAlertRequest) GetBoundOk() (*AlertBound, bool) {
	if o == nil || IsNil(o.Bound) {
		return nil, false
	}
	return o.Bound, true
}

// HasBound returns a boolean if a field has been set.
func (o *SetAlertRequest) HasBound() bool {
	if o != nil && !IsNil(o.Bound) {
		return true
	}

	return false
}

// SetBound gets a reference to the given AlertBound and assigns it to the Bound field.
func (o *SetAlertRequest) SetBound(v AlertBound) {
	o.Bound = &v
}

// GetScale returns the Scale field value if set, zero value otherwise.
func (o *SetAlertRequest) GetScale() float64 {
	if o == nil || IsNil(o.Scale) {
		var ret float64
		return ret
	}
	return *o.Scale
}

// GetScaleOk returns a tuple with the Scale field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetAlertRequest) GetScaleOk() (*float64, bool) {
	if o == nil || IsNil(o.Scale) {
		return nil, false
	}
	return o.Scale, true
}

// HasScale returns a boolean if a field has been set.
func (o *SetAlertRequest) HasScale() bool {
	if o != nil && !IsNil(o.Scale) {
		return true
	}

	return false
}

// SetScale gets a reference to the given float64 and assigns it to the Scale field.
func (o *SetAlertRequest) SetScale(v float64) {
	o.Scale = &v
}

// GetOffset returns the Offset field value if set, zero value otherwise.
func (o *SetAlertRequest) GetOffset() float64 {
	if o == nil || IsNil(o.Offset) {
		var ret float64
		return ret
	}
	return *o.Offset
}

// GetOffsetOk returns a tuple with the Offset field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetAlertRequest) GetOffsetOk() (*float64, bool) {
	if o == nil || IsNil(o.Offset) {
		return nil, false
	}
	return o.Offset, true
}

// HasOffset returns a boolean if a field has been set.
func (o *SetAlertRequest) HasOffset() bool {
	if o != nil && !IsNil(o.Offset) {
		return true
	}

	return false
}

// SetOffset gets a reference to the given float64 and assigns it to the Offset field.
func (o *SetAlertRequest) SetOffset(v float64) {
	o.Offset = &v
}

// GetDurationSeconds returns the DurationSeconds field value if set, zero value otherwise.
func (o *SetAlertRequest) GetDurationSeconds() int32 {
	if o == nil || IsNil(o.DurationSeconds) {
		var ret int32
		return ret
	}
	return *o.DurationSeconds
}

// GetDurationSecondsOk returns a tuple with the DurationSeconds field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetAlertRequest) GetDurationSecondsOk() (*int32, bool) {
	if o == nil || IsNil(o.DurationSeconds) {
		return nil, false
	}
	return o.DurationSeconds, true
}

// HasDurationSeconds returns a boolean if a field has been set.
func (o *SetAlertRequest) HasDurationSeconds() bool {
	if o != nil && !IsNil(o.DurationSeconds) {
		return true
	}

	return false
}

// SetDurationSeconds gets a reference to the given int32 and assigns it to the DurationSeconds field.
func (o *SetAlertRequest) SetDurationSeconds(v int32) {
	o.DurationSeconds = &v
}

// GetLines returns the Lines field value if set, zero value otherwise.
func (o *SetAlertRequest) GetLines() []Line {
	if o == nil || IsNil(o.Lines) {
		var ret []Line
		return ret
	}
	return o.Lines
}

// GetLinesOk returns a tuple with the Lines field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetAlertRequest) GetLinesOk() ([]Line, bool) {
	if o == nil || IsNil(o.Lines) {
		return nil, false
	}
	return o.Lines, true
}

// HasLines returns a boolean if a field has been set.
func (o *SetAlertRequest) HasLines() bool {
	if o != nil && !IsNil(o.Lines) {
		return true
	}

	return false
}

// SetLines gets a reference to the given []Line and assigns it to the Lines field.
func (o *SetAlertRequest) SetLines(v []Line) {
	o.Lines = v
}

// GetSubscriptions returns the Subscriptions field value if set, zero value otherwise.
func (o *SetAlertRequest) GetSubscriptions() SetAlertRequestSubscriptions {
	if o == nil || IsNil(o.Subscriptions) {
		var ret SetAlertRequestSubscriptions
		return ret
	}
	return *o.Subscriptions
}

// GetSubscriptionsOk returns a tuple with the Subscriptions field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetAlertRequest) GetSubscriptionsOk() (*SetAlertRequestSubscriptions, bool) {
	if o == nil || IsNil(o.Subscriptions) {
		return nil, false
	}
	return o.Subscriptions, true
}

// HasSubscriptions returns a boolean if a field has been set.
func (o *SetAlertRequest) HasSubscriptions() bool {
	if o != nil && !IsNil(o.Subscriptions) {
		return true
	}

	return false
}

// SetSubscriptions gets a reference to the given SetAlertRequestSubscriptions and assigns it to the Subscriptions field.
func (o *SetAlertRequest) SetSubscriptions(v SetAlertRequestSubscriptions) {
	o.Subscriptions = &v
}

func (o SetAlertRequest) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SetAlertRequest) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Id) {
		toSerialize["id"] = o.Id
	}
	if !IsNil(o.Kind) {
		toSerialize["kind"] = o.Kind
	}
	if !IsNil(o.Name) {
		toSerialize["name"] = o.Name
	}
	if !IsNil(o.Description) {
		toSerialize["description"] = o.Description
	}
	if !IsNil(o.Active) {
		toSerialize["active"] = o.Active
	}
	if !IsNil(o.Category) {
		toSerialize["category"] = o.Category
	}
	if !IsNil(o.ReasonName) {
		toSerialize["reason_name"] = o.ReasonName
	}
	if !IsNil(o.MetricGroup) {
		toSerialize["metric_group"] = o.MetricGroup
	}
	if !IsNil(o.Bound) {
		toSerialize["bound"] = o.Bound
	}
	if !IsNil(o.Scale) {
		toSerialize["scale"] = o.Scale
	}
	if !IsNil(o.Offset) {
		toSerialize["offset"] = o.Offset
	}
	if !IsNil(o.DurationSeconds) {
		toSerialize["duration_seconds"] = o.DurationSeconds
	}
	if !IsNil(o.Lines) {
		toSerialize["lines"] = o.Lines
	}
	if !IsNil(o.Subscriptions) {
		toSerialize["subscriptions"] = o.Subscriptions
	}
	return toSerialize, nil
}

type NullableSetAlertRequest struct {
	value *SetAlertRequest
	isSet bool
}

func (v NullableSetAlertRequest) Get() *SetAlertRequest {
	return v.value
}

func (v *NullableSetAlertRequest) Set(val *SetAlertRequest) {
	v.value = val
	v.isSet = true
}

func (v NullableSetAlertRequest) IsSet() bool {
	return v.isSet
}

func (v *NullableSetAlertRequest) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableSetAlertRequest(val *SetAlertRequest) *NullableSetAlertRequest {
	return &NullableSetAlertRequest{value: val, isSet: true}
}

func (v NullableSetAlertRequest) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableSetAlertRequest) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


