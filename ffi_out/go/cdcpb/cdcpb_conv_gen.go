//go:build kvffi_gen
// +build kvffi_gen

package cdcpb

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"
	errorpbffi "github.com/pingcap/kvproto/ffi_out/go/errorpb"
	metapbffi "github.com/pingcap/kvproto/ffi_out/go/metapb"
	raft_cmdpbffi "github.com/pingcap/kvproto/ffi_out/go/raft_cmdpb"
	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
	cdcpbproto "github.com/pingcap/kvproto/pkg/cdcpb"
	kvrpcpbproto "github.com/pingcap/kvproto/pkg/kvrpcpb"
)

func NewReprChangeDataEventGenerated(arena *runtime.Arena, src *cdcpbproto.ChangeDataEvent) *ChangeDataEvent {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ChangeDataEvent)(arena.AllocZero(uintptr(C.sizeof_cdcpb_ChangeDataEvent)))
	IntoReprChangeDataEventGenerated(arena, ptr, src)
	return ptr
}

func IntoReprChangeDataEventGenerated(arena *runtime.Arena, dst *ChangeDataEvent, src *cdcpbproto.ChangeDataEvent) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetEvents(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*Event)(nil)))
		array := unsafe.Slice((**Event)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprEventGenerated(arena, value)
		}
		dst.events.data = (**Event)(ptr)
		dst.events.len = C.size_t(len(values))
		dst.events.cap = C.size_t(len(values))
	}
	if value := src.GetResolvedTs(); value != nil {
		dst.resolved_ts = NewReprResolvedTsGenerated(arena, value)
	} else {
		dst.resolved_ts = nil
	}
}

func FromReprChangeDataEventGenerated(src *ChangeDataEvent) *cdcpbproto.ChangeDataEvent {
	if src == nil {
		return nil
	}
	out := &cdcpbproto.ChangeDataEvent{}
	if src.events.data != nil && src.events.len > 0 {
		length := int(src.events.len)
		ptrs := unsafe.Slice((**Event)(unsafe.Pointer(src.events.data)), length)
		out.Events = make([]*cdcpbproto.Event, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Events = append(out.Events, FromReprEventGenerated(ptr))
		}
	}
	if src.resolved_ts != nil {
		out.ResolvedTs = FromReprResolvedTsGenerated(src.resolved_ts)
	}
	return out
}

func NewReprChangeDataRequestGenerated(arena *runtime.Arena, src *cdcpbproto.ChangeDataRequest) *ChangeDataRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ChangeDataRequest)(arena.AllocZero(uintptr(C.sizeof_cdcpb_ChangeDataRequest)))
	IntoReprChangeDataRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprChangeDataRequestGenerated(arena *runtime.Arena, dst *ChangeDataRequest, src *cdcpbproto.ChangeDataRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
	if value := src.GetRegionEpoch(); value != nil {
		dst.region_epoch = (*C.metapb_RegionEpoch)(unsafe.Pointer(metapbffi.NewReprRegionEpochGenerated(arena, value)))
	} else {
		dst.region_epoch = nil
	}
	dst.checkpoint_ts = C.uint64_t(src.GetCheckpointTs())
	if data, length := arena.AllocBytes(src.GetStartKey()); length > 0 {
		dst.start_key.data = (*C.uint8_t)(data)
		dst.start_key.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetEndKey()); length > 0 {
		dst.end_key.data = (*C.uint8_t)(data)
		dst.end_key.len = C.size_t(length)
	}
	dst.request_id = C.uint64_t(src.GetRequestId())
	dst.extra_op = C.int32_t(int32(src.GetExtraOp()))
	dst.kv_api = C.int32_t(int32(src.GetKvApi()))
	dst.filter_loop = C.bool(src.GetFilterLoop())
	dst.request_case = 0
	switch value := src.GetRequest().(type) {
	case *cdcpbproto.ChangeDataRequest_Register_:
		dst.request_case = C.int32_t(9)
		if value.Register != nil {
			dst.register_field = NewReprChangeDataRequest_RegisterGenerated(arena, value.Register)
		} else {
			dst.register_field = nil
		}
	case *cdcpbproto.ChangeDataRequest_NotifyTxnStatus_:
		dst.request_case = C.int32_t(10)
		if value.NotifyTxnStatus != nil {
			dst.notify_txn_status = NewReprChangeDataRequest_NotifyTxnStatusGenerated(arena, value.NotifyTxnStatus)
		} else {
			dst.notify_txn_status = nil
		}
	case *cdcpbproto.ChangeDataRequest_Deregister_:
		dst.request_case = C.int32_t(13)
		if value.Deregister != nil {
			dst.deregister = NewReprChangeDataRequest_DeregisterGenerated(arena, value.Deregister)
		} else {
			dst.deregister = nil
		}
	default:
		dst.request_case = 0
	}
}

