//go:build kvffi_gen
// +build kvffi_gen

package recover_data

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"
	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
	recoverdatapbproto "github.com/pingcap/kvproto/pkg/recoverdatapb"
)

func NewReprErrorGenerated(arena *runtime.Arena, src *recoverdatapbproto.Error) *Error {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Error)(arena.AllocZero(uintptr(C.sizeof_recover_data_Error)))
	IntoReprErrorGenerated(arena, ptr, src)
	return ptr
}

func IntoReprErrorGenerated(arena *runtime.Arena, dst *Error, src *recoverdatapbproto.Error) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetMsg()); length > 0 {
		dst.msg.data = (*C.char)(data)
		dst.msg.len = C.size_t(length)
	}
}

func FromReprErrorGenerated(src *Error) *recoverdatapbproto.Error {
	if src == nil {
		return nil
	}
	out := &recoverdatapbproto.Error{}
	out.Msg = runtime.StringFrom(unsafe.Pointer(src.msg.data), int(src.msg.len))
	return out
}

func NewReprReadRegionMetaRequestGenerated(arena *runtime.Arena, src *recoverdatapbproto.ReadRegionMetaRequest) *ReadRegionMetaRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ReadRegionMetaRequest)(arena.AllocZero(uintptr(C.sizeof_recover_data_ReadRegionMetaRequest)))
	IntoReprReadRegionMetaRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprReadRegionMetaRequestGenerated(arena *runtime.Arena, dst *ReadRegionMetaRequest, src *recoverdatapbproto.ReadRegionMetaRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.store_id = C.uint64_t(src.GetStoreId())
}

func FromReprReadRegionMetaRequestGenerated(src *ReadRegionMetaRequest) *recoverdatapbproto.ReadRegionMetaRequest {
	if src == nil {
		return nil
	}
	out := &recoverdatapbproto.ReadRegionMetaRequest{}
	out.StoreId = uint64(src.store_id)
	return out
}

func NewReprRecoverRegionRequestGenerated(arena *runtime.Arena, src *recoverdatapbproto.RecoverRegionRequest) *RecoverRegionRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RecoverRegionRequest)(arena.AllocZero(uintptr(C.sizeof_recover_data_RecoverRegionRequest)))
	IntoReprRecoverRegionRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRecoverRegionRequestGenerated(arena *runtime.Arena, dst *RecoverRegionRequest, src *recoverdatapbproto.RecoverRegionRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
	dst.as_leader = C.bool(src.GetAsLeader())
	dst.tombstone = C.bool(src.GetTombstone())
}

func FromReprRecoverRegionRequestGenerated(src *RecoverRegionRequest) *recoverdatapbproto.RecoverRegionRequest {
	if src == nil {
		return nil
	}
	out := &recoverdatapbproto.RecoverRegionRequest{}
	out.RegionId = uint64(src.region_id)
	out.AsLeader = bool(src.as_leader)
	out.Tombstone = bool(src.tombstone)
	return out
}

func NewReprRecoverRegionResponseGenerated(arena *runtime.Arena, src *recoverdatapbproto.RecoverRegionResponse) *RecoverRegionResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RecoverRegionResponse)(arena.AllocZero(uintptr(C.sizeof_recover_data_RecoverRegionResponse)))
	IntoReprRecoverRegionResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRecoverRegionResponseGenerated(arena *runtime.Arena, dst *RecoverRegionResponse, src *recoverdatapbproto.RecoverRegionResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetError(); value != nil {
		dst.error = NewReprErrorGenerated(arena, value)
	} else {
		dst.error = nil
	}
	dst.store_id = C.uint64_t(src.GetStoreId())
}

func FromReprRecoverRegionResponseGenerated(src *RecoverRegionResponse) *recoverdatapbproto.RecoverRegionResponse {
	if src == nil {
		return nil
	}
	out := &recoverdatapbproto.RecoverRegionResponse{}
	if src.error != nil {
		out.Error = FromReprErrorGenerated(src.error)
	}
	out.StoreId = uint64(src.store_id)
	return out
}

func NewReprRegionMetaGenerated(arena *runtime.Arena, src *recoverdatapbproto.RegionMeta) *RegionMeta {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RegionMeta)(arena.AllocZero(uintptr(C.sizeof_recover_data_RegionMeta)))
	IntoReprRegionMetaGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionMetaGenerated(arena *runtime.Arena, dst *RegionMeta, src *recoverdatapbproto.RegionMeta) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
	dst.peer_id = C.uint64_t(src.GetPeerId())
	dst.last_log_term = C.uint64_t(src.GetLastLogTerm())
	dst.last_index = C.uint64_t(src.GetLastIndex())
	dst.commit_index = C.uint64_t(src.GetCommitIndex())
	dst.version = C.uint64_t(src.GetVersion())
	dst.tombstone = C.bool(src.GetTombstone())
	if data, length := arena.AllocBytes(src.GetStartKey()); length > 0 {
		dst.start_key.data = (*C.uint8_t)(data)
		dst.start_key.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetEndKey()); length > 0 {
		dst.end_key.data = (*C.uint8_t)(data)
		dst.end_key.len = C.size_t(length)
	}
}

