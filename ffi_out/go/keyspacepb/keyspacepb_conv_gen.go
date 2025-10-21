//go:build kvffi_gen
// +build kvffi_gen

package keyspacepb

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"
	pdpbffi "github.com/pingcap/kvproto/ffi_out/go/pdpb"
	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
	keyspacepbproto "github.com/pingcap/kvproto/pkg/keyspacepb"
)

func NewReprGetAllKeyspacesRequestGenerated(arena *runtime.Arena, src *keyspacepbproto.GetAllKeyspacesRequest) *GetAllKeyspacesRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetAllKeyspacesRequest)(arena.AllocZero(uintptr(C.sizeof_keyspacepb_GetAllKeyspacesRequest)))
	IntoReprGetAllKeyspacesRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetAllKeyspacesRequestGenerated(arena *runtime.Arena, dst *GetAllKeyspacesRequest, src *keyspacepbproto.GetAllKeyspacesRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = (*C.pdpb_RequestHeader)(unsafe.Pointer(pdpbffi.NewReprRequestHeaderGenerated(arena, value)))
	} else {
		dst.header = nil
	}
	dst.start_id = C.uint32_t(src.GetStartId())
	dst.limit = C.uint32_t(src.GetLimit())
}

func FromReprGetAllKeyspacesRequestGenerated(src *GetAllKeyspacesRequest) *keyspacepbproto.GetAllKeyspacesRequest {
	if src == nil {
		return nil
	}
	out := &keyspacepbproto.GetAllKeyspacesRequest{}
	if src.header != nil {
		out.Header = pdpbffi.FromReprRequestHeaderGenerated((*pdpbffi.RequestHeader)(unsafe.Pointer(src.header)))
	}
	out.StartId = uint32(src.start_id)
	out.Limit = uint32(src.limit)
	return out
}

func NewReprGetAllKeyspacesResponseGenerated(arena *runtime.Arena, src *keyspacepbproto.GetAllKeyspacesResponse) *GetAllKeyspacesResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetAllKeyspacesResponse)(arena.AllocZero(uintptr(C.sizeof_keyspacepb_GetAllKeyspacesResponse)))
	IntoReprGetAllKeyspacesResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetAllKeyspacesResponseGenerated(arena *runtime.Arena, dst *GetAllKeyspacesResponse, src *keyspacepbproto.GetAllKeyspacesResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = (*C.pdpb_ResponseHeader)(unsafe.Pointer(pdpbffi.NewReprResponseHeaderGenerated(arena, value)))
	} else {
		dst.header = nil
	}
	if values := src.GetKeyspaces(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*KeyspaceMeta)(nil)))
		array := unsafe.Slice((**KeyspaceMeta)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprKeyspaceMetaGenerated(arena, value)
		}
		dst.keyspaces.data = (**KeyspaceMeta)(ptr)
		dst.keyspaces.len = C.size_t(len(values))
		dst.keyspaces.cap = C.size_t(len(values))
	}
}

func FromReprGetAllKeyspacesResponseGenerated(src *GetAllKeyspacesResponse) *keyspacepbproto.GetAllKeyspacesResponse {
	if src == nil {
		return nil
	}
	out := &keyspacepbproto.GetAllKeyspacesResponse{}
	if src.header != nil {
		out.Header = pdpbffi.FromReprResponseHeaderGenerated((*pdpbffi.ResponseHeader)(unsafe.Pointer(src.header)))
	}
	if src.keyspaces.data != nil && src.keyspaces.len > 0 {
		length := int(src.keyspaces.len)
		ptrs := unsafe.Slice((**KeyspaceMeta)(unsafe.Pointer(src.keyspaces.data)), length)
		out.Keyspaces = make([]*keyspacepbproto.KeyspaceMeta, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Keyspaces = append(out.Keyspaces, FromReprKeyspaceMetaGenerated(ptr))
		}
	}
	return out
}

func NewReprKeyspaceMetaGenerated(arena *runtime.Arena, src *keyspacepbproto.KeyspaceMeta) *KeyspaceMeta {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*KeyspaceMeta)(arena.AllocZero(uintptr(C.sizeof_keyspacepb_KeyspaceMeta)))
	IntoReprKeyspaceMetaGenerated(arena, ptr, src)
	return ptr
}

