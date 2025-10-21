//go:build kvffi_gen
// +build kvffi_gen

package disaggregated

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"
	coprocessorffi "github.com/pingcap/kvproto/ffi_out/go/coprocessor"
	kvrpcpbffi "github.com/pingcap/kvproto/ffi_out/go/kvrpcpb"
	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
	coprocessorproto "github.com/pingcap/kvproto/pkg/coprocessor"
	disaggregatedproto "github.com/pingcap/kvproto/pkg/disaggregated"
	kvrpcpbproto "github.com/pingcap/kvproto/pkg/kvrpcpb"
)

func NewReprCancelDisaggTaskRequestGenerated(arena *runtime.Arena, src *disaggregatedproto.CancelDisaggTaskRequest) *CancelDisaggTaskRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CancelDisaggTaskRequest)(arena.AllocZero(uintptr(C.sizeof_disaggregated_CancelDisaggTaskRequest)))
	IntoReprCancelDisaggTaskRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCancelDisaggTaskRequestGenerated(arena *runtime.Arena, dst *CancelDisaggTaskRequest, src *disaggregatedproto.CancelDisaggTaskRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetMeta(); value != nil {
		dst.meta = NewReprDisaggTaskMetaGenerated(arena, value)
	} else {
		dst.meta = nil
	}
}

func FromReprCancelDisaggTaskRequestGenerated(src *CancelDisaggTaskRequest) *disaggregatedproto.CancelDisaggTaskRequest {
	if src == nil {
		return nil
	}
	out := &disaggregatedproto.CancelDisaggTaskRequest{}
	if src.meta != nil {
		out.Meta = FromReprDisaggTaskMetaGenerated(src.meta)
	}
	return out
}

func NewReprCancelDisaggTaskResponseGenerated(arena *runtime.Arena, src *disaggregatedproto.CancelDisaggTaskResponse) *CancelDisaggTaskResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CancelDisaggTaskResponse)(arena.AllocZero(uintptr(C.sizeof_disaggregated_CancelDisaggTaskResponse)))
	IntoReprCancelDisaggTaskResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCancelDisaggTaskResponseGenerated(arena *runtime.Arena, dst *CancelDisaggTaskResponse, src *disaggregatedproto.CancelDisaggTaskResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprCancelDisaggTaskResponseGenerated(src *CancelDisaggTaskResponse) *disaggregatedproto.CancelDisaggTaskResponse {
	if src == nil {
		return nil
	}
	out := &disaggregatedproto.CancelDisaggTaskResponse{}
	return out
}

func NewReprConflictGenerated(arena *runtime.Arena, src *disaggregatedproto.Conflict) *Conflict {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Conflict)(arena.AllocZero(uintptr(C.sizeof_disaggregated_Conflict)))
	IntoReprConflictGenerated(arena, ptr, src)
	return ptr
}

func IntoReprConflictGenerated(arena *runtime.Arena, dst *Conflict, src *disaggregatedproto.Conflict) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetReason()); length > 0 {
		dst.reason.data = (*C.char)(data)
		dst.reason.len = C.size_t(length)
	}
}

func FromReprConflictGenerated(src *Conflict) *disaggregatedproto.Conflict {
	if src == nil {
		return nil
	}
	out := &disaggregatedproto.Conflict{}
	out.Reason = runtime.StringFrom(unsafe.Pointer(src.reason.data), int(src.reason.len))
	return out
}

func NewReprDisaggReadErrorGenerated(arena *runtime.Arena, src *disaggregatedproto.DisaggReadError) *DisaggReadError {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DisaggReadError)(arena.AllocZero(uintptr(C.sizeof_disaggregated_DisaggReadError)))
	IntoReprDisaggReadErrorGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDisaggReadErrorGenerated(arena *runtime.Arena, dst *DisaggReadError, src *disaggregatedproto.DisaggReadError) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.code = C.int32_t(src.GetCode())
	if data, length := arena.AllocString(src.GetMsg()); length > 0 {
		dst.msg.data = (*C.char)(data)
		dst.msg.len = C.size_t(length)
	}
}

func FromReprDisaggReadErrorGenerated(src *DisaggReadError) *disaggregatedproto.DisaggReadError {
	if src == nil {
		return nil
	}
	out := &disaggregatedproto.DisaggReadError{}
	out.Code = int32(src.code)
	out.Msg = runtime.StringFrom(unsafe.Pointer(src.msg.data), int(src.msg.len))
	return out
}