func FromReprChangeDataRequestGenerated(src *ChangeDataRequest) *cdcpbproto.ChangeDataRequest {
	if src == nil {
		return nil
	}
	out := &cdcpbproto.ChangeDataRequest{}
	if src.header != nil {
		out.Header = FromReprHeaderGenerated(src.header)
	}
	out.RegionId = uint64(src.region_id)
	if src.region_epoch != nil {
		out.RegionEpoch = metapbffi.FromReprRegionEpochGenerated((*metapbffi.RegionEpoch)(unsafe.Pointer(src.region_epoch)))
	}
	out.CheckpointTs = uint64(src.checkpoint_ts)
	out.StartKey = runtime.BytesFrom(unsafe.Pointer(src.start_key.data), int(src.start_key.len))
	out.EndKey = runtime.BytesFrom(unsafe.Pointer(src.end_key.data), int(src.end_key.len))
	out.RequestId = uint64(src.request_id)
	out.ExtraOp = kvrpcpbproto.ExtraOp(int32(src.extra_op))
	out.KvApi = cdcpbproto.ChangeDataRequest_KvAPI(int32(src.kv_api))
	out.FilterLoop = bool(src.filter_loop)
	switch int32(src.request_case) {
	case 9:
		out.Request = &cdcpbproto.ChangeDataRequest_Register_{
			Register: FromReprChangeDataRequest_RegisterGenerated(src.register_field),
		}
	case 10:
		out.Request = &cdcpbproto.ChangeDataRequest_NotifyTxnStatus_{
			NotifyTxnStatus: FromReprChangeDataRequest_NotifyTxnStatusGenerated(src.notify_txn_status),
		}
	case 13:
		out.Request = &cdcpbproto.ChangeDataRequest_Deregister_{
			Deregister: FromReprChangeDataRequest_DeregisterGenerated(src.deregister),
		}
	}
	return out
}

func NewReprChangeDataRequest_DeregisterGenerated(arena *runtime.Arena, src *cdcpbproto.ChangeDataRequest_Deregister) *ChangeDataRequest_Deregister {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ChangeDataRequest_Deregister)(arena.AllocZero(uintptr(C.sizeof_cdcpb_ChangeDataRequest_Deregister)))
	IntoReprChangeDataRequest_DeregisterGenerated(arena, ptr, src)
	return ptr
}

func IntoReprChangeDataRequest_DeregisterGenerated(arena *runtime.Arena, dst *ChangeDataRequest_Deregister, src *cdcpbproto.ChangeDataRequest_Deregister) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprChangeDataRequest_DeregisterGenerated(src *ChangeDataRequest_Deregister) *cdcpbproto.ChangeDataRequest_Deregister {
	if src == nil {
		return nil
	}
	out := &cdcpbproto.ChangeDataRequest_Deregister{}
	return out
}

func NewReprChangeDataRequest_NotifyTxnStatusGenerated(arena *runtime.Arena, src *cdcpbproto.ChangeDataRequest_NotifyTxnStatus) *ChangeDataRequest_NotifyTxnStatus {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ChangeDataRequest_NotifyTxnStatus)(arena.AllocZero(uintptr(C.sizeof_cdcpb_ChangeDataRequest_NotifyTxnStatus)))
	IntoReprChangeDataRequest_NotifyTxnStatusGenerated(arena, ptr, src)
	return ptr
}

