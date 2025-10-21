//go:build kvffi_gen
// +build kvffi_gen

package enginepb

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"
	metapbffi "github.com/pingcap/kvproto/ffi_out/go/metapb"
	raft_cmdpbffi "github.com/pingcap/kvproto/ffi_out/go/raft_cmdpb"
	raft_serverpbffi "github.com/pingcap/kvproto/ffi_out/go/raft_serverpb"
	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
	enginepbproto "github.com/pingcap/kvproto/pkg/enginepb"
	raft_cmdpbproto "github.com/pingcap/kvproto/pkg/raft_cmdpb"
	raft_serverpbproto "github.com/pingcap/kvproto/pkg/raft_serverpb"
)

func NewReprCommandRequestGenerated(arena *runtime.Arena, src *enginepbproto.CommandRequest) *CommandRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CommandRequest)(arena.AllocZero(uintptr(C.sizeof_enginepb_CommandRequest)))
	IntoReprCommandRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCommandRequestGenerated(arena *runtime.Arena, dst *CommandRequest, src *enginepbproto.CommandRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprCommandRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if values := src.GetRequests(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.raft_cmdpb_Request)(nil)))
		array := unsafe.Slice((**C.raft_cmdpb_Request)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.raft_cmdpb_Request)(unsafe.Pointer(raft_cmdpbffi.NewReprRequestGenerated(arena, value)))
		}
		dst.requests.data = (**C.raft_cmdpb_Request)(ptr)
		dst.requests.len = C.size_t(len(values))
		dst.requests.cap = C.size_t(len(values))
	}
	if value := src.GetAdminRequest(); value != nil {
		dst.admin_request = (*C.raft_cmdpb_AdminRequest)(unsafe.Pointer(raft_cmdpbffi.NewReprAdminRequestGenerated(arena, value)))
	} else {
		dst.admin_request = nil
	}
	if value := src.GetAdminResponse(); value != nil {
		dst.admin_response = (*C.raft_cmdpb_AdminResponse)(unsafe.Pointer(raft_cmdpbffi.NewReprAdminResponseGenerated(arena, value)))
	} else {
		dst.admin_response = nil
	}
}

func FromReprCommandRequestGenerated(src *CommandRequest) *enginepbproto.CommandRequest {
	if src == nil {
		return nil
	}
	out := &enginepbproto.CommandRequest{}
	if src.header != nil {
		out.Header = FromReprCommandRequestHeaderGenerated(src.header)
	}
	if src.requests.data != nil && src.requests.len > 0 {
		length := int(src.requests.len)
		ptrs := unsafe.Slice((**C.raft_cmdpb_Request)(unsafe.Pointer(src.requests.data)), length)
		out.Requests = make([]*raft_cmdpbproto.Request, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Requests = append(out.Requests, raft_cmdpbffi.FromReprRequestGenerated((*raft_cmdpbffi.Request)(unsafe.Pointer(ptr))))
		}
	}
	if src.admin_request != nil {
		out.AdminRequest = raft_cmdpbffi.FromReprAdminRequestGenerated((*raft_cmdpbffi.AdminRequest)(unsafe.Pointer(src.admin_request)))
	}
	if src.admin_response != nil {
		out.AdminResponse = raft_cmdpbffi.FromReprAdminResponseGenerated((*raft_cmdpbffi.AdminResponse)(unsafe.Pointer(src.admin_response)))
	}
	return out
}

func NewReprCommandRequestBatchGenerated(arena *runtime.Arena, src *enginepbproto.CommandRequestBatch) *CommandRequestBatch {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CommandRequestBatch)(arena.AllocZero(uintptr(C.sizeof_enginepb_CommandRequestBatch)))
	IntoReprCommandRequestBatchGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCommandRequestBatchGenerated(arena *runtime.Arena, dst *CommandRequestBatch, src *enginepbproto.CommandRequestBatch) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetRequests(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*CommandRequest)(nil)))
		array := unsafe.Slice((**CommandRequest)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprCommandRequestGenerated(arena, value)
		}
		dst.requests.data = (**CommandRequest)(ptr)
		dst.requests.len = C.size_t(len(values))
		dst.requests.cap = C.size_t(len(values))
	}
}

