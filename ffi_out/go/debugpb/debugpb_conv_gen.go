//go:build kvffi_gen
// +build kvffi_gen

package debugpb

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"
	eraftpbffi "github.com/pingcap/kvproto/ffi_out/go/eraftpb"
	kvrpcpbffi "github.com/pingcap/kvproto/ffi_out/go/kvrpcpb"
	raft_serverpbffi "github.com/pingcap/kvproto/ffi_out/go/raft_serverpb"
	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
	debugpbproto "github.com/pingcap/kvproto/pkg/debugpb"
	kvrpcpbproto "github.com/pingcap/kvproto/pkg/kvrpcpb"
)

func NewReprCompactRequestGenerated(arena *runtime.Arena, src *debugpbproto.CompactRequest) *CompactRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CompactRequest)(arena.AllocZero(uintptr(C.sizeof_debugpb_CompactRequest)))
	IntoReprCompactRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCompactRequestGenerated(arena *runtime.Arena, dst *CompactRequest, src *debugpbproto.CompactRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.db = C.int32_t(int32(src.GetDb()))
	if data, length := arena.AllocString(src.GetCf()); length > 0 {
		dst.cf.data = (*C.char)(data)
		dst.cf.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetFromKey()); length > 0 {
		dst.from_key.data = (*C.uint8_t)(data)
		dst.from_key.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetToKey()); length > 0 {
		dst.to_key.data = (*C.uint8_t)(data)
		dst.to_key.len = C.size_t(length)
	}
	dst.threads = C.uint32_t(src.GetThreads())
	dst.bottommost_level_compaction = C.int32_t(int32(src.GetBottommostLevelCompaction()))
}

func FromReprCompactRequestGenerated(src *CompactRequest) *debugpbproto.CompactRequest {
	if src == nil {
		return nil
	}
	out := &debugpbproto.CompactRequest{}
	out.Db = debugpbproto.DB(int32(src.db))
	out.Cf = runtime.StringFrom(unsafe.Pointer(src.cf.data), int(src.cf.len))
	out.FromKey = runtime.BytesFrom(unsafe.Pointer(src.from_key.data), int(src.from_key.len))
	out.ToKey = runtime.BytesFrom(unsafe.Pointer(src.to_key.data), int(src.to_key.len))
	out.Threads = uint32(src.threads)
	out.BottommostLevelCompaction = debugpbproto.BottommostLevelCompaction(int32(src.bottommost_level_compaction))
	return out
}

func NewReprCompactResponseGenerated(arena *runtime.Arena, src *debugpbproto.CompactResponse) *CompactResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CompactResponse)(arena.AllocZero(uintptr(C.sizeof_debugpb_CompactResponse)))
	IntoReprCompactResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCompactResponseGenerated(arena *runtime.Arena, dst *CompactResponse, src *debugpbproto.CompactResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprCompactResponseGenerated(src *CompactResponse) *debugpbproto.CompactResponse {
	if src == nil {
		return nil
	}
	out := &debugpbproto.CompactResponse{}
	return out
}

func NewReprFlashbackToVersionRequestGenerated(arena *runtime.Arena, src *debugpbproto.FlashbackToVersionRequest) *FlashbackToVersionRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*FlashbackToVersionRequest)(arena.AllocZero(uintptr(C.sizeof_debugpb_FlashbackToVersionRequest)))
	IntoReprFlashbackToVersionRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprFlashbackToVersionRequestGenerated(arena *runtime.Arena, dst *FlashbackToVersionRequest, src *debugpbproto.FlashbackToVersionRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetContext(); value != nil {
		dst.context = (*C.kvrpcpb_Context)(unsafe.Pointer(kvrpcpbffi.NewReprContextGenerated(arena, value)))
	} else {
		dst.context = nil
	}
	dst.version = C.uint64_t(src.GetVersion())
	dst.region_id = C.uint64_t(src.GetRegionId())
	if data, length := arena.AllocBytes(src.GetStartKey()); length > 0 {
		dst.start_key.data = (*C.uint8_t)(data)
		dst.start_key.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetEndKey()); length > 0 {
		dst.end_key.data = (*C.uint8_t)(data)
		dst.end_key.len = C.size_t(length)
	}
	dst.start_ts = C.uint64_t(src.GetStartTs())
	dst.commit_ts = C.uint64_t(src.GetCommitTs())
}

func FromReprFlashbackToVersionRequestGenerated(src *FlashbackToVersionRequest) *debugpbproto.FlashbackToVersionRequest {
	if src == nil {
		return nil
	}
	out := &debugpbproto.FlashbackToVersionRequest{}
	if src.context != nil {
		out.Context = kvrpcpbffi.FromReprContextGenerated((*kvrpcpbffi.Context)(unsafe.Pointer(src.context)))
	}
	out.Version = uint64(src.version)
	out.RegionId = uint64(src.region_id)
	out.StartKey = runtime.BytesFrom(unsafe.Pointer(src.start_key.data), int(src.start_key.len))
	out.EndKey = runtime.BytesFrom(unsafe.Pointer(src.end_key.data), int(src.end_key.len))
	out.StartTs = uint64(src.start_ts)
	out.CommitTs = uint64(src.commit_ts)
	return out
}

func NewReprFlashbackToVersionResponseGenerated(arena *runtime.Arena, src *debugpbproto.FlashbackToVersionResponse) *FlashbackToVersionResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*FlashbackToVersionResponse)(arena.AllocZero(uintptr(C.sizeof_debugpb_FlashbackToVersionResponse)))
	IntoReprFlashbackToVersionResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprFlashbackToVersionResponseGenerated(arena *runtime.Arena, dst *FlashbackToVersionResponse, src *debugpbproto.FlashbackToVersionResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetError()); length > 0 {
		dst.error.data = (*C.char)(data)
		dst.error.len = C.size_t(length)
	}
}

func FromReprFlashbackToVersionResponseGenerated(src *FlashbackToVersionResponse) *debugpbproto.FlashbackToVersionResponse {
	if src == nil {
		return nil
	}
	out := &debugpbproto.FlashbackToVersionResponse{}
	out.Error = runtime.StringFrom(unsafe.Pointer(src.error.data), int(src.error.len))
	return out
}

