//go:build kvffi_gen
// +build kvffi_gen

package logbackup

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"
	errorpbffi "github.com/pingcap/kvproto/ffi_out/go/errorpb"
	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
	logbackuppbproto "github.com/pingcap/kvproto/pkg/logbackuppb"
)

func NewReprFlushEventGenerated(arena *runtime.Arena, src *logbackuppbproto.FlushEvent) *FlushEvent {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*FlushEvent)(arena.AllocZero(uintptr(C.sizeof_logbackup_FlushEvent)))
	IntoReprFlushEventGenerated(arena, ptr, src)
	return ptr
}

func IntoReprFlushEventGenerated(arena *runtime.Arena, dst *FlushEvent, src *logbackuppbproto.FlushEvent) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetStartKey()); length > 0 {
		dst.start_key.data = (*C.uint8_t)(data)
		dst.start_key.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetEndKey()); length > 0 {
		dst.end_key.data = (*C.uint8_t)(data)
		dst.end_key.len = C.size_t(length)
	}
	dst.checkpoint = C.uint64_t(src.GetCheckpoint())
}

func FromReprFlushEventGenerated(src *FlushEvent) *logbackuppbproto.FlushEvent {
	if src == nil {
		return nil
	}
	out := &logbackuppbproto.FlushEvent{}
	out.StartKey = runtime.BytesFrom(unsafe.Pointer(src.start_key.data), int(src.start_key.len))
	out.EndKey = runtime.BytesFrom(unsafe.Pointer(src.end_key.data), int(src.end_key.len))
	out.Checkpoint = uint64(src.checkpoint)
	return out
}

func NewReprFlushNowRequestGenerated(arena *runtime.Arena, src *logbackuppbproto.FlushNowRequest) *FlushNowRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*FlushNowRequest)(arena.AllocZero(uintptr(C.sizeof_logbackup_FlushNowRequest)))
	IntoReprFlushNowRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprFlushNowRequestGenerated(arena *runtime.Arena, dst *FlushNowRequest, src *logbackuppbproto.FlushNowRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprFlushNowRequestGenerated(src *FlushNowRequest) *logbackuppbproto.FlushNowRequest {
	if src == nil {
		return nil
	}
	out := &logbackuppbproto.FlushNowRequest{}
	return out
}

func NewReprFlushNowResponseGenerated(arena *runtime.Arena, src *logbackuppbproto.FlushNowResponse) *FlushNowResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*FlushNowResponse)(arena.AllocZero(uintptr(C.sizeof_logbackup_FlushNowResponse)))
	IntoReprFlushNowResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprFlushNowResponseGenerated(arena *runtime.Arena, dst *FlushNowResponse, src *logbackuppbproto.FlushNowResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetResults(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*FlushResult)(nil)))
		array := unsafe.Slice((**FlushResult)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprFlushResultGenerated(arena, value)
		}
		dst.results.data = (**FlushResult)(ptr)
		dst.results.len = C.size_t(len(values))
		dst.results.cap = C.size_t(len(values))
	}
}

func FromReprFlushNowResponseGenerated(src *FlushNowResponse) *logbackuppbproto.FlushNowResponse {
	if src == nil {
		return nil
	}
	out := &logbackuppbproto.FlushNowResponse{}
	if src.results.data != nil && src.results.len > 0 {
		length := int(src.results.len)
		ptrs := unsafe.Slice((**FlushResult)(unsafe.Pointer(src.results.data)), length)
		out.Results = make([]*logbackuppbproto.FlushResult, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Results = append(out.Results, FromReprFlushResultGenerated(ptr))
		}
	}
	return out
}

func NewReprFlushResultGenerated(arena *runtime.Arena, src *logbackuppbproto.FlushResult) *FlushResult {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*FlushResult)(arena.AllocZero(uintptr(C.sizeof_logbackup_FlushResult)))
	IntoReprFlushResultGenerated(arena, ptr, src)
	return ptr
}

func IntoReprFlushResultGenerated(arena *runtime.Arena, dst *FlushResult, src *logbackuppbproto.FlushResult) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetTaskName()); length > 0 {
		dst.task_name.data = (*C.char)(data)
		dst.task_name.len = C.size_t(length)
	}
	dst.success = C.bool(src.GetSuccess())
	if data, length := arena.AllocString(src.GetErrorMessage()); length > 0 {
		dst.error_message.data = (*C.char)(data)
		dst.error_message.len = C.size_t(length)
	}
}