func IntoReprChangeDataRequest_NotifyTxnStatusGenerated(arena *runtime.Arena, dst *ChangeDataRequest_NotifyTxnStatus, src *cdcpbproto.ChangeDataRequest_NotifyTxnStatus) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetTxnStatus(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*TxnStatus)(nil)))
		array := unsafe.Slice((**TxnStatus)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprTxnStatusGenerated(arena, value)
		}
		dst.txn_status.data = (**TxnStatus)(ptr)
		dst.txn_status.len = C.size_t(len(values))
		dst.txn_status.cap = C.size_t(len(values))
	}
}

func FromReprChangeDataRequest_NotifyTxnStatusGenerated(src *ChangeDataRequest_NotifyTxnStatus) *cdcpbproto.ChangeDataRequest_NotifyTxnStatus {
	if src == nil {
		return nil
	}
	out := &cdcpbproto.ChangeDataRequest_NotifyTxnStatus{}
	if src.txn_status.data != nil && src.txn_status.len > 0 {
		length := int(src.txn_status.len)
		ptrs := unsafe.Slice((**TxnStatus)(unsafe.Pointer(src.txn_status.data)), length)
		out.TxnStatus = make([]*cdcpbproto.TxnStatus, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.TxnStatus = append(out.TxnStatus, FromReprTxnStatusGenerated(ptr))
		}
	}
	return out
}

func NewReprChangeDataRequest_RegisterGenerated(arena *runtime.Arena, src *cdcpbproto.ChangeDataRequest_Register) *ChangeDataRequest_Register {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ChangeDataRequest_Register)(arena.AllocZero(uintptr(C.sizeof_cdcpb_ChangeDataRequest_Register)))
	IntoReprChangeDataRequest_RegisterGenerated(arena, ptr, src)
	return ptr
}

func IntoReprChangeDataRequest_RegisterGenerated(arena *runtime.Arena, dst *ChangeDataRequest_Register, src *cdcpbproto.ChangeDataRequest_Register) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprChangeDataRequest_RegisterGenerated(src *ChangeDataRequest_Register) *cdcpbproto.ChangeDataRequest_Register {
	if src == nil {
		return nil
	}
	out := &cdcpbproto.ChangeDataRequest_Register{}
	return out
}

func NewReprClusterIDMismatchGenerated(arena *runtime.Arena, src *cdcpbproto.ClusterIDMismatch) *ClusterIDMismatch {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ClusterIDMismatch)(arena.AllocZero(uintptr(C.sizeof_cdcpb_ClusterIDMismatch)))
	IntoReprClusterIDMismatchGenerated(arena, ptr, src)
	return ptr
}

func IntoReprClusterIDMismatchGenerated(arena *runtime.Arena, dst *ClusterIDMismatch, src *cdcpbproto.ClusterIDMismatch) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.current = C.uint64_t(src.GetCurrent())
	dst.request = C.uint64_t(src.GetRequest())
}

func FromReprClusterIDMismatchGenerated(src *ClusterIDMismatch) *cdcpbproto.ClusterIDMismatch {
	if src == nil {
		return nil
	}
	out := &cdcpbproto.ClusterIDMismatch{}
	out.Current = uint64(src.current)
	out.Request = uint64(src.request)
	return out
}

func NewReprCompatibilityGenerated(arena *runtime.Arena, src *cdcpbproto.Compatibility) *Compatibility {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Compatibility)(arena.AllocZero(uintptr(C.sizeof_cdcpb_Compatibility)))
	IntoReprCompatibilityGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCompatibilityGenerated(arena *runtime.Arena, dst *Compatibility, src *cdcpbproto.Compatibility) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetRequiredVersion()); length > 0 {
		dst.required_version.data = (*C.char)(data)
		dst.required_version.len = C.size_t(length)
	}
}

