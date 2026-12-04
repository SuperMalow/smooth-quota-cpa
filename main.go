package main

/*
#include <stdint.h>
#include <stdlib.h>

typedef struct {
	void* ptr;
	size_t len;
} cliproxy_buffer;

typedef int (*cliproxy_host_call_fn)(void*, const char*, const uint8_t*, size_t, cliproxy_buffer*);
typedef void (*cliproxy_host_free_fn)(void*, size_t);

typedef struct {
	uint32_t abi_version;
	void* host_ctx;
	cliproxy_host_call_fn call;
	cliproxy_host_free_fn free_buffer;
} cliproxy_host_api;

typedef int (*cliproxy_plugin_call_fn)(char*, uint8_t*, size_t, cliproxy_buffer*);
typedef void (*cliproxy_plugin_free_fn)(void*, size_t);
typedef void (*cliproxy_plugin_shutdown_fn)(void);

typedef struct {
	uint32_t abi_version;
	cliproxy_plugin_call_fn call;
	cliproxy_plugin_free_fn free_buffer;
	cliproxy_plugin_shutdown_fn shutdown;
} cliproxy_plugin_api;

extern int cliproxyPluginCall(char*, uint8_t*, size_t, cliproxy_buffer*);
extern void cliproxyPluginFree(void*, size_t);
extern void cliproxyPluginShutdown(void);

static const cliproxy_host_api* stored_host = NULL;

static void store_host_api(const cliproxy_host_api* host) {
	stored_host = host;
}

static int call_host_api(const char* method, const uint8_t* request, size_t request_len, cliproxy_buffer* response) {
	if (stored_host == NULL || stored_host->call == NULL) {
		return 1;
	}
	return stored_host->call(stored_host->host_ctx, method, request, request_len, response);
}

static void free_host_buffer(void* ptr, size_t len) {
	if (stored_host != NULL && stored_host->free_buffer != NULL && ptr != NULL) {
		stored_host->free_buffer(ptr, len);
	}
}
*/
import "C"

import (
	"fmt"
	"sync"
	"unsafe"

	"github.com/SuperMalow/smooth-quota-cpa/internal/hostclient"
	"github.com/SuperMalow/smooth-quota-cpa/internal/plugin"
	"github.com/router-for-me/CLIProxyAPI/v8/sdk/pluginabi"
)

// Version is overridden at build time via -ldflags "-X main.Version=x.y.z".
var Version = "0.1.0"

var (
	rtMu    sync.RWMutex
	runtime *plugin.Runtime
)

func main() {}

func getRuntime() *plugin.Runtime {
	rtMu.RLock()
	rt := runtime
	rtMu.RUnlock()
	if rt != nil {
		return rt
	}
	rtMu.Lock()
	defer rtMu.Unlock()
	if runtime == nil {
		runtime = plugin.NewRuntime(Version, hostclient.NewRPCClient(invokeHostCallback))
	}
	return runtime
}

func invokeHostCallback(method string, request []byte) ([]byte, error) {
	cMethod := C.CString(method)
	defer C.free(unsafe.Pointer(cMethod))

	var reqPtr *C.uint8_t
	var reqLen C.size_t
	if len(request) > 0 {
		reqPtr = (*C.uint8_t)(unsafe.Pointer(&request[0]))
		reqLen = C.size_t(len(request))
	}

	var resp C.cliproxy_buffer
	rc := C.call_host_api(cMethod, reqPtr, reqLen, &resp)
	if resp.ptr != nil {
		defer C.free_host_buffer(resp.ptr, resp.len)
	}
	if rc != 0 {
		return nil, fmt.Errorf("host callback %s returned status %d", method, int(rc))
	}
	if resp.ptr == nil || resp.len == 0 {
		return nil, nil
	}
	return C.GoBytes(resp.ptr, C.int(resp.len)), nil
}

//export cliproxy_plugin_init
func cliproxy_plugin_init(host *C.cliproxy_host_api, out *C.cliproxy_plugin_api) C.int {
	if out == nil {
		return 1
	}
	C.store_host_api(host)
	rtMu.Lock()
	runtime = plugin.NewRuntime(Version, hostclient.NewRPCClient(invokeHostCallback))
	rtMu.Unlock()

	out.abi_version = C.uint32_t(pluginabi.ABIVersion)
	out.call = C.cliproxy_plugin_call_fn(C.cliproxyPluginCall)
	out.free_buffer = C.cliproxy_plugin_free_fn(C.cliproxyPluginFree)
	out.shutdown = C.cliproxy_plugin_shutdown_fn(C.cliproxyPluginShutdown)
	return 0
}

//export cliproxyPluginCall
func cliproxyPluginCall(method *C.char, request *C.uint8_t, requestLen C.size_t, response *C.cliproxy_buffer) C.int {
	if response != nil {
		response.ptr = nil
		response.len = 0
	}
	if method == nil {
		writeCResponse(response, plugin.ErrorEnvelope("invalid_method", "method is required"))
		return 1
	}
	var reqBytes []byte
	if request != nil && requestLen > 0 {
		reqBytes = C.GoBytes(unsafe.Pointer(request), C.int(requestLen))
	}
	raw, err := getRuntime().HandleMethod(C.GoString(method), reqBytes)
	if err != nil {
		writeCResponse(response, plugin.ErrorEnvelope("plugin_error", err.Error()))
		return 1
	}
	writeCResponse(response, raw)
	return 0
}

//export cliproxyPluginFree
func cliproxyPluginFree(ptr unsafe.Pointer, _ C.size_t) {
	if ptr != nil {
		C.free(ptr)
	}
}

//export cliproxyPluginShutdown
func cliproxyPluginShutdown() {
	rtMu.RLock()
	rt := runtime
	rtMu.RUnlock()
	if rt != nil {
		rt.Shutdown()
	}
}

func writeCResponse(out *C.cliproxy_buffer, raw []byte) {
	if out == nil || len(raw) == 0 {
		return
	}
	out.ptr = C.CBytes(raw)
	out.len = C.size_t(len(raw))
}
