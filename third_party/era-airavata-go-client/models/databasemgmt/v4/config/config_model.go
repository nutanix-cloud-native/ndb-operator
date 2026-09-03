/*
 * Generated file models/databasemgmt/v4/config/config_model.go.
 *
 * Product version: 1.0.0
 *
 * Part of the NDB APIs
 *
 * (c) 2026 Nutanix Inc.  All rights reserved
 *
 */

/*
  Module databasemgmt.v4.config of NDB APIs
*/
package config
import (
  "bytes"
  import2 "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/models/common/v1/config"
  import1 "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/models/common/v1/response"
  import4 "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/models/databasemgmt/v4/error"
  "encoding/json"
  "errors"
  "fmt"
  import5 "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/models/networking/v4/config"
  import3 "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/models/prism/v4/config"
  "time"
)

type Cluster struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  The credential to access the Cluster which is base64 encoded client certificate. This field is write-only.
  */
  Credential *string `json:"credential,omitempty"`
  /*
  Description of the Cluster
  */
  Description *string `json:"description,omitempty"`
  /*
  Endpoint of the Cluster
  */
  Endpoint *string `json:"endpoint,omitempty"`
  /*
  A globally unique identifier of an instance that is suitable for external consumption.
  */
  ExtId *string `json:"extId,omitempty"`
  /*
  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
  */
  Links []import1.ApiLink `json:"links,omitempty"`
  /*
  Name of the Cluster
  */
  Name *string `json:"name,omitempty"`
  /*
  Username of the user who registered the cluster
  */
  RegisteredBy *string `json:"registeredBy,omitempty"`
  /*
  Timestamp when the cluster was registered
  */
  RegisteredOn *time.Time `json:"registeredOn,omitempty"`
  
  Status *ClusterStatus `json:"status,omitempty"`
  /*
  Storage Classes of the Cluster
  */
  StorageClasses []string `json:"storageClasses,omitempty"`
  /*
  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this Id to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
  */
  TenantId *string `json:"tenantId,omitempty"`
  
  Type *ClusterType `json:"type,omitempty"`
  /*
  Version of the Cluster
  */
  Version *string `json:"version,omitempty"`
}

func (p *Cluster) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias Cluster

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *Cluster) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias Cluster
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewCluster()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.Credential != nil {
        p.Credential = known.Credential
    }
    if known.Description != nil {
        p.Description = known.Description
    }
    if known.Endpoint != nil {
        p.Endpoint = known.Endpoint
    }
    if known.ExtId != nil {
        p.ExtId = known.ExtId
    }
    if known.Links != nil {
        p.Links = known.Links
    }
    if known.Name != nil {
        p.Name = known.Name
    }
    if known.RegisteredBy != nil {
        p.RegisteredBy = known.RegisteredBy
    }
    if known.RegisteredOn != nil {
        p.RegisteredOn = known.RegisteredOn
    }
    if known.Status != nil {
        p.Status = known.Status
    }
    if known.StorageClasses != nil {
        p.StorageClasses = known.StorageClasses
    }
    if known.TenantId != nil {
        p.TenantId = known.TenantId
    }
    if known.Type != nil {
        p.Type = known.Type
    }
    if known.Version != nil {
        p.Version = known.Version
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "credential")
	delete(allFields, "description")
	delete(allFields, "endpoint")
	delete(allFields, "extId")
	delete(allFields, "links")
	delete(allFields, "name")
	delete(allFields, "registeredBy")
	delete(allFields, "registeredOn")
	delete(allFields, "status")
	delete(allFields, "storageClasses")
	delete(allFields, "tenantId")
	delete(allFields, "type")
	delete(allFields, "version")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewCluster() *Cluster {
  p := new(Cluster)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.Cluster"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}




type ClusterAggregate struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  
  Label *string `json:"label,omitempty"`
  
  ResultItemDiscriminator_ *string `json:"$resultItemDiscriminator,omitempty"`
  
  Result *OneOfClusterAggregateResult `json:"result,omitempty"`
}

func (p *ClusterAggregate) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias ClusterAggregate

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *ClusterAggregate) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias ClusterAggregate
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewClusterAggregate()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.Label != nil {
        p.Label = known.Label
    }
    if known.ResultItemDiscriminator_ != nil {
        p.ResultItemDiscriminator_ = known.ResultItemDiscriminator_
    }
    if known.Result != nil {
        p.Result = known.Result
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "label")
	delete(allFields, "$resultItemDiscriminator")
	delete(allFields, "result")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewClusterAggregate() *ClusterAggregate {
  p := new(ClusterAggregate)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.ClusterAggregate"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *ClusterAggregate) GetResult() interface{} {
  if nil == p.Result {
    return nil
  }
  return p.Result.GetValue()
}

func (p *ClusterAggregate) SetResult(v interface{}) error {
  if nil == p.Result {
    p.Result = NewOneOfClusterAggregateResult()
  }
  e := p.Result.SetValue(v)
  if nil == e {
    if nil == p.ResultItemDiscriminator_ {
      p.ResultItemDiscriminator_ = new(string)
    }
    *p.ResultItemDiscriminator_ = *p.Result.Discriminator
  }
  return e
}



type ClusterGroup struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  
  Aggregates []ClusterAggregate `json:"aggregates,omitempty"`
  
  DataItemDiscriminator_ *string `json:"$dataItemDiscriminator,omitempty"`
  
  Data *OneOfClusterGroupData `json:"data,omitempty"`
  
  GroupItemDiscriminator_ *string `json:"$groupItemDiscriminator,omitempty"`
  
  Group *OneOfClusterGroupGroup `json:"group,omitempty"`
  
  Metadata *import1.ApiResponseMetadata `json:"metadata,omitempty"`
}

func (p *ClusterGroup) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias ClusterGroup

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *ClusterGroup) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias ClusterGroup
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewClusterGroup()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.Aggregates != nil {
        p.Aggregates = known.Aggregates
    }
    if known.DataItemDiscriminator_ != nil {
        p.DataItemDiscriminator_ = known.DataItemDiscriminator_
    }
    if known.Data != nil {
        p.Data = known.Data
    }
    if known.GroupItemDiscriminator_ != nil {
        p.GroupItemDiscriminator_ = known.GroupItemDiscriminator_
    }
    if known.Group != nil {
        p.Group = known.Group
    }
    if known.Metadata != nil {
        p.Metadata = known.Metadata
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "aggregates")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "$groupItemDiscriminator")
	delete(allFields, "group")
	delete(allFields, "metadata")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewClusterGroup() *ClusterGroup {
  p := new(ClusterGroup)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.ClusterGroup"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *ClusterGroup) GetData() interface{} {
  if nil == p.Data {
    return nil
  }
  return p.Data.GetValue()
}

func (p *ClusterGroup) SetData(v interface{}) error {
  if nil == p.Data {
    p.Data = NewOneOfClusterGroupData()
  }
  e := p.Data.SetValue(v)
  if nil == e {
    if nil == p.DataItemDiscriminator_ {
      p.DataItemDiscriminator_ = new(string)
    }
    *p.DataItemDiscriminator_ = *p.Data.Discriminator
  }
  return e
}



/*
Status of the Cluster
*/
type ClusterStatus int

const(
  CLUSTERSTATUS_UNKNOWN ClusterStatus = 0
  CLUSTERSTATUS_REDACTED ClusterStatus = 1
  CLUSTERSTATUS_REGISTERING ClusterStatus = 2
  CLUSTERSTATUS_ACTIVE ClusterStatus = 3
  CLUSTERSTATUS_UNHEALTHY ClusterStatus = 4
  CLUSTERSTATUS_DELETING ClusterStatus = 5
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *ClusterStatus) name(index int) string {
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "REGISTERING",
    "ACTIVE",
    "UNHEALTHY",
    "DELETING",
  }
  if index < 0 || index >= len(names) {
    return "$UNKNOWN"
  }
  return names[index]
}

// Returns the name of the enum
func (e ClusterStatus) GetName() string {
  index := int(e)
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "REGISTERING",
    "ACTIVE",
    "UNHEALTHY",
    "DELETING",
  }
  if index < 0 || index >= len(names) {
    return "$UNKNOWN"
  }
  return names[index]
}

// Returns the enum type given a string value
func (e *ClusterStatus) index(name string) ClusterStatus {
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "REGISTERING",
    "ACTIVE",
    "UNHEALTHY",
    "DELETING",
  }
  for idx := range names {
    if names[idx] == name {
      return ClusterStatus(idx)
    }
  }
  return CLUSTERSTATUS_UNKNOWN
}

func (e *ClusterStatus) UnmarshalJSON(b []byte) error {
  var enumStr string
  if err := json.Unmarshal(b, &enumStr); err != nil {
    return errors.New(fmt.Sprintf("Unable to unmarshal for ClusterStatus:%s", err))
  }
  *e = e.index(enumStr)
  return nil
}

func (e *ClusterStatus) MarshalJSON() ([]byte, error) {
  b := bytes.NewBufferString(`"`)
  b.WriteString(e.name(int(*e)))
  b.WriteString(`"`)
  return b.Bytes(), nil
}

func (e ClusterStatus) Ref() *ClusterStatus {
  return &e
}


type ClusterTimeValuePair struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  
  TimeStamp *int64 `json:"timeStamp,omitempty"`
  
  Value *int64 `json:"value,omitempty"`
}

func (p *ClusterTimeValuePair) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias ClusterTimeValuePair

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *ClusterTimeValuePair) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias ClusterTimeValuePair
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewClusterTimeValuePair()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.TimeStamp != nil {
        p.TimeStamp = known.TimeStamp
    }
    if known.Value != nil {
        p.Value = known.Value
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "timeStamp")
	delete(allFields, "value")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewClusterTimeValuePair() *ClusterTimeValuePair {
  p := new(ClusterTimeValuePair)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.ClusterTimeValuePair"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}




/*
Type of the Cluster
*/
type ClusterType int

const(
  CLUSTERTYPE_UNKNOWN ClusterType = 0
  CLUSTERTYPE_REDACTED ClusterType = 1
  CLUSTERTYPE_NUTANIX_KUBERNETES_PLATFORM ClusterType = 2
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *ClusterType) name(index int) string {
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "NUTANIX_KUBERNETES_PLATFORM",
  }
  if index < 0 || index >= len(names) {
    return "$UNKNOWN"
  }
  return names[index]
}

// Returns the name of the enum
func (e ClusterType) GetName() string {
  index := int(e)
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "NUTANIX_KUBERNETES_PLATFORM",
  }
  if index < 0 || index >= len(names) {
    return "$UNKNOWN"
  }
  return names[index]
}

// Returns the enum type given a string value
func (e *ClusterType) index(name string) ClusterType {
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "NUTANIX_KUBERNETES_PLATFORM",
  }
  for idx := range names {
    if names[idx] == name {
      return ClusterType(idx)
    }
  }
  return CLUSTERTYPE_UNKNOWN
}

func (e *ClusterType) UnmarshalJSON(b []byte) error {
  var enumStr string
  if err := json.Unmarshal(b, &enumStr); err != nil {
    return errors.New(fmt.Sprintf("Unable to unmarshal for ClusterType:%s", err))
  }
  *e = e.index(enumStr)
  return nil
}

func (e *ClusterType) MarshalJSON() ([]byte, error) {
  b := bytes.NewBufferString(`"`)
  b.WriteString(e.name(int(*e)))
  b.WriteString(`"`)
  return b.Bytes(), nil
}

func (e ClusterType) Ref() *ClusterType {
  return &e
}

/*
Resource specifications for CPU and memory allocation in container-based deployments
*/
type ComputeResources struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  CPU allocation in millicores (1000 millicores = 1 CPU core)
  */
  CpuMillicores *int `json:"cpuMillicores,omitempty"`
  /*
  Memory allocation in bytes
  */
  MemoryBytes *int64 `json:"memoryBytes,omitempty"`
}

func (p *ComputeResources) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias ComputeResources

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *ComputeResources) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias ComputeResources
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewComputeResources()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.CpuMillicores != nil {
        p.CpuMillicores = known.CpuMillicores
    }
    if known.MemoryBytes != nil {
        p.MemoryBytes = known.MemoryBytes
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "cpuMillicores")
	delete(allFields, "memoryBytes")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewComputeResources() *ComputeResources {
  p := new(ComputeResources)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.ComputeResources"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}




/*
Type of connectivity configuration for the network
*/
type ConnectivityType int

const(
  CONNECTIVITYTYPE_UNKNOWN ConnectivityType = 0
  CONNECTIVITYTYPE_REDACTED ConnectivityType = 1
  CONNECTIVITYTYPE_SHARED ConnectivityType = 2
  CONNECTIVITYTYPE_DEDICATED ConnectivityType = 3
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *ConnectivityType) name(index int) string {
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "SHARED",
    "DEDICATED",
  }
  if index < 0 || index >= len(names) {
    return "$UNKNOWN"
  }
  return names[index]
}

// Returns the name of the enum
func (e ConnectivityType) GetName() string {
  index := int(e)
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "SHARED",
    "DEDICATED",
  }
  if index < 0 || index >= len(names) {
    return "$UNKNOWN"
  }
  return names[index]
}

// Returns the enum type given a string value
func (e *ConnectivityType) index(name string) ConnectivityType {
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "SHARED",
    "DEDICATED",
  }
  for idx := range names {
    if names[idx] == name {
      return ConnectivityType(idx)
    }
  }
  return CONNECTIVITYTYPE_UNKNOWN
}

func (e *ConnectivityType) UnmarshalJSON(b []byte) error {
  var enumStr string
  if err := json.Unmarshal(b, &enumStr); err != nil {
    return errors.New(fmt.Sprintf("Unable to unmarshal for ConnectivityType:%s", err))
  }
  *e = e.index(enumStr)
  return nil
}

func (e *ConnectivityType) MarshalJSON() ([]byte, error) {
  b := bytes.NewBufferString(`"`)
  b.WriteString(e.name(int(*e)))
  b.WriteString(`"`)
  return b.Bytes(), nil
}

func (e ConnectivityType) Ref() *ConnectivityType {
  return &e
}

/*
Compute profile configuration for container-based database deployments, including CPU and memory resource specifications
*/
type ContainerComputeProfile struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  
  Limits *ComputeResources `json:"limits"`
  
  Requests *ComputeResources `json:"requests"`
}

func (p *ContainerComputeProfile) MarshalJSON() ([]byte, error) {
  type ContainerComputeProfileProxy ContainerComputeProfile

  // Step 1: Marshal known fields via proxy to enforce required fields
  baseStruct := struct {
    *ContainerComputeProfileProxy
    Limits *ComputeResources `json:"limits,omitempty"`
    Requests *ComputeResources `json:"requests,omitempty"`
  }{
    ContainerComputeProfileProxy : (*ContainerComputeProfileProxy)(p),
    Limits : p.Limits,
    Requests : p.Requests,
  }

  known, err := json.Marshal(baseStruct)
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *ContainerComputeProfile) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias ContainerComputeProfile
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewContainerComputeProfile()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.Limits != nil {
        p.Limits = known.Limits
    }
    if known.Requests != nil {
        p.Requests = known.Requests
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "limits")
	delete(allFields, "requests")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewContainerComputeProfile() *ContainerComputeProfile {
  p := new(ContainerComputeProfile)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.ContainerComputeProfile"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}



/*
Database parameters profile configuration for container-based deployments, containing key-value pairs of database-specific settings and properties
*/
type ContainerDatabaseParametersProfile struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  List of key-value pairs defining database parameters and their values for container-based deployments
  */
  Settings []import2.KVPair `json:"settings,omitempty"`
}

func (p *ContainerDatabaseParametersProfile) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias ContainerDatabaseParametersProfile

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *ContainerDatabaseParametersProfile) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias ContainerDatabaseParametersProfile
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewContainerDatabaseParametersProfile()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.Settings != nil {
        p.Settings = known.Settings
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "settings")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewContainerDatabaseParametersProfile() *ContainerDatabaseParametersProfile {
  p := new(ContainerDatabaseParametersProfile)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.ContainerDatabaseParametersProfile"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}



/*
Container-deployment base for a database cluster. Carries the fields shared by every container-deployment database (Kubernetes cluster reference, namespace, used storage), and defers engine-specific configuration to engineDetails.
*/
type ContainerDbCluster struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  Version of the database engine (e.g. 16.8)
  */
  DatabaseVersion *string `json:"databaseVersion,omitempty"`
  /*
  
  */
  EngineDetailsItemDiscriminator_ *string `json:"$engineDetailsItemDiscriminator,omitempty"`
  /*
  Engine-specific configuration variant (e.g. ContainerPostgresCluster) for this container-deployment database cluster
  */
  EngineDetails *OneOfContainerDbClusterEngineDetails `json:"engineDetails"`
  
  KubernetesCluster *KubernetesClusterReference `json:"kubernetesCluster"`
  /*
  Kubernetes namespace on which the database cluster is deployed
  */
  Namespace *string `json:"namespace"`
  /*
  Optional requested external IPv4 address for dedicated external networks. If omitted, NDB auto-assigns an address. This field is write-only and is not returned in responses; the assigned endpoint address is available on readWriteEndpoint and readOnlyEndpoint.
  */
  RequestedIpAddress *string `json:"requestedIpAddress,omitempty"`
  /*
  Total size currently used by the database in bytes
  */
  UsedSizeBytes *int64 `json:"usedSizeBytes,omitempty"`
}

func (p *ContainerDbCluster) MarshalJSON() ([]byte, error) {
  type ContainerDbClusterProxy ContainerDbCluster

  // Step 1: Marshal known fields via proxy to enforce required fields
  baseStruct := struct {
    *ContainerDbClusterProxy
    EngineDetails *OneOfContainerDbClusterEngineDetails `json:"engineDetails,omitempty"`
    KubernetesCluster *KubernetesClusterReference `json:"kubernetesCluster,omitempty"`
    Namespace *string `json:"namespace,omitempty"`
  }{
    ContainerDbClusterProxy : (*ContainerDbClusterProxy)(p),
    EngineDetails : p.EngineDetails,
    KubernetesCluster : p.KubernetesCluster,
    Namespace : p.Namespace,
  }

  known, err := json.Marshal(baseStruct)
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *ContainerDbCluster) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias ContainerDbCluster
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewContainerDbCluster()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.DatabaseVersion != nil {
        p.DatabaseVersion = known.DatabaseVersion
    }
    if known.EngineDetailsItemDiscriminator_ != nil {
        p.EngineDetailsItemDiscriminator_ = known.EngineDetailsItemDiscriminator_
    }
    if known.EngineDetails != nil {
        p.EngineDetails = known.EngineDetails
    }
    if known.KubernetesCluster != nil {
        p.KubernetesCluster = known.KubernetesCluster
    }
    if known.Namespace != nil {
        p.Namespace = known.Namespace
    }
    if known.RequestedIpAddress != nil {
        p.RequestedIpAddress = known.RequestedIpAddress
    }
    if known.UsedSizeBytes != nil {
        p.UsedSizeBytes = known.UsedSizeBytes
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "databaseVersion")
	delete(allFields, "$engineDetailsItemDiscriminator")
	delete(allFields, "engineDetails")
	delete(allFields, "kubernetesCluster")
	delete(allFields, "namespace")
	delete(allFields, "requestedIpAddress")
	delete(allFields, "usedSizeBytes")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewContainerDbCluster() *ContainerDbCluster {
  p := new(ContainerDbCluster)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.ContainerDbCluster"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *ContainerDbCluster) GetEngineDetails() interface{} {
  if nil == p.EngineDetails {
    return nil
  }
  return p.EngineDetails.GetValue()
}

func (p *ContainerDbCluster) SetEngineDetails(v interface{}) error {
  if nil == p.EngineDetails {
    p.EngineDetails = NewOneOfContainerDbClusterEngineDetails()
  }
  e := p.EngineDetails.SetValue(v)
  if nil == e {
    if nil == p.EngineDetailsItemDiscriminator_ {
      p.EngineDetailsItemDiscriminator_ = new(string)
    }
    *p.EngineDetailsItemDiscriminator_ = *p.EngineDetails.Discriminator
  }
  return e
}


/*
Network configuration for container-based database deployments
*/
type ContainerNetwork struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  
  */
  ConnectivitySpecItemDiscriminator_ *string `json:"$connectivitySpecItemDiscriminator,omitempty"`
  /*
  Connectivity specification for the container network. Can be SharedConnectivity or DedicatedConnectivity. For internal networks, this field is empty.
  */
  ConnectivitySpec *OneOfContainerNetworkConnectivitySpec `json:"connectivitySpec"`
  
  ConnectivityType *ConnectivityType `json:"connectivityType,omitempty"`
  
  IngressMode *IngressMode `json:"ingressMode,omitempty"`
  /*
  A network can be deprecated once administrators want to retire an IP address and related infrastructure
  */
  IsDeprecated *bool `json:"isDeprecated,omitempty"`
  /*
  Indicates whether the network is external or not
  */
  IsExternal *bool `json:"isExternal,omitempty"`
  /*
  Indicates whether the size of the shared pool for either ports or IP addresses is exhausted
  */
  IsPoolExhausted *bool `json:"isPoolExhausted,omitempty"`
  /*
  Indicates whether the network is shared or not
  */
  IsShared *bool `json:"isShared,omitempty"`
  /*
  Capability flags for this network, resolved server-side from the ingress mode configuration. Each entry is a key-value pair where the key is the capability name and the value is a boolean indicating whether the capability is enabled.
  */
  ModeFlags []import2.KVPair `json:"modeFlags,omitempty"`
}

func (p *ContainerNetwork) MarshalJSON() ([]byte, error) {
  type ContainerNetworkProxy ContainerNetwork

  // Step 1: Marshal known fields via proxy to enforce required fields
  baseStruct := struct {
    *ContainerNetworkProxy
    ConnectivitySpec *OneOfContainerNetworkConnectivitySpec `json:"connectivitySpec,omitempty"`
  }{
    ContainerNetworkProxy : (*ContainerNetworkProxy)(p),
    ConnectivitySpec : p.ConnectivitySpec,
  }

  known, err := json.Marshal(baseStruct)
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *ContainerNetwork) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias ContainerNetwork
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewContainerNetwork()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.ConnectivitySpecItemDiscriminator_ != nil {
        p.ConnectivitySpecItemDiscriminator_ = known.ConnectivitySpecItemDiscriminator_
    }
    if known.ConnectivitySpec != nil {
        p.ConnectivitySpec = known.ConnectivitySpec
    }
    if known.ConnectivityType != nil {
        p.ConnectivityType = known.ConnectivityType
    }
    if known.IngressMode != nil {
        p.IngressMode = known.IngressMode
    }
    if known.IsDeprecated != nil {
        p.IsDeprecated = known.IsDeprecated
    }
    if known.IsExternal != nil {
        p.IsExternal = known.IsExternal
    }
    if known.IsPoolExhausted != nil {
        p.IsPoolExhausted = known.IsPoolExhausted
    }
    if known.IsShared != nil {
        p.IsShared = known.IsShared
    }
    if known.ModeFlags != nil {
        p.ModeFlags = known.ModeFlags
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$connectivitySpecItemDiscriminator")
	delete(allFields, "connectivitySpec")
	delete(allFields, "connectivityType")
	delete(allFields, "ingressMode")
	delete(allFields, "isDeprecated")
	delete(allFields, "isExternal")
	delete(allFields, "isPoolExhausted")
	delete(allFields, "isShared")
	delete(allFields, "modeFlags")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewContainerNetwork() *ContainerNetwork {
  p := new(ContainerNetwork)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.ContainerNetwork"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}

  p.IsDeprecated = new(bool)
  *p.IsDeprecated = false
  p.IsExternal = new(bool)
  *p.IsExternal = false


  return p
}

func (p *ContainerNetwork) GetConnectivitySpec() interface{} {
  if nil == p.ConnectivitySpec {
    return nil
  }
  return p.ConnectivitySpec.GetValue()
}

func (p *ContainerNetwork) SetConnectivitySpec(v interface{}) error {
  if nil == p.ConnectivitySpec {
    p.ConnectivitySpec = NewOneOfContainerNetworkConnectivitySpec()
  }
  e := p.ConnectivitySpec.SetValue(v)
  if nil == e {
    if nil == p.ConnectivitySpecItemDiscriminator_ {
      p.ConnectivitySpecItemDiscriminator_ = new(string)
    }
    *p.ConnectivitySpecItemDiscriminator_ = *p.ConnectivitySpec.Discriminator
  }
  return e
}


/*
Network profile configuration for container-based database deployments, defining network settings and IP address management
*/
type ContainerNetworkProfile struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  Indicates if the users have manual control over IP address assignment during database provisioning
  */
  IsIPAddressSelectionEnabled *bool `json:"isIPAddressSelectionEnabled,omitempty"`
  /*
  External identifier of the Kubernetes cluster where the associated network is deployed. Populated by the server on list/get.
  */
  KubernetesClusterId *string `json:"kubernetesClusterId,omitempty"`
  
  Network *Network `json:"network"`
}

func (p *ContainerNetworkProfile) MarshalJSON() ([]byte, error) {
  type ContainerNetworkProfileProxy ContainerNetworkProfile

  // Step 1: Marshal known fields via proxy to enforce required fields
  baseStruct := struct {
    *ContainerNetworkProfileProxy
    Network *Network `json:"network,omitempty"`
  }{
    ContainerNetworkProfileProxy : (*ContainerNetworkProfileProxy)(p),
    Network : p.Network,
  }

  known, err := json.Marshal(baseStruct)
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *ContainerNetworkProfile) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias ContainerNetworkProfile
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewContainerNetworkProfile()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.IsIPAddressSelectionEnabled != nil {
        p.IsIPAddressSelectionEnabled = known.IsIPAddressSelectionEnabled
    }
    if known.KubernetesClusterId != nil {
        p.KubernetesClusterId = known.KubernetesClusterId
    }
    if known.Network != nil {
        p.Network = known.Network
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "isIPAddressSelectionEnabled")
	delete(allFields, "kubernetesClusterId")
	delete(allFields, "network")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewContainerNetworkProfile() *ContainerNetworkProfile {
  p := new(ContainerNetworkProfile)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.ContainerNetworkProfile"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}

  p.IsIPAddressSelectionEnabled = new(bool)
  *p.IsIPAddressSelectionEnabled = false


  return p
}



/*
Engine-specific configuration for a container-based Postgres deployment. Sits under ContainerDbCluster.engineDetails.oneOf and carries Postgres-specific knobs only; the deployment-shared kubernetes cluster reference, namespace and used storage live on ContainerDbCluster.
*/
type ContainerPostgresCluster struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  Total size allocated by database in bytes
  */
  AllocatedSizeBytes *int64 `json:"allocatedSizeBytes,omitempty"`
  
  ComputeProfile *Profile `json:"computeProfile,omitempty"`
  /*
  Edition of Postgres database cluster (e.g. Community)
  */
  DatabaseEdition *string `json:"databaseEdition,omitempty"`
  
  DatabaseParametersProfile *Profile `json:"databaseParametersProfile,omitempty"`
  /*
  Database password
  */
  DatabasePassword *string `json:"databasePassword,omitempty"`
  /*
  Specifies database configuration properties which needs to be applied
  */
  DatabaseProperties []import2.KVPair `json:"databaseProperties,omitempty"`
  /*
  Current operational status of the database instance (e.g., active, ready, failed, upgrading)
  */
  DatabaseStatus *string `json:"databaseStatus,omitempty"`
  /*
  Database username
  */
  DatabaseUsername *string `json:"databaseUsername,omitempty"`
  
  NetworkProfile *Profile `json:"networkProfile,omitempty"`
  /*
  Number of read replicas in database cluster
  */
  NumReadReplicas *int `json:"numReadReplicas,omitempty"`
  /*
  Number of sync replicas in database cluster
  */
  NumSyncReplicas *int `json:"numSyncReplicas,omitempty"`
  /*
  List of Postgres cluster pods
  */
  Pods []ContainerPostgresPodDetails `json:"pods,omitempty"`
  
  ReadOnlyEndpoint *KubernetesServiceResource `json:"readOnlyEndpoint,omitempty"`
  
  ReadWriteEndpoint *KubernetesServiceResource `json:"readWriteEndpoint,omitempty"`
  
  SoftwareProfile *Profile `json:"softwareProfile,omitempty"`
}

