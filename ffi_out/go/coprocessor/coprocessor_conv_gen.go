//go:build kvffi_gen
// +build kvffi_gen

package coprocessor

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"
	errorpbffi "github.com/pingcap/kvproto/ffi_out/go/errorpb"
	kvrpcpbffi "github.com/pingcap/kvproto/ffi_out/go/kvrpcpb"
	metapbffi "github.com/pingcap/kvproto/ffi_out/go/metapb"
	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
	coprocessorproto "github.com/pingcap/kvproto/pkg/coprocessor"
	metapbproto "github.com/pingcap/kvproto/pkg/metapb"
	sharedbytes "github.com/pingcap/kvproto/pkg/sharedbytes"
)

func NewReprBatchRequestGenerated(arena *runtime.Arena, src *coprocessorproto.BatchRequest) *BatchRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*BatchRequest)(arena.AllocZero(uintptr(C.sizeof_coprocessor_BatchRequest)))
	IntoReprBatchRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprBatchRequestGenerated(arena *runtime.Arena, dst *BatchRequest, src *coprocessorproto.BatchRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetContext(); value != nil {
		dst.context = (*C.kvrpcpb_Context)(unsafe.Pointer(kvrpcpbffi.NewReprContextGenerated(arena, value)))
	} else {
		dst.context = nil
	}
	dst.tp = C.int64_t(src.GetTp())
	if data, length := arena.AllocBytes(src.GetData()); length > 0 {
		dst.data.data = (*C.uint8_t)(data)
		dst.data.len = C.size_t(length)
	}
	if values := src.GetRegions(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*RegionInfo)(nil)))
		array := unsafe.Slice((**RegionInfo)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprRegionInfoGenerated(arena, value)
		}
		dst.regions.data = (**RegionInfo)(ptr)
		dst.regions.len = C.size_t(len(values))
		dst.regions.cap = C.size_t(len(values))
	}
	dst.start_ts = C.uint64_t(src.GetStartTs())
	dst.schema_ver = C.int64_t(src.GetSchemaVer())
	if values := src.GetTableRegions(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*TableRegions)(nil)))
		array := unsafe.Slice((**TableRegions)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprTableRegionsGenerated(arena, value)
		}
		dst.table_regions.data = (**TableRegions)(ptr)
		dst.table_regions.len = C.size_t(len(values))
		dst.table_regions.cap = C.size_t(len(values))
	}
	if data, length := arena.AllocString(src.GetLogId()); length > 0 {
		dst.log_id.data = (*C.char)(data)
		dst.log_id.len = C.size_t(length)
	}
	dst.connection_id = C.uint64_t(src.GetConnectionId())
	if data, length := arena.AllocString(src.GetConnectionAlias()); length > 0 {
		dst.connection_alias.data = (*C.char)(data)
		dst.connection_alias.len = C.size_t(length)
	}
	if values := src.GetTableShardInfos(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*TableShardInfos)(nil)))
		array := unsafe.Slice((**TableShardInfos)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprTableShardInfosGenerated(arena, value)
		}
		dst.table_shard_infos.data = (**TableShardInfos)(ptr)
		dst.table_shard_infos.len = C.size_t(len(values))
		dst.table_shard_infos.cap = C.size_t(len(values))
	}
}

func FromReprBatchRequestGenerated(src *BatchRequest) *coprocessorproto.BatchRequest {
	if src == nil {
		return nil
	}
	out := &coprocessorproto.BatchRequest{}
	if src.context != nil {
		out.Context = kvrpcpbffi.FromReprContextGenerated((*kvrpcpbffi.Context)(unsafe.Pointer(src.context)))
	}
	out.Tp = int64(src.tp)
	out.Data = runtime.BytesFrom(unsafe.Pointer(src.data.data), int(src.data.len))
	if src.regions.data != nil && src.regions.len > 0 {
		length := int(src.regions.len)
		ptrs := unsafe.Slice((**RegionInfo)(unsafe.Pointer(src.regions.data)), length)
		out.Regions = make([]*coprocessorproto.RegionInfo, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Regions = append(out.Regions, FromReprRegionInfoGenerated(ptr))
		}
	}
	out.StartTs = uint64(src.start_ts)
	out.SchemaVer = int64(src.schema_ver)
	if src.table_regions.data != nil && src.table_regions.len > 0 {
		length := int(src.table_regions.len)
		ptrs := unsafe.Slice((**TableRegions)(unsafe.Pointer(src.table_regions.data)), length)
		out.TableRegions = make([]*coprocessorproto.TableRegions, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.TableRegions = append(out.TableRegions, FromReprTableRegionsGenerated(ptr))
		}
	}
	out.LogId = runtime.StringFrom(unsafe.Pointer(src.log_id.data), int(src.log_id.len))
	out.ConnectionId = uint64(src.connection_id)
	out.ConnectionAlias = runtime.StringFrom(unsafe.Pointer(src.connection_alias.data), int(src.connection_alias.len))
	if src.table_shard_infos.data != nil && src.table_shard_infos.len > 0 {
		length := int(src.table_shard_infos.len)
		ptrs := unsafe.Slice((**TableShardInfos)(unsafe.Pointer(src.table_shard_infos.data)), length)
		out.TableShardInfos = make([]*coprocessorproto.TableShardInfos, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.TableShardInfos = append(out.TableShardInfos, FromReprTableShardInfosGenerated(ptr))
		}
	}
	return out
}