func FromReprCommandRequestBatchGenerated(src *CommandRequestBatch) *enginepbproto.CommandRequestBatch {
	if src == nil {
		return nil
	}
	out := &enginepbproto.CommandRequestBatch{}
	if src.requests.data != nil && src.requests.len > 0 {
		length := int(src.requests.len)
		ptrs := unsafe.Slice((**CommandRequest)(unsafe.Pointer(src.requests.data)), length)
		out.Requests = make([]*enginepbproto.CommandRequest, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Requests = append(out.Requests, FromReprCommandRequestGenerated(ptr))
		}
	}
	return out
}

func NewReprCommandRequestHeaderGenerated(arena *runtime.Arena, src *enginepbproto.CommandRequestHeader) *CommandRequestHeader {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CommandRequestHeader)(arena.AllocZero(uintptr(C.sizeof_enginepb_CommandRequestHeader)))
	IntoReprCommandRequestHeaderGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCommandRequestHeaderGenerated(arena *runtime.Arena, dst *CommandRequestHeader, src *enginepbproto.CommandRequestHeader) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
	dst.index = C.uint64_t(src.GetIndex())
	dst.term = C.uint64_t(src.GetTerm())
	dst.sync_log = C.bool(src.GetSyncLog())
	dst.destroy = C.bool(src.GetDestroy())
	if data, length := arena.AllocBytes(src.GetContext()); length > 0 {
		dst.context.data = (*C.uint8_t)(data)
		dst.context.len = C.size_t(length)
	}
}

func FromReprCommandRequestHeaderGenerated(src *CommandRequestHeader) *enginepbproto.CommandRequestHeader {
	if src == nil {
		return nil
	}
	out := &enginepbproto.CommandRequestHeader{}
	out.RegionId = uint64(src.region_id)
	out.Index = uint64(src.index)
	out.Term = uint64(src.term)
	out.SyncLog = bool(src.sync_log)
	out.Destroy = bool(src.destroy)
	out.Context = runtime.BytesFrom(unsafe.Pointer(src.context.data), int(src.context.len))
	return out
}

func NewReprCommandResponseGenerated(arena *runtime.Arena, src *enginepbproto.CommandResponse) *CommandResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CommandResponse)(arena.AllocZero(uintptr(C.sizeof_enginepb_CommandResponse)))
	IntoReprCommandResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCommandResponseGenerated(arena *runtime.Arena, dst *CommandResponse, src *enginepbproto.CommandResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprCommandResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetApplyState(); value != nil {
		dst.apply_state = (*C.raft_serverpb_RaftApplyState)(unsafe.Pointer(raft_serverpbffi.NewReprRaftApplyStateGenerated(arena, value)))
	} else {
		dst.apply_state = nil
	}
	dst.applied_term = C.uint64_t(src.GetAppliedTerm())
}

func FromReprCommandResponseGenerated(src *CommandResponse) *enginepbproto.CommandResponse {
	if src == nil {
		return nil
	}
	out := &enginepbproto.CommandResponse{}
	if src.header != nil {
		out.Header = FromReprCommandResponseHeaderGenerated(src.header)
	}
	if src.apply_state != nil {
		out.ApplyState = raft_serverpbffi.FromReprRaftApplyStateGenerated((*raft_serverpbffi.RaftApplyState)(unsafe.Pointer(src.apply_state)))
	}
	out.AppliedTerm = uint64(src.applied_term)
	return out
}

