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

// checks if the CloneDashboardRequest type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &CloneDashboardRequest{}

// CloneDashboardRequest struct for CloneDashboardRequest
type CloneDashboardRequest struct {
	SourceDashboardId string `json:"source_dashboard_id"`
	Name string `json:"name"`
	// Copied from the source when omitted.
	Description *string `json:"description,omitempty"`
	Private *bool `json:"private,omitempty"`
	// Copied from the source when omitted.
	NumColumns *int32 `json:"num_columns,omitempty"`
	// Copied from the source when omitted.
	Variables []DashboardVariable `json:"variables,omitempty"`
	// User groups (teams) of your organization to attach.
	UsergroupIds []string `json:"usergroup_ids,omitempty"`
	// New module names keyed by the exact source module name.
	ModuleNameReplacements *map[string]string `json:"module_name_replacements,omitempty"`
}

type _CloneDashboardRequest CloneDashboardRequest

// NewCloneDashboardRequest instantiates a new CloneDashboardRequest object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewCloneDashboardRequest(sourceDashboardId string, name string) *CloneDashboardRequest {
	this := CloneDashboardRequest{}
	this.SourceDashboardId = sourceDashboardId
	this.Name = name
	var private bool = false
	this.Private = &private
	return &this
}

// NewCloneDashboardRequestWithDefaults instantiates a new CloneDashboardRequest object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewCloneDashboardRequestWithDefaults() *CloneDashboardRequest {
	this := CloneDashboardRequest{}
	var private bool = false
	this.Private = &private
	return &this
}

// GetSourceDashboardId returns the SourceDashboardId field value
func (o *CloneDashboardRequest) GetSourceDashboardId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.SourceDashboardId
}

// GetSourceDashboardIdOk returns a tuple with the SourceDashboardId field value
// and a boolean to check if the value has been set.
func (o *CloneDashboardRequest) GetSourceDashboardIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SourceDashboardId, true
}

// SetSourceDashboardId sets field value
func (o *CloneDashboardRequest) SetSourceDashboardId(v string) {
	o.SourceDashboardId = v
}

// GetName returns the Name field value
func (o *CloneDashboardRequest) GetName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *CloneDashboardRequest) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value
func (o *CloneDashboardRequest) SetName(v string) {
	o.Name = v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *CloneDashboardRequest) GetDescription() string {
	if o == nil || IsNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CloneDashboardRequest) GetDescriptionOk() (*string, bool) {
	if o == nil || IsNil(o.Description) {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *CloneDashboardRequest) HasDescription() bool {
	if o != nil && !IsNil(o.Description) {
		return true
	}

	return false
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *CloneDashboardRequest) SetDescription(v string) {
	o.Description = &v
}

// GetPrivate returns the Private field value if set, zero value otherwise.
func (o *CloneDashboardRequest) GetPrivate() bool {
	if o == nil || IsNil(o.Private) {
		var ret bool
		return ret
	}
	return *o.Private
}

// GetPrivateOk returns a tuple with the Private field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CloneDashboardRequest) GetPrivateOk() (*bool, bool) {
	if o == nil || IsNil(o.Private) {
		return nil, false
	}
	return o.Private, true
}

// HasPrivate returns a boolean if a field has been set.
func (o *CloneDashboardRequest) HasPrivate() bool {
	if o != nil && !IsNil(o.Private) {
		return true
	}

	return false
}

// SetPrivate gets a reference to the given bool and assigns it to the Private field.
func (o *CloneDashboardRequest) SetPrivate(v bool) {
	o.Private = &v
}

// GetNumColumns returns the NumColumns field value if set, zero value otherwise.
func (o *CloneDashboardRequest) GetNumColumns() int32 {
	if o == nil || IsNil(o.NumColumns) {
		var ret int32
		return ret
	}
	return *o.NumColumns
}

// GetNumColumnsOk returns a tuple with the NumColumns field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CloneDashboardRequest) GetNumColumnsOk() (*int32, bool) {
	if o == nil || IsNil(o.NumColumns) {
		return nil, false
	}
	return o.NumColumns, true
}

// HasNumColumns returns a boolean if a field has been set.
func (o *CloneDashboardRequest) HasNumColumns() bool {
	if o != nil && !IsNil(o.NumColumns) {
		return true
	}

	return false
}

// SetNumColumns gets a reference to the given int32 and assigns it to the NumColumns field.
func (o *CloneDashboardRequest) SetNumColumns(v int32) {
	o.NumColumns = &v
}

// GetVariables returns the Variables field value if set, zero value otherwise.
func (o *CloneDashboardRequest) GetVariables() []DashboardVariable {
	if o == nil || IsNil(o.Variables) {
		var ret []DashboardVariable
		return ret
	}
	return o.Variables
}

