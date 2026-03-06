package main

import (
	"encoding/json"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
)

type BluetoothStatus struct {
	Enabled bool   `json:"enabled"`
	Message string `json:"message"`
}

// getBluetoothStatus returns current Bluetooth state
func getBluetoothStatus() (bool, error) {
	switch runtime.GOOS {
	case "linux":
		out, err := exec.Command("rfkill", "list", "bluetooth").Output()
		if err != nil {
			// fallback: bluetoothctl
			out, err = exec.Command("bluetoothctl", "show").Output()
			if err != nil {
				return false, err
			}
			return strings.Contains(string(out), "PoweredOn: yes"), nil
		}
		return !strings.Contains(string(out), "Soft blocked: yes"), nil

	case "windows":
		script := `(Get-PnpDevice -Class Bluetooth | Where-Object {$_.Status -eq 'OK'}).Count -gt 0`
		out, err := exec.Command("powershell", "-Command", script).Output()
		if err != nil {
			return false, err
		}
		return strings.TrimSpace(string(out)) == "True", nil

	case "darwin":
		out, err := exec.Command("blueutil", "--power").Output()
		if err != nil {
			return false, err
		}
		return strings.TrimSpace(string(out)) == "1", nil

	default:
		return false, nil
	}
}

// setBluetoothState enables or disables Bluetooth
func setBluetoothState(enable bool) error {
	switch runtime.GOOS {
	case "linux":
		state := "block"
		if enable {
			state = "unblock"
		}
		return exec.Command("rfkill", state, "bluetooth").Run()

	case "windows":
		// Toggle via PowerShell (requires admin)
		action := "Disable"
		if enable {
			action = "Enable"
		}
		script := action + `-PnpDevice -InstanceId (Get-PnpDevice -Class Bluetooth | Select-Object -First 1).InstanceId -Confirm:$false`
		return exec.Command("powershell", "-Command", script).Run()

	case "darwin":
		state := "0"
		if enable {
			state = "1"
		}
		return exec.Command("blueutil", "--power", state).Run()

	default:
		return nil
	}
}

// bluetoothStatusHandler GET /bluetooth
func bluetoothStatusHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	enabled, err := getBluetoothStatus()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(BluetoothStatus{
			Enabled: false,
			Message: "Error reading Bluetooth status: " + err.Error(),
		})
		return
	}

	status := "disabled"
	if enabled {
		status = "enabled"
	}

	json.NewEncoder(w).Encode(BluetoothStatus{
		Enabled: enabled,
		Message: "Bluetooth is " + status,
	})
}

// bluetoothEnableHandler POST /bluetooth/enable
func bluetoothEnableHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if err := setBluetoothState(true); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(BluetoothStatus{
			Enabled: false,
			Message: "Failed to enable Bluetooth: " + err.Error(),
		})
		return
	}

	json.NewEncoder(w).Encode(BluetoothStatus{
		Enabled: true,
		Message: "Bluetooth enabled successfully",
	})
}

// bluetoothDisableHandler POST /bluetooth/disable
func bluetoothDisableHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if err := setBluetoothState(false); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(BluetoothStatus{
			Enabled: true,
			Message: "Failed to disable Bluetooth: " + err.Error(),
		})
		return
	}

	json.NewEncoder(w).Encode(BluetoothStatus{
		Enabled: false,
		Message: "Bluetooth disabled successfully",
	})
}

// bluetoothToggleHandler POST /bluetooth/toggle
func bluetoothToggleHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	current, err := getBluetoothStatus()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(BluetoothStatus{
			Message: "Failed to read Bluetooth status: " + err.Error(),
		})
		return
	}

	newState := !current
	if err := setBluetoothState(newState); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(BluetoothStatus{
			Enabled: current,
			Message: "Failed to toggle Bluetooth: " + err.Error(),
		})
		return
	}

	action := "disabled"
	if newState {
		action = "enabled"
	}

	json.NewEncoder(w).Encode(BluetoothStatus{
		Enabled: newState,
		Message: "Bluetooth " + action + " successfully",
	})
}