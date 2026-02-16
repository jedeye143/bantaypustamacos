package device

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"siteblocker/api"
)

type DeviceInfoDto struct {
	DeviceId     string `json:"deviceId"`
	DeviceModel  string `json:"deviceModel"`
	Manufacturer string `json:"manufacturer"`
	Platform     string `json:"platform"`
	OSVersion    string `json:"osVersion"`
	DeviceName   string `json:"deviceName"`
	Idiom        string `json:"idiom"`
	IsEmulator   bool   `json:"isEmulator"`
	AppVersion   string `json:"appVersion"`
}

type DeviceLimitResult struct {
	CanAddDevice   bool   `json:"canAddDevice"`
	Message        string `json:"message"`
	CurrentDevices int    `json:"currentDevices"`
	MaxDevices     int    `json:"maxDevices"`
	PlanType       string `json:"planType"`
}

type ListDevicesResult struct {
	Devices     []DeviceInfoDto `json:"devices"`
	CurrentDevices int             `json:"currentDevices"`
	MaxDevices     int             `json:"maxDevices"`
	PlanType       string          `json:"planType"`
	CanAddMore     bool            `json:"canAddMore"`
}

// AddDevice registers the current device with the API
func AddDevice(token, deviceId, currentVersion string) error {
	hostname, _ := os.Hostname()
	
	deviceDto := DeviceInfoDto{
		DeviceId:     deviceId,
		DeviceModel:  runtime.GOOS + " PC",
		Manufacturer: "Unknown", // Hard to get reliably cross-platform without cgo
		Platform:     runtime.GOOS,
		OSVersion:    runtime.GOARCH,
		DeviceName:   hostname,
		Idiom:        "Desktop",
		IsEmulator:   false,
		AppVersion:   currentVersion,
	}

	payload, _ := json.Marshal(deviceDto)
	url := api.ApiBaseUrl + "/api/device/add-device-mobile"

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(payload))
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to add device: %s", string(body))
	}

	return nil
}

// CheckDeviceLimit checks if the user can add more devices or if limit reached
func CheckDeviceLimit(token string) (*DeviceLimitResult, error) {
	url := api.ApiBaseUrl + "/api/device/check-device-limit"
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status: %s", resp.Status)
	}

	var result DeviceLimitResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// IsDeviceRegistered checks if current device ID is in the user's list
func IsDeviceRegistered(token, deviceId string) (bool, error) {
	url := api.ApiBaseUrl + "/api/device/list-devices"
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return false, err
	}

	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("status: %s", resp.Status)
	}

	var result ListDevicesResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return false, err
	}

	for _, d := range result.Devices {
		if d.DeviceId == deviceId {
			return true, nil
		}
	}

	return false, nil
}

type SubscriptionStatusResponse struct {
	HasActiveSubscription bool   `json:"hasActiveSubscription"`
	ExpiryDate            string `json:"expiryDate"`
	PlanType              string `json:"planType"`
}

// CheckSubscription checks if the user's subscription is active
func CheckSubscription(token, userId string) (*SubscriptionStatusResponse, error) {
	url := fmt.Sprintf("%s/api/Payment/check-subscription-status?userId=%s", api.ApiBaseUrl, userId)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status: %s", resp.Status)
	}

	var result SubscriptionStatusResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