func NewReprCommandResponseBatchGenerated(arena *runtime.Arena, src *enginepbproto.CommandResponseBatch) *CommandResponseBatch {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CommandResponseBatch)(arena.AllocZero(uintptr(C.sizeof_enginepb_CommandResponseBatch)))
	IntoReprCommandResponseBatchGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCommandResponseBatchGenerated(arena *runtime.Arena, dst *CommandResponseBatch, src *enginepbproto.CommandResponseBatch) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetResponses(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*CommandResponse)(nil)))
		array := unsafe.Slice((**CommandResponse)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprCommandResponseGenerated(arena, value)
		}
		dst.responses.data = (**CommandResponse)(ptr)
		dst.responses.len = C.size_t(len(values))
		dst.responses.cap = C.size_t(len(values))
	}
}

func FromReprCommandResponseBatchGenerated(src *CommandResponseBatch) *enginepbproto.CommandResponseBatch {
	if src == nil {
		return nil
	}
	out := &enginepbproto.CommandResponseBatch{}
	if src.responses.data != nil && src.responses.len > 0 {
		length := int(src.responses.len)
		ptrs := unsafe.Slice((**CommandResponse)(unsafe.Pointer(src.responses.data)), length)
		out.Responses = make([]*enginepbproto.CommandResponse, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Responses = append(out.Responses, FromReprCommandResponseGenerated(ptr))
		}
	}
	return out
}

func NewReprCommandResponseHeaderGenerated(arena *runtime.Arena, src *enginepbproto.CommandResponseHeader) *CommandResponseHeader {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CommandResponseHeader)(arena.AllocZero(uintptr(C.sizeof_enginepb_CommandResponseHeader)))
	IntoReprCommandResponseHeaderGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCommandResponseHeaderGenerated(arena *runtime.Arena, dst *CommandResponseHeader, src *enginepbproto.CommandResponseHeader) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
	dst.destroyed = C.bool(src.GetDestroyed())
}

func FromReprCommandResponseHeaderGenerated(src *CommandResponseHeader) *enginepbproto.CommandResponseHeader {
	if src == nil {
		return nil
	}
	out := &enginepbproto.CommandResponseHeader{}
	out.RegionId = uint64(src.region_id)
	out.Destroyed = bool(src.destroyed)
	return out
}

func NewReprSnapshotDataGenerated(arena *runtime.Arena, src *enginepbproto.SnapshotData) *SnapshotData {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SnapshotData)(arena.AllocZero(uintptr(C.sizeof_enginepb_SnapshotData)))
	IntoReprSnapshotDataGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSnapshotDataGenerated(arena *runtime.Arena, dst *SnapshotData, src *enginepbproto.SnapshotData) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetCf()); length > 0 {
		dst.cf.data = (*C.char)(data)
		dst.cf.len = C.size_t(length)
	}
	dst.checksum = C.uint32_t(src.GetChecksum())
	if values := src.GetData(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.raft_serverpb_KeyValue)(nil)))
		array := unsafe.Slice((**C.raft_serverpb_KeyValue)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.raft_serverpb_KeyValue)(unsafe.Pointer(raft_serverpbffi.NewReprKeyValueGenerated(arena, value)))
		}
		dst.data.data = (**C.raft_serverpb_KeyValue)(ptr)
		dst.data.len = C.size_t(len(values))
		dst.data.cap = C.size_t(len(values))
	}
}

func FromReprSnapshotDataGenerated(src *SnapshotData) *enginepbproto.SnapshotData {
	if src == nil {
		return nil
	}
	out := &enginepbproto.SnapshotData{}
	out.Cf = runtime.StringFrom(unsafe.Pointer(src.cf.data), int(src.cf.len))
	out.Checksum = uint32(src.checksum)
	if src.data.data != nil && src.data.len > 0 {
		length := int(src.data.len)
		ptrs := unsafe.Slice((**C.raft_serverpb_KeyValue)(unsafe.Pointer(src.data.data)), length)
		out.Data = make([]*raft_serverpbproto.KeyValue, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Data = append(out.Data, raft_serverpbffi.FromReprKeyValueGenerated((*raft_serverpbffi.KeyValue)(unsafe.Pointer(ptr))))
		}
	}
	return out
}