func FromReprFlushResultGenerated(src *FlushResult) *logbackuppbproto.FlushResult {
	if src == nil {
		return nil
	}
	out := &logbackuppbproto.FlushResult{}
	out.TaskName = runtime.StringFrom(unsafe.Pointer(src.task_name.data), int(src.task_name.len))
	out.Success = bool(src.success)
	out.ErrorMessage = runtime.StringFrom(unsafe.Pointer(src.error_message.data), int(src.error_message.len))
	return out
}

func NewReprGetLastFlushTSOfRegionRequestGenerated(arena *runtime.Arena, src *logbackuppbproto.GetLastFlushTSOfRegionRequest) *GetLastFlushTSOfRegionRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetLastFlushTSOfRegionRequest)(arena.AllocZero(uintptr(C.sizeof_logbackup_GetLastFlushTSOfRegionRequest)))
	IntoReprGetLastFlushTSOfRegionRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetLastFlushTSOfRegionRequestGenerated(arena *runtime.Arena, dst *GetLastFlushTSOfRegionRequest, src *logbackuppbproto.GetLastFlushTSOfRegionRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetRegions(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*RegionIdentity)(nil)))
		array := unsafe.Slice((**RegionIdentity)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprRegionIdentityGenerated(arena, value)
		}
		dst.regions.data = (**RegionIdentity)(ptr)
		dst.regions.len = C.size_t(len(values))
		dst.regions.cap = C.size_t(len(values))
	}
}

func FromReprGetLastFlushTSOfRegionRequestGenerated(src *GetLastFlushTSOfRegionRequest) *logbackuppbproto.GetLastFlushTSOfRegionRequest {
	if src == nil {
		return nil
	}
	out := &logbackuppbproto.GetLastFlushTSOfRegionRequest{}
	if src.regions.data != nil && src.regions.len > 0 {
		length := int(src.regions.len)
		ptrs := unsafe.Slice((**RegionIdentity)(unsafe.Pointer(src.regions.data)), length)
		out.Regions = make([]*logbackuppbproto.RegionIdentity, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Regions = append(out.Regions, FromReprRegionIdentityGenerated(ptr))
		}
	}
	return out
}

func NewReprGetLastFlushTSOfRegionResponseGenerated(arena *runtime.Arena, src *logbackuppbproto.GetLastFlushTSOfRegionResponse) *GetLastFlushTSOfRegionResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetLastFlushTSOfRegionResponse)(arena.AllocZero(uintptr(C.sizeof_logbackup_GetLastFlushTSOfRegionResponse)))
	IntoReprGetLastFlushTSOfRegionResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetLastFlushTSOfRegionResponseGenerated(arena *runtime.Arena, dst *GetLastFlushTSOfRegionResponse, src *logbackuppbproto.GetLastFlushTSOfRegionResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetCheckpoints(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*RegionCheckpoint)(nil)))
		array := unsafe.Slice((**RegionCheckpoint)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprRegionCheckpointGenerated(arena, value)
		}
		dst.checkpoints.data = (**RegionCheckpoint)(ptr)
		dst.checkpoints.len = C.size_t(len(values))
		dst.checkpoints.cap = C.size_t(len(values))
	}
}

func FromReprGetLastFlushTSOfRegionResponseGenerated(src *GetLastFlushTSOfRegionResponse) *logbackuppbproto.GetLastFlushTSOfRegionResponse {
	if src == nil {
		return nil
	}
	out := &logbackuppbproto.GetLastFlushTSOfRegionResponse{}
	if src.checkpoints.data != nil && src.checkpoints.len > 0 {
		length := int(src.checkpoints.len)
		ptrs := unsafe.Slice((**RegionCheckpoint)(unsafe.Pointer(src.checkpoints.data)), length)
		out.Checkpoints = make([]*logbackuppbproto.RegionCheckpoint, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Checkpoints = append(out.Checkpoints, FromReprRegionCheckpointGenerated(ptr))
		}
	}
	return out
}

func NewReprRegionCheckpointGenerated(arena *runtime.Arena, src *logbackuppbproto.RegionCheckpoint) *RegionCheckpoint {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RegionCheckpoint)(arena.AllocZero(uintptr(C.sizeof_logbackup_RegionCheckpoint)))
	IntoReprRegionCheckpointGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionCheckpointGenerated(arena *runtime.Arena, dst *RegionCheckpoint, src *logbackuppbproto.RegionCheckpoint) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetErr(); value != nil {
		dst.err = (*C.errorpb_Error)(unsafe.Pointer(errorpbffi.NewReprErrorGenerated(arena, value)))
	} else {
		dst.err = nil
	}
	if value := src.GetRegion(); value != nil {
		dst.region = NewReprRegionIdentityGenerated(arena, value)
	} else {
		dst.region = nil
	}
	dst.checkpoint = C.uint64_t(src.GetCheckpoint())
}