func NewReprBatchResponseGenerated(arena *runtime.Arena, src *coprocessorproto.BatchResponse) *BatchResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*BatchResponse)(arena.AllocZero(uintptr(C.sizeof_coprocessor_BatchResponse)))
	IntoReprBatchResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprBatchResponseGenerated(arena *runtime.Arena, dst *BatchResponse, src *coprocessorproto.BatchResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes([]byte(src.Data)); length > 0 {
		dst.data.data = (*C.uint8_t)(data)
		dst.data.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetOtherError()); length > 0 {
		dst.other_error.data = (*C.char)(data)
		dst.other_error.len = C.size_t(length)
	}
	if value := src.GetExecDetails(); value != nil {
		dst.exec_details = (*C.kvrpcpb_ExecDetails)(unsafe.Pointer(kvrpcpbffi.NewReprExecDetailsGenerated(arena, value)))
	} else {
		dst.exec_details = nil
	}
	if values := src.GetRetryRegions(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.metapb_Region)(nil)))
		array := unsafe.Slice((**C.metapb_Region)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
		}
		dst.retry_regions.data = (**C.metapb_Region)(ptr)
		dst.retry_regions.len = C.size_t(len(values))
		dst.retry_regions.cap = C.size_t(len(values))
	}
	if values := src.GetRetryShards(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*ShardInfo)(nil)))
		array := unsafe.Slice((**ShardInfo)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprShardInfoGenerated(arena, value)
		}
		dst.retry_shards.data = (**ShardInfo)(ptr)
		dst.retry_shards.len = C.size_t(len(values))
		dst.retry_shards.cap = C.size_t(len(values))
	}
}

func FromReprBatchResponseGenerated(src *BatchResponse) *coprocessorproto.BatchResponse {
	if src == nil {
		return nil
	}
	out := &coprocessorproto.BatchResponse{}
	out.Data = sharedbytes.SharedBytes(runtime.BytesFrom(unsafe.Pointer(src.data.data), int(src.data.len)))
	out.OtherError = runtime.StringFrom(unsafe.Pointer(src.other_error.data), int(src.other_error.len))
	if src.exec_details != nil {
		out.ExecDetails = kvrpcpbffi.FromReprExecDetailsGenerated((*kvrpcpbffi.ExecDetails)(unsafe.Pointer(src.exec_details)))
	}
	if src.retry_regions.data != nil && src.retry_regions.len > 0 {
		length := int(src.retry_regions.len)
		ptrs := unsafe.Slice((**C.metapb_Region)(unsafe.Pointer(src.retry_regions.data)), length)
		out.RetryRegions = make([]*metapbproto.Region, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.RetryRegions = append(out.RetryRegions, metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(ptr))))
		}
	}
	if src.retry_shards.data != nil && src.retry_shards.len > 0 {
		length := int(src.retry_shards.len)
		ptrs := unsafe.Slice((**ShardInfo)(unsafe.Pointer(src.retry_shards.data)), length)
		out.RetryShards = make([]*coprocessorproto.ShardInfo, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.RetryShards = append(out.RetryShards, FromReprShardInfoGenerated(ptr))
		}
	}
	return out
}

