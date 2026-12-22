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

// checks if the DashboardModule type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &DashboardModule{}

// DashboardModule An OQL (v2) dashboard module.
type DashboardModule struct {
	Id string `json:"id"`
	DashboardId string `json:"dashboard_id"`
	Name string `json:"name"`
	Description NullableString `json:"description,omitempty"`
	// The module's OQL.
	Statement string `json:"statement"`
	// Visualization type, e.g. `table`, `line_chart`, `bar`.
	Visualization string `json:"visualization"`
	Row int32 `json:"row"`
	// 0-based column.
	Col int32 `json:"col"`
	// Columns the module spans.
	NumColumns int32 `json:"num_columns"`
	// Visualization options (any JSON value, usually an object).
	Options interface{} `json:"options,omitempty"`
	// Oden-admin only.
	Question NullableString `json:"question,omitempty"`
	// Oden-admin only.
	Interpretation NullableString `json:"interpretation,omitempty"`
}

type _DashboardModule DashboardModule

// NewDashboardModule instantiates a new DashboardModule object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewDashboardModule(id string, dashboardId string, name string, statement string, visualization string, row int32, col int32, numColumns int32) *DashboardModule {
	this := DashboardModule{}
	this.Id = id
	this.DashboardId = dashboardId
	this.Name = name
	this.Statement = statement
	this.Visualization = visualization
	this.Row = row
	this.Col = col
	this.NumColumns = numColumns
	return &this
}

// NewDashboardModuleWithDefaults instantiates a new DashboardModule object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewDashboardModuleWithDefaults() *DashboardModule {
	this := DashboardModule{}
	return &this
}

// GetId returns the Id field value
func (o *DashboardModule) GetId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *DashboardModule) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value
func (o *DashboardModule) SetId(v string) {
	o.Id = v
}

// GetDashboardId returns the DashboardId field value
func (o *DashboardModule) GetDashboardId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.DashboardId
}

// GetDashboardIdOk returns a tuple with the DashboardId field value
// and a boolean to check if the value has been set.
func (o *DashboardModule) GetDashboardIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DashboardId, true
}

// SetDashboardId sets field value
func (o *DashboardModule) SetDashboardId(v string) {
	o.DashboardId = v
}

// GetName returns the Name field value
func (o *DashboardModule) GetName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *DashboardModule) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value
func (o *DashboardModule) SetName(v string) {
	o.Name = v
}

// GetDescription returns the Description field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *DashboardModule) GetDescription() string {
	if o == nil || IsNil(o.Description.Get()) {
		var ret string
		return ret
	}
	return *o.Description.Get()
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *DashboardModule) GetDescriptionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Description.Get(), o.Description.IsSet()
}

// HasDescription returns a boolean if a field has been set.
func (o *DashboardModule) HasDescription() bool {
	if o != nil && o.Description.IsSet() {
		return true
	}

	return false
}

// SetDescription gets a reference to the given NullableString and assigns it to the Description field.
func (o *DashboardModule) SetDescription(v string) {
	o.Description.Set(&v)
}
// SetDescriptionNil sets the value for Description to be an explicit nil
func (o *DashboardModule) SetDescriptionNil() {
	o.Description.Set(nil)
}

// UnsetDescription ensures that no value is present for Description, not even an explicit nil
func (o *DashboardModule) UnsetDescription() {
	o.Description.Unset()
}

// GetStatement returns the Statement field value
func (o *DashboardModule) GetStatement() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Statement
}

// GetStatementOk returns a tuple with the Statement field value
// and a boolean to check if the value has been set.
func (o *DashboardModule) GetStatementOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Statement, true
}

// SetStatement sets field value
func (o *DashboardModule) SetStatement(v string) {
	o.Statement = v
}

// GetVisualization returns the Visualization field value
func (o *DashboardModule) GetVisualization() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Visualization
}

// GetVisualizationOk returns a tuple with the Visualization field value
// and a boolean to check if the value has been set.
func (o *DashboardModule) GetVisualizationOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Visualization, true
}

// SetVisualization sets field value
func (o *DashboardModule) SetVisualization(v string) {
	o.Visualization = v
}

// GetRow returns the Row field value
func (o *DashboardModule) GetRow() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Row
}

// GetRowOk returns a tuple with the Row field value
// and a boolean to check if the value has been set.
func (o *DashboardModule) GetRowOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Row, true
}

// SetRow sets field value
func (o *DashboardModule) SetRow(v int32) {
	o.Row = v
}

// GetCol returns the Col field value
func (o *DashboardModule) GetCol() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Col
}

// GetColOk returns a tuple with the Col field value
// and a boolean to check if the value has been set.
func (o *DashboardModule) GetColOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Col, true
}

// SetCol sets field value
func (o *DashboardModule) SetCol(v int32) {
	o.Col = v
}

// GetNumColumns returns the NumColumns field value
func (o *DashboardModule) GetNumColumns() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.NumColumns
}