func (p *ContainerPostgresCluster) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias ContainerPostgresCluster

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *ContainerPostgresCluster) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias ContainerPostgresCluster
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewContainerPostgresCluster()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.AllocatedSizeBytes != nil {
        p.AllocatedSizeBytes = known.AllocatedSizeBytes
    }
    if known.ComputeProfile != nil {
        p.ComputeProfile = known.ComputeProfile
    }
    if known.DatabaseEdition != nil {
        p.DatabaseEdition = known.DatabaseEdition
    }
    if known.DatabaseParametersProfile != nil {
        p.DatabaseParametersProfile = known.DatabaseParametersProfile
    }
    if known.DatabasePassword != nil {
        p.DatabasePassword = known.DatabasePassword
    }
    if known.DatabaseProperties != nil {
        p.DatabaseProperties = known.DatabaseProperties
    }
    if known.DatabaseStatus != nil {
        p.DatabaseStatus = known.DatabaseStatus
    }
    if known.DatabaseUsername != nil {
        p.DatabaseUsername = known.DatabaseUsername
    }
    if known.NetworkProfile != nil {
        p.NetworkProfile = known.NetworkProfile
    }
    if known.NumReadReplicas != nil {
        p.NumReadReplicas = known.NumReadReplicas
    }
    if known.NumSyncReplicas != nil {
        p.NumSyncReplicas = known.NumSyncReplicas
    }
    if known.Pods != nil {
        p.Pods = known.Pods
    }
    if known.ReadOnlyEndpoint != nil {
        p.ReadOnlyEndpoint = known.ReadOnlyEndpoint
    }
    if known.ReadWriteEndpoint != nil {
        p.ReadWriteEndpoint = known.ReadWriteEndpoint
    }
    if known.SoftwareProfile != nil {
        p.SoftwareProfile = known.SoftwareProfile
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "allocatedSizeBytes")
	delete(allFields, "computeProfile")
	delete(allFields, "databaseEdition")
	delete(allFields, "databaseParametersProfile")
	delete(allFields, "databasePassword")
	delete(allFields, "databaseProperties")
	delete(allFields, "databaseStatus")
	delete(allFields, "databaseUsername")
	delete(allFields, "networkProfile")
	delete(allFields, "numReadReplicas")
	delete(allFields, "numSyncReplicas")
	delete(allFields, "pods")
	delete(allFields, "readOnlyEndpoint")
	delete(allFields, "readWriteEndpoint")
	delete(allFields, "softwareProfile")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewContainerPostgresCluster() *ContainerPostgresCluster {
  p := new(ContainerPostgresCluster)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.ContainerPostgresCluster"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}



/*
Provides information about Postgres pods
*/
type ContainerPostgresPodDetails struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  
  Address *import2.IPAddress `json:"address,omitempty"`
  /*
  Specifies if the pod is ready
  */
  IsReady *bool `json:"isReady,omitempty"`
  /*
  Replication mode
  */
  IsSyncMode *bool `json:"isSyncMode,omitempty"`
  /*
  Pod name
  */
  Name *string `json:"name,omitempty"`
  /*
  Kubernetes node
  */
  Node *string `json:"node,omitempty"`
  /*
  Replication lag
  */
  ReplicationLag *string `json:"replicationLag,omitempty"`
  /*
  Pod role
  */
  Role *string `json:"role,omitempty"`
  /*
  Pod status
  */
  Status *string `json:"status,omitempty"`
  /*
  Last updated timestamp of the pod
  */
  UpdatedTime *time.Time `json:"updatedTime,omitempty"`
}

func (p *ContainerPostgresPodDetails) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias ContainerPostgresPodDetails

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *ContainerPostgresPodDetails) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias ContainerPostgresPodDetails
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewContainerPostgresPodDetails()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.Address != nil {
        p.Address = known.Address
    }
    if known.IsReady != nil {
        p.IsReady = known.IsReady
    }
    if known.IsSyncMode != nil {
        p.IsSyncMode = known.IsSyncMode
    }
    if known.Name != nil {
        p.Name = known.Name
    }
    if known.Node != nil {
        p.Node = known.Node
    }
    if known.ReplicationLag != nil {
        p.ReplicationLag = known.ReplicationLag
    }
    if known.Role != nil {
        p.Role = known.Role
    }
    if known.Status != nil {
        p.Status = known.Status
    }
    if known.UpdatedTime != nil {
        p.UpdatedTime = known.UpdatedTime
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "address")
	delete(allFields, "isReady")
	delete(allFields, "isSyncMode")
	delete(allFields, "name")
	delete(allFields, "node")
	delete(allFields, "replicationLag")
	delete(allFields, "role")
	delete(allFields, "status")
	delete(allFields, "updatedTime")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewContainerPostgresPodDetails() *ContainerPostgresPodDetails {
  p := new(ContainerPostgresPodDetails)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.ContainerPostgresPodDetails"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}



/*
Software profile configuration for container-based database deployments, including Docker image URI and engine version
*/
type ContainerSoftwareProfile struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  Version of the database engine (e.g., 15.2)
  */
  EngineVersion *string `json:"engineVersion"`
  /*
  Docker image URI that will be used for the database deployment
  */
  ImageUri *string `json:"imageUri"`
}

func (p *ContainerSoftwareProfile) MarshalJSON() ([]byte, error) {
  type ContainerSoftwareProfileProxy ContainerSoftwareProfile

  // Step 1: Marshal known fields via proxy to enforce required fields
  baseStruct := struct {
    *ContainerSoftwareProfileProxy
    EngineVersion *string `json:"engineVersion,omitempty"`
    ImageUri *string `json:"imageUri,omitempty"`
  }{
    ContainerSoftwareProfileProxy : (*ContainerSoftwareProfileProxy)(p),
    EngineVersion : p.EngineVersion,
    ImageUri : p.ImageUri,
  }

  known, err := json.Marshal(baseStruct)
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *ContainerSoftwareProfile) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias ContainerSoftwareProfile
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewContainerSoftwareProfile()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.EngineVersion != nil {
        p.EngineVersion = known.EngineVersion
    }
    if known.ImageUri != nil {
        p.ImageUri = known.ImageUri
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "engineVersion")
	delete(allFields, "imageUri")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewContainerSoftwareProfile() *ContainerSoftwareProfile {
  p := new(ContainerSoftwareProfile)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.ContainerSoftwareProfile"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}



/*
REST response for all response codes in API path /databasemgmt/v4.1.a1/config/databases Post operation
*/
type CreateDatabaseClusterApiResponse struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  
  */
  DataItemDiscriminator_ *string `json:"$dataItemDiscriminator,omitempty"`
  
  Data *OneOfCreateDatabaseClusterApiResponseData `json:"data,omitempty"`
  
  Metadata *import1.ApiResponseMetadata `json:"metadata,omitempty"`
}

func (p *CreateDatabaseClusterApiResponse) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias CreateDatabaseClusterApiResponse

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *CreateDatabaseClusterApiResponse) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias CreateDatabaseClusterApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewCreateDatabaseClusterApiResponse()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.DataItemDiscriminator_ != nil {
        p.DataItemDiscriminator_ = known.DataItemDiscriminator_
    }
    if known.Data != nil {
        p.Data = known.Data
    }
    if known.Metadata != nil {
        p.Metadata = known.Metadata
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewCreateDatabaseClusterApiResponse() *CreateDatabaseClusterApiResponse {
  p := new(CreateDatabaseClusterApiResponse)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.CreateDatabaseClusterApiResponse"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *CreateDatabaseClusterApiResponse) GetData() interface{} {
  if nil == p.Data {
    return nil
  }
  return p.Data.GetValue()
}

func (p *CreateDatabaseClusterApiResponse) SetData(v interface{}) error {
  if nil == p.Data {
    p.Data = NewOneOfCreateDatabaseClusterApiResponseData()
  }
  e := p.Data.SetValue(v)
  if nil == e {
    if nil == p.DataItemDiscriminator_ {
      p.DataItemDiscriminator_ = new(string)
    }
    *p.DataItemDiscriminator_ = *p.Data.Discriminator
  }
  return e
}


/*
REST response for all response codes in API path /databasemgmt/v4.1.a1/config/networks Post operation
*/
type CreateNetworkApiResponse struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  
  */
  DataItemDiscriminator_ *string `json:"$dataItemDiscriminator,omitempty"`
  
  Data *OneOfCreateNetworkApiResponseData `json:"data,omitempty"`
  
  Metadata *import1.ApiResponseMetadata `json:"metadata,omitempty"`
}

func (p *CreateNetworkApiResponse) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias CreateNetworkApiResponse

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *CreateNetworkApiResponse) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias CreateNetworkApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewCreateNetworkApiResponse()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.DataItemDiscriminator_ != nil {
        p.DataItemDiscriminator_ = known.DataItemDiscriminator_
    }
    if known.Data != nil {
        p.Data = known.Data
    }
    if known.Metadata != nil {
        p.Metadata = known.Metadata
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewCreateNetworkApiResponse() *CreateNetworkApiResponse {
  p := new(CreateNetworkApiResponse)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.CreateNetworkApiResponse"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *CreateNetworkApiResponse) GetData() interface{} {
  if nil == p.Data {
    return nil
  }
  return p.Data.GetValue()
}

func (p *CreateNetworkApiResponse) SetData(v interface{}) error {
  if nil == p.Data {
    p.Data = NewOneOfCreateNetworkApiResponseData()
  }
  e := p.Data.SetValue(v)
  if nil == e {
    if nil == p.DataItemDiscriminator_ {
      p.DataItemDiscriminator_ = new(string)
    }
    *p.DataItemDiscriminator_ = *p.Data.Discriminator
  }
  return e
}


/*
REST response for all response codes in API path /databasemgmt/v4.1.a1/config/profiles Post operation
*/
type CreateProfileApiResponse struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  
  */
  DataItemDiscriminator_ *string `json:"$dataItemDiscriminator,omitempty"`
  
  Data *OneOfCreateProfileApiResponseData `json:"data,omitempty"`
  
  Metadata *import1.ApiResponseMetadata `json:"metadata,omitempty"`
}

func (p *CreateProfileApiResponse) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias CreateProfileApiResponse

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *CreateProfileApiResponse) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias CreateProfileApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewCreateProfileApiResponse()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.DataItemDiscriminator_ != nil {
        p.DataItemDiscriminator_ = known.DataItemDiscriminator_
    }
    if known.Data != nil {
        p.Data = known.Data
    }
    if known.Metadata != nil {
        p.Metadata = known.Metadata
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewCreateProfileApiResponse() *CreateProfileApiResponse {
  p := new(CreateProfileApiResponse)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.CreateProfileApiResponse"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *CreateProfileApiResponse) GetData() interface{} {
  if nil == p.Data {
    return nil
  }
  return p.Data.GetValue()
}

func (p *CreateProfileApiResponse) SetData(v interface{}) error {
  if nil == p.Data {
    p.Data = NewOneOfCreateProfileApiResponseData()
  }
  e := p.Data.SetValue(v)
  if nil == e {
    if nil == p.DataItemDiscriminator_ {
      p.DataItemDiscriminator_ = new(string)
    }
    *p.DataItemDiscriminator_ = *p.Data.Discriminator
  }
  return e
}


/*
User information including UUID and username
*/
type CreatedBy struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  Username of the user
  */
  Username *string `json:"username,omitempty"`
  /*
  Unique identifier (UUID) of the user
  */
  Uuid *string `json:"uuid,omitempty"`
}

func (p *CreatedBy) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias CreatedBy

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *CreatedBy) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias CreatedBy
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewCreatedBy()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.Username != nil {
        p.Username = known.Username
    }
    if known.Uuid != nil {
        p.Uuid = known.Uuid
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "username")
	delete(allFields, "uuid")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewCreatedBy() *CreatedBy {
  p := new(CreatedBy)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.CreatedBy"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}



/*
The Database Cluster resource comprises common metadata and a cluster-specific definition. The clusterDetails field is oneOf the corresponding cluster variants based on the selected type.
*/
type DatabaseCluster struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  
  */
  ClusterDetailsItemDiscriminator_ *string `json:"$clusterDetailsItemDiscriminator,omitempty"`
  /*
  Variant-specific definition based on the selected database cluster type
  */
  ClusterDetails *OneOfDatabaseClusterClusterDetails `json:"clusterDetails"`
  
  CreatedBy *CreatedBy `json:"createdBy,omitempty"`
  /*
  Timestamp when the database cluster was created
  */
  CreationTime *time.Time `json:"creationTime,omitempty"`
  /*
  Description of the database cluster
  */
  Description *string `json:"description,omitempty"`
  
  EngineType *EngineType `json:"engineType,omitempty"`
  /*
  A globally unique identifier of an instance that is suitable for external consumption.
  */
  ExtId *string `json:"extId,omitempty"`
  /*
  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
  */
  Links []import1.ApiLink `json:"links,omitempty"`
  /*
  Name of the database cluster
  */
  Name *string `json:"name"`
  
  Status *DatabaseClusterStatus `json:"status,omitempty"`
  /*
  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this Id to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
  */
  TenantId *string `json:"tenantId,omitempty"`
  /*
  Timestamp when the database cluster was last updated
  */
  UpdatedTime *time.Time `json:"updatedTime,omitempty"`
}

func (p *DatabaseCluster) MarshalJSON() ([]byte, error) {
  type DatabaseClusterProxy DatabaseCluster

  // Step 1: Marshal known fields via proxy to enforce required fields
  baseStruct := struct {
    *DatabaseClusterProxy
    ClusterDetails *OneOfDatabaseClusterClusterDetails `json:"clusterDetails,omitempty"`
    Name *string `json:"name,omitempty"`
  }{
    DatabaseClusterProxy : (*DatabaseClusterProxy)(p),
    ClusterDetails : p.ClusterDetails,
    Name : p.Name,
  }

  known, err := json.Marshal(baseStruct)
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *DatabaseCluster) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias DatabaseCluster
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewDatabaseCluster()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.ClusterDetailsItemDiscriminator_ != nil {
        p.ClusterDetailsItemDiscriminator_ = known.ClusterDetailsItemDiscriminator_
    }
    if known.ClusterDetails != nil {
        p.ClusterDetails = known.ClusterDetails
    }
    if known.CreatedBy != nil {
        p.CreatedBy = known.CreatedBy
    }
    if known.CreationTime != nil {
        p.CreationTime = known.CreationTime
    }
    if known.Description != nil {
        p.Description = known.Description
    }
    if known.EngineType != nil {
        p.EngineType = known.EngineType
    }
    if known.ExtId != nil {
        p.ExtId = known.ExtId
    }
    if known.Links != nil {
        p.Links = known.Links
    }
    if known.Name != nil {
        p.Name = known.Name
    }
    if known.Status != nil {
        p.Status = known.Status
    }
    if known.TenantId != nil {
        p.TenantId = known.TenantId
    }
    if known.UpdatedTime != nil {
        p.UpdatedTime = known.UpdatedTime
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$clusterDetailsItemDiscriminator")
	delete(allFields, "clusterDetails")
	delete(allFields, "createdBy")
	delete(allFields, "creationTime")
	delete(allFields, "description")
	delete(allFields, "engineType")
	delete(allFields, "extId")
	delete(allFields, "links")
	delete(allFields, "name")
	delete(allFields, "status")
	delete(allFields, "tenantId")
	delete(allFields, "updatedTime")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewDatabaseCluster() *DatabaseCluster {
  p := new(DatabaseCluster)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.DatabaseCluster"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *DatabaseCluster) GetClusterDetails() interface{} {
  if nil == p.ClusterDetails {
    return nil
  }
  return p.ClusterDetails.GetValue()
}

func (p *DatabaseCluster) SetClusterDetails(v interface{}) error {
  if nil == p.ClusterDetails {
    p.ClusterDetails = NewOneOfDatabaseClusterClusterDetails()
  }
  e := p.ClusterDetails.SetValue(v)
  if nil == e {
    if nil == p.ClusterDetailsItemDiscriminator_ {
      p.ClusterDetailsItemDiscriminator_ = new(string)
    }
    *p.ClusterDetailsItemDiscriminator_ = *p.ClusterDetails.Discriminator
  }
  return e
}



type DatabaseClusterAggregate struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  
  Label *string `json:"label,omitempty"`
  
  ResultItemDiscriminator_ *string `json:"$resultItemDiscriminator,omitempty"`
  
  Result *OneOfDatabaseClusterAggregateResult `json:"result,omitempty"`
}

func (p *DatabaseClusterAggregate) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias DatabaseClusterAggregate

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *DatabaseClusterAggregate) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias DatabaseClusterAggregate
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewDatabaseClusterAggregate()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.Label != nil {
        p.Label = known.Label
    }
    if known.ResultItemDiscriminator_ != nil {
        p.ResultItemDiscriminator_ = known.ResultItemDiscriminator_
    }
    if known.Result != nil {
        p.Result = known.Result
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "label")
	delete(allFields, "$resultItemDiscriminator")
	delete(allFields, "result")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewDatabaseClusterAggregate() *DatabaseClusterAggregate {
  p := new(DatabaseClusterAggregate)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.DatabaseClusterAggregate"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *DatabaseClusterAggregate) GetResult() interface{} {
  if nil == p.Result {
    return nil
  }
  return p.Result.GetValue()
}

func (p *DatabaseClusterAggregate) SetResult(v interface{}) error {
  if nil == p.Result {
    p.Result = NewOneOfDatabaseClusterAggregateResult()
  }
  e := p.Result.SetValue(v)
  if nil == e {
    if nil == p.ResultItemDiscriminator_ {
      p.ResultItemDiscriminator_ = new(string)
    }
    *p.ResultItemDiscriminator_ = *p.Result.Discriminator
  }
  return e
}



type DatabaseClusterGroup struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  
  Aggregates []DatabaseClusterAggregate `json:"aggregates,omitempty"`
  
  DataItemDiscriminator_ *string `json:"$dataItemDiscriminator,omitempty"`
  
  Data *OneOfDatabaseClusterGroupData `json:"data,omitempty"`
  
  GroupItemDiscriminator_ *string `json:"$groupItemDiscriminator,omitempty"`
  
  Group *OneOfDatabaseClusterGroupGroup `json:"group,omitempty"`
  
  Metadata *import1.ApiResponseMetadata `json:"metadata,omitempty"`
}

func (p *DatabaseClusterGroup) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias DatabaseClusterGroup

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *DatabaseClusterGroup) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias DatabaseClusterGroup
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewDatabaseClusterGroup()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.Aggregates != nil {
        p.Aggregates = known.Aggregates
    }
    if known.DataItemDiscriminator_ != nil {
        p.DataItemDiscriminator_ = known.DataItemDiscriminator_
    }
    if known.Data != nil {
        p.Data = known.Data
    }
    if known.GroupItemDiscriminator_ != nil {
        p.GroupItemDiscriminator_ = known.GroupItemDiscriminator_
    }
    if known.Group != nil {
        p.Group = known.Group
    }
    if known.Metadata != nil {
        p.Metadata = known.Metadata
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "aggregates")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "$groupItemDiscriminator")
	delete(allFields, "group")
	delete(allFields, "metadata")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewDatabaseClusterGroup() *DatabaseClusterGroup {
  p := new(DatabaseClusterGroup)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.DatabaseClusterGroup"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *DatabaseClusterGroup) GetData() interface{} {
  if nil == p.Data {
    return nil
  }
  return p.Data.GetValue()
}

func (p *DatabaseClusterGroup) SetData(v interface{}) error {
  if nil == p.Data {
    p.Data = NewOneOfDatabaseClusterGroupData()
  }
  e := p.Data.SetValue(v)
  if nil == e {
    if nil == p.DataItemDiscriminator_ {
      p.DataItemDiscriminator_ = new(string)
    }
    *p.DataItemDiscriminator_ = *p.Data.Discriminator
  }
  return e
}



/*
Current status of the database cluster
*/
type DatabaseClusterStatus int

const(
  DATABASECLUSTERSTATUS_UNKNOWN DatabaseClusterStatus = 0
  DATABASECLUSTERSTATUS_REDACTED DatabaseClusterStatus = 1
  DATABASECLUSTERSTATUS_READY DatabaseClusterStatus = 2
  DATABASECLUSTERSTATUS_PROVISIONING DatabaseClusterStatus = 3
  DATABASECLUSTERSTATUS_ERROR DatabaseClusterStatus = 4
  DATABASECLUSTERSTATUS_UPDATING DatabaseClusterStatus = 5
  DATABASECLUSTERSTATUS_DELETING DatabaseClusterStatus = 6
  DATABASECLUSTERSTATUS_DELETED DatabaseClusterStatus = 7
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *DatabaseClusterStatus) name(index int) string {
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "READY",
    "PROVISIONING",
    "ERROR",
    "UPDATING",
    "DELETING",
    "DELETED",
  }
  if index < 0 || index >= len(names) {
    return "$UNKNOWN"
  }
  return names[index]
}

// Returns the name of the enum
func (e DatabaseClusterStatus) GetName() string {
  index := int(e)
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "READY",
    "PROVISIONING",
    "ERROR",
    "UPDATING",
    "DELETING",
    "DELETED",
  }
  if index < 0 || index >= len(names) {
    return "$UNKNOWN"
  }
  return names[index]
}

// Returns the enum type given a string value
func (e *DatabaseClusterStatus) index(name string) DatabaseClusterStatus {
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "READY",
    "PROVISIONING",
    "ERROR",
    "UPDATING",
    "DELETING",
    "DELETED",
  }
  for idx := range names {
    if names[idx] == name {
      return DatabaseClusterStatus(idx)
    }
  }
  return DATABASECLUSTERSTATUS_UNKNOWN
}

func (e *DatabaseClusterStatus) UnmarshalJSON(b []byte) error {
  var enumStr string
  if err := json.Unmarshal(b, &enumStr); err != nil {
    return errors.New(fmt.Sprintf("Unable to unmarshal for DatabaseClusterStatus:%s", err))
  }
  *e = e.index(enumStr)
  return nil
}

func (e *DatabaseClusterStatus) MarshalJSON() ([]byte, error) {
  b := bytes.NewBufferString(`"`)
  b.WriteString(e.name(int(*e)))
  b.WriteString(`"`)
  return b.Bytes(), nil
}

func (e DatabaseClusterStatus) Ref() *DatabaseClusterStatus {
  return &e
}


type DatabaseClusterTimeValuePair struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  
  TimeStamp *int64 `json:"timeStamp,omitempty"`
  
  Value *int64 `json:"value,omitempty"`
}

func (p *DatabaseClusterTimeValuePair) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias DatabaseClusterTimeValuePair

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *DatabaseClusterTimeValuePair) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias DatabaseClusterTimeValuePair
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewDatabaseClusterTimeValuePair()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.TimeStamp != nil {
        p.TimeStamp = known.TimeStamp
    }
    if known.Value != nil {
        p.Value = known.Value
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "timeStamp")
	delete(allFields, "value")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewDatabaseClusterTimeValuePair() *DatabaseClusterTimeValuePair {
  p := new(DatabaseClusterTimeValuePair)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.DatabaseClusterTimeValuePair"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}



/*
Dedicated connectivity configuration using one or more IP address pools. Each database cluster provisioned on this network receives a dedicated IP address from the available pool.
*/
type DedicatedConnectivity struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  List of IP addresses that are currently available for selection during database cluster provisioning. These IPs are within the defined pool ranges and are not currently allocated to any database cluster.
  */
  AvailableIpAddresses []import2.IPv4Address `json:"availableIpAddresses,omitempty"`
  /*
  List of IPv4 address pool entries available for allocation. Each entry defines an inclusive range (startIp to endIp). A single IP can be represented as a range where startIp equals endIp. Maximum 10 entries allowed. Entries within a network must not overlap.
  */
  IpPoolEntries []import5.IPv4Pool `json:"ipPoolEntries,omitempty"`
}

func (p *DedicatedConnectivity) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias DedicatedConnectivity

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *DedicatedConnectivity) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias DedicatedConnectivity
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewDedicatedConnectivity()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.AvailableIpAddresses != nil {
        p.AvailableIpAddresses = known.AvailableIpAddresses
    }
    if known.IpPoolEntries != nil {
        p.IpPoolEntries = known.IpPoolEntries
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "availableIpAddresses")
	delete(allFields, "ipPoolEntries")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewDedicatedConnectivity() *DedicatedConnectivity {
  p := new(DedicatedConnectivity)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.DedicatedConnectivity"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}



/*
REST response for all response codes in API path /databasemgmt/v4.1.a1/config/clusters/{extId} Delete operation
*/
type DeleteClusterApiResponse struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  
  */
  DataItemDiscriminator_ *string `json:"$dataItemDiscriminator,omitempty"`
  
  Data *OneOfDeleteClusterApiResponseData `json:"data,omitempty"`
  
  Metadata *import1.ApiResponseMetadata `json:"metadata,omitempty"`
}

func (p *DeleteClusterApiResponse) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias DeleteClusterApiResponse

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *DeleteClusterApiResponse) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias DeleteClusterApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewDeleteClusterApiResponse()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.DataItemDiscriminator_ != nil {
        p.DataItemDiscriminator_ = known.DataItemDiscriminator_
    }
    if known.Data != nil {
        p.Data = known.Data
    }
    if known.Metadata != nil {
        p.Metadata = known.Metadata
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewDeleteClusterApiResponse() *DeleteClusterApiResponse {
  p := new(DeleteClusterApiResponse)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.DeleteClusterApiResponse"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *DeleteClusterApiResponse) GetData() interface{} {
  if nil == p.Data {
    return nil
  }
  return p.Data.GetValue()
}

func (p *DeleteClusterApiResponse) SetData(v interface{}) error {
  if nil == p.Data {
    p.Data = NewOneOfDeleteClusterApiResponseData()
  }
  e := p.Data.SetValue(v)
  if nil == e {
    if nil == p.DataItemDiscriminator_ {
      p.DataItemDiscriminator_ = new(string)
    }
    *p.DataItemDiscriminator_ = *p.Data.Discriminator
  }
  return e
}


/*
REST response for all response codes in API path /databasemgmt/v4.1.a1/config/databases/{extId} Delete operation
*/
type DeleteDatabaseClusterApiResponse struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  
  */
  DataItemDiscriminator_ *string `json:"$dataItemDiscriminator,omitempty"`
  
  Data *OneOfDeleteDatabaseClusterApiResponseData `json:"data,omitempty"`
  
  Metadata *import1.ApiResponseMetadata `json:"metadata,omitempty"`
}