func FromReprCompatibilityGenerated(src *Compatibility) *cdcpbproto.Compatibility {
	if src == nil {
		return nil
	}
	out := &cdcpbproto.Compatibility{}
	out.RequiredVersion = runtime.StringFrom(unsafe.Pointer(src.required_version.data), int(src.required_version.len))
	return out
}

func NewReprCongestedGenerated(arena *runtime.Arena, src *cdcpbproto.Congested) *Congested {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Congested)(arena.AllocZero(uintptr(C.sizeof_cdcpb_Congested)))
	IntoReprCongestedGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCongestedGenerated(arena *runtime.Arena, dst *Congested, src *cdcpbproto.Congested) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
}

func FromReprCongestedGenerated(src *Congested) *cdcpbproto.Congested {
	if src == nil {
		return nil
	}
	out := &cdcpbproto.Congested{}
	out.RegionId = uint64(src.region_id)
	return out
}

func NewReprDuplicateRequestGenerated(arena *runtime.Arena, src *cdcpbproto.DuplicateRequest) *DuplicateRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DuplicateRequest)(arena.AllocZero(uintptr(C.sizeof_cdcpb_DuplicateRequest)))
	IntoReprDuplicateRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDuplicateRequestGenerated(arena *runtime.Arena, dst *DuplicateRequest, src *cdcpbproto.DuplicateRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
}

func FromReprDuplicateRequestGenerated(src *DuplicateRequest) *cdcpbproto.DuplicateRequest {
	if src == nil {
		return nil
	}
	out := &cdcpbproto.DuplicateRequest{}
	out.RegionId = uint64(src.region_id)
	return out
}

func NewReprErrorGenerated(arena *runtime.Arena, src *cdcpbproto.Error) *Error {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Error)(arena.AllocZero(uintptr(C.sizeof_cdcpb_Error)))
	IntoReprErrorGenerated(arena, ptr, src)
	return ptr
}

func IntoReprErrorGenerated(arena *runtime.Arena, dst *Error, src *cdcpbproto.Error) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetNotLeader(); value != nil {
		dst.not_leader = (*C.errorpb_NotLeader)(unsafe.Pointer(errorpbffi.NewReprNotLeaderGenerated(arena, value)))
	} else {
		dst.not_leader = nil
	}
	if value := src.GetRegionNotFound(); value != nil {
		dst.region_not_found = (*C.errorpb_RegionNotFound)(unsafe.Pointer(errorpbffi.NewReprRegionNotFoundGenerated(arena, value)))
	} else {
		dst.region_not_found = nil
	}
	if value := src.GetEpochNotMatch(); value != nil {
		dst.epoch_not_match = (*C.errorpb_EpochNotMatch)(unsafe.Pointer(errorpbffi.NewReprEpochNotMatchGenerated(arena, value)))
	} else {
		dst.epoch_not_match = nil
	}
	if value := src.GetDuplicateRequest(); value != nil {
		dst.duplicate_request = NewReprDuplicateRequestGenerated(arena, value)
	} else {
		dst.duplicate_request = nil
	}
	if value := src.GetCompatibility(); value != nil {
		dst.compatibility = NewReprCompatibilityGenerated(arena, value)
	} else {
		dst.compatibility = nil
	}
	if value := src.GetClusterIdMismatch(); value != nil {
		dst.cluster_id_mismatch = NewReprClusterIDMismatchGenerated(arena, value)
	} else {
		dst.cluster_id_mismatch = nil
	}
	if value := src.GetServerIsBusy(); value != nil {
		dst.server_is_busy = (*C.errorpb_ServerIsBusy)(unsafe.Pointer(errorpbffi.NewReprServerIsBusyGenerated(arena, value)))
	} else {
		dst.server_is_busy = nil
	}
	if value := src.GetCongested(); value != nil {
		dst.congested = NewReprCongestedGenerated(arena, value)
	} else {
		dst.congested = nil
	}
}