// GetNumColumnsOk returns a tuple with the NumColumns field value
// and a boolean to check if the value has been set.
func (o *DashboardModule) GetNumColumnsOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.NumColumns, true
}

// SetNumColumns sets field value
func (o *DashboardModule) SetNumColumns(v int32) {
	o.NumColumns = v
}

// GetOptions returns the Options field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *DashboardModule) GetOptions() interface{} {
	if o == nil {
		var ret interface{}
		return ret
	}
	return o.Options
}

// GetOptionsOk returns a tuple with the Options field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *DashboardModule) GetOptionsOk() (*interface{}, bool) {
	if o == nil || IsNil(o.Options) {
		return nil, false
	}
	return &o.Options, true
}

// HasOptions returns a boolean if a field has been set.
func (o *DashboardModule) HasOptions() bool {
	if o != nil && !IsNil(o.Options) {
		return true
	}

	return false
}

// SetOptions gets a reference to the given interface{} and assigns it to the Options field.
func (o *DashboardModule) SetOptions(v interface{}) {
	o.Options = v
}

// GetQuestion returns the Question field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *DashboardModule) GetQuestion() string {
	if o == nil || IsNil(o.Question.Get()) {
		var ret string
		return ret
	}
	return *o.Question.Get()
}

// GetQuestionOk returns a tuple with the Question field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *DashboardModule) GetQuestionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Question.Get(), o.Question.IsSet()
}

// HasQuestion returns a boolean if a field has been set.
func (o *DashboardModule) HasQuestion() bool {
	if o != nil && o.Question.IsSet() {
		return true
	}

	return false
}

// SetQuestion gets a reference to the given NullableString and assigns it to the Question field.
func (o *DashboardModule) SetQuestion(v string) {
	o.Question.Set(&v)
}
// SetQuestionNil sets the value for Question to be an explicit nil
func (o *DashboardModule) SetQuestionNil() {
	o.Question.Set(nil)
}

// UnsetQuestion ensures that no value is present for Question, not even an explicit nil
func (o *DashboardModule) UnsetQuestion() {
	o.Question.Unset()
}

// GetInterpretation returns the Interpretation field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *DashboardModule) GetInterpretation() string {
	if o == nil || IsNil(o.Interpretation.Get()) {
		var ret string
		return ret
	}
	return *o.Interpretation.Get()
}

// GetInterpretationOk returns a tuple with the Interpretation field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *DashboardModule) GetInterpretationOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Interpretation.Get(), o.Interpretation.IsSet()
}

// HasInterpretation returns a boolean if a field has been set.
func (o *DashboardModule) HasInterpretation() bool {
	if o != nil && o.Interpretation.IsSet() {
		return true
	}

	return false
}

// SetInterpretation gets a reference to the given NullableString and assigns it to the Interpretation field.
func (o *DashboardModule) SetInterpretation(v string) {
	o.Interpretation.Set(&v)
}
// SetInterpretationNil sets the value for Interpretation to be an explicit nil
func (o *DashboardModule) SetInterpretationNil() {
	o.Interpretation.Set(nil)
}

// UnsetInterpretation ensures that no value is present for Interpretation, not even an explicit nil
func (o *DashboardModule) UnsetInterpretation() {
	o.Interpretation.Unset()
}

func (o DashboardModule) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DashboardModule) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["id"] = o.Id
	toSerialize["dashboard_id"] = o.DashboardId
	toSerialize["name"] = o.Name
	if o.Description.IsSet() {
		toSerialize["description"] = o.Description.Get()
	}
	toSerialize["statement"] = o.Statement
	toSerialize["visualization"] = o.Visualization
	toSerialize["row"] = o.Row
	toSerialize["col"] = o.Col
	toSerialize["num_columns"] = o.NumColumns
	if o.Options != nil {
		toSerialize["options"] = o.Options
	}
	if o.Question.IsSet() {
		toSerialize["question"] = o.Question.Get()
	}
	if o.Interpretation.IsSet() {
		toSerialize["interpretation"] = o.Interpretation.Get()
	}
	return toSerialize, nil
}

func (o *DashboardModule) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"id",
		"dashboard_id",
		"name",
		"statement",
		"visualization",
		"row",
		"col",
		"num_columns",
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

	varDashboardModule := _DashboardModule{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&varDashboardModule)

	if err != nil {
		return err
	}

	*o = DashboardModule(varDashboardModule)

	return err
}

type NullableDashboardModule struct {
	value *DashboardModule
	isSet bool
}

func (v NullableDashboardModule) Get() *DashboardModule {
	return v.value
}

func (v *NullableDashboardModule) Set(val *DashboardModule) {
	v.value = val
	v.isSet = true
}

func (v NullableDashboardModule) IsSet() bool {
	return v.isSet
}

func (v *NullableDashboardModule) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableDashboardModule(val *DashboardModule) *NullableDashboardModule {
	return &NullableDashboardModule{value: val, isSet: true}
}

func (v NullableDashboardModule) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableDashboardModule) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


