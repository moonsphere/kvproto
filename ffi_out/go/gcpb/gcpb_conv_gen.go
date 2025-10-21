//go:build kvffi_gen
// +build kvffi_gen

package gcpb

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"
	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
	gcpbproto "github.com/pingcap/kvproto/pkg/gcpb"
)

func NewReprErrorGenerated(arena *runtime.Arena, src *gcpbproto.Error) *Error {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Error)(arena.AllocZero(uintptr(C.sizeof_gcpb_Error)))
	IntoReprErrorGenerated(arena, ptr, src)
	return ptr
}

func IntoReprErrorGenerated(arena *runtime.Arena, dst *Error, src *gcpbproto.Error) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.type_field = C.int32_t(int32(src.GetType()))
	if data, length := arena.AllocString(src.GetMessage()); length > 0 {
		dst.message.data = (*C.char)(data)
		dst.message.len = C.size_t(length)
	}
}

func FromReprErrorGenerated(src *Error) *gcpbproto.Error {
	if src == nil {
		return nil
	}
	out := &gcpbproto.Error{}
	out.Type = gcpbproto.ErrorType(int32(src.type_field))
	out.Message = runtime.StringFrom(unsafe.Pointer(src.message.data), int(src.message.len))
	return out
}

func NewReprGetMinServiceSafePointRequestGenerated(arena *runtime.Arena, src *gcpbproto.GetMinServiceSafePointRequest) *GetMinServiceSafePointRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetMinServiceSafePointRequest)(arena.AllocZero(uintptr(C.sizeof_gcpb_GetMinServiceSafePointRequest)))
	IntoReprGetMinServiceSafePointRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetMinServiceSafePointRequestGenerated(arena *runtime.Arena, dst *GetMinServiceSafePointRequest, src *gcpbproto.GetMinServiceSafePointRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if data, length := arena.AllocBytes(src.GetSpaceId()); length > 0 {
		dst.space_id.data = (*C.uint8_t)(data)
		dst.space_id.len = C.size_t(length)
	}
}

func FromReprGetMinServiceSafePointRequestGenerated(src *GetMinServiceSafePointRequest) *gcpbproto.GetMinServiceSafePointRequest {
	if src == nil {
		return nil
	}
	out := &gcpbproto.GetMinServiceSafePointRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.SpaceId = runtime.BytesFrom(unsafe.Pointer(src.space_id.data), int(src.space_id.len))
	return out
}

func NewReprGetMinServiceSafePointResponseGenerated(arena *runtime.Arena, src *gcpbproto.GetMinServiceSafePointResponse) *GetMinServiceSafePointResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetMinServiceSafePointResponse)(arena.AllocZero(uintptr(C.sizeof_gcpb_GetMinServiceSafePointResponse)))
	IntoReprGetMinServiceSafePointResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetMinServiceSafePointResponseGenerated(arena *runtime.Arena, dst *GetMinServiceSafePointResponse, src *gcpbproto.GetMinServiceSafePointResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.safe_point = C.uint64_t(src.GetSafePoint())
	dst.revision = C.int64_t(src.GetRevision())
}

func FromReprGetMinServiceSafePointResponseGenerated(src *GetMinServiceSafePointResponse) *gcpbproto.GetMinServiceSafePointResponse {
	if src == nil {
		return nil
	}
	out := &gcpbproto.GetMinServiceSafePointResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	out.SafePoint = uint64(src.safe_point)
	out.Revision = int64(src.revision)
	return out
}

func NewReprKeySpaceGenerated(arena *runtime.Arena, src *gcpbproto.KeySpace) *KeySpace {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*KeySpace)(arena.AllocZero(uintptr(C.sizeof_gcpb_KeySpace)))
	IntoReprKeySpaceGenerated(arena, ptr, src)
	return ptr
}

func IntoReprKeySpaceGenerated(arena *runtime.Arena, dst *KeySpace, src *gcpbproto.KeySpace) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetSpaceId()); length > 0 {
		dst.space_id.data = (*C.uint8_t)(data)
		dst.space_id.len = C.size_t(length)
	}
	dst.gc_safe_point = C.uint64_t(src.GetGcSafePoint())
}

func FromReprKeySpaceGenerated(src *KeySpace) *gcpbproto.KeySpace {
	if src == nil {
		return nil
	}
	out := &gcpbproto.KeySpace{}
	out.SpaceId = runtime.BytesFrom(unsafe.Pointer(src.space_id.data), int(src.space_id.len))
	out.GcSafePoint = uint64(src.gc_safe_point)
	return out
}