func NewReprDisaggS3ConfigGenerated(arena *runtime.Arena, src *disaggregatedproto.DisaggS3Config) *DisaggS3Config {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DisaggS3Config)(arena.AllocZero(uintptr(C.sizeof_disaggregated_DisaggS3Config)))
	IntoReprDisaggS3ConfigGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDisaggS3ConfigGenerated(arena *runtime.Arena, dst *DisaggS3Config, src *disaggregatedproto.DisaggS3Config) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetBucket()); length > 0 {
		dst.bucket.data = (*C.char)(data)
		dst.bucket.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetRoot()); length > 0 {
		dst.root.data = (*C.char)(data)
		dst.root.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetEndpoint()); length > 0 {
		dst.endpoint.data = (*C.char)(data)
		dst.endpoint.len = C.size_t(length)
	}
}

func FromReprDisaggS3ConfigGenerated(src *DisaggS3Config) *disaggregatedproto.DisaggS3Config {
	if src == nil {
		return nil
	}
	out := &disaggregatedproto.DisaggS3Config{}
	out.Bucket = runtime.StringFrom(unsafe.Pointer(src.bucket.data), int(src.bucket.len))
	out.Root = runtime.StringFrom(unsafe.Pointer(src.root.data), int(src.root.len))
	out.Endpoint = runtime.StringFrom(unsafe.Pointer(src.endpoint.data), int(src.endpoint.len))
	return out
}

func NewReprDisaggTaskMetaGenerated(arena *runtime.Arena, src *disaggregatedproto.DisaggTaskMeta) *DisaggTaskMeta {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DisaggTaskMeta)(arena.AllocZero(uintptr(C.sizeof_disaggregated_DisaggTaskMeta)))
	IntoReprDisaggTaskMetaGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDisaggTaskMetaGenerated(arena *runtime.Arena, dst *DisaggTaskMeta, src *disaggregatedproto.DisaggTaskMeta) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.start_ts = C.uint64_t(src.GetStartTs())
	dst.query_ts = C.uint64_t(src.GetQueryTs())
	dst.server_id = C.uint64_t(src.GetServerId())
	dst.local_query_id = C.uint64_t(src.GetLocalQueryId())
	dst.task_id = C.int64_t(src.GetTaskId())
	if data, length := arena.AllocString(src.GetExecutorId()); length > 0 {
		dst.executor_id.data = (*C.char)(data)
		dst.executor_id.len = C.size_t(length)
	}
	dst.keyspace_id = C.uint32_t(src.GetKeyspaceId())
	dst.api_version = C.int32_t(int32(src.GetApiVersion()))
	dst.gather_id = C.int64_t(src.GetGatherId())
	dst.connection_id = C.uint64_t(src.GetConnectionId())
	if data, length := arena.AllocString(src.GetConnectionAlias()); length > 0 {
		dst.connection_alias.data = (*C.char)(data)
		dst.connection_alias.len = C.size_t(length)
	}
}

func FromReprDisaggTaskMetaGenerated(src *DisaggTaskMeta) *disaggregatedproto.DisaggTaskMeta {
	if src == nil {
		return nil
	}
	out := &disaggregatedproto.DisaggTaskMeta{}
	out.StartTs = uint64(src.start_ts)
	out.QueryTs = uint64(src.query_ts)
	out.ServerId = uint64(src.server_id)
	out.LocalQueryId = uint64(src.local_query_id)
	out.TaskId = int64(src.task_id)
	out.ExecutorId = runtime.StringFrom(unsafe.Pointer(src.executor_id.data), int(src.executor_id.len))
	out.KeyspaceId = uint32(src.keyspace_id)
	out.ApiVersion = kvrpcpbproto.APIVersion(int32(src.api_version))
	out.GatherId = int64(src.gather_id)
	out.ConnectionId = uint64(src.connection_id)
	out.ConnectionAlias = runtime.StringFrom(unsafe.Pointer(src.connection_alias.data), int(src.connection_alias.len))
	return out
}

func NewReprErrorLockedGenerated(arena *runtime.Arena, src *disaggregatedproto.ErrorLocked) *ErrorLocked {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ErrorLocked)(arena.AllocZero(uintptr(C.sizeof_disaggregated_ErrorLocked)))
	IntoReprErrorLockedGenerated(arena, ptr, src)
	return ptr
}