func IntoReprKeyspaceMetaGenerated(arena *runtime.Arena, dst *KeyspaceMeta, src *keyspacepbproto.KeyspaceMeta) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.id = C.uint32_t(src.GetId())
	if data, length := arena.AllocString(src.GetName()); length > 0 {
		dst.name.data = (*C.char)(data)
		dst.name.len = C.size_t(length)
	}
	dst.state = C.int32_t(int32(src.GetState()))
	dst.created_at = C.int64_t(src.GetCreatedAt())
	dst.state_changed_at = C.int64_t(src.GetStateChangedAt())
	if values := src.GetConfig(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*KeyspaceMeta_ConfigEntry)(nil)))
		array := unsafe.Slice((**KeyspaceMeta_ConfigEntry)(ptr), len(values))
		idx := 0
		for key, value := range values {
			entry := (*KeyspaceMeta_ConfigEntry)(arena.AllocZero(uintptr(C.sizeof_keyspacepb_KeyspaceMeta_ConfigEntry)))
			if data, length := arena.AllocString(key); length > 0 {
				entry.key.data = (*C.char)(data)
				entry.key.len = C.size_t(length)
			} else {
				entry.key.data = nil
				entry.key.len = 0
			}
			if data, length := arena.AllocString(value); length > 0 {
				entry.value.data = (*C.char)(data)
				entry.value.len = C.size_t(length)
			} else {
				entry.value.data = nil
				entry.value.len = 0
			}
			array[idx] = entry
			idx++
		}
		dst.config.data = (**KeyspaceMeta_ConfigEntry)(ptr)
		dst.config.len = C.size_t(len(values))
		dst.config.cap = C.size_t(len(values))
	}
}

func FromReprKeyspaceMetaGenerated(src *KeyspaceMeta) *keyspacepbproto.KeyspaceMeta {
	if src == nil {
		return nil
	}
	out := &keyspacepbproto.KeyspaceMeta{}
	out.Id = uint32(src.id)
	out.Name = runtime.StringFrom(unsafe.Pointer(src.name.data), int(src.name.len))
	out.State = keyspacepbproto.KeyspaceState(int32(src.state))
	out.CreatedAt = int64(src.created_at)
	out.StateChangedAt = int64(src.state_changed_at)
	if src.config.data != nil && src.config.len > 0 {
		length := int(src.config.len)
		ptrs := unsafe.Slice((**KeyspaceMeta_ConfigEntry)(unsafe.Pointer(src.config.data)), length)
		m := make(map[string]string, length)
		for _, entry := range ptrs {
			if entry == nil {
				continue
			}
			key := runtime.StringFrom(unsafe.Pointer(entry.key.data), int(entry.key.len))
			value := runtime.StringFrom(unsafe.Pointer(entry.value.data), int(entry.value.len))
			m[key] = value
		}
		out.Config = m
	}
	return out
}

func NewReprLoadKeyspaceRequestGenerated(arena *runtime.Arena, src *keyspacepbproto.LoadKeyspaceRequest) *LoadKeyspaceRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*LoadKeyspaceRequest)(arena.AllocZero(uintptr(C.sizeof_keyspacepb_LoadKeyspaceRequest)))
	IntoReprLoadKeyspaceRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprLoadKeyspaceRequestGenerated(arena *runtime.Arena, dst *LoadKeyspaceRequest, src *keyspacepbproto.LoadKeyspaceRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = (*C.pdpb_RequestHeader)(unsafe.Pointer(pdpbffi.NewReprRequestHeaderGenerated(arena, value)))
	} else {
		dst.header = nil
	}
	if data, length := arena.AllocString(src.GetName()); length > 0 {
		dst.name.data = (*C.char)(data)
		dst.name.len = C.size_t(length)
	}
}

