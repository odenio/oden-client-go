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

// checks if the ActionSchemaRevision type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ActionSchemaRevision{}

// ActionSchemaRevision One historical revision of an action schema.
type ActionSchemaRevision struct {
	Id *string `json:"id,omitempty"`
	Revision *int64 `json:"revision,omitempty"`
	Name *string `json:"name,omitempty"`
	Inputs map[string]interface{} `json:"inputs,omitempty"`
	FormSchema map[string]interface{} `json:"form_schema,omitempty"`
	UiSchema map[string]interface{} `json:"ui_schema,omitempty"`
	WriteTemplate map[string]interface{} `json:"write_template,omitempty"`
	// When this revision took effect.
	ValidFrom *time.Time `json:"valid_from,omitempty"`
	// When this revision was superseded or the schema deleted; absent on the current revision.
	ValidTo *time.Time `json:"valid_to,omitempty"`
	// Username of whoever wrote this revision, when known.
	UpdatedBy *string `json:"updated_by,omitempty"`
}

// NewActionSchemaRevision instantiates a new ActionSchemaRevision object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewActionSchemaRevision() *ActionSchemaRevision {
	this := ActionSchemaRevision{}
	return &this
}

// NewActionSchemaRevisionWithDefaults instantiates a new ActionSchemaRevision object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewActionSchemaRevisionWithDefaults() *ActionSchemaRevision {
	this := ActionSchemaRevision{}
	return &this
}

// GetId returns the Id field value if set, zero value otherwise.
func (o *ActionSchemaRevision) GetId() string {
	if o == nil || IsNil(o.Id) {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionSchemaRevision) GetIdOk() (*string, bool) {
	if o == nil || IsNil(o.Id) {
		return nil, false
	}
	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *ActionSchemaRevision) HasId() bool {
	if o != nil && !IsNil(o.Id) {
		return true
	}

	return false
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *ActionSchemaRevision) SetId(v string) {
	o.Id = &v
}

// GetRevision returns the Revision field value if set, zero value otherwise.
func (o *ActionSchemaRevision) GetRevision() int64 {
	if o == nil || IsNil(o.Revision) {
		var ret int64
		return ret
	}
	return *o.Revision
}

// GetRevisionOk returns a tuple with the Revision field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionSchemaRevision) GetRevisionOk() (*int64, bool) {
	if o == nil || IsNil(o.Revision) {
		return nil, false
	}
	return o.Revision, true
}

// HasRevision returns a boolean if a field has been set.
func (o *ActionSchemaRevision) HasRevision() bool {
	if o != nil && !IsNil(o.Revision) {
		return true
	}

	return false
}

// SetRevision gets a reference to the given int64 and assigns it to the Revision field.
func (o *ActionSchemaRevision) SetRevision(v int64) {
	o.Revision = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *ActionSchemaRevision) GetName() string {
	if o == nil || IsNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionSchemaRevision) GetNameOk() (*string, bool) {
	if o == nil || IsNil(o.Name) {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *ActionSchemaRevision) HasName() bool {
	if o != nil && !IsNil(o.Name) {
		return true
	}

	return false
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *ActionSchemaRevision) SetName(v string) {
	o.Name = &v
}

// GetInputs returns the Inputs field value if set, zero value otherwise.
func (o *ActionSchemaRevision) GetInputs() map[string]interface{} {
	if o == nil || IsNil(o.Inputs) {
		var ret map[string]interface{}
		return ret
	}
	return o.Inputs
}

// GetInputsOk returns a tuple with the Inputs field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionSchemaRevision) GetInputsOk() (map[string]interface{}, bool) {
	if o == nil || IsNil(o.Inputs) {
		return map[string]interface{}{}, false
	}
	return o.Inputs, true
}

// HasInputs returns a boolean if a field has been set.
func (o *ActionSchemaRevision) HasInputs() bool {
	if o != nil && !IsNil(o.Inputs) {
		return true
	}

	return false
}

