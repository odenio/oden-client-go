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
	"bytes"
	"fmt"
)

// checks if the DeviceTags type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &DeviceTags{}

// DeviceTags The tags one device is streaming, split into those no active metric maps and a count of those it does. 
type DeviceTags struct {
	Device DeviceTagsDevice `json:"device"`
	Factory Factory `json:"factory"`
	// Streaming tag names with no active metric mapped to them, sorted.
	UnmappedTags []string `json:"unmapped_tags"`
	// Number of tags in the device's message this hour.
	ObservedTagCount int32 `json:"observed_tag_count"`
	// How many of the observed tags are mapped to a metric (`observed_tag_count` minus unmapped).
	MappedTagCount int32 `json:"mapped_tag_count"`
	// False when the device sent no telemetry this hour, in which case the tag lists are empty because nothing was observed, not because everything is mapped. 
	HasRecentMessage bool `json:"has_recent_message"`
}

type _DeviceTags DeviceTags

// NewDeviceTags instantiates a new DeviceTags object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewDeviceTags(device DeviceTagsDevice, factory Factory, unmappedTags []string, observedTagCount int32, mappedTagCount int32, hasRecentMessage bool) *DeviceTags {
	this := DeviceTags{}
	this.Device = device
	this.Factory = factory
	this.UnmappedTags = unmappedTags
	this.ObservedTagCount = observedTagCount
	this.MappedTagCount = mappedTagCount
	this.HasRecentMessage = hasRecentMessage
	return &this
}

// NewDeviceTagsWithDefaults instantiates a new DeviceTags object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewDeviceTagsWithDefaults() *DeviceTags {
	this := DeviceTags{}
	return &this
}

// GetDevice returns the Device field value
func (o *DeviceTags) GetDevice() DeviceTagsDevice {
	if o == nil {
		var ret DeviceTagsDevice
		return ret
	}

	return o.Device
}

// GetDeviceOk returns a tuple with the Device field value
// and a boolean to check if the value has been set.
func (o *DeviceTags) GetDeviceOk() (*DeviceTagsDevice, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Device, true
}

// SetDevice sets field value
func (o *DeviceTags) SetDevice(v DeviceTagsDevice) {
	o.Device = v
}

// GetFactory returns the Factory field value
func (o *DeviceTags) GetFactory() Factory {
	if o == nil {
		var ret Factory
		return ret
	}

	return o.Factory
}

// GetFactoryOk returns a tuple with the Factory field value
// and a boolean to check if the value has been set.
func (o *DeviceTags) GetFactoryOk() (*Factory, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Factory, true
}

// SetFactory sets field value
func (o *DeviceTags) SetFactory(v Factory) {
	o.Factory = v
}

// GetUnmappedTags returns the UnmappedTags field value
func (o *DeviceTags) GetUnmappedTags() []string {
	if o == nil {
		var ret []string
		return ret
	}

	return o.UnmappedTags
}

// GetUnmappedTagsOk returns a tuple with the UnmappedTags field value
// and a boolean to check if the value has been set.
func (o *DeviceTags) GetUnmappedTagsOk() ([]string, bool) {
	if o == nil {
		return nil, false
	}
	return o.UnmappedTags, true
}

// SetUnmappedTags sets field value
func (o *DeviceTags) SetUnmappedTags(v []string) {
	o.UnmappedTags = v
}

// GetObservedTagCount returns the ObservedTagCount field value
func (o *DeviceTags) GetObservedTagCount() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.ObservedTagCount
}

// GetObservedTagCountOk returns a tuple with the ObservedTagCount field value
// and a boolean to check if the value has been set.
func (o *DeviceTags) GetObservedTagCountOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ObservedTagCount, true
}

// SetObservedTagCount sets field value
func (o *DeviceTags) SetObservedTagCount(v int32) {
	o.ObservedTagCount = v
}

// GetMappedTagCount returns the MappedTagCount field value
func (o *DeviceTags) GetMappedTagCount() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.MappedTagCount
}

// GetMappedTagCountOk returns a tuple with the MappedTagCount field value
// and a boolean to check if the value has been set.
func (o *DeviceTags) GetMappedTagCountOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MappedTagCount, true
}

// SetMappedTagCount sets field value
func (o *DeviceTags) SetMappedTagCount(v int32) {
	o.MappedTagCount = v
}

// GetHasRecentMessage returns the HasRecentMessage field value
func (o *DeviceTags) GetHasRecentMessage() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.HasRecentMessage
}

// GetHasRecentMessageOk returns a tuple with the HasRecentMessage field value
// and a boolean to check if the value has been set.
func (o *DeviceTags) GetHasRecentMessageOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.HasRecentMessage, true
}

// SetHasRecentMessage sets field value
func (o *DeviceTags) SetHasRecentMessage(v bool) {
	o.HasRecentMessage = v
}

func (o DeviceTags) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DeviceTags) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["device"] = o.Device
	toSerialize["factory"] = o.Factory
	toSerialize["unmapped_tags"] = o.UnmappedTags
	toSerialize["observed_tag_count"] = o.ObservedTagCount
	toSerialize["mapped_tag_count"] = o.MappedTagCount
	toSerialize["has_recent_message"] = o.HasRecentMessage
	return toSerialize, nil
}

func (o *DeviceTags) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"device",
		"factory",
		"unmapped_tags",
		"observed_tag_count",
		"mapped_tag_count",
		"has_recent_message",
	}

	allProperties := make(map[string]interface{})

	err = json.Unmarshal(data, &allProperties)

	if err != nil {
		return err;
	}

	for _, requiredProperty := range(requiredProperties) {
		if _, exists := allProperties[requiredProperty]; !exists {
			return fmt.Errorf("no value given for required property %v", requiredProperty)
		}
	}

	varDeviceTags := _DeviceTags{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&varDeviceTags)

	if err != nil {
		return err
	}

	*o = DeviceTags(varDeviceTags)

	return err
}

type NullableDeviceTags struct {
	value *DeviceTags
	isSet bool
}

func (v NullableDeviceTags) Get() *DeviceTags {
	return v.value
}

func (v *NullableDeviceTags) Set(val *DeviceTags) {
	v.value = val
	v.isSet = true
}

func (v NullableDeviceTags) IsSet() bool {
	return v.isSet
}

func (v *NullableDeviceTags) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableDeviceTags(val *DeviceTags) *NullableDeviceTags {
	return &NullableDeviceTags{value: val, isSet: true}
}

func (v NullableDeviceTags) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableDeviceTags) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