func IntoReprErrorLockedGenerated(arena *runtime.Arena, dst *ErrorLocked, src *disaggregatedproto.ErrorLocked) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetMsg()); length > 0 {
		dst.msg.data = (*C.char)(data)
		dst.msg.len = C.size_t(length)
	}
	if values := src.GetLocked(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.kvrpcpb_LockInfo)(nil)))
		array := unsafe.Slice((**C.kvrpcpb_LockInfo)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.kvrpcpb_LockInfo)(unsafe.Pointer(kvrpcpbffi.NewReprLockInfoGenerated(arena, value)))
		}
		dst.locked.data = (**C.kvrpcpb_LockInfo)(ptr)
		dst.locked.len = C.size_t(len(values))
		dst.locked.cap = C.size_t(len(values))
	}
}

func FromReprErrorLockedGenerated(src *ErrorLocked) *disaggregatedproto.ErrorLocked {
	if src == nil {
		return nil
	}
	out := &disaggregatedproto.ErrorLocked{}
	out.Msg = runtime.StringFrom(unsafe.Pointer(src.msg.data), int(src.msg.len))
	if src.locked.data != nil && src.locked.len > 0 {
		length := int(src.locked.len)
		ptrs := unsafe.Slice((**C.kvrpcpb_LockInfo)(unsafe.Pointer(src.locked.data)), length)
		out.Locked = make([]*kvrpcpbproto.LockInfo, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Locked = append(out.Locked, kvrpcpbffi.FromReprLockInfoGenerated((*kvrpcpbffi.LockInfo)(unsafe.Pointer(ptr))))
		}
	}
	return out
}

func NewReprErrorOtherGenerated(arena *runtime.Arena, src *disaggregatedproto.ErrorOther) *ErrorOther {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ErrorOther)(arena.AllocZero(uintptr(C.sizeof_disaggregated_ErrorOther)))
	IntoReprErrorOtherGenerated(arena, ptr, src)
	return ptr
}

func IntoReprErrorOtherGenerated(arena *runtime.Arena, dst *ErrorOther, src *disaggregatedproto.ErrorOther) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.code = C.int32_t(src.GetCode())
	if data, length := arena.AllocString(src.GetMsg()); length > 0 {
		dst.msg.data = (*C.char)(data)
		dst.msg.len = C.size_t(length)
	}
}

func FromReprErrorOtherGenerated(src *ErrorOther) *disaggregatedproto.ErrorOther {
	if src == nil {
		return nil
	}
	out := &disaggregatedproto.ErrorOther{}
	out.Code = int32(src.code)
	out.Msg = runtime.StringFrom(unsafe.Pointer(src.msg.data), int(src.msg.len))
	return out
}

func NewReprErrorRegionGenerated(arena *runtime.Arena, src *disaggregatedproto.ErrorRegion) *ErrorRegion {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ErrorRegion)(arena.AllocZero(uintptr(C.sizeof_disaggregated_ErrorRegion)))
	IntoReprErrorRegionGenerated(arena, ptr, src)
	return ptr
}

func IntoReprErrorRegionGenerated(arena *runtime.Arena, dst *ErrorRegion, src *disaggregatedproto.ErrorRegion) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetMsg()); length > 0 {
		dst.msg.data = (*C.char)(data)
		dst.msg.len = C.size_t(length)
	}
	if values := src.GetRegionIds(); len(values) > 0 {
		ptr := arena.AllocZero(uintptr(len(values)) * unsafe.Sizeof(C.uint64_t(0)))
		array := unsafe.Slice((*C.uint64_t)(ptr), len(values))
		for i, value := range values {
			array[i] = C.uint64_t(value)
		}
		dst.region_ids.data = (*C.uint64_t)(ptr)
		dst.region_ids.len = C.size_t(len(values))
		dst.region_ids.cap = C.size_t(len(values))
	}
}

func FromReprErrorRegionGenerated(src *ErrorRegion) *disaggregatedproto.ErrorRegion {
	if src == nil {
		return nil
	}
	out := &disaggregatedproto.ErrorRegion{}
	out.Msg = runtime.StringFrom(unsafe.Pointer(src.msg.data), int(src.msg.len))
	if src.region_ids.data != nil && src.region_ids.len > 0 {
		length := int(src.region_ids.len)
		values := unsafe.Slice((*C.uint64_t)(unsafe.Pointer(src.region_ids.data)), length)
		out.RegionIds = make([]uint64, 0, length)
		for _, value := range values {
			out.RegionIds = append(out.RegionIds, uint64(value))
		}
	}
	return out
}