func (p *DeleteDatabaseClusterApiResponse) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias DeleteDatabaseClusterApiResponse

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *DeleteDatabaseClusterApiResponse) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias DeleteDatabaseClusterApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewDeleteDatabaseClusterApiResponse()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.DataItemDiscriminator_ != nil {
        p.DataItemDiscriminator_ = known.DataItemDiscriminator_
    }
    if known.Data != nil {
        p.Data = known.Data
    }
    if known.Metadata != nil {
        p.Metadata = known.Metadata
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewDeleteDatabaseClusterApiResponse() *DeleteDatabaseClusterApiResponse {
  p := new(DeleteDatabaseClusterApiResponse)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.DeleteDatabaseClusterApiResponse"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *DeleteDatabaseClusterApiResponse) GetData() interface{} {
  if nil == p.Data {
    return nil
  }
  return p.Data.GetValue()
}

func (p *DeleteDatabaseClusterApiResponse) SetData(v interface{}) error {
  if nil == p.Data {
    p.Data = NewOneOfDeleteDatabaseClusterApiResponseData()
  }
  e := p.Data.SetValue(v)
  if nil == e {
    if nil == p.DataItemDiscriminator_ {
      p.DataItemDiscriminator_ = new(string)
    }
    *p.DataItemDiscriminator_ = *p.Data.Discriminator
  }
  return e
}


/*
REST response for all response codes in API path /databasemgmt/v4.1.a1/config/networks/{extId} Delete operation
*/
type DeleteNetworkApiResponse struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  
  */
  DataItemDiscriminator_ *string `json:"$dataItemDiscriminator,omitempty"`
  
  Data *OneOfDeleteNetworkApiResponseData `json:"data,omitempty"`
  
  Metadata *import1.ApiResponseMetadata `json:"metadata,omitempty"`
}

func (p *DeleteNetworkApiResponse) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias DeleteNetworkApiResponse

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *DeleteNetworkApiResponse) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias DeleteNetworkApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewDeleteNetworkApiResponse()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.DataItemDiscriminator_ != nil {
        p.DataItemDiscriminator_ = known.DataItemDiscriminator_
    }
    if known.Data != nil {
        p.Data = known.Data
    }
    if known.Metadata != nil {
        p.Metadata = known.Metadata
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewDeleteNetworkApiResponse() *DeleteNetworkApiResponse {
  p := new(DeleteNetworkApiResponse)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.DeleteNetworkApiResponse"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *DeleteNetworkApiResponse) GetData() interface{} {
  if nil == p.Data {
    return nil
  }
  return p.Data.GetValue()
}

func (p *DeleteNetworkApiResponse) SetData(v interface{}) error {
  if nil == p.Data {
    p.Data = NewOneOfDeleteNetworkApiResponseData()
  }
  e := p.Data.SetValue(v)
  if nil == e {
    if nil == p.DataItemDiscriminator_ {
      p.DataItemDiscriminator_ = new(string)
    }
    *p.DataItemDiscriminator_ = *p.Data.Discriminator
  }
  return e
}


/*
REST response for all response codes in API path /databasemgmt/v4.1.a1/config/profiles/{extId} Delete operation
*/
type DeleteProfileApiResponse struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  
  */
  DataItemDiscriminator_ *string `json:"$dataItemDiscriminator,omitempty"`
  
  Data *OneOfDeleteProfileApiResponseData `json:"data,omitempty"`
  
  Metadata *import1.ApiResponseMetadata `json:"metadata,omitempty"`
}

func (p *DeleteProfileApiResponse) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias DeleteProfileApiResponse

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *DeleteProfileApiResponse) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias DeleteProfileApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewDeleteProfileApiResponse()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.DataItemDiscriminator_ != nil {
        p.DataItemDiscriminator_ = known.DataItemDiscriminator_
    }
    if known.Data != nil {
        p.Data = known.Data
    }
    if known.Metadata != nil {
        p.Metadata = known.Metadata
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewDeleteProfileApiResponse() *DeleteProfileApiResponse {
  p := new(DeleteProfileApiResponse)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.DeleteProfileApiResponse"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *DeleteProfileApiResponse) GetData() interface{} {
  if nil == p.Data {
    return nil
  }
  return p.Data.GetValue()
}

func (p *DeleteProfileApiResponse) SetData(v interface{}) error {
  if nil == p.Data {
    p.Data = NewOneOfDeleteProfileApiResponseData()
  }
  e := p.Data.SetValue(v)
  if nil == e {
    if nil == p.DataItemDiscriminator_ {
      p.DataItemDiscriminator_ = new(string)
    }
    *p.DataItemDiscriminator_ = *p.Data.Discriminator
  }
  return e
}


/*
REST response for all response codes in API path /databasemgmt/v4.1.a1/config/databases/{extId}/$actions/deregister Post operation
*/
type DeregisterDatabaseClusterApiResponse struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  
  */
  DataItemDiscriminator_ *string `json:"$dataItemDiscriminator,omitempty"`
  
  Data *OneOfDeregisterDatabaseClusterApiResponseData `json:"data,omitempty"`
  
  Metadata *import1.ApiResponseMetadata `json:"metadata,omitempty"`
}

func (p *DeregisterDatabaseClusterApiResponse) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias DeregisterDatabaseClusterApiResponse

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *DeregisterDatabaseClusterApiResponse) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias DeregisterDatabaseClusterApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewDeregisterDatabaseClusterApiResponse()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.DataItemDiscriminator_ != nil {
        p.DataItemDiscriminator_ = known.DataItemDiscriminator_
    }
    if known.Data != nil {
        p.Data = known.Data
    }
    if known.Metadata != nil {
        p.Metadata = known.Metadata
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewDeregisterDatabaseClusterApiResponse() *DeregisterDatabaseClusterApiResponse {
  p := new(DeregisterDatabaseClusterApiResponse)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.DeregisterDatabaseClusterApiResponse"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *DeregisterDatabaseClusterApiResponse) GetData() interface{} {
  if nil == p.Data {
    return nil
  }
  return p.Data.GetValue()
}

func (p *DeregisterDatabaseClusterApiResponse) SetData(v interface{}) error {
  if nil == p.Data {
    p.Data = NewOneOfDeregisterDatabaseClusterApiResponseData()
  }
  e := p.Data.SetValue(v)
  if nil == e {
    if nil == p.DataItemDiscriminator_ {
      p.DataItemDiscriminator_ = new(string)
    }
    *p.DataItemDiscriminator_ = *p.Data.Discriminator
  }
  return e
}



/*
Database engine type for the profile
*/
type EngineType int

const(
  ENGINETYPE_UNKNOWN EngineType = 0
  ENGINETYPE_REDACTED EngineType = 1
  ENGINETYPE_POSTGRES_DATABASE EngineType = 2
  ENGINETYPE_ORACLE_DATABASE EngineType = 3
  ENGINETYPE_MARIADB_DATABASE EngineType = 4
  ENGINETYPE_MYSQL_DATABASE EngineType = 5
  ENGINETYPE_SQLSERVER_DATABASE EngineType = 6
  ENGINETYPE_MONGODB_DATABASE EngineType = 7
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *EngineType) name(index int) string {
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "POSTGRES_DATABASE",
    "ORACLE_DATABASE",
    "MARIADB_DATABASE",
    "MYSQL_DATABASE",
    "SQLSERVER_DATABASE",
    "MONGODB_DATABASE",
  }
  if index < 0 || index >= len(names) {
    return "$UNKNOWN"
  }
  return names[index]
}

// Returns the name of the enum
func (e EngineType) GetName() string {
  index := int(e)
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "POSTGRES_DATABASE",
    "ORACLE_DATABASE",
    "MARIADB_DATABASE",
    "MYSQL_DATABASE",
    "SQLSERVER_DATABASE",
    "MONGODB_DATABASE",
  }
  if index < 0 || index >= len(names) {
    return "$UNKNOWN"
  }
  return names[index]
}

// Returns the enum type given a string value
func (e *EngineType) index(name string) EngineType {
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "POSTGRES_DATABASE",
    "ORACLE_DATABASE",
    "MARIADB_DATABASE",
    "MYSQL_DATABASE",
    "SQLSERVER_DATABASE",
    "MONGODB_DATABASE",
  }
  for idx := range names {
    if names[idx] == name {
      return EngineType(idx)
    }
  }
  return ENGINETYPE_UNKNOWN
}

func (e *EngineType) UnmarshalJSON(b []byte) error {
  var enumStr string
  if err := json.Unmarshal(b, &enumStr); err != nil {
    return errors.New(fmt.Sprintf("Unable to unmarshal for EngineType:%s", err))
  }
  *e = e.index(enumStr)
  return nil
}

func (e *EngineType) MarshalJSON() ([]byte, error) {
  b := bytes.NewBufferString(`"`)
  b.WriteString(e.name(int(*e)))
  b.WriteString(`"`)
  return b.Bytes(), nil
}

func (e EngineType) Ref() *EngineType {
  return &e
}

/*
REST response for all response codes in API path /databasemgmt/v4.1.a1/config/clusters/{extId} Get operation
*/
type GetClusterApiResponse struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  
  */
  DataItemDiscriminator_ *string `json:"$dataItemDiscriminator,omitempty"`
  
  Data *OneOfGetClusterApiResponseData `json:"data,omitempty"`
  
  Metadata *import1.ApiResponseMetadata `json:"metadata,omitempty"`
}

func (p *GetClusterApiResponse) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias GetClusterApiResponse

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *GetClusterApiResponse) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias GetClusterApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewGetClusterApiResponse()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.DataItemDiscriminator_ != nil {
        p.DataItemDiscriminator_ = known.DataItemDiscriminator_
    }
    if known.Data != nil {
        p.Data = known.Data
    }
    if known.Metadata != nil {
        p.Metadata = known.Metadata
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewGetClusterApiResponse() *GetClusterApiResponse {
  p := new(GetClusterApiResponse)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.GetClusterApiResponse"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *GetClusterApiResponse) GetData() interface{} {
  if nil == p.Data {
    return nil
  }
  return p.Data.GetValue()
}

func (p *GetClusterApiResponse) SetData(v interface{}) error {
  if nil == p.Data {
    p.Data = NewOneOfGetClusterApiResponseData()
  }
  e := p.Data.SetValue(v)
  if nil == e {
    if nil == p.DataItemDiscriminator_ {
      p.DataItemDiscriminator_ = new(string)
    }
    *p.DataItemDiscriminator_ = *p.Data.Discriminator
  }
  return e
}


/*
REST response for all response codes in API path /databasemgmt/v4.1.a1/config/databases/{extId} Get operation
*/
type GetDatabaseClusterApiResponse struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  
  */
  DataItemDiscriminator_ *string `json:"$dataItemDiscriminator,omitempty"`
  
  Data *OneOfGetDatabaseClusterApiResponseData `json:"data,omitempty"`
  
  Metadata *import1.ApiResponseMetadata `json:"metadata,omitempty"`
}

func (p *GetDatabaseClusterApiResponse) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias GetDatabaseClusterApiResponse

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *GetDatabaseClusterApiResponse) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias GetDatabaseClusterApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewGetDatabaseClusterApiResponse()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.DataItemDiscriminator_ != nil {
        p.DataItemDiscriminator_ = known.DataItemDiscriminator_
    }
    if known.Data != nil {
        p.Data = known.Data
    }
    if known.Metadata != nil {
        p.Metadata = known.Metadata
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewGetDatabaseClusterApiResponse() *GetDatabaseClusterApiResponse {
  p := new(GetDatabaseClusterApiResponse)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.GetDatabaseClusterApiResponse"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *GetDatabaseClusterApiResponse) GetData() interface{} {
  if nil == p.Data {
    return nil
  }
  return p.Data.GetValue()
}

func (p *GetDatabaseClusterApiResponse) SetData(v interface{}) error {
  if nil == p.Data {
    p.Data = NewOneOfGetDatabaseClusterApiResponseData()
  }
  e := p.Data.SetValue(v)
  if nil == e {
    if nil == p.DataItemDiscriminator_ {
      p.DataItemDiscriminator_ = new(string)
    }
    *p.DataItemDiscriminator_ = *p.Data.Discriminator
  }
  return e
}


/*
REST response for all response codes in API path /databasemgmt/v4.1.a1/config/networks/{extId} Get operation
*/
type GetNetworkApiResponse struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  
  */
  DataItemDiscriminator_ *string `json:"$dataItemDiscriminator,omitempty"`
  
  Data *OneOfGetNetworkApiResponseData `json:"data,omitempty"`
  
  Metadata *import1.ApiResponseMetadata `json:"metadata,omitempty"`
}

func (p *GetNetworkApiResponse) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias GetNetworkApiResponse

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *GetNetworkApiResponse) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias GetNetworkApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewGetNetworkApiResponse()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.DataItemDiscriminator_ != nil {
        p.DataItemDiscriminator_ = known.DataItemDiscriminator_
    }
    if known.Data != nil {
        p.Data = known.Data
    }
    if known.Metadata != nil {
        p.Metadata = known.Metadata
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewGetNetworkApiResponse() *GetNetworkApiResponse {
  p := new(GetNetworkApiResponse)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.GetNetworkApiResponse"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *GetNetworkApiResponse) GetData() interface{} {
  if nil == p.Data {
    return nil
  }
  return p.Data.GetValue()
}

func (p *GetNetworkApiResponse) SetData(v interface{}) error {
  if nil == p.Data {
    p.Data = NewOneOfGetNetworkApiResponseData()
  }
  e := p.Data.SetValue(v)
  if nil == e {
    if nil == p.DataItemDiscriminator_ {
      p.DataItemDiscriminator_ = new(string)
    }
    *p.DataItemDiscriminator_ = *p.Data.Discriminator
  }
  return e
}


/*
REST response for all response codes in API path /databasemgmt/v4.1.a1/config/profiles/{extId} Get operation
*/
type GetProfileApiResponse struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  
  */
  DataItemDiscriminator_ *string `json:"$dataItemDiscriminator,omitempty"`
  
  Data *OneOfGetProfileApiResponseData `json:"data,omitempty"`
  
  Metadata *import1.ApiResponseMetadata `json:"metadata,omitempty"`
}

func (p *GetProfileApiResponse) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias GetProfileApiResponse

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *GetProfileApiResponse) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias GetProfileApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewGetProfileApiResponse()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.DataItemDiscriminator_ != nil {
        p.DataItemDiscriminator_ = known.DataItemDiscriminator_
    }
    if known.Data != nil {
        p.Data = known.Data
    }
    if known.Metadata != nil {
        p.Metadata = known.Metadata
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewGetProfileApiResponse() *GetProfileApiResponse {
  p := new(GetProfileApiResponse)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.GetProfileApiResponse"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *GetProfileApiResponse) GetData() interface{} {
  if nil == p.Data {
    return nil
  }
  return p.Data.GetValue()
}

func (p *GetProfileApiResponse) SetData(v interface{}) error {
  if nil == p.Data {
    p.Data = NewOneOfGetProfileApiResponseData()
  }
  e := p.Data.SetValue(v)
  if nil == e {
    if nil == p.DataItemDiscriminator_ {
      p.DataItemDiscriminator_ = new(string)
    }
    *p.DataItemDiscriminator_ = *p.Data.Discriminator
  }
  return e
}



/*
Ingress mode defining how external traffic reaches database workloads on the Kubernetes cluster
*/
type IngressMode int

const(
  INGRESSMODE_UNKNOWN IngressMode = 0
  INGRESSMODE_REDACTED IngressMode = 1
  INGRESSMODE_METALLB_L2_ARP IngressMode = 2
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *IngressMode) name(index int) string {
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "METALLB_L2_ARP",
  }
  if index < 0 || index >= len(names) {
    return "$UNKNOWN"
  }
  return names[index]
}

// Returns the name of the enum
func (e IngressMode) GetName() string {
  index := int(e)
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "METALLB_L2_ARP",
  }
  if index < 0 || index >= len(names) {
    return "$UNKNOWN"
  }
  return names[index]
}

// Returns the enum type given a string value
func (e *IngressMode) index(name string) IngressMode {
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "METALLB_L2_ARP",
  }
  for idx := range names {
    if names[idx] == name {
      return IngressMode(idx)
    }
  }
  return INGRESSMODE_UNKNOWN
}

func (e *IngressMode) UnmarshalJSON(b []byte) error {
  var enumStr string
  if err := json.Unmarshal(b, &enumStr); err != nil {
    return errors.New(fmt.Sprintf("Unable to unmarshal for IngressMode:%s", err))
  }
  *e = e.index(enumStr)
  return nil
}

func (e *IngressMode) MarshalJSON() ([]byte, error) {
  b := bytes.NewBufferString(`"`)
  b.WriteString(e.name(int(*e)))
  b.WriteString(`"`)
  return b.Bytes(), nil
}

func (e IngressMode) Ref() *IngressMode {
  return &e
}

/*
Lightweight reference to a Kubernetes cluster
*/
type KubernetesClusterReference struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  UUID of the Kubernetes cluster
  */
  ExtId *string `json:"extId,omitempty"`
  /*
  Name of the Kubernetes cluster
  */
  Name *string `json:"name,omitempty"`
}

func (p *KubernetesClusterReference) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias KubernetesClusterReference

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *KubernetesClusterReference) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias KubernetesClusterReference
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewKubernetesClusterReference()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.ExtId != nil {
        p.ExtId = known.ExtId
    }
    if known.Name != nil {
        p.Name = known.Name
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "extId")
	delete(allFields, "name")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewKubernetesClusterReference() *KubernetesClusterReference {
  p := new(KubernetesClusterReference)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.KubernetesClusterReference"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}



/*
Kubernetes Service Resource
*/
type KubernetesServiceResource struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  
  Host *import2.FQDN `json:"host,omitempty"`
  /*
  Name of the Kubernetes service resource
  */
  Name *string `json:"name,omitempty"`
  /*
  Port of the Kubernetes service resource
  */
  Port *int `json:"port,omitempty"`
  
  Type *KubernetesServiceType `json:"type,omitempty"`
}

func (p *KubernetesServiceResource) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias KubernetesServiceResource

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *KubernetesServiceResource) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias KubernetesServiceResource
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewKubernetesServiceResource()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.Host != nil {
        p.Host = known.Host
    }
    if known.Name != nil {
        p.Name = known.Name
    }
    if known.Port != nil {
        p.Port = known.Port
    }
    if known.Type != nil {
        p.Type = known.Type
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "host")
	delete(allFields, "name")
	delete(allFields, "port")
	delete(allFields, "type")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewKubernetesServiceResource() *KubernetesServiceResource {
  p := new(KubernetesServiceResource)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.KubernetesServiceResource"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}




/*
Type of Kubernetes service (ClusterIP, NodePort, LoadBalancer, or ExternalName)
*/
type KubernetesServiceType int

const(
  KUBERNETESSERVICETYPE_UNKNOWN KubernetesServiceType = 0
  KUBERNETESSERVICETYPE_REDACTED KubernetesServiceType = 1
  KUBERNETESSERVICETYPE_CLUSTER_IP KubernetesServiceType = 2
  KUBERNETESSERVICETYPE_NODE_PORT KubernetesServiceType = 3
  KUBERNETESSERVICETYPE_LOAD_BALANCER KubernetesServiceType = 4
  KUBERNETESSERVICETYPE_EXTERNAL_NAME KubernetesServiceType = 5
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *KubernetesServiceType) name(index int) string {
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "CLUSTER_IP",
    "NODE_PORT",
    "LOAD_BALANCER",
    "EXTERNAL_NAME",
  }
  if index < 0 || index >= len(names) {
    return "$UNKNOWN"
  }
  return names[index]
}

// Returns the name of the enum
func (e KubernetesServiceType) GetName() string {
  index := int(e)
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "CLUSTER_IP",
    "NODE_PORT",
    "LOAD_BALANCER",
    "EXTERNAL_NAME",
  }
  if index < 0 || index >= len(names) {
    return "$UNKNOWN"
  }
  return names[index]
}

// Returns the enum type given a string value
func (e *KubernetesServiceType) index(name string) KubernetesServiceType {
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "CLUSTER_IP",
    "NODE_PORT",
    "LOAD_BALANCER",
    "EXTERNAL_NAME",
  }
  for idx := range names {
    if names[idx] == name {
      return KubernetesServiceType(idx)
    }
  }
  return KUBERNETESSERVICETYPE_UNKNOWN
}

func (e *KubernetesServiceType) UnmarshalJSON(b []byte) error {
  var enumStr string
  if err := json.Unmarshal(b, &enumStr); err != nil {
    return errors.New(fmt.Sprintf("Unable to unmarshal for KubernetesServiceType:%s", err))
  }
  *e = e.index(enumStr)
  return nil
}

func (e *KubernetesServiceType) MarshalJSON() ([]byte, error) {
  b := bytes.NewBufferString(`"`)
  b.WriteString(e.name(int(*e)))
  b.WriteString(`"`)
  return b.Bytes(), nil
}

func (e KubernetesServiceType) Ref() *KubernetesServiceType {
  return &e
}

/*
REST response for all response codes in API path /databasemgmt/v4.1.a1/config/clusters Get operation
*/
type ListClustersApiResponse struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  
  */
  DataItemDiscriminator_ *string `json:"$dataItemDiscriminator,omitempty"`
  
  Data *OneOfListClustersApiResponseData `json:"data,omitempty"`
  
  Metadata *import1.ApiResponseMetadata `json:"metadata,omitempty"`
}

func (p *ListClustersApiResponse) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias ListClustersApiResponse

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *ListClustersApiResponse) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias ListClustersApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewListClustersApiResponse()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.DataItemDiscriminator_ != nil {
        p.DataItemDiscriminator_ = known.DataItemDiscriminator_
    }
    if known.Data != nil {
        p.Data = known.Data
    }
    if known.Metadata != nil {
        p.Metadata = known.Metadata
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewListClustersApiResponse() *ListClustersApiResponse {
  p := new(ListClustersApiResponse)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.ListClustersApiResponse"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *ListClustersApiResponse) GetData() interface{} {
  if nil == p.Data {
    return nil
  }
  return p.Data.GetValue()
}

func (p *ListClustersApiResponse) SetData(v interface{}) error {
  if nil == p.Data {
    p.Data = NewOneOfListClustersApiResponseData()
  }
  e := p.Data.SetValue(v)
  if nil == e {
    if nil == p.DataItemDiscriminator_ {
      p.DataItemDiscriminator_ = new(string)
    }
    *p.DataItemDiscriminator_ = *p.Data.Discriminator
  }
  return e
}


/*
REST response for all response codes in API path /databasemgmt/v4.1.a1/config/databases Get operation
*/
type ListDatabaseClustersApiResponse struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  
  */
  DataItemDiscriminator_ *string `json:"$dataItemDiscriminator,omitempty"`
  
  Data *OneOfListDatabaseClustersApiResponseData `json:"data,omitempty"`
  
  Metadata *import1.ApiResponseMetadata `json:"metadata,omitempty"`
}

func (p *ListDatabaseClustersApiResponse) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias ListDatabaseClustersApiResponse

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *ListDatabaseClustersApiResponse) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias ListDatabaseClustersApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewListDatabaseClustersApiResponse()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.DataItemDiscriminator_ != nil {
        p.DataItemDiscriminator_ = known.DataItemDiscriminator_
    }
    if known.Data != nil {
        p.Data = known.Data
    }
    if known.Metadata != nil {
        p.Metadata = known.Metadata
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewListDatabaseClustersApiResponse() *ListDatabaseClustersApiResponse {
  p := new(ListDatabaseClustersApiResponse)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.ListDatabaseClustersApiResponse"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *ListDatabaseClustersApiResponse) GetData() interface{} {
  if nil == p.Data {
    return nil
  }
  return p.Data.GetValue()
}

func (p *ListDatabaseClustersApiResponse) SetData(v interface{}) error {
  if nil == p.Data {
    p.Data = NewOneOfListDatabaseClustersApiResponseData()
  }
  e := p.Data.SetValue(v)
  if nil == e {
    if nil == p.DataItemDiscriminator_ {
      p.DataItemDiscriminator_ = new(string)
    }
    *p.DataItemDiscriminator_ = *p.Data.Discriminator
  }
  return e
}


/*
REST response for all response codes in API path /databasemgmt/v4.1.a1/config/networks Get operation
*/
type ListNetworksApiResponse struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  
  */
  DataItemDiscriminator_ *string `json:"$dataItemDiscriminator,omitempty"`
  
  Data *OneOfListNetworksApiResponseData `json:"data,omitempty"`
  
  Metadata *import1.ApiResponseMetadata `json:"metadata,omitempty"`
}

func (p *ListNetworksApiResponse) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias ListNetworksApiResponse

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *ListNetworksApiResponse) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias ListNetworksApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewListNetworksApiResponse()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.DataItemDiscriminator_ != nil {
        p.DataItemDiscriminator_ = known.DataItemDiscriminator_
    }
    if known.Data != nil {
        p.Data = known.Data
    }
    if known.Metadata != nil {
        p.Metadata = known.Metadata
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewListNetworksApiResponse() *ListNetworksApiResponse {
  p := new(ListNetworksApiResponse)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.ListNetworksApiResponse"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *ListNetworksApiResponse) GetData() interface{} {
  if nil == p.Data {
    return nil
  }
  return p.Data.GetValue()
}

func (p *ListNetworksApiResponse) SetData(v interface{}) error {
  if nil == p.Data {
    p.Data = NewOneOfListNetworksApiResponseData()
  }
  e := p.Data.SetValue(v)
  if nil == e {
    if nil == p.DataItemDiscriminator_ {
      p.DataItemDiscriminator_ = new(string)
    }
    *p.DataItemDiscriminator_ = *p.Data.Discriminator
  }
  return e
}


/*
REST response for all response codes in API path /databasemgmt/v4.1.a1/config/profiles Get operation
*/
type ListProfilesApiResponse struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  
  */
  DataItemDiscriminator_ *string `json:"$dataItemDiscriminator,omitempty"`
  
  Data *OneOfListProfilesApiResponseData `json:"data,omitempty"`
  
  Metadata *import1.ApiResponseMetadata `json:"metadata,omitempty"`
}

func (p *ListProfilesApiResponse) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias ListProfilesApiResponse

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *ListProfilesApiResponse) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias ListProfilesApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewListProfilesApiResponse()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.DataItemDiscriminator_ != nil {
        p.DataItemDiscriminator_ = known.DataItemDiscriminator_
    }
    if known.Data != nil {
        p.Data = known.Data
    }
    if known.Metadata != nil {
        p.Metadata = known.Metadata
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewListProfilesApiResponse() *ListProfilesApiResponse {
  p := new(ListProfilesApiResponse)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.ListProfilesApiResponse"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *ListProfilesApiResponse) GetData() interface{} {
  if nil == p.Data {
    return nil
  }
  return p.Data.GetValue()
}

func (p *ListProfilesApiResponse) SetData(v interface{}) error {
  if nil == p.Data {
    p.Data = NewOneOfListProfilesApiResponseData()
  }
  e := p.Data.SetValue(v)
  if nil == e {
    if nil == p.DataItemDiscriminator_ {
      p.DataItemDiscriminator_ = new(string)
    }
    *p.DataItemDiscriminator_ = *p.Data.Discriminator
  }
  return e
}


/*
The Network resource comprises common metadata and a network-specific definition. The spec field is oneOf the corresponding network variants based on the selected type.
*/
type Network struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  External identifier (UUID) of the cluster the network belongs to. For container networks this is the Kubernetes cluster; for VM networks it is the Prism Element cluster.
  */
  ClusterExtId *string `json:"clusterExtId"`
  
  CreatedBy *CreatedBy `json:"createdBy,omitempty"`
  /*
  Timestamp when the network was created
  */
  CreationTime *time.Time `json:"creationTime,omitempty"`
  /*
  Description of the network
  */
  Description *string `json:"description,omitempty"`
  /*
  A globally unique identifier of an instance that is suitable for external consumption.
  */
  ExtId *string `json:"extId,omitempty"`
  /*
  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
  */
  Links []import1.ApiLink `json:"links,omitempty"`
  /*
  Network name
  */
  Name *string `json:"name"`
  /*
  
  */
  NetworkDetailsItemDiscriminator_ *string `json:"$networkDetailsItemDiscriminator,omitempty"`
  /*
  Variant-specific network definition based on the selected type
  */
  NetworkDetails *OneOfNetworkNetworkDetails `json:"networkDetails"`
  
  Status *NetworkStatus `json:"status,omitempty"`
  /*
  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this Id to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
  */
  TenantId *string `json:"tenantId,omitempty"`
  
  Type *NetworkType `json:"type,omitempty"`
  /*
  Timestamp when the network was last updated
  */
  UpdatedTime *time.Time `json:"updatedTime,omitempty"`
}