func FromReprRegionMetaGenerated(src *RegionMeta) *recoverdatapbproto.RegionMeta {
	if src == nil {
		return nil
	}
	out := &recoverdatapbproto.RegionMeta{}
	out.RegionId = uint64(src.region_id)
	out.PeerId = uint64(src.peer_id)
	out.LastLogTerm = uint64(src.last_log_term)
	out.LastIndex = uint64(src.last_index)
	out.CommitIndex = uint64(src.commit_index)
	out.Version = uint64(src.version)
	out.Tombstone = bool(src.tombstone)
	out.StartKey = runtime.BytesFrom(unsafe.Pointer(src.start_key.data), int(src.start_key.len))
	out.EndKey = runtime.BytesFrom(unsafe.Pointer(src.end_key.data), int(src.end_key.len))
	return out
}

func NewReprResolveKvDataRequestGenerated(arena *runtime.Arena, src *recoverdatapbproto.ResolveKvDataRequest) *ResolveKvDataRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ResolveKvDataRequest)(arena.AllocZero(uintptr(C.sizeof_recover_data_ResolveKvDataRequest)))
	IntoReprResolveKvDataRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprResolveKvDataRequestGenerated(arena *runtime.Arena, dst *ResolveKvDataRequest, src *recoverdatapbproto.ResolveKvDataRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.resolved_ts = C.uint64_t(src.GetResolvedTs())
}

func FromReprResolveKvDataRequestGenerated(src *ResolveKvDataRequest) *recoverdatapbproto.ResolveKvDataRequest {
	if src == nil {
		return nil
	}
	out := &recoverdatapbproto.ResolveKvDataRequest{}
	out.ResolvedTs = uint64(src.resolved_ts)
	return out
}

func NewReprResolveKvDataResponseGenerated(arena *runtime.Arena, src *recoverdatapbproto.ResolveKvDataResponse) *ResolveKvDataResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ResolveKvDataResponse)(arena.AllocZero(uintptr(C.sizeof_recover_data_ResolveKvDataResponse)))
	IntoReprResolveKvDataResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprResolveKvDataResponseGenerated(arena *runtime.Arena, dst *ResolveKvDataResponse, src *recoverdatapbproto.ResolveKvDataResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetError(); value != nil {
		dst.error = NewReprErrorGenerated(arena, value)
	} else {
		dst.error = nil
	}
	dst.store_id = C.uint64_t(src.GetStoreId())
	dst.resolved_key_count = C.uint64_t(src.GetResolvedKeyCount())
	dst.current_commit_ts = C.uint64_t(src.GetCurrentCommitTs())
}

func FromReprResolveKvDataResponseGenerated(src *ResolveKvDataResponse) *recoverdatapbproto.ResolveKvDataResponse {
	if src == nil {
		return nil
	}
	out := &recoverdatapbproto.ResolveKvDataResponse{}
	if src.error != nil {
		out.Error = FromReprErrorGenerated(src.error)
	}
	out.StoreId = uint64(src.store_id)
	out.ResolvedKeyCount = uint64(src.resolved_key_count)
	out.CurrentCommitTs = uint64(src.current_commit_ts)
	return out
}

func NewReprWaitApplyRequestGenerated(arena *runtime.Arena, src *recoverdatapbproto.WaitApplyRequest) *WaitApplyRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*WaitApplyRequest)(arena.AllocZero(uintptr(C.sizeof_recover_data_WaitApplyRequest)))
	IntoReprWaitApplyRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprWaitApplyRequestGenerated(arena *runtime.Arena, dst *WaitApplyRequest, src *recoverdatapbproto.WaitApplyRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.store_id = C.uint64_t(src.GetStoreId())
}

func FromReprWaitApplyRequestGenerated(src *WaitApplyRequest) *recoverdatapbproto.WaitApplyRequest {
	if src == nil {
		return nil
	}
	out := &recoverdatapbproto.WaitApplyRequest{}
	out.StoreId = uint64(src.store_id)
	return out
}

func NewReprWaitApplyResponseGenerated(arena *runtime.Arena, src *recoverdatapbproto.WaitApplyResponse) *WaitApplyResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*WaitApplyResponse)(arena.AllocZero(uintptr(C.sizeof_recover_data_WaitApplyResponse)))
	IntoReprWaitApplyResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprWaitApplyResponseGenerated(arena *runtime.Arena, dst *WaitApplyResponse, src *recoverdatapbproto.WaitApplyResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetError(); value != nil {
		dst.error = NewReprErrorGenerated(arena, value)
	} else {
		dst.error = nil
	}
}

func FromReprWaitApplyResponseGenerated(src *WaitApplyResponse) *recoverdatapbproto.WaitApplyResponse {
	if src == nil {
		return nil
	}
	out := &recoverdatapbproto.WaitApplyResponse{}
	if src.error != nil {
		out.Error = FromReprErrorGenerated(src.error)
	}
	return out
}