func NewReprDelegateRequestGenerated(arena *runtime.Arena, src *coprocessorproto.DelegateRequest) *DelegateRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DelegateRequest)(arena.AllocZero(uintptr(C.sizeof_coprocessor_DelegateRequest)))
	IntoReprDelegateRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDelegateRequestGenerated(arena *runtime.Arena, dst *DelegateRequest, src *coprocessorproto.DelegateRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetContext(); value != nil {
		dst.context = (*C.kvrpcpb_Context)(unsafe.Pointer(kvrpcpbffi.NewReprContextGenerated(arena, value)))
	} else {
		dst.context = nil
	}
	dst.start_ts = C.uint64_t(src.GetStartTs())
	if values := src.GetRanges(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*KeyRange)(nil)))
		array := unsafe.Slice((**KeyRange)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprKeyRangeGenerated(arena, value)
		}
		dst.ranges.data = (**KeyRange)(ptr)
		dst.ranges.len = C.size_t(len(values))
		dst.ranges.cap = C.size_t(len(values))
	}
	dst.mem_table_sequence = C.uint64_t(src.GetMemTableSequence())
	dst.snapshot_sequence = C.uint64_t(src.GetSnapshotSequence())
}

func FromReprDelegateRequestGenerated(src *DelegateRequest) *coprocessorproto.DelegateRequest {
	if src == nil {
		return nil
	}
	out := &coprocessorproto.DelegateRequest{}
	if src.context != nil {
		out.Context = kvrpcpbffi.FromReprContextGenerated((*kvrpcpbffi.Context)(unsafe.Pointer(src.context)))
	}
	out.StartTs = uint64(src.start_ts)
	if src.ranges.data != nil && src.ranges.len > 0 {
		length := int(src.ranges.len)
		ptrs := unsafe.Slice((**KeyRange)(unsafe.Pointer(src.ranges.data)), length)
		out.Ranges = make([]*coprocessorproto.KeyRange, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Ranges = append(out.Ranges, FromReprKeyRangeGenerated(ptr))
		}
	}
	out.MemTableSequence = uint64(src.mem_table_sequence)
	out.SnapshotSequence = uint64(src.snapshot_sequence)
	return out
}

func NewReprDelegateResponseGenerated(arena *runtime.Arena, src *coprocessorproto.DelegateResponse) *DelegateResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DelegateResponse)(arena.AllocZero(uintptr(C.sizeof_coprocessor_DelegateResponse)))
	IntoReprDelegateResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDelegateResponseGenerated(arena *runtime.Arena, dst *DelegateResponse, src *coprocessorproto.DelegateResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetMemTableData()); length > 0 {
		dst.mem_table_data.data = (*C.uint8_t)(data)
		dst.mem_table_data.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetSnapshot()); length > 0 {
		dst.snapshot.data = (*C.uint8_t)(data)
		dst.snapshot.len = C.size_t(length)
	}
	if value := src.GetRegionError(); value != nil {
		dst.region_error = (*C.errorpb_Error)(unsafe.Pointer(errorpbffi.NewReprErrorGenerated(arena, value)))
	} else {
		dst.region_error = nil
	}
	if value := src.GetLocked(); value != nil {
		dst.locked = (*C.kvrpcpb_LockInfo)(unsafe.Pointer(kvrpcpbffi.NewReprLockInfoGenerated(arena, value)))
	} else {
		dst.locked = nil
	}
	if data, length := arena.AllocString(src.GetOtherError()); length > 0 {
		dst.other_error.data = (*C.char)(data)
		dst.other_error.len = C.size_t(length)
	}
	dst.mem_table_sequence = C.uint64_t(src.GetMemTableSequence())
}

func FromReprDelegateResponseGenerated(src *DelegateResponse) *coprocessorproto.DelegateResponse {
	if src == nil {
		return nil
	}
	out := &coprocessorproto.DelegateResponse{}
	out.MemTableData = runtime.BytesFrom(unsafe.Pointer(src.mem_table_data.data), int(src.mem_table_data.len))
	out.Snapshot = runtime.BytesFrom(unsafe.Pointer(src.snapshot.data), int(src.snapshot.len))
	if src.region_error != nil {
		out.RegionError = errorpbffi.FromReprErrorGenerated((*errorpbffi.Error)(unsafe.Pointer(src.region_error)))
	}
	if src.locked != nil {
		out.Locked = kvrpcpbffi.FromReprLockInfoGenerated((*kvrpcpbffi.LockInfo)(unsafe.Pointer(src.locked)))
	}
	out.OtherError = runtime.StringFrom(unsafe.Pointer(src.other_error.data), int(src.other_error.len))
	out.MemTableSequence = uint64(src.mem_table_sequence)
	return out
}

func NewReprKeyRangeGenerated(arena *runtime.Arena, src *coprocessorproto.KeyRange) *KeyRange {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*KeyRange)(arena.AllocZero(uintptr(C.sizeof_coprocessor_KeyRange)))
	IntoReprKeyRangeGenerated(arena, ptr, src)
	return ptr
}