func NewReprEstablishDisaggTaskErrorGenerated(arena *runtime.Arena, src *disaggregatedproto.EstablishDisaggTaskError) *EstablishDisaggTaskError {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*EstablishDisaggTaskError)(arena.AllocZero(uintptr(C.sizeof_disaggregated_EstablishDisaggTaskError)))
	IntoReprEstablishDisaggTaskErrorGenerated(arena, ptr, src)
	return ptr
}

func IntoReprEstablishDisaggTaskErrorGenerated(arena *runtime.Arena, dst *EstablishDisaggTaskError, src *disaggregatedproto.EstablishDisaggTaskError) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.errors_case = 0
	switch value := src.GetErrors().(type) {
	case *disaggregatedproto.EstablishDisaggTaskError_ErrorRegion:
		dst.errors_case = C.int32_t(1)
		if value.ErrorRegion != nil {
			dst.error_region = NewReprErrorRegionGenerated(arena, value.ErrorRegion)
		} else {
			dst.error_region = nil
		}
	case *disaggregatedproto.EstablishDisaggTaskError_ErrorLocked:
		dst.errors_case = C.int32_t(2)
		if value.ErrorLocked != nil {
			dst.error_locked = NewReprErrorLockedGenerated(arena, value.ErrorLocked)
		} else {
			dst.error_locked = nil
		}
	case *disaggregatedproto.EstablishDisaggTaskError_ErrorOther:
		dst.errors_case = C.int32_t(99)
		if value.ErrorOther != nil {
			dst.error_other = NewReprErrorOtherGenerated(arena, value.ErrorOther)
		} else {
			dst.error_other = nil
		}
	default:
		dst.errors_case = 0
	}
}

func FromReprEstablishDisaggTaskErrorGenerated(src *EstablishDisaggTaskError) *disaggregatedproto.EstablishDisaggTaskError {
	if src == nil {
		return nil
	}
	out := &disaggregatedproto.EstablishDisaggTaskError{}
	switch int32(src.errors_case) {
	case 1:
		out.Errors = &disaggregatedproto.EstablishDisaggTaskError_ErrorRegion{
			ErrorRegion: FromReprErrorRegionGenerated(src.error_region),
		}
	case 2:
		out.Errors = &disaggregatedproto.EstablishDisaggTaskError_ErrorLocked{
			ErrorLocked: FromReprErrorLockedGenerated(src.error_locked),
		}
	case 99:
		out.Errors = &disaggregatedproto.EstablishDisaggTaskError_ErrorOther{
			ErrorOther: FromReprErrorOtherGenerated(src.error_other),
		}
	}
	return out
}

func NewReprEstablishDisaggTaskRequestGenerated(arena *runtime.Arena, src *disaggregatedproto.EstablishDisaggTaskRequest) *EstablishDisaggTaskRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*EstablishDisaggTaskRequest)(arena.AllocZero(uintptr(C.sizeof_disaggregated_EstablishDisaggTaskRequest)))
	IntoReprEstablishDisaggTaskRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprEstablishDisaggTaskRequestGenerated(arena *runtime.Arena, dst *EstablishDisaggTaskRequest, src *disaggregatedproto.EstablishDisaggTaskRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetMeta(); value != nil {
		dst.meta = NewReprDisaggTaskMetaGenerated(arena, value)
	} else {
		dst.meta = nil
	}
	if data, length := arena.AllocString(src.GetAddress()); length > 0 {
		dst.address.data = (*C.char)(data)
		dst.address.len = C.size_t(length)
	}
	dst.timeout_s = C.int64_t(src.GetTimeoutS())
	if values := src.GetRegions(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.coprocessor_RegionInfo)(nil)))
		array := unsafe.Slice((**C.coprocessor_RegionInfo)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.coprocessor_RegionInfo)(unsafe.Pointer(coprocessorffi.NewReprRegionInfoGenerated(arena, value)))
		}
		dst.regions.data = (**C.coprocessor_RegionInfo)(ptr)
		dst.regions.len = C.size_t(len(values))
		dst.regions.cap = C.size_t(len(values))
	}
	dst.schema_ver = C.int64_t(src.GetSchemaVer())
	if values := src.GetTableRegions(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.coprocessor_TableRegions)(nil)))
		array := unsafe.Slice((**C.coprocessor_TableRegions)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.coprocessor_TableRegions)(unsafe.Pointer(coprocessorffi.NewReprTableRegionsGenerated(arena, value)))
		}
		dst.table_regions.data = (**C.coprocessor_TableRegions)(ptr)
		dst.table_regions.len = C.size_t(len(values))
		dst.table_regions.cap = C.size_t(len(values))
	}
	if data, length := arena.AllocBytes(src.GetEncodedPlan()); length > 0 {
		dst.encoded_plan.data = (*C.uint8_t)(data)
		dst.encoded_plan.len = C.size_t(length)
	}
}

