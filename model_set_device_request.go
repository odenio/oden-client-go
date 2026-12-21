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

// checks if the SetDeviceRequest type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &SetDeviceRequest{}

// SetDeviceRequest Create (omit `id`; `factory` and `display_name` required) or update (with `id`; omitted, empty or zero fields are preserved) a device. 
type SetDeviceRequest struct {
	Id *string `json:"id,omitempty"`
	Factory *Factory `json:"factory,omitempty"`
	DisplayName *string `json:"display_name,omitempty"`
	EdgeAddress *string `json:"edge_address,omitempty"`
	Port *int64 `json:"port,omitempty"`
	BatchSize *int64 `json:"batch_size,omitempty"`
	// Create only. Defaults to the organization name.
	CustomerSlug *string `json:"customer_slug,omitempty"`
	// Create only. Defaults to the factory name.
	SiteSlug *string `json:"site_slug,omitempty"`
}

// NewSetDeviceRequest instantiates a new SetDeviceRequest object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewSetDeviceRequest() *SetDeviceRequest {
	this := SetDeviceRequest{}
	return &this
}

// NewSetDeviceRequestWithDefaults instantiates a new SetDeviceRequest object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewSetDeviceRequestWithDefaults() *SetDeviceRequest {
	this := SetDeviceRequest{}
	return &this
}

// GetId returns the Id field value if set, zero value otherwise.
func (o *SetDeviceRequest) GetId() string {
	if o == nil || IsNil(o.Id) {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetDeviceRequest) GetIdOk() (*string, bool) {
	if o == nil || IsNil(o.Id) {
		return nil, false
	}
	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *SetDeviceRequest) HasId() bool {
	if o != nil && !IsNil(o.Id) {
		return true
	}

	return false
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *SetDeviceRequest) SetId(v string) {
	o.Id = &v
}

// GetFactory returns the Factory field value if set, zero value otherwise.
func (o *SetDeviceRequest) GetFactory() Factory {
	if o == nil || IsNil(o.Factory) {
		var ret Factory
		return ret
	}
	return *o.Factory
}

// GetFactoryOk returns a tuple with the Factory field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetDeviceRequest) GetFactoryOk() (*Factory, bool) {
	if o == nil || IsNil(o.Factory) {
		return nil, false
	}
	return o.Factory, true
}

// HasFactory returns a boolean if a field has been set.
func (o *SetDeviceRequest) HasFactory() bool {
	if o != nil && !IsNil(o.Factory) {
		return true
	}

	return false
}

// SetFactory gets a reference to the given Factory and assigns it to the Factory field.
func (o *SetDeviceRequest) SetFactory(v Factory) {
	o.Factory = &v
}

// GetDisplayName returns the DisplayName field value if set, zero value otherwise.
func (o *SetDeviceRequest) GetDisplayName() string {
	if o == nil || IsNil(o.DisplayName) {
		var ret string
		return ret
	}
	return *o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetDeviceRequest) GetDisplayNameOk() (*string, bool) {
	if o == nil || IsNil(o.DisplayName) {
		return nil, false
	}
	return o.DisplayName, true
}

// HasDisplayName returns a boolean if a field has been set.
func (o *SetDeviceRequest) HasDisplayName() bool {
	if o != nil && !IsNil(o.DisplayName) {
		return true
	}

	return false
}

// SetDisplayName gets a reference to the given string and assigns it to the DisplayName field.
func (o *SetDeviceRequest) SetDisplayName(v string) {
	o.DisplayName = &v
}

// GetEdgeAddress returns the EdgeAddress field value if set, zero value otherwise.
func (o *SetDeviceRequest) GetEdgeAddress() string {
	if o == nil || IsNil(o.EdgeAddress) {
		var ret string
		return ret
	}
	return *o.EdgeAddress
}

// GetEdgeAddressOk returns a tuple with the EdgeAddress field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetDeviceRequest) GetEdgeAddressOk() (*string, bool) {
	if o == nil || IsNil(o.EdgeAddress) {
		return nil, false
	}
	return o.EdgeAddress, true
}

// HasEdgeAddress returns a boolean if a field has been set.
func (o *SetDeviceRequest) HasEdgeAddress() bool {
	if o != nil && !IsNil(o.EdgeAddress) {
		return true
	}

	return false
}

// SetEdgeAddress gets a reference to the given string and assigns it to the EdgeAddress field.
func (o *SetDeviceRequest) SetEdgeAddress(v string) {
	o.EdgeAddress = &v
}

// GetPort returns the Port field value if set, zero value otherwise.
func (o *SetDeviceRequest) GetPort() int64 {
	if o == nil || IsNil(o.Port) {
		var ret int64
		return ret
	}
	return *o.Port
}

// GetPortOk returns a tuple with the Port field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetDeviceRequest) GetPortOk() (*int64, bool) {
	if o == nil || IsNil(o.Port) {
		return nil, false
	}
	return o.Port, true
}