func IntoReprKeyRangeGenerated(arena *runtime.Arena, dst *KeyRange, src *coprocessorproto.KeyRange) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetStart()); length > 0 {
		dst.start.data = (*C.uint8_t)(data)
		dst.start.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetEnd()); length > 0 {
		dst.end.data = (*C.uint8_t)(data)
		dst.end.len = C.size_t(length)
	}
}

func FromReprKeyRangeGenerated(src *KeyRange) *coprocessorproto.KeyRange {
	if src == nil {
		return nil
	}
	out := &coprocessorproto.KeyRange{}
	out.Start = runtime.BytesFrom(unsafe.Pointer(src.start.data), int(src.start.len))
	out.End = runtime.BytesFrom(unsafe.Pointer(src.end.data), int(src.end.len))
	return out
}

func NewReprRegionInfoGenerated(arena *runtime.Arena, src *coprocessorproto.RegionInfo) *RegionInfo {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RegionInfo)(arena.AllocZero(uintptr(C.sizeof_coprocessor_RegionInfo)))
	IntoReprRegionInfoGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionInfoGenerated(arena *runtime.Arena, dst *RegionInfo, src *coprocessorproto.RegionInfo) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
	if value := src.GetRegionEpoch(); value != nil {
		dst.region_epoch = (*C.metapb_RegionEpoch)(unsafe.Pointer(metapbffi.NewReprRegionEpochGenerated(arena, value)))
	} else {
		dst.region_epoch = nil
	}
	if values := src.GetRanges(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*KeyRange)(nil)))
		array := unsafe.Slice((**KeyRange)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprKeyRangeGenerated(arena, value)
		}
		dst.ranges.data = (**KeyRange)(ptr)
		dst.ranges.len = C.size_t(len(values))
		dst.ranges.cap = C.size_t(len(values))
	}
}

func FromReprRegionInfoGenerated(src *RegionInfo) *coprocessorproto.RegionInfo {
	if src == nil {
		return nil
	}
	out := &coprocessorproto.RegionInfo{}
	out.RegionId = uint64(src.region_id)
	if src.region_epoch != nil {
		out.RegionEpoch = metapbffi.FromReprRegionEpochGenerated((*metapbffi.RegionEpoch)(unsafe.Pointer(src.region_epoch)))
	}
	if src.ranges.data != nil && src.ranges.len > 0 {
		length := int(src.ranges.len)
		ptrs := unsafe.Slice((**KeyRange)(unsafe.Pointer(src.ranges.data)), length)
		out.Ranges = make([]*coprocessorproto.KeyRange, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Ranges = append(out.Ranges, FromReprKeyRangeGenerated(ptr))
		}
	}
	return out
}

func NewReprRequestGenerated(arena *runtime.Arena, src *coprocessorproto.Request) *Request {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Request)(arena.AllocZero(uintptr(C.sizeof_coprocessor_Request)))
	IntoReprRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRequestGenerated(arena *runtime.Arena, dst *Request, src *coprocessorproto.Request) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetContext(); value != nil {
		dst.context = (*C.kvrpcpb_Context)(unsafe.Pointer(kvrpcpbffi.NewReprContextGenerated(arena, value)))
	} else {
		dst.context = nil
	}
	dst.tp = C.int64_t(src.GetTp())
	if data, length := arena.AllocBytes(src.GetData()); length > 0 {
		dst.data.data = (*C.uint8_t)(data)
		dst.data.len = C.size_t(length)
	}
	if values := src.GetRanges(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*KeyRange)(nil)))
		array := unsafe.Slice((**KeyRange)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprKeyRangeGenerated(arena, value)
		}
		dst.ranges.data = (**KeyRange)(ptr)
		dst.ranges.len = C.size_t(len(values))
		dst.ranges.cap = C.size_t(len(values))
	}
	dst.is_cache_enabled = C.bool(src.GetIsCacheEnabled())
	dst.cache_if_match_version = C.uint64_t(src.GetCacheIfMatchVersion())
	dst.start_ts = C.uint64_t(src.GetStartTs())
	dst.schema_ver = C.int64_t(src.GetSchemaVer())
	dst.is_trace_enabled = C.bool(src.GetIsTraceEnabled())
	dst.paging_size = C.uint64_t(src.GetPagingSize())
	if values := src.GetTasks(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*StoreBatchTask)(nil)))
		array := unsafe.Slice((**StoreBatchTask)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprStoreBatchTaskGenerated(arena, value)
		}
		dst.tasks.data = (**StoreBatchTask)(ptr)
		dst.tasks.len = C.size_t(len(values))
		dst.tasks.cap = C.size_t(len(values))
	}
	dst.connection_id = C.uint64_t(src.GetConnectionId())
	if data, length := arena.AllocString(src.GetConnectionAlias()); length > 0 {
		dst.connection_alias.data = (*C.char)(data)
		dst.connection_alias.len = C.size_t(length)
	}
	if values := src.GetTableShardInfos(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*TableShardInfos)(nil)))
		array := unsafe.Slice((**TableShardInfos)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprTableShardInfosGenerated(arena, value)
		}
		dst.table_shard_infos.data = (**TableShardInfos)(ptr)
		dst.table_shard_infos.len = C.size_t(len(values))
		dst.table_shard_infos.cap = C.size_t(len(values))
	}
}