func FromReprEstablishDisaggTaskRequestGenerated(src *EstablishDisaggTaskRequest) *disaggregatedproto.EstablishDisaggTaskRequest {
	if src == nil {
		return nil
	}
	out := &disaggregatedproto.EstablishDisaggTaskRequest{}
	if src.meta != nil {
		out.Meta = FromReprDisaggTaskMetaGenerated(src.meta)
	}
	out.Address = runtime.StringFrom(unsafe.Pointer(src.address.data), int(src.address.len))
	out.TimeoutS = int64(src.timeout_s)
	if src.regions.data != nil && src.regions.len > 0 {
		length := int(src.regions.len)
		ptrs := unsafe.Slice((**C.coprocessor_RegionInfo)(unsafe.Pointer(src.regions.data)), length)
		out.Regions = make([]*coprocessorproto.RegionInfo, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Regions = append(out.Regions, coprocessorffi.FromReprRegionInfoGenerated((*coprocessorffi.RegionInfo)(unsafe.Pointer(ptr))))
		}
	}
	out.SchemaVer = int64(src.schema_ver)
	if src.table_regions.data != nil && src.table_regions.len > 0 {
		length := int(src.table_regions.len)
		ptrs := unsafe.Slice((**C.coprocessor_TableRegions)(unsafe.Pointer(src.table_regions.data)), length)
		out.TableRegions = make([]*coprocessorproto.TableRegions, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.TableRegions = append(out.TableRegions, coprocessorffi.FromReprTableRegionsGenerated((*coprocessorffi.TableRegions)(unsafe.Pointer(ptr))))
		}
	}
	out.EncodedPlan = runtime.BytesFrom(unsafe.Pointer(src.encoded_plan.data), int(src.encoded_plan.len))
	return out
}

func NewReprEstablishDisaggTaskResponseGenerated(arena *runtime.Arena, src *disaggregatedproto.EstablishDisaggTaskResponse) *EstablishDisaggTaskResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*EstablishDisaggTaskResponse)(arena.AllocZero(uintptr(C.sizeof_disaggregated_EstablishDisaggTaskResponse)))
	IntoReprEstablishDisaggTaskResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprEstablishDisaggTaskResponseGenerated(arena *runtime.Arena, dst *EstablishDisaggTaskResponse, src *disaggregatedproto.EstablishDisaggTaskResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetError(); value != nil {
		dst.error = NewReprEstablishDisaggTaskErrorGenerated(arena, value)
	} else {
		dst.error = nil
	}
	dst.store_id = C.uint64_t(src.GetStoreId())
	if value := src.GetSnapshotId(); value != nil {
		dst.snapshot_id = NewReprDisaggTaskMetaGenerated(arena, value)
	} else {
		dst.snapshot_id = nil
	}
	runtime.SetBytesSlice(arena, unsafe.Pointer(&dst.tables), src.GetTables())
}

func FromReprEstablishDisaggTaskResponseGenerated(src *EstablishDisaggTaskResponse) *disaggregatedproto.EstablishDisaggTaskResponse {
	if src == nil {
		return nil
	}
	out := &disaggregatedproto.EstablishDisaggTaskResponse{}
	if src.error != nil {
		out.Error = FromReprEstablishDisaggTaskErrorGenerated(src.error)
	}
	out.StoreId = uint64(src.store_id)
	if src.snapshot_id != nil {
		out.SnapshotId = FromReprDisaggTaskMetaGenerated(src.snapshot_id)
	}
	out.Tables = runtime.CopyBytesSlice(unsafe.Pointer(&src.tables))
	return out
}