func FromReprErrorGenerated(src *Error) *cdcpbproto.Error {
	if src == nil {
		return nil
	}
	out := &cdcpbproto.Error{}
	if src.not_leader != nil {
		out.NotLeader = errorpbffi.FromReprNotLeaderGenerated((*errorpbffi.NotLeader)(unsafe.Pointer(src.not_leader)))
	}
	if src.region_not_found != nil {
		out.RegionNotFound = errorpbffi.FromReprRegionNotFoundGenerated((*errorpbffi.RegionNotFound)(unsafe.Pointer(src.region_not_found)))
	}
	if src.epoch_not_match != nil {
		out.EpochNotMatch = errorpbffi.FromReprEpochNotMatchGenerated((*errorpbffi.EpochNotMatch)(unsafe.Pointer(src.epoch_not_match)))
	}
	if src.duplicate_request != nil {
		out.DuplicateRequest = FromReprDuplicateRequestGenerated(src.duplicate_request)
	}
	if src.compatibility != nil {
		out.Compatibility = FromReprCompatibilityGenerated(src.compatibility)
	}
	if src.cluster_id_mismatch != nil {
		out.ClusterIdMismatch = FromReprClusterIDMismatchGenerated(src.cluster_id_mismatch)
	}
	if src.server_is_busy != nil {
		out.ServerIsBusy = errorpbffi.FromReprServerIsBusyGenerated((*errorpbffi.ServerIsBusy)(unsafe.Pointer(src.server_is_busy)))
	}
	if src.congested != nil {
		out.Congested = FromReprCongestedGenerated(src.congested)
	}
	return out
}

func NewReprEventGenerated(arena *runtime.Arena, src *cdcpbproto.Event) *Event {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Event)(arena.AllocZero(uintptr(C.sizeof_cdcpb_Event)))
	IntoReprEventGenerated(arena, ptr, src)
	return ptr
}

func IntoReprEventGenerated(arena *runtime.Arena, dst *Event, src *cdcpbproto.Event) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
	dst.index = C.uint64_t(src.GetIndex())
	dst.request_id = C.uint64_t(src.GetRequestId())
	dst.event_case = 0
	switch value := src.GetEvent().(type) {
	case *cdcpbproto.Event_Entries_:
		dst.event_case = C.int32_t(3)
		if value.Entries != nil {
			dst.entries = NewReprEvent_EntriesGenerated(arena, value.Entries)
		} else {
			dst.entries = nil
		}
	case *cdcpbproto.Event_Admin_:
		dst.event_case = C.int32_t(4)
		if value.Admin != nil {
			dst.admin = NewReprEvent_AdminGenerated(arena, value.Admin)
		} else {
			dst.admin = nil
		}
	case *cdcpbproto.Event_Error:
		dst.event_case = C.int32_t(5)
		if value.Error != nil {
			dst.error = NewReprErrorGenerated(arena, value.Error)
		} else {
			dst.error = nil
		}
	case *cdcpbproto.Event_ResolvedTs:
		dst.event_case = C.int32_t(6)
		dst.resolved_ts = C.uint64_t(value.ResolvedTs)
	case *cdcpbproto.Event_LongTxn_:
		dst.event_case = C.int32_t(8)
		if value.LongTxn != nil {
			dst.long_txn = NewReprEvent_LongTxnGenerated(arena, value.LongTxn)
		} else {
			dst.long_txn = nil
		}
	default:
		dst.event_case = 0
	}
}

func FromReprEventGenerated(src *Event) *cdcpbproto.Event {
	if src == nil {
		return nil
	}
	out := &cdcpbproto.Event{}
	out.RegionId = uint64(src.region_id)
	out.Index = uint64(src.index)
	out.RequestId = uint64(src.request_id)
	switch int32(src.event_case) {
	case 3:
		out.Event = &cdcpbproto.Event_Entries_{
			Entries: FromReprEvent_EntriesGenerated(src.entries),
		}
	case 4:
		out.Event = &cdcpbproto.Event_Admin_{
			Admin: FromReprEvent_AdminGenerated(src.admin),
		}
	case 5:
		out.Event = &cdcpbproto.Event_Error{
			Error: FromReprErrorGenerated(src.error),
		}
	case 6:
		out.Event = &cdcpbproto.Event_ResolvedTs{
			ResolvedTs: uint64(src.resolved_ts),
		}
	case 8:
		out.Event = &cdcpbproto.Event_LongTxn_{
			LongTxn: FromReprEvent_LongTxnGenerated(src.long_txn),
		}
	}
	return out
}