func NewReprListKeySpacesRequestGenerated(arena *runtime.Arena, src *gcpbproto.ListKeySpacesRequest) *ListKeySpacesRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ListKeySpacesRequest)(arena.AllocZero(uintptr(C.sizeof_gcpb_ListKeySpacesRequest)))
	IntoReprListKeySpacesRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprListKeySpacesRequestGenerated(arena *runtime.Arena, dst *ListKeySpacesRequest, src *gcpbproto.ListKeySpacesRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.with_gc_safe_point = C.bool(src.GetWithGcSafePoint())
}

func FromReprListKeySpacesRequestGenerated(src *ListKeySpacesRequest) *gcpbproto.ListKeySpacesRequest {
	if src == nil {
		return nil
	}
	out := &gcpbproto.ListKeySpacesRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.WithGcSafePoint = bool(src.with_gc_safe_point)
	return out
}

func NewReprListKeySpacesResponseGenerated(arena *runtime.Arena, src *gcpbproto.ListKeySpacesResponse) *ListKeySpacesResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ListKeySpacesResponse)(arena.AllocZero(uintptr(C.sizeof_gcpb_ListKeySpacesResponse)))
	IntoReprListKeySpacesResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprListKeySpacesResponseGenerated(arena *runtime.Arena, dst *ListKeySpacesResponse, src *gcpbproto.ListKeySpacesResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if values := src.GetKeySpaces(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*KeySpace)(nil)))
		array := unsafe.Slice((**KeySpace)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprKeySpaceGenerated(arena, value)
		}
		dst.key_spaces.data = (**KeySpace)(ptr)
		dst.key_spaces.len = C.size_t(len(values))
		dst.key_spaces.cap = C.size_t(len(values))
	}
}

func FromReprListKeySpacesResponseGenerated(src *ListKeySpacesResponse) *gcpbproto.ListKeySpacesResponse {
	if src == nil {
		return nil
	}
	out := &gcpbproto.ListKeySpacesResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.key_spaces.data != nil && src.key_spaces.len > 0 {
		length := int(src.key_spaces.len)
		ptrs := unsafe.Slice((**KeySpace)(unsafe.Pointer(src.key_spaces.data)), length)
		out.KeySpaces = make([]*gcpbproto.KeySpace, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.KeySpaces = append(out.KeySpaces, FromReprKeySpaceGenerated(ptr))
		}
	}
	return out
}

func NewReprRequestHeaderGenerated(arena *runtime.Arena, src *gcpbproto.RequestHeader) *RequestHeader {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RequestHeader)(arena.AllocZero(uintptr(C.sizeof_gcpb_RequestHeader)))
	IntoReprRequestHeaderGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRequestHeaderGenerated(arena *runtime.Arena, dst *RequestHeader, src *gcpbproto.RequestHeader) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.cluster_id = C.uint64_t(src.GetClusterId())
	dst.sender_id = C.uint64_t(src.GetSenderId())
}

func FromReprRequestHeaderGenerated(src *RequestHeader) *gcpbproto.RequestHeader {
	if src == nil {
		return nil
	}
	out := &gcpbproto.RequestHeader{}
	out.ClusterId = uint64(src.cluster_id)
	out.SenderId = uint64(src.sender_id)
	return out
}

func NewReprResponseHeaderGenerated(arena *runtime.Arena, src *gcpbproto.ResponseHeader) *ResponseHeader {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ResponseHeader)(arena.AllocZero(uintptr(C.sizeof_gcpb_ResponseHeader)))
	IntoReprResponseHeaderGenerated(arena, ptr, src)
	return ptr
}

func IntoReprResponseHeaderGenerated(arena *runtime.Arena, dst *ResponseHeader, src *gcpbproto.ResponseHeader) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.cluster_id = C.uint64_t(src.GetClusterId())
	if value := src.GetError(); value != nil {
		dst.error = NewReprErrorGenerated(arena, value)
	} else {
		dst.error = nil
	}
}

func FromReprResponseHeaderGenerated(src *ResponseHeader) *gcpbproto.ResponseHeader {
	if src == nil {
		return nil
	}
	out := &gcpbproto.ResponseHeader{}
	out.ClusterId = uint64(src.cluster_id)
	if src.error != nil {
		out.Error = FromReprErrorGenerated(src.error)
	}
	return out
}

func NewReprUpdateGCSafePointRequestGenerated(arena *runtime.Arena, src *gcpbproto.UpdateGCSafePointRequest) *UpdateGCSafePointRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*UpdateGCSafePointRequest)(arena.AllocZero(uintptr(C.sizeof_gcpb_UpdateGCSafePointRequest)))
	IntoReprUpdateGCSafePointRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprUpdateGCSafePointRequestGenerated(arena *runtime.Arena, dst *UpdateGCSafePointRequest, src *gcpbproto.UpdateGCSafePointRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if data, length := arena.AllocBytes(src.GetSpaceId()); length > 0 {
		dst.space_id.data = (*C.uint8_t)(data)
		dst.space_id.len = C.size_t(length)
	}
	dst.safe_point = C.uint64_t(src.GetSafePoint())
	dst.revision = C.int64_t(src.GetRevision())
}

