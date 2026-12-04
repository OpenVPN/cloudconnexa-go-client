package cloudconnexa

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"golang.org/x/time/rate"
)

const fullDevicePostureJSON = `{
  "id": "dp-1",
  "name": "Corporate devices",
  "description": "every check on every OS",
  "userGroupsIds": ["group-1", "group-2"],
  "windows": {
    "allowed": true,
    "version": {"version": "10.0.19045", "condition": "GTE"},
    "antiviruses": ["MICROSOFT_DEFENDER", "CROWDSTRIKE_FALCON"],
    "customAntiviruses": ["Trend Micro Security"],
    "diskEncryption": {"type": "SPECIFIC_VOLUME", "volume": "C"},
    "certificate": "-----BEGIN CERTIFICATE-----",
    "openVpnConnectVersion": {"version": "3.5.0", "condition": "GTE"}
  },
  "macos": {
    "allowed": true,
    "version": {"version": "14.0", "condition": "GTE"},
    "antiviruses": ["SENTINEL_ONE"],
    "diskEncrypted": true,
    "certificate": "-----BEGIN CERTIFICATE-----",
    "openVpnConnectVersion": {"version": "3.6.1", "condition": "EQUAL"},
    "processes": {"paths": ["/Applications/CrowdStrike Falcon.app", "falcond"], "condition": "AND"}
  },
  "linux": {
    "allowed": true,
    "kernelVersion": {"version": "6.8.0", "condition": "GTE"},
    "distributions": [
      {"name": "ubuntu", "version": {"version": "24.04", "condition": "GTE"}},
      {"name": "arch"}
    ]
  },
  "android": {
    "allowed": true,
    "version": {"version": "13", "condition": "GTE"},
    "openVpnConnectVersion": {"version": "3.4", "condition": "LTE"}
  },
  "ios": {
    "allowed": false
  }
}`

func createTestDevicePosturesClient(server *httptest.Server) *Client {
	client := &Client{
		client:            server.Client(),
		BaseURL:           server.URL,
		Token:             "test-token",
		ReadRateLimiter:   rate.NewLimiter(rate.Every(1), 5),
		UpdateRateLimiter: rate.NewLimiter(rate.Every(1), 5),
	}
	client.DevicePostures = (*DevicePosturesService)(&service{client: client})
	return client
}

func fullDevicePosture(t *testing.T) DevicePosture {
	t.Helper()
	var dp DevicePosture
	if err := json.Unmarshal([]byte(fullDevicePostureJSON), &dp); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}
	return dp
}

func jsonEqual(t *testing.T, a, b []byte) bool {
	t.Helper()
	var x, y any
	if err := json.Unmarshal(a, &x); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}
	if err := json.Unmarshal(b, &y); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}
	return reflect.DeepEqual(x, y)
}

func TestDevicePosture_FullRoundTrip(t *testing.T) {
	dp := fullDevicePosture(t)

	if dp.Windows.DiskEncryption.Type != DiskEncryptionSpecificVolume || dp.Windows.DiskEncryption.Volume != "C" {
		t.Errorf("Unexpected windows disk encryption: %+v", dp.Windows.DiskEncryption)
	}
	if dp.MacOS.Processes.Condition != ProcessConditionAnd || len(dp.MacOS.Processes.Paths) != 2 {
		t.Errorf("Unexpected macos processes: %+v", dp.MacOS.Processes)
	}
	if dp.Linux.Distributions[1].Version != nil {
		t.Errorf("Expected no version for distribution without one, got %+v", dp.Linux.Distributions[1].Version)
	}
	if dp.Android.OpenVPNConnectVersion.Condition != VersionConditionLTE {
		t.Errorf("Unexpected android connect version: %+v", dp.Android.OpenVPNConnectVersion)
	}

	encoded, err := json.Marshal(dp)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}
	if !jsonEqual(t, encoded, []byte(fullDevicePostureJSON)) {
		t.Errorf("Round trip changed the policy:\n got %s\nwant %s", encoded, fullDevicePostureJSON)
	}
}

func TestDevicePosture_UnsetChecksOmitted(t *testing.T) {
	dp := DevicePosture{
		Name:    "Minimal",
		Windows: &DevicePostureWindows{},
		MacOS:   &DevicePostureMacOS{Allowed: true},
		Linux:   &DevicePostureLinux{Allowed: true},
		Android: &DevicePostureMobile{Allowed: true},
	}
	encoded, err := json.Marshal(dp)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}
	want := `{
	  "name": "Minimal",
	  "userGroupsIds": null,
	  "windows": {"allowed": false},
	  "macos": {"allowed": true, "diskEncrypted": false},
	  "linux": {"allowed": true},
	  "android": {"allowed": true}
	}`
	if !jsonEqual(t, encoded, []byte(want)) {
		t.Errorf("Unexpected JSON:\n got %s\nwant %s", encoded, want)
	}
}

func TestDevicePosture_NullUserGroups(t *testing.T) {
	var dp DevicePosture
	if err := json.Unmarshal([]byte(`{"id":"dp-1","name":"Portal","userGroupsIds":null,"windows":{"allowed":false}}`), &dp); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}
	if dp.UserGroupsIDs != nil {
		t.Errorf("Expected nil user groups, got %v", dp.UserGroupsIDs)
	}
	if dp.Windows == nil || dp.Windows.Allowed {
		t.Errorf("Expected windows block with allowed=false, got %+v", dp.Windows)
	}
}