// SetInputs gets a reference to the given map[string]interface{} and assigns it to the Inputs field.
func (o *ActionSchemaRevision) SetInputs(v map[string]interface{}) {
	o.Inputs = v
}

// GetFormSchema returns the FormSchema field value if set, zero value otherwise.
func (o *ActionSchemaRevision) GetFormSchema() map[string]interface{} {
	if o == nil || IsNil(o.FormSchema) {
		var ret map[string]interface{}
		return ret
	}
	return o.FormSchema
}

// GetFormSchemaOk returns a tuple with the FormSchema field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionSchemaRevision) GetFormSchemaOk() (map[string]interface{}, bool) {
	if o == nil || IsNil(o.FormSchema) {
		return map[string]interface{}{}, false
	}
	return o.FormSchema, true
}

// HasFormSchema returns a boolean if a field has been set.
func (o *ActionSchemaRevision) HasFormSchema() bool {
	if o != nil && !IsNil(o.FormSchema) {
		return true
	}

	return false
}

// SetFormSchema gets a reference to the given map[string]interface{} and assigns it to the FormSchema field.
func (o *ActionSchemaRevision) SetFormSchema(v map[string]interface{}) {
	o.FormSchema = v
}

// GetUiSchema returns the UiSchema field value if set, zero value otherwise.
func (o *ActionSchemaRevision) GetUiSchema() map[string]interface{} {
	if o == nil || IsNil(o.UiSchema) {
		var ret map[string]interface{}
		return ret
	}
	return o.UiSchema
}

// GetUiSchemaOk returns a tuple with the UiSchema field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionSchemaRevision) GetUiSchemaOk() (map[string]interface{}, bool) {
	if o == nil || IsNil(o.UiSchema) {
		return map[string]interface{}{}, false
	}
	return o.UiSchema, true
}

// HasUiSchema returns a boolean if a field has been set.
func (o *ActionSchemaRevision) HasUiSchema() bool {
	if o != nil && !IsNil(o.UiSchema) {
		return true
	}

	return false
}

// SetUiSchema gets a reference to the given map[string]interface{} and assigns it to the UiSchema field.
func (o *ActionSchemaRevision) SetUiSchema(v map[string]interface{}) {
	o.UiSchema = v
}

// GetWriteTemplate returns the WriteTemplate field value if set, zero value otherwise.
func (o *ActionSchemaRevision) GetWriteTemplate() map[string]interface{} {
	if o == nil || IsNil(o.WriteTemplate) {
		var ret map[string]interface{}
		return ret
	}
	return o.WriteTemplate
}

// GetWriteTemplateOk returns a tuple with the WriteTemplate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionSchemaRevision) GetWriteTemplateOk() (map[string]interface{}, bool) {
	if o == nil || IsNil(o.WriteTemplate) {
		return map[string]interface{}{}, false
	}
	return o.WriteTemplate, true
}

// HasWriteTemplate returns a boolean if a field has been set.
func (o *ActionSchemaRevision) HasWriteTemplate() bool {
	if o != nil && !IsNil(o.WriteTemplate) {
		return true
	}

	return false
}

// SetWriteTemplate gets a reference to the given map[string]interface{} and assigns it to the WriteTemplate field.
func (o *ActionSchemaRevision) SetWriteTemplate(v map[string]interface{}) {
	o.WriteTemplate = v
}

// GetValidFrom returns the ValidFrom field value if set, zero value otherwise.
func (o *ActionSchemaRevision) GetValidFrom() time.Time {
	if o == nil || IsNil(o.ValidFrom) {
		var ret time.Time
		return ret
	}
	return *o.ValidFrom
}

// GetValidFromOk returns a tuple with the ValidFrom field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionSchemaRevision) GetValidFromOk() (*time.Time, bool) {
	if o == nil || IsNil(o.ValidFrom) {
		return nil, false
	}
	return o.ValidFrom, true
}