func (p *Network) MarshalJSON() ([]byte, error) {
  type NetworkProxy Network

  // Step 1: Marshal known fields via proxy to enforce required fields
  baseStruct := struct {
    *NetworkProxy
    ClusterExtId *string `json:"clusterExtId,omitempty"`
    Name *string `json:"name,omitempty"`
    NetworkDetails *OneOfNetworkNetworkDetails `json:"networkDetails,omitempty"`
  }{
    NetworkProxy : (*NetworkProxy)(p),
    ClusterExtId : p.ClusterExtId,
    Name : p.Name,
    NetworkDetails : p.NetworkDetails,
  }

  known, err := json.Marshal(baseStruct)
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *Network) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias Network
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewNetwork()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.ClusterExtId != nil {
        p.ClusterExtId = known.ClusterExtId
    }
    if known.CreatedBy != nil {
        p.CreatedBy = known.CreatedBy
    }
    if known.CreationTime != nil {
        p.CreationTime = known.CreationTime
    }
    if known.Description != nil {
        p.Description = known.Description
    }
    if known.ExtId != nil {
        p.ExtId = known.ExtId
    }
    if known.Links != nil {
        p.Links = known.Links
    }
    if known.Name != nil {
        p.Name = known.Name
    }
    if known.NetworkDetailsItemDiscriminator_ != nil {
        p.NetworkDetailsItemDiscriminator_ = known.NetworkDetailsItemDiscriminator_
    }
    if known.NetworkDetails != nil {
        p.NetworkDetails = known.NetworkDetails
    }
    if known.Status != nil {
        p.Status = known.Status
    }
    if known.TenantId != nil {
        p.TenantId = known.TenantId
    }
    if known.Type != nil {
        p.Type = known.Type
    }
    if known.UpdatedTime != nil {
        p.UpdatedTime = known.UpdatedTime
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "clusterExtId")
	delete(allFields, "createdBy")
	delete(allFields, "creationTime")
	delete(allFields, "description")
	delete(allFields, "extId")
	delete(allFields, "links")
	delete(allFields, "name")
	delete(allFields, "$networkDetailsItemDiscriminator")
	delete(allFields, "networkDetails")
	delete(allFields, "status")
	delete(allFields, "tenantId")
	delete(allFields, "type")
	delete(allFields, "updatedTime")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewNetwork() *Network {
  p := new(Network)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.Network"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *Network) GetNetworkDetails() interface{} {
  if nil == p.NetworkDetails {
    return nil
  }
  return p.NetworkDetails.GetValue()
}

func (p *Network) SetNetworkDetails(v interface{}) error {
  if nil == p.NetworkDetails {
    p.NetworkDetails = NewOneOfNetworkNetworkDetails()
  }
  e := p.NetworkDetails.SetValue(v)
  if nil == e {
    if nil == p.NetworkDetailsItemDiscriminator_ {
      p.NetworkDetailsItemDiscriminator_ = new(string)
    }
    *p.NetworkDetailsItemDiscriminator_ = *p.NetworkDetails.Discriminator
  }
  return e
}



/*
Current status of the network
*/
type NetworkStatus int

const(
  NETWORKSTATUS_UNKNOWN NetworkStatus = 0
  NETWORKSTATUS_REDACTED NetworkStatus = 1
  NETWORKSTATUS_ACTIVE NetworkStatus = 2
  NETWORKSTATUS_DELETED NetworkStatus = 3
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *NetworkStatus) name(index int) string {
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "ACTIVE",
    "DELETED",
  }
  if index < 0 || index >= len(names) {
    return "$UNKNOWN"
  }
  return names[index]
}

// Returns the name of the enum
func (e NetworkStatus) GetName() string {
  index := int(e)
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "ACTIVE",
    "DELETED",
  }
  if index < 0 || index >= len(names) {
    return "$UNKNOWN"
  }
  return names[index]
}

// Returns the enum type given a string value
func (e *NetworkStatus) index(name string) NetworkStatus {
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "ACTIVE",
    "DELETED",
  }
  for idx := range names {
    if names[idx] == name {
      return NetworkStatus(idx)
    }
  }
  return NETWORKSTATUS_UNKNOWN
}

func (e *NetworkStatus) UnmarshalJSON(b []byte) error {
  var enumStr string
  if err := json.Unmarshal(b, &enumStr); err != nil {
    return errors.New(fmt.Sprintf("Unable to unmarshal for NetworkStatus:%s", err))
  }
  *e = e.index(enumStr)
  return nil
}

func (e *NetworkStatus) MarshalJSON() ([]byte, error) {
  b := bytes.NewBufferString(`"`)
  b.WriteString(e.name(int(*e)))
  b.WriteString(`"`)
  return b.Bytes(), nil
}

func (e NetworkStatus) Ref() *NetworkStatus {
  return &e
}


/*
Type of network configuration
*/
type NetworkType int

const(
  NETWORKTYPE_UNKNOWN NetworkType = 0
  NETWORKTYPE_REDACTED NetworkType = 1
  NETWORKTYPE_CONTAINER_NETWORK NetworkType = 2
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *NetworkType) name(index int) string {
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "CONTAINER_NETWORK",
  }
  if index < 0 || index >= len(names) {
    return "$UNKNOWN"
  }
  return names[index]
}

// Returns the name of the enum
func (e NetworkType) GetName() string {
  index := int(e)
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "CONTAINER_NETWORK",
  }
  if index < 0 || index >= len(names) {
    return "$UNKNOWN"
  }
  return names[index]
}

// Returns the enum type given a string value
func (e *NetworkType) index(name string) NetworkType {
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "CONTAINER_NETWORK",
  }
  for idx := range names {
    if names[idx] == name {
      return NetworkType(idx)
    }
  }
  return NETWORKTYPE_UNKNOWN
}

func (e *NetworkType) UnmarshalJSON(b []byte) error {
  var enumStr string
  if err := json.Unmarshal(b, &enumStr); err != nil {
    return errors.New(fmt.Sprintf("Unable to unmarshal for NetworkType:%s", err))
  }
  *e = e.index(enumStr)
  return nil
}

func (e *NetworkType) MarshalJSON() ([]byte, error) {
  b := bytes.NewBufferString(`"`)
  b.WriteString(e.name(int(*e)))
  b.WriteString(`"`)
  return b.Bytes(), nil
}

func (e NetworkType) Ref() *NetworkType {
  return &e
}

/*
The Profile resource comprises common metadata and a profile-specific definition. The spec field is oneOf the corresponding profile variants based on the selected type.
*/
type Profile struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  
  CreatedBy *CreatedBy `json:"createdBy,omitempty"`
  /*
  Timestamp when the profile was created
  */
  CreationTime *time.Time `json:"creationTime,omitempty"`
  /*
  Description of the profile
  */
  Description *string `json:"description,omitempty"`
  
  EngineType *EngineType `json:"engineType,omitempty"`
  /*
  A globally unique identifier of an instance that is suitable for external consumption.
  */
  ExtId *string `json:"extId,omitempty"`
  /*
  Indicates whether the profile is deprecated. Deprecated profiles are not available in provisioning and patching.
  */
  IsDeprecated *bool `json:"isDeprecated,omitempty"`
  /*
  Indicates whether the profile is published. Unpublished profiles are only displayed to the owner (admin) in provisioning and patching.
  */
  IsPublished *bool `json:"isPublished,omitempty"`
  /*
  Indicates whether the profile is system generated.
  */
  IsSystemGenerated *bool `json:"isSystemGenerated,omitempty"`
  /*
  A HATEOAS style link for the response.  Each link contains a user-friendly name identifying the link and an address for retrieving the particular resource.
  */
  Links []import1.ApiLink `json:"links,omitempty"`
  /*
  Name of the profile
  */
  Name *string `json:"name,omitempty"`
  /*
  
  */
  ProfileDetailsItemDiscriminator_ *string `json:"$profileDetailsItemDiscriminator,omitempty"`
  /*
  Variant-specific definition based on the selected profile type
  */
  ProfileDetails *OneOfProfileProfileDetails `json:"profileDetails,omitempty"`
  
  Status *ProfileStatus `json:"status,omitempty"`
  /*
  A globally unique identifier that represents the tenant that owns this entity. The system automatically assigns it, and it and is immutable from an API consumer perspective (some use cases may cause this Id to change - For instance, a use case may require the transfer of ownership of the entity, but these cases are handled automatically on the server).
  */
  TenantId *string `json:"tenantId,omitempty"`
  
  Type *ProfileType `json:"type,omitempty"`
  /*
  Timestamp when the profile was last updated
  */
  UpdatedTime *time.Time `json:"updatedTime,omitempty"`
  /*
  Number of resources currently using this profile
  */
  UsedCount *int64 `json:"usedCount,omitempty"`
}

func (p *Profile) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias Profile

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *Profile) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias Profile
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewProfile()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.CreatedBy != nil {
        p.CreatedBy = known.CreatedBy
    }
    if known.CreationTime != nil {
        p.CreationTime = known.CreationTime
    }
    if known.Description != nil {
        p.Description = known.Description
    }
    if known.EngineType != nil {
        p.EngineType = known.EngineType
    }
    if known.ExtId != nil {
        p.ExtId = known.ExtId
    }
    if known.IsDeprecated != nil {
        p.IsDeprecated = known.IsDeprecated
    }
    if known.IsPublished != nil {
        p.IsPublished = known.IsPublished
    }
    if known.IsSystemGenerated != nil {
        p.IsSystemGenerated = known.IsSystemGenerated
    }
    if known.Links != nil {
        p.Links = known.Links
    }
    if known.Name != nil {
        p.Name = known.Name
    }
    if known.ProfileDetailsItemDiscriminator_ != nil {
        p.ProfileDetailsItemDiscriminator_ = known.ProfileDetailsItemDiscriminator_
    }
    if known.ProfileDetails != nil {
        p.ProfileDetails = known.ProfileDetails
    }
    if known.Status != nil {
        p.Status = known.Status
    }
    if known.TenantId != nil {
        p.TenantId = known.TenantId
    }
    if known.Type != nil {
        p.Type = known.Type
    }
    if known.UpdatedTime != nil {
        p.UpdatedTime = known.UpdatedTime
    }
    if known.UsedCount != nil {
        p.UsedCount = known.UsedCount
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "createdBy")
	delete(allFields, "creationTime")
	delete(allFields, "description")
	delete(allFields, "engineType")
	delete(allFields, "extId")
	delete(allFields, "isDeprecated")
	delete(allFields, "isPublished")
	delete(allFields, "isSystemGenerated")
	delete(allFields, "links")
	delete(allFields, "name")
	delete(allFields, "$profileDetailsItemDiscriminator")
	delete(allFields, "profileDetails")
	delete(allFields, "status")
	delete(allFields, "tenantId")
	delete(allFields, "type")
	delete(allFields, "updatedTime")
	delete(allFields, "usedCount")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewProfile() *Profile {
  p := new(Profile)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.Profile"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}

  p.IsDeprecated = new(bool)
  *p.IsDeprecated = false
  p.IsPublished = new(bool)
  *p.IsPublished = false
  p.IsSystemGenerated = new(bool)
  *p.IsSystemGenerated = false


  return p
}

func (p *Profile) GetProfileDetails() interface{} {
  if nil == p.ProfileDetails {
    return nil
  }
  return p.ProfileDetails.GetValue()
}

func (p *Profile) SetProfileDetails(v interface{}) error {
  if nil == p.ProfileDetails {
    p.ProfileDetails = NewOneOfProfileProfileDetails()
  }
  e := p.ProfileDetails.SetValue(v)
  if nil == e {
    if nil == p.ProfileDetailsItemDiscriminator_ {
      p.ProfileDetailsItemDiscriminator_ = new(string)
    }
    *p.ProfileDetailsItemDiscriminator_ = *p.ProfileDetails.Discriminator
  }
  return e
}



/*
Current status of the profile
*/
type ProfileStatus int

const(
  PROFILESTATUS_UNKNOWN ProfileStatus = 0
  PROFILESTATUS_REDACTED ProfileStatus = 1
  PROFILESTATUS_ACTIVE ProfileStatus = 2
  PROFILESTATUS_DELETED ProfileStatus = 3
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *ProfileStatus) name(index int) string {
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "ACTIVE",
    "DELETED",
  }
  if index < 0 || index >= len(names) {
    return "$UNKNOWN"
  }
  return names[index]
}

// Returns the name of the enum
func (e ProfileStatus) GetName() string {
  index := int(e)
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "ACTIVE",
    "DELETED",
  }
  if index < 0 || index >= len(names) {
    return "$UNKNOWN"
  }
  return names[index]
}

// Returns the enum type given a string value
func (e *ProfileStatus) index(name string) ProfileStatus {
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "ACTIVE",
    "DELETED",
  }
  for idx := range names {
    if names[idx] == name {
      return ProfileStatus(idx)
    }
  }
  return PROFILESTATUS_UNKNOWN
}

func (e *ProfileStatus) UnmarshalJSON(b []byte) error {
  var enumStr string
  if err := json.Unmarshal(b, &enumStr); err != nil {
    return errors.New(fmt.Sprintf("Unable to unmarshal for ProfileStatus:%s", err))
  }
  *e = e.index(enumStr)
  return nil
}

func (e *ProfileStatus) MarshalJSON() ([]byte, error) {
  b := bytes.NewBufferString(`"`)
  b.WriteString(e.name(int(*e)))
  b.WriteString(`"`)
  return b.Bytes(), nil
}

func (e ProfileStatus) Ref() *ProfileStatus {
  return &e
}


/*
Type of profile configuration
*/
type ProfileType int

const(
  PROFILETYPE_UNKNOWN ProfileType = 0
  PROFILETYPE_REDACTED ProfileType = 1
  PROFILETYPE_CONTAINER_SOFTWARE_PROFILE ProfileType = 2
  PROFILETYPE_CONTAINER_COMPUTE_PROFILE ProfileType = 3
  PROFILETYPE_CONTAINER_DATABASE_PARAMETERS_PROFILE ProfileType = 4
  PROFILETYPE_CONTAINER_NETWORK_PROFILE ProfileType = 5
)

// Returns the name of the enum given an ordinal number
//
// Deprecated: Please use GetName instead of name
func (e *ProfileType) name(index int) string {
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "CONTAINER_SOFTWARE_PROFILE",
    "CONTAINER_COMPUTE_PROFILE",
    "CONTAINER_DATABASE_PARAMETERS_PROFILE",
    "CONTAINER_NETWORK_PROFILE",
  }
  if index < 0 || index >= len(names) {
    return "$UNKNOWN"
  }
  return names[index]
}

// Returns the name of the enum
func (e ProfileType) GetName() string {
  index := int(e)
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "CONTAINER_SOFTWARE_PROFILE",
    "CONTAINER_COMPUTE_PROFILE",
    "CONTAINER_DATABASE_PARAMETERS_PROFILE",
    "CONTAINER_NETWORK_PROFILE",
  }
  if index < 0 || index >= len(names) {
    return "$UNKNOWN"
  }
  return names[index]
}

// Returns the enum type given a string value
func (e *ProfileType) index(name string) ProfileType {
  names := [...]string {
    "$UNKNOWN",
    "$REDACTED",
    "CONTAINER_SOFTWARE_PROFILE",
    "CONTAINER_COMPUTE_PROFILE",
    "CONTAINER_DATABASE_PARAMETERS_PROFILE",
    "CONTAINER_NETWORK_PROFILE",
  }
  for idx := range names {
    if names[idx] == name {
      return ProfileType(idx)
    }
  }
  return PROFILETYPE_UNKNOWN
}

func (e *ProfileType) UnmarshalJSON(b []byte) error {
  var enumStr string
  if err := json.Unmarshal(b, &enumStr); err != nil {
    return errors.New(fmt.Sprintf("Unable to unmarshal for ProfileType:%s", err))
  }
  *e = e.index(enumStr)
  return nil
}

func (e *ProfileType) MarshalJSON() ([]byte, error) {
  b := bytes.NewBufferString(`"`)
  b.WriteString(e.name(int(*e)))
  b.WriteString(`"`)
  return b.Bytes(), nil
}

func (e ProfileType) Ref() *ProfileType {
  return &e
}

/*
REST response for all response codes in API path /databasemgmt/v4.1.a1/config/clusters Post operation
*/
type RegisterClusterApiResponse struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  
  */
  DataItemDiscriminator_ *string `json:"$dataItemDiscriminator,omitempty"`
  
  Data *OneOfRegisterClusterApiResponseData `json:"data,omitempty"`
  
  Metadata *import1.ApiResponseMetadata `json:"metadata,omitempty"`
}

func (p *RegisterClusterApiResponse) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias RegisterClusterApiResponse

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *RegisterClusterApiResponse) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias RegisterClusterApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewRegisterClusterApiResponse()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.DataItemDiscriminator_ != nil {
        p.DataItemDiscriminator_ = known.DataItemDiscriminator_
    }
    if known.Data != nil {
        p.Data = known.Data
    }
    if known.Metadata != nil {
        p.Metadata = known.Metadata
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewRegisterClusterApiResponse() *RegisterClusterApiResponse {
  p := new(RegisterClusterApiResponse)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.RegisterClusterApiResponse"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *RegisterClusterApiResponse) GetData() interface{} {
  if nil == p.Data {
    return nil
  }
  return p.Data.GetValue()
}

func (p *RegisterClusterApiResponse) SetData(v interface{}) error {
  if nil == p.Data {
    p.Data = NewOneOfRegisterClusterApiResponseData()
  }
  e := p.Data.SetValue(v)
  if nil == e {
    if nil == p.DataItemDiscriminator_ {
      p.DataItemDiscriminator_ = new(string)
    }
    *p.DataItemDiscriminator_ = *p.Data.Discriminator
  }
  return e
}


/*
Shared connectivity configuration using a single IP address with a range of ports
*/
type SharedConnectivity struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  
  Address *import2.IPAddress `json:"address,omitempty"`
  /*
  Last port in the range (1-65535)
  */
  EndPort *int `json:"endPort,omitempty"`
  /*
  First port in the range (1-65535)
  */
  StartPort *int `json:"startPort,omitempty"`
}

func (p *SharedConnectivity) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias SharedConnectivity

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *SharedConnectivity) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias SharedConnectivity
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewSharedConnectivity()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.Address != nil {
        p.Address = known.Address
    }
    if known.EndPort != nil {
        p.EndPort = known.EndPort
    }
    if known.StartPort != nil {
        p.StartPort = known.StartPort
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "address")
	delete(allFields, "endPort")
	delete(allFields, "startPort")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewSharedConnectivity() *SharedConnectivity {
  p := new(SharedConnectivity)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.SharedConnectivity"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}



/*
REST response for all response codes in API path /databasemgmt/v4.1.a1/config/clusters/{extId} Put operation
*/
type UpdateClusterApiResponse struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  
  */
  DataItemDiscriminator_ *string `json:"$dataItemDiscriminator,omitempty"`
  
  Data *OneOfUpdateClusterApiResponseData `json:"data,omitempty"`
  
  Metadata *import1.ApiResponseMetadata `json:"metadata,omitempty"`
}

func (p *UpdateClusterApiResponse) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias UpdateClusterApiResponse

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *UpdateClusterApiResponse) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias UpdateClusterApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewUpdateClusterApiResponse()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.DataItemDiscriminator_ != nil {
        p.DataItemDiscriminator_ = known.DataItemDiscriminator_
    }
    if known.Data != nil {
        p.Data = known.Data
    }
    if known.Metadata != nil {
        p.Metadata = known.Metadata
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewUpdateClusterApiResponse() *UpdateClusterApiResponse {
  p := new(UpdateClusterApiResponse)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.UpdateClusterApiResponse"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *UpdateClusterApiResponse) GetData() interface{} {
  if nil == p.Data {
    return nil
  }
  return p.Data.GetValue()
}

func (p *UpdateClusterApiResponse) SetData(v interface{}) error {
  if nil == p.Data {
    p.Data = NewOneOfUpdateClusterApiResponseData()
  }
  e := p.Data.SetValue(v)
  if nil == e {
    if nil == p.DataItemDiscriminator_ {
      p.DataItemDiscriminator_ = new(string)
    }
    *p.DataItemDiscriminator_ = *p.Data.Discriminator
  }
  return e
}


/*
REST response for all response codes in API path /databasemgmt/v4.1.a1/config/databases/{extId} Put operation
*/
type UpdateDatabaseClusterApiResponse struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  
  */
  DataItemDiscriminator_ *string `json:"$dataItemDiscriminator,omitempty"`
  
  Data *OneOfUpdateDatabaseClusterApiResponseData `json:"data,omitempty"`
  
  Metadata *import1.ApiResponseMetadata `json:"metadata,omitempty"`
}

func (p *UpdateDatabaseClusterApiResponse) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias UpdateDatabaseClusterApiResponse

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *UpdateDatabaseClusterApiResponse) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias UpdateDatabaseClusterApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewUpdateDatabaseClusterApiResponse()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.DataItemDiscriminator_ != nil {
        p.DataItemDiscriminator_ = known.DataItemDiscriminator_
    }
    if known.Data != nil {
        p.Data = known.Data
    }
    if known.Metadata != nil {
        p.Metadata = known.Metadata
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewUpdateDatabaseClusterApiResponse() *UpdateDatabaseClusterApiResponse {
  p := new(UpdateDatabaseClusterApiResponse)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.UpdateDatabaseClusterApiResponse"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *UpdateDatabaseClusterApiResponse) GetData() interface{} {
  if nil == p.Data {
    return nil
  }
  return p.Data.GetValue()
}

func (p *UpdateDatabaseClusterApiResponse) SetData(v interface{}) error {
  if nil == p.Data {
    p.Data = NewOneOfUpdateDatabaseClusterApiResponseData()
  }
  e := p.Data.SetValue(v)
  if nil == e {
    if nil == p.DataItemDiscriminator_ {
      p.DataItemDiscriminator_ = new(string)
    }
    *p.DataItemDiscriminator_ = *p.Data.Discriminator
  }
  return e
}


/*
REST response for all response codes in API path /databasemgmt/v4.1.a1/config/networks/{extId} Put operation
*/
type UpdateNetworkApiResponse struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  
  */
  DataItemDiscriminator_ *string `json:"$dataItemDiscriminator,omitempty"`
  
  Data *OneOfUpdateNetworkApiResponseData `json:"data,omitempty"`
  
  Metadata *import1.ApiResponseMetadata `json:"metadata,omitempty"`
}

func (p *UpdateNetworkApiResponse) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias UpdateNetworkApiResponse

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *UpdateNetworkApiResponse) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias UpdateNetworkApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewUpdateNetworkApiResponse()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.DataItemDiscriminator_ != nil {
        p.DataItemDiscriminator_ = known.DataItemDiscriminator_
    }
    if known.Data != nil {
        p.Data = known.Data
    }
    if known.Metadata != nil {
        p.Metadata = known.Metadata
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewUpdateNetworkApiResponse() *UpdateNetworkApiResponse {
  p := new(UpdateNetworkApiResponse)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.UpdateNetworkApiResponse"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *UpdateNetworkApiResponse) GetData() interface{} {
  if nil == p.Data {
    return nil
  }
  return p.Data.GetValue()
}

func (p *UpdateNetworkApiResponse) SetData(v interface{}) error {
  if nil == p.Data {
    p.Data = NewOneOfUpdateNetworkApiResponseData()
  }
  e := p.Data.SetValue(v)
  if nil == e {
    if nil == p.DataItemDiscriminator_ {
      p.DataItemDiscriminator_ = new(string)
    }
    *p.DataItemDiscriminator_ = *p.Data.Discriminator
  }
  return e
}


/*
REST response for all response codes in API path /databasemgmt/v4.1.a1/config/profiles/{extId} Put operation
*/
type UpdateProfileApiResponse struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  
  */
  DataItemDiscriminator_ *string `json:"$dataItemDiscriminator,omitempty"`
  
  Data *OneOfUpdateProfileApiResponseData `json:"data,omitempty"`
  
  Metadata *import1.ApiResponseMetadata `json:"metadata,omitempty"`
}

func (p *UpdateProfileApiResponse) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias UpdateProfileApiResponse

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *UpdateProfileApiResponse) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias UpdateProfileApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewUpdateProfileApiResponse()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.DataItemDiscriminator_ != nil {
        p.DataItemDiscriminator_ = known.DataItemDiscriminator_
    }
    if known.Data != nil {
        p.Data = known.Data
    }
    if known.Metadata != nil {
        p.Metadata = known.Metadata
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewUpdateProfileApiResponse() *UpdateProfileApiResponse {
  p := new(UpdateProfileApiResponse)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.UpdateProfileApiResponse"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *UpdateProfileApiResponse) GetData() interface{} {
  if nil == p.Data {
    return nil
  }
  return p.Data.GetValue()
}

func (p *UpdateProfileApiResponse) SetData(v interface{}) error {
  if nil == p.Data {
    p.Data = NewOneOfUpdateProfileApiResponseData()
  }
  e := p.Data.SetValue(v)
  if nil == e {
    if nil == p.DataItemDiscriminator_ {
      p.DataItemDiscriminator_ = new(string)
    }
    *p.DataItemDiscriminator_ = *p.Data.Discriminator
  }
  return e
}


/*
REST response for all response codes in API path /databasemgmt/v4.1.a1/config/credentials/$actions/validate Post operation
*/
type ValidateCredentialsApiResponse struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  
  */
  DataItemDiscriminator_ *string `json:"$dataItemDiscriminator,omitempty"`
  
  Data *OneOfValidateCredentialsApiResponseData `json:"data,omitempty"`
  
  Metadata *import1.ApiResponseMetadata `json:"metadata,omitempty"`
}

