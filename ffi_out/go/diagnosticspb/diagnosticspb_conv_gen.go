//go:build kvffi_gen
// +build kvffi_gen

package diagnosticspb

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"
	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
	diagnosticspbproto "github.com/pingcap/kvproto/pkg/diagnosticspb"
)

func NewReprLogMessageGenerated(arena *runtime.Arena, src *diagnosticspbproto.LogMessage) *LogMessage {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*LogMessage)(arena.AllocZero(uintptr(C.sizeof_diagnosticspb_LogMessage)))
	IntoReprLogMessageGenerated(arena, ptr, src)
	return ptr
}

func IntoReprLogMessageGenerated(arena *runtime.Arena, dst *LogMessage, src *diagnosticspbproto.LogMessage) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.time = C.int64_t(src.GetTime())
	dst.level = C.int32_t(int32(src.GetLevel()))
	if data, length := arena.AllocString(src.GetMessage()); length > 0 {
		dst.message.data = (*C.char)(data)
		dst.message.len = C.size_t(length)
	}
}

func FromReprLogMessageGenerated(src *LogMessage) *diagnosticspbproto.LogMessage {
	if src == nil {
		return nil
	}
	out := &diagnosticspbproto.LogMessage{}
	out.Time = int64(src.time)
	out.Level = diagnosticspbproto.LogLevel(int32(src.level))
	out.Message = runtime.StringFrom(unsafe.Pointer(src.message.data), int(src.message.len))
	return out
}

func NewReprSearchLogRequestGenerated(arena *runtime.Arena, src *diagnosticspbproto.SearchLogRequest) *SearchLogRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SearchLogRequest)(arena.AllocZero(uintptr(C.sizeof_diagnosticspb_SearchLogRequest)))
	IntoReprSearchLogRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSearchLogRequestGenerated(arena *runtime.Arena, dst *SearchLogRequest, src *diagnosticspbproto.SearchLogRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.start_time = C.int64_t(src.GetStartTime())
	dst.end_time = C.int64_t(src.GetEndTime())
	if values := src.GetLevels(); len(values) > 0 {
		ptr := arena.AllocZero(uintptr(len(values)) * unsafe.Sizeof(C.int32_t(0)))
		array := unsafe.Slice((*C.int32_t)(ptr), len(values))
		for i, value := range values {
			array[i] = C.int32_t(int32(value))
		}
		dst.levels.data = (*C.int32_t)(ptr)
		dst.levels.len = C.size_t(len(values))
		dst.levels.cap = C.size_t(len(values))
	}
	runtime.SetStringSlice(arena, unsafe.Pointer(&dst.patterns), src.GetPatterns())
	dst.target = C.int32_t(int32(src.GetTarget()))
}

func FromReprSearchLogRequestGenerated(src *SearchLogRequest) *diagnosticspbproto.SearchLogRequest {
	if src == nil {
		return nil
	}
	out := &diagnosticspbproto.SearchLogRequest{}
	out.StartTime = int64(src.start_time)
	out.EndTime = int64(src.end_time)
	if src.levels.data != nil && src.levels.len > 0 {
		length := int(src.levels.len)
		values := unsafe.Slice((*C.int32_t)(unsafe.Pointer(src.levels.data)), length)
		out.Levels = make([]diagnosticspbproto.LogLevel, 0, length)
		for _, value := range values {
			out.Levels = append(out.Levels, diagnosticspbproto.LogLevel(int32(value)))
		}
	}
	out.Patterns = runtime.CopyStringSlice(unsafe.Pointer(&src.patterns))
	out.Target = diagnosticspbproto.SearchLogRequest_Target(int32(src.target))
	return out
}

func NewReprSearchLogResponseGenerated(arena *runtime.Arena, src *diagnosticspbproto.SearchLogResponse) *SearchLogResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SearchLogResponse)(arena.AllocZero(uintptr(C.sizeof_diagnosticspb_SearchLogResponse)))
	IntoReprSearchLogResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSearchLogResponseGenerated(arena *runtime.Arena, dst *SearchLogResponse, src *diagnosticspbproto.SearchLogResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetMessages(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*LogMessage)(nil)))
		array := unsafe.Slice((**LogMessage)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprLogMessageGenerated(arena, value)
		}
		dst.messages.data = (**LogMessage)(ptr)
		dst.messages.len = C.size_t(len(values))
		dst.messages.cap = C.size_t(len(values))
	}
}

func FromReprSearchLogResponseGenerated(src *SearchLogResponse) *diagnosticspbproto.SearchLogResponse {
	if src == nil {
		return nil
	}
	out := &diagnosticspbproto.SearchLogResponse{}
	if src.messages.data != nil && src.messages.len > 0 {
		length := int(src.messages.len)
		ptrs := unsafe.Slice((**LogMessage)(unsafe.Pointer(src.messages.data)), length)
		out.Messages = make([]*diagnosticspbproto.LogMessage, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Messages = append(out.Messages, FromReprLogMessageGenerated(ptr))
		}
	}
	return out
}

func NewReprServerInfoItemGenerated(arena *runtime.Arena, src *diagnosticspbproto.ServerInfoItem) *ServerInfoItem {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ServerInfoItem)(arena.AllocZero(uintptr(C.sizeof_diagnosticspb_ServerInfoItem)))
	IntoReprServerInfoItemGenerated(arena, ptr, src)
	return ptr
}