func FromReprLoadKeyspaceRequestGenerated(src *LoadKeyspaceRequest) *keyspacepbproto.LoadKeyspaceRequest {
	if src == nil {
		return nil
	}
	out := &keyspacepbproto.LoadKeyspaceRequest{}
	if src.header != nil {
		out.Header = pdpbffi.FromReprRequestHeaderGenerated((*pdpbffi.RequestHeader)(unsafe.Pointer(src.header)))
	}
	out.Name = runtime.StringFrom(unsafe.Pointer(src.name.data), int(src.name.len))
	return out
}

func NewReprLoadKeyspaceResponseGenerated(arena *runtime.Arena, src *keyspacepbproto.LoadKeyspaceResponse) *LoadKeyspaceResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*LoadKeyspaceResponse)(arena.AllocZero(uintptr(C.sizeof_keyspacepb_LoadKeyspaceResponse)))
	IntoReprLoadKeyspaceResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprLoadKeyspaceResponseGenerated(arena *runtime.Arena, dst *LoadKeyspaceResponse, src *keyspacepbproto.LoadKeyspaceResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = (*C.pdpb_ResponseHeader)(unsafe.Pointer(pdpbffi.NewReprResponseHeaderGenerated(arena, value)))
	} else {
		dst.header = nil
	}
	if value := src.GetKeyspace(); value != nil {
		dst.keyspace = NewReprKeyspaceMetaGenerated(arena, value)
	} else {
		dst.keyspace = nil
	}
}

func FromReprLoadKeyspaceResponseGenerated(src *LoadKeyspaceResponse) *keyspacepbproto.LoadKeyspaceResponse {
	if src == nil {
		return nil
	}
	out := &keyspacepbproto.LoadKeyspaceResponse{}
	if src.header != nil {
		out.Header = pdpbffi.FromReprResponseHeaderGenerated((*pdpbffi.ResponseHeader)(unsafe.Pointer(src.header)))
	}
	if src.keyspace != nil {
		out.Keyspace = FromReprKeyspaceMetaGenerated(src.keyspace)
	}
	return out
}

func NewReprUpdateKeyspaceStateRequestGenerated(arena *runtime.Arena, src *keyspacepbproto.UpdateKeyspaceStateRequest) *UpdateKeyspaceStateRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*UpdateKeyspaceStateRequest)(arena.AllocZero(uintptr(C.sizeof_keyspacepb_UpdateKeyspaceStateRequest)))
	IntoReprUpdateKeyspaceStateRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprUpdateKeyspaceStateRequestGenerated(arena *runtime.Arena, dst *UpdateKeyspaceStateRequest, src *keyspacepbproto.UpdateKeyspaceStateRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = (*C.pdpb_RequestHeader)(unsafe.Pointer(pdpbffi.NewReprRequestHeaderGenerated(arena, value)))
	} else {
		dst.header = nil
	}
	dst.id = C.uint32_t(src.GetId())
	dst.state = C.int32_t(int32(src.GetState()))
}

func FromReprUpdateKeyspaceStateRequestGenerated(src *UpdateKeyspaceStateRequest) *keyspacepbproto.UpdateKeyspaceStateRequest {
	if src == nil {
		return nil
	}
	out := &keyspacepbproto.UpdateKeyspaceStateRequest{}
	if src.header != nil {
		out.Header = pdpbffi.FromReprRequestHeaderGenerated((*pdpbffi.RequestHeader)(unsafe.Pointer(src.header)))
	}
	out.Id = uint32(src.id)
	out.State = keyspacepbproto.KeyspaceState(int32(src.state))
	return out
}

func NewReprUpdateKeyspaceStateResponseGenerated(arena *runtime.Arena, src *keyspacepbproto.UpdateKeyspaceStateResponse) *UpdateKeyspaceStateResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*UpdateKeyspaceStateResponse)(arena.AllocZero(uintptr(C.sizeof_keyspacepb_UpdateKeyspaceStateResponse)))
	IntoReprUpdateKeyspaceStateResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprUpdateKeyspaceStateResponseGenerated(arena *runtime.Arena, dst *UpdateKeyspaceStateResponse, src *keyspacepbproto.UpdateKeyspaceStateResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = (*C.pdpb_ResponseHeader)(unsafe.Pointer(pdpbffi.NewReprResponseHeaderGenerated(arena, value)))
	} else {
		dst.header = nil
	}
	if value := src.GetKeyspace(); value != nil {
		dst.keyspace = NewReprKeyspaceMetaGenerated(arena, value)
	} else {
		dst.keyspace = nil
	}
}