func NewReprGetAllRegionsInStoreRequestGenerated(arena *runtime.Arena, src *debugpbproto.GetAllRegionsInStoreRequest) *GetAllRegionsInStoreRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetAllRegionsInStoreRequest)(arena.AllocZero(uintptr(C.sizeof_debugpb_GetAllRegionsInStoreRequest)))
	IntoReprGetAllRegionsInStoreRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetAllRegionsInStoreRequestGenerated(arena *runtime.Arena, dst *GetAllRegionsInStoreRequest, src *debugpbproto.GetAllRegionsInStoreRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprGetAllRegionsInStoreRequestGenerated(src *GetAllRegionsInStoreRequest) *debugpbproto.GetAllRegionsInStoreRequest {
	if src == nil {
		return nil
	}
	out := &debugpbproto.GetAllRegionsInStoreRequest{}
	return out
}

func NewReprGetAllRegionsInStoreResponseGenerated(arena *runtime.Arena, src *debugpbproto.GetAllRegionsInStoreResponse) *GetAllRegionsInStoreResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetAllRegionsInStoreResponse)(arena.AllocZero(uintptr(C.sizeof_debugpb_GetAllRegionsInStoreResponse)))
	IntoReprGetAllRegionsInStoreResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetAllRegionsInStoreResponseGenerated(arena *runtime.Arena, dst *GetAllRegionsInStoreResponse, src *debugpbproto.GetAllRegionsInStoreResponse) {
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
}

func FromReprGetAllRegionsInStoreResponseGenerated(src *GetAllRegionsInStoreResponse) *debugpbproto.GetAllRegionsInStoreResponse {
	if src == nil {
		return nil
	}
	out := &debugpbproto.GetAllRegionsInStoreResponse{}
	if src.regions.data != nil && src.regions.len > 0 {
		length := int(src.regions.len)
		values := unsafe.Slice((*C.uint64_t)(unsafe.Pointer(src.regions.data)), length)
		out.Regions = make([]uint64, 0, length)
		for _, value := range values {
			out.Regions = append(out.Regions, uint64(value))
		}
	}
	return out
}

func NewReprGetClusterInfoRequestGenerated(arena *runtime.Arena, src *debugpbproto.GetClusterInfoRequest) *GetClusterInfoRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetClusterInfoRequest)(arena.AllocZero(uintptr(C.sizeof_debugpb_GetClusterInfoRequest)))
	IntoReprGetClusterInfoRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetClusterInfoRequestGenerated(arena *runtime.Arena, dst *GetClusterInfoRequest, src *debugpbproto.GetClusterInfoRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprGetClusterInfoRequestGenerated(src *GetClusterInfoRequest) *debugpbproto.GetClusterInfoRequest {
	if src == nil {
		return nil
	}
	out := &debugpbproto.GetClusterInfoRequest{}
	return out
}

func NewReprGetClusterInfoResponseGenerated(arena *runtime.Arena, src *debugpbproto.GetClusterInfoResponse) *GetClusterInfoResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetClusterInfoResponse)(arena.AllocZero(uintptr(C.sizeof_debugpb_GetClusterInfoResponse)))
	IntoReprGetClusterInfoResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetClusterInfoResponseGenerated(arena *runtime.Arena, dst *GetClusterInfoResponse, src *debugpbproto.GetClusterInfoResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.cluster_id = C.uint64_t(src.GetClusterId())
}

func FromReprGetClusterInfoResponseGenerated(src *GetClusterInfoResponse) *debugpbproto.GetClusterInfoResponse {
	if src == nil {
		return nil
	}
	out := &debugpbproto.GetClusterInfoResponse{}
	out.ClusterId = uint64(src.cluster_id)
	return out
}

func NewReprGetMetricsRequestGenerated(arena *runtime.Arena, src *debugpbproto.GetMetricsRequest) *GetMetricsRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetMetricsRequest)(arena.AllocZero(uintptr(C.sizeof_debugpb_GetMetricsRequest)))
	IntoReprGetMetricsRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetMetricsRequestGenerated(arena *runtime.Arena, dst *GetMetricsRequest, src *debugpbproto.GetMetricsRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.all = C.bool(src.GetAll())
}

func FromReprGetMetricsRequestGenerated(src *GetMetricsRequest) *debugpbproto.GetMetricsRequest {
	if src == nil {
		return nil
	}
	out := &debugpbproto.GetMetricsRequest{}
	out.All = bool(src.all)
	return out
}

func NewReprGetMetricsResponseGenerated(arena *runtime.Arena, src *debugpbproto.GetMetricsResponse) *GetMetricsResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetMetricsResponse)(arena.AllocZero(uintptr(C.sizeof_debugpb_GetMetricsResponse)))
	IntoReprGetMetricsResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetMetricsResponseGenerated(arena *runtime.Arena, dst *GetMetricsResponse, src *debugpbproto.GetMetricsResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetPrometheus()); length > 0 {
		dst.prometheus.data = (*C.char)(data)
		dst.prometheus.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetRocksdbKv()); length > 0 {
		dst.rocksdb_kv.data = (*C.char)(data)
		dst.rocksdb_kv.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetRocksdbRaft()); length > 0 {
		dst.rocksdb_raft.data = (*C.char)(data)
		dst.rocksdb_raft.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetJemalloc()); length > 0 {
		dst.jemalloc.data = (*C.char)(data)
		dst.jemalloc.len = C.size_t(length)
	}
	dst.store_id = C.uint64_t(src.GetStoreId())
}

func FromReprGetMetricsResponseGenerated(src *GetMetricsResponse) *debugpbproto.GetMetricsResponse {
	if src == nil {
		return nil
	}
	out := &debugpbproto.GetMetricsResponse{}
	out.Prometheus = runtime.StringFrom(unsafe.Pointer(src.prometheus.data), int(src.prometheus.len))
	out.RocksdbKv = runtime.StringFrom(unsafe.Pointer(src.rocksdb_kv.data), int(src.rocksdb_kv.len))
	out.RocksdbRaft = runtime.StringFrom(unsafe.Pointer(src.rocksdb_raft.data), int(src.rocksdb_raft.len))
	out.Jemalloc = runtime.StringFrom(unsafe.Pointer(src.jemalloc.data), int(src.jemalloc.len))
	out.StoreId = uint64(src.store_id)
	return out
}

func NewReprGetRangePropertiesRequestGenerated(arena *runtime.Arena, src *debugpbproto.GetRangePropertiesRequest) *GetRangePropertiesRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetRangePropertiesRequest)(arena.AllocZero(uintptr(C.sizeof_debugpb_GetRangePropertiesRequest)))
	IntoReprGetRangePropertiesRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetRangePropertiesRequestGenerated(arena *runtime.Arena, dst *GetRangePropertiesRequest, src *debugpbproto.GetRangePropertiesRequest) {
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
}