func NewReprFetchDisaggPagesRequestGenerated(arena *runtime.Arena, src *disaggregatedproto.FetchDisaggPagesRequest) *FetchDisaggPagesRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*FetchDisaggPagesRequest)(arena.AllocZero(uintptr(C.sizeof_disaggregated_FetchDisaggPagesRequest)))
	IntoReprFetchDisaggPagesRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprFetchDisaggPagesRequestGenerated(arena *runtime.Arena, dst *FetchDisaggPagesRequest, src *disaggregatedproto.FetchDisaggPagesRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetSnapshotId(); value != nil {
		dst.snapshot_id = NewReprDisaggTaskMetaGenerated(arena, value)
	} else {
		dst.snapshot_id = nil
	}
	dst.table_id = C.int64_t(src.GetTableId())
	dst.segment_id = C.uint64_t(src.GetSegmentId())
	if values := src.GetPageIds(); len(values) > 0 {
		ptr := arena.AllocZero(uintptr(len(values)) * unsafe.Sizeof(C.uint64_t(0)))
		array := unsafe.Slice((*C.uint64_t)(ptr), len(values))
		for i, value := range values {
			array[i] = C.uint64_t(value)
		}
		dst.page_ids.data = (*C.uint64_t)(ptr)
		dst.page_ids.len = C.size_t(len(values))
		dst.page_ids.cap = C.size_t(len(values))
	}
}

func FromReprFetchDisaggPagesRequestGenerated(src *FetchDisaggPagesRequest) *disaggregatedproto.FetchDisaggPagesRequest {
	if src == nil {
		return nil
	}
	out := &disaggregatedproto.FetchDisaggPagesRequest{}
	if src.snapshot_id != nil {
		out.SnapshotId = FromReprDisaggTaskMetaGenerated(src.snapshot_id)
	}
	out.TableId = int64(src.table_id)
	out.SegmentId = uint64(src.segment_id)
	if src.page_ids.data != nil && src.page_ids.len > 0 {
		length := int(src.page_ids.len)
		values := unsafe.Slice((*C.uint64_t)(unsafe.Pointer(src.page_ids.data)), length)
		out.PageIds = make([]uint64, 0, length)
		for _, value := range values {
			out.PageIds = append(out.PageIds, uint64(value))
		}
	}
	return out
}

func NewReprGetDisaggConfigRequestGenerated(arena *runtime.Arena, src *disaggregatedproto.GetDisaggConfigRequest) *GetDisaggConfigRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetDisaggConfigRequest)(arena.AllocZero(uintptr(C.sizeof_disaggregated_GetDisaggConfigRequest)))
	IntoReprGetDisaggConfigRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetDisaggConfigRequestGenerated(arena *runtime.Arena, dst *GetDisaggConfigRequest, src *disaggregatedproto.GetDisaggConfigRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprGetDisaggConfigRequestGenerated(src *GetDisaggConfigRequest) *disaggregatedproto.GetDisaggConfigRequest {
	if src == nil {
		return nil
	}
	out := &disaggregatedproto.GetDisaggConfigRequest{}
	return out
}

func NewReprGetDisaggConfigResponseGenerated(arena *runtime.Arena, src *disaggregatedproto.GetDisaggConfigResponse) *GetDisaggConfigResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetDisaggConfigResponse)(arena.AllocZero(uintptr(C.sizeof_disaggregated_GetDisaggConfigResponse)))
	IntoReprGetDisaggConfigResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetDisaggConfigResponseGenerated(arena *runtime.Arena, dst *GetDisaggConfigResponse, src *disaggregatedproto.GetDisaggConfigResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetS3Config(); value != nil {
		dst.s3_config = NewReprDisaggS3ConfigGenerated(arena, value)
	} else {
		dst.s3_config = nil
	}
}

func FromReprGetDisaggConfigResponseGenerated(src *GetDisaggConfigResponse) *disaggregatedproto.GetDisaggConfigResponse {
	if src == nil {
		return nil
	}
	out := &disaggregatedproto.GetDisaggConfigResponse{}
	if src.s3_config != nil {
		out.S3Config = FromReprDisaggS3ConfigGenerated(src.s3_config)
	}
	return out
}

func NewReprNotOwnerGenerated(arena *runtime.Arena, src *disaggregatedproto.NotOwner) *NotOwner {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*NotOwner)(arena.AllocZero(uintptr(C.sizeof_disaggregated_NotOwner)))
	IntoReprNotOwnerGenerated(arena, ptr, src)
	return ptr
}

