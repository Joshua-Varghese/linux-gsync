package rclone

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Call invokes an rclone rc command
func (d *Daemon) Call(method string, params map[string]interface{}) (map[string]interface{}, error) {
	url := fmt.Sprintf("http://127.0.0.1:%d/%s", d.Port, method)
	
	bodyData, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(bodyData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth(d.User, d.Password)

	resp, err := d.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("rclone rc error (%d): %s", resp.StatusCode, string(respBody))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, err
	}

	return result, nil
}

// Check if a remote exists
func (d *Daemon) HasRemote(name string) (bool, error) {
	res, err := d.Call("config/dump", nil)
	if err != nil {
		return false, err
	}
	
	_, exists := res[name]
	return exists, nil
}
