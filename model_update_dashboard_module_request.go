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

// checks if the UpdateDashboardModuleRequest type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &UpdateDashboardModuleRequest{}

// UpdateDashboardModuleRequest struct for UpdateDashboardModuleRequest
type UpdateDashboardModuleRequest struct {
	Id string `json:"id"`
	Name *string `json:"name,omitempty"`
	// Send an empty string to clear.
	Description *string `json:"description,omitempty"`
	Statement *string `json:"statement,omitempty"`
	Visualization *string `json:"visualization,omitempty"`
	Row *int32 `json:"row,omitempty"`
	Col *int32 `json:"col,omitempty"`
	NumColumns *int32 `json:"num_columns,omitempty"`
	// Visualization options, as a JSON object or a JSON-encoded string.
	Options interface{} `json:"options,omitempty"`
	// Oden-admin only. Omit to keep; send an empty string to clear.
	Question *string `json:"question,omitempty"`
	// Oden-admin only. Omit to keep; send an empty string to clear.
	Interpretation *string `json:"interpretation,omitempty"`
}

type _UpdateDashboardModuleRequest UpdateDashboardModuleRequest

// NewUpdateDashboardModuleRequest instantiates a new UpdateDashboardModuleRequest object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewUpdateDashboardModuleRequest(id string) *UpdateDashboardModuleRequest {
	this := UpdateDashboardModuleRequest{}
	this.Id = id
	return &this
}

// NewUpdateDashboardModuleRequestWithDefaults instantiates a new UpdateDashboardModuleRequest object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewUpdateDashboardModuleRequestWithDefaults() *UpdateDashboardModuleRequest {
	this := UpdateDashboardModuleRequest{}
	return &this
}

// GetId returns the Id field value
func (o *UpdateDashboardModuleRequest) GetId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *UpdateDashboardModuleRequest) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value
func (o *UpdateDashboardModuleRequest) SetId(v string) {
	o.Id = v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *UpdateDashboardModuleRequest) GetName() string {
	if o == nil || IsNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *UpdateDashboardModuleRequest) GetNameOk() (*string, bool) {
	if o == nil || IsNil(o.Name) {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *UpdateDashboardModuleRequest) HasName() bool {
	if o != nil && !IsNil(o.Name) {
		return true
	}

	return false
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *UpdateDashboardModuleRequest) SetName(v string) {
	o.Name = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *UpdateDashboardModuleRequest) GetDescription() string {
	if o == nil || IsNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *UpdateDashboardModuleRequest) GetDescriptionOk() (*string, bool) {
	if o == nil || IsNil(o.Description) {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *UpdateDashboardModuleRequest) HasDescription() bool {
	if o != nil && !IsNil(o.Description) {
		return true
	}

	return false
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *UpdateDashboardModuleRequest) SetDescription(v string) {
	o.Description = &v
}

// GetStatement returns the Statement field value if set, zero value otherwise.
func (o *UpdateDashboardModuleRequest) GetStatement() string {
	if o == nil || IsNil(o.Statement) {
		var ret string
		return ret
	}
	return *o.Statement
}

// GetStatementOk returns a tuple with the Statement field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *UpdateDashboardModuleRequest) GetStatementOk() (*string, bool) {
	if o == nil || IsNil(o.Statement) {
		return nil, false
	}
	return o.Statement, true
}

// HasStatement returns a boolean if a field has been set.
func (o *UpdateDashboardModuleRequest) HasStatement() bool {
	if o != nil && !IsNil(o.Statement) {
		return true
	}

	return false
}

// SetStatement gets a reference to the given string and assigns it to the Statement field.
func (o *UpdateDashboardModuleRequest) SetStatement(v string) {
	o.Statement = &v
}

// GetVisualization returns the Visualization field value if set, zero value otherwise.
func (o *UpdateDashboardModuleRequest) GetVisualization() string {
	if o == nil || IsNil(o.Visualization) {
		var ret string
		return ret
	}
	return *o.Visualization
}

// GetVisualizationOk returns a tuple with the Visualization field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *UpdateDashboardModuleRequest) GetVisualizationOk() (*string, bool) {
	if o == nil || IsNil(o.Visualization) {
		return nil, false
	}
	return o.Visualization, true
}

// HasVisualization returns a boolean if a field has been set.
func (o *UpdateDashboardModuleRequest) HasVisualization() bool {
	if o != nil && !IsNil(o.Visualization) {
		return true
	}

	return false
}

// SetVisualization gets a reference to the given string and assigns it to the Visualization field.
func (o *UpdateDashboardModuleRequest) SetVisualization(v string) {
	o.Visualization = &v
}

// GetRow returns the Row field value if set, zero value otherwise.
func (o *UpdateDashboardModuleRequest) GetRow() int32 {
	if o == nil || IsNil(o.Row) {
		var ret int32
		return ret
	}
	return *o.Row
}

// GetRowOk returns a tuple with the Row field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *UpdateDashboardModuleRequest) GetRowOk() (*int32, bool) {
	if o == nil || IsNil(o.Row) {
		return nil, false
	}
	return o.Row, true
}

// HasRow returns a boolean if a field has been set.
func (o *UpdateDashboardModuleRequest) HasRow() bool {
	if o != nil && !IsNil(o.Row) {
		return true
	}

	return false
}

// SetRow gets a reference to the given int32 and assigns it to the Row field.
func (o *UpdateDashboardModuleRequest) SetRow(v int32) {
	o.Row = &v
}

// GetCol returns the Col field value if set, zero value otherwise.
func (o *UpdateDashboardModuleRequest) GetCol() int32 {
	if o == nil || IsNil(o.Col) {
		var ret int32
		return ret
	}
	return *o.Col
}

// GetColOk returns a tuple with the Col field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *UpdateDashboardModuleRequest) GetColOk() (*int32, bool) {
	if o == nil || IsNil(o.Col) {
		return nil, false
	}
	return o.Col, true
}

// HasCol returns a boolean if a field has been set.
func (o *UpdateDashboardModuleRequest) HasCol() bool {
	if o != nil && !IsNil(o.Col) {
		return true
	}

	return false
}

// SetCol gets a reference to the given int32 and assigns it to the Col field.
func (o *UpdateDashboardModuleRequest) SetCol(v int32) {
	o.Col = &v
}

// GetNumColumns returns the NumColumns field value if set, zero value otherwise.
func (o *UpdateDashboardModuleRequest) GetNumColumns() int32 {
	if o == nil || IsNil(o.NumColumns) {
		var ret int32
		return ret
	}
	return *o.NumColumns
}

// GetNumColumnsOk returns a tuple with the NumColumns field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *UpdateDashboardModuleRequest) GetNumColumnsOk() (*int32, bool) {
	if o == nil || IsNil(o.NumColumns) {
		return nil, false
	}
	return o.NumColumns, true
}

// HasNumColumns returns a boolean if a field has been set.
func (o *UpdateDashboardModuleRequest) HasNumColumns() bool {
	if o != nil && !IsNil(o.NumColumns) {
		return true
	}

	return false
}

// SetNumColumns gets a reference to the given int32 and assigns it to the NumColumns field.
func (o *UpdateDashboardModuleRequest) SetNumColumns(v int32) {
	o.NumColumns = &v
}

// GetOptions returns the Options field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *UpdateDashboardModuleRequest) GetOptions() interface{} {
	if o == nil {
		var ret interface{}
		return ret
	}
	return o.Options
}

// GetOptionsOk returns a tuple with the Options field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *UpdateDashboardModuleRequest) GetOptionsOk() (*interface{}, bool) {
	if o == nil || IsNil(o.Options) {
		return nil, false
	}
	return &o.Options, true
}

// HasOptions returns a boolean if a field has been set.
func (o *UpdateDashboardModuleRequest) HasOptions() bool {
	if o != nil && !IsNil(o.Options) {
		return true
	}

	return false
}

// SetOptions gets a reference to the given interface{} and assigns it to the Options field.
func (o *UpdateDashboardModuleRequest) SetOptions(v interface{}) {
	o.Options = v
}