func FromReprGetRangePropertiesRequestGenerated(src *GetRangePropertiesRequest) *debugpbproto.GetRangePropertiesRequest {
	if src == nil {
		return nil
	}
	out := &debugpbproto.GetRangePropertiesRequest{}
	out.StartKey = runtime.BytesFrom(unsafe.Pointer(src.start_key.data), int(src.start_key.len))
	out.EndKey = runtime.BytesFrom(unsafe.Pointer(src.end_key.data), int(src.end_key.len))
	return out
}

func NewReprGetRangePropertiesResponseGenerated(arena *runtime.Arena, src *debugpbproto.GetRangePropertiesResponse) *GetRangePropertiesResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetRangePropertiesResponse)(arena.AllocZero(uintptr(C.sizeof_debugpb_GetRangePropertiesResponse)))
	IntoReprGetRangePropertiesResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetRangePropertiesResponseGenerated(arena *runtime.Arena, dst *GetRangePropertiesResponse, src *debugpbproto.GetRangePropertiesResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetProperties(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*GetRangePropertiesResponse_RangeProperty)(nil)))
		array := unsafe.Slice((**GetRangePropertiesResponse_RangeProperty)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprGetRangePropertiesResponse_RangePropertyGenerated(arena, value)
		}
		dst.properties.data = (**GetRangePropertiesResponse_RangeProperty)(ptr)
		dst.properties.len = C.size_t(len(values))
		dst.properties.cap = C.size_t(len(values))
	}
}

func FromReprGetRangePropertiesResponseGenerated(src *GetRangePropertiesResponse) *debugpbproto.GetRangePropertiesResponse {
	if src == nil {
		return nil
	}
	out := &debugpbproto.GetRangePropertiesResponse{}
	if src.properties.data != nil && src.properties.len > 0 {
		length := int(src.properties.len)
		ptrs := unsafe.Slice((**GetRangePropertiesResponse_RangeProperty)(unsafe.Pointer(src.properties.data)), length)
		out.Properties = make([]*debugpbproto.GetRangePropertiesResponse_RangeProperty, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Properties = append(out.Properties, FromReprGetRangePropertiesResponse_RangePropertyGenerated(ptr))
		}
	}
	return out
}

func NewReprGetRangePropertiesResponse_RangePropertyGenerated(arena *runtime.Arena, src *debugpbproto.GetRangePropertiesResponse_RangeProperty) *GetRangePropertiesResponse_RangeProperty {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetRangePropertiesResponse_RangeProperty)(arena.AllocZero(uintptr(C.sizeof_debugpb_GetRangePropertiesResponse_RangeProperty)))
	IntoReprGetRangePropertiesResponse_RangePropertyGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetRangePropertiesResponse_RangePropertyGenerated(arena *runtime.Arena, dst *GetRangePropertiesResponse_RangeProperty, src *debugpbproto.GetRangePropertiesResponse_RangeProperty) {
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

func FromReprGetRangePropertiesResponse_RangePropertyGenerated(src *GetRangePropertiesResponse_RangeProperty) *debugpbproto.GetRangePropertiesResponse_RangeProperty {
	if src == nil {
		return nil
	}
	out := &debugpbproto.GetRangePropertiesResponse_RangeProperty{}
	out.Key = runtime.StringFrom(unsafe.Pointer(src.key.data), int(src.key.len))
	out.Value = runtime.StringFrom(unsafe.Pointer(src.value.data), int(src.value.len))
	return out
}

func NewReprGetRegionPropertiesRequestGenerated(arena *runtime.Arena, src *debugpbproto.GetRegionPropertiesRequest) *GetRegionPropertiesRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetRegionPropertiesRequest)(arena.AllocZero(uintptr(C.sizeof_debugpb_GetRegionPropertiesRequest)))
	IntoReprGetRegionPropertiesRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetRegionPropertiesRequestGenerated(arena *runtime.Arena, dst *GetRegionPropertiesRequest, src *debugpbproto.GetRegionPropertiesRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
}

func FromReprGetRegionPropertiesRequestGenerated(src *GetRegionPropertiesRequest) *debugpbproto.GetRegionPropertiesRequest {
	if src == nil {
		return nil
	}
	out := &debugpbproto.GetRegionPropertiesRequest{}
	out.RegionId = uint64(src.region_id)
	return out
}

func NewReprGetRegionPropertiesResponseGenerated(arena *runtime.Arena, src *debugpbproto.GetRegionPropertiesResponse) *GetRegionPropertiesResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetRegionPropertiesResponse)(arena.AllocZero(uintptr(C.sizeof_debugpb_GetRegionPropertiesResponse)))
	IntoReprGetRegionPropertiesResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetRegionPropertiesResponseGenerated(arena *runtime.Arena, dst *GetRegionPropertiesResponse, src *debugpbproto.GetRegionPropertiesResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetProps(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*Property)(nil)))
		array := unsafe.Slice((**Property)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprPropertyGenerated(arena, value)
		}
		dst.props.data = (**Property)(ptr)
		dst.props.len = C.size_t(len(values))
		dst.props.cap = C.size_t(len(values))
	}
}

func FromReprGetRegionPropertiesResponseGenerated(src *GetRegionPropertiesResponse) *debugpbproto.GetRegionPropertiesResponse {
	if src == nil {
		return nil
	}
	out := &debugpbproto.GetRegionPropertiesResponse{}
	if src.props.data != nil && src.props.len > 0 {
		length := int(src.props.len)
		ptrs := unsafe.Slice((**Property)(unsafe.Pointer(src.props.data)), length)
		out.Props = make([]*debugpbproto.Property, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Props = append(out.Props, FromReprPropertyGenerated(ptr))
		}
	}
	return out
}

func NewReprGetRegionReadProgressRequestGenerated(arena *runtime.Arena, src *debugpbproto.GetRegionReadProgressRequest) *GetRegionReadProgressRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetRegionReadProgressRequest)(arena.AllocZero(uintptr(C.sizeof_debugpb_GetRegionReadProgressRequest)))
	IntoReprGetRegionReadProgressRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetRegionReadProgressRequestGenerated(arena *runtime.Arena, dst *GetRegionReadProgressRequest, src *debugpbproto.GetRegionReadProgressRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
	dst.log_locks = C.bool(src.GetLogLocks())
	dst.min_start_ts = C.uint64_t(src.GetMinStartTs())
}

