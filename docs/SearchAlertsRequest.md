# SearchAlertsRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**Kind** | Pointer to [**AlertKind**](AlertKind.md) |  | [optional] 
**Active** | Pointer to **bool** |  | [optional] 

## Methods

### NewSearchAlertsRequest

`func NewSearchAlertsRequest() *SearchAlertsRequest`

NewSearchAlertsRequest instantiates a new SearchAlertsRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSearchAlertsRequestWithDefaults

`func NewSearchAlertsRequestWithDefaults() *SearchAlertsRequest`

NewSearchAlertsRequestWithDefaults instantiates a new SearchAlertsRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SearchAlertsRequest) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SearchAlertsRequest) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SearchAlertsRequest) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SearchAlertsRequest) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *SearchAlertsRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SearchAlertsRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SearchAlertsRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SearchAlertsRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### GetKind

`func (o *SearchAlertsRequest) GetKind() AlertKind`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *SearchAlertsRequest) GetKindOk() (*AlertKind, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *SearchAlertsRequest) SetKind(v AlertKind)`

SetKind sets Kind field to given value.

### HasKind

`func (o *SearchAlertsRequest) HasKind() bool`

HasKind returns a boolean if a field has been set.

### GetActive

`func (o *SearchAlertsRequest) GetActive() bool`

GetActive returns the Active field if non-nil, zero value otherwise.

### GetActiveOk

`func (o *SearchAlertsRequest) GetActiveOk() (*bool, bool)`

GetActiveOk returns a tuple with the Active field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActive

`func (o *SearchAlertsRequest) SetActive(v bool)`

SetActive sets Active field to given value.

### HasActive

`func (o *SearchAlertsRequest) HasActive() bool`

HasActive returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