// GetQuestion returns the Question field value if set, zero value otherwise.
func (o *UpdateDashboardModuleRequest) GetQuestion() string {
	if o == nil || IsNil(o.Question) {
		var ret string
		return ret
	}
	return *o.Question
}

// GetQuestionOk returns a tuple with the Question field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *UpdateDashboardModuleRequest) GetQuestionOk() (*string, bool) {
	if o == nil || IsNil(o.Question) {
		return nil, false
	}
	return o.Question, true
}

// HasQuestion returns a boolean if a field has been set.
func (o *UpdateDashboardModuleRequest) HasQuestion() bool {
	if o != nil && !IsNil(o.Question) {
		return true
	}

	return false
}

// SetQuestion gets a reference to the given string and assigns it to the Question field.
func (o *UpdateDashboardModuleRequest) SetQuestion(v string) {
	o.Question = &v
}

// GetInterpretation returns the Interpretation field value if set, zero value otherwise.
func (o *UpdateDashboardModuleRequest) GetInterpretation() string {
	if o == nil || IsNil(o.Interpretation) {
		var ret string
		return ret
	}
	return *o.Interpretation
}

// GetInterpretationOk returns a tuple with the Interpretation field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *UpdateDashboardModuleRequest) GetInterpretationOk() (*string, bool) {
	if o == nil || IsNil(o.Interpretation) {
		return nil, false
	}
	return o.Interpretation, true
}

// HasInterpretation returns a boolean if a field has been set.
func (o *UpdateDashboardModuleRequest) HasInterpretation() bool {
	if o != nil && !IsNil(o.Interpretation) {
		return true
	}

	return false
}

// SetInterpretation gets a reference to the given string and assigns it to the Interpretation field.
func (o *UpdateDashboardModuleRequest) SetInterpretation(v string) {
	o.Interpretation = &v
}

func (o UpdateDashboardModuleRequest) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o UpdateDashboardModuleRequest) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["id"] = o.Id
	if !IsNil(o.Name) {
		toSerialize["name"] = o.Name
	}
	if !IsNil(o.Description) {
		toSerialize["description"] = o.Description
	}
	if !IsNil(o.Statement) {
		toSerialize["statement"] = o.Statement
	}
	if !IsNil(o.Visualization) {
		toSerialize["visualization"] = o.Visualization
	}
	if !IsNil(o.Row) {
		toSerialize["row"] = o.Row
	}
	if !IsNil(o.Col) {
		toSerialize["col"] = o.Col
	}
	if !IsNil(o.NumColumns) {
		toSerialize["num_columns"] = o.NumColumns
	}
	if o.Options != nil {
		toSerialize["options"] = o.Options
	}
	if !IsNil(o.Question) {
		toSerialize["question"] = o.Question
	}
	if !IsNil(o.Interpretation) {
		toSerialize["interpretation"] = o.Interpretation
	}
	return toSerialize, nil
}

func (o *UpdateDashboardModuleRequest) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"id",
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

	varUpdateDashboardModuleRequest := _UpdateDashboardModuleRequest{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&varUpdateDashboardModuleRequest)

	if err != nil {
		return err
	}

	*o = UpdateDashboardModuleRequest(varUpdateDashboardModuleRequest)

	return err
}

type NullableUpdateDashboardModuleRequest struct {
	value *UpdateDashboardModuleRequest
	isSet bool
}

func (v NullableUpdateDashboardModuleRequest) Get() *UpdateDashboardModuleRequest {
	return v.value
}

func (v *NullableUpdateDashboardModuleRequest) Set(val *UpdateDashboardModuleRequest) {
	v.value = val
	v.isSet = true
}

func (v NullableUpdateDashboardModuleRequest) IsSet() bool {
	return v.isSet
}

func (v *NullableUpdateDashboardModuleRequest) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableUpdateDashboardModuleRequest(val *UpdateDashboardModuleRequest) *NullableUpdateDashboardModuleRequest {
	return &NullableUpdateDashboardModuleRequest{value: val, isSet: true}
}

func (v NullableUpdateDashboardModuleRequest) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableUpdateDashboardModuleRequest) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