func TestDevicePostureAntiviruses(t *testing.T) {
	windows := WindowsAntiviruses()
	macos := MacOSAntiviruses()
	if len(windows) != 13 || len(macos) != 11 {
		t.Errorf("Expected 13 Windows and 11 macOS antiviruses, got %d and %d", len(windows), len(macos))
	}
	for _, av := range macos {
		found := false
		for _, w := range windows {
			found = found || w == av
		}
		if !found {
			t.Errorf("macOS antivirus %s missing on Windows", av)
		}
	}
	windows[0] = "changed"
	if WindowsAntiviruses()[0] != AntivirusAvast {
		t.Error("Expected a fresh slice on every call")
	}
}

func TestDevicePosturesService_Get(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("Expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/api/v1/device-postures/dp-1" {
			t.Errorf("Unexpected path %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(fullDevicePostureJSON))
	}))
	defer server.Close()

	dp, err := createTestDevicePosturesClient(server).DevicePostures.Get("dp-1")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if want := fullDevicePosture(t); !reflect.DeepEqual(*dp, want) {
		t.Errorf("Unexpected device posture:\n got %+v\nwant %+v", *dp, want)
	}
}

func TestDevicePosturesService_EmptyID(t *testing.T) {
	client := &Client{}
	client.DevicePostures = (*DevicePosturesService)(&service{client: client})

	if _, err := client.DevicePostures.Get(""); !errors.Is(err, ErrEmptyID) {
		t.Errorf("Get: expected ErrEmptyID, got %v", err)
	}
	if _, err := client.DevicePostures.Update("", &DevicePosture{}); !errors.Is(err, ErrEmptyID) {
		t.Errorf("Update: expected ErrEmptyID, got %v", err)
	}
	if err := client.DevicePostures.Delete(""); !errors.Is(err, ErrEmptyID) {
		t.Errorf("Delete: expected ErrEmptyID, got %v", err)
	}
}

func TestDevicePosturesService_CreateAndUpdate(t *testing.T) {
	for _, tc := range []struct {
		name   string
		method string
		path   string
		call   func(*Client, *DevicePosture) (*DevicePosture, error)
	}{
		{"create", http.MethodPost, "/api/v1/device-postures", func(c *Client, dp *DevicePosture) (*DevicePosture, error) {
			return c.DevicePostures.Create(dp)
		}},
		{"update", http.MethodPut, "/api/v1/device-postures/dp-1", func(c *Client, dp *DevicePosture) (*DevicePosture, error) {
			return c.DevicePostures.Update("dp-1", dp)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != tc.method {
					t.Errorf("Expected %s, got %s", tc.method, r.Method)
				}
				if r.URL.Path != tc.path {
					t.Errorf("Unexpected path %s", r.URL.Path)
				}
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Fatalf("Read body failed: %v", err)
				}
				if !jsonEqual(t, body, []byte(fullDevicePostureJSON)) {
					t.Errorf("Unexpected request body: %s", body)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write(body)
			}))
			defer server.Close()

			in := fullDevicePosture(t)
			out, err := tc.call(createTestDevicePosturesClient(server), &in)
			if err != nil {
				t.Fatalf("Expected no error, got %v", err)
			}
			if !reflect.DeepEqual(*out, in) {
				t.Errorf("Unexpected response:\n got %+v\nwant %+v", *out, in)
			}
		})
	}
}

func TestDevicePosturesService_Delete(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("Expected DELETE, got %s", r.Method)
		}
		if r.URL.Path != "/api/v1/device-postures/dp-1" {
			t.Errorf("Unexpected path %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	if err := createTestDevicePosturesClient(server).DevicePostures.Delete("dp-1"); err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}

func TestDevicePosturesService_ListAndGetByName(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/device-postures" {
			t.Errorf("Unexpected path %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("size"); got != "100" {
			t.Errorf("Expected size=100, got %s", got)
		}
		page := r.URL.Query().Get("page")
		resp := DevicePosturePageResponse{TotalPages: 2, Size: 100}
		switch page {
		case "0":
			resp.Content = []DevicePosture{{ID: "dp-1", Name: "first"}}
		case "1":
			resp.Page = 1
			resp.Content = []DevicePosture{{ID: "dp-2", Name: "second"}}
		default:
			t.Errorf("Unexpected page %s", page)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()
	client := createTestDevicePosturesClient(server)

	all, err := client.DevicePostures.List()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(all) != 2 || all[0].ID != "dp-1" || all[1].ID != "dp-2" {
		t.Errorf("Unexpected list: %+v", all)
	}

	dp, err := client.DevicePostures.GetByName("second")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if dp.ID != "dp-2" {
		t.Errorf("Expected dp-2, got %s", dp.ID)
	}

	if _, err := client.DevicePostures.GetByName("missing"); !errors.Is(err, ErrDevicePostureNotFound) {
		t.Errorf("Expected ErrDevicePostureNotFound, got %v", err)
	}
}