func (p *ValidateCredentialsApiResponse) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias ValidateCredentialsApiResponse

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *ValidateCredentialsApiResponse) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias ValidateCredentialsApiResponse
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewValidateCredentialsApiResponse()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.DataItemDiscriminator_ != nil {
        p.DataItemDiscriminator_ = known.DataItemDiscriminator_
    }
    if known.Data != nil {
        p.Data = known.Data
    }
    if known.Metadata != nil {
        p.Metadata = known.Metadata
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "$dataItemDiscriminator")
	delete(allFields, "data")
	delete(allFields, "metadata")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewValidateCredentialsApiResponse() *ValidateCredentialsApiResponse {
  p := new(ValidateCredentialsApiResponse)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.ValidateCredentialsApiResponse"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}

func (p *ValidateCredentialsApiResponse) GetData() interface{} {
  if nil == p.Data {
    return nil
  }
  return p.Data.GetValue()
}

func (p *ValidateCredentialsApiResponse) SetData(v interface{}) error {
  if nil == p.Data {
    p.Data = NewOneOfValidateCredentialsApiResponseData()
  }
  e := p.Data.SetValue(v)
  if nil == e {
    if nil == p.DataItemDiscriminator_ {
      p.DataItemDiscriminator_ = new(string)
    }
    *p.DataItemDiscriminator_ = *p.Data.Discriminator
  }
  return e
}


/*
Result of validating the supplied Kubernetes cluster credentials.
*/
type ValidateCredentialsResult struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  List of storage classes available on the Kubernetes cluster that are valid for Nutanix CSI.
  */
  StorageClasses []string `json:"storageClasses,omitempty"`
}

func (p *ValidateCredentialsResult) MarshalJSON() ([]byte, error) {
  // Create Alias to avoid infinite recursion
  type Alias ValidateCredentialsResult

  // Step 1: Marshal the known fields
  known, err := json.Marshal(Alias(*p))
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *ValidateCredentialsResult) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias ValidateCredentialsResult
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewValidateCredentialsResult()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.StorageClasses != nil {
        p.StorageClasses = known.StorageClasses
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "storageClasses")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewValidateCredentialsResult() *ValidateCredentialsResult {
  p := new(ValidateCredentialsResult)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.ValidateCredentialsResult"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}



/*
Request payload containing the Kubernetes cluster credentials to validate.
*/
type ValidateCredentialsSpec struct {
  
  ObjectType_ *string `json:"$objectType,omitempty"`
  
  Reserved_ map[string]interface{} `json:"$reserved,omitempty"`
  
  UnknownFields_ map[string]interface{} `json:"$unknownFields,omitempty"`
  /*
  Contents of the kubeconfig file (as a string) used to authenticate against the target Kubernetes cluster.
  */
  Kubeconfig *string `json:"kubeconfig"`
}

func (p *ValidateCredentialsSpec) MarshalJSON() ([]byte, error) {
  type ValidateCredentialsSpecProxy ValidateCredentialsSpec

  // Step 1: Marshal known fields via proxy to enforce required fields
  baseStruct := struct {
    *ValidateCredentialsSpecProxy
    Kubeconfig *string `json:"kubeconfig,omitempty"`
  }{
    ValidateCredentialsSpecProxy : (*ValidateCredentialsSpecProxy)(p),
    Kubeconfig : p.Kubeconfig,
  }

  known, err := json.Marshal(baseStruct)
  if err != nil {
  	return nil, err
  }

    // Step 2: Convert known to map for merging
    var knownMap map[string]interface{}
    if err := json.Unmarshal(known, &knownMap); err != nil {
    	return nil, err
    }
    delete(knownMap, "$unknownFields")
  
    // Step 3: Merge unknown fields
    for k, v := range p.UnknownFields_ {
    	knownMap[k] = v
    }
  
    // Step 4: Marshal final merged map
    return json.Marshal(knownMap)
}

func (p *ValidateCredentialsSpec) UnmarshalJSON(b []byte) error {
    // Step 1: Unmarshal into a generic map to capture all fields
    var allFields map[string]interface{}
	if err := json.Unmarshal(b, &allFields); err != nil {
		return err
	}

    // Step 2: Unmarshal into a temporary struct with known fields
	type Alias ValidateCredentialsSpec
	known := &Alias{}
	if err := json.Unmarshal(b, known); err != nil {
		return err
	}

    // Step 3: Assign known fields
	*p = *NewValidateCredentialsSpec()

    if known.ObjectType_ != nil {
        p.ObjectType_ = known.ObjectType_
    }
    if known.Reserved_ != nil {
        p.Reserved_ = known.Reserved_
    }
    if known.UnknownFields_ != nil {
        p.UnknownFields_ = known.UnknownFields_
    }
    if known.Kubeconfig != nil {
        p.Kubeconfig = known.Kubeconfig
    }

    // Step 4: Remove known JSON fields from allFields map
	delete(allFields, "$objectType")
	delete(allFields, "$reserved")
	delete(allFields, "$unknownFields")
	delete(allFields, "kubeconfig")

    // Step 5: Assign remaining fields to UnknownFields_
	for key, value := range allFields {
      p.UnknownFields_[key] = value
    }

	return nil
}

func NewValidateCredentialsSpec() *ValidateCredentialsSpec {
  p := new(ValidateCredentialsSpec)
  p.ObjectType_ = new(string)
  *p.ObjectType_ = "databasemgmt.v4.config.ValidateCredentialsSpec"
  p.Reserved_ = map[string]interface{}{"$fv": "v4.r1.a1"}
  p.UnknownFields_ = map[string]interface{}{}



  return p
}



type OneOfDeregisterDatabaseClusterApiResponseData struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType2001 []import4.AppMessage `json:"-"`
  oneOfType400 *import4.ErrorResponse `json:"-"`
}

func NewOneOfDeregisterDatabaseClusterApiResponseData() *OneOfDeregisterDatabaseClusterApiResponseData {
  p := new(OneOfDeregisterDatabaseClusterApiResponseData)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfDeregisterDatabaseClusterApiResponseData) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfDeregisterDatabaseClusterApiResponseData is nil"))
  }
  switch v.(type) {
    case []import4.AppMessage:
      p.oneOfType2001 = v.([]import4.AppMessage)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "List<databasemgmt.v4.error.AppMessage>"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "List<databasemgmt.v4.error.AppMessage>"
    case import4.ErrorResponse:
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = v.(import4.ErrorResponse)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfDeregisterDatabaseClusterApiResponseData) GetValue() interface{} {
  if "List<databasemgmt.v4.error.AppMessage>" == *p.Discriminator {
    return p.oneOfType2001
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return *p.oneOfType400
  }
  return nil
}

func (p *OneOfDeregisterDatabaseClusterApiResponseData) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["List<databasemgmt.v4.error.AppMessage>"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2001 := new([]import4.AppMessage)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2001)
          if unmarshalErr == nil {
            // For arrays, verify the array item ObjectType matches
            if vOneOfType2001 == nil || len(*vOneOfType2001) == 0 || ((*vOneOfType2001)[0].ObjectType_ != nil && "databasemgmt.v4.error.AppMessage" == *((*vOneOfType2001)[0].ObjectType_)) {
              p.oneOfType2001 = *vOneOfType2001
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "List<databasemgmt.v4.error.AppMessage>"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "List<databasemgmt.v4.error.AppMessage>"
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType400 := new(import4.ErrorResponse)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
              if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
              *p.oneOfType400 = *vOneOfType400
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType400.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType400.ObjectType_
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType2001 := new([]import4.AppMessage)
  if err := json.Unmarshal(b, vOneOfType2001); err == nil {
    if len(*vOneOfType2001) == 0 || (vOneOfType2001 != nil && (*vOneOfType2001)[0].ObjectType_ != nil && "databasemgmt.v4.error.AppMessage" == *((*vOneOfType2001)[0].ObjectType_)) {
      p.oneOfType2001 = *vOneOfType2001
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "List<databasemgmt.v4.error.AppMessage>"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "List<databasemgmt.v4.error.AppMessage>"
      return nil
    }
  }
  vOneOfType400 := new(import4.ErrorResponse)
  if err := json.Unmarshal(b, vOneOfType400); err == nil {
    if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = *vOneOfType400
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfDeregisterDatabaseClusterApiResponseData"))
}

func (p *OneOfDeregisterDatabaseClusterApiResponseData) MarshalJSON() ([]byte, error) {
  if "List<databasemgmt.v4.error.AppMessage>" == *p.Discriminator {
    return json.Marshal(p.oneOfType2001)
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType400)
  }
  return nil, errors.New("No value to marshal for OneOfDeregisterDatabaseClusterApiResponseData")
}

type OneOfListDatabaseClustersApiResponseData struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType2001 []DatabaseCluster `json:"-"`
  oneOfType402 []DatabaseClusterGroup `json:"-"`
  oneOfType400 *import4.ErrorResponse `json:"-"`
}

func NewOneOfListDatabaseClustersApiResponseData() *OneOfListDatabaseClustersApiResponseData {
  p := new(OneOfListDatabaseClustersApiResponseData)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfListDatabaseClustersApiResponseData) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfListDatabaseClustersApiResponseData is nil"))
  }
  switch v.(type) {
    case []DatabaseCluster:
      p.oneOfType2001 = v.([]DatabaseCluster)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "List<databasemgmt.v4.config.DatabaseCluster>"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "List<databasemgmt.v4.config.DatabaseCluster>"
    case []DatabaseClusterGroup:
      p.oneOfType402 = v.([]DatabaseClusterGroup)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "List<databasemgmt.v4.config.DatabaseClusterGroup>"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "List<databasemgmt.v4.config.DatabaseClusterGroup>"
    case import4.ErrorResponse:
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = v.(import4.ErrorResponse)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfListDatabaseClustersApiResponseData) GetValue() interface{} {
  if "List<databasemgmt.v4.config.DatabaseCluster>" == *p.Discriminator {
    return p.oneOfType2001
  }
  if "List<databasemgmt.v4.config.DatabaseClusterGroup>" == *p.Discriminator {
    return p.oneOfType402
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return *p.oneOfType400
  }
  return nil
}

func (p *OneOfListDatabaseClustersApiResponseData) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["List<databasemgmt.v4.config.DatabaseCluster>"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2001 := new([]DatabaseCluster)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2001)
          if unmarshalErr == nil {
            // For arrays, verify the array item ObjectType matches
            if vOneOfType2001 == nil || len(*vOneOfType2001) == 0 || ((*vOneOfType2001)[0].ObjectType_ != nil && "databasemgmt.v4.config.DatabaseCluster" == *((*vOneOfType2001)[0].ObjectType_)) {
              p.oneOfType2001 = *vOneOfType2001
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "List<databasemgmt.v4.config.DatabaseCluster>"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "List<databasemgmt.v4.config.DatabaseCluster>"
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["List<databasemgmt.v4.config.DatabaseClusterGroup>"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType402 := new([]DatabaseClusterGroup)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType402)
          if unmarshalErr == nil {
            // For arrays, verify the array item ObjectType matches
            if vOneOfType402 == nil || len(*vOneOfType402) == 0 || ((*vOneOfType402)[0].ObjectType_ != nil && "databasemgmt.v4.config.DatabaseClusterGroup" == *((*vOneOfType402)[0].ObjectType_)) {
              p.oneOfType402 = *vOneOfType402
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "List<databasemgmt.v4.config.DatabaseClusterGroup>"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "List<databasemgmt.v4.config.DatabaseClusterGroup>"
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType400 := new(import4.ErrorResponse)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
              if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
              *p.oneOfType400 = *vOneOfType400
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType400.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType400.ObjectType_
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType2001 := new([]DatabaseCluster)
  if err := json.Unmarshal(b, vOneOfType2001); err == nil {
    if len(*vOneOfType2001) == 0 || (vOneOfType2001 != nil && (*vOneOfType2001)[0].ObjectType_ != nil && "databasemgmt.v4.config.DatabaseCluster" == *((*vOneOfType2001)[0].ObjectType_)) {
      p.oneOfType2001 = *vOneOfType2001
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "List<databasemgmt.v4.config.DatabaseCluster>"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "List<databasemgmt.v4.config.DatabaseCluster>"
      return nil
    }
  }
  vOneOfType402 := new([]DatabaseClusterGroup)
  if err := json.Unmarshal(b, vOneOfType402); err == nil {
    if len(*vOneOfType402) == 0 || (vOneOfType402 != nil && (*vOneOfType402)[0].ObjectType_ != nil && "databasemgmt.v4.config.DatabaseClusterGroup" == *((*vOneOfType402)[0].ObjectType_)) {
      p.oneOfType402 = *vOneOfType402
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "List<databasemgmt.v4.config.DatabaseClusterGroup>"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "List<databasemgmt.v4.config.DatabaseClusterGroup>"
      return nil
    }
  }
  vOneOfType400 := new(import4.ErrorResponse)
  if err := json.Unmarshal(b, vOneOfType400); err == nil {
    if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = *vOneOfType400
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfListDatabaseClustersApiResponseData"))
}

func (p *OneOfListDatabaseClustersApiResponseData) MarshalJSON() ([]byte, error) {
  if "List<databasemgmt.v4.config.DatabaseCluster>" == *p.Discriminator {
    return json.Marshal(p.oneOfType2001)
  }
  if "List<databasemgmt.v4.config.DatabaseClusterGroup>" == *p.Discriminator {
    return json.Marshal(p.oneOfType402)
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType400)
  }
  return nil, errors.New("No value to marshal for OneOfListDatabaseClustersApiResponseData")
}

type OneOfProfileProfileDetails struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType3004 *ContainerNetworkProfile `json:"-"`
  oneOfType3001 *ContainerSoftwareProfile `json:"-"`
  oneOfType3003 *ContainerDatabaseParametersProfile `json:"-"`
  oneOfType3002 *ContainerComputeProfile `json:"-"`
}

func NewOneOfProfileProfileDetails() *OneOfProfileProfileDetails {
  p := new(OneOfProfileProfileDetails)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfProfileProfileDetails) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfProfileProfileDetails is nil"))
  }
  switch v.(type) {
    case ContainerNetworkProfile:
      if nil == p.oneOfType3004 {p.oneOfType3004 = new(ContainerNetworkProfile)}
      *p.oneOfType3004 = v.(ContainerNetworkProfile)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType3004.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType3004.ObjectType_
    case ContainerSoftwareProfile:
      if nil == p.oneOfType3001 {p.oneOfType3001 = new(ContainerSoftwareProfile)}
      *p.oneOfType3001 = v.(ContainerSoftwareProfile)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType3001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType3001.ObjectType_
    case ContainerDatabaseParametersProfile:
      if nil == p.oneOfType3003 {p.oneOfType3003 = new(ContainerDatabaseParametersProfile)}
      *p.oneOfType3003 = v.(ContainerDatabaseParametersProfile)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType3003.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType3003.ObjectType_
    case ContainerComputeProfile:
      if nil == p.oneOfType3002 {p.oneOfType3002 = new(ContainerComputeProfile)}
      *p.oneOfType3002 = v.(ContainerComputeProfile)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType3002.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType3002.ObjectType_
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfProfileProfileDetails) GetValue() interface{} {
  if p.oneOfType3004 != nil && *p.oneOfType3004.ObjectType_ == *p.Discriminator {
    return *p.oneOfType3004
  }
  if p.oneOfType3001 != nil && *p.oneOfType3001.ObjectType_ == *p.Discriminator {
    return *p.oneOfType3001
  }
  if p.oneOfType3003 != nil && *p.oneOfType3003.ObjectType_ == *p.Discriminator {
    return *p.oneOfType3003
  }
  if p.oneOfType3002 != nil && *p.oneOfType3002.ObjectType_ == *p.Discriminator {
    return *p.oneOfType3002
  }
  return nil
}

func (p *OneOfProfileProfileDetails) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType3004 := new(ContainerNetworkProfile)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType3004)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType3004.ObjectType_ != nil && "databasemgmt.v4.config.ContainerNetworkProfile" == *vOneOfType3004.ObjectType_ {
              if nil == p.oneOfType3004 {p.oneOfType3004 = new(ContainerNetworkProfile)}
              *p.oneOfType3004 = *vOneOfType3004
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType3004.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType3004.ObjectType_
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType3001 := new(ContainerSoftwareProfile)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType3001)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType3001.ObjectType_ != nil && "databasemgmt.v4.config.ContainerSoftwareProfile" == *vOneOfType3001.ObjectType_ {
              if nil == p.oneOfType3001 {p.oneOfType3001 = new(ContainerSoftwareProfile)}
              *p.oneOfType3001 = *vOneOfType3001
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType3001.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType3001.ObjectType_
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType3003 := new(ContainerDatabaseParametersProfile)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType3003)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType3003.ObjectType_ != nil && "databasemgmt.v4.config.ContainerDatabaseParametersProfile" == *vOneOfType3003.ObjectType_ {
              if nil == p.oneOfType3003 {p.oneOfType3003 = new(ContainerDatabaseParametersProfile)}
              *p.oneOfType3003 = *vOneOfType3003
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType3003.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType3003.ObjectType_
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType3002 := new(ContainerComputeProfile)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType3002)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType3002.ObjectType_ != nil && "databasemgmt.v4.config.ContainerComputeProfile" == *vOneOfType3002.ObjectType_ {
              if nil == p.oneOfType3002 {p.oneOfType3002 = new(ContainerComputeProfile)}
              *p.oneOfType3002 = *vOneOfType3002
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType3002.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType3002.ObjectType_
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType3004 := new(ContainerNetworkProfile)
  if err := json.Unmarshal(b, vOneOfType3004); err == nil {
    if vOneOfType3004.ObjectType_ != nil && "databasemgmt.v4.config.ContainerNetworkProfile" == *vOneOfType3004.ObjectType_ {
      if nil == p.oneOfType3004 {p.oneOfType3004 = new(ContainerNetworkProfile)}
      *p.oneOfType3004 = *vOneOfType3004
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType3004.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType3004.ObjectType_
      return nil
    }
  }
  vOneOfType3001 := new(ContainerSoftwareProfile)
  if err := json.Unmarshal(b, vOneOfType3001); err == nil {
    if vOneOfType3001.ObjectType_ != nil && "databasemgmt.v4.config.ContainerSoftwareProfile" == *vOneOfType3001.ObjectType_ {
      if nil == p.oneOfType3001 {p.oneOfType3001 = new(ContainerSoftwareProfile)}
      *p.oneOfType3001 = *vOneOfType3001
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType3001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType3001.ObjectType_
      return nil
    }
  }
  vOneOfType3003 := new(ContainerDatabaseParametersProfile)
  if err := json.Unmarshal(b, vOneOfType3003); err == nil {
    if vOneOfType3003.ObjectType_ != nil && "databasemgmt.v4.config.ContainerDatabaseParametersProfile" == *vOneOfType3003.ObjectType_ {
      if nil == p.oneOfType3003 {p.oneOfType3003 = new(ContainerDatabaseParametersProfile)}
      *p.oneOfType3003 = *vOneOfType3003
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType3003.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType3003.ObjectType_
      return nil
    }
  }
  vOneOfType3002 := new(ContainerComputeProfile)
  if err := json.Unmarshal(b, vOneOfType3002); err == nil {
    if vOneOfType3002.ObjectType_ != nil && "databasemgmt.v4.config.ContainerComputeProfile" == *vOneOfType3002.ObjectType_ {
      if nil == p.oneOfType3002 {p.oneOfType3002 = new(ContainerComputeProfile)}
      *p.oneOfType3002 = *vOneOfType3002
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType3002.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType3002.ObjectType_
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfProfileProfileDetails"))
}

func (p *OneOfProfileProfileDetails) MarshalJSON() ([]byte, error) {
  if p.oneOfType3004 != nil && *p.oneOfType3004.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType3004)
  }
  if p.oneOfType3001 != nil && *p.oneOfType3001.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType3001)
  }
  if p.oneOfType3003 != nil && *p.oneOfType3003.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType3003)
  }
  if p.oneOfType3002 != nil && *p.oneOfType3002.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType3002)
  }
  return nil, errors.New("No value to marshal for OneOfProfileProfileDetails")
}

type OneOfValidateCredentialsApiResponseData struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType2001 *ValidateCredentialsResult `json:"-"`
  oneOfType400 *import4.ErrorResponse `json:"-"`
}

func NewOneOfValidateCredentialsApiResponseData() *OneOfValidateCredentialsApiResponseData {
  p := new(OneOfValidateCredentialsApiResponseData)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfValidateCredentialsApiResponseData) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfValidateCredentialsApiResponseData is nil"))
  }
  switch v.(type) {
    case ValidateCredentialsResult:
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(ValidateCredentialsResult)}
      *p.oneOfType2001 = v.(ValidateCredentialsResult)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2001.ObjectType_
    case import4.ErrorResponse:
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = v.(import4.ErrorResponse)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfValidateCredentialsApiResponseData) GetValue() interface{} {
  if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
    return *p.oneOfType2001
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return *p.oneOfType400
  }
  return nil
}

func (p *OneOfValidateCredentialsApiResponseData) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2001 := new(ValidateCredentialsResult)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2001)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType2001.ObjectType_ != nil && "databasemgmt.v4.config.ValidateCredentialsResult" == *vOneOfType2001.ObjectType_ {
              if nil == p.oneOfType2001 {p.oneOfType2001 = new(ValidateCredentialsResult)}
              *p.oneOfType2001 = *vOneOfType2001
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType2001.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType2001.ObjectType_
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType400 := new(import4.ErrorResponse)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
              if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
              *p.oneOfType400 = *vOneOfType400
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType400.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType400.ObjectType_
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType2001 := new(ValidateCredentialsResult)
  if err := json.Unmarshal(b, vOneOfType2001); err == nil {
    if vOneOfType2001.ObjectType_ != nil && "databasemgmt.v4.config.ValidateCredentialsResult" == *vOneOfType2001.ObjectType_ {
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(ValidateCredentialsResult)}
      *p.oneOfType2001 = *vOneOfType2001
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2001.ObjectType_
      return nil
    }
  }
  vOneOfType400 := new(import4.ErrorResponse)
  if err := json.Unmarshal(b, vOneOfType400); err == nil {
    if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = *vOneOfType400
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfValidateCredentialsApiResponseData"))
}

func (p *OneOfValidateCredentialsApiResponseData) MarshalJSON() ([]byte, error) {
  if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType2001)
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType400)
  }
  return nil, errors.New("No value to marshal for OneOfValidateCredentialsApiResponseData")
}

type OneOfContainerNetworkConnectivitySpec struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType4001 *SharedConnectivity `json:"-"`
  oneOfType4002 *DedicatedConnectivity `json:"-"`
}

func NewOneOfContainerNetworkConnectivitySpec() *OneOfContainerNetworkConnectivitySpec {
  p := new(OneOfContainerNetworkConnectivitySpec)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfContainerNetworkConnectivitySpec) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfContainerNetworkConnectivitySpec is nil"))
  }
  switch v.(type) {
    case SharedConnectivity:
      if nil == p.oneOfType4001 {p.oneOfType4001 = new(SharedConnectivity)}
      *p.oneOfType4001 = v.(SharedConnectivity)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType4001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType4001.ObjectType_
    case DedicatedConnectivity:
      if nil == p.oneOfType4002 {p.oneOfType4002 = new(DedicatedConnectivity)}
      *p.oneOfType4002 = v.(DedicatedConnectivity)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType4002.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType4002.ObjectType_
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfContainerNetworkConnectivitySpec) GetValue() interface{} {
  if p.oneOfType4001 != nil && *p.oneOfType4001.ObjectType_ == *p.Discriminator {
    return *p.oneOfType4001
  }
  if p.oneOfType4002 != nil && *p.oneOfType4002.ObjectType_ == *p.Discriminator {
    return *p.oneOfType4002
  }
  return nil
}

func (p *OneOfContainerNetworkConnectivitySpec) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType4001 := new(SharedConnectivity)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType4001)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType4001.ObjectType_ != nil && "databasemgmt.v4.config.SharedConnectivity" == *vOneOfType4001.ObjectType_ {
              if nil == p.oneOfType4001 {p.oneOfType4001 = new(SharedConnectivity)}
              *p.oneOfType4001 = *vOneOfType4001
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType4001.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType4001.ObjectType_
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType4002 := new(DedicatedConnectivity)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType4002)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType4002.ObjectType_ != nil && "databasemgmt.v4.config.DedicatedConnectivity" == *vOneOfType4002.ObjectType_ {
              if nil == p.oneOfType4002 {p.oneOfType4002 = new(DedicatedConnectivity)}
              *p.oneOfType4002 = *vOneOfType4002
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType4002.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType4002.ObjectType_
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType4001 := new(SharedConnectivity)
  if err := json.Unmarshal(b, vOneOfType4001); err == nil {
    if vOneOfType4001.ObjectType_ != nil && "databasemgmt.v4.config.SharedConnectivity" == *vOneOfType4001.ObjectType_ {
      if nil == p.oneOfType4001 {p.oneOfType4001 = new(SharedConnectivity)}
      *p.oneOfType4001 = *vOneOfType4001
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType4001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType4001.ObjectType_
      return nil
    }
  }
  vOneOfType4002 := new(DedicatedConnectivity)
  if err := json.Unmarshal(b, vOneOfType4002); err == nil {
    if vOneOfType4002.ObjectType_ != nil && "databasemgmt.v4.config.DedicatedConnectivity" == *vOneOfType4002.ObjectType_ {
      if nil == p.oneOfType4002 {p.oneOfType4002 = new(DedicatedConnectivity)}
      *p.oneOfType4002 = *vOneOfType4002
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType4002.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType4002.ObjectType_
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfContainerNetworkConnectivitySpec"))
}

func (p *OneOfContainerNetworkConnectivitySpec) MarshalJSON() ([]byte, error) {
  if p.oneOfType4001 != nil && *p.oneOfType4001.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType4001)
  }
  if p.oneOfType4002 != nil && *p.oneOfType4002.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType4002)
  }
  return nil, errors.New("No value to marshal for OneOfContainerNetworkConnectivitySpec")
}

type OneOfClusterGroupGroup struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType2005 *float64 `json:"-"`
  oneOfType2004 *int64 `json:"-"`
  oneOfType2002 *string `json:"-"`
  oneOfType2003 *int `json:"-"`
  oneOfType2006 *bool `json:"-"`
}

func NewOneOfClusterGroupGroup() *OneOfClusterGroupGroup {
  p := new(OneOfClusterGroupGroup)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfClusterGroupGroup) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfClusterGroupGroup is nil"))
  }
  switch v.(type) {
    case float64:
      if nil == p.oneOfType2005 {p.oneOfType2005 = new(float64)}
      *p.oneOfType2005 = v.(float64)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "Double"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "Double"
    case int64:
      if nil == p.oneOfType2004 {p.oneOfType2004 = new(int64)}
      *p.oneOfType2004 = v.(int64)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "Long"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "Long"
    case string:
      if nil == p.oneOfType2002 {p.oneOfType2002 = new(string)}
      *p.oneOfType2002 = v.(string)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "String"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "String"
    case int:
      if nil == p.oneOfType2003 {p.oneOfType2003 = new(int)}
      *p.oneOfType2003 = v.(int)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "Integer"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "Integer"
    case bool:
      if nil == p.oneOfType2006 {p.oneOfType2006 = new(bool)}
      *p.oneOfType2006 = v.(bool)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "Boolean"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "Boolean"
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfClusterGroupGroup) GetValue() interface{} {
  if "Double" == *p.Discriminator {
    return *p.oneOfType2005
  }
  if "Long" == *p.Discriminator {
    return *p.oneOfType2004
  }
  if "String" == *p.Discriminator {
    return *p.oneOfType2002
  }
  if "Integer" == *p.Discriminator {
    return *p.oneOfType2003
  }
  if "Boolean" == *p.Discriminator {
    return *p.oneOfType2006
  }
  return nil
}

