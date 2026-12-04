package hostclient

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/router-for-me/CLIProxyAPI/v8/sdk/pluginabi"
	"github.com/router-for-me/CLIProxyAPI/v8/sdk/pluginapi"
)

// CallFunc invokes a CPA host RPC callback method and returns its raw JSON envelope.
type CallFunc func(method string, request []byte) ([]byte, error)

// Client defines the host callbacks required by smooth-quota-cpa.
type Client interface {
	ListAuthFiles() ([]pluginapi.HostAuthFileEntry, error)
	GetAuthFile(authIndex string) (pluginapi.HostAuthGetResponse, error)
	HTTPDo(callbackID string, req pluginapi.HTTPRequest) (pluginapi.HTTPResponse, error)
	Log(callbackID, level, message string, fields map[string]any)
}

// RPCClient implements Client over CPA's C ABI host callback function pointer.
type RPCClient struct {
	call CallFunc
}

func NewRPCClient(call CallFunc) *RPCClient {
	return &RPCClient{call: call}
}

type hostEnvelope struct {
	OK     bool            `json:"ok"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func (c *RPCClient) invoke(method string, payload any, out any) error {
	if c == nil || c.call == nil {
		return fmt.Errorf("host callback bridge is unavailable")
	}
	var reqBytes []byte
	if payload != nil {
		var err error
		reqBytes, err = json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("encode %s request: %w", method, err)
		}
	}
	raw, err := c.call(method, reqBytes)
	if err != nil {
		return fmt.Errorf("host call %s failed: %w", method, err)
	}
	if len(raw) == 0 {
		return nil
	}
	var env hostEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return fmt.Errorf("decode %s envelope: %w", method, err)
	}
	if !env.OK {
		if env.Error != nil && env.Error.Message != "" {
			return fmt.Errorf("%s (%s)", env.Error.Message, env.Error.Code)
		}
		return fmt.Errorf("host call %s returned error", method)
	}
	if out != nil && len(env.Result) > 0 {
		if err := json.Unmarshal(env.Result, out); err != nil {
			return fmt.Errorf("decode %s result: %w", method, err)
		}
	}
	return nil
}

type hostAuthListResult struct {
	Files []pluginapi.HostAuthFileEntry `json:"files"`
}

func (c *RPCClient) ListAuthFiles() ([]pluginapi.HostAuthFileEntry, error) {
	var res hostAuthListResult
	if err := c.invoke(pluginabi.MethodHostAuthList, map[string]any{}, &res); err != nil {
		return nil, err
	}
	return res.Files, nil
}

func (c *RPCClient) GetAuthFile(authIndex string) (pluginapi.HostAuthGetResponse, error) {
	var res pluginapi.HostAuthGetResponse
	req := pluginapi.HostAuthGetRequest{AuthIndex: strings.TrimSpace(authIndex)}
	if err := c.invoke(pluginabi.MethodHostAuthGet, req, &res); err != nil {
		return res, err
	}
	return res, nil
}

type hostHTTPDoRequest struct {
	HostCallbackID string                `json:"host_callback_id,omitempty"`
	Request        pluginapi.HTTPRequest `json:"request"`
}

func (c *RPCClient) HTTPDo(callbackID string, req pluginapi.HTTPRequest) (pluginapi.HTTPResponse, error) {
	var res pluginapi.HTTPResponse
	payload := hostHTTPDoRequest{
		HostCallbackID: strings.TrimSpace(callbackID),
		Request:        req,
	}
	if err := c.invoke(pluginabi.MethodHostHTTPDo, payload, &res); err != nil {
		return res, err
	}
	return res, nil
}

type hostLogRequest struct {
	HostCallbackID string         `json:"host_callback_id,omitempty"`
	Level          string         `json:"level,omitempty"`
	Message        string         `json:"message,omitempty"`
	Fields         map[string]any `json:"fields,omitempty"`
}

func (c *RPCClient) Log(callbackID, level, message string, fields map[string]any) {
	if c == nil || c.call == nil {
		return
	}
	_ = c.invoke(pluginabi.MethodHostLog, hostLogRequest{
		HostCallbackID: strings.TrimSpace(callbackID),
		Level:          level,
		Message:        message,
		Fields:         fields,
	}, nil)
}

// IsCodexAuth reports whether a CPA host auth entry belongs to the Codex provider.
func IsCodexAuth(entry pluginapi.HostAuthFileEntry) bool {
	return strings.EqualFold(strings.TrimSpace(entry.Provider), "codex") ||
		strings.EqualFold(strings.TrimSpace(entry.Type), "codex")
}

// CanonicalAccountID returns the stable key used by smooth-quota-cpa to correlate
// HostAuthFileEntry, SchedulerAuthCandidate, and UsageRecord.
func CanonicalAccountID(entry pluginapi.HostAuthFileEntry) string {
	if id := strings.TrimSpace(entry.ID); id != "" {
		return id
	}
	if name := strings.TrimSpace(entry.Name); name != "" {
		return name
	}
	return strings.TrimSpace(entry.AuthIndex)
}