func FromReprGetRegionReadProgressRequestGenerated(src *GetRegionReadProgressRequest) *debugpbproto.GetRegionReadProgressRequest {
	if src == nil {
		return nil
	}
	out := &debugpbproto.GetRegionReadProgressRequest{}
	out.RegionId = uint64(src.region_id)
	out.LogLocks = bool(src.log_locks)
	out.MinStartTs = uint64(src.min_start_ts)
	return out
}

func NewReprGetRegionReadProgressResponseGenerated(arena *runtime.Arena, src *debugpbproto.GetRegionReadProgressResponse) *GetRegionReadProgressResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetRegionReadProgressResponse)(arena.AllocZero(uintptr(C.sizeof_debugpb_GetRegionReadProgressResponse)))
	IntoReprGetRegionReadProgressResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetRegionReadProgressResponseGenerated(arena *runtime.Arena, dst *GetRegionReadProgressResponse, src *debugpbproto.GetRegionReadProgressResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.safe_ts = C.uint64_t(src.GetSafeTs())
	dst.applied_index = C.uint64_t(src.GetAppliedIndex())
	dst.pending_front_applied_index = C.uint64_t(src.GetPendingFrontAppliedIndex())
	dst.pending_front_ts = C.uint64_t(src.GetPendingFrontTs())
	dst.pending_back_applied_index = C.uint64_t(src.GetPendingBackAppliedIndex())
	dst.pending_back_ts = C.uint64_t(src.GetPendingBackTs())
	dst.region_read_progress_paused = C.bool(src.GetRegionReadProgressPaused())
	dst.duration_to_last_update_safe_ts_ms = C.uint64_t(src.GetDurationToLastUpdateSafeTsMs())
	dst.duration_to_last_consume_leader_ms = C.uint64_t(src.GetDurationToLastConsumeLeaderMs())
	dst.region_read_progress_exist = C.bool(src.GetRegionReadProgressExist())
	dst.resolved_ts = C.uint64_t(src.GetResolvedTs())
	dst.resolver_tracked_index = C.uint64_t(src.GetResolverTrackedIndex())
	dst.resolver_exist = C.bool(src.GetResolverExist())
	dst.resolver_stopped = C.bool(src.GetResolverStopped())
	if data, length := arena.AllocString(src.GetError()); length > 0 {
		dst.error.data = (*C.char)(data)
		dst.error.len = C.size_t(length)
	}
	dst.num_locks = C.uint64_t(src.GetNumLocks())
	dst.num_transactions = C.uint64_t(src.GetNumTransactions())
	dst.read_state_ts = C.uint64_t(src.GetReadStateTs())
	dst.read_state_apply_index = C.uint64_t(src.GetReadStateApplyIndex())
	dst.discard = C.bool(src.GetDiscard())
}

func FromReprGetRegionReadProgressResponseGenerated(src *GetRegionReadProgressResponse) *debugpbproto.GetRegionReadProgressResponse {
	if src == nil {
		return nil
	}
	out := &debugpbproto.GetRegionReadProgressResponse{}
	out.SafeTs = uint64(src.safe_ts)
	out.AppliedIndex = uint64(src.applied_index)
	out.PendingFrontAppliedIndex = uint64(src.pending_front_applied_index)
	out.PendingFrontTs = uint64(src.pending_front_ts)
	out.PendingBackAppliedIndex = uint64(src.pending_back_applied_index)
	out.PendingBackTs = uint64(src.pending_back_ts)
	out.RegionReadProgressPaused = bool(src.region_read_progress_paused)
	out.DurationToLastUpdateSafeTsMs = uint64(src.duration_to_last_update_safe_ts_ms)
	out.DurationToLastConsumeLeaderMs = uint64(src.duration_to_last_consume_leader_ms)
	out.RegionReadProgressExist = bool(src.region_read_progress_exist)
	out.ResolvedTs = uint64(src.resolved_ts)
	out.ResolverTrackedIndex = uint64(src.resolver_tracked_index)
	out.ResolverExist = bool(src.resolver_exist)
	out.ResolverStopped = bool(src.resolver_stopped)
	out.Error = runtime.StringFrom(unsafe.Pointer(src.error.data), int(src.error.len))
	out.NumLocks = uint64(src.num_locks)
	out.NumTransactions = uint64(src.num_transactions)
	out.ReadStateTs = uint64(src.read_state_ts)
	out.ReadStateApplyIndex = uint64(src.read_state_apply_index)
	out.Discard = bool(src.discard)
	return out
}

func NewReprGetRequestGenerated(arena *runtime.Arena, src *debugpbproto.GetRequest) *GetRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetRequest)(arena.AllocZero(uintptr(C.sizeof_debugpb_GetRequest)))
	IntoReprGetRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetRequestGenerated(arena *runtime.Arena, dst *GetRequest, src *debugpbproto.GetRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.db = C.int32_t(int32(src.GetDb()))
	if data, length := arena.AllocString(src.GetCf()); length > 0 {
		dst.cf.data = (*C.char)(data)
		dst.cf.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetKey()); length > 0 {
		dst.key.data = (*C.uint8_t)(data)
		dst.key.len = C.size_t(length)
	}
}

func FromReprGetRequestGenerated(src *GetRequest) *debugpbproto.GetRequest {
	if src == nil {
		return nil
	}
	out := &debugpbproto.GetRequest{}
	out.Db = debugpbproto.DB(int32(src.db))
	out.Cf = runtime.StringFrom(unsafe.Pointer(src.cf.data), int(src.cf.len))
	out.Key = runtime.BytesFrom(unsafe.Pointer(src.key.data), int(src.key.len))
	return out
}

func NewReprGetResponseGenerated(arena *runtime.Arena, src *debugpbproto.GetResponse) *GetResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetResponse)(arena.AllocZero(uintptr(C.sizeof_debugpb_GetResponse)))
	IntoReprGetResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetResponseGenerated(arena *runtime.Arena, dst *GetResponse, src *debugpbproto.GetResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetValue()); length > 0 {
		dst.value.data = (*C.uint8_t)(data)
		dst.value.len = C.size_t(length)
	}
}

func FromReprGetResponseGenerated(src *GetResponse) *debugpbproto.GetResponse {
	if src == nil {
		return nil
	}
	out := &debugpbproto.GetResponse{}
	out.Value = runtime.BytesFrom(unsafe.Pointer(src.value.data), int(src.value.len))
	return out
}