func NewReprSnapshotDoneGenerated(arena *runtime.Arena, src *enginepbproto.SnapshotDone) *SnapshotDone {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SnapshotDone)(arena.AllocZero(uintptr(C.sizeof_enginepb_SnapshotDone)))
	IntoReprSnapshotDoneGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSnapshotDoneGenerated(arena *runtime.Arena, dst *SnapshotDone, src *enginepbproto.SnapshotDone) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprSnapshotDoneGenerated(src *SnapshotDone) *enginepbproto.SnapshotDone {
	if src == nil {
		return nil
	}
	out := &enginepbproto.SnapshotDone{}
	return out
}

func NewReprSnapshotRequestGenerated(arena *runtime.Arena, src *enginepbproto.SnapshotRequest) *SnapshotRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SnapshotRequest)(arena.AllocZero(uintptr(C.sizeof_enginepb_SnapshotRequest)))
	IntoReprSnapshotRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSnapshotRequestGenerated(arena *runtime.Arena, dst *SnapshotRequest, src *enginepbproto.SnapshotRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.chunk_case = 0
	switch value := src.GetChunk().(type) {
	case *enginepbproto.SnapshotRequest_State:
		dst.chunk_case = C.int32_t(1)
		if value.State != nil {
			dst.state = NewReprSnapshotStateGenerated(arena, value.State)
		} else {
			dst.state = nil
		}
	case *enginepbproto.SnapshotRequest_Data:
		dst.chunk_case = C.int32_t(2)
		if value.Data != nil {
			dst.data = NewReprSnapshotDataGenerated(arena, value.Data)
		} else {
			dst.data = nil
		}
	default:
		dst.chunk_case = 0
	}
}

func FromReprSnapshotRequestGenerated(src *SnapshotRequest) *enginepbproto.SnapshotRequest {
	if src == nil {
		return nil
	}
	out := &enginepbproto.SnapshotRequest{}
	switch int32(src.chunk_case) {
	case 1:
		out.Chunk = &enginepbproto.SnapshotRequest_State{
			State: FromReprSnapshotStateGenerated(src.state),
		}
	case 2:
		out.Chunk = &enginepbproto.SnapshotRequest_Data{
			Data: FromReprSnapshotDataGenerated(src.data),
		}
	}
	return out
}

func NewReprSnapshotStateGenerated(arena *runtime.Arena, src *enginepbproto.SnapshotState) *SnapshotState {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SnapshotState)(arena.AllocZero(uintptr(C.sizeof_enginepb_SnapshotState)))
	IntoReprSnapshotStateGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSnapshotStateGenerated(arena *runtime.Arena, dst *SnapshotState, src *enginepbproto.SnapshotState) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetRegion(); value != nil {
		dst.region = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
	} else {
		dst.region = nil
	}
	if value := src.GetPeer(); value != nil {
		dst.peer = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
	} else {
		dst.peer = nil
	}
	if value := src.GetApplyState(); value != nil {
		dst.apply_state = (*C.raft_serverpb_RaftApplyState)(unsafe.Pointer(raft_serverpbffi.NewReprRaftApplyStateGenerated(arena, value)))
	} else {
		dst.apply_state = nil
	}
}

func FromReprSnapshotStateGenerated(src *SnapshotState) *enginepbproto.SnapshotState {
	if src == nil {
		return nil
	}
	out := &enginepbproto.SnapshotState{}
	if src.region != nil {
		out.Region = metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(src.region)))
	}
	if src.peer != nil {
		out.Peer = metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(src.peer)))
	}
	if src.apply_state != nil {
		out.ApplyState = raft_serverpbffi.FromReprRaftApplyStateGenerated((*raft_serverpbffi.RaftApplyState)(unsafe.Pointer(src.apply_state)))
	}
	return out
}