func (p *OneOfClusterGroupGroup) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["Double"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2005 := new(float64)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2005)
          if unmarshalErr == nil {
              if nil == p.oneOfType2005 {p.oneOfType2005 = new(float64)}
              *p.oneOfType2005 = *vOneOfType2005
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "Double"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "Double"
              return nil
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["Long"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2004 := new(int64)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2004)
          if unmarshalErr == nil {
              if nil == p.oneOfType2004 {p.oneOfType2004 = new(int64)}
              *p.oneOfType2004 = *vOneOfType2004
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "Long"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "Long"
              return nil
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["String"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2002 := new(string)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2002)
          if unmarshalErr == nil {
              if nil == p.oneOfType2002 {p.oneOfType2002 = new(string)}
              *p.oneOfType2002 = *vOneOfType2002
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "String"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "String"
              return nil
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["Integer"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2003 := new(int)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2003)
          if unmarshalErr == nil {
              if nil == p.oneOfType2003 {p.oneOfType2003 = new(int)}
              *p.oneOfType2003 = *vOneOfType2003
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "Integer"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "Integer"
              return nil
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["Boolean"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2006 := new(bool)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2006)
          if unmarshalErr == nil {
              if nil == p.oneOfType2006 {p.oneOfType2006 = new(bool)}
              *p.oneOfType2006 = *vOneOfType2006
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "Boolean"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "Boolean"
              return nil
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType2005 := new(float64)
  if err := json.Unmarshal(b, vOneOfType2005); err == nil {
      if nil == p.oneOfType2005 {p.oneOfType2005 = new(float64)}
      *p.oneOfType2005 = *vOneOfType2005
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "Double"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "Double"
      return nil
  }
  vOneOfType2004 := new(int64)
  if err := json.Unmarshal(b, vOneOfType2004); err == nil {
      if nil == p.oneOfType2004 {p.oneOfType2004 = new(int64)}
      *p.oneOfType2004 = *vOneOfType2004
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "Long"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "Long"
      return nil
  }
  vOneOfType2002 := new(string)
  if err := json.Unmarshal(b, vOneOfType2002); err == nil {
      if nil == p.oneOfType2002 {p.oneOfType2002 = new(string)}
      *p.oneOfType2002 = *vOneOfType2002
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "String"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "String"
      return nil
  }
  vOneOfType2003 := new(int)
  if err := json.Unmarshal(b, vOneOfType2003); err == nil {
      if nil == p.oneOfType2003 {p.oneOfType2003 = new(int)}
      *p.oneOfType2003 = *vOneOfType2003
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "Integer"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "Integer"
      return nil
  }
  vOneOfType2006 := new(bool)
  if err := json.Unmarshal(b, vOneOfType2006); err == nil {
      if nil == p.oneOfType2006 {p.oneOfType2006 = new(bool)}
      *p.oneOfType2006 = *vOneOfType2006
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "Boolean"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "Boolean"
      return nil
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfClusterGroupGroup"))
}

func (p *OneOfClusterGroupGroup) MarshalJSON() ([]byte, error) {
  if "Double" == *p.Discriminator {
    return json.Marshal(p.oneOfType2005)
  }
  if "Long" == *p.Discriminator {
    return json.Marshal(p.oneOfType2004)
  }
  if "String" == *p.Discriminator {
    return json.Marshal(p.oneOfType2002)
  }
  if "Integer" == *p.Discriminator {
    return json.Marshal(p.oneOfType2003)
  }
  if "Boolean" == *p.Discriminator {
    return json.Marshal(p.oneOfType2006)
  }
  return nil, errors.New("No value to marshal for OneOfClusterGroupGroup")
}

type OneOfUpdateProfileApiResponseData struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType2001 []import4.AppMessage `json:"-"`
  oneOfType400 *import4.ErrorResponse `json:"-"`
}

func NewOneOfUpdateProfileApiResponseData() *OneOfUpdateProfileApiResponseData {
  p := new(OneOfUpdateProfileApiResponseData)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfUpdateProfileApiResponseData) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfUpdateProfileApiResponseData is nil"))
  }
  switch v.(type) {
    case []import4.AppMessage:
      p.oneOfType2001 = v.([]import4.AppMessage)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "List<databasemgmt.v4.error.AppMessage>"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "List<databasemgmt.v4.error.AppMessage>"
    case import4.ErrorResponse:
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = v.(import4.ErrorResponse)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfUpdateProfileApiResponseData) GetValue() interface{} {
  if "List<databasemgmt.v4.error.AppMessage>" == *p.Discriminator {
    return p.oneOfType2001
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return *p.oneOfType400
  }
  return nil
}

func (p *OneOfUpdateProfileApiResponseData) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["List<databasemgmt.v4.error.AppMessage>"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2001 := new([]import4.AppMessage)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2001)
          if unmarshalErr == nil {
            // For arrays, verify the array item ObjectType matches
            if vOneOfType2001 == nil || len(*vOneOfType2001) == 0 || ((*vOneOfType2001)[0].ObjectType_ != nil && "databasemgmt.v4.error.AppMessage" == *((*vOneOfType2001)[0].ObjectType_)) {
              p.oneOfType2001 = *vOneOfType2001
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "List<databasemgmt.v4.error.AppMessage>"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "List<databasemgmt.v4.error.AppMessage>"
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType400 := new(import4.ErrorResponse)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
              if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
              *p.oneOfType400 = *vOneOfType400
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType400.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType400.ObjectType_
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType2001 := new([]import4.AppMessage)
  if err := json.Unmarshal(b, vOneOfType2001); err == nil {
    if len(*vOneOfType2001) == 0 || (vOneOfType2001 != nil && (*vOneOfType2001)[0].ObjectType_ != nil && "databasemgmt.v4.error.AppMessage" == *((*vOneOfType2001)[0].ObjectType_)) {
      p.oneOfType2001 = *vOneOfType2001
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "List<databasemgmt.v4.error.AppMessage>"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "List<databasemgmt.v4.error.AppMessage>"
      return nil
    }
  }
  vOneOfType400 := new(import4.ErrorResponse)
  if err := json.Unmarshal(b, vOneOfType400); err == nil {
    if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = *vOneOfType400
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfUpdateProfileApiResponseData"))
}

func (p *OneOfUpdateProfileApiResponseData) MarshalJSON() ([]byte, error) {
  if "List<databasemgmt.v4.error.AppMessage>" == *p.Discriminator {
    return json.Marshal(p.oneOfType2001)
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType400)
  }
  return nil, errors.New("No value to marshal for OneOfUpdateProfileApiResponseData")
}

type OneOfListProfilesApiResponseData struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType400 *import4.ErrorResponse `json:"-"`
  oneOfType2001 []Profile `json:"-"`
}

func NewOneOfListProfilesApiResponseData() *OneOfListProfilesApiResponseData {
  p := new(OneOfListProfilesApiResponseData)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfListProfilesApiResponseData) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfListProfilesApiResponseData is nil"))
  }
  switch v.(type) {
    case import4.ErrorResponse:
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = v.(import4.ErrorResponse)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
    case []Profile:
      p.oneOfType2001 = v.([]Profile)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "List<databasemgmt.v4.config.Profile>"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "List<databasemgmt.v4.config.Profile>"
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfListProfilesApiResponseData) GetValue() interface{} {
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return *p.oneOfType400
  }
  if "List<databasemgmt.v4.config.Profile>" == *p.Discriminator {
    return p.oneOfType2001
  }
  return nil
}

func (p *OneOfListProfilesApiResponseData) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType400 := new(import4.ErrorResponse)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
              if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
              *p.oneOfType400 = *vOneOfType400
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType400.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType400.ObjectType_
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["List<databasemgmt.v4.config.Profile>"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2001 := new([]Profile)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2001)
          if unmarshalErr == nil {
            // For arrays, verify the array item ObjectType matches
            if vOneOfType2001 == nil || len(*vOneOfType2001) == 0 || ((*vOneOfType2001)[0].ObjectType_ != nil && "databasemgmt.v4.config.Profile" == *((*vOneOfType2001)[0].ObjectType_)) {
              p.oneOfType2001 = *vOneOfType2001
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "List<databasemgmt.v4.config.Profile>"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "List<databasemgmt.v4.config.Profile>"
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType400 := new(import4.ErrorResponse)
  if err := json.Unmarshal(b, vOneOfType400); err == nil {
    if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = *vOneOfType400
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
      return nil
    }
  }
  vOneOfType2001 := new([]Profile)
  if err := json.Unmarshal(b, vOneOfType2001); err == nil {
    if len(*vOneOfType2001) == 0 || (vOneOfType2001 != nil && (*vOneOfType2001)[0].ObjectType_ != nil && "databasemgmt.v4.config.Profile" == *((*vOneOfType2001)[0].ObjectType_)) {
      p.oneOfType2001 = *vOneOfType2001
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "List<databasemgmt.v4.config.Profile>"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "List<databasemgmt.v4.config.Profile>"
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfListProfilesApiResponseData"))
}

func (p *OneOfListProfilesApiResponseData) MarshalJSON() ([]byte, error) {
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType400)
  }
  if "List<databasemgmt.v4.config.Profile>" == *p.Discriminator {
    return json.Marshal(p.oneOfType2001)
  }
  return nil, errors.New("No value to marshal for OneOfListProfilesApiResponseData")
}

type OneOfNetworkNetworkDetails struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType3001 *ContainerNetwork `json:"-"`
}

func NewOneOfNetworkNetworkDetails() *OneOfNetworkNetworkDetails {
  p := new(OneOfNetworkNetworkDetails)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfNetworkNetworkDetails) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfNetworkNetworkDetails is nil"))
  }
  switch v.(type) {
    case ContainerNetwork:
      if nil == p.oneOfType3001 {p.oneOfType3001 = new(ContainerNetwork)}
      *p.oneOfType3001 = v.(ContainerNetwork)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType3001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType3001.ObjectType_
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfNetworkNetworkDetails) GetValue() interface{} {
  if p.oneOfType3001 != nil && *p.oneOfType3001.ObjectType_ == *p.Discriminator {
    return *p.oneOfType3001
  }
  return nil
}

func (p *OneOfNetworkNetworkDetails) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType3001 := new(ContainerNetwork)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType3001)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType3001.ObjectType_ != nil && "databasemgmt.v4.config.ContainerNetwork" == *vOneOfType3001.ObjectType_ {
              if nil == p.oneOfType3001 {p.oneOfType3001 = new(ContainerNetwork)}
              *p.oneOfType3001 = *vOneOfType3001
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType3001.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType3001.ObjectType_
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType3001 := new(ContainerNetwork)
  if err := json.Unmarshal(b, vOneOfType3001); err == nil {
    if vOneOfType3001.ObjectType_ != nil && "databasemgmt.v4.config.ContainerNetwork" == *vOneOfType3001.ObjectType_ {
      if nil == p.oneOfType3001 {p.oneOfType3001 = new(ContainerNetwork)}
      *p.oneOfType3001 = *vOneOfType3001
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType3001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType3001.ObjectType_
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfNetworkNetworkDetails"))
}

func (p *OneOfNetworkNetworkDetails) MarshalJSON() ([]byte, error) {
  if p.oneOfType3001 != nil && *p.oneOfType3001.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType3001)
  }
  return nil, errors.New("No value to marshal for OneOfNetworkNetworkDetails")
}

type OneOfDatabaseClusterGroupData struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType2008 []DatabaseCluster `json:"-"`
}

func NewOneOfDatabaseClusterGroupData() *OneOfDatabaseClusterGroupData {
  p := new(OneOfDatabaseClusterGroupData)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfDatabaseClusterGroupData) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfDatabaseClusterGroupData is nil"))
  }
  switch v.(type) {
    case []DatabaseCluster:
      p.oneOfType2008 = v.([]DatabaseCluster)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "List<databasemgmt.v4.config.DatabaseCluster>"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "List<databasemgmt.v4.config.DatabaseCluster>"
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfDatabaseClusterGroupData) GetValue() interface{} {
  if "List<databasemgmt.v4.config.DatabaseCluster>" == *p.Discriminator {
    return p.oneOfType2008
  }
  return nil
}

func (p *OneOfDatabaseClusterGroupData) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["List<databasemgmt.v4.config.DatabaseCluster>"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2008 := new([]DatabaseCluster)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2008)
          if unmarshalErr == nil {
            // For arrays, verify the array item ObjectType matches
            if vOneOfType2008 == nil || len(*vOneOfType2008) == 0 || ((*vOneOfType2008)[0].ObjectType_ != nil && "databasemgmt.v4.config.DatabaseCluster" == *((*vOneOfType2008)[0].ObjectType_)) {
              p.oneOfType2008 = *vOneOfType2008
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "List<databasemgmt.v4.config.DatabaseCluster>"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "List<databasemgmt.v4.config.DatabaseCluster>"
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType2008 := new([]DatabaseCluster)
  if err := json.Unmarshal(b, vOneOfType2008); err == nil {
    if len(*vOneOfType2008) == 0 || (vOneOfType2008 != nil && (*vOneOfType2008)[0].ObjectType_ != nil && "databasemgmt.v4.config.DatabaseCluster" == *((*vOneOfType2008)[0].ObjectType_)) {
      p.oneOfType2008 = *vOneOfType2008
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "List<databasemgmt.v4.config.DatabaseCluster>"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "List<databasemgmt.v4.config.DatabaseCluster>"
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfDatabaseClusterGroupData"))
}

func (p *OneOfDatabaseClusterGroupData) MarshalJSON() ([]byte, error) {
  if "List<databasemgmt.v4.config.DatabaseCluster>" == *p.Discriminator {
    return json.Marshal(p.oneOfType2008)
  }
  return nil, errors.New("No value to marshal for OneOfDatabaseClusterGroupData")
}

type OneOfUpdateNetworkApiResponseData struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType2001 []import4.AppMessage `json:"-"`
  oneOfType400 *import4.ErrorResponse `json:"-"`
}

func NewOneOfUpdateNetworkApiResponseData() *OneOfUpdateNetworkApiResponseData {
  p := new(OneOfUpdateNetworkApiResponseData)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfUpdateNetworkApiResponseData) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfUpdateNetworkApiResponseData is nil"))
  }
  switch v.(type) {
    case []import4.AppMessage:
      p.oneOfType2001 = v.([]import4.AppMessage)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "List<databasemgmt.v4.error.AppMessage>"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "List<databasemgmt.v4.error.AppMessage>"
    case import4.ErrorResponse:
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = v.(import4.ErrorResponse)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfUpdateNetworkApiResponseData) GetValue() interface{} {
  if "List<databasemgmt.v4.error.AppMessage>" == *p.Discriminator {
    return p.oneOfType2001
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return *p.oneOfType400
  }
  return nil
}

func (p *OneOfUpdateNetworkApiResponseData) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["List<databasemgmt.v4.error.AppMessage>"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2001 := new([]import4.AppMessage)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2001)
          if unmarshalErr == nil {
            // For arrays, verify the array item ObjectType matches
            if vOneOfType2001 == nil || len(*vOneOfType2001) == 0 || ((*vOneOfType2001)[0].ObjectType_ != nil && "databasemgmt.v4.error.AppMessage" == *((*vOneOfType2001)[0].ObjectType_)) {
              p.oneOfType2001 = *vOneOfType2001
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "List<databasemgmt.v4.error.AppMessage>"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "List<databasemgmt.v4.error.AppMessage>"
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType400 := new(import4.ErrorResponse)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
              if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
              *p.oneOfType400 = *vOneOfType400
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType400.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType400.ObjectType_
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType2001 := new([]import4.AppMessage)
  if err := json.Unmarshal(b, vOneOfType2001); err == nil {
    if len(*vOneOfType2001) == 0 || (vOneOfType2001 != nil && (*vOneOfType2001)[0].ObjectType_ != nil && "databasemgmt.v4.error.AppMessage" == *((*vOneOfType2001)[0].ObjectType_)) {
      p.oneOfType2001 = *vOneOfType2001
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "List<databasemgmt.v4.error.AppMessage>"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "List<databasemgmt.v4.error.AppMessage>"
      return nil
    }
  }
  vOneOfType400 := new(import4.ErrorResponse)
  if err := json.Unmarshal(b, vOneOfType400); err == nil {
    if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = *vOneOfType400
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfUpdateNetworkApiResponseData"))
}

func (p *OneOfUpdateNetworkApiResponseData) MarshalJSON() ([]byte, error) {
  if "List<databasemgmt.v4.error.AppMessage>" == *p.Discriminator {
    return json.Marshal(p.oneOfType2001)
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType400)
  }
  return nil, errors.New("No value to marshal for OneOfUpdateNetworkApiResponseData")
}

type OneOfDeleteProfileApiResponseData struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType400 *import4.ErrorResponse `json:"-"`
  oneOfType2001 *interface{} `json:"-"`
}

func NewOneOfDeleteProfileApiResponseData() *OneOfDeleteProfileApiResponseData {
  p := new(OneOfDeleteProfileApiResponseData)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfDeleteProfileApiResponseData) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfDeleteProfileApiResponseData is nil"))
  }
  if nil == v {
    if nil == p.oneOfType2001 {p.oneOfType2001 = new(interface {})}
    *p.oneOfType2001 = nil
    if nil == p.Discriminator {p.Discriminator = new(string)}
    *p.Discriminator = "EMPTY"
    if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
    *p.ObjectType_ = "EMPTY"
    return nil
  }
  switch v.(type) {
    case import4.ErrorResponse:
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = v.(import4.ErrorResponse)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfDeleteProfileApiResponseData) GetValue() interface{} {
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return *p.oneOfType400
  }
  if "EMPTY" == *p.Discriminator {
    return *p.oneOfType2001
  }
  return nil
}

func (p *OneOfDeleteProfileApiResponseData) UnmarshalJSON(b []byte) error {
  vOneOfType2001 := new(interface {})
  if err := json.Unmarshal(b, vOneOfType2001); err == nil {
    if nil == *vOneOfType2001 {
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(interface {})}
      *p.oneOfType2001 = nil
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "EMPTY"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "EMPTY"
      return nil
    }
  }

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType400 := new(import4.ErrorResponse)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
              if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
              *p.oneOfType400 = *vOneOfType400
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType400.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType400.ObjectType_
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType400 := new(import4.ErrorResponse)
  if err := json.Unmarshal(b, vOneOfType400); err == nil {
    if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = *vOneOfType400
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfDeleteProfileApiResponseData"))
}

func (p *OneOfDeleteProfileApiResponseData) MarshalJSON() ([]byte, error) {
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType400)
  }
  if "EMPTY" == *p.Discriminator {
    return json.Marshal(p.oneOfType2001)
  }
  return nil, errors.New("No value to marshal for OneOfDeleteProfileApiResponseData")
}

type OneOfListNetworksApiResponseData struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType2001 []Network `json:"-"`
  oneOfType400 *import4.ErrorResponse `json:"-"`
}

func NewOneOfListNetworksApiResponseData() *OneOfListNetworksApiResponseData {
  p := new(OneOfListNetworksApiResponseData)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfListNetworksApiResponseData) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfListNetworksApiResponseData is nil"))
  }
  switch v.(type) {
    case []Network:
      p.oneOfType2001 = v.([]Network)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "List<databasemgmt.v4.config.Network>"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "List<databasemgmt.v4.config.Network>"
    case import4.ErrorResponse:
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = v.(import4.ErrorResponse)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfListNetworksApiResponseData) GetValue() interface{} {
  if "List<databasemgmt.v4.config.Network>" == *p.Discriminator {
    return p.oneOfType2001
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return *p.oneOfType400
  }
  return nil
}

func (p *OneOfListNetworksApiResponseData) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["List<databasemgmt.v4.config.Network>"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2001 := new([]Network)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2001)
          if unmarshalErr == nil {
            // For arrays, verify the array item ObjectType matches
            if vOneOfType2001 == nil || len(*vOneOfType2001) == 0 || ((*vOneOfType2001)[0].ObjectType_ != nil && "databasemgmt.v4.config.Network" == *((*vOneOfType2001)[0].ObjectType_)) {
              p.oneOfType2001 = *vOneOfType2001
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "List<databasemgmt.v4.config.Network>"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "List<databasemgmt.v4.config.Network>"
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType400 := new(import4.ErrorResponse)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
              if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
              *p.oneOfType400 = *vOneOfType400
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType400.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType400.ObjectType_
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType2001 := new([]Network)
  if err := json.Unmarshal(b, vOneOfType2001); err == nil {
    if len(*vOneOfType2001) == 0 || (vOneOfType2001 != nil && (*vOneOfType2001)[0].ObjectType_ != nil && "databasemgmt.v4.config.Network" == *((*vOneOfType2001)[0].ObjectType_)) {
      p.oneOfType2001 = *vOneOfType2001
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "List<databasemgmt.v4.config.Network>"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "List<databasemgmt.v4.config.Network>"
      return nil
    }
  }
  vOneOfType400 := new(import4.ErrorResponse)
  if err := json.Unmarshal(b, vOneOfType400); err == nil {
    if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = *vOneOfType400
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfListNetworksApiResponseData"))
}

func (p *OneOfListNetworksApiResponseData) MarshalJSON() ([]byte, error) {
  if "List<databasemgmt.v4.config.Network>" == *p.Discriminator {
    return json.Marshal(p.oneOfType2001)
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType400)
  }
  return nil, errors.New("No value to marshal for OneOfListNetworksApiResponseData")
}

type OneOfDeleteClusterApiResponseData struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType2001 *import3.TaskReference `json:"-"`
  oneOfType400 *import4.ErrorResponse `json:"-"`
}

func NewOneOfDeleteClusterApiResponseData() *OneOfDeleteClusterApiResponseData {
  p := new(OneOfDeleteClusterApiResponseData)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfDeleteClusterApiResponseData) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfDeleteClusterApiResponseData is nil"))
  }
  switch v.(type) {
    case import3.TaskReference:
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(import3.TaskReference)}
      *p.oneOfType2001 = v.(import3.TaskReference)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2001.ObjectType_
    case import4.ErrorResponse:
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = v.(import4.ErrorResponse)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfDeleteClusterApiResponseData) GetValue() interface{} {
  if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
    return *p.oneOfType2001
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return *p.oneOfType400
  }
  return nil
}

func (p *OneOfDeleteClusterApiResponseData) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2001 := new(import3.TaskReference)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2001)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType2001.ObjectType_ != nil && "prism.v4.config.TaskReference" == *vOneOfType2001.ObjectType_ {
              if nil == p.oneOfType2001 {p.oneOfType2001 = new(import3.TaskReference)}
              *p.oneOfType2001 = *vOneOfType2001
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType2001.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType2001.ObjectType_
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType400 := new(import4.ErrorResponse)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
              if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
              *p.oneOfType400 = *vOneOfType400
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType400.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType400.ObjectType_
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType2001 := new(import3.TaskReference)
  if err := json.Unmarshal(b, vOneOfType2001); err == nil {
    if vOneOfType2001.ObjectType_ != nil && "prism.v4.config.TaskReference" == *vOneOfType2001.ObjectType_ {
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(import3.TaskReference)}
      *p.oneOfType2001 = *vOneOfType2001
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2001.ObjectType_
      return nil
    }
  }
  vOneOfType400 := new(import4.ErrorResponse)
  if err := json.Unmarshal(b, vOneOfType400); err == nil {
    if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = *vOneOfType400
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfDeleteClusterApiResponseData"))
}

func (p *OneOfDeleteClusterApiResponseData) MarshalJSON() ([]byte, error) {
  if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType2001)
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType400)
  }
  return nil, errors.New("No value to marshal for OneOfDeleteClusterApiResponseData")
}

type OneOfCreateProfileApiResponseData struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType2001 *Profile `json:"-"`
  oneOfType2002 *import3.TaskReference `json:"-"`
  oneOfType400 *import4.ErrorResponse `json:"-"`
}

func NewOneOfCreateProfileApiResponseData() *OneOfCreateProfileApiResponseData {
  p := new(OneOfCreateProfileApiResponseData)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfCreateProfileApiResponseData) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfCreateProfileApiResponseData is nil"))
  }
  switch v.(type) {
    case Profile:
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(Profile)}
      *p.oneOfType2001 = v.(Profile)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2001.ObjectType_
    case import3.TaskReference:
      if nil == p.oneOfType2002 {p.oneOfType2002 = new(import3.TaskReference)}
      *p.oneOfType2002 = v.(import3.TaskReference)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2002.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2002.ObjectType_
    case import4.ErrorResponse:
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = v.(import4.ErrorResponse)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfCreateProfileApiResponseData) GetValue() interface{} {
  if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
    return *p.oneOfType2001
  }
  if p.oneOfType2002 != nil && *p.oneOfType2002.ObjectType_ == *p.Discriminator {
    return *p.oneOfType2002
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return *p.oneOfType400
  }
  return nil
}

func (p *OneOfCreateProfileApiResponseData) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2001 := new(Profile)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2001)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType2001.ObjectType_ != nil && "databasemgmt.v4.config.Profile" == *vOneOfType2001.ObjectType_ {
              if nil == p.oneOfType2001 {p.oneOfType2001 = new(Profile)}
              *p.oneOfType2001 = *vOneOfType2001
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType2001.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType2001.ObjectType_
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2002 := new(import3.TaskReference)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2002)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType2002.ObjectType_ != nil && "prism.v4.config.TaskReference" == *vOneOfType2002.ObjectType_ {
              if nil == p.oneOfType2002 {p.oneOfType2002 = new(import3.TaskReference)}
              *p.oneOfType2002 = *vOneOfType2002
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType2002.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType2002.ObjectType_
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType400 := new(import4.ErrorResponse)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
              if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
              *p.oneOfType400 = *vOneOfType400
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType400.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType400.ObjectType_
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType2001 := new(Profile)
  if err := json.Unmarshal(b, vOneOfType2001); err == nil {
    if vOneOfType2001.ObjectType_ != nil && "databasemgmt.v4.config.Profile" == *vOneOfType2001.ObjectType_ {
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(Profile)}
      *p.oneOfType2001 = *vOneOfType2001
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2001.ObjectType_
      return nil
    }
  }
  vOneOfType2002 := new(import3.TaskReference)
  if err := json.Unmarshal(b, vOneOfType2002); err == nil {
    if vOneOfType2002.ObjectType_ != nil && "prism.v4.config.TaskReference" == *vOneOfType2002.ObjectType_ {
      if nil == p.oneOfType2002 {p.oneOfType2002 = new(import3.TaskReference)}
      *p.oneOfType2002 = *vOneOfType2002
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2002.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2002.ObjectType_
      return nil
    }
  }
  vOneOfType400 := new(import4.ErrorResponse)
  if err := json.Unmarshal(b, vOneOfType400); err == nil {
    if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = *vOneOfType400
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfCreateProfileApiResponseData"))
}

func (p *OneOfCreateProfileApiResponseData) MarshalJSON() ([]byte, error) {
  if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType2001)
  }
  if p.oneOfType2002 != nil && *p.oneOfType2002.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType2002)
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType400)
  }
  return nil, errors.New("No value to marshal for OneOfCreateProfileApiResponseData")
}

type OneOfGetDatabaseClusterApiResponseData struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType2001 *DatabaseCluster `json:"-"`
  oneOfType400 *import4.ErrorResponse `json:"-"`
}

