# Go API client for oden

The Oden Private Partner API exposes RESTful API endpoints for clients to get, create and update data on the Oden Platform.

The API is based on the OpenAPI 3.0 specification.
### Current Version
The URL, and host, for the current version is [https://api.oden.app/v2](https://api.oden.app/v2).

### Oden's Data Model
- **Organization**: This represents the Organization registered as an Oden customer. An organization has an associated collection of users, factories, lines, etc. This is the entity a specific authentication token is associated with.
- **Asset** or **Machinegroup**: Assets, or machinegroups, are collections of machines, which may either be a **Factory** or a **Line**:
  - **Factory**: Factories are collections of lines, representing a particular manufacturing location.
    - **Line**: Lines are collections of machines, often representing a particular production line. Lines may also have **Products** mapped to them, indicating what is currently being manufactured by the specific line.
      - **Machine**: Machines are the physical machines that make up a line
- **Product**: Products capture what entities a manufacturer produces
- **Interval**: An interval is a period of time that takes place on a manufacturing line and expresses some business concern. It's Oden's way of making metrics aggregatable, traceable, and relatable to a manufacturer.
  - **Run**: A run is a production interval that labels a period of production as being work on some single product
  - **Batch**: A batch is a production interval that represents a portion of a particular run
  - **State**: A state is an interval that tracks the availability or utilization of a line
    - **State Category**: A state category describes what state a line is in - such as ex. uptime, downtime, scrapping, etc.
    - **State Reason**: A state reason describes why a line is in a particular state - such as \"maintenance\" being a reason for the category \"downtime\".
  - **Custom**: A custom interval can track any other type of interval-based data a manufacturer might want to analyze. These are created on a per-factory basis.
- **Target**: Targets specify values and upper/lower thresholds for metrics when specific products are running on specific lines
- **Scrap/Yield**: Scrap/yield output specifies amount of produced product on a line during either a run or batch interval. Oden will categorize all output as either scrap or yield - as specified by the Scrap Yield Schema for a given factory. If you have other categories, like rework/blocked/off-grade, you must choose between categorizing those amounts as either good or bad production by specifying as scrap or yield. Clients may also add scrap codes (i.e., reasons) to a given Scrap Yield Data entry.
  - **Scrap Code**: A scrap code is a code that explains the reason for a scrap/yield raw data input - such as \"Rework\"
- **Quality Test**: Quality Tests are results of quality assurance tests done on site, and uploaded to Oden. They may be attached to a single Batch or Run.
- **Metric**: Known in factories as \"tags\", metrics are the raw data that is collected by Oden from the machines and devices on the factory floor.
- **Metric Group**: Metric groups are metrics that represent the same thing across different lines. They provide common display names for tags and allow labeling groups of tags as measuring key types of data like performance or production.
- **Maintenance Work Order**: A maintenance work order can be used to track work orders maintained in MaintainX and associate them with an Oden line. 

### Best Practices
Under the current implementation, the Oden API does not rate limit requests from clients.

However, rate limiting will be introduced in the near future and it is recommended that users design their API
clients to not exceed a request rate of **one per second**.

### Schema
All v2 API access is over HTTPS and accessed from https://api.oden.app/v2
All data is sent and received as JSON.

API requests with duplicate keys will process only the data for the first key detected and ignore the rest, so it's not recommended. Batching multiple messages in this way is currently not possible.
  - Example of duplicate key in JSON: {\"raw_data\":{\"scrap\":\"10\",\"scrap\":\"100\"}}

All timestamps are returned in [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601#Times) format:

  `YYYY-MM-DDTHH:MM:SSZ`

All durations are returned in [ISO 8601](https://en.wikipedia.org/wiki/ISO_8601#Times) format with the largest unit of time being the hour:

   `PT[n]H[n]M[n]S`

All timestamps sent to the API in POST requests should be in ISO 8601 format.
### HTTP Verbs
The ONLY HTTP call type (sometimes called *verb* or *method*) used within Oden's API is **POST**.
There are three actions supported via a **POST**; call, search, set, and delete, together supporting CRUD operations;
  - **search** requests are used to search for and *read* objects in the Oden Platform
      - All Oden Objects may be uniquely identified by some combination of, or a single, parameter.
        - Ex a `line` my be identified by either:
          - `id`
          - `name` AND `factory`
  - **set** requests are used to *create* or *update* objects
  - **delete** requests are used to *delete* objects. If a delete endpoint is not yet implemented for a given object, users may choose to update the values of a specific entity to null or 0 values.

### URI Components
All endpoints may be accessed with the URI pattern:
`https://api.oden.app/v2/{object}/{action}`

Where:
  - `object` is the name of the object being requested:
       - `factory`, `quality_test`, `interval`, `line`, etc...
  - `action` is the name of the action being requested
    - `search` , `set` , `delete`

e.g. `https://api.oden.app/v2/factory/search`

# Authentication
Clients can authenticate through the v2 API using a Token provided by Oden. Tokens are opaque strings similar to
[Bearer](https://swagger.io/docs/specification/authentication/bearer-authentication/) tokens that the client must
pass in the [HTTP Authorization request header](https://developer.mozilla.org/en-US/docs/Web/HTTP/Headers/Authorization) in every request.
The syntax is as follows:

`Authorization: <type> <credentials>`

Where \\<type\\> is \"Token\" and \\<credentials\\> is the Token string. For example:

`Authorization: Token tokenStringProvidedByOden`

Authenticating with an invalid Token will return `401 Unauthorized Error`.

Authenticating with a Token that is not authorized to read requested data will return `403 Forbidden Error`.

Some endpoints may require requests to be broken out by machinegroup (i.e., line or factory) and the number of
requests would scale accordingly. This multiplicity should be taken into consideration when deciding on the
frequency the API client makes requests to the Oden endpoints.

To authenticate in this [UI](https://api.oden.app/v2/ui/), click the Lock icon, and copy/paste the token into the Authorize box.


## Overview
This API client was generated by the [OpenAPI Generator](https://openapi-generator.tech) project.  By using the [OpenAPI-spec](https://www.openapis.org/) from a remote server, you can easily generate an API client.

- API version: 2.0.0
- Package version: 1.0.0
- Generator version: 7.23.0
- Build package: org.openapitools.codegen.languages.GoClientCodegen
For more information, please visit [https://oden.io/contact/](https://oden.io/contact/)

## Installation

Import the package in a go file in your project and run `go mod tidy`:

```go
import oden "github.com/odenio/oden-client-go"
```

To use a proxy, set the environment variable `HTTP_PROXY`:

```go
os.Setenv("HTTP_PROXY", "http://proxy_name:proxy_port")
```

## Configuration of Server URL

Default configuration comes with `Servers` field that contains server objects as defined in the OpenAPI specification.

### Select Server Configuration

For using other server than the one defined on index 0 set context value `oden.ContextServerIndex` of type `int`.

```go
ctx := context.WithValue(context.Background(), oden.ContextServerIndex, 1)
```

### Templated Server URL

Templated server URL is formatted using default variables from configuration or from context value `oden.ContextServerVariables` of type `map[string]string`.

```go
ctx := context.WithValue(context.Background(), oden.ContextServerVariables, map[string]string{
	"basePath": "v2",
})
```

Note, enum values are always validated and all unused variables are silently ignored.

### URLs Configuration per Operation

Each operation can use different server URL defined using `OperationServers` map in the `Configuration`.
An operation is uniquely identified by `"{classname}Service.{nickname}"` string.
Similar rules for overriding default operation server index and variables applies by using `oden.ContextOperationServerIndices` and `oden.ContextOperationServerVariables` context maps.

```go
ctx := context.WithValue(context.Background(), oden.ContextOperationServerIndices, map[string]int{
	"{classname}Service.{nickname}": 2,
})
ctx = context.WithValue(context.Background(), oden.ContextOperationServerVariables, map[string]map[string]string{
	"{classname}Service.{nickname}": {
		"port": "8443",
	},
})
```

## Documentation for API Endpoints

All URIs are relative to *https://api.oden.app*

Class | Method | HTTP request | Description
------------ | ------------- | ------------- | -------------
*ActionSchemasAPI* | [**DeleteActionSchema**](docs/ActionSchemasAPI.md#deleteactionschema) | **Post** /v2/action_schema/delete | Delete an action schema
*ActionSchemasAPI* | [**RestoreActionSchemaRevision**](docs/ActionSchemasAPI.md#restoreactionschemarevision) | **Post** /v2/action_schema_revision/restore | Restore an action schema to an earlier revision
*ActionSchemasAPI* | [**SearchActionSchemaRevisions**](docs/ActionSchemasAPI.md#searchactionschemarevisions) | **Post** /v2/action_schema_revision/search | List an action schema&#39;s revisions
*ActionSchemasAPI* | [**SearchActionSchemas**](docs/ActionSchemasAPI.md#searchactionschemas) | **Post** /v2/action_schema/search | Search action schemas
*ActionSchemasAPI* | [**SetActionSchema**](docs/ActionSchemasAPI.md#setactionschema) | **Post** /v2/action_schema/set | Create or update an action schema
*AlertsAPI* | [**DisableAlert**](docs/AlertsAPI.md#disablealert) | **Post** /v2/alert/disable | Disable a threshold alert
*AlertsAPI* | [**SearchAlerts**](docs/AlertsAPI.md#searchalerts) | **Post** /v2/alert/search | Search threshold alerts
*AlertsAPI* | [**SetAlert**](docs/AlertsAPI.md#setalert) | **Post** /v2/alert/set | Create or update a threshold alert
*CalculatedMetricsAPI* | [**DeleteCalculatedMetric**](docs/CalculatedMetricsAPI.md#deletecalculatedmetric) | **Post** /v2/calculated_metric/delete | Delete a calculated metric
*CalculatedMetricsAPI* | [**SearchCalculatedMetrics**](docs/CalculatedMetricsAPI.md#searchcalculatedmetrics) | **Post** /v2/calculated_metric/search | Search calculated metrics on a line
*CalculatedMetricsAPI* | [**SetCalculatedMetric**](docs/CalculatedMetricsAPI.md#setcalculatedmetric) | **Post** /v2/calculated_metric/set | Create or update a calculated metric
*DashboardsAPI* | [**ArchiveDashboard**](docs/DashboardsAPI.md#archivedashboard) | **Post** /v2/dashboard/archive | Archive a dashboard
*DashboardsAPI* | [**CloneDashboard**](docs/DashboardsAPI.md#clonedashboard) | **Post** /v2/dashboard/clone | Clone a dashboard into your organization
*DashboardsAPI* | [**CreateDashboard**](docs/DashboardsAPI.md#createdashboard) | **Post** /v2/dashboard/create | Create an empty dashboard
*DashboardsAPI* | [**CreateDashboardModule**](docs/DashboardsAPI.md#createdashboardmodule) | **Post** /v2/dashboard_module/create | Add an OQL module to a dashboard
*DashboardsAPI* | [**DeleteDashboardModule**](docs/DashboardsAPI.md#deletedashboardmodule) | **Post** /v2/dashboard_module/delete | Delete an OQL dashboard module
*DashboardsAPI* | [**ExecuteDashboard**](docs/DashboardsAPI.md#executedashboard) | **Post** /v2/dashboard/execute | Execute a dashboard
*DashboardsAPI* | [**GetDashboard**](docs/DashboardsAPI.md#getdashboard) | **Post** /v2/dashboard/get | Get a dashboard and its modules
*DashboardsAPI* | [**SearchDashboards**](docs/DashboardsAPI.md#searchdashboards) | **Post** /v2/dashboard/search | List the dashboards you can see
*DashboardsAPI* | [**UpdateDashboard**](docs/DashboardsAPI.md#updatedashboard) | **Post** /v2/dashboard/update | Update a dashboard&#39;s settings
*DashboardsAPI* | [**UpdateDashboardModule**](docs/DashboardsAPI.md#updatedashboardmodule) | **Post** /v2/dashboard_module/update | Update an OQL dashboard module
*IntervalsAPI* | [**BulkDeleteIntervals**](docs/IntervalsAPI.md#bulkdeleteintervals) | **Post** /v2/intervals/delete | Delete intervals in a time range
*IntervalsAPI* | [**BulkSetIntervals**](docs/IntervalsAPI.md#bulksetintervals) | **Post** /v2/intervals/set | Create a set of intervals
*IntervalsAPI* | [**BulkUpdateIntervals**](docs/IntervalsAPI.md#bulkupdateintervals) | **Post** /v2/intervals/update | Update a set of intervals
*IntervalsAPI* | [**DeleteInterval**](docs/IntervalsAPI.md#deleteinterval) | **Post** /v2/interval/delete | Delete an interval
*IntervalsAPI* | [**DeleteIntervalType**](docs/IntervalsAPI.md#deleteintervaltype) | **Post** /v2/interval_type/delete | Delete a custom interval type
*IntervalsAPI* | [**DeleteMetricIntervalTypeMapping**](docs/IntervalsAPI.md#deletemetricintervaltypemapping) | **Post** /v2/metric_interval_type_mapping/delete | Unmap a metric from its custom interval type
*IntervalsAPI* | [**SearchIntervalTypeLineWorkflows**](docs/IntervalsAPI.md#searchintervaltypelineworkflows) | **Post** /v2/interval_type_line_workflows/search | Search per-line workflows of custom interval types
*IntervalsAPI* | [**SearchIntervalTypes**](docs/IntervalsAPI.md#searchintervaltypes) | **Post** /v2/interval_type/search | Search interval types
*IntervalsAPI* | [**SearchIntervals**](docs/IntervalsAPI.md#searchintervals) | **Post** /v2/interval/search | Search intervals on a line
*IntervalsAPI* | [**SearchMetricIntervalTypeMappings**](docs/IntervalsAPI.md#searchmetricintervaltypemappings) | **Post** /v2/metric_interval_type_mapping/search | Search metric to custom interval type mappings
*IntervalsAPI* | [**SetInterval**](docs/IntervalsAPI.md#setinterval) | **Post** /v2/interval/set | Create or update an interval
*IntervalsAPI* | [**SetIntervalType**](docs/IntervalsAPI.md#setintervaltype) | **Post** /v2/interval_type/set | Create or update a custom interval type
*IntervalsAPI* | [**SetIntervalTypeLineWorkflows**](docs/IntervalsAPI.md#setintervaltypelineworkflows) | **Post** /v2/interval_type_line_workflows/set | Set per-line workflows of a custom interval type
*IntervalsAPI* | [**SetMetricIntervalTypeMapping**](docs/IntervalsAPI.md#setmetricintervaltypemapping) | **Post** /v2/metric_interval_type_mapping/set | Map a metric to a custom interval type
*IntervalsAPI* | [**UpdateInterval**](docs/IntervalsAPI.md#updateinterval) | **Post** /v2/interval/update | Update an interval
*LineAttributesAPI* | [**DeleteAttributeType**](docs/LineAttributesAPI.md#deleteattributetype) | **Post** /v2/attribute_type/delete | Delete a line attribute type
*LineAttributesAPI* | [**DeleteLineAttributes**](docs/LineAttributesAPI.md#deletelineattributes) | **Post** /v2/line_attributes/delete | Remove attribute values from a line
*LineAttributesAPI* | [**SearchAttributeTypes**](docs/LineAttributesAPI.md#searchattributetypes) | **Post** /v2/attribute_type/search | Search line attribute types
*LineAttributesAPI* | [**SearchLineAttributes**](docs/LineAttributesAPI.md#searchlineattributes) | **Post** /v2/line_attributes/search | Get the attribute values set on lines
*LineAttributesAPI* | [**SearchLinesByAttribute**](docs/LineAttributesAPI.md#searchlinesbyattribute) | **Post** /v2/line/search_by_attributes | Find lines by attribute value
*LineAttributesAPI* | [**SetAttributeType**](docs/LineAttributesAPI.md#setattributetype) | **Post** /v2/attribute_type/set | Create or update a line attribute type
*LineAttributesAPI* | [**SetLineAttributes**](docs/LineAttributesAPI.md#setlineattributes) | **Post** /v2/line_attributes/set | Set attribute values on a line
*MachineGroupsAPI* | [**SearchDevices**](docs/MachineGroupsAPI.md#searchdevices) | **Post** /v2/device/search | Search devices
*MachineGroupsAPI* | [**SearchFactories**](docs/MachineGroupsAPI.md#searchfactories) | **Post** /v2/factory/search | Search factories
*MachineGroupsAPI* | [**SearchLines**](docs/MachineGroupsAPI.md#searchlines) | **Post** /v2/line/search | Search production lines
*MachineGroupsAPI* | [**SearchMachines**](docs/MachineGroupsAPI.md#searchmachines) | **Post** /v2/machine/search | List the machines on a line
*MachineGroupsAPI* | [**SetDevice**](docs/MachineGroupsAPI.md#setdevice) | **Post** /v2/device/set | Create or update a device
*MachineGroupsAPI* | [**SetFactory**](docs/MachineGroupsAPI.md#setfactory) | **Post** /v2/factory/set | Create or update a factory
*MachineGroupsAPI* | [**SetLine**](docs/MachineGroupsAPI.md#setline) | **Post** /v2/line/set | Create or update a production line
*MachineGroupsAPI* | [**SetMachine**](docs/MachineGroupsAPI.md#setmachine) | **Post** /v2/machine/set | Create or update a machine on a line
*MaintenanceWorkOrdersAPI* | [**DeleteMaintenanceWorkOrder**](docs/MaintenanceWorkOrdersAPI.md#deletemaintenanceworkorder) | **Post** /v2/maintenance_work_order/delete | Delete a maintenance work order
*MaintenanceWorkOrdersAPI* | [**SearchMaintenanceWorkOrders**](docs/MaintenanceWorkOrdersAPI.md#searchmaintenanceworkorders) | **Post** /v2/maintenance_work_order/search | Search maintenance work orders
*MaintenanceWorkOrdersAPI* | [**SetMaintenanceWorkOrder**](docs/MaintenanceWorkOrdersAPI.md#setmaintenanceworkorder) | **Post** /v2/maintenance_work_order/set | Create or update a maintenance work order
*MetricGroupsAPI* | [**DeleteMetricGroup**](docs/MetricGroupsAPI.md#deletemetricgroup) | **Post** /v2/metric_group/delete | Delete a metric group
*MetricGroupsAPI* | [**DeleteMetricGroupMappings**](docs/MetricGroupsAPI.md#deletemetricgroupmappings) | **Post** /v2/metric_group_mappings/delete | Unmap metrics from metric groups
*MetricGroupsAPI* | [**SearchMetricGroups**](docs/MetricGroupsAPI.md#searchmetricgroups) | **Post** /v2/metric_group/search | Search metric groups
*MetricGroupsAPI* | [**SetMetricGroup**](docs/MetricGroupsAPI.md#setmetricgroup) | **Post** /v2/metric_group/set | Create or update a metric group
*MetricGroupsAPI* | [**SetMetricGroupLabels**](docs/MetricGroupsAPI.md#setmetricgrouplabels) | **Post** /v2/metric_group_labels/set | Replace a metric group&#39;s labels
*MetricGroupsAPI* | [**SetMetricGroupMappings**](docs/MetricGroupsAPI.md#setmetricgroupmappings) | **Post** /v2/metric_group_mappings/set | Map metrics into metric groups
*MetricsAPI* | [**DeleteMetrics**](docs/MetricsAPI.md#deletemetrics) | **Post** /v2/metrics/delete | Delete raw metrics from a line
*MetricsAPI* | [**SearchMetrics**](docs/MetricsAPI.md#searchmetrics) | **Post** /v2/metrics/search | Search metrics on a line
*MetricsAPI* | [**SearchUnmappedTags**](docs/MetricsAPI.md#searchunmappedtags) | **Post** /v2/unmapped_tag/search | Search the unmapped tags devices are streaming
*MetricsAPI* | [**SetMetrics**](docs/MetricsAPI.md#setmetrics) | **Post** /v2/metrics/set | Create or update raw metrics on a line
*OQLAPI* | [**DeleteOqlMacro**](docs/OQLAPI.md#deleteoqlmacro) | **Post** /v2/oql_macro/delete | Delete an OQL macro
*OQLAPI* | [**RestoreOqlMacroRevision**](docs/OQLAPI.md#restoreoqlmacrorevision) | **Post** /v2/oql_macro_revision/restore | Restore an OQL macro to an earlier revision
*OQLAPI* | [**RunOqlQuery**](docs/OQLAPI.md#runoqlquery) | **Post** /v2/oql/query | Run an OQL query
*OQLAPI* | [**SearchOqlMacroRevisions**](docs/OQLAPI.md#searchoqlmacrorevisions) | **Post** /v2/oql_macro_revision/search | List an OQL macro&#39;s revisions
*OQLAPI* | [**SearchOqlMacros**](docs/OQLAPI.md#searchoqlmacros) | **Post** /v2/oql_macro/search | Search OQL macros
*OQLAPI* | [**SetOqlMacro**](docs/OQLAPI.md#setoqlmacro) | **Post** /v2/oql_macro/set | Create or update an OQL macro
*PagesAPI* | [**DeletePage**](docs/PagesAPI.md#deletepage) | **Post** /v2/page/delete | Delete a page
*PagesAPI* | [**DeletePageComponentTemplate**](docs/PagesAPI.md#deletepagecomponenttemplate) | **Post** /v2/page_component_template/delete | Delete a page component template
*PagesAPI* | [**GetPage**](docs/PagesAPI.md#getpage) | **Post** /v2/page/get | Get a page&#39;s full configuration
*PagesAPI* | [**PublishPage**](docs/PagesAPI.md#publishpage) | **Post** /v2/page/publish | Publish a page revision
*PagesAPI* | [**RestorePageRevision**](docs/PagesAPI.md#restorepagerevision) | **Post** /v2/page_revision/restore | Restore an earlier page revision
*PagesAPI* | [**SearchPageComponentTemplates**](docs/PagesAPI.md#searchpagecomponenttemplates) | **Post** /v2/page_component_template/search | Search page component templates
*PagesAPI* | [**SearchPageRevisions**](docs/PagesAPI.md#searchpagerevisions) | **Post** /v2/page_revision/search | List a page&#39;s revisions
*PagesAPI* | [**SearchPageTemplates**](docs/PagesAPI.md#searchpagetemplates) | **Post** /v2/page_template/search | Search page templates
*PagesAPI* | [**SearchPages**](docs/PagesAPI.md#searchpages) | **Post** /v2/page/search | Search Page Builder pages
*PagesAPI* | [**SetPage**](docs/PagesAPI.md#setpage) | **Post** /v2/page/set | Create a page, or save a new revision of one
*PagesAPI* | [**SetPageComponentTemplate**](docs/PagesAPI.md#setpagecomponenttemplate) | **Post** /v2/page_component_template/set | Create or update a page component template
*ProcessAIAPI* | [**GetProcessAiConfig**](docs/ProcessAIAPI.md#getprocessaiconfig) | **Post** /v2/process_ai_config/search | Get the Process AI config for a line
*ProcessAIAPI* | [**SearchProcessAiConfigRevisions**](docs/ProcessAIAPI.md#searchprocessaiconfigrevisions) | **Post** /v2/process_ai_config_revisions/search | List revisions of a line&#39;s Process AI config
*ProcessAIAPI* | [**SetProcessAiConfig**](docs/ProcessAIAPI.md#setprocessaiconfig) | **Post** /v2/process_ai_config/set | Save and publish a line&#39;s Process AI config
*ProductAttributesAPI* | [**SearchProductAttributes**](docs/ProductAttributesAPI.md#searchproductattributes) | **Post** /v2/product_attribute/search | Search product attributes
*ProductAttributesAPI* | [**SetProductAttribute**](docs/ProductAttributesAPI.md#setproductattribute) | **Post** /v2/product_attribute/set | Create or update a product attribute
*ProductMappingsAPI* | [**DeleteProductMapping**](docs/ProductMappingsAPI.md#deleteproductmapping) | **Post** /v2/product_mapping/delete | Unmap a product from a line
*ProductMappingsAPI* | [**SearchProductMappings**](docs/ProductMappingsAPI.md#searchproductmappings) | **Post** /v2/product_mapping/search | Search product-to-line mappings
*ProductMappingsAPI* | [**SetProductMapping**](docs/ProductMappingsAPI.md#setproductmapping) | **Post** /v2/product_mapping/set | Map a product to a line
*ProductsAPI* | [**DeleteProduct**](docs/ProductsAPI.md#deleteproduct) | **Post** /v2/product/delete | Delete a product
*ProductsAPI* | [**SearchProducts**](docs/ProductsAPI.md#searchproducts) | **Post** /v2/product/search | Search products
*ProductsAPI* | [**SetProduct**](docs/ProductsAPI.md#setproduct) | **Post** /v2/product/set | Create or update a product
*QualityTestAPI* | [**BulkDeleteQualityTests**](docs/QualityTestAPI.md#bulkdeletequalitytests) | **Post** /v2/quality_tests/delete | Delete multiple quality tests
*QualityTestAPI* | [**DeleteQualityTest**](docs/QualityTestAPI.md#deletequalitytest) | **Post** /v2/quality_test/delete | Delete a quality test
*QualityTestAPI* | [**SearchQualitySchemas**](docs/QualityTestAPI.md#searchqualityschemas) | **Post** /v2/quality_schema/search | Search quality schemas for a factory
*QualityTestAPI* | [**SearchQualityTests**](docs/QualityTestAPI.md#searchqualitytests) | **Post** /v2/quality_test/search | Search quality tests
*QualityTestAPI* | [**SetQualitySchema**](docs/QualityTestAPI.md#setqualityschema) | **Post** /v2/quality_schema/set | Create or update an offline quality schema
*QualityTestAPI* | [**SetQualityTest**](docs/QualityTestAPI.md#setqualitytest) | **Post** /v2/quality_test/set | Create or update a quality test result
*ScrapYieldDataAPI* | [**DeleteScrapYield**](docs/ScrapYieldDataAPI.md#deletescrapyield) | **Post** /v2/scrap_yield/delete | Delete a scrap/yield record
*ScrapYieldDataAPI* | [**DeleteScrapYieldSchema**](docs/ScrapYieldDataAPI.md#deletescrapyieldschema) | **Post** /v2/scrap_yield_schema/delete | Delete a factory&#39;s scrap/yield schema
*ScrapYieldDataAPI* | [**SearchScrapCodes**](docs/ScrapYieldDataAPI.md#searchscrapcodes) | **Post** /v2/scrap_code/search | Search a factory&#39;s scrap codes
*ScrapYieldDataAPI* | [**SearchScrapYield**](docs/ScrapYieldDataAPI.md#searchscrapyield) | **Post** /v2/scrap_yield/search | Search scrap/yield records
*ScrapYieldDataAPI* | [**SearchScrapYieldSchemas**](docs/ScrapYieldDataAPI.md#searchscrapyieldschemas) | **Post** /v2/scrap_yield_schema/search | Get a factory&#39;s scrap/yield schema
*ScrapYieldDataAPI* | [**SetScrapCodes**](docs/ScrapYieldDataAPI.md#setscrapcodes) | **Post** /v2/scrap_codes/set | Create scrap codes for a factory
*ScrapYieldDataAPI* | [**SetScrapYield**](docs/ScrapYieldDataAPI.md#setscrapyield) | **Post** /v2/scrap_yield/set | Create or update a scrap/yield record
*ScrapYieldDataAPI* | [**SetScrapYieldSchema**](docs/ScrapYieldDataAPI.md#setscrapyieldschema) | **Post** /v2/scrap_yield_schema/set | Create or update a factory&#39;s scrap/yield schema
*ShiftsAPI* | [**DeleteShiftGroup**](docs/ShiftsAPI.md#deleteshiftgroup) | **Post** /v2/shift_group/delete | Delete a shift group and its shifts
*ShiftsAPI* | [**SearchShiftGroups**](docs/ShiftsAPI.md#searchshiftgroups) | **Post** /v2/shift_group/search | Search shift groups by id, line, or factory
*ShiftsAPI* | [**SetShiftGroup**](docs/ShiftsAPI.md#setshiftgroup) | **Post** /v2/shift_group/set | Create or update a shift group, its lines, and its shifts
*StatesAPI* | [**DeleteStateCategory**](docs/StatesAPI.md#deletestatecategory) | **Post** /v2/state_category/delete | Delete a state category
*StatesAPI* | [**DeleteStateReasons**](docs/StatesAPI.md#deletestatereasons) | **Post** /v2/state_reason/delete | Remove a state reason from one or more lines
*StatesAPI* | [**SearchStateCategories**](docs/StatesAPI.md#searchstatecategories) | **Post** /v2/state_category/search | Search state categories
*StatesAPI* | [**SearchStateReasons**](docs/StatesAPI.md#searchstatereasons) | **Post** /v2/state_reason/search | Search state reasons on one or more lines
*StatesAPI* | [**SetStateCategory**](docs/StatesAPI.md#setstatecategory) | **Post** /v2/state_category/set | Create or update a state category
*StatesAPI* | [**SetStateReasons**](docs/StatesAPI.md#setstatereasons) | **Post** /v2/state_reason/set | Create a state reason on one or more lines
*StatesAPI* | [**UpdateStateReasons**](docs/StatesAPI.md#updatestatereasons) | **Post** /v2/state_reason/update | Rename, activate or deactivate a state reason on one or more lines
*TargetsAPI* | [**BulkSetTargets**](docs/TargetsAPI.md#bulksettargets) | **Post** /v2/targets/set | Create or update many metric targets at once
*TargetsAPI* | [**DeleteTarget**](docs/TargetsAPI.md#deletetarget) | **Post** /v2/target/delete | Delete a metric target
*TargetsAPI* | [**SearchTargets**](docs/TargetsAPI.md#searchtargets) | **Post** /v2/target/search | Search metric targets
*TargetsAPI* | [**SetPerformanceTarget**](docs/TargetsAPI.md#setperformancetarget) | **Post** /v2/performance_target/set | Create or update a line&#39;s performance (rate) target for a product
*TargetsAPI* | [**SetTarget**](docs/TargetsAPI.md#settarget) | **Post** /v2/target/set | Create or update a metric target
*TurbineAPI* | [**DeleteOqlGeneratedMetric**](docs/TurbineAPI.md#deleteoqlgeneratedmetric) | **Post** /v2/oql_generated_metric/delete | Delete an OQL-generated metric
*TurbineAPI* | [**DeleteScheduledQuery**](docs/TurbineAPI.md#deletescheduledquery) | **Post** /v2/scheduled_query/delete | Delete a scheduled OQL query
*TurbineAPI* | [**SearchOqlGeneratedMetrics**](docs/TurbineAPI.md#searchoqlgeneratedmetrics) | **Post** /v2/oql_generated_metric/search | Search OQL-generated metrics
*TurbineAPI* | [**SearchScheduledQueries**](docs/TurbineAPI.md#searchscheduledqueries) | **Post** /v2/scheduled_query/search | Search scheduled OQL queries
*TurbineAPI* | [**SearchScheduledQueryTasks**](docs/TurbineAPI.md#searchscheduledquerytasks) | **Post** /v2/scheduled_query_task/search | Search scheduled query executions
*TurbineAPI* | [**SetOqlGeneratedMetric**](docs/TurbineAPI.md#setoqlgeneratedmetric) | **Post** /v2/oql_generated_metric/set | Create or update an OQL-generated metric
*TurbineAPI* | [**SetScheduledQuery**](docs/TurbineAPI.md#setscheduledquery) | **Post** /v2/scheduled_query/set | Create or update a scheduled OQL query
*UsersAPI* | [**CreateFactoryUser**](docs/UsersAPI.md#createfactoryuser) | **Post** /v2/factory_user/create | Create an operator or monitor login for a factory
*UsersAPI* | [**CreateUser**](docs/UsersAPI.md#createuser) | **Post** /v2/user/create | Create a user and email them an invite
*UsersAPI* | [**DeleteUser**](docs/UsersAPI.md#deleteuser) | **Post** /v2/user/delete | Delete a user
*UsersAPI* | [**ResendUserInvite**](docs/UsersAPI.md#resenduserinvite) | **Post** /v2/user_invite/resend | Email a user a new invite
*UsersAPI* | [**SearchUsers**](docs/UsersAPI.md#searchusers) | **Post** /v2/user/search | Search the users of your organization
*UsersAPI* | [**UpdateFactoryUser**](docs/UsersAPI.md#updatefactoryuser) | **Post** /v2/factory_user/update | Change the username, password or factory of an operator or monitor login
*UsersAPI* | [**UpdateUser**](docs/UsersAPI.md#updateuser) | **Post** /v2/user/update | Grant or remove a user&#39;s organization admin status
*WindowedMetricsAPI* | [**DeleteWindowedMetric**](docs/WindowedMetricsAPI.md#deletewindowedmetric) | **Post** /v2/windowed_metric/delete | Delete a windowed metric
*WindowedMetricsAPI* | [**SearchWindowedMetricTemplateFunctions**](docs/WindowedMetricsAPI.md#searchwindowedmetrictemplatefunctions) | **Post** /v2/windowed_metric_template_function/search | List windowed metric template functions
*WindowedMetricsAPI* | [**SearchWindowedMetrics**](docs/WindowedMetricsAPI.md#searchwindowedmetrics) | **Post** /v2/windowed_metric/search | Search windowed metrics on a line


## Documentation For Models

 - [ActionSchema](docs/ActionSchema.md)
 - [ActionSchemaRevision](docs/ActionSchemaRevision.md)
 - [Alert](docs/Alert.md)
 - [AlertBound](docs/AlertBound.md)
 - [AlertKind](docs/AlertKind.md)
 - [AlertSubscription](docs/AlertSubscription.md)
 - [AttributeType](docs/AttributeType.md)
 - [BatchMetadata](docs/BatchMetadata.md)
 - [BulkDeleteIntervals200Response](docs/BulkDeleteIntervals200Response.md)
 - [BulkDeleteQualityTestsRequest](docs/BulkDeleteQualityTestsRequest.md)
 - [BulkSetTargetsRequest](docs/BulkSetTargetsRequest.md)
 - [BulkUpdateIntervals200Response](docs/BulkUpdateIntervals200Response.md)
 - [BulkUpdateIntervals200ResponseFailedIntervalsInner](docs/BulkUpdateIntervals200ResponseFailedIntervalsInner.md)
 - [CalculatedMetric](docs/CalculatedMetric.md)
 - [CloneDashboardRequest](docs/CloneDashboardRequest.md)
 - [CreateDashboardModuleRequest](docs/CreateDashboardModuleRequest.md)
 - [CreateDashboardRequest](docs/CreateDashboardRequest.md)
 - [CreateFactoryUserRequest](docs/CreateFactoryUserRequest.md)
 - [CreateUserRequest](docs/CreateUserRequest.md)
 - [CustomMetadata](docs/CustomMetadata.md)
 - [Dashboard](docs/Dashboard.md)
 - [DashboardColumnSpec](docs/DashboardColumnSpec.md)
 - [DashboardExecuteFilters](docs/DashboardExecuteFilters.md)
 - [DashboardExecuteFiltersCustomIntervalsInner](docs/DashboardExecuteFiltersCustomIntervalsInner.md)
 - [DashboardExecuteFiltersLinesInner](docs/DashboardExecuteFiltersLinesInner.md)
 - [DashboardExecuteFiltersStates](docs/DashboardExecuteFiltersStates.md)
 - [DashboardExecuteFiltersStatesStateCategoryAndReasonsInner](docs/DashboardExecuteFiltersStatesStateCategoryAndReasonsInner.md)
 - [DashboardExecuteRange](docs/DashboardExecuteRange.md)
 - [DashboardExecuteRequest](docs/DashboardExecuteRequest.md)
 - [DashboardExecuteResult](docs/DashboardExecuteResult.md)
 - [DashboardExecuteResultRange](docs/DashboardExecuteResultRange.md)
 - [DashboardModule](docs/DashboardModule.md)
 - [DashboardUsergroupsInner](docs/DashboardUsergroupsInner.md)
 - [DashboardVariable](docs/DashboardVariable.md)
 - [DeleteCalculatedMetricRequest](docs/DeleteCalculatedMetricRequest.md)
 - [DeleteLineAttributesRequest](docs/DeleteLineAttributesRequest.md)
 - [DeleteMetricGroupRequest](docs/DeleteMetricGroupRequest.md)
 - [DeleteMetricIntervalTypeMappingRequest](docs/DeleteMetricIntervalTypeMappingRequest.md)
 - [DeleteMetricsRequest](docs/DeleteMetricsRequest.md)
 - [DeleteShiftGroup200Response](docs/DeleteShiftGroup200Response.md)
 - [DeleteShiftGroupRequest](docs/DeleteShiftGroupRequest.md)
 - [DeleteStateReasonsRequest](docs/DeleteStateReasonsRequest.md)
 - [DeleteUser200Response](docs/DeleteUser200Response.md)
 - [Device](docs/Device.md)
 - [DeviceTags](docs/DeviceTags.md)
 - [DeviceTagsDevice](docs/DeviceTagsDevice.md)
 - [Factory](docs/Factory.md)
 - [GenericError](docs/GenericError.md)
 - [GetDashboardRequest](docs/GetDashboardRequest.md)
 - [GetPageRequest](docs/GetPageRequest.md)
 - [GetProcessAiConfigRequest](docs/GetProcessAiConfigRequest.md)
 - [Interval](docs/Interval.md)
 - [IntervalBulkCreate](docs/IntervalBulkCreate.md)
 - [IntervalBulkDelete](docs/IntervalBulkDelete.md)
 - [IntervalBulkUpdate](docs/IntervalBulkUpdate.md)
 - [IntervalMetadata](docs/IntervalMetadata.md)
 - [IntervalType](docs/IntervalType.md)
 - [IntervalTypeLineWorkflow](docs/IntervalTypeLineWorkflow.md)
 - [IntervalTypeSet](docs/IntervalTypeSet.md)
 - [IntervalTypeWorkflowType](docs/IntervalTypeWorkflowType.md)
 - [Line](docs/Line.md)
 - [LineAttribute](docs/LineAttribute.md)
 - [Machine](docs/Machine.md)
 - [MaintenanceWorkOrder](docs/MaintenanceWorkOrder.md)
 - [Match](docs/Match.md)
 - [Metric](docs/Metric.md)
 - [MetricGroup](docs/MetricGroup.md)
 - [MetricGroupLabel](docs/MetricGroupLabel.md)
 - [MetricGroupMapping](docs/MetricGroupMapping.md)
 - [MetricIntervalTypeMapping](docs/MetricIntervalTypeMapping.md)
 - [MetricType](docs/MetricType.md)
 - [OQLGeneratedMetric](docs/OQLGeneratedMetric.md)
 - [OQLMacro](docs/OQLMacro.md)
 - [OQLMacroRevision](docs/OQLMacroRevision.md)
 - [OQLQuery](docs/OQLQuery.md)
 - [Page](docs/Page.md)
 - [PageComponent](docs/PageComponent.md)
 - [PageComponentTemplate](docs/PageComponentTemplate.md)
 - [PageRevision](docs/PageRevision.md)
 - [PageRevisionStatus](docs/PageRevisionStatus.md)
 - [PageTemplate](docs/PageTemplate.md)
 - [ParameterError](docs/ParameterError.md)
 - [ProcessAIConfig](docs/ProcessAIConfig.md)
 - [Product](docs/Product.md)
 - [ProductAttribute](docs/ProductAttribute.md)
 - [ProductMapping](docs/ProductMapping.md)
 - [PublishPageRequest](docs/PublishPageRequest.md)
 - [QualitySchema](docs/QualitySchema.md)
 - [QualityTest](docs/QualityTest.md)
 - [RestoreActionSchemaRevisionRequest](docs/RestoreActionSchemaRevisionRequest.md)
 - [RestoreOqlMacroRevisionRequest](docs/RestoreOqlMacroRevisionRequest.md)
 - [RestorePageRevisionRequest](docs/RestorePageRevisionRequest.md)
 - [RunMetadata](docs/RunMetadata.md)
 - [ScheduledQuery](docs/ScheduledQuery.md)
 - [ScheduledQueryTask](docs/ScheduledQueryTask.md)
 - [ScheduledQueryTaskStatus](docs/ScheduledQueryTaskStatus.md)
 - [ScrapCode](docs/ScrapCode.md)
 - [ScrapYieldData](docs/ScrapYieldData.md)
 - [ScrapYieldSchema](docs/ScrapYieldSchema.md)
 - [SearchAlertsRequest](docs/SearchAlertsRequest.md)
 - [SearchCalculatedMetricsRequest](docs/SearchCalculatedMetricsRequest.md)
 - [SearchDashboardsRequest](docs/SearchDashboardsRequest.md)
 - [SearchDevicesRequest](docs/SearchDevicesRequest.md)
 - [SearchIntervalTypeLineWorkflowsRequest](docs/SearchIntervalTypeLineWorkflowsRequest.md)
 - [SearchLineAttributes200ResponseInner](docs/SearchLineAttributes200ResponseInner.md)
 - [SearchLineAttributesRequest](docs/SearchLineAttributesRequest.md)
 - [SearchLines400Response](docs/SearchLines400Response.md)
 - [SearchLines409Response](docs/SearchLines409Response.md)
 - [SearchLines500Response](docs/SearchLines500Response.md)
 - [SearchLinesByAttributeRequest](docs/SearchLinesByAttributeRequest.md)
 - [SearchLinesByAttributeRequestConditionsInner](docs/SearchLinesByAttributeRequestConditionsInner.md)
 - [SearchMachinesRequest](docs/SearchMachinesRequest.md)
 - [SearchMaintenanceWorkOrdersRequest](docs/SearchMaintenanceWorkOrdersRequest.md)
 - [SearchMetricIntervalTypeMappingsRequest](docs/SearchMetricIntervalTypeMappingsRequest.md)
 - [SearchMetricsRequest](docs/SearchMetricsRequest.md)
 - [SearchOqlGeneratedMetricsRequest](docs/SearchOqlGeneratedMetricsRequest.md)
 - [SearchOqlMacroRevisionsRequest](docs/SearchOqlMacroRevisionsRequest.md)
 - [SearchOqlMacrosRequest](docs/SearchOqlMacrosRequest.md)
 - [SearchPageRevisionsRequest](docs/SearchPageRevisionsRequest.md)
 - [SearchPagesRequest](docs/SearchPagesRequest.md)
 - [SearchProcessAiConfigRevisionsRequest](docs/SearchProcessAiConfigRevisionsRequest.md)
 - [SearchScheduledQueriesRequest](docs/SearchScheduledQueriesRequest.md)
 - [SearchScheduledQueryTasksRequest](docs/SearchScheduledQueryTasksRequest.md)
 - [SearchScrapCodesRequest](docs/SearchScrapCodesRequest.md)
 - [SearchScrapYieldRequest](docs/SearchScrapYieldRequest.md)
 - [SearchShiftGroupsRequest](docs/SearchShiftGroupsRequest.md)
 - [SearchUnmappedTagsRequest](docs/SearchUnmappedTagsRequest.md)
 - [SearchUnmappedTagsRequestDevicesInner](docs/SearchUnmappedTagsRequestDevicesInner.md)
 - [SearchUsersRequest](docs/SearchUsersRequest.md)
 - [SearchWindowedMetricTemplateFunctionsRequest](docs/SearchWindowedMetricTemplateFunctionsRequest.md)
 - [SetActionSchemaRequest](docs/SetActionSchemaRequest.md)
 - [SetAlertRequest](docs/SetAlertRequest.md)
 - [SetAlertRequestSubscriptions](docs/SetAlertRequestSubscriptions.md)
 - [SetCalculatedMetricRequest](docs/SetCalculatedMetricRequest.md)
 - [SetCalculatedMetricRequestComponentsInner](docs/SetCalculatedMetricRequestComponentsInner.md)
 - [SetCalculatedMetricRequestMachine](docs/SetCalculatedMetricRequestMachine.md)
 - [SetDeviceRequest](docs/SetDeviceRequest.md)
 - [SetFactoryRequest](docs/SetFactoryRequest.md)
 - [SetIntervalTypeLineWorkflowsRequest](docs/SetIntervalTypeLineWorkflowsRequest.md)
 - [SetIntervalTypeLineWorkflowsRequestWorkflowsInner](docs/SetIntervalTypeLineWorkflowsRequestWorkflowsInner.md)
 - [SetLineAttributesRequest](docs/SetLineAttributesRequest.md)
 - [SetLineRequest](docs/SetLineRequest.md)
 - [SetMachineRequest](docs/SetMachineRequest.md)
 - [SetMetricGroupLabelsRequest](docs/SetMetricGroupLabelsRequest.md)
 - [SetMetricGroupMappingsRequest](docs/SetMetricGroupMappingsRequest.md)
 - [SetMetricGroupRequest](docs/SetMetricGroupRequest.md)
 - [SetMetricIntervalTypeMappingRequest](docs/SetMetricIntervalTypeMappingRequest.md)
 - [SetMetricsRequest](docs/SetMetricsRequest.md)
 - [SetMetricsRequestMetricsInner](docs/SetMetricsRequestMetricsInner.md)
 - [SetOqlMacroRequest](docs/SetOqlMacroRequest.md)
 - [SetPageRequest](docs/SetPageRequest.md)
 - [SetPageRequestComponentsInner](docs/SetPageRequestComponentsInner.md)
 - [SetPageRequestLabelsInner](docs/SetPageRequestLabelsInner.md)
 - [SetPerformanceTargetRequest](docs/SetPerformanceTargetRequest.md)
 - [SetProcessAiConfigRequest](docs/SetProcessAiConfigRequest.md)
 - [SetScrapCodesRequest](docs/SetScrapCodesRequest.md)
 - [SetScrapCodesRequestScrapCodesInner](docs/SetScrapCodesRequestScrapCodesInner.md)
 - [SetScrapYieldRequest](docs/SetScrapYieldRequest.md)
 - [Shift](docs/Shift.md)
 - [ShiftGroup](docs/ShiftGroup.md)
 - [StateCategory](docs/StateCategory.md)
 - [StateCategoryDetail](docs/StateCategoryDetail.md)
 - [StateCategorySearch](docs/StateCategorySearch.md)
 - [StateCategorySet](docs/StateCategorySet.md)
 - [StateCategoryType](docs/StateCategoryType.md)
 - [StateMetadata](docs/StateMetadata.md)
 - [StateReason](docs/StateReason.md)
 - [StateReasonDetail](docs/StateReasonDetail.md)
 - [StateReasonSearch](docs/StateReasonSearch.md)
 - [StateReasonSet](docs/StateReasonSet.md)
 - [Target](docs/Target.md)
 - [Unit](docs/Unit.md)
 - [UpdateDashboardModuleRequest](docs/UpdateDashboardModuleRequest.md)
 - [UpdateDashboardRequest](docs/UpdateDashboardRequest.md)
 - [UpdateFactoryUserRequest](docs/UpdateFactoryUserRequest.md)
 - [UpdateStateReasonsRequest](docs/UpdateStateReasonsRequest.md)
 - [UpdateUserRequest](docs/UpdateUserRequest.md)
 - [User](docs/User.md)
 - [UserTeam](docs/UserTeam.md)
 - [UserType](docs/UserType.md)
 - [WindowedMetric](docs/WindowedMetric.md)
 - [WindowedMetricSourceMetricsInner](docs/WindowedMetricSourceMetricsInner.md)
 - [WindowedMetricTemplateFunction](docs/WindowedMetricTemplateFunction.md)
 - [WorkflowMode](docs/WorkflowMode.md)


## Documentation For Authorization


Authentication schemes defined for the API:
### APIKeyAuth

- **Type**: API key
- **API key parameter name**: Authorization
- **Location**: HTTP header

Note, each API key must be added to a map of `map[string]APIKey` where the key is: APIKeyAuth and passed in as the auth context for each request.

Example

```go
auth := context.WithValue(
		context.Background(),
		oden.ContextAPIKeys,
		map[string]oden.APIKey{
			"APIKeyAuth": {Key: "API_KEY_STRING"},
		},
	)
r, err := client.Service.Operation(auth, args)
```


## Documentation for Utility Methods

Due to the fact that model structure members are all pointers, this package contains
a number of utility functions to easily obtain pointers to values of basic types.
Each of these functions takes a value of the given basic type and returns a pointer to it:

* `PtrBool`
* `PtrInt`
* `PtrInt32`
* `PtrInt64`
* `PtrFloat`
* `PtrFloat32`
* `PtrFloat64`
* `PtrString`
* `PtrTime`

## Author

support@oden.io