func FromReprUpdateKeyspaceStateResponseGenerated(src *UpdateKeyspaceStateResponse) *keyspacepbproto.UpdateKeyspaceStateResponse {
	if src == nil {
		return nil
	}
	out := &keyspacepbproto.UpdateKeyspaceStateResponse{}
	if src.header != nil {
		out.Header = pdpbffi.FromReprResponseHeaderGenerated((*pdpbffi.ResponseHeader)(unsafe.Pointer(src.header)))
	}
	if src.keyspace != nil {
		out.Keyspace = FromReprKeyspaceMetaGenerated(src.keyspace)
	}
	return out
}

func NewReprWatchKeyspacesRequestGenerated(arena *runtime.Arena, src *keyspacepbproto.WatchKeyspacesRequest) *WatchKeyspacesRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*WatchKeyspacesRequest)(arena.AllocZero(uintptr(C.sizeof_keyspacepb_WatchKeyspacesRequest)))
	IntoReprWatchKeyspacesRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprWatchKeyspacesRequestGenerated(arena *runtime.Arena, dst *WatchKeyspacesRequest, src *keyspacepbproto.WatchKeyspacesRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = (*C.pdpb_RequestHeader)(unsafe.Pointer(pdpbffi.NewReprRequestHeaderGenerated(arena, value)))
	} else {
		dst.header = nil
	}
}

func FromReprWatchKeyspacesRequestGenerated(src *WatchKeyspacesRequest) *keyspacepbproto.WatchKeyspacesRequest {
	if src == nil {
		return nil
	}
	out := &keyspacepbproto.WatchKeyspacesRequest{}
	if src.header != nil {
		out.Header = pdpbffi.FromReprRequestHeaderGenerated((*pdpbffi.RequestHeader)(unsafe.Pointer(src.header)))
	}
	return out
}

func NewReprWatchKeyspacesResponseGenerated(arena *runtime.Arena, src *keyspacepbproto.WatchKeyspacesResponse) *WatchKeyspacesResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*WatchKeyspacesResponse)(arena.AllocZero(uintptr(C.sizeof_keyspacepb_WatchKeyspacesResponse)))
	IntoReprWatchKeyspacesResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprWatchKeyspacesResponseGenerated(arena *runtime.Arena, dst *WatchKeyspacesResponse, src *keyspacepbproto.WatchKeyspacesResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = (*C.pdpb_ResponseHeader)(unsafe.Pointer(pdpbffi.NewReprResponseHeaderGenerated(arena, value)))
	} else {
		dst.header = nil
	}
	if values := src.GetKeyspaces(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*KeyspaceMeta)(nil)))
		array := unsafe.Slice((**KeyspaceMeta)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprKeyspaceMetaGenerated(arena, value)
		}
		dst.keyspaces.data = (**KeyspaceMeta)(ptr)
		dst.keyspaces.len = C.size_t(len(values))
		dst.keyspaces.cap = C.size_t(len(values))
	}
}

func FromReprWatchKeyspacesResponseGenerated(src *WatchKeyspacesResponse) *keyspacepbproto.WatchKeyspacesResponse {
	if src == nil {
		return nil
	}
	out := &keyspacepbproto.WatchKeyspacesResponse{}
	if src.header != nil {
		out.Header = pdpbffi.FromReprResponseHeaderGenerated((*pdpbffi.ResponseHeader)(unsafe.Pointer(src.header)))
	}
	if src.keyspaces.data != nil && src.keyspaces.len > 0 {
		length := int(src.keyspaces.len)
		ptrs := unsafe.Slice((**KeyspaceMeta)(unsafe.Pointer(src.keyspaces.data)), length)
		out.Keyspaces = make([]*keyspacepbproto.KeyspaceMeta, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Keyspaces = append(out.Keyspaces, FromReprKeyspaceMetaGenerated(ptr))
		}
	}
	return out
}