func NewOneOfGetDatabaseClusterApiResponseData() *OneOfGetDatabaseClusterApiResponseData {
  p := new(OneOfGetDatabaseClusterApiResponseData)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfGetDatabaseClusterApiResponseData) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfGetDatabaseClusterApiResponseData is nil"))
  }
  switch v.(type) {
    case DatabaseCluster:
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(DatabaseCluster)}
      *p.oneOfType2001 = v.(DatabaseCluster)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2001.ObjectType_
    case import4.ErrorResponse:
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = v.(import4.ErrorResponse)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfGetDatabaseClusterApiResponseData) GetValue() interface{} {
  if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
    return *p.oneOfType2001
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return *p.oneOfType400
  }
  return nil
}

func (p *OneOfGetDatabaseClusterApiResponseData) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2001 := new(DatabaseCluster)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2001)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType2001.ObjectType_ != nil && "databasemgmt.v4.config.DatabaseCluster" == *vOneOfType2001.ObjectType_ {
              if nil == p.oneOfType2001 {p.oneOfType2001 = new(DatabaseCluster)}
              *p.oneOfType2001 = *vOneOfType2001
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType2001.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType2001.ObjectType_
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType400 := new(import4.ErrorResponse)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
              if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
              *p.oneOfType400 = *vOneOfType400
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType400.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType400.ObjectType_
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType2001 := new(DatabaseCluster)
  if err := json.Unmarshal(b, vOneOfType2001); err == nil {
    if vOneOfType2001.ObjectType_ != nil && "databasemgmt.v4.config.DatabaseCluster" == *vOneOfType2001.ObjectType_ {
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(DatabaseCluster)}
      *p.oneOfType2001 = *vOneOfType2001
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2001.ObjectType_
      return nil
    }
  }
  vOneOfType400 := new(import4.ErrorResponse)
  if err := json.Unmarshal(b, vOneOfType400); err == nil {
    if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = *vOneOfType400
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfGetDatabaseClusterApiResponseData"))
}

func (p *OneOfGetDatabaseClusterApiResponseData) MarshalJSON() ([]byte, error) {
  if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType2001)
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType400)
  }
  return nil, errors.New("No value to marshal for OneOfGetDatabaseClusterApiResponseData")
}

type OneOfClusterAggregateResult struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType2003 *int `json:"-"`
  oneOfType2005 *float64 `json:"-"`
  oneOfType2006 []ClusterTimeValuePair `json:"-"`
  oneOfType2004 *int64 `json:"-"`
}

func NewOneOfClusterAggregateResult() *OneOfClusterAggregateResult {
  p := new(OneOfClusterAggregateResult)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfClusterAggregateResult) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfClusterAggregateResult is nil"))
  }
  switch v.(type) {
    case int:
      if nil == p.oneOfType2003 {p.oneOfType2003 = new(int)}
      *p.oneOfType2003 = v.(int)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "Integer"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "Integer"
    case float64:
      if nil == p.oneOfType2005 {p.oneOfType2005 = new(float64)}
      *p.oneOfType2005 = v.(float64)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "Double"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "Double"
    case []ClusterTimeValuePair:
      p.oneOfType2006 = v.([]ClusterTimeValuePair)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "List<databasemgmt.v4.config.ClusterTimeValuePair>"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "List<databasemgmt.v4.config.ClusterTimeValuePair>"
    case int64:
      if nil == p.oneOfType2004 {p.oneOfType2004 = new(int64)}
      *p.oneOfType2004 = v.(int64)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "Long"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "Long"
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfClusterAggregateResult) GetValue() interface{} {
  if "Integer" == *p.Discriminator {
    return *p.oneOfType2003
  }
  if "Double" == *p.Discriminator {
    return *p.oneOfType2005
  }
  if "List<databasemgmt.v4.config.ClusterTimeValuePair>" == *p.Discriminator {
    return p.oneOfType2006
  }
  if "Long" == *p.Discriminator {
    return *p.oneOfType2004
  }
  return nil
}

func (p *OneOfClusterAggregateResult) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["Integer"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2003 := new(int)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2003)
          if unmarshalErr == nil {
              if nil == p.oneOfType2003 {p.oneOfType2003 = new(int)}
              *p.oneOfType2003 = *vOneOfType2003
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "Integer"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "Integer"
              return nil
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["Double"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2005 := new(float64)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2005)
          if unmarshalErr == nil {
              if nil == p.oneOfType2005 {p.oneOfType2005 = new(float64)}
              *p.oneOfType2005 = *vOneOfType2005
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "Double"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "Double"
              return nil
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["List<databasemgmt.v4.config.ClusterTimeValuePair>"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2006 := new([]ClusterTimeValuePair)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2006)
          if unmarshalErr == nil {
            // For arrays, verify the array item ObjectType matches
            if vOneOfType2006 == nil || len(*vOneOfType2006) == 0 || ((*vOneOfType2006)[0].ObjectType_ != nil && "databasemgmt.v4.config.ClusterTimeValuePair" == *((*vOneOfType2006)[0].ObjectType_)) {
              p.oneOfType2006 = *vOneOfType2006
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "List<databasemgmt.v4.config.ClusterTimeValuePair>"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "List<databasemgmt.v4.config.ClusterTimeValuePair>"
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["Long"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2004 := new(int64)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2004)
          if unmarshalErr == nil {
              if nil == p.oneOfType2004 {p.oneOfType2004 = new(int64)}
              *p.oneOfType2004 = *vOneOfType2004
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "Long"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "Long"
              return nil
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType2003 := new(int)
  if err := json.Unmarshal(b, vOneOfType2003); err == nil {
      if nil == p.oneOfType2003 {p.oneOfType2003 = new(int)}
      *p.oneOfType2003 = *vOneOfType2003
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "Integer"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "Integer"
      return nil
  }
  vOneOfType2005 := new(float64)
  if err := json.Unmarshal(b, vOneOfType2005); err == nil {
      if nil == p.oneOfType2005 {p.oneOfType2005 = new(float64)}
      *p.oneOfType2005 = *vOneOfType2005
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "Double"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "Double"
      return nil
  }
  vOneOfType2006 := new([]ClusterTimeValuePair)
  if err := json.Unmarshal(b, vOneOfType2006); err == nil {
    if len(*vOneOfType2006) == 0 || (vOneOfType2006 != nil && (*vOneOfType2006)[0].ObjectType_ != nil && "databasemgmt.v4.config.ClusterTimeValuePair" == *((*vOneOfType2006)[0].ObjectType_)) {
      p.oneOfType2006 = *vOneOfType2006
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "List<databasemgmt.v4.config.ClusterTimeValuePair>"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "List<databasemgmt.v4.config.ClusterTimeValuePair>"
      return nil
    }
  }
  vOneOfType2004 := new(int64)
  if err := json.Unmarshal(b, vOneOfType2004); err == nil {
      if nil == p.oneOfType2004 {p.oneOfType2004 = new(int64)}
      *p.oneOfType2004 = *vOneOfType2004
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "Long"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "Long"
      return nil
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfClusterAggregateResult"))
}

func (p *OneOfClusterAggregateResult) MarshalJSON() ([]byte, error) {
  if "Integer" == *p.Discriminator {
    return json.Marshal(p.oneOfType2003)
  }
  if "Double" == *p.Discriminator {
    return json.Marshal(p.oneOfType2005)
  }
  if "List<databasemgmt.v4.config.ClusterTimeValuePair>" == *p.Discriminator {
    return json.Marshal(p.oneOfType2006)
  }
  if "Long" == *p.Discriminator {
    return json.Marshal(p.oneOfType2004)
  }
  return nil, errors.New("No value to marshal for OneOfClusterAggregateResult")
}

type OneOfCreateDatabaseClusterApiResponseData struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType2001 *import3.TaskReference `json:"-"`
  oneOfType400 *import4.ErrorResponse `json:"-"`
}

func NewOneOfCreateDatabaseClusterApiResponseData() *OneOfCreateDatabaseClusterApiResponseData {
  p := new(OneOfCreateDatabaseClusterApiResponseData)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfCreateDatabaseClusterApiResponseData) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfCreateDatabaseClusterApiResponseData is nil"))
  }
  switch v.(type) {
    case import3.TaskReference:
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(import3.TaskReference)}
      *p.oneOfType2001 = v.(import3.TaskReference)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2001.ObjectType_
    case import4.ErrorResponse:
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = v.(import4.ErrorResponse)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfCreateDatabaseClusterApiResponseData) GetValue() interface{} {
  if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
    return *p.oneOfType2001
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return *p.oneOfType400
  }
  return nil
}

func (p *OneOfCreateDatabaseClusterApiResponseData) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2001 := new(import3.TaskReference)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2001)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType2001.ObjectType_ != nil && "prism.v4.config.TaskReference" == *vOneOfType2001.ObjectType_ {
              if nil == p.oneOfType2001 {p.oneOfType2001 = new(import3.TaskReference)}
              *p.oneOfType2001 = *vOneOfType2001
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType2001.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType2001.ObjectType_
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType400 := new(import4.ErrorResponse)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
              if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
              *p.oneOfType400 = *vOneOfType400
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType400.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType400.ObjectType_
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType2001 := new(import3.TaskReference)
  if err := json.Unmarshal(b, vOneOfType2001); err == nil {
    if vOneOfType2001.ObjectType_ != nil && "prism.v4.config.TaskReference" == *vOneOfType2001.ObjectType_ {
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(import3.TaskReference)}
      *p.oneOfType2001 = *vOneOfType2001
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2001.ObjectType_
      return nil
    }
  }
  vOneOfType400 := new(import4.ErrorResponse)
  if err := json.Unmarshal(b, vOneOfType400); err == nil {
    if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = *vOneOfType400
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfCreateDatabaseClusterApiResponseData"))
}

func (p *OneOfCreateDatabaseClusterApiResponseData) MarshalJSON() ([]byte, error) {
  if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType2001)
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType400)
  }
  return nil, errors.New("No value to marshal for OneOfCreateDatabaseClusterApiResponseData")
}

type OneOfGetNetworkApiResponseData struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType2001 *Network `json:"-"`
  oneOfType400 *import4.ErrorResponse `json:"-"`
}

func NewOneOfGetNetworkApiResponseData() *OneOfGetNetworkApiResponseData {
  p := new(OneOfGetNetworkApiResponseData)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfGetNetworkApiResponseData) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfGetNetworkApiResponseData is nil"))
  }
  switch v.(type) {
    case Network:
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(Network)}
      *p.oneOfType2001 = v.(Network)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2001.ObjectType_
    case import4.ErrorResponse:
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = v.(import4.ErrorResponse)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfGetNetworkApiResponseData) GetValue() interface{} {
  if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
    return *p.oneOfType2001
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return *p.oneOfType400
  }
  return nil
}

func (p *OneOfGetNetworkApiResponseData) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2001 := new(Network)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2001)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType2001.ObjectType_ != nil && "databasemgmt.v4.config.Network" == *vOneOfType2001.ObjectType_ {
              if nil == p.oneOfType2001 {p.oneOfType2001 = new(Network)}
              *p.oneOfType2001 = *vOneOfType2001
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType2001.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType2001.ObjectType_
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType400 := new(import4.ErrorResponse)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
              if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
              *p.oneOfType400 = *vOneOfType400
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType400.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType400.ObjectType_
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType2001 := new(Network)
  if err := json.Unmarshal(b, vOneOfType2001); err == nil {
    if vOneOfType2001.ObjectType_ != nil && "databasemgmt.v4.config.Network" == *vOneOfType2001.ObjectType_ {
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(Network)}
      *p.oneOfType2001 = *vOneOfType2001
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2001.ObjectType_
      return nil
    }
  }
  vOneOfType400 := new(import4.ErrorResponse)
  if err := json.Unmarshal(b, vOneOfType400); err == nil {
    if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = *vOneOfType400
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfGetNetworkApiResponseData"))
}

func (p *OneOfGetNetworkApiResponseData) MarshalJSON() ([]byte, error) {
  if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType2001)
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType400)
  }
  return nil, errors.New("No value to marshal for OneOfGetNetworkApiResponseData")
}

type OneOfDatabaseClusterClusterDetails struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType3001 *ContainerDbCluster `json:"-"`
}

func NewOneOfDatabaseClusterClusterDetails() *OneOfDatabaseClusterClusterDetails {
  p := new(OneOfDatabaseClusterClusterDetails)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfDatabaseClusterClusterDetails) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfDatabaseClusterClusterDetails is nil"))
  }
  switch v.(type) {
    case ContainerDbCluster:
      if nil == p.oneOfType3001 {p.oneOfType3001 = new(ContainerDbCluster)}
      *p.oneOfType3001 = v.(ContainerDbCluster)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType3001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType3001.ObjectType_
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfDatabaseClusterClusterDetails) GetValue() interface{} {
  if p.oneOfType3001 != nil && *p.oneOfType3001.ObjectType_ == *p.Discriminator {
    return *p.oneOfType3001
  }
  return nil
}

func (p *OneOfDatabaseClusterClusterDetails) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType3001 := new(ContainerDbCluster)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType3001)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType3001.ObjectType_ != nil && "databasemgmt.v4.config.ContainerDbCluster" == *vOneOfType3001.ObjectType_ {
              if nil == p.oneOfType3001 {p.oneOfType3001 = new(ContainerDbCluster)}
              *p.oneOfType3001 = *vOneOfType3001
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType3001.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType3001.ObjectType_
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType3001 := new(ContainerDbCluster)
  if err := json.Unmarshal(b, vOneOfType3001); err == nil {
    if vOneOfType3001.ObjectType_ != nil && "databasemgmt.v4.config.ContainerDbCluster" == *vOneOfType3001.ObjectType_ {
      if nil == p.oneOfType3001 {p.oneOfType3001 = new(ContainerDbCluster)}
      *p.oneOfType3001 = *vOneOfType3001
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType3001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType3001.ObjectType_
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfDatabaseClusterClusterDetails"))
}

func (p *OneOfDatabaseClusterClusterDetails) MarshalJSON() ([]byte, error) {
  if p.oneOfType3001 != nil && *p.oneOfType3001.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType3001)
  }
  return nil, errors.New("No value to marshal for OneOfDatabaseClusterClusterDetails")
}

type OneOfUpdateDatabaseClusterApiResponseData struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType2001 *import3.TaskReference `json:"-"`
  oneOfType400 *import4.ErrorResponse `json:"-"`
}

func NewOneOfUpdateDatabaseClusterApiResponseData() *OneOfUpdateDatabaseClusterApiResponseData {
  p := new(OneOfUpdateDatabaseClusterApiResponseData)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfUpdateDatabaseClusterApiResponseData) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfUpdateDatabaseClusterApiResponseData is nil"))
  }
  switch v.(type) {
    case import3.TaskReference:
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(import3.TaskReference)}
      *p.oneOfType2001 = v.(import3.TaskReference)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2001.ObjectType_
    case import4.ErrorResponse:
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = v.(import4.ErrorResponse)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfUpdateDatabaseClusterApiResponseData) GetValue() interface{} {
  if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
    return *p.oneOfType2001
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return *p.oneOfType400
  }
  return nil
}

func (p *OneOfUpdateDatabaseClusterApiResponseData) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2001 := new(import3.TaskReference)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2001)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType2001.ObjectType_ != nil && "prism.v4.config.TaskReference" == *vOneOfType2001.ObjectType_ {
              if nil == p.oneOfType2001 {p.oneOfType2001 = new(import3.TaskReference)}
              *p.oneOfType2001 = *vOneOfType2001
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType2001.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType2001.ObjectType_
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType400 := new(import4.ErrorResponse)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
              if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
              *p.oneOfType400 = *vOneOfType400
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType400.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType400.ObjectType_
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType2001 := new(import3.TaskReference)
  if err := json.Unmarshal(b, vOneOfType2001); err == nil {
    if vOneOfType2001.ObjectType_ != nil && "prism.v4.config.TaskReference" == *vOneOfType2001.ObjectType_ {
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(import3.TaskReference)}
      *p.oneOfType2001 = *vOneOfType2001
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2001.ObjectType_
      return nil
    }
  }
  vOneOfType400 := new(import4.ErrorResponse)
  if err := json.Unmarshal(b, vOneOfType400); err == nil {
    if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = *vOneOfType400
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfUpdateDatabaseClusterApiResponseData"))
}

func (p *OneOfUpdateDatabaseClusterApiResponseData) MarshalJSON() ([]byte, error) {
  if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType2001)
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType400)
  }
  return nil, errors.New("No value to marshal for OneOfUpdateDatabaseClusterApiResponseData")
}

type OneOfGetProfileApiResponseData struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType2001 *Profile `json:"-"`
  oneOfType400 *import4.ErrorResponse `json:"-"`
}

func NewOneOfGetProfileApiResponseData() *OneOfGetProfileApiResponseData {
  p := new(OneOfGetProfileApiResponseData)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfGetProfileApiResponseData) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfGetProfileApiResponseData is nil"))
  }
  switch v.(type) {
    case Profile:
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(Profile)}
      *p.oneOfType2001 = v.(Profile)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2001.ObjectType_
    case import4.ErrorResponse:
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = v.(import4.ErrorResponse)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfGetProfileApiResponseData) GetValue() interface{} {
  if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
    return *p.oneOfType2001
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return *p.oneOfType400
  }
  return nil
}

func (p *OneOfGetProfileApiResponseData) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2001 := new(Profile)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2001)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType2001.ObjectType_ != nil && "databasemgmt.v4.config.Profile" == *vOneOfType2001.ObjectType_ {
              if nil == p.oneOfType2001 {p.oneOfType2001 = new(Profile)}
              *p.oneOfType2001 = *vOneOfType2001
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType2001.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType2001.ObjectType_
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType400 := new(import4.ErrorResponse)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
              if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
              *p.oneOfType400 = *vOneOfType400
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType400.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType400.ObjectType_
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType2001 := new(Profile)
  if err := json.Unmarshal(b, vOneOfType2001); err == nil {
    if vOneOfType2001.ObjectType_ != nil && "databasemgmt.v4.config.Profile" == *vOneOfType2001.ObjectType_ {
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(Profile)}
      *p.oneOfType2001 = *vOneOfType2001
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2001.ObjectType_
      return nil
    }
  }
  vOneOfType400 := new(import4.ErrorResponse)
  if err := json.Unmarshal(b, vOneOfType400); err == nil {
    if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = *vOneOfType400
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfGetProfileApiResponseData"))
}

func (p *OneOfGetProfileApiResponseData) MarshalJSON() ([]byte, error) {
  if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType2001)
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType400)
  }
  return nil, errors.New("No value to marshal for OneOfGetProfileApiResponseData")
}

type OneOfDeleteDatabaseClusterApiResponseData struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType2001 *import3.TaskReference `json:"-"`
  oneOfType400 *import4.ErrorResponse `json:"-"`
}

func NewOneOfDeleteDatabaseClusterApiResponseData() *OneOfDeleteDatabaseClusterApiResponseData {
  p := new(OneOfDeleteDatabaseClusterApiResponseData)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfDeleteDatabaseClusterApiResponseData) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfDeleteDatabaseClusterApiResponseData is nil"))
  }
  switch v.(type) {
    case import3.TaskReference:
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(import3.TaskReference)}
      *p.oneOfType2001 = v.(import3.TaskReference)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2001.ObjectType_
    case import4.ErrorResponse:
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = v.(import4.ErrorResponse)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfDeleteDatabaseClusterApiResponseData) GetValue() interface{} {
  if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
    return *p.oneOfType2001
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return *p.oneOfType400
  }
  return nil
}

func (p *OneOfDeleteDatabaseClusterApiResponseData) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2001 := new(import3.TaskReference)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2001)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType2001.ObjectType_ != nil && "prism.v4.config.TaskReference" == *vOneOfType2001.ObjectType_ {
              if nil == p.oneOfType2001 {p.oneOfType2001 = new(import3.TaskReference)}
              *p.oneOfType2001 = *vOneOfType2001
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType2001.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType2001.ObjectType_
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType400 := new(import4.ErrorResponse)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
              if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
              *p.oneOfType400 = *vOneOfType400
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType400.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType400.ObjectType_
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType2001 := new(import3.TaskReference)
  if err := json.Unmarshal(b, vOneOfType2001); err == nil {
    if vOneOfType2001.ObjectType_ != nil && "prism.v4.config.TaskReference" == *vOneOfType2001.ObjectType_ {
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(import3.TaskReference)}
      *p.oneOfType2001 = *vOneOfType2001
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2001.ObjectType_
      return nil
    }
  }
  vOneOfType400 := new(import4.ErrorResponse)
  if err := json.Unmarshal(b, vOneOfType400); err == nil {
    if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = *vOneOfType400
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfDeleteDatabaseClusterApiResponseData"))
}

func (p *OneOfDeleteDatabaseClusterApiResponseData) MarshalJSON() ([]byte, error) {
  if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType2001)
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType400)
  }
  return nil, errors.New("No value to marshal for OneOfDeleteDatabaseClusterApiResponseData")
}

type OneOfDatabaseClusterAggregateResult struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType2003 *int `json:"-"`
  oneOfType2005 *float64 `json:"-"`
  oneOfType2004 *int64 `json:"-"`
  oneOfType2006 []DatabaseClusterTimeValuePair `json:"-"`
}

func NewOneOfDatabaseClusterAggregateResult() *OneOfDatabaseClusterAggregateResult {
  p := new(OneOfDatabaseClusterAggregateResult)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfDatabaseClusterAggregateResult) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfDatabaseClusterAggregateResult is nil"))
  }
  switch v.(type) {
    case int:
      if nil == p.oneOfType2003 {p.oneOfType2003 = new(int)}
      *p.oneOfType2003 = v.(int)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "Integer"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "Integer"
    case float64:
      if nil == p.oneOfType2005 {p.oneOfType2005 = new(float64)}
      *p.oneOfType2005 = v.(float64)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "Double"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "Double"
    case int64:
      if nil == p.oneOfType2004 {p.oneOfType2004 = new(int64)}
      *p.oneOfType2004 = v.(int64)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "Long"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "Long"
    case []DatabaseClusterTimeValuePair:
      p.oneOfType2006 = v.([]DatabaseClusterTimeValuePair)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "List<databasemgmt.v4.config.DatabaseClusterTimeValuePair>"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "List<databasemgmt.v4.config.DatabaseClusterTimeValuePair>"
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfDatabaseClusterAggregateResult) GetValue() interface{} {
  if "Integer" == *p.Discriminator {
    return *p.oneOfType2003
  }
  if "Double" == *p.Discriminator {
    return *p.oneOfType2005
  }
  if "Long" == *p.Discriminator {
    return *p.oneOfType2004
  }
  if "List<databasemgmt.v4.config.DatabaseClusterTimeValuePair>" == *p.Discriminator {
    return p.oneOfType2006
  }
  return nil
}

