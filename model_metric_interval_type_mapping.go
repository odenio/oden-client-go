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

// checks if the MetricIntervalTypeMapping type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &MetricIntervalTypeMapping{}

// MetricIntervalTypeMapping A metric that feeds a custom interval type on its line.
type MetricIntervalTypeMapping struct {
	MetricId *string `json:"metric_id,omitempty"`
	MetricName *string `json:"metric_name,omitempty"`
	Line *Line `json:"line,omitempty"`
	IntervalType *IntervalType `json:"interval_type,omitempty"`
	WorkflowType *IntervalTypeWorkflowType `json:"workflow_type,omitempty"`
}

// NewMetricIntervalTypeMapping instantiates a new MetricIntervalTypeMapping object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewMetricIntervalTypeMapping() *MetricIntervalTypeMapping {
	this := MetricIntervalTypeMapping{}
	return &this
}

// NewMetricIntervalTypeMappingWithDefaults instantiates a new MetricIntervalTypeMapping object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewMetricIntervalTypeMappingWithDefaults() *MetricIntervalTypeMapping {
	this := MetricIntervalTypeMapping{}
	return &this
}

// GetMetricId returns the MetricId field value if set, zero value otherwise.
func (o *MetricIntervalTypeMapping) GetMetricId() string {
	if o == nil || IsNil(o.MetricId) {
		var ret string
		return ret
	}
	return *o.MetricId
}

// GetMetricIdOk returns a tuple with the MetricId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MetricIntervalTypeMapping) GetMetricIdOk() (*string, bool) {
	if o == nil || IsNil(o.MetricId) {
		return nil, false
	}
	return o.MetricId, true
}

// HasMetricId returns a boolean if a field has been set.
func (o *MetricIntervalTypeMapping) HasMetricId() bool {
	if o != nil && !IsNil(o.MetricId) {
		return true
	}

	return false
}

// SetMetricId gets a reference to the given string and assigns it to the MetricId field.
func (o *MetricIntervalTypeMapping) SetMetricId(v string) {
	o.MetricId = &v
}

// GetMetricName returns the MetricName field value if set, zero value otherwise.
func (o *MetricIntervalTypeMapping) GetMetricName() string {
	if o == nil || IsNil(o.MetricName) {
		var ret string
		return ret
	}
	return *o.MetricName
}

// GetMetricNameOk returns a tuple with the MetricName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MetricIntervalTypeMapping) GetMetricNameOk() (*string, bool) {
	if o == nil || IsNil(o.MetricName) {
		return nil, false
	}
	return o.MetricName, true
}

// HasMetricName returns a boolean if a field has been set.
func (o *MetricIntervalTypeMapping) HasMetricName() bool {
	if o != nil && !IsNil(o.MetricName) {
		return true
	}

	return false
}

// SetMetricName gets a reference to the given string and assigns it to the MetricName field.
func (o *MetricIntervalTypeMapping) SetMetricName(v string) {
	o.MetricName = &v
}

// GetLine returns the Line field value if set, zero value otherwise.
func (o *MetricIntervalTypeMapping) GetLine() Line {
	if o == nil || IsNil(o.Line) {
		var ret Line
		return ret
	}
	return *o.Line
}

// GetLineOk returns a tuple with the Line field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MetricIntervalTypeMapping) GetLineOk() (*Line, bool) {
	if o == nil || IsNil(o.Line) {
		return nil, false
	}
	return o.Line, true
}

// HasLine returns a boolean if a field has been set.
func (o *MetricIntervalTypeMapping) HasLine() bool {
	if o != nil && !IsNil(o.Line) {
		return true
	}

	return false
}

// SetLine gets a reference to the given Line and assigns it to the Line field.
func (o *MetricIntervalTypeMapping) SetLine(v Line) {
	o.Line = &v
}

// GetIntervalType returns the IntervalType field value if set, zero value otherwise.
func (o *MetricIntervalTypeMapping) GetIntervalType() IntervalType {
	if o == nil || IsNil(o.IntervalType) {
		var ret IntervalType
		return ret
	}
	return *o.IntervalType
}

// GetIntervalTypeOk returns a tuple with the IntervalType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MetricIntervalTypeMapping) GetIntervalTypeOk() (*IntervalType, bool) {
	if o == nil || IsNil(o.IntervalType) {
		return nil, false
	}
	return o.IntervalType, true
}

// HasIntervalType returns a boolean if a field has been set.
func (o *MetricIntervalTypeMapping) HasIntervalType() bool {
	if o != nil && !IsNil(o.IntervalType) {
		return true
	}

	return false
}

// SetIntervalType gets a reference to the given IntervalType and assigns it to the IntervalType field.
func (o *MetricIntervalTypeMapping) SetIntervalType(v IntervalType) {
	o.IntervalType = &v
}

// GetWorkflowType returns the WorkflowType field value if set, zero value otherwise.
func (o *MetricIntervalTypeMapping) GetWorkflowType() IntervalTypeWorkflowType {
	if o == nil || IsNil(o.WorkflowType) {
		var ret IntervalTypeWorkflowType
		return ret
	}
	return *o.WorkflowType
}

// GetWorkflowTypeOk returns a tuple with the WorkflowType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MetricIntervalTypeMapping) GetWorkflowTypeOk() (*IntervalTypeWorkflowType, bool) {
	if o == nil || IsNil(o.WorkflowType) {
		return nil, false
	}
	return o.WorkflowType, true
}

// HasWorkflowType returns a boolean if a field has been set.
func (o *MetricIntervalTypeMapping) HasWorkflowType() bool {
	if o != nil && !IsNil(o.WorkflowType) {
		return true
	}

	return false
}

// SetWorkflowType gets a reference to the given IntervalTypeWorkflowType and assigns it to the WorkflowType field.
func (o *MetricIntervalTypeMapping) SetWorkflowType(v IntervalTypeWorkflowType) {
	o.WorkflowType = &v
}

func (o MetricIntervalTypeMapping) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o MetricIntervalTypeMapping) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.MetricId) {
		toSerialize["metric_id"] = o.MetricId
	}
	if !IsNil(o.MetricName) {
		toSerialize["metric_name"] = o.MetricName
	}
	if !IsNil(o.Line) {
		toSerialize["line"] = o.Line
	}
	if !IsNil(o.IntervalType) {
		toSerialize["interval_type"] = o.IntervalType
	}
	if !IsNil(o.WorkflowType) {
		toSerialize["workflow_type"] = o.WorkflowType
	}
	return toSerialize, nil
}

type NullableMetricIntervalTypeMapping struct {
	value *MetricIntervalTypeMapping
	isSet bool
}

func (v NullableMetricIntervalTypeMapping) Get() *MetricIntervalTypeMapping {
	return v.value
}

func (v *NullableMetricIntervalTypeMapping) Set(val *MetricIntervalTypeMapping) {
	v.value = val
	v.isSet = true
}

func (v NullableMetricIntervalTypeMapping) IsSet() bool {
	return v.isSet
}

func (v *NullableMetricIntervalTypeMapping) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableMetricIntervalTypeMapping(val *MetricIntervalTypeMapping) *NullableMetricIntervalTypeMapping {
	return &NullableMetricIntervalTypeMapping{value: val, isSet: true}
}

func (v NullableMetricIntervalTypeMapping) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableMetricIntervalTypeMapping) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