func FromReprRequestGenerated(src *Request) *coprocessorproto.Request {
	if src == nil {
		return nil
	}
	out := &coprocessorproto.Request{}
	if src.context != nil {
		out.Context = kvrpcpbffi.FromReprContextGenerated((*kvrpcpbffi.Context)(unsafe.Pointer(src.context)))
	}
	out.Tp = int64(src.tp)
	out.Data = runtime.BytesFrom(unsafe.Pointer(src.data.data), int(src.data.len))
	if src.ranges.data != nil && src.ranges.len > 0 {
		length := int(src.ranges.len)
		ptrs := unsafe.Slice((**KeyRange)(unsafe.Pointer(src.ranges.data)), length)
		out.Ranges = make([]*coprocessorproto.KeyRange, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Ranges = append(out.Ranges, FromReprKeyRangeGenerated(ptr))
		}
	}
	out.IsCacheEnabled = bool(src.is_cache_enabled)
	out.CacheIfMatchVersion = uint64(src.cache_if_match_version)
	out.StartTs = uint64(src.start_ts)
	out.SchemaVer = int64(src.schema_ver)
	out.IsTraceEnabled = bool(src.is_trace_enabled)
	out.PagingSize = uint64(src.paging_size)
	if src.tasks.data != nil && src.tasks.len > 0 {
		length := int(src.tasks.len)
		ptrs := unsafe.Slice((**StoreBatchTask)(unsafe.Pointer(src.tasks.data)), length)
		out.Tasks = make([]*coprocessorproto.StoreBatchTask, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Tasks = append(out.Tasks, FromReprStoreBatchTaskGenerated(ptr))
		}
	}
	out.ConnectionId = uint64(src.connection_id)
	out.ConnectionAlias = runtime.StringFrom(unsafe.Pointer(src.connection_alias.data), int(src.connection_alias.len))
	if src.table_shard_infos.data != nil && src.table_shard_infos.len > 0 {
		length := int(src.table_shard_infos.len)
		ptrs := unsafe.Slice((**TableShardInfos)(unsafe.Pointer(src.table_shard_infos.data)), length)
		out.TableShardInfos = make([]*coprocessorproto.TableShardInfos, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.TableShardInfos = append(out.TableShardInfos, FromReprTableShardInfosGenerated(ptr))
		}
	}
	return out
}

func NewReprResponseGenerated(arena *runtime.Arena, src *coprocessorproto.Response) *Response {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Response)(arena.AllocZero(uintptr(C.sizeof_coprocessor_Response)))
	IntoReprResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprResponseGenerated(arena *runtime.Arena, dst *Response, src *coprocessorproto.Response) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes([]byte(src.Data)); length > 0 {
		dst.data.data = (*C.uint8_t)(data)
		dst.data.len = C.size_t(length)
	}
	if value := src.GetRegionError(); value != nil {
		dst.region_error = (*C.errorpb_Error)(unsafe.Pointer(errorpbffi.NewReprErrorGenerated(arena, value)))
	} else {
		dst.region_error = nil
	}
	if value := src.GetLocked(); value != nil {
		dst.locked = (*C.kvrpcpb_LockInfo)(unsafe.Pointer(kvrpcpbffi.NewReprLockInfoGenerated(arena, value)))
	} else {
		dst.locked = nil
	}
	if data, length := arena.AllocString(src.GetOtherError()); length > 0 {
		dst.other_error.data = (*C.char)(data)
		dst.other_error.len = C.size_t(length)
	}
	if value := src.GetRange(); value != nil {
		dst.range_field = NewReprKeyRangeGenerated(arena, value)
	} else {
		dst.range_field = nil
	}
	if value := src.GetExecDetails(); value != nil {
		dst.exec_details = (*C.kvrpcpb_ExecDetails)(unsafe.Pointer(kvrpcpbffi.NewReprExecDetailsGenerated(arena, value)))
	} else {
		dst.exec_details = nil
	}
	dst.is_cache_hit = C.bool(src.GetIsCacheHit())
	dst.cache_last_version = C.uint64_t(src.GetCacheLastVersion())
	dst.can_be_cached = C.bool(src.GetCanBeCached())
	if value := src.GetExecDetailsV2(); value != nil {
		dst.exec_details_v2 = (*C.kvrpcpb_ExecDetailsV2)(unsafe.Pointer(kvrpcpbffi.NewReprExecDetailsV2Generated(arena, value)))
	} else {
		dst.exec_details_v2 = nil
	}
	dst.latest_buckets_version = C.uint64_t(src.GetLatestBucketsVersion())
	if values := src.GetBatchResponses(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*StoreBatchTaskResponse)(nil)))
		array := unsafe.Slice((**StoreBatchTaskResponse)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprStoreBatchTaskResponseGenerated(arena, value)
		}
		dst.batch_responses.data = (**StoreBatchTaskResponse)(ptr)
		dst.batch_responses.len = C.size_t(len(values))
		dst.batch_responses.cap = C.size_t(len(values))
	}
}