func NewReprGetStoreInfoRequestGenerated(arena *runtime.Arena, src *debugpbproto.GetStoreInfoRequest) *GetStoreInfoRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetStoreInfoRequest)(arena.AllocZero(uintptr(C.sizeof_debugpb_GetStoreInfoRequest)))
	IntoReprGetStoreInfoRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetStoreInfoRequestGenerated(arena *runtime.Arena, dst *GetStoreInfoRequest, src *debugpbproto.GetStoreInfoRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprGetStoreInfoRequestGenerated(src *GetStoreInfoRequest) *debugpbproto.GetStoreInfoRequest {
	if src == nil {
		return nil
	}
	out := &debugpbproto.GetStoreInfoRequest{}
	return out
}

func NewReprGetStoreInfoResponseGenerated(arena *runtime.Arena, src *debugpbproto.GetStoreInfoResponse) *GetStoreInfoResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetStoreInfoResponse)(arena.AllocZero(uintptr(C.sizeof_debugpb_GetStoreInfoResponse)))
	IntoReprGetStoreInfoResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetStoreInfoResponseGenerated(arena *runtime.Arena, dst *GetStoreInfoResponse, src *debugpbproto.GetStoreInfoResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.store_id = C.uint64_t(src.GetStoreId())
	dst.api_version = C.int32_t(int32(src.GetApiVersion()))
}

func FromReprGetStoreInfoResponseGenerated(src *GetStoreInfoResponse) *debugpbproto.GetStoreInfoResponse {
	if src == nil {
		return nil
	}
	out := &debugpbproto.GetStoreInfoResponse{}
	out.StoreId = uint64(src.store_id)
	out.ApiVersion = kvrpcpbproto.APIVersion(int32(src.api_version))
	return out
}

func NewReprInjectFailPointRequestGenerated(arena *runtime.Arena, src *debugpbproto.InjectFailPointRequest) *InjectFailPointRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*InjectFailPointRequest)(arena.AllocZero(uintptr(C.sizeof_debugpb_InjectFailPointRequest)))
	IntoReprInjectFailPointRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprInjectFailPointRequestGenerated(arena *runtime.Arena, dst *InjectFailPointRequest, src *debugpbproto.InjectFailPointRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetName()); length > 0 {
		dst.name.data = (*C.char)(data)
		dst.name.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetActions()); length > 0 {
		dst.actions.data = (*C.char)(data)
		dst.actions.len = C.size_t(length)
	}
}

func FromReprInjectFailPointRequestGenerated(src *InjectFailPointRequest) *debugpbproto.InjectFailPointRequest {
	if src == nil {
		return nil
	}
	out := &debugpbproto.InjectFailPointRequest{}
	out.Name = runtime.StringFrom(unsafe.Pointer(src.name.data), int(src.name.len))
	out.Actions = runtime.StringFrom(unsafe.Pointer(src.actions.data), int(src.actions.len))
	return out
}

func NewReprInjectFailPointResponseGenerated(arena *runtime.Arena, src *debugpbproto.InjectFailPointResponse) *InjectFailPointResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*InjectFailPointResponse)(arena.AllocZero(uintptr(C.sizeof_debugpb_InjectFailPointResponse)))
	IntoReprInjectFailPointResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprInjectFailPointResponseGenerated(arena *runtime.Arena, dst *InjectFailPointResponse, src *debugpbproto.InjectFailPointResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprInjectFailPointResponseGenerated(src *InjectFailPointResponse) *debugpbproto.InjectFailPointResponse {
	if src == nil {
		return nil
	}
	out := &debugpbproto.InjectFailPointResponse{}
	return out
}

func NewReprListFailPointsRequestGenerated(arena *runtime.Arena, src *debugpbproto.ListFailPointsRequest) *ListFailPointsRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ListFailPointsRequest)(arena.AllocZero(uintptr(C.sizeof_debugpb_ListFailPointsRequest)))
	IntoReprListFailPointsRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprListFailPointsRequestGenerated(arena *runtime.Arena, dst *ListFailPointsRequest, src *debugpbproto.ListFailPointsRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprListFailPointsRequestGenerated(src *ListFailPointsRequest) *debugpbproto.ListFailPointsRequest {
	if src == nil {
		return nil
	}
	out := &debugpbproto.ListFailPointsRequest{}
	return out
}

func NewReprListFailPointsResponseGenerated(arena *runtime.Arena, src *debugpbproto.ListFailPointsResponse) *ListFailPointsResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ListFailPointsResponse)(arena.AllocZero(uintptr(C.sizeof_debugpb_ListFailPointsResponse)))
	IntoReprListFailPointsResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprListFailPointsResponseGenerated(arena *runtime.Arena, dst *ListFailPointsResponse, src *debugpbproto.ListFailPointsResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetEntries(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*ListFailPointsResponse_Entry)(nil)))
		array := unsafe.Slice((**ListFailPointsResponse_Entry)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprListFailPointsResponse_EntryGenerated(arena, value)
		}
		dst.entries.data = (**ListFailPointsResponse_Entry)(ptr)
		dst.entries.len = C.size_t(len(values))
		dst.entries.cap = C.size_t(len(values))
	}
}

func FromReprListFailPointsResponseGenerated(src *ListFailPointsResponse) *debugpbproto.ListFailPointsResponse {
	if src == nil {
		return nil
	}
	out := &debugpbproto.ListFailPointsResponse{}
	if src.entries.data != nil && src.entries.len > 0 {
		length := int(src.entries.len)
		ptrs := unsafe.Slice((**ListFailPointsResponse_Entry)(unsafe.Pointer(src.entries.data)), length)
		out.Entries = make([]*debugpbproto.ListFailPointsResponse_Entry, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Entries = append(out.Entries, FromReprListFailPointsResponse_EntryGenerated(ptr))
		}
	}
	return out
}

func NewReprListFailPointsResponse_EntryGenerated(arena *runtime.Arena, src *debugpbproto.ListFailPointsResponse_Entry) *ListFailPointsResponse_Entry {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ListFailPointsResponse_Entry)(arena.AllocZero(uintptr(C.sizeof_debugpb_ListFailPointsResponse_Entry)))
	IntoReprListFailPointsResponse_EntryGenerated(arena, ptr, src)
	return ptr
}

func IntoReprListFailPointsResponse_EntryGenerated(arena *runtime.Arena, dst *ListFailPointsResponse_Entry, src *debugpbproto.ListFailPointsResponse_Entry) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetName()); length > 0 {
		dst.name.data = (*C.char)(data)
		dst.name.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetActions()); length > 0 {
		dst.actions.data = (*C.char)(data)
		dst.actions.len = C.size_t(length)
	}
}