func FromReprUpdateGCSafePointRequestGenerated(src *UpdateGCSafePointRequest) *gcpbproto.UpdateGCSafePointRequest {
	if src == nil {
		return nil
	}
	out := &gcpbproto.UpdateGCSafePointRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.SpaceId = runtime.BytesFrom(unsafe.Pointer(src.space_id.data), int(src.space_id.len))
	out.SafePoint = uint64(src.safe_point)
	out.Revision = int64(src.revision)
	return out
}

func NewReprUpdateGCSafePointResponseGenerated(arena *runtime.Arena, src *gcpbproto.UpdateGCSafePointResponse) *UpdateGCSafePointResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*UpdateGCSafePointResponse)(arena.AllocZero(uintptr(C.sizeof_gcpb_UpdateGCSafePointResponse)))
	IntoReprUpdateGCSafePointResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprUpdateGCSafePointResponseGenerated(arena *runtime.Arena, dst *UpdateGCSafePointResponse, src *gcpbproto.UpdateGCSafePointResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.succeeded = C.bool(src.GetSucceeded())
	dst.new_safe_point = C.uint64_t(src.GetNewSafePoint())
}

func FromReprUpdateGCSafePointResponseGenerated(src *UpdateGCSafePointResponse) *gcpbproto.UpdateGCSafePointResponse {
	if src == nil {
		return nil
	}
	out := &gcpbproto.UpdateGCSafePointResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	out.Succeeded = bool(src.succeeded)
	out.NewSafePoint = uint64(src.new_safe_point)
	return out
}

func NewReprUpdateServiceSafePointRequestGenerated(arena *runtime.Arena, src *gcpbproto.UpdateServiceSafePointRequest) *UpdateServiceSafePointRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*UpdateServiceSafePointRequest)(arena.AllocZero(uintptr(C.sizeof_gcpb_UpdateServiceSafePointRequest)))
	IntoReprUpdateServiceSafePointRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprUpdateServiceSafePointRequestGenerated(arena *runtime.Arena, dst *UpdateServiceSafePointRequest, src *gcpbproto.UpdateServiceSafePointRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if data, length := arena.AllocBytes(src.GetSpaceId()); length > 0 {
		dst.space_id.data = (*C.uint8_t)(data)
		dst.space_id.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetServiceId()); length > 0 {
		dst.service_id.data = (*C.uint8_t)(data)
		dst.service_id.len = C.size_t(length)
	}
	dst.TTL = C.int64_t(src.GetTTL())
	dst.safe_point = C.uint64_t(src.GetSafePoint())
}

func FromReprUpdateServiceSafePointRequestGenerated(src *UpdateServiceSafePointRequest) *gcpbproto.UpdateServiceSafePointRequest {
	if src == nil {
		return nil
	}
	out := &gcpbproto.UpdateServiceSafePointRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.SpaceId = runtime.BytesFrom(unsafe.Pointer(src.space_id.data), int(src.space_id.len))
	out.ServiceId = runtime.BytesFrom(unsafe.Pointer(src.service_id.data), int(src.service_id.len))
	out.TTL = int64(src.TTL)
	out.SafePoint = uint64(src.safe_point)
	return out
}

func NewReprUpdateServiceSafePointResponseGenerated(arena *runtime.Arena, src *gcpbproto.UpdateServiceSafePointResponse) *UpdateServiceSafePointResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*UpdateServiceSafePointResponse)(arena.AllocZero(uintptr(C.sizeof_gcpb_UpdateServiceSafePointResponse)))
	IntoReprUpdateServiceSafePointResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprUpdateServiceSafePointResponseGenerated(arena *runtime.Arena, dst *UpdateServiceSafePointResponse, src *gcpbproto.UpdateServiceSafePointResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.succeeded = C.bool(src.GetSucceeded())
	dst.gc_safe_point = C.uint64_t(src.GetGcSafePoint())
	dst.old_safe_point = C.uint64_t(src.GetOldSafePoint())
	dst.new_safe_point = C.uint64_t(src.GetNewSafePoint())
}

func FromReprUpdateServiceSafePointResponseGenerated(src *UpdateServiceSafePointResponse) *gcpbproto.UpdateServiceSafePointResponse {
	if src == nil {
		return nil
	}
	out := &gcpbproto.UpdateServiceSafePointResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	out.Succeeded = bool(src.succeeded)
	out.GcSafePoint = uint64(src.gc_safe_point)
	out.OldSafePoint = uint64(src.old_safe_point)
	out.NewSafePoint = uint64(src.new_safe_point)
	return out
}