func IntoReprNotOwnerGenerated(arena *runtime.Arena, dst *NotOwner, src *disaggregatedproto.NotOwner) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprNotOwnerGenerated(src *NotOwner) *disaggregatedproto.NotOwner {
	if src == nil {
		return nil
	}
	out := &disaggregatedproto.NotOwner{}
	return out
}

func NewReprPagesPacketGenerated(arena *runtime.Arena, src *disaggregatedproto.PagesPacket) *PagesPacket {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*PagesPacket)(arena.AllocZero(uintptr(C.sizeof_disaggregated_PagesPacket)))
	IntoReprPagesPacketGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPagesPacketGenerated(arena *runtime.Arena, dst *PagesPacket, src *disaggregatedproto.PagesPacket) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetError(); value != nil {
		dst.error = NewReprDisaggReadErrorGenerated(arena, value)
	} else {
		dst.error = nil
	}
	runtime.SetBytesSlice(arena, unsafe.Pointer(&dst.pages), src.GetPages())
	runtime.SetBytesSlice(arena, unsafe.Pointer(&dst.chunks), src.GetChunks())
	runtime.SetBytesSlice(arena, unsafe.Pointer(&dst.summaries), src.GetSummaries())
}

func FromReprPagesPacketGenerated(src *PagesPacket) *disaggregatedproto.PagesPacket {
	if src == nil {
		return nil
	}
	out := &disaggregatedproto.PagesPacket{}
	if src.error != nil {
		out.Error = FromReprDisaggReadErrorGenerated(src.error)
	}
	out.Pages = runtime.CopyBytesSlice(unsafe.Pointer(&src.pages))
	out.Chunks = runtime.CopyBytesSlice(unsafe.Pointer(&src.chunks))
	out.Summaries = runtime.CopyBytesSlice(unsafe.Pointer(&src.summaries))
	return out
}

func NewReprS3LockResultGenerated(arena *runtime.Arena, src *disaggregatedproto.S3LockResult) *S3LockResult {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*S3LockResult)(arena.AllocZero(uintptr(C.sizeof_disaggregated_S3LockResult)))
	IntoReprS3LockResultGenerated(arena, ptr, src)
	return ptr
}

func IntoReprS3LockResultGenerated(arena *runtime.Arena, dst *S3LockResult, src *disaggregatedproto.S3LockResult) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.error_case = 0
	switch value := src.GetError().(type) {
	case *disaggregatedproto.S3LockResult_Success:
		dst.error_case = C.int32_t(1)
		if value.Success != nil {
			dst.success = NewReprSuccessGenerated(arena, value.Success)
		} else {
			dst.success = nil
		}
	case *disaggregatedproto.S3LockResult_NotOwner:
		dst.error_case = C.int32_t(2)
		if value.NotOwner != nil {
			dst.not_owner = NewReprNotOwnerGenerated(arena, value.NotOwner)
		} else {
			dst.not_owner = nil
		}
	case *disaggregatedproto.S3LockResult_Conflict:
		dst.error_case = C.int32_t(3)
		if value.Conflict != nil {
			dst.conflict = NewReprConflictGenerated(arena, value.Conflict)
		} else {
			dst.conflict = nil
		}
	default:
		dst.error_case = 0
	}
}

func FromReprS3LockResultGenerated(src *S3LockResult) *disaggregatedproto.S3LockResult {
	if src == nil {
		return nil
	}
	out := &disaggregatedproto.S3LockResult{}
	switch int32(src.error_case) {
	case 1:
		out.Error = &disaggregatedproto.S3LockResult_Success{
			Success: FromReprSuccessGenerated(src.success),
		}
	case 2:
		out.Error = &disaggregatedproto.S3LockResult_NotOwner{
			NotOwner: FromReprNotOwnerGenerated(src.not_owner),
		}
	case 3:
		out.Error = &disaggregatedproto.S3LockResult_Conflict{
			Conflict: FromReprConflictGenerated(src.conflict),
		}
	}
	return out
}

func NewReprSuccessGenerated(arena *runtime.Arena, src *disaggregatedproto.Success) *Success {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Success)(arena.AllocZero(uintptr(C.sizeof_disaggregated_Success)))
	IntoReprSuccessGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSuccessGenerated(arena *runtime.Arena, dst *Success, src *disaggregatedproto.Success) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprSuccessGenerated(src *Success) *disaggregatedproto.Success {
	if src == nil {
		return nil
	}
	out := &disaggregatedproto.Success{}
	return out
}