func FromReprResponseGenerated(src *Response) *coprocessorproto.Response {
	if src == nil {
		return nil
	}
	out := &coprocessorproto.Response{}
	out.Data = sharedbytes.SharedBytes(runtime.BytesFrom(unsafe.Pointer(src.data.data), int(src.data.len)))
	if src.region_error != nil {
		out.RegionError = errorpbffi.FromReprErrorGenerated((*errorpbffi.Error)(unsafe.Pointer(src.region_error)))
	}
	if src.locked != nil {
		out.Locked = kvrpcpbffi.FromReprLockInfoGenerated((*kvrpcpbffi.LockInfo)(unsafe.Pointer(src.locked)))
	}
	out.OtherError = runtime.StringFrom(unsafe.Pointer(src.other_error.data), int(src.other_error.len))
	if src.range_field != nil {
		out.Range = FromReprKeyRangeGenerated(src.range_field)
	}
	if src.exec_details != nil {
		out.ExecDetails = kvrpcpbffi.FromReprExecDetailsGenerated((*kvrpcpbffi.ExecDetails)(unsafe.Pointer(src.exec_details)))
	}
	out.IsCacheHit = bool(src.is_cache_hit)
	out.CacheLastVersion = uint64(src.cache_last_version)
	out.CanBeCached = bool(src.can_be_cached)
	if src.exec_details_v2 != nil {
		out.ExecDetailsV2 = kvrpcpbffi.FromReprExecDetailsV2Generated((*kvrpcpbffi.ExecDetailsV2)(unsafe.Pointer(src.exec_details_v2)))
	}
	out.LatestBucketsVersion = uint64(src.latest_buckets_version)
	if src.batch_responses.data != nil && src.batch_responses.len > 0 {
		length := int(src.batch_responses.len)
		ptrs := unsafe.Slice((**StoreBatchTaskResponse)(unsafe.Pointer(src.batch_responses.data)), length)
		out.BatchResponses = make([]*coprocessorproto.StoreBatchTaskResponse, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.BatchResponses = append(out.BatchResponses, FromReprStoreBatchTaskResponseGenerated(ptr))
		}
	}
	return out
}

func NewReprShardInfoGenerated(arena *runtime.Arena, src *coprocessorproto.ShardInfo) *ShardInfo {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ShardInfo)(arena.AllocZero(uintptr(C.sizeof_coprocessor_ShardInfo)))
	IntoReprShardInfoGenerated(arena, ptr, src)
	return ptr
}

func IntoReprShardInfoGenerated(arena *runtime.Arena, dst *ShardInfo, src *coprocessorproto.ShardInfo) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.shard_id = C.uint64_t(src.GetShardId())
	dst.shard_epoch = C.uint64_t(src.GetShardEpoch())
	if values := src.GetRanges(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*KeyRange)(nil)))
		array := unsafe.Slice((**KeyRange)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprKeyRangeGenerated(arena, value)
		}
		dst.ranges.data = (**KeyRange)(ptr)
		dst.ranges.len = C.size_t(len(values))
		dst.ranges.cap = C.size_t(len(values))
	}
}