func NewReprEvent_AdminGenerated(arena *runtime.Arena, src *cdcpbproto.Event_Admin) *Event_Admin {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Event_Admin)(arena.AllocZero(uintptr(C.sizeof_cdcpb_Event_Admin)))
	IntoReprEvent_AdminGenerated(arena, ptr, src)
	return ptr
}

func IntoReprEvent_AdminGenerated(arena *runtime.Arena, dst *Event_Admin, src *cdcpbproto.Event_Admin) {
	if arena == nil || dst == nil || src == nil {
		return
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

func FromReprEvent_AdminGenerated(src *Event_Admin) *cdcpbproto.Event_Admin {
	if src == nil {
		return nil
	}
	out := &cdcpbproto.Event_Admin{}
	if src.admin_request != nil {
		out.AdminRequest = raft_cmdpbffi.FromReprAdminRequestGenerated((*raft_cmdpbffi.AdminRequest)(unsafe.Pointer(src.admin_request)))
	}
	if src.admin_response != nil {
		out.AdminResponse = raft_cmdpbffi.FromReprAdminResponseGenerated((*raft_cmdpbffi.AdminResponse)(unsafe.Pointer(src.admin_response)))
	}
	return out
}

func NewReprEvent_EntriesGenerated(arena *runtime.Arena, src *cdcpbproto.Event_Entries) *Event_Entries {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Event_Entries)(arena.AllocZero(uintptr(C.sizeof_cdcpb_Event_Entries)))
	IntoReprEvent_EntriesGenerated(arena, ptr, src)
	return ptr
}

func IntoReprEvent_EntriesGenerated(arena *runtime.Arena, dst *Event_Entries, src *cdcpbproto.Event_Entries) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetEntries(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*Event_Row)(nil)))
		array := unsafe.Slice((**Event_Row)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprEvent_RowGenerated(arena, value)
		}
		dst.entries.data = (**Event_Row)(ptr)
		dst.entries.len = C.size_t(len(values))
		dst.entries.cap = C.size_t(len(values))
	}
}

func FromReprEvent_EntriesGenerated(src *Event_Entries) *cdcpbproto.Event_Entries {
	if src == nil {
		return nil
	}
	out := &cdcpbproto.Event_Entries{}
	if src.entries.data != nil && src.entries.len > 0 {
		length := int(src.entries.len)
		ptrs := unsafe.Slice((**Event_Row)(unsafe.Pointer(src.entries.data)), length)
		out.Entries = make([]*cdcpbproto.Event_Row, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Entries = append(out.Entries, FromReprEvent_RowGenerated(ptr))
		}
	}
	return out
}

func NewReprEvent_LongTxnGenerated(arena *runtime.Arena, src *cdcpbproto.Event_LongTxn) *Event_LongTxn {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Event_LongTxn)(arena.AllocZero(uintptr(C.sizeof_cdcpb_Event_LongTxn)))
	IntoReprEvent_LongTxnGenerated(arena, ptr, src)
	return ptr
}

func IntoReprEvent_LongTxnGenerated(arena *runtime.Arena, dst *Event_LongTxn, src *cdcpbproto.Event_LongTxn) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetTxnInfo(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*TxnInfo)(nil)))
		array := unsafe.Slice((**TxnInfo)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprTxnInfoGenerated(arena, value)
		}
		dst.txn_info.data = (**TxnInfo)(ptr)
		dst.txn_info.len = C.size_t(len(values))
		dst.txn_info.cap = C.size_t(len(values))
	}
}