// GetVariablesOk returns a tuple with the Variables field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CloneDashboardRequest) GetVariablesOk() ([]DashboardVariable, bool) {
	if o == nil || IsNil(o.Variables) {
		return nil, false
	}
	return o.Variables, true
}

// HasVariables returns a boolean if a field has been set.
func (o *CloneDashboardRequest) HasVariables() bool {
	if o != nil && !IsNil(o.Variables) {
		return true
	}

	return false
}

// SetVariables gets a reference to the given []DashboardVariable and assigns it to the Variables field.
func (o *CloneDashboardRequest) SetVariables(v []DashboardVariable) {
	o.Variables = v
}

// GetUsergroupIds returns the UsergroupIds field value if set, zero value otherwise.
func (o *CloneDashboardRequest) GetUsergroupIds() []string {
	if o == nil || IsNil(o.UsergroupIds) {
		var ret []string
		return ret
	}
	return o.UsergroupIds
}

// GetUsergroupIdsOk returns a tuple with the UsergroupIds field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CloneDashboardRequest) GetUsergroupIdsOk() ([]string, bool) {
	if o == nil || IsNil(o.UsergroupIds) {
		return nil, false
	}
	return o.UsergroupIds, true
}

// HasUsergroupIds returns a boolean if a field has been set.
func (o *CloneDashboardRequest) HasUsergroupIds() bool {
	if o != nil && !IsNil(o.UsergroupIds) {
		return true
	}

	return false
}

// SetUsergroupIds gets a reference to the given []string and assigns it to the UsergroupIds field.
func (o *CloneDashboardRequest) SetUsergroupIds(v []string) {
	o.UsergroupIds = v
}

// GetModuleNameReplacements returns the ModuleNameReplacements field value if set, zero value otherwise.
func (o *CloneDashboardRequest) GetModuleNameReplacements() map[string]string {
	if o == nil || IsNil(o.ModuleNameReplacements) {
		var ret map[string]string
		return ret
	}
	return *o.ModuleNameReplacements
}

// GetModuleNameReplacementsOk returns a tuple with the ModuleNameReplacements field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CloneDashboardRequest) GetModuleNameReplacementsOk() (*map[string]string, bool) {
	if o == nil || IsNil(o.ModuleNameReplacements) {
		return nil, false
	}
	return o.ModuleNameReplacements, true
}

// HasModuleNameReplacements returns a boolean if a field has been set.
func (o *CloneDashboardRequest) HasModuleNameReplacements() bool {
	if o != nil && !IsNil(o.ModuleNameReplacements) {
		return true
	}

	return false
}

// SetModuleNameReplacements gets a reference to the given map[string]string and assigns it to the ModuleNameReplacements field.
func (o *CloneDashboardRequest) SetModuleNameReplacements(v map[string]string) {
	o.ModuleNameReplacements = &v
}

func (o CloneDashboardRequest) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CloneDashboardRequest) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["source_dashboard_id"] = o.SourceDashboardId
	toSerialize["name"] = o.Name
	if !IsNil(o.Description) {
		toSerialize["description"] = o.Description
	}
	if !IsNil(o.Private) {
		toSerialize["private"] = o.Private
	}
	if !IsNil(o.NumColumns) {
		toSerialize["num_columns"] = o.NumColumns
	}
	if !IsNil(o.Variables) {
		toSerialize["variables"] = o.Variables
	}
	if !IsNil(o.UsergroupIds) {
		toSerialize["usergroup_ids"] = o.UsergroupIds
	}
	if !IsNil(o.ModuleNameReplacements) {
		toSerialize["module_name_replacements"] = o.ModuleNameReplacements
	}
	return toSerialize, nil
}

func (o *CloneDashboardRequest) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"source_dashboard_id",
		"name",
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

	varCloneDashboardRequest := _CloneDashboardRequest{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&varCloneDashboardRequest)

	if err != nil {
		return err
	}

	*o = CloneDashboardRequest(varCloneDashboardRequest)

	return err
}

type NullableCloneDashboardRequest struct {
	value *CloneDashboardRequest
	isSet bool
}

func (v NullableCloneDashboardRequest) Get() *CloneDashboardRequest {
	return v.value
}

func (v *NullableCloneDashboardRequest) Set(val *CloneDashboardRequest) {
	v.value = val
	v.isSet = true
}

func (v NullableCloneDashboardRequest) IsSet() bool {
	return v.isSet
}

func (v *NullableCloneDashboardRequest) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableCloneDashboardRequest(val *CloneDashboardRequest) *NullableCloneDashboardRequest {
	return &NullableCloneDashboardRequest{value: val, isSet: true}
}

func (v NullableCloneDashboardRequest) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableCloneDashboardRequest) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


