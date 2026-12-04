package cloudconnexa

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

var (
	// ErrDevicePostureNotFound is returned when no device posture policy has the requested name.
	ErrDevicePostureNotFound = errors.New("device posture not found")
)

// Conditions of a DevicePostureVersion.
const (
	VersionConditionGTE   = "GTE"
	VersionConditionLTE   = "LTE"
	VersionConditionEqual = "EQUAL"
)

// Conditions of a ProcessCheck: AND requires every process, OR (the API default) any of them.
const (
	ProcessConditionAnd = "AND"
	ProcessConditionOr  = "OR"
)

// Types of a DiskEncryption check.
const (
	DiskEncryptionFullDisk       = "FULL_DISK"
	DiskEncryptionSpecificVolume = "SPECIFIC_VOLUME"
)

// Predefined antivirus names. WindowsAntiviruses and MacOSAntiviruses list the ones each OS accepts.
const (
	AntivirusAvast             = "AVAST"
	AntivirusAVG               = "AVG"
	AntivirusAvira             = "AVIRA"
	AntivirusBitdefender       = "BITDEFENDER"
	AntivirusCrowdStrikeFalcon = "CROWDSTRIKE_FALCON"
	AntivirusCortexXDR         = "CORTEX_XDR"
	AntivirusESET              = "ESET"
	AntivirusMalwarebytes      = "MALWAREBYTES"
	AntivirusMcAfee            = "MCAFEE"
	AntivirusMicrosoftDefender = "MICROSOFT_DEFENDER"
	AntivirusNorton            = "NORTON"
	AntivirusSentinelOne       = "SENTINEL_ONE"
	AntivirusSophos            = "SOPHOS"
)

// Predefined Linux distribution IDs, as in the ID field of /etc/os-release.
// The API also accepts custom IDs of lowercase letters, digits, '.', '_' and '-', up to 64 characters.
const (
	LinuxDistributionUbuntu = "ubuntu"
	LinuxDistributionDebian = "debian"
	LinuxDistributionFedora = "fedora"
	LinuxDistributionRHEL   = "rhel"
)

// WindowsAntiviruses returns the predefined antivirus names accepted for Windows.
func WindowsAntiviruses() []string {
	return []string{
		AntivirusAvast, AntivirusAVG, AntivirusAvira, AntivirusBitdefender, AntivirusCrowdStrikeFalcon,
		AntivirusESET, AntivirusMalwarebytes, AntivirusMcAfee, AntivirusMicrosoftDefender, AntivirusNorton,
		AntivirusSentinelOne, AntivirusSophos, AntivirusCortexXDR,
	}
}

// MacOSAntiviruses returns the predefined antivirus names accepted for macOS.
func MacOSAntiviruses() []string {
	return []string{
		AntivirusAvast, AntivirusAVG, AntivirusAvira, AntivirusBitdefender, AntivirusCrowdStrikeFalcon,
		AntivirusESET, AntivirusMalwarebytes, AntivirusMcAfee, AntivirusNorton, AntivirusSentinelOne,
		AntivirusSophos,
	}
}

// DevicePosture represents a Device Posture policy.
// Fields match the API v1.2.6 DevicePostureRequest and DevicePostureResponse schemas.
// Update replaces the whole policy: a check left nil or empty is removed, and an omitted OS block is not allowed.
type DevicePosture struct {
	ID            string                `json:"id,omitempty"`
	Name          string                `json:"name"`
	Description   string                `json:"description,omitempty"`
	UserGroupsIDs []string              `json:"userGroupsIds"`
	Windows       *DevicePostureWindows `json:"windows,omitempty"`
	MacOS         *DevicePostureMacOS   `json:"macos,omitempty"`
	Linux         *DevicePostureLinux   `json:"linux,omitempty"`
	Android       *DevicePostureMobile  `json:"android,omitempty"`
	IOS           *DevicePostureMobile  `json:"ios,omitempty"`
}

// DevicePostureWindows holds the Windows checks. They apply only when Allowed is true.
type DevicePostureWindows struct {
	Allowed               bool                  `json:"allowed"`
	Version               *DevicePostureVersion `json:"version,omitempty"`
	Antiviruses           []string              `json:"antiviruses,omitempty"`
	CustomAntiviruses     []string              `json:"customAntiviruses,omitempty"`
	DiskEncryption        *DiskEncryption       `json:"diskEncryption,omitempty"`
	Certificate           string                `json:"certificate,omitempty"`
	OpenVPNConnectVersion *DevicePostureVersion `json:"openVpnConnectVersion,omitempty"`
}

// DevicePostureMacOS holds the macOS checks. They apply only when Allowed is true.
type DevicePostureMacOS struct {
	Allowed               bool                  `json:"allowed"`
	Version               *DevicePostureVersion `json:"version,omitempty"`
	Antiviruses           []string              `json:"antiviruses,omitempty"`
	DiskEncrypted         bool                  `json:"diskEncrypted"`
	Certificate           string                `json:"certificate,omitempty"`
	OpenVPNConnectVersion *DevicePostureVersion `json:"openVpnConnectVersion,omitempty"`
	Processes             *ProcessCheck         `json:"processes,omitempty"`
}