func IntoReprServerInfoItemGenerated(arena *runtime.Arena, dst *ServerInfoItem, src *diagnosticspbproto.ServerInfoItem) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetTp()); length > 0 {
		dst.tp.data = (*C.char)(data)
		dst.tp.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetName()); length > 0 {
		dst.name.data = (*C.char)(data)
		dst.name.len = C.size_t(length)
	}
	if values := src.GetPairs(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*ServerInfoPair)(nil)))
		array := unsafe.Slice((**ServerInfoPair)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprServerInfoPairGenerated(arena, value)
		}
		dst.pairs.data = (**ServerInfoPair)(ptr)
		dst.pairs.len = C.size_t(len(values))
		dst.pairs.cap = C.size_t(len(values))
	}
}

func FromReprServerInfoItemGenerated(src *ServerInfoItem) *diagnosticspbproto.ServerInfoItem {
	if src == nil {
		return nil
	}
	out := &diagnosticspbproto.ServerInfoItem{}
	out.Tp = runtime.StringFrom(unsafe.Pointer(src.tp.data), int(src.tp.len))
	out.Name = runtime.StringFrom(unsafe.Pointer(src.name.data), int(src.name.len))
	if src.pairs.data != nil && src.pairs.len > 0 {
		length := int(src.pairs.len)
		ptrs := unsafe.Slice((**ServerInfoPair)(unsafe.Pointer(src.pairs.data)), length)
		out.Pairs = make([]*diagnosticspbproto.ServerInfoPair, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Pairs = append(out.Pairs, FromReprServerInfoPairGenerated(ptr))
		}
	}
	return out
}

func NewReprServerInfoPairGenerated(arena *runtime.Arena, src *diagnosticspbproto.ServerInfoPair) *ServerInfoPair {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ServerInfoPair)(arena.AllocZero(uintptr(C.sizeof_diagnosticspb_ServerInfoPair)))
	IntoReprServerInfoPairGenerated(arena, ptr, src)
	return ptr
}

func IntoReprServerInfoPairGenerated(arena *runtime.Arena, dst *ServerInfoPair, src *diagnosticspbproto.ServerInfoPair) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetKey()); length > 0 {
		dst.key.data = (*C.char)(data)
		dst.key.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetValue()); length > 0 {
		dst.value.data = (*C.char)(data)
		dst.value.len = C.size_t(length)
	}
}

func FromReprServerInfoPairGenerated(src *ServerInfoPair) *diagnosticspbproto.ServerInfoPair {
	if src == nil {
		return nil
	}
	out := &diagnosticspbproto.ServerInfoPair{}
	out.Key = runtime.StringFrom(unsafe.Pointer(src.key.data), int(src.key.len))
	out.Value = runtime.StringFrom(unsafe.Pointer(src.value.data), int(src.value.len))
	return out
}

func NewReprServerInfoRequestGenerated(arena *runtime.Arena, src *diagnosticspbproto.ServerInfoRequest) *ServerInfoRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ServerInfoRequest)(arena.AllocZero(uintptr(C.sizeof_diagnosticspb_ServerInfoRequest)))
	IntoReprServerInfoRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprServerInfoRequestGenerated(arena *runtime.Arena, dst *ServerInfoRequest, src *diagnosticspbproto.ServerInfoRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.tp = C.int32_t(int32(src.GetTp()))
}

func FromReprServerInfoRequestGenerated(src *ServerInfoRequest) *diagnosticspbproto.ServerInfoRequest {
	if src == nil {
		return nil
	}
	out := &diagnosticspbproto.ServerInfoRequest{}
	out.Tp = diagnosticspbproto.ServerInfoType(int32(src.tp))
	return out
}

func NewReprServerInfoResponseGenerated(arena *runtime.Arena, src *diagnosticspbproto.ServerInfoResponse) *ServerInfoResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ServerInfoResponse)(arena.AllocZero(uintptr(C.sizeof_diagnosticspb_ServerInfoResponse)))
	IntoReprServerInfoResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprServerInfoResponseGenerated(arena *runtime.Arena, dst *ServerInfoResponse, src *diagnosticspbproto.ServerInfoResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetItems(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*ServerInfoItem)(nil)))
		array := unsafe.Slice((**ServerInfoItem)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprServerInfoItemGenerated(arena, value)
		}
		dst.items.data = (**ServerInfoItem)(ptr)
		dst.items.len = C.size_t(len(values))
		dst.items.cap = C.size_t(len(values))
	}
}

func FromReprServerInfoResponseGenerated(src *ServerInfoResponse) *diagnosticspbproto.ServerInfoResponse {
	if src == nil {
		return nil
	}
	out := &diagnosticspbproto.ServerInfoResponse{}
	if src.items.data != nil && src.items.len > 0 {
		length := int(src.items.len)
		ptrs := unsafe.Slice((**ServerInfoItem)(unsafe.Pointer(src.items.data)), length)
		out.Items = make([]*diagnosticspbproto.ServerInfoItem, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Items = append(out.Items, FromReprServerInfoItemGenerated(ptr))
		}
	}
	return out
}