func NewReprTryAddLockRequestGenerated(arena *runtime.Arena, src *disaggregatedproto.TryAddLockRequest) *TryAddLockRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TryAddLockRequest)(arena.AllocZero(uintptr(C.sizeof_disaggregated_TryAddLockRequest)))
	IntoReprTryAddLockRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprTryAddLockRequestGenerated(arena *runtime.Arena, dst *TryAddLockRequest, src *disaggregatedproto.TryAddLockRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetDataFileKey()); length > 0 {
		dst.data_file_key.data = (*C.uint8_t)(data)
		dst.data_file_key.len = C.size_t(length)
	}
	dst.lock_store_id = C.uint64_t(src.GetLockStoreId())
	dst.lock_seq = C.uint64_t(src.GetLockSeq())
}

func FromReprTryAddLockRequestGenerated(src *TryAddLockRequest) *disaggregatedproto.TryAddLockRequest {
	if src == nil {
		return nil
	}
	out := &disaggregatedproto.TryAddLockRequest{}
	out.DataFileKey = runtime.BytesFrom(unsafe.Pointer(src.data_file_key.data), int(src.data_file_key.len))
	out.LockStoreId = uint64(src.lock_store_id)
	out.LockSeq = uint64(src.lock_seq)
	return out
}

func NewReprTryAddLockResponseGenerated(arena *runtime.Arena, src *disaggregatedproto.TryAddLockResponse) *TryAddLockResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TryAddLockResponse)(arena.AllocZero(uintptr(C.sizeof_disaggregated_TryAddLockResponse)))
	IntoReprTryAddLockResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprTryAddLockResponseGenerated(arena *runtime.Arena, dst *TryAddLockResponse, src *disaggregatedproto.TryAddLockResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetResult(); value != nil {
		dst.result = NewReprS3LockResultGenerated(arena, value)
	} else {
		dst.result = nil
	}
}

func FromReprTryAddLockResponseGenerated(src *TryAddLockResponse) *disaggregatedproto.TryAddLockResponse {
	if src == nil {
		return nil
	}
	out := &disaggregatedproto.TryAddLockResponse{}
	if src.result != nil {
		out.Result = FromReprS3LockResultGenerated(src.result)
	}
	return out
}

func NewReprTryMarkDeleteRequestGenerated(arena *runtime.Arena, src *disaggregatedproto.TryMarkDeleteRequest) *TryMarkDeleteRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TryMarkDeleteRequest)(arena.AllocZero(uintptr(C.sizeof_disaggregated_TryMarkDeleteRequest)))
	IntoReprTryMarkDeleteRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprTryMarkDeleteRequestGenerated(arena *runtime.Arena, dst *TryMarkDeleteRequest, src *disaggregatedproto.TryMarkDeleteRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetDataFileKey()); length > 0 {
		dst.data_file_key.data = (*C.uint8_t)(data)
		dst.data_file_key.len = C.size_t(length)
	}
}

func FromReprTryMarkDeleteRequestGenerated(src *TryMarkDeleteRequest) *disaggregatedproto.TryMarkDeleteRequest {
	if src == nil {
		return nil
	}
	out := &disaggregatedproto.TryMarkDeleteRequest{}
	out.DataFileKey = runtime.BytesFrom(unsafe.Pointer(src.data_file_key.data), int(src.data_file_key.len))
	return out
}

func NewReprTryMarkDeleteResponseGenerated(arena *runtime.Arena, src *disaggregatedproto.TryMarkDeleteResponse) *TryMarkDeleteResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TryMarkDeleteResponse)(arena.AllocZero(uintptr(C.sizeof_disaggregated_TryMarkDeleteResponse)))
	IntoReprTryMarkDeleteResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprTryMarkDeleteResponseGenerated(arena *runtime.Arena, dst *TryMarkDeleteResponse, src *disaggregatedproto.TryMarkDeleteResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetResult(); value != nil {
		dst.result = NewReprS3LockResultGenerated(arena, value)
	} else {
		dst.result = nil
	}
}

func FromReprTryMarkDeleteResponseGenerated(src *TryMarkDeleteResponse) *disaggregatedproto.TryMarkDeleteResponse {
	if src == nil {
		return nil
	}
	out := &disaggregatedproto.TryMarkDeleteResponse{}
	if src.result != nil {
		out.Result = FromReprS3LockResultGenerated(src.result)
	}
	return out
}