func FromReprRegionCheckpointGenerated(src *RegionCheckpoint) *logbackuppbproto.RegionCheckpoint {
	if src == nil {
		return nil
	}
	out := &logbackuppbproto.RegionCheckpoint{}
	if src.err != nil {
		out.Err = errorpbffi.FromReprErrorGenerated((*errorpbffi.Error)(unsafe.Pointer(src.err)))
	}
	if src.region != nil {
		out.Region = FromReprRegionIdentityGenerated(src.region)
	}
	out.Checkpoint = uint64(src.checkpoint)
	return out
}

func NewReprRegionIdentityGenerated(arena *runtime.Arena, src *logbackuppbproto.RegionIdentity) *RegionIdentity {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RegionIdentity)(arena.AllocZero(uintptr(C.sizeof_logbackup_RegionIdentity)))
	IntoReprRegionIdentityGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionIdentityGenerated(arena *runtime.Arena, dst *RegionIdentity, src *logbackuppbproto.RegionIdentity) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.id = C.uint64_t(src.GetId())
	dst.epoch_version = C.uint64_t(src.GetEpochVersion())
}

func FromReprRegionIdentityGenerated(src *RegionIdentity) *logbackuppbproto.RegionIdentity {
	if src == nil {
		return nil
	}
	out := &logbackuppbproto.RegionIdentity{}
	out.Id = uint64(src.id)
	out.EpochVersion = uint64(src.epoch_version)
	return out
}

func NewReprSubscribeFlushEventRequestGenerated(arena *runtime.Arena, src *logbackuppbproto.SubscribeFlushEventRequest) *SubscribeFlushEventRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SubscribeFlushEventRequest)(arena.AllocZero(uintptr(C.sizeof_logbackup_SubscribeFlushEventRequest)))
	IntoReprSubscribeFlushEventRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSubscribeFlushEventRequestGenerated(arena *runtime.Arena, dst *SubscribeFlushEventRequest, src *logbackuppbproto.SubscribeFlushEventRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetClientId()); length > 0 {
		dst.client_id.data = (*C.char)(data)
		dst.client_id.len = C.size_t(length)
	}
}

func FromReprSubscribeFlushEventRequestGenerated(src *SubscribeFlushEventRequest) *logbackuppbproto.SubscribeFlushEventRequest {
	if src == nil {
		return nil
	}
	out := &logbackuppbproto.SubscribeFlushEventRequest{}
	out.ClientId = runtime.StringFrom(unsafe.Pointer(src.client_id.data), int(src.client_id.len))
	return out
}

func NewReprSubscribeFlushEventResponseGenerated(arena *runtime.Arena, src *logbackuppbproto.SubscribeFlushEventResponse) *SubscribeFlushEventResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SubscribeFlushEventResponse)(arena.AllocZero(uintptr(C.sizeof_logbackup_SubscribeFlushEventResponse)))
	IntoReprSubscribeFlushEventResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSubscribeFlushEventResponseGenerated(arena *runtime.Arena, dst *SubscribeFlushEventResponse, src *logbackuppbproto.SubscribeFlushEventResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetEvents(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*FlushEvent)(nil)))
		array := unsafe.Slice((**FlushEvent)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprFlushEventGenerated(arena, value)
		}
		dst.events.data = (**FlushEvent)(ptr)
		dst.events.len = C.size_t(len(values))
		dst.events.cap = C.size_t(len(values))
	}
}

func FromReprSubscribeFlushEventResponseGenerated(src *SubscribeFlushEventResponse) *logbackuppbproto.SubscribeFlushEventResponse {
	if src == nil {
		return nil
	}
	out := &logbackuppbproto.SubscribeFlushEventResponse{}
	if src.events.data != nil && src.events.len > 0 {
		length := int(src.events.len)
		ptrs := unsafe.Slice((**FlushEvent)(unsafe.Pointer(src.events.data)), length)
		out.Events = make([]*logbackuppbproto.FlushEvent, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Events = append(out.Events, FromReprFlushEventGenerated(ptr))
		}
	}
	return out
}