func FromReprEvent_LongTxnGenerated(src *Event_LongTxn) *cdcpbproto.Event_LongTxn {
	if src == nil {
		return nil
	}
	out := &cdcpbproto.Event_LongTxn{}
	if src.txn_info.data != nil && src.txn_info.len > 0 {
		length := int(src.txn_info.len)
		ptrs := unsafe.Slice((**TxnInfo)(unsafe.Pointer(src.txn_info.data)), length)
		out.TxnInfo = make([]*cdcpbproto.TxnInfo, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.TxnInfo = append(out.TxnInfo, FromReprTxnInfoGenerated(ptr))
		}
	}
	return out
}

func NewReprEvent_RowGenerated(arena *runtime.Arena, src *cdcpbproto.Event_Row) *Event_Row {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Event_Row)(arena.AllocZero(uintptr(C.sizeof_cdcpb_Event_Row)))
	IntoReprEvent_RowGenerated(arena, ptr, src)
	return ptr
}

func IntoReprEvent_RowGenerated(arena *runtime.Arena, dst *Event_Row, src *cdcpbproto.Event_Row) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.start_ts = C.uint64_t(src.GetStartTs())
	dst.commit_ts = C.uint64_t(src.GetCommitTs())
	dst.type_field = C.int32_t(int32(src.GetType()))
	dst.op_type = C.int32_t(int32(src.GetOpType()))
	if data, length := arena.AllocBytes(src.GetKey()); length > 0 {
		dst.key.data = (*C.uint8_t)(data)
		dst.key.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetValue()); length > 0 {
		dst.value.data = (*C.uint8_t)(data)
		dst.value.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetOldValue()); length > 0 {
		dst.old_value.data = (*C.uint8_t)(data)
		dst.old_value.len = C.size_t(length)
	}
	dst.expire_ts_unix_secs = C.uint64_t(src.GetExpireTsUnixSecs())
	dst.txn_source = C.uint64_t(src.GetTxnSource())
	dst.generation = C.uint64_t(src.GetGeneration())
}

func FromReprEvent_RowGenerated(src *Event_Row) *cdcpbproto.Event_Row {
	if src == nil {
		return nil
	}
	out := &cdcpbproto.Event_Row{}
	out.StartTs = uint64(src.start_ts)
	out.CommitTs = uint64(src.commit_ts)
	out.Type = cdcpbproto.Event_LogType(int32(src.type_field))
	out.OpType = cdcpbproto.Event_Row_OpType(int32(src.op_type))
	out.Key = runtime.BytesFrom(unsafe.Pointer(src.key.data), int(src.key.len))
	out.Value = runtime.BytesFrom(unsafe.Pointer(src.value.data), int(src.value.len))
	out.OldValue = runtime.BytesFrom(unsafe.Pointer(src.old_value.data), int(src.old_value.len))
	out.ExpireTsUnixSecs = uint64(src.expire_ts_unix_secs)
	out.TxnSource = uint64(src.txn_source)
	out.Generation = uint64(src.generation)
	return out
}

func NewReprHeaderGenerated(arena *runtime.Arena, src *cdcpbproto.Header) *Header {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Header)(arena.AllocZero(uintptr(C.sizeof_cdcpb_Header)))
	IntoReprHeaderGenerated(arena, ptr, src)
	return ptr
}

func IntoReprHeaderGenerated(arena *runtime.Arena, dst *Header, src *cdcpbproto.Header) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.cluster_id = C.uint64_t(src.GetClusterId())
	if data, length := arena.AllocString(src.GetTicdcVersion()); length > 0 {
		dst.ticdc_version.data = (*C.char)(data)
		dst.ticdc_version.len = C.size_t(length)
	}
}

func FromReprHeaderGenerated(src *Header) *cdcpbproto.Header {
	if src == nil {
		return nil
	}
	out := &cdcpbproto.Header{}
	out.ClusterId = uint64(src.cluster_id)
	out.TicdcVersion = runtime.StringFrom(unsafe.Pointer(src.ticdc_version.data), int(src.ticdc_version.len))
	return out
}

