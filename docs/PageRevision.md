# PageRevision

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Revision** | Pointer to **int64** |  | [optional] 
**Status** | Pointer to [**PageRevisionStatus**](PageRevisionStatus.md) |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**UpdatedAt** | Pointer to **time.Time** | When this revision was written. | [optional] 
**UpdatedBy** | Pointer to **string** |  | [optional] 
**ComponentCount** | Pointer to **int32** |  | [optional] 

## Methods

### NewPageRevision

`func NewPageRevision() *PageRevision`

NewPageRevision instantiates a new PageRevision object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageRevisionWithDefaults

`func NewPageRevisionWithDefaults() *PageRevision`

NewPageRevisionWithDefaults instantiates a new PageRevision object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRevision

`func (o *PageRevision) GetRevision() int64`

GetRevision returns the Revision field if non-nil, zero value otherwise.

### GetRevisionOk

`func (o *PageRevision) GetRevisionOk() (*int64, bool)`

GetRevisionOk returns a tuple with the Revision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRevision

`func (o *PageRevision) SetRevision(v int64)`

SetRevision sets Revision field to given value.

### HasRevision

`func (o *PageRevision) HasRevision() bool`

HasRevision returns a boolean if a field has been set.

### GetStatus

`func (o *PageRevision) GetStatus() PageRevisionStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *PageRevision) GetStatusOk() (*PageRevisionStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *PageRevision) SetStatus(v PageRevisionStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *PageRevision) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetName

`func (o *PageRevision) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *PageRevision) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *PageRevision) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *PageRevision) HasName() bool`

HasName returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *PageRevision) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *PageRevision) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *PageRevision) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *PageRevision) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetUpdatedBy

`func (o *PageRevision) GetUpdatedBy() string`

GetUpdatedBy returns the UpdatedBy field if non-nil, zero value otherwise.

### GetUpdatedByOk

`func (o *PageRevision) GetUpdatedByOk() (*string, bool)`

GetUpdatedByOk returns a tuple with the UpdatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedBy

`func (o *PageRevision) SetUpdatedBy(v string)`

SetUpdatedBy sets UpdatedBy field to given value.

### HasUpdatedBy

`func (o *PageRevision) HasUpdatedBy() bool`

HasUpdatedBy returns a boolean if a field has been set.

### GetComponentCount

`func (o *PageRevision) GetComponentCount() int32`

GetComponentCount returns the ComponentCount field if non-nil, zero value otherwise.

### GetComponentCountOk

`func (o *PageRevision) GetComponentCountOk() (*int32, bool)`

GetComponentCountOk returns a tuple with the ComponentCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComponentCount

`func (o *PageRevision) SetComponentCount(v int32)`

SetComponentCount sets ComponentCount field to given value.

### HasComponentCount

`func (o *PageRevision) HasComponentCount() bool`

HasComponentCount returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