func (p *OneOfDatabaseClusterAggregateResult) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["Integer"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2003 := new(int)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2003)
          if unmarshalErr == nil {
              if nil == p.oneOfType2003 {p.oneOfType2003 = new(int)}
              *p.oneOfType2003 = *vOneOfType2003
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "Integer"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "Integer"
              return nil
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["Double"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2005 := new(float64)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2005)
          if unmarshalErr == nil {
              if nil == p.oneOfType2005 {p.oneOfType2005 = new(float64)}
              *p.oneOfType2005 = *vOneOfType2005
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "Double"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "Double"
              return nil
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["Long"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2004 := new(int64)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2004)
          if unmarshalErr == nil {
              if nil == p.oneOfType2004 {p.oneOfType2004 = new(int64)}
              *p.oneOfType2004 = *vOneOfType2004
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "Long"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "Long"
              return nil
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["List<databasemgmt.v4.config.DatabaseClusterTimeValuePair>"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2006 := new([]DatabaseClusterTimeValuePair)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2006)
          if unmarshalErr == nil {
            // For arrays, verify the array item ObjectType matches
            if vOneOfType2006 == nil || len(*vOneOfType2006) == 0 || ((*vOneOfType2006)[0].ObjectType_ != nil && "databasemgmt.v4.config.DatabaseClusterTimeValuePair" == *((*vOneOfType2006)[0].ObjectType_)) {
              p.oneOfType2006 = *vOneOfType2006
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "List<databasemgmt.v4.config.DatabaseClusterTimeValuePair>"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "List<databasemgmt.v4.config.DatabaseClusterTimeValuePair>"
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType2003 := new(int)
  if err := json.Unmarshal(b, vOneOfType2003); err == nil {
      if nil == p.oneOfType2003 {p.oneOfType2003 = new(int)}
      *p.oneOfType2003 = *vOneOfType2003
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "Integer"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "Integer"
      return nil
  }
  vOneOfType2005 := new(float64)
  if err := json.Unmarshal(b, vOneOfType2005); err == nil {
      if nil == p.oneOfType2005 {p.oneOfType2005 = new(float64)}
      *p.oneOfType2005 = *vOneOfType2005
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "Double"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "Double"
      return nil
  }
  vOneOfType2004 := new(int64)
  if err := json.Unmarshal(b, vOneOfType2004); err == nil {
      if nil == p.oneOfType2004 {p.oneOfType2004 = new(int64)}
      *p.oneOfType2004 = *vOneOfType2004
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "Long"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "Long"
      return nil
  }
  vOneOfType2006 := new([]DatabaseClusterTimeValuePair)
  if err := json.Unmarshal(b, vOneOfType2006); err == nil {
    if len(*vOneOfType2006) == 0 || (vOneOfType2006 != nil && (*vOneOfType2006)[0].ObjectType_ != nil && "databasemgmt.v4.config.DatabaseClusterTimeValuePair" == *((*vOneOfType2006)[0].ObjectType_)) {
      p.oneOfType2006 = *vOneOfType2006
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "List<databasemgmt.v4.config.DatabaseClusterTimeValuePair>"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "List<databasemgmt.v4.config.DatabaseClusterTimeValuePair>"
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfDatabaseClusterAggregateResult"))
}

func (p *OneOfDatabaseClusterAggregateResult) MarshalJSON() ([]byte, error) {
  if "Integer" == *p.Discriminator {
    return json.Marshal(p.oneOfType2003)
  }
  if "Double" == *p.Discriminator {
    return json.Marshal(p.oneOfType2005)
  }
  if "Long" == *p.Discriminator {
    return json.Marshal(p.oneOfType2004)
  }
  if "List<databasemgmt.v4.config.DatabaseClusterTimeValuePair>" == *p.Discriminator {
    return json.Marshal(p.oneOfType2006)
  }
  return nil, errors.New("No value to marshal for OneOfDatabaseClusterAggregateResult")
}

type OneOfListClustersApiResponseData struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType2001 []Cluster `json:"-"`
  oneOfType400 *import4.ErrorResponse `json:"-"`
  oneOfType402 []ClusterGroup `json:"-"`
}

func NewOneOfListClustersApiResponseData() *OneOfListClustersApiResponseData {
  p := new(OneOfListClustersApiResponseData)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfListClustersApiResponseData) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfListClustersApiResponseData is nil"))
  }
  switch v.(type) {
    case []Cluster:
      p.oneOfType2001 = v.([]Cluster)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "List<databasemgmt.v4.config.Cluster>"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "List<databasemgmt.v4.config.Cluster>"
    case import4.ErrorResponse:
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = v.(import4.ErrorResponse)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
    case []ClusterGroup:
      p.oneOfType402 = v.([]ClusterGroup)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "List<databasemgmt.v4.config.ClusterGroup>"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "List<databasemgmt.v4.config.ClusterGroup>"
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfListClustersApiResponseData) GetValue() interface{} {
  if "List<databasemgmt.v4.config.Cluster>" == *p.Discriminator {
    return p.oneOfType2001
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return *p.oneOfType400
  }
  if "List<databasemgmt.v4.config.ClusterGroup>" == *p.Discriminator {
    return p.oneOfType402
  }
  return nil
}

func (p *OneOfListClustersApiResponseData) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["List<databasemgmt.v4.config.Cluster>"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2001 := new([]Cluster)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2001)
          if unmarshalErr == nil {
            // For arrays, verify the array item ObjectType matches
            if vOneOfType2001 == nil || len(*vOneOfType2001) == 0 || ((*vOneOfType2001)[0].ObjectType_ != nil && "databasemgmt.v4.config.Cluster" == *((*vOneOfType2001)[0].ObjectType_)) {
              p.oneOfType2001 = *vOneOfType2001
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "List<databasemgmt.v4.config.Cluster>"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "List<databasemgmt.v4.config.Cluster>"
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType400 := new(import4.ErrorResponse)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
              if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
              *p.oneOfType400 = *vOneOfType400
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType400.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType400.ObjectType_
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["List<databasemgmt.v4.config.ClusterGroup>"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType402 := new([]ClusterGroup)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType402)
          if unmarshalErr == nil {
            // For arrays, verify the array item ObjectType matches
            if vOneOfType402 == nil || len(*vOneOfType402) == 0 || ((*vOneOfType402)[0].ObjectType_ != nil && "databasemgmt.v4.config.ClusterGroup" == *((*vOneOfType402)[0].ObjectType_)) {
              p.oneOfType402 = *vOneOfType402
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "List<databasemgmt.v4.config.ClusterGroup>"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "List<databasemgmt.v4.config.ClusterGroup>"
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType2001 := new([]Cluster)
  if err := json.Unmarshal(b, vOneOfType2001); err == nil {
    if len(*vOneOfType2001) == 0 || (vOneOfType2001 != nil && (*vOneOfType2001)[0].ObjectType_ != nil && "databasemgmt.v4.config.Cluster" == *((*vOneOfType2001)[0].ObjectType_)) {
      p.oneOfType2001 = *vOneOfType2001
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "List<databasemgmt.v4.config.Cluster>"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "List<databasemgmt.v4.config.Cluster>"
      return nil
    }
  }
  vOneOfType400 := new(import4.ErrorResponse)
  if err := json.Unmarshal(b, vOneOfType400); err == nil {
    if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = *vOneOfType400
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
      return nil
    }
  }
  vOneOfType402 := new([]ClusterGroup)
  if err := json.Unmarshal(b, vOneOfType402); err == nil {
    if len(*vOneOfType402) == 0 || (vOneOfType402 != nil && (*vOneOfType402)[0].ObjectType_ != nil && "databasemgmt.v4.config.ClusterGroup" == *((*vOneOfType402)[0].ObjectType_)) {
      p.oneOfType402 = *vOneOfType402
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "List<databasemgmt.v4.config.ClusterGroup>"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "List<databasemgmt.v4.config.ClusterGroup>"
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfListClustersApiResponseData"))
}

func (p *OneOfListClustersApiResponseData) MarshalJSON() ([]byte, error) {
  if "List<databasemgmt.v4.config.Cluster>" == *p.Discriminator {
    return json.Marshal(p.oneOfType2001)
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType400)
  }
  if "List<databasemgmt.v4.config.ClusterGroup>" == *p.Discriminator {
    return json.Marshal(p.oneOfType402)
  }
  return nil, errors.New("No value to marshal for OneOfListClustersApiResponseData")
}

type OneOfDatabaseClusterGroupGroup struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType2005 *float64 `json:"-"`
  oneOfType2004 *int64 `json:"-"`
  oneOfType2002 *string `json:"-"`
  oneOfType2003 *int `json:"-"`
  oneOfType2006 *bool `json:"-"`
}

func NewOneOfDatabaseClusterGroupGroup() *OneOfDatabaseClusterGroupGroup {
  p := new(OneOfDatabaseClusterGroupGroup)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfDatabaseClusterGroupGroup) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfDatabaseClusterGroupGroup is nil"))
  }
  switch v.(type) {
    case float64:
      if nil == p.oneOfType2005 {p.oneOfType2005 = new(float64)}
      *p.oneOfType2005 = v.(float64)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "Double"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "Double"
    case int64:
      if nil == p.oneOfType2004 {p.oneOfType2004 = new(int64)}
      *p.oneOfType2004 = v.(int64)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "Long"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "Long"
    case string:
      if nil == p.oneOfType2002 {p.oneOfType2002 = new(string)}
      *p.oneOfType2002 = v.(string)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "String"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "String"
    case int:
      if nil == p.oneOfType2003 {p.oneOfType2003 = new(int)}
      *p.oneOfType2003 = v.(int)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "Integer"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "Integer"
    case bool:
      if nil == p.oneOfType2006 {p.oneOfType2006 = new(bool)}
      *p.oneOfType2006 = v.(bool)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "Boolean"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "Boolean"
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfDatabaseClusterGroupGroup) GetValue() interface{} {
  if "Double" == *p.Discriminator {
    return *p.oneOfType2005
  }
  if "Long" == *p.Discriminator {
    return *p.oneOfType2004
  }
  if "String" == *p.Discriminator {
    return *p.oneOfType2002
  }
  if "Integer" == *p.Discriminator {
    return *p.oneOfType2003
  }
  if "Boolean" == *p.Discriminator {
    return *p.oneOfType2006
  }
  return nil
}

func (p *OneOfDatabaseClusterGroupGroup) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["Double"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2005 := new(float64)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2005)
          if unmarshalErr == nil {
              if nil == p.oneOfType2005 {p.oneOfType2005 = new(float64)}
              *p.oneOfType2005 = *vOneOfType2005
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "Double"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "Double"
              return nil
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["Long"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2004 := new(int64)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2004)
          if unmarshalErr == nil {
              if nil == p.oneOfType2004 {p.oneOfType2004 = new(int64)}
              *p.oneOfType2004 = *vOneOfType2004
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "Long"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "Long"
              return nil
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["String"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2002 := new(string)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2002)
          if unmarshalErr == nil {
              if nil == p.oneOfType2002 {p.oneOfType2002 = new(string)}
              *p.oneOfType2002 = *vOneOfType2002
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "String"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "String"
              return nil
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["Integer"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2003 := new(int)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2003)
          if unmarshalErr == nil {
              if nil == p.oneOfType2003 {p.oneOfType2003 = new(int)}
              *p.oneOfType2003 = *vOneOfType2003
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "Integer"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "Integer"
              return nil
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["Boolean"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2006 := new(bool)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2006)
          if unmarshalErr == nil {
              if nil == p.oneOfType2006 {p.oneOfType2006 = new(bool)}
              *p.oneOfType2006 = *vOneOfType2006
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "Boolean"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "Boolean"
              return nil
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType2005 := new(float64)
  if err := json.Unmarshal(b, vOneOfType2005); err == nil {
      if nil == p.oneOfType2005 {p.oneOfType2005 = new(float64)}
      *p.oneOfType2005 = *vOneOfType2005
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "Double"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "Double"
      return nil
  }
  vOneOfType2004 := new(int64)
  if err := json.Unmarshal(b, vOneOfType2004); err == nil {
      if nil == p.oneOfType2004 {p.oneOfType2004 = new(int64)}
      *p.oneOfType2004 = *vOneOfType2004
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "Long"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "Long"
      return nil
  }
  vOneOfType2002 := new(string)
  if err := json.Unmarshal(b, vOneOfType2002); err == nil {
      if nil == p.oneOfType2002 {p.oneOfType2002 = new(string)}
      *p.oneOfType2002 = *vOneOfType2002
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "String"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "String"
      return nil
  }
  vOneOfType2003 := new(int)
  if err := json.Unmarshal(b, vOneOfType2003); err == nil {
      if nil == p.oneOfType2003 {p.oneOfType2003 = new(int)}
      *p.oneOfType2003 = *vOneOfType2003
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "Integer"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "Integer"
      return nil
  }
  vOneOfType2006 := new(bool)
  if err := json.Unmarshal(b, vOneOfType2006); err == nil {
      if nil == p.oneOfType2006 {p.oneOfType2006 = new(bool)}
      *p.oneOfType2006 = *vOneOfType2006
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "Boolean"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "Boolean"
      return nil
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfDatabaseClusterGroupGroup"))
}

func (p *OneOfDatabaseClusterGroupGroup) MarshalJSON() ([]byte, error) {
  if "Double" == *p.Discriminator {
    return json.Marshal(p.oneOfType2005)
  }
  if "Long" == *p.Discriminator {
    return json.Marshal(p.oneOfType2004)
  }
  if "String" == *p.Discriminator {
    return json.Marshal(p.oneOfType2002)
  }
  if "Integer" == *p.Discriminator {
    return json.Marshal(p.oneOfType2003)
  }
  if "Boolean" == *p.Discriminator {
    return json.Marshal(p.oneOfType2006)
  }
  return nil, errors.New("No value to marshal for OneOfDatabaseClusterGroupGroup")
}

type OneOfGetClusterApiResponseData struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType2001 *Cluster `json:"-"`
  oneOfType400 *import4.ErrorResponse `json:"-"`
}

func NewOneOfGetClusterApiResponseData() *OneOfGetClusterApiResponseData {
  p := new(OneOfGetClusterApiResponseData)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfGetClusterApiResponseData) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfGetClusterApiResponseData is nil"))
  }
  switch v.(type) {
    case Cluster:
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(Cluster)}
      *p.oneOfType2001 = v.(Cluster)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2001.ObjectType_
    case import4.ErrorResponse:
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = v.(import4.ErrorResponse)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfGetClusterApiResponseData) GetValue() interface{} {
  if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
    return *p.oneOfType2001
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return *p.oneOfType400
  }
  return nil
}

func (p *OneOfGetClusterApiResponseData) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2001 := new(Cluster)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2001)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType2001.ObjectType_ != nil && "databasemgmt.v4.config.Cluster" == *vOneOfType2001.ObjectType_ {
              if nil == p.oneOfType2001 {p.oneOfType2001 = new(Cluster)}
              *p.oneOfType2001 = *vOneOfType2001
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType2001.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType2001.ObjectType_
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType400 := new(import4.ErrorResponse)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
              if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
              *p.oneOfType400 = *vOneOfType400
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType400.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType400.ObjectType_
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType2001 := new(Cluster)
  if err := json.Unmarshal(b, vOneOfType2001); err == nil {
    if vOneOfType2001.ObjectType_ != nil && "databasemgmt.v4.config.Cluster" == *vOneOfType2001.ObjectType_ {
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(Cluster)}
      *p.oneOfType2001 = *vOneOfType2001
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2001.ObjectType_
      return nil
    }
  }
  vOneOfType400 := new(import4.ErrorResponse)
  if err := json.Unmarshal(b, vOneOfType400); err == nil {
    if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = *vOneOfType400
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfGetClusterApiResponseData"))
}

func (p *OneOfGetClusterApiResponseData) MarshalJSON() ([]byte, error) {
  if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType2001)
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType400)
  }
  return nil, errors.New("No value to marshal for OneOfGetClusterApiResponseData")
}

type OneOfRegisterClusterApiResponseData struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType2001 *import3.TaskReference `json:"-"`
  oneOfType400 *import4.ErrorResponse `json:"-"`
}

func NewOneOfRegisterClusterApiResponseData() *OneOfRegisterClusterApiResponseData {
  p := new(OneOfRegisterClusterApiResponseData)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfRegisterClusterApiResponseData) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfRegisterClusterApiResponseData is nil"))
  }
  switch v.(type) {
    case import3.TaskReference:
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(import3.TaskReference)}
      *p.oneOfType2001 = v.(import3.TaskReference)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2001.ObjectType_
    case import4.ErrorResponse:
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = v.(import4.ErrorResponse)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfRegisterClusterApiResponseData) GetValue() interface{} {
  if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
    return *p.oneOfType2001
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return *p.oneOfType400
  }
  return nil
}

func (p *OneOfRegisterClusterApiResponseData) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2001 := new(import3.TaskReference)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2001)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType2001.ObjectType_ != nil && "prism.v4.config.TaskReference" == *vOneOfType2001.ObjectType_ {
              if nil == p.oneOfType2001 {p.oneOfType2001 = new(import3.TaskReference)}
              *p.oneOfType2001 = *vOneOfType2001
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType2001.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType2001.ObjectType_
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType400 := new(import4.ErrorResponse)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
              if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
              *p.oneOfType400 = *vOneOfType400
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType400.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType400.ObjectType_
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType2001 := new(import3.TaskReference)
  if err := json.Unmarshal(b, vOneOfType2001); err == nil {
    if vOneOfType2001.ObjectType_ != nil && "prism.v4.config.TaskReference" == *vOneOfType2001.ObjectType_ {
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(import3.TaskReference)}
      *p.oneOfType2001 = *vOneOfType2001
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2001.ObjectType_
      return nil
    }
  }
  vOneOfType400 := new(import4.ErrorResponse)
  if err := json.Unmarshal(b, vOneOfType400); err == nil {
    if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = *vOneOfType400
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfRegisterClusterApiResponseData"))
}

func (p *OneOfRegisterClusterApiResponseData) MarshalJSON() ([]byte, error) {
  if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType2001)
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType400)
  }
  return nil, errors.New("No value to marshal for OneOfRegisterClusterApiResponseData")
}

type OneOfClusterGroupData struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType2008 []Cluster `json:"-"`
}

func NewOneOfClusterGroupData() *OneOfClusterGroupData {
  p := new(OneOfClusterGroupData)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfClusterGroupData) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfClusterGroupData is nil"))
  }
  switch v.(type) {
    case []Cluster:
      p.oneOfType2008 = v.([]Cluster)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "List<databasemgmt.v4.config.Cluster>"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "List<databasemgmt.v4.config.Cluster>"
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfClusterGroupData) GetValue() interface{} {
  if "List<databasemgmt.v4.config.Cluster>" == *p.Discriminator {
    return p.oneOfType2008
  }
  return nil
}

func (p *OneOfClusterGroupData) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["List<databasemgmt.v4.config.Cluster>"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2008 := new([]Cluster)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2008)
          if unmarshalErr == nil {
            // For arrays, verify the array item ObjectType matches
            if vOneOfType2008 == nil || len(*vOneOfType2008) == 0 || ((*vOneOfType2008)[0].ObjectType_ != nil && "databasemgmt.v4.config.Cluster" == *((*vOneOfType2008)[0].ObjectType_)) {
              p.oneOfType2008 = *vOneOfType2008
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = "List<databasemgmt.v4.config.Cluster>"
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = "List<databasemgmt.v4.config.Cluster>"
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType2008 := new([]Cluster)
  if err := json.Unmarshal(b, vOneOfType2008); err == nil {
    if len(*vOneOfType2008) == 0 || (vOneOfType2008 != nil && (*vOneOfType2008)[0].ObjectType_ != nil && "databasemgmt.v4.config.Cluster" == *((*vOneOfType2008)[0].ObjectType_)) {
      p.oneOfType2008 = *vOneOfType2008
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = "List<databasemgmt.v4.config.Cluster>"
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = "List<databasemgmt.v4.config.Cluster>"
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfClusterGroupData"))
}

func (p *OneOfClusterGroupData) MarshalJSON() ([]byte, error) {
  if "List<databasemgmt.v4.config.Cluster>" == *p.Discriminator {
    return json.Marshal(p.oneOfType2008)
  }
  return nil, errors.New("No value to marshal for OneOfClusterGroupData")
}

type OneOfUpdateClusterApiResponseData struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType2001 *import3.TaskReference `json:"-"`
  oneOfType400 *import4.ErrorResponse `json:"-"`
}

func NewOneOfUpdateClusterApiResponseData() *OneOfUpdateClusterApiResponseData {
  p := new(OneOfUpdateClusterApiResponseData)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfUpdateClusterApiResponseData) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfUpdateClusterApiResponseData is nil"))
  }
  switch v.(type) {
    case import3.TaskReference:
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(import3.TaskReference)}
      *p.oneOfType2001 = v.(import3.TaskReference)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2001.ObjectType_
    case import4.ErrorResponse:
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = v.(import4.ErrorResponse)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfUpdateClusterApiResponseData) GetValue() interface{} {
  if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
    return *p.oneOfType2001
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return *p.oneOfType400
  }
  return nil
}

func (p *OneOfUpdateClusterApiResponseData) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2001 := new(import3.TaskReference)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2001)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType2001.ObjectType_ != nil && "prism.v4.config.TaskReference" == *vOneOfType2001.ObjectType_ {
              if nil == p.oneOfType2001 {p.oneOfType2001 = new(import3.TaskReference)}
              *p.oneOfType2001 = *vOneOfType2001
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType2001.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType2001.ObjectType_
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType400 := new(import4.ErrorResponse)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
              if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
              *p.oneOfType400 = *vOneOfType400
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType400.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType400.ObjectType_
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType2001 := new(import3.TaskReference)
  if err := json.Unmarshal(b, vOneOfType2001); err == nil {
    if vOneOfType2001.ObjectType_ != nil && "prism.v4.config.TaskReference" == *vOneOfType2001.ObjectType_ {
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(import3.TaskReference)}
      *p.oneOfType2001 = *vOneOfType2001
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2001.ObjectType_
      return nil
    }
  }
  vOneOfType400 := new(import4.ErrorResponse)
  if err := json.Unmarshal(b, vOneOfType400); err == nil {
    if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = *vOneOfType400
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfUpdateClusterApiResponseData"))
}

func (p *OneOfUpdateClusterApiResponseData) MarshalJSON() ([]byte, error) {
  if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType2001)
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType400)
  }
  return nil, errors.New("No value to marshal for OneOfUpdateClusterApiResponseData")
}

type OneOfContainerDbClusterEngineDetails struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType3001 *ContainerPostgresCluster `json:"-"`
}

func NewOneOfContainerDbClusterEngineDetails() *OneOfContainerDbClusterEngineDetails {
  p := new(OneOfContainerDbClusterEngineDetails)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfContainerDbClusterEngineDetails) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfContainerDbClusterEngineDetails is nil"))
  }
  switch v.(type) {
    case ContainerPostgresCluster:
      if nil == p.oneOfType3001 {p.oneOfType3001 = new(ContainerPostgresCluster)}
      *p.oneOfType3001 = v.(ContainerPostgresCluster)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType3001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType3001.ObjectType_
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfContainerDbClusterEngineDetails) GetValue() interface{} {
  if p.oneOfType3001 != nil && *p.oneOfType3001.ObjectType_ == *p.Discriminator {
    return *p.oneOfType3001
  }
  return nil
}

func (p *OneOfContainerDbClusterEngineDetails) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType3001 := new(ContainerPostgresCluster)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType3001)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType3001.ObjectType_ != nil && "databasemgmt.v4.config.ContainerPostgresCluster" == *vOneOfType3001.ObjectType_ {
              if nil == p.oneOfType3001 {p.oneOfType3001 = new(ContainerPostgresCluster)}
              *p.oneOfType3001 = *vOneOfType3001
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType3001.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType3001.ObjectType_
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType3001 := new(ContainerPostgresCluster)
  if err := json.Unmarshal(b, vOneOfType3001); err == nil {
    if vOneOfType3001.ObjectType_ != nil && "databasemgmt.v4.config.ContainerPostgresCluster" == *vOneOfType3001.ObjectType_ {
      if nil == p.oneOfType3001 {p.oneOfType3001 = new(ContainerPostgresCluster)}
      *p.oneOfType3001 = *vOneOfType3001
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType3001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType3001.ObjectType_
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfContainerDbClusterEngineDetails"))
}

func (p *OneOfContainerDbClusterEngineDetails) MarshalJSON() ([]byte, error) {
  if p.oneOfType3001 != nil && *p.oneOfType3001.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType3001)
  }
  return nil, errors.New("No value to marshal for OneOfContainerDbClusterEngineDetails")
}

type OneOfCreateNetworkApiResponseData struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType2001 *import3.TaskReference `json:"-"`
  oneOfType400 *import4.ErrorResponse `json:"-"`
}

func NewOneOfCreateNetworkApiResponseData() *OneOfCreateNetworkApiResponseData {
  p := new(OneOfCreateNetworkApiResponseData)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfCreateNetworkApiResponseData) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfCreateNetworkApiResponseData is nil"))
  }
  switch v.(type) {
    case import3.TaskReference:
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(import3.TaskReference)}
      *p.oneOfType2001 = v.(import3.TaskReference)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2001.ObjectType_
    case import4.ErrorResponse:
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = v.(import4.ErrorResponse)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfCreateNetworkApiResponseData) GetValue() interface{} {
  if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
    return *p.oneOfType2001
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return *p.oneOfType400
  }
  return nil
}

func (p *OneOfCreateNetworkApiResponseData) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2001 := new(import3.TaskReference)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2001)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType2001.ObjectType_ != nil && "prism.v4.config.TaskReference" == *vOneOfType2001.ObjectType_ {
              if nil == p.oneOfType2001 {p.oneOfType2001 = new(import3.TaskReference)}
              *p.oneOfType2001 = *vOneOfType2001
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType2001.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType2001.ObjectType_
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType400 := new(import4.ErrorResponse)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
              if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
              *p.oneOfType400 = *vOneOfType400
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType400.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType400.ObjectType_
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType2001 := new(import3.TaskReference)
  if err := json.Unmarshal(b, vOneOfType2001); err == nil {
    if vOneOfType2001.ObjectType_ != nil && "prism.v4.config.TaskReference" == *vOneOfType2001.ObjectType_ {
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(import3.TaskReference)}
      *p.oneOfType2001 = *vOneOfType2001
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2001.ObjectType_
      return nil
    }
  }
  vOneOfType400 := new(import4.ErrorResponse)
  if err := json.Unmarshal(b, vOneOfType400); err == nil {
    if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = *vOneOfType400
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfCreateNetworkApiResponseData"))
}

func (p *OneOfCreateNetworkApiResponseData) MarshalJSON() ([]byte, error) {
  if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType2001)
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType400)
  }
  return nil, errors.New("No value to marshal for OneOfCreateNetworkApiResponseData")
}

type OneOfDeleteNetworkApiResponseData struct {
  Discriminator *string `json:"-"`
  ObjectType_ *string `json:"-"`
  oneOfType2001 *import3.TaskReference `json:"-"`
  oneOfType400 *import4.ErrorResponse `json:"-"`
}

func NewOneOfDeleteNetworkApiResponseData() *OneOfDeleteNetworkApiResponseData {
  p := new(OneOfDeleteNetworkApiResponseData)
  p.Discriminator = new(string)
  p.ObjectType_ = new(string)
  return p
}

func (p *OneOfDeleteNetworkApiResponseData) SetValue (v interface {}) error {
  if nil == p {
    return errors.New(fmt.Sprintf("OneOfDeleteNetworkApiResponseData is nil"))
  }
  switch v.(type) {
    case import3.TaskReference:
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(import3.TaskReference)}
      *p.oneOfType2001 = v.(import3.TaskReference)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2001.ObjectType_
    case import4.ErrorResponse:
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = v.(import4.ErrorResponse)
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
    default:
      return errors.New(fmt.Sprintf("%T(%v) is not expected type", v,v))
  }
  return nil
}

func (p *OneOfDeleteNetworkApiResponseData) GetValue() interface{} {
  if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
    return *p.oneOfType2001
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return *p.oneOfType400
  }
  return nil
}

func (p *OneOfDeleteNetworkApiResponseData) UnmarshalJSON(b []byte) error {

  // Try to handle nested structure like {"": {"value": {...}}}
  // This recursively unwraps {"field": {"value": {...}}} patterns for nested oneOf fields
  var rawMap map[string]interface{}
  if err := json.Unmarshal(b, &rawMap); err == nil {
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType2001 := new(import3.TaskReference)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType2001)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType2001.ObjectType_ != nil && "prism.v4.config.TaskReference" == *vOneOfType2001.ObjectType_ {
              if nil == p.oneOfType2001 {p.oneOfType2001 = new(import3.TaskReference)}
              *p.oneOfType2001 = *vOneOfType2001
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType2001.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType2001.ObjectType_
              return nil
            }
          }
        }
      }
    }
    // Check if this field name exists in the map (handles nested structure)
    if nestedMap, ok := rawMap["ObjectType_"].(map[string]interface{}); ok {
      // Check for "value" wrapper
      if valueData, ok := nestedMap["value"]; ok {
        valueJSON, marshalErr := json.Marshal(valueData)
        if marshalErr == nil {
          vOneOfType400 := new(import4.ErrorResponse)
          var unmarshalErr error
          // Unmarshal - if vField has oneOf fields, their UnmarshalJSON will handle nested patterns recursively
          unmarshalErr = json.Unmarshal(valueJSON, vOneOfType400)
          if unmarshalErr == nil {
            // For struct items, verify the ObjectType matches
            if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
              if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
              *p.oneOfType400 = *vOneOfType400
              if nil == p.Discriminator {p.Discriminator = new(string)}
              *p.Discriminator = *p.oneOfType400.ObjectType_
              if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
              *p.ObjectType_ = *p.oneOfType400.ObjectType_
              return nil
            }
          }
        }
      }
    }
  }

  // Fallback: try direct unmarshalling (for non-nested structures)
  vOneOfType2001 := new(import3.TaskReference)
  if err := json.Unmarshal(b, vOneOfType2001); err == nil {
    if vOneOfType2001.ObjectType_ != nil && "prism.v4.config.TaskReference" == *vOneOfType2001.ObjectType_ {
      if nil == p.oneOfType2001 {p.oneOfType2001 = new(import3.TaskReference)}
      *p.oneOfType2001 = *vOneOfType2001
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType2001.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType2001.ObjectType_
      return nil
    }
  }
  vOneOfType400 := new(import4.ErrorResponse)
  if err := json.Unmarshal(b, vOneOfType400); err == nil {
    if vOneOfType400.ObjectType_ != nil && "databasemgmt.v4.error.ErrorResponse" == *vOneOfType400.ObjectType_ {
      if nil == p.oneOfType400 {p.oneOfType400 = new(import4.ErrorResponse)}
      *p.oneOfType400 = *vOneOfType400
      if nil == p.Discriminator {p.Discriminator = new(string)}
      *p.Discriminator = *p.oneOfType400.ObjectType_
      if nil == p.ObjectType_ {p.ObjectType_ = new(string)}
      *p.ObjectType_ = *p.oneOfType400.ObjectType_
      return nil
    }
  }
  return errors.New(fmt.Sprintf("Unable to unmarshal for OneOfDeleteNetworkApiResponseData"))
}

func (p *OneOfDeleteNetworkApiResponseData) MarshalJSON() ([]byte, error) {
  if p.oneOfType2001 != nil && *p.oneOfType2001.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType2001)
  }
  if p.oneOfType400 != nil && *p.oneOfType400.ObjectType_ == *p.Discriminator {
    return json.Marshal(p.oneOfType400)
  }
  return nil, errors.New("No value to marshal for OneOfDeleteNetworkApiResponseData")
}


type FileDetail struct {
	Path *string `json:"-"`
	ObjectType_ *string `json:"-"`
}

func NewFileDetail() *FileDetail {
	p := new(FileDetail)
	p.ObjectType_ = new(string)
	*p.ObjectType_ = "FileDetail"

	return p
}