func NewReprResolvedTsGenerated(arena *runtime.Arena, src *cdcpbproto.ResolvedTs) *ResolvedTs {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ResolvedTs)(arena.AllocZero(uintptr(C.sizeof_cdcpb_ResolvedTs)))
	IntoReprResolvedTsGenerated(arena, ptr, src)
	return ptr
}

func IntoReprResolvedTsGenerated(arena *runtime.Arena, dst *ResolvedTs, src *cdcpbproto.ResolvedTs) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetRegions(); len(values) > 0 {
		ptr := arena.AllocZero(uintptr(len(values)) * unsafe.Sizeof(C.uint64_t(0)))
		array := unsafe.Slice((*C.uint64_t)(ptr), len(values))
		for i, value := range values {
			array[i] = C.uint64_t(value)
		}
		dst.regions.data = (*C.uint64_t)(ptr)
		dst.regions.len = C.size_t(len(values))
		dst.regions.cap = C.size_t(len(values))
	}
	dst.ts = C.uint64_t(src.GetTs())
	dst.request_id = C.uint64_t(src.GetRequestId())
}

func FromReprResolvedTsGenerated(src *ResolvedTs) *cdcpbproto.ResolvedTs {
	if src == nil {
		return nil
	}
	out := &cdcpbproto.ResolvedTs{}
	if src.regions.data != nil && src.regions.len > 0 {
		length := int(src.regions.len)
		values := unsafe.Slice((*C.uint64_t)(unsafe.Pointer(src.regions.data)), length)
		out.Regions = make([]uint64, 0, length)
		for _, value := range values {
			out.Regions = append(out.Regions, uint64(value))
		}
	}
	out.Ts = uint64(src.ts)
	out.RequestId = uint64(src.request_id)
	return out
}

func NewReprTxnInfoGenerated(arena *runtime.Arena, src *cdcpbproto.TxnInfo) *TxnInfo {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TxnInfo)(arena.AllocZero(uintptr(C.sizeof_cdcpb_TxnInfo)))
	IntoReprTxnInfoGenerated(arena, ptr, src)
	return ptr
}

func IntoReprTxnInfoGenerated(arena *runtime.Arena, dst *TxnInfo, src *cdcpbproto.TxnInfo) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.start_ts = C.uint64_t(src.GetStartTs())
	if data, length := arena.AllocBytes(src.GetPrimary()); length > 0 {
		dst.primary.data = (*C.uint8_t)(data)
		dst.primary.len = C.size_t(length)
	}
}

func FromReprTxnInfoGenerated(src *TxnInfo) *cdcpbproto.TxnInfo {
	if src == nil {
		return nil
	}
	out := &cdcpbproto.TxnInfo{}
	out.StartTs = uint64(src.start_ts)
	out.Primary = runtime.BytesFrom(unsafe.Pointer(src.primary.data), int(src.primary.len))
	return out
}

func NewReprTxnStatusGenerated(arena *runtime.Arena, src *cdcpbproto.TxnStatus) *TxnStatus {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TxnStatus)(arena.AllocZero(uintptr(C.sizeof_cdcpb_TxnStatus)))
	IntoReprTxnStatusGenerated(arena, ptr, src)
	return ptr
}

func IntoReprTxnStatusGenerated(arena *runtime.Arena, dst *TxnStatus, src *cdcpbproto.TxnStatus) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.start_ts = C.uint64_t(src.GetStartTs())
	dst.min_commit_ts = C.uint64_t(src.GetMinCommitTs())
	dst.commit_ts = C.uint64_t(src.GetCommitTs())
	dst.is_rolled_back = C.bool(src.GetIsRolledBack())
}

func FromReprTxnStatusGenerated(src *TxnStatus) *cdcpbproto.TxnStatus {
	if src == nil {
		return nil
	}
	out := &cdcpbproto.TxnStatus{}
	out.StartTs = uint64(src.start_ts)
	out.MinCommitTs = uint64(src.min_commit_ts)
	out.CommitTs = uint64(src.commit_ts)
	out.IsRolledBack = bool(src.is_rolled_back)
	return out
}