func FromReprShardInfoGenerated(src *ShardInfo) *coprocessorproto.ShardInfo {
	if src == nil {
		return nil
	}
	out := &coprocessorproto.ShardInfo{}
	out.ShardId = uint64(src.shard_id)
	out.ShardEpoch = uint64(src.shard_epoch)
	if src.ranges.data != nil && src.ranges.len > 0 {
		length := int(src.ranges.len)
		ptrs := unsafe.Slice((**KeyRange)(unsafe.Pointer(src.ranges.data)), length)
		out.Ranges = make([]*coprocessorproto.KeyRange, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Ranges = append(out.Ranges, FromReprKeyRangeGenerated(ptr))
		}
	}
	return out
}

func NewReprStoreBatchTaskGenerated(arena *runtime.Arena, src *coprocessorproto.StoreBatchTask) *StoreBatchTask {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*StoreBatchTask)(arena.AllocZero(uintptr(C.sizeof_coprocessor_StoreBatchTask)))
	IntoReprStoreBatchTaskGenerated(arena, ptr, src)
	return ptr
}

func IntoReprStoreBatchTaskGenerated(arena *runtime.Arena, dst *StoreBatchTask, src *coprocessorproto.StoreBatchTask) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
	if value := src.GetRegionEpoch(); value != nil {
		dst.region_epoch = (*C.metapb_RegionEpoch)(unsafe.Pointer(metapbffi.NewReprRegionEpochGenerated(arena, value)))
	} else {
		dst.region_epoch = nil
	}
	if value := src.GetPeer(); value != nil {
		dst.peer = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
	} else {
		dst.peer = nil
	}
	if values := src.GetRanges(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*KeyRange)(nil)))
		array := unsafe.Slice((**KeyRange)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprKeyRangeGenerated(arena, value)
		}
		dst.ranges.data = (**KeyRange)(ptr)
		dst.ranges.len = C.size_t(len(values))
		dst.ranges.cap = C.size_t(len(values))
	}
	dst.task_id = C.uint64_t(src.GetTaskId())
}

func FromReprStoreBatchTaskGenerated(src *StoreBatchTask) *coprocessorproto.StoreBatchTask {
	if src == nil {
		return nil
	}
	out := &coprocessorproto.StoreBatchTask{}
	out.RegionId = uint64(src.region_id)
	if src.region_epoch != nil {
		out.RegionEpoch = metapbffi.FromReprRegionEpochGenerated((*metapbffi.RegionEpoch)(unsafe.Pointer(src.region_epoch)))
	}
	if src.peer != nil {
		out.Peer = metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(src.peer)))
	}
	if src.ranges.data != nil && src.ranges.len > 0 {
		length := int(src.ranges.len)
		ptrs := unsafe.Slice((**KeyRange)(unsafe.Pointer(src.ranges.data)), length)
		out.Ranges = make([]*coprocessorproto.KeyRange, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Ranges = append(out.Ranges, FromReprKeyRangeGenerated(ptr))
		}
	}
	out.TaskId = uint64(src.task_id)
	return out
}

func NewReprStoreBatchTaskResponseGenerated(arena *runtime.Arena, src *coprocessorproto.StoreBatchTaskResponse) *StoreBatchTaskResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*StoreBatchTaskResponse)(arena.AllocZero(uintptr(C.sizeof_coprocessor_StoreBatchTaskResponse)))
	IntoReprStoreBatchTaskResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprStoreBatchTaskResponseGenerated(arena *runtime.Arena, dst *StoreBatchTaskResponse, src *coprocessorproto.StoreBatchTaskResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes([]byte(src.Data)); length > 0 {
		dst.data.data = (*C.uint8_t)(data)
		dst.data.len = C.size_t(length)
	}
	if value := src.GetRegionError(); value != nil {
		dst.region_error = (*C.errorpb_Error)(unsafe.Pointer(errorpbffi.NewReprErrorGenerated(arena, value)))
	} else {
		dst.region_error = nil
	}
	if value := src.GetLocked(); value != nil {
		dst.locked = (*C.kvrpcpb_LockInfo)(unsafe.Pointer(kvrpcpbffi.NewReprLockInfoGenerated(arena, value)))
	} else {
		dst.locked = nil
	}
	if data, length := arena.AllocString(src.GetOtherError()); length > 0 {
		dst.other_error.data = (*C.char)(data)
		dst.other_error.len = C.size_t(length)
	}
	dst.task_id = C.uint64_t(src.GetTaskId())
	if value := src.GetExecDetailsV2(); value != nil {
		dst.exec_details_v2 = (*C.kvrpcpb_ExecDetailsV2)(unsafe.Pointer(kvrpcpbffi.NewReprExecDetailsV2Generated(arena, value)))
	} else {
		dst.exec_details_v2 = nil
	}
}