// HasPort returns a boolean if a field has been set.
func (o *SetDeviceRequest) HasPort() bool {
	if o != nil && !IsNil(o.Port) {
		return true
	}

	return false
}

// SetPort gets a reference to the given int64 and assigns it to the Port field.
func (o *SetDeviceRequest) SetPort(v int64) {
	o.Port = &v
}

// GetBatchSize returns the BatchSize field value if set, zero value otherwise.
func (o *SetDeviceRequest) GetBatchSize() int64 {
	if o == nil || IsNil(o.BatchSize) {
		var ret int64
		return ret
	}
	return *o.BatchSize
}

// GetBatchSizeOk returns a tuple with the BatchSize field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetDeviceRequest) GetBatchSizeOk() (*int64, bool) {
	if o == nil || IsNil(o.BatchSize) {
		return nil, false
	}
	return o.BatchSize, true
}

// HasBatchSize returns a boolean if a field has been set.
func (o *SetDeviceRequest) HasBatchSize() bool {
	if o != nil && !IsNil(o.BatchSize) {
		return true
	}

	return false
}

// SetBatchSize gets a reference to the given int64 and assigns it to the BatchSize field.
func (o *SetDeviceRequest) SetBatchSize(v int64) {
	o.BatchSize = &v
}

// GetCustomerSlug returns the CustomerSlug field value if set, zero value otherwise.
func (o *SetDeviceRequest) GetCustomerSlug() string {
	if o == nil || IsNil(o.CustomerSlug) {
		var ret string
		return ret
	}
	return *o.CustomerSlug
}

// GetCustomerSlugOk returns a tuple with the CustomerSlug field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetDeviceRequest) GetCustomerSlugOk() (*string, bool) {
	if o == nil || IsNil(o.CustomerSlug) {
		return nil, false
	}
	return o.CustomerSlug, true
}

// HasCustomerSlug returns a boolean if a field has been set.
func (o *SetDeviceRequest) HasCustomerSlug() bool {
	if o != nil && !IsNil(o.CustomerSlug) {
		return true
	}

	return false
}

// SetCustomerSlug gets a reference to the given string and assigns it to the CustomerSlug field.
func (o *SetDeviceRequest) SetCustomerSlug(v string) {
	o.CustomerSlug = &v
}

// GetSiteSlug returns the SiteSlug field value if set, zero value otherwise.
func (o *SetDeviceRequest) GetSiteSlug() string {
	if o == nil || IsNil(o.SiteSlug) {
		var ret string
		return ret
	}
	return *o.SiteSlug
}

// GetSiteSlugOk returns a tuple with the SiteSlug field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SetDeviceRequest) GetSiteSlugOk() (*string, bool) {
	if o == nil || IsNil(o.SiteSlug) {
		return nil, false
	}
	return o.SiteSlug, true
}

// HasSiteSlug returns a boolean if a field has been set.
func (o *SetDeviceRequest) HasSiteSlug() bool {
	if o != nil && !IsNil(o.SiteSlug) {
		return true
	}

	return false
}

// SetSiteSlug gets a reference to the given string and assigns it to the SiteSlug field.
func (o *SetDeviceRequest) SetSiteSlug(v string) {
	o.SiteSlug = &v
}

func (o SetDeviceRequest) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SetDeviceRequest) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Id) {
		toSerialize["id"] = o.Id
	}
	if !IsNil(o.Factory) {
		toSerialize["factory"] = o.Factory
	}
	if !IsNil(o.DisplayName) {
		toSerialize["display_name"] = o.DisplayName
	}
	if !IsNil(o.EdgeAddress) {
		toSerialize["edge_address"] = o.EdgeAddress
	}
	if !IsNil(o.Port) {
		toSerialize["port"] = o.Port
	}
	if !IsNil(o.BatchSize) {
		toSerialize["batch_size"] = o.BatchSize
	}
	if !IsNil(o.CustomerSlug) {
		toSerialize["customer_slug"] = o.CustomerSlug
	}
	if !IsNil(o.SiteSlug) {
		toSerialize["site_slug"] = o.SiteSlug
	}
	return toSerialize, nil
}

type NullableSetDeviceRequest struct {
	value *SetDeviceRequest
	isSet bool
}

func (v NullableSetDeviceRequest) Get() *SetDeviceRequest {
	return v.value
}

func (v *NullableSetDeviceRequest) Set(val *SetDeviceRequest) {
	v.value = val
	v.isSet = true
}

func (v NullableSetDeviceRequest) IsSet() bool {
	return v.isSet
}

func (v *NullableSetDeviceRequest) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableSetDeviceRequest(val *SetDeviceRequest) *NullableSetDeviceRequest {
	return &NullableSetDeviceRequest{value: val, isSet: true}
}

func (v NullableSetDeviceRequest) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableSetDeviceRequest) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