func FromReprListFailPointsResponse_EntryGenerated(src *ListFailPointsResponse_Entry) *debugpbproto.ListFailPointsResponse_Entry {
	if src == nil {
		return nil
	}
	out := &debugpbproto.ListFailPointsResponse_Entry{}
	out.Name = runtime.StringFrom(unsafe.Pointer(src.name.data), int(src.name.len))
	out.Actions = runtime.StringFrom(unsafe.Pointer(src.actions.data), int(src.actions.len))
	return out
}

func NewReprModifyTikvConfigRequestGenerated(arena *runtime.Arena, src *debugpbproto.ModifyTikvConfigRequest) *ModifyTikvConfigRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ModifyTikvConfigRequest)(arena.AllocZero(uintptr(C.sizeof_debugpb_ModifyTikvConfigRequest)))
	IntoReprModifyTikvConfigRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprModifyTikvConfigRequestGenerated(arena *runtime.Arena, dst *ModifyTikvConfigRequest, src *debugpbproto.ModifyTikvConfigRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.module = C.int32_t(int32(src.GetModule()))
	if data, length := arena.AllocString(src.GetConfigName()); length > 0 {
		dst.config_name.data = (*C.char)(data)
		dst.config_name.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetConfigValue()); length > 0 {
		dst.config_value.data = (*C.char)(data)
		dst.config_value.len = C.size_t(length)
	}
}

func FromReprModifyTikvConfigRequestGenerated(src *ModifyTikvConfigRequest) *debugpbproto.ModifyTikvConfigRequest {
	if src == nil {
		return nil
	}
	out := &debugpbproto.ModifyTikvConfigRequest{}
	out.Module = debugpbproto.MODULE(int32(src.module))
	out.ConfigName = runtime.StringFrom(unsafe.Pointer(src.config_name.data), int(src.config_name.len))
	out.ConfigValue = runtime.StringFrom(unsafe.Pointer(src.config_value.data), int(src.config_value.len))
	return out
}

func NewReprModifyTikvConfigResponseGenerated(arena *runtime.Arena, src *debugpbproto.ModifyTikvConfigResponse) *ModifyTikvConfigResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ModifyTikvConfigResponse)(arena.AllocZero(uintptr(C.sizeof_debugpb_ModifyTikvConfigResponse)))
	IntoReprModifyTikvConfigResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprModifyTikvConfigResponseGenerated(arena *runtime.Arena, dst *ModifyTikvConfigResponse, src *debugpbproto.ModifyTikvConfigResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprModifyTikvConfigResponseGenerated(src *ModifyTikvConfigResponse) *debugpbproto.ModifyTikvConfigResponse {
	if src == nil {
		return nil
	}
	out := &debugpbproto.ModifyTikvConfigResponse{}
	return out
}

func NewReprPropertyGenerated(arena *runtime.Arena, src *debugpbproto.Property) *Property {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Property)(arena.AllocZero(uintptr(C.sizeof_debugpb_Property)))
	IntoReprPropertyGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPropertyGenerated(arena *runtime.Arena, dst *Property, src *debugpbproto.Property) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetName()); length > 0 {
		dst.name.data = (*C.char)(data)
		dst.name.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetValue()); length > 0 {
		dst.value.data = (*C.char)(data)
		dst.value.len = C.size_t(length)
	}
}

func FromReprPropertyGenerated(src *Property) *debugpbproto.Property {
	if src == nil {
		return nil
	}
	out := &debugpbproto.Property{}
	out.Name = runtime.StringFrom(unsafe.Pointer(src.name.data), int(src.name.len))
	out.Value = runtime.StringFrom(unsafe.Pointer(src.value.data), int(src.value.len))
	return out
}

func NewReprRaftLogRequestGenerated(arena *runtime.Arena, src *debugpbproto.RaftLogRequest) *RaftLogRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RaftLogRequest)(arena.AllocZero(uintptr(C.sizeof_debugpb_RaftLogRequest)))
	IntoReprRaftLogRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRaftLogRequestGenerated(arena *runtime.Arena, dst *RaftLogRequest, src *debugpbproto.RaftLogRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
	dst.log_index = C.uint64_t(src.GetLogIndex())
}

func FromReprRaftLogRequestGenerated(src *RaftLogRequest) *debugpbproto.RaftLogRequest {
	if src == nil {
		return nil
	}
	out := &debugpbproto.RaftLogRequest{}
	out.RegionId = uint64(src.region_id)
	out.LogIndex = uint64(src.log_index)
	return out
}

func NewReprRaftLogResponseGenerated(arena *runtime.Arena, src *debugpbproto.RaftLogResponse) *RaftLogResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RaftLogResponse)(arena.AllocZero(uintptr(C.sizeof_debugpb_RaftLogResponse)))
	IntoReprRaftLogResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRaftLogResponseGenerated(arena *runtime.Arena, dst *RaftLogResponse, src *debugpbproto.RaftLogResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetEntry(); value != nil {
		dst.entry = (*C.eraftpb_Entry)(unsafe.Pointer(eraftpbffi.NewReprEntryGenerated(arena, value)))
	} else {
		dst.entry = nil
	}
}

func FromReprRaftLogResponseGenerated(src *RaftLogResponse) *debugpbproto.RaftLogResponse {
	if src == nil {
		return nil
	}
	out := &debugpbproto.RaftLogResponse{}
	if src.entry != nil {
		out.Entry = eraftpbffi.FromReprEntryGenerated((*eraftpbffi.Entry)(unsafe.Pointer(src.entry)))
	}
	return out
}

func NewReprRecoverFailPointRequestGenerated(arena *runtime.Arena, src *debugpbproto.RecoverFailPointRequest) *RecoverFailPointRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RecoverFailPointRequest)(arena.AllocZero(uintptr(C.sizeof_debugpb_RecoverFailPointRequest)))
	IntoReprRecoverFailPointRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRecoverFailPointRequestGenerated(arena *runtime.Arena, dst *RecoverFailPointRequest, src *debugpbproto.RecoverFailPointRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetName()); length > 0 {
		dst.name.data = (*C.char)(data)
		dst.name.len = C.size_t(length)
	}
}

func FromReprRecoverFailPointRequestGenerated(src *RecoverFailPointRequest) *debugpbproto.RecoverFailPointRequest {
	if src == nil {
		return nil
	}
	out := &debugpbproto.RecoverFailPointRequest{}
	out.Name = runtime.StringFrom(unsafe.Pointer(src.name.data), int(src.name.len))
	return out
}