// HasValidFrom returns a boolean if a field has been set.
func (o *ActionSchemaRevision) HasValidFrom() bool {
	if o != nil && !IsNil(o.ValidFrom) {
		return true
	}

	return false
}

// SetValidFrom gets a reference to the given time.Time and assigns it to the ValidFrom field.
func (o *ActionSchemaRevision) SetValidFrom(v time.Time) {
	o.ValidFrom = &v
}

// GetValidTo returns the ValidTo field value if set, zero value otherwise.
func (o *ActionSchemaRevision) GetValidTo() time.Time {
	if o == nil || IsNil(o.ValidTo) {
		var ret time.Time
		return ret
	}
	return *o.ValidTo
}

// GetValidToOk returns a tuple with the ValidTo field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionSchemaRevision) GetValidToOk() (*time.Time, bool) {
	if o == nil || IsNil(o.ValidTo) {
		return nil, false
	}
	return o.ValidTo, true
}

// HasValidTo returns a boolean if a field has been set.
func (o *ActionSchemaRevision) HasValidTo() bool {
	if o != nil && !IsNil(o.ValidTo) {
		return true
	}

	return false
}

// SetValidTo gets a reference to the given time.Time and assigns it to the ValidTo field.
func (o *ActionSchemaRevision) SetValidTo(v time.Time) {
	o.ValidTo = &v
}

// GetUpdatedBy returns the UpdatedBy field value if set, zero value otherwise.
func (o *ActionSchemaRevision) GetUpdatedBy() string {
	if o == nil || IsNil(o.UpdatedBy) {
		var ret string
		return ret
	}
	return *o.UpdatedBy
}

// GetUpdatedByOk returns a tuple with the UpdatedBy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionSchemaRevision) GetUpdatedByOk() (*string, bool) {
	if o == nil || IsNil(o.UpdatedBy) {
		return nil, false
	}
	return o.UpdatedBy, true
}

// HasUpdatedBy returns a boolean if a field has been set.
func (o *ActionSchemaRevision) HasUpdatedBy() bool {
	if o != nil && !IsNil(o.UpdatedBy) {
		return true
	}

	return false
}

// SetUpdatedBy gets a reference to the given string and assigns it to the UpdatedBy field.
func (o *ActionSchemaRevision) SetUpdatedBy(v string) {
	o.UpdatedBy = &v
}

func (o ActionSchemaRevision) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ActionSchemaRevision) ToMap() (map[string]interface{}, error) {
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
	if !IsNil(o.Inputs) {
		toSerialize["inputs"] = o.Inputs
	}
	if !IsNil(o.FormSchema) {
		toSerialize["form_schema"] = o.FormSchema
	}
	if !IsNil(o.UiSchema) {
		toSerialize["ui_schema"] = o.UiSchema
	}
	if !IsNil(o.WriteTemplate) {
		toSerialize["write_template"] = o.WriteTemplate
	}
	if !IsNil(o.ValidFrom) {
		toSerialize["valid_from"] = o.ValidFrom
	}
	if !IsNil(o.ValidTo) {
		toSerialize["valid_to"] = o.ValidTo
	}
	if !IsNil(o.UpdatedBy) {
		toSerialize["updated_by"] = o.UpdatedBy
	}
	return toSerialize, nil
}

type NullableActionSchemaRevision struct {
	value *ActionSchemaRevision
	isSet bool
}

func (v NullableActionSchemaRevision) Get() *ActionSchemaRevision {
	return v.value
}

func (v *NullableActionSchemaRevision) Set(val *ActionSchemaRevision) {
	v.value = val
	v.isSet = true
}

func (v NullableActionSchemaRevision) IsSet() bool {
	return v.isSet
}

func (v *NullableActionSchemaRevision) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableActionSchemaRevision(val *ActionSchemaRevision) *NullableActionSchemaRevision {
	return &NullableActionSchemaRevision{value: val, isSet: true}
}

func (v NullableActionSchemaRevision) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableActionSchemaRevision) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