// DevicePostureLinux holds the Linux checks. They apply only when Allowed is true.
type DevicePostureLinux struct {
	Allowed       bool                  `json:"allowed"`
	KernelVersion *DevicePostureVersion `json:"kernelVersion,omitempty"`
	Distributions []LinuxDistribution   `json:"distributions,omitempty"`
}

// DevicePostureMobile holds the Android or iOS checks. They apply only when Allowed is true.
type DevicePostureMobile struct {
	Allowed               bool                  `json:"allowed"`
	Version               *DevicePostureVersion `json:"version,omitempty"`
	OpenVPNConnectVersion *DevicePostureVersion `json:"openVpnConnectVersion,omitempty"`
}

// DevicePostureVersion is a version requirement: Version in the form x, x.y or x.y.z, and a VersionCondition* value.
type DevicePostureVersion struct {
	Version   string `json:"version"`
	Condition string `json:"condition"`
}

// DiskEncryption is the Windows disk encryption check. Volume is used with DiskEncryptionSpecificVolume.
type DiskEncryption struct {
	Type   string `json:"type"`
	Volume string `json:"volume,omitempty"`
}

// ProcessCheck is the macOS check for running processes, by whole or partial path.
type ProcessCheck struct {
	Paths     []string `json:"paths"`
	Condition string   `json:"condition,omitempty"`
}

// LinuxDistribution is an allowed Linux distribution with an optional version requirement.
type LinuxDistribution struct {
	Name    string                `json:"name"`
	Version *DevicePostureVersion `json:"version,omitempty"`
}

// DevicePosturePageResponse represents a page of device posture policies.
type DevicePosturePageResponse struct {
	Content          []DevicePosture `json:"content"`
	NumberOfElements int             `json:"numberOfElements"`
	Page             int             `json:"page"`
	Size             int             `json:"size"`
	Success          bool            `json:"success"`
	TotalElements    int             `json:"totalElements"`
	TotalPages       int             `json:"totalPages"`
}

// DevicePosturesService provides methods for managing Device Posture policies.
type DevicePosturesService service

// GetByPage retrieves one page of device posture policies.
func (c *DevicePosturesService) GetByPage(page int, pageSize int) (DevicePosturePageResponse, error) {
	endpoint := fmt.Sprintf("%s/device-postures?page=%d&size=%d", c.client.GetV1Url(), page, pageSize)
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return DevicePosturePageResponse{}, err
	}

	body, err := c.client.DoRequest(req)
	if err != nil {
		return DevicePosturePageResponse{}, err
	}

	var response DevicePosturePageResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return DevicePosturePageResponse{}, err
	}
	return response, nil
}

// List retrieves all device posture policies by paginating through all pages.
func (c *DevicePosturesService) List() ([]DevicePosture, error) {
	var all []DevicePosture
	page := 0

	for {
		response, err := c.GetByPage(page, defaultPageSize)
		if err != nil {
			return nil, err
		}

		all = append(all, response.Content...)

		page++
		if page >= response.TotalPages {
			break
		}
	}
	return all, nil
}

// Get retrieves a device posture policy by its ID.
func (c *DevicePosturesService) Get(id string) (*DevicePosture, error) {
	if err := validateID(id); err != nil {
		return nil, err
	}
	endpoint := buildURL(c.client.GetV1Url(), "device-postures", id)
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	return c.do(req)
}

// GetByName retrieves a device posture policy by its name.
// Returns ErrDevicePostureNotFound if no policy has that name.
func (c *DevicePosturesService) GetByName(name string) (*DevicePosture, error) {
	items, err := c.List()
	if err != nil {
		return nil, err
	}

	for _, item := range items {
		if item.Name == name {
			return &item, nil
		}
	}
	return nil, ErrDevicePostureNotFound
}

// Create creates a device posture policy.
func (c *DevicePosturesService) Create(devicePosture *DevicePosture) (*DevicePosture, error) {
	payload, err := json.Marshal(devicePosture)
	if err != nil {
		return nil, err
	}

	endpoint := buildURL(c.client.GetV1Url(), "device-postures")
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewBuffer(payload))
	if err != nil {
		return nil, err
	}
	return c.do(req)
}

// Update replaces the device posture policy with the given ID.
func (c *DevicePosturesService) Update(id string, devicePosture *DevicePosture) (*DevicePosture, error) {
	if err := validateID(id); err != nil {
		return nil, err
	}
	payload, err := json.Marshal(devicePosture)
	if err != nil {
		return nil, err
	}

	endpoint := buildURL(c.client.GetV1Url(), "device-postures", id)
	req, err := http.NewRequest(http.MethodPut, endpoint, bytes.NewBuffer(payload))
	if err != nil {
		return nil, err
	}
	return c.do(req)
}

// Delete removes a device posture policy by its ID.
func (c *DevicePosturesService) Delete(id string) error {
	if err := validateID(id); err != nil {
		return err
	}
	endpoint := buildURL(c.client.GetV1Url(), "device-postures", id)
	req, err := http.NewRequest(http.MethodDelete, endpoint, nil)
	if err != nil {
		return err
	}

	_, err = c.client.DoRequest(req)
	return err
}

func (c *DevicePosturesService) do(req *http.Request) (*DevicePosture, error) {
	body, err := c.client.DoRequest(req)
	if err != nil {
		return nil, err
	}

	var devicePosture DevicePosture
	if err := json.Unmarshal(body, &devicePosture); err != nil {
		return nil, err
	}
	return &devicePosture, nil
}