func FromReprStoreBatchTaskResponseGenerated(src *StoreBatchTaskResponse) *coprocessorproto.StoreBatchTaskResponse {
	if src == nil {
		return nil
	}
	out := &coprocessorproto.StoreBatchTaskResponse{}
	out.Data = sharedbytes.SharedBytes(runtime.BytesFrom(unsafe.Pointer(src.data.data), int(src.data.len)))
	if src.region_error != nil {
		out.RegionError = errorpbffi.FromReprErrorGenerated((*errorpbffi.Error)(unsafe.Pointer(src.region_error)))
	}
	if src.locked != nil {
		out.Locked = kvrpcpbffi.FromReprLockInfoGenerated((*kvrpcpbffi.LockInfo)(unsafe.Pointer(src.locked)))
	}
	out.OtherError = runtime.StringFrom(unsafe.Pointer(src.other_error.data), int(src.other_error.len))
	out.TaskId = uint64(src.task_id)
	if src.exec_details_v2 != nil {
		out.ExecDetailsV2 = kvrpcpbffi.FromReprExecDetailsV2Generated((*kvrpcpbffi.ExecDetailsV2)(unsafe.Pointer(src.exec_details_v2)))
	}
	return out
}

func NewReprTableRegionsGenerated(arena *runtime.Arena, src *coprocessorproto.TableRegions) *TableRegions {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TableRegions)(arena.AllocZero(uintptr(C.sizeof_coprocessor_TableRegions)))
	IntoReprTableRegionsGenerated(arena, ptr, src)
	return ptr
}

func IntoReprTableRegionsGenerated(arena *runtime.Arena, dst *TableRegions, src *coprocessorproto.TableRegions) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.physical_table_id = C.int64_t(src.GetPhysicalTableId())
	if values := src.GetRegions(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*RegionInfo)(nil)))
		array := unsafe.Slice((**RegionInfo)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprRegionInfoGenerated(arena, value)
		}
		dst.regions.data = (**RegionInfo)(ptr)
		dst.regions.len = C.size_t(len(values))
		dst.regions.cap = C.size_t(len(values))
	}
}

func FromReprTableRegionsGenerated(src *TableRegions) *coprocessorproto.TableRegions {
	if src == nil {
		return nil
	}
	out := &coprocessorproto.TableRegions{}
	out.PhysicalTableId = int64(src.physical_table_id)
	if src.regions.data != nil && src.regions.len > 0 {
		length := int(src.regions.len)
		ptrs := unsafe.Slice((**RegionInfo)(unsafe.Pointer(src.regions.data)), length)
		out.Regions = make([]*coprocessorproto.RegionInfo, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Regions = append(out.Regions, FromReprRegionInfoGenerated(ptr))
		}
	}
	return out
}

func NewReprTableShardInfosGenerated(arena *runtime.Arena, src *coprocessorproto.TableShardInfos) *TableShardInfos {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TableShardInfos)(arena.AllocZero(uintptr(C.sizeof_coprocessor_TableShardInfos)))
	IntoReprTableShardInfosGenerated(arena, ptr, src)
	return ptr
}

func IntoReprTableShardInfosGenerated(arena *runtime.Arena, dst *TableShardInfos, src *coprocessorproto.TableShardInfos) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetExecutorId()); length > 0 {
		dst.executor_id.data = (*C.char)(data)
		dst.executor_id.len = C.size_t(length)
	}
	if values := src.GetShardInfos(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*ShardInfo)(nil)))
		array := unsafe.Slice((**ShardInfo)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprShardInfoGenerated(arena, value)
		}
		dst.shard_infos.data = (**ShardInfo)(ptr)
		dst.shard_infos.len = C.size_t(len(values))
		dst.shard_infos.cap = C.size_t(len(values))
	}
}

func FromReprTableShardInfosGenerated(src *TableShardInfos) *coprocessorproto.TableShardInfos {
	if src == nil {
		return nil
	}
	out := &coprocessorproto.TableShardInfos{}
	out.ExecutorId = runtime.StringFrom(unsafe.Pointer(src.executor_id.data), int(src.executor_id.len))
	if src.shard_infos.data != nil && src.shard_infos.len > 0 {
		length := int(src.shard_infos.len)
		ptrs := unsafe.Slice((**ShardInfo)(unsafe.Pointer(src.shard_infos.data)), length)
		out.ShardInfos = make([]*coprocessorproto.ShardInfo, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.ShardInfos = append(out.ShardInfos, FromReprShardInfoGenerated(ptr))
		}
	}
	return out
}
