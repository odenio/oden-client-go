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

// checks if the Shift type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &Shift{}

// Shift A shift, a named block of time inside a shift group. In a `set_shift_group` request an entry matches an existing shift of the group by `id`, else by `name`, and a match keeps the fields you omit. A new shift needs `name`, `start_hour` and `length_minutes`. 
type Shift struct {
	Id *int32 `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	// Hour of day the shift starts, in the factory's timezone.
	StartHour *int32 `json:"start_hour,omitempty"`
	// Minute of the hour the shift starts. Defaults to 0 for a new shift.
	StartMinute *int32 `json:"start_minute,omitempty"`
	// Duration of the shift in minutes.
	LengthMinutes *int32 `json:"length_minutes,omitempty"`
	// Whether this is the first shift of the day. At most one per group; defaults to false for a new shift.
	FirstShift *bool `json:"first_shift,omitempty"`
}

// NewShift instantiates a new Shift object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewShift() *Shift {
	this := Shift{}
	return &this
}

// NewShiftWithDefaults instantiates a new Shift object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewShiftWithDefaults() *Shift {
	this := Shift{}
	return &this
}

// GetId returns the Id field value if set, zero value otherwise.
func (o *Shift) GetId() int32 {
	if o == nil || IsNil(o.Id) {
		var ret int32
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Shift) GetIdOk() (*int32, bool) {
	if o == nil || IsNil(o.Id) {
		return nil, false
	}
	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *Shift) HasId() bool {
	if o != nil && !IsNil(o.Id) {
		return true
	}

	return false
}

// SetId gets a reference to the given int32 and assigns it to the Id field.
func (o *Shift) SetId(v int32) {
	o.Id = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *Shift) GetName() string {
	if o == nil || IsNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Shift) GetNameOk() (*string, bool) {
	if o == nil || IsNil(o.Name) {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *Shift) HasName() bool {
	if o != nil && !IsNil(o.Name) {
		return true
	}

	return false
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *Shift) SetName(v string) {
	o.Name = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *Shift) GetDescription() string {
	if o == nil || IsNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Shift) GetDescriptionOk() (*string, bool) {
	if o == nil || IsNil(o.Description) {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *Shift) HasDescription() bool {
	if o != nil && !IsNil(o.Description) {
		return true
	}

	return false
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *Shift) SetDescription(v string) {
	o.Description = &v
}

// GetStartHour returns the StartHour field value if set, zero value otherwise.
func (o *Shift) GetStartHour() int32 {
	if o == nil || IsNil(o.StartHour) {
		var ret int32
		return ret
	}
	return *o.StartHour
}

// GetStartHourOk returns a tuple with the StartHour field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Shift) GetStartHourOk() (*int32, bool) {
	if o == nil || IsNil(o.StartHour) {
		return nil, false
	}
	return o.StartHour, true
}

// HasStartHour returns a boolean if a field has been set.
func (o *Shift) HasStartHour() bool {
	if o != nil && !IsNil(o.StartHour) {
		return true
	}

	return false
}

// SetStartHour gets a reference to the given int32 and assigns it to the StartHour field.
func (o *Shift) SetStartHour(v int32) {
	o.StartHour = &v
}

// GetStartMinute returns the StartMinute field value if set, zero value otherwise.
func (o *Shift) GetStartMinute() int32 {
	if o == nil || IsNil(o.StartMinute) {
		var ret int32
		return ret
	}
	return *o.StartMinute
}

// GetStartMinuteOk returns a tuple with the StartMinute field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Shift) GetStartMinuteOk() (*int32, bool) {
	if o == nil || IsNil(o.StartMinute) {
		return nil, false
	}
	return o.StartMinute, true
}

// HasStartMinute returns a boolean if a field has been set.
func (o *Shift) HasStartMinute() bool {
	if o != nil && !IsNil(o.StartMinute) {
		return true
	}

	return false
}

// SetStartMinute gets a reference to the given int32 and assigns it to the StartMinute field.
func (o *Shift) SetStartMinute(v int32) {
	o.StartMinute = &v
}

// GetLengthMinutes returns the LengthMinutes field value if set, zero value otherwise.
func (o *Shift) GetLengthMinutes() int32 {
	if o == nil || IsNil(o.LengthMinutes) {
		var ret int32
		return ret
	}
	return *o.LengthMinutes
}

// GetLengthMinutesOk returns a tuple with the LengthMinutes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Shift) GetLengthMinutesOk() (*int32, bool) {
	if o == nil || IsNil(o.LengthMinutes) {
		return nil, false
	}
	return o.LengthMinutes, true
}

// HasLengthMinutes returns a boolean if a field has been set.
func (o *Shift) HasLengthMinutes() bool {
	if o != nil && !IsNil(o.LengthMinutes) {
		return true
	}

	return false
}

// SetLengthMinutes gets a reference to the given int32 and assigns it to the LengthMinutes field.
func (o *Shift) SetLengthMinutes(v int32) {
	o.LengthMinutes = &v
}

// GetFirstShift returns the FirstShift field value if set, zero value otherwise.
func (o *Shift) GetFirstShift() bool {
	if o == nil || IsNil(o.FirstShift) {
		var ret bool
		return ret
	}
	return *o.FirstShift
}

// GetFirstShiftOk returns a tuple with the FirstShift field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Shift) GetFirstShiftOk() (*bool, bool) {
	if o == nil || IsNil(o.FirstShift) {
		return nil, false
	}
	return o.FirstShift, true
}

// HasFirstShift returns a boolean if a field has been set.
func (o *Shift) HasFirstShift() bool {
	if o != nil && !IsNil(o.FirstShift) {
		return true
	}

	return false
}

// SetFirstShift gets a reference to the given bool and assigns it to the FirstShift field.
func (o *Shift) SetFirstShift(v bool) {
	o.FirstShift = &v
}

func (o Shift) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o Shift) ToMap() (map[string]interface{}, error) {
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
	if !IsNil(o.StartHour) {
		toSerialize["start_hour"] = o.StartHour
	}
	if !IsNil(o.StartMinute) {
		toSerialize["start_minute"] = o.StartMinute
	}
	if !IsNil(o.LengthMinutes) {
		toSerialize["length_minutes"] = o.LengthMinutes
	}
	if !IsNil(o.FirstShift) {
		toSerialize["first_shift"] = o.FirstShift
	}
	return toSerialize, nil
}

type NullableShift struct {
	value *Shift
	isSet bool
}

func (v NullableShift) Get() *Shift {
	return v.value
}

func (v *NullableShift) Set(val *Shift) {
	v.value = val
	v.isSet = true
}

func (v NullableShift) IsSet() bool {
	return v.isSet
}

func (v *NullableShift) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableShift(val *Shift) *NullableShift {
	return &NullableShift{value: val, isSet: true}
}

func (v NullableShift) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableShift) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