func NewReprRecoverFailPointResponseGenerated(arena *runtime.Arena, src *debugpbproto.RecoverFailPointResponse) *RecoverFailPointResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RecoverFailPointResponse)(arena.AllocZero(uintptr(C.sizeof_debugpb_RecoverFailPointResponse)))
	IntoReprRecoverFailPointResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRecoverFailPointResponseGenerated(arena *runtime.Arena, dst *RecoverFailPointResponse, src *debugpbproto.RecoverFailPointResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprRecoverFailPointResponseGenerated(src *RecoverFailPointResponse) *debugpbproto.RecoverFailPointResponse {
	if src == nil {
		return nil
	}
	out := &debugpbproto.RecoverFailPointResponse{}
	return out
}

func NewReprRegionConsistencyCheckRequestGenerated(arena *runtime.Arena, src *debugpbproto.RegionConsistencyCheckRequest) *RegionConsistencyCheckRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RegionConsistencyCheckRequest)(arena.AllocZero(uintptr(C.sizeof_debugpb_RegionConsistencyCheckRequest)))
	IntoReprRegionConsistencyCheckRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionConsistencyCheckRequestGenerated(arena *runtime.Arena, dst *RegionConsistencyCheckRequest, src *debugpbproto.RegionConsistencyCheckRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
}

func FromReprRegionConsistencyCheckRequestGenerated(src *RegionConsistencyCheckRequest) *debugpbproto.RegionConsistencyCheckRequest {
	if src == nil {
		return nil
	}
	out := &debugpbproto.RegionConsistencyCheckRequest{}
	out.RegionId = uint64(src.region_id)
	return out
}

func NewReprRegionConsistencyCheckResponseGenerated(arena *runtime.Arena, src *debugpbproto.RegionConsistencyCheckResponse) *RegionConsistencyCheckResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RegionConsistencyCheckResponse)(arena.AllocZero(uintptr(C.sizeof_debugpb_RegionConsistencyCheckResponse)))
	IntoReprRegionConsistencyCheckResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionConsistencyCheckResponseGenerated(arena *runtime.Arena, dst *RegionConsistencyCheckResponse, src *debugpbproto.RegionConsistencyCheckResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprRegionConsistencyCheckResponseGenerated(src *RegionConsistencyCheckResponse) *debugpbproto.RegionConsistencyCheckResponse {
	if src == nil {
		return nil
	}
	out := &debugpbproto.RegionConsistencyCheckResponse{}
	return out
}

func NewReprRegionInfoRequestGenerated(arena *runtime.Arena, src *debugpbproto.RegionInfoRequest) *RegionInfoRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RegionInfoRequest)(arena.AllocZero(uintptr(C.sizeof_debugpb_RegionInfoRequest)))
	IntoReprRegionInfoRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionInfoRequestGenerated(arena *runtime.Arena, dst *RegionInfoRequest, src *debugpbproto.RegionInfoRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
}

func FromReprRegionInfoRequestGenerated(src *RegionInfoRequest) *debugpbproto.RegionInfoRequest {
	if src == nil {
		return nil
	}
	out := &debugpbproto.RegionInfoRequest{}
	out.RegionId = uint64(src.region_id)
	return out
}

func NewReprRegionInfoResponseGenerated(arena *runtime.Arena, src *debugpbproto.RegionInfoResponse) *RegionInfoResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RegionInfoResponse)(arena.AllocZero(uintptr(C.sizeof_debugpb_RegionInfoResponse)))
	IntoReprRegionInfoResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionInfoResponseGenerated(arena *runtime.Arena, dst *RegionInfoResponse, src *debugpbproto.RegionInfoResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetRaftLocalState(); value != nil {
		dst.raft_local_state = (*C.raft_serverpb_RaftLocalState)(unsafe.Pointer(raft_serverpbffi.NewReprRaftLocalStateGenerated(arena, value)))
	} else {
		dst.raft_local_state = nil
	}
	if value := src.GetRaftApplyState(); value != nil {
		dst.raft_apply_state = (*C.raft_serverpb_RaftApplyState)(unsafe.Pointer(raft_serverpbffi.NewReprRaftApplyStateGenerated(arena, value)))
	} else {
		dst.raft_apply_state = nil
	}
	if value := src.GetRegionLocalState(); value != nil {
		dst.region_local_state = (*C.raft_serverpb_RegionLocalState)(unsafe.Pointer(raft_serverpbffi.NewReprRegionLocalStateGenerated(arena, value)))
	} else {
		dst.region_local_state = nil
	}
}

func FromReprRegionInfoResponseGenerated(src *RegionInfoResponse) *debugpbproto.RegionInfoResponse {
	if src == nil {
		return nil
	}
	out := &debugpbproto.RegionInfoResponse{}
	if src.raft_local_state != nil {
		out.RaftLocalState = raft_serverpbffi.FromReprRaftLocalStateGenerated((*raft_serverpbffi.RaftLocalState)(unsafe.Pointer(src.raft_local_state)))
	}
	if src.raft_apply_state != nil {
		out.RaftApplyState = raft_serverpbffi.FromReprRaftApplyStateGenerated((*raft_serverpbffi.RaftApplyState)(unsafe.Pointer(src.raft_apply_state)))
	}
	if src.region_local_state != nil {
		out.RegionLocalState = raft_serverpbffi.FromReprRegionLocalStateGenerated((*raft_serverpbffi.RegionLocalState)(unsafe.Pointer(src.region_local_state)))
	}
	return out
}

func NewReprRegionSizeRequestGenerated(arena *runtime.Arena, src *debugpbproto.RegionSizeRequest) *RegionSizeRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RegionSizeRequest)(arena.AllocZero(uintptr(C.sizeof_debugpb_RegionSizeRequest)))
	IntoReprRegionSizeRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionSizeRequestGenerated(arena *runtime.Arena, dst *RegionSizeRequest, src *debugpbproto.RegionSizeRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
	runtime.SetStringSlice(arena, unsafe.Pointer(&dst.cfs), src.GetCfs())
}

func FromReprRegionSizeRequestGenerated(src *RegionSizeRequest) *debugpbproto.RegionSizeRequest {
	if src == nil {
		return nil
	}
	out := &debugpbproto.RegionSizeRequest{}
	out.RegionId = uint64(src.region_id)
	out.Cfs = runtime.CopyStringSlice(unsafe.Pointer(&src.cfs))
	return out
}

