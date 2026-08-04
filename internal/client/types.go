package client

type ScaleToZeroConfiguration struct {
	Enabled                 bool  `json:"enabled"`
	InactivityPeriodMinutes int64 `json:"inactivityPeriodMinutes"`
}

type ProjectScaleToZeroConfiguration struct {
	BaseBranches  ScaleToZeroConfiguration `json:"baseBranches"`
	ChildBranches ScaleToZeroConfiguration `json:"childBranches"`
}

type CidrEntry struct {
	CIDR        string `json:"cidr"`
	Description string `json:"description,omitempty"`
}

type IPFilteringConfiguration struct {
	Enabled bool        `json:"enabled"`
	CIDR    []CidrEntry `json:"cidr"`
}

type ProjectConfiguration struct {
	ScaleToZero ProjectScaleToZeroConfiguration `json:"scaleToZero"`
	IPFiltering *IPFilteringConfiguration       `json:"ipFiltering,omitempty"`
}

type Project struct {
	ID            string               `json:"id"`
	Name          string               `json:"name"`
	CreatedAt     string               `json:"createdAt"`
	UpdatedAt     string               `json:"updatedAt"`
	Configuration ProjectConfiguration `json:"configuration"`
}

type ProjectWrite struct {
	Name          *string               `json:"name,omitempty"`
	Configuration *ProjectConfiguration `json:"configuration,omitempty"`
}

type ClusterConfiguration struct {
	Region                          string            `json:"region"`
	Storage                         *int64            `json:"storage,omitempty"`
	InstanceType                    string            `json:"instanceType"`
	Image                           string            `json:"image"`
	Replicas                        int64             `json:"replicas"`
	PostgresConfigurationParameters map[string]string `json:"postgresConfigurationParameters,omitempty"`
	PreloadLibraries                []string          `json:"preloadLibraries,omitempty"`
}

type BranchStatus struct {
	Status             string `json:"status"`
	StatusType         string `json:"statusType"`
	InstanceCount      int64  `json:"instanceCount"`
	InstanceReadyCount int64  `json:"instanceReadyCount"`
}

type Branch struct {
	ID             string                   `json:"id"`
	Name           string                   `json:"name"`
	Description    string                   `json:"description"`
	CreatedAt      string                   `json:"createdAt"`
	UpdatedAt      string                   `json:"updatedAt"`
	ParentID       *string                  `json:"parentID"`
	Region         string                   `json:"region"`
	Status         BranchStatus             `json:"status"`
	PublicAccess   bool                     `json:"publicAccess"`
	BackupsEnabled bool                     `json:"backupsEnabled"`
	ScaleToZero    ScaleToZeroConfiguration `json:"scaleToZero"`
	Configuration  ClusterConfiguration     `json:"configuration"`
}

type BranchCreationDetails struct {
	Name          string                    `json:"name"`
	Description   string                    `json:"description,omitempty"`
	Mode          string                    `json:"mode"`
	ParentID      *string                   `json:"parentID,omitempty"`
	Configuration *ClusterConfiguration     `json:"configuration,omitempty"`
	ScaleToZero   *ScaleToZeroConfiguration `json:"scaleToZero,omitempty"`
}

type BranchUpdateDetails struct {
	Name                            *string                   `json:"name,omitempty"`
	Description                     *string                   `json:"description,omitempty"`
	Replicas                        *int64                    `json:"replicas,omitempty"`
	Storage                         *int64                    `json:"storage,omitempty"`
	InstanceType                    *string                   `json:"instanceType,omitempty"`
	ScaleToZero                     *ScaleToZeroConfiguration `json:"scaleToZero,omitempty"`
	PostgresConfigurationParameters *map[string]string        `json:"postgresConfigurationParameters,omitempty"`
	PreloadLibraries                *[]string                 `json:"preloadLibraries,omitempty"`
	Image                           *string                   `json:"image,omitempty"`
}

type Organization struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type APIKey struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Preview      string   `json:"preview"`
	Scopes       []string `json:"scopes"`
	Projects     []string `json:"projects"`
	Branches     []string `json:"branches"`
	CreatedAt    string   `json:"created_at"`
	Expiry       *string  `json:"expiry"`
	LastUsed     *string  `json:"last_used"`
	Token        string   `json:"token,omitempty"`
	CreatedBy    *string  `json:"created_by"`
	CreatedByKey *string  `json:"created_by_key"`
}

type CreateAPIKeyRequest struct {
	Name     string   `json:"name"`
	Expiry   *string  `json:"expiry,omitempty"`
	Scopes   []string `json:"scopes,omitempty"`
	Projects []string `json:"projects,omitempty"`
	Branches []string `json:"branches,omitempty"`
}

type Region struct {
	ID             string  `json:"id"`
	PublicAccess   bool    `json:"publicAccess"`
	BackupsEnabled bool    `json:"backupsEnabled"`
	Provider       string  `json:"provider"`
	OrganizationID *string `json:"organizationId"`
}

type InstanceType struct {
	Name               string  `json:"name"`
	VCPUs              int64   `json:"vcpus"`
	RAM                int64   `json:"ram"`
	HourlyRate         float64 `json:"hourlyRate"`
	StorageMonthlyRate float64 `json:"storageMonthlyRate"`
	Region             string  `json:"region"`
}

type Image struct {
	Name         string   `json:"name"`
	MajorVersion string   `json:"majorVersion"`
	FullVersion  string   `json:"fullVersion"`
	Regions      []string `json:"region"`
}

type BranchCredentials struct {
	Username         string `json:"username"`
	Password         string `json:"password"`
	Hostname         string `json:"hostname"`
	Port             int64  `json:"port"`
	Database         string `json:"dbname"`
	ConnectionString string `json:"connectionString"`
}