func NewReprRegionSizeResponseGenerated(arena *runtime.Arena, src *debugpbproto.RegionSizeResponse) *RegionSizeResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RegionSizeResponse)(arena.AllocZero(uintptr(C.sizeof_debugpb_RegionSizeResponse)))
	IntoReprRegionSizeResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionSizeResponseGenerated(arena *runtime.Arena, dst *RegionSizeResponse, src *debugpbproto.RegionSizeResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetEntries(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*RegionSizeResponse_Entry)(nil)))
		array := unsafe.Slice((**RegionSizeResponse_Entry)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprRegionSizeResponse_EntryGenerated(arena, value)
		}
		dst.entries.data = (**RegionSizeResponse_Entry)(ptr)
		dst.entries.len = C.size_t(len(values))
		dst.entries.cap = C.size_t(len(values))
	}
}

func FromReprRegionSizeResponseGenerated(src *RegionSizeResponse) *debugpbproto.RegionSizeResponse {
	if src == nil {
		return nil
	}
	out := &debugpbproto.RegionSizeResponse{}
	if src.entries.data != nil && src.entries.len > 0 {
		length := int(src.entries.len)
		ptrs := unsafe.Slice((**RegionSizeResponse_Entry)(unsafe.Pointer(src.entries.data)), length)
		out.Entries = make([]*debugpbproto.RegionSizeResponse_Entry, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Entries = append(out.Entries, FromReprRegionSizeResponse_EntryGenerated(ptr))
		}
	}
	return out
}

func NewReprRegionSizeResponse_EntryGenerated(arena *runtime.Arena, src *debugpbproto.RegionSizeResponse_Entry) *RegionSizeResponse_Entry {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RegionSizeResponse_Entry)(arena.AllocZero(uintptr(C.sizeof_debugpb_RegionSizeResponse_Entry)))
	IntoReprRegionSizeResponse_EntryGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionSizeResponse_EntryGenerated(arena *runtime.Arena, dst *RegionSizeResponse_Entry, src *debugpbproto.RegionSizeResponse_Entry) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetCf()); length > 0 {
		dst.cf.data = (*C.char)(data)
		dst.cf.len = C.size_t(length)
	}
	dst.size = C.uint64_t(src.GetSize_())
}

func FromReprRegionSizeResponse_EntryGenerated(src *RegionSizeResponse_Entry) *debugpbproto.RegionSizeResponse_Entry {
	if src == nil {
		return nil
	}
	out := &debugpbproto.RegionSizeResponse_Entry{}
	out.Cf = runtime.StringFrom(unsafe.Pointer(src.cf.data), int(src.cf.len))
	out.Size_ = uint64(src.size)
	return out
}

func NewReprResetToVersionRequestGenerated(arena *runtime.Arena, src *debugpbproto.ResetToVersionRequest) *ResetToVersionRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ResetToVersionRequest)(arena.AllocZero(uintptr(C.sizeof_debugpb_ResetToVersionRequest)))
	IntoReprResetToVersionRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprResetToVersionRequestGenerated(arena *runtime.Arena, dst *ResetToVersionRequest, src *debugpbproto.ResetToVersionRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.ts = C.uint64_t(src.GetTs())
}

func FromReprResetToVersionRequestGenerated(src *ResetToVersionRequest) *debugpbproto.ResetToVersionRequest {
	if src == nil {
		return nil
	}
	out := &debugpbproto.ResetToVersionRequest{}
	out.Ts = uint64(src.ts)
	return out
}

func NewReprResetToVersionResponseGenerated(arena *runtime.Arena, src *debugpbproto.ResetToVersionResponse) *ResetToVersionResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ResetToVersionResponse)(arena.AllocZero(uintptr(C.sizeof_debugpb_ResetToVersionResponse)))
	IntoReprResetToVersionResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprResetToVersionResponseGenerated(arena *runtime.Arena, dst *ResetToVersionResponse, src *debugpbproto.ResetToVersionResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprResetToVersionResponseGenerated(src *ResetToVersionResponse) *debugpbproto.ResetToVersionResponse {
	if src == nil {
		return nil
	}
	out := &debugpbproto.ResetToVersionResponse{}
	return out
}

func NewReprScanMvccRequestGenerated(arena *runtime.Arena, src *debugpbproto.ScanMvccRequest) *ScanMvccRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ScanMvccRequest)(arena.AllocZero(uintptr(C.sizeof_debugpb_ScanMvccRequest)))
	IntoReprScanMvccRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprScanMvccRequestGenerated(arena *runtime.Arena, dst *ScanMvccRequest, src *debugpbproto.ScanMvccRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetFromKey()); length > 0 {
		dst.from_key.data = (*C.uint8_t)(data)
		dst.from_key.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetToKey()); length > 0 {
		dst.to_key.data = (*C.uint8_t)(data)
		dst.to_key.len = C.size_t(length)
	}
	dst.limit = C.uint64_t(src.GetLimit())
}

func FromReprScanMvccRequestGenerated(src *ScanMvccRequest) *debugpbproto.ScanMvccRequest {
	if src == nil {
		return nil
	}
	out := &debugpbproto.ScanMvccRequest{}
	out.FromKey = runtime.BytesFrom(unsafe.Pointer(src.from_key.data), int(src.from_key.len))
	out.ToKey = runtime.BytesFrom(unsafe.Pointer(src.to_key.data), int(src.to_key.len))
	out.Limit = uint64(src.limit)
	return out
}

func NewReprScanMvccResponseGenerated(arena *runtime.Arena, src *debugpbproto.ScanMvccResponse) *ScanMvccResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ScanMvccResponse)(arena.AllocZero(uintptr(C.sizeof_debugpb_ScanMvccResponse)))
	IntoReprScanMvccResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprScanMvccResponseGenerated(arena *runtime.Arena, dst *ScanMvccResponse, src *debugpbproto.ScanMvccResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetKey()); length > 0 {
		dst.key.data = (*C.uint8_t)(data)
		dst.key.len = C.size_t(length)
	}
	if value := src.GetInfo(); value != nil {
		dst.info = (*C.kvrpcpb_MvccInfo)(unsafe.Pointer(kvrpcpbffi.NewReprMvccInfoGenerated(arena, value)))
	} else {
		dst.info = nil
	}
}

func FromReprScanMvccResponseGenerated(src *ScanMvccResponse) *debugpbproto.ScanMvccResponse {
	if src == nil {
		return nil
	}
	out := &debugpbproto.ScanMvccResponse{}
	out.Key = runtime.BytesFrom(unsafe.Pointer(src.key.data), int(src.key.len))
	if src.info != nil {
		out.Info = kvrpcpbffi.FromReprMvccInfoGenerated((*kvrpcpbffi.MvccInfo)(unsafe.Pointer(src.info)))
	}
	return out
}
