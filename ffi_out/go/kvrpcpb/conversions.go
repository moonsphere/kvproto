package kvrpcpb

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"

	kvrpcpbproto "github.com/pingcap/kvproto/pkg/kvrpcpb"
	metapbproto "github.com/pingcap/kvproto/pkg/metapb"
	resourcemanagerproto "github.com/pingcap/kvproto/pkg/resource_manager"
	tracepbproto "github.com/pingcap/kvproto/pkg/tracepb"

	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
)

func IntoReprGetRequest(arena *runtime.Arena, dst *GetRequest, src *kvrpcpbproto.GetRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.context = intoReprContext(arena, src.GetContext())
	if key := src.GetKey(); len(key) > 0 {
		if ptr, length := arena.AllocBytes(key); length > 0 {
			dst.key.data = (*C.uint8_t)(ptr)
			dst.key.len = C.size_t(length)
		}
	}
	dst.version = C.uint64_t(src.GetVersion())
}

func NewReprGetRequest(arena *runtime.Arena, src *kvrpcpbproto.GetRequest) *GetRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetRequest)(arena.AllocZero(uintptr(C.sizeof_kvrpcpb_GetRequest)))
	IntoReprGetRequest(arena, ptr, src)
	return ptr
}

func FromReprGetRequest(src *GetRequest) *kvrpcpbproto.GetRequest {
	if src == nil {
		return nil
	}
	out := &kvrpcpbproto.GetRequest{}
	if ctx := fromReprContext(src.context); ctx != nil {
		out.Context = ctx
	}
	if src.key.data != nil && src.key.len > 0 {
		out.Key = runtime.BytesFrom(unsafe.Pointer(src.key.data), int(src.key.len))
	}
	out.Version = uint64(src.version)
	return out
}

func IntoReprGetResponse(arena *runtime.Arena, dst *GetResponse, src *kvrpcpbproto.GetResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.region_error = nil // TODO: support errorpb.Error conversion when needed.
	if err := src.GetError(); err != nil {
		dst.error = intoReprKeyError(arena, err)
	}
	if value := src.GetValue(); len(value) > 0 {
		if ptr, length := arena.AllocBytes(value); length > 0 {
			dst.value.data = (*C.uint8_t)(ptr)
			dst.value.len = C.size_t(length)
		}
	}
	dst.not_found = C.bool(src.GetNotFound())
	if details := src.GetExecDetailsV2(); details != nil {
		dst.exec_details_v2 = intoReprExecDetailsV2(arena, details)
	}
}

func NewReprGetResponse(arena *runtime.Arena, src *kvrpcpbproto.GetResponse) *GetResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetResponse)(arena.AllocZero(uintptr(C.sizeof_kvrpcpb_GetResponse)))
	IntoReprGetResponse(arena, ptr, src)
	return ptr
}

func FromReprGetResponse(src *GetResponse) *kvrpcpbproto.GetResponse {
	if src == nil {
		return nil
	}
	out := &kvrpcpbproto.GetResponse{}
	out.RegionError = nil // TODO: support errorpb.Error conversion when needed.
	if src.error != nil {
		out.Error = fromReprKeyError(src.error)
	}
	if src.value.data != nil && src.value.len > 0 {
		out.Value = runtime.BytesFrom(unsafe.Pointer(src.value.data), int(src.value.len))
	}
	out.NotFound = bool(src.not_found)
	if src.exec_details_v2 != nil {
		out.ExecDetailsV2 = fromReprExecDetailsV2(src.exec_details_v2)
	}
	return out
}

func intoReprContext(arena *runtime.Arena, src *kvrpcpbproto.Context) *Context {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Context)(arena.AllocZero(uintptr(C.sizeof_kvrpcpb_Context)))
	ptr.region_id = C.uint64_t(src.GetRegionId())
	if epoch := src.GetRegionEpoch(); epoch != nil {
		ptr.region_epoch = intoReprRegionEpoch(arena, epoch)
	}
	if peer := src.GetPeer(); peer != nil {
		ptr.peer = intoReprPeer(arena, peer)
	}
	ptr.term = C.uint64_t(src.GetTerm())
	ptr.priority = C.int32_t(src.GetPriority())
	ptr.isolation_level = C.int32_t(src.GetIsolationLevel())
	ptr.not_fill_cache = C.bool(src.GetNotFillCache())
	ptr.sync_log = C.bool(src.GetSyncLog())
	ptr.record_time_stat = C.bool(src.GetRecordTimeStat())
	ptr.record_scan_stat = C.bool(src.GetRecordScanStat())
	ptr.replica_read = C.bool(src.GetReplicaRead())
	if data, length := arena.AllocUint64Slice(src.GetResolvedLocks()); length > 0 {
		ptr.resolved_locks.data = (*C.uint64_t)(data)
		ptr.resolved_locks.len = C.size_t(length)
		ptr.resolved_locks.cap = C.size_t(length)
	}
	ptr.max_execution_duration_ms = C.uint64_t(src.GetMaxExecutionDurationMs())
	ptr.applied_index = C.uint64_t(src.GetAppliedIndex())
	ptr.task_id = C.uint64_t(src.GetTaskId())
	ptr.stale_read = C.bool(src.GetStaleRead())
	if tag, length := arena.AllocBytes(src.GetResourceGroupTag()); length > 0 {
		ptr.resource_group_tag.data = (*C.uint8_t)(tag)
		ptr.resource_group_tag.len = C.size_t(length)
	}
	ptr.disk_full_opt = C.int32_t(src.GetDiskFullOpt())
	ptr.is_retry_request = C.bool(src.GetIsRetryRequest())
	ptr.api_version = C.int32_t(src.GetApiVersion())
	if data, length := arena.AllocUint64Slice(src.GetCommittedLocks()); length > 0 {
		ptr.committed_locks.data = (*C.uint64_t)(data)
		ptr.committed_locks.len = C.size_t(length)
		ptr.committed_locks.cap = C.size_t(length)
	}
	if trace := src.GetTraceContext(); trace != nil {
		ptr.trace_context = intoReprTraceContext(arena, trace)
	}
	if s, length := arena.AllocString(src.GetRequestSource()); length > 0 {
		ptr.request_source.data = (*C.char)(s)
		ptr.request_source.len = C.size_t(length)
	}
	ptr.txn_source = C.uint64_t(src.GetTxnSource())
	ptr.busy_threshold_ms = C.uint32_t(src.GetBusyThresholdMs())
	if rcc := src.GetResourceControlContext(); rcc != nil {
		ptr.resource_control_context = intoReprResourceControlContext(arena, rcc)
	}
	if name, length := arena.AllocString(src.GetKeyspaceName()); length > 0 {
		ptr.keyspace_name.data = (*C.char)(name)
		ptr.keyspace_name.len = C.size_t(length)
	}
	ptr.keyspace_id = C.uint32_t(src.GetKeyspaceId())
	ptr.buckets_version = C.uint64_t(src.GetBucketsVersion())
	if stmt := src.GetSourceStmt(); stmt != nil {
		ptr.source_stmt = intoReprSourceStmt(arena, stmt)
	}
	ptr.cluster_id = C.uint64_t(src.GetClusterId())
	return ptr
}

func fromReprContext(src *Context) *kvrpcpbproto.Context {
	if src == nil {
		return nil
	}
	out := &kvrpcpbproto.Context{}
	out.RegionId = uint64(src.region_id)
	if src.region_epoch != nil {
		out.RegionEpoch = fromReprRegionEpoch(src.region_epoch)
	}
	if src.peer != nil {
		out.Peer = fromReprPeer(src.peer)
	}
	out.Term = uint64(src.term)
	out.Priority = kvrpcpbproto.CommandPri(src.priority)
	out.IsolationLevel = kvrpcpbproto.IsolationLevel(src.isolation_level)
	out.NotFillCache = bool(src.not_fill_cache)
	out.SyncLog = bool(src.sync_log)
	out.RecordTimeStat = bool(src.record_time_stat)
	out.RecordScanStat = bool(src.record_scan_stat)
	out.ReplicaRead = bool(src.replica_read)
	if src.resolved_locks.data != nil && src.resolved_locks.len > 0 {
		out.ResolvedLocks = runtime.Uint64SliceFrom(
			unsafe.Pointer(src.resolved_locks.data),
			int(src.resolved_locks.len),
		)
	}
	out.MaxExecutionDurationMs = uint64(src.max_execution_duration_ms)
	out.AppliedIndex = uint64(src.applied_index)
	out.TaskId = uint64(src.task_id)
	out.StaleRead = bool(src.stale_read)
	out.ResourceGroupTag = runtime.BytesFrom(
		unsafe.Pointer(src.resource_group_tag.data),
		int(src.resource_group_tag.len),
	)
	out.DiskFullOpt = kvrpcpbproto.DiskFullOpt(src.disk_full_opt)
	out.IsRetryRequest = bool(src.is_retry_request)
	out.ApiVersion = kvrpcpbproto.APIVersion(src.api_version)
	if src.committed_locks.data != nil && src.committed_locks.len > 0 {
		out.CommittedLocks = runtime.Uint64SliceFrom(
			unsafe.Pointer(src.committed_locks.data),
			int(src.committed_locks.len),
		)
	}
	if src.trace_context != nil {
		out.TraceContext = fromReprTraceContext(src.trace_context)
	}
	out.RequestSource = runtime.StringFrom(
		unsafe.Pointer(src.request_source.data),
		int(src.request_source.len),
	)
	out.TxnSource = uint64(src.txn_source)
	out.BusyThresholdMs = uint32(src.busy_threshold_ms)
	if src.resource_control_context != nil {
		out.ResourceControlContext = fromReprResourceControlContext(src.resource_control_context)
	}
	out.KeyspaceName = runtime.StringFrom(
		unsafe.Pointer(src.keyspace_name.data),
		int(src.keyspace_name.len),
	)
	out.KeyspaceId = uint32(src.keyspace_id)
	out.BucketsVersion = uint64(src.buckets_version)
	if src.source_stmt != nil {
		out.SourceStmt = fromReprSourceStmt(src.source_stmt)
	}
	out.ClusterId = uint64(src.cluster_id)
	return out
}

func intoReprRegionEpoch(arena *runtime.Arena, src *metapbproto.RegionEpoch) *C.metapb_RegionEpoch {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*C.metapb_RegionEpoch)(arena.AllocZero(uintptr(C.sizeof_metapb_RegionEpoch)))
	ptr.conf_ver = C.uint64_t(src.GetConfVer())
	ptr.version = C.uint64_t(src.GetVersion())
	return ptr
}

func fromReprRegionEpoch(src *C.metapb_RegionEpoch) *metapbproto.RegionEpoch {
	if src == nil {
		return nil
	}
	out := &metapbproto.RegionEpoch{}
	out.ConfVer = uint64(src.conf_ver)
	out.Version = uint64(src.version)
	return out
}

func intoReprPeer(arena *runtime.Arena, src *metapbproto.Peer) *C.metapb_Peer {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*C.metapb_Peer)(arena.AllocZero(uintptr(C.sizeof_metapb_Peer)))
	ptr.id = C.uint64_t(src.GetId())
	ptr.store_id = C.uint64_t(src.GetStoreId())
	ptr.role = C.int32_t(src.GetRole())
	ptr.is_witness = C.bool(src.GetIsWitness())
	return ptr
}

func fromReprPeer(src *C.metapb_Peer) *metapbproto.Peer {
	if src == nil {
		return nil
	}
	out := &metapbproto.Peer{}
	out.Id = uint64(src.id)
	out.StoreId = uint64(src.store_id)
	out.Role = metapbproto.PeerRole(src.role)
	out.IsWitness = bool(src.is_witness)
	return out
}

func intoReprTraceContext(arena *runtime.Arena, src *tracepbproto.TraceContext) *C.tracepb_TraceContext {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*C.tracepb_TraceContext)(arena.AllocZero(uintptr(C.sizeof_tracepb_TraceContext)))
	if spans := src.GetRemoteParentSpans(); len(spans) > 0 {
		ptr.remote_parent_spans = makeRemoteParentSpanSlice(arena, spans)
	}
	ptr.duration_threshold_ms = C.uint32_t(src.GetDurationThresholdMs())
	return ptr
}

func fromReprTraceContext(src *C.tracepb_TraceContext) *tracepbproto.TraceContext {
	if src == nil {
		return nil
	}
	out := &tracepbproto.TraceContext{}
	if src.remote_parent_spans.data != nil && src.remote_parent_spans.len > 0 {
		length := int(src.remote_parent_spans.len)
		array := unsafe.Slice(
			(**C.tracepb_RemoteParentSpan)(unsafe.Pointer(src.remote_parent_spans.data)),
			length,
		)
		for _, ptr := range array {
			if ptr == nil {
				continue
			}
			out.RemoteParentSpans = append(out.RemoteParentSpans, &tracepbproto.RemoteParentSpan{
				TraceId: uint64(ptr.trace_id),
				SpanId:  uint64(ptr.span_id),
			})
		}
	}
	out.DurationThresholdMs = uint32(src.duration_threshold_ms)
	return out
}

func makeRemoteParentSpanSlice(arena *runtime.Arena, spans []*tracepbproto.RemoteParentSpan) C.kvproto_slice_ptrRemoteParentSpan {
	var out C.kvproto_slice_ptrRemoteParentSpan
	if len(spans) == 0 {
		return out
	}
	ptr := arena.AllocZero(uintptr(len(spans)) * unsafe.Sizeof((*C.tracepb_RemoteParentSpan)(nil)))
	array := unsafe.Slice((**C.tracepb_RemoteParentSpan)(ptr), len(spans))
	for i, span := range spans {
		entry := (*C.tracepb_RemoteParentSpan)(arena.AllocZero(uintptr(C.sizeof_tracepb_RemoteParentSpan)))
		if span != nil {
			entry.trace_id = C.uint64_t(span.GetTraceId())
			entry.span_id = C.uint64_t(span.GetSpanId())
		}
		array[i] = entry
	}
	out.data = (**C.tracepb_RemoteParentSpan)(ptr)
	out.len = C.size_t(len(spans))
	out.cap = C.size_t(len(spans))
	return out
}

func intoReprResourceControlContext(arena *runtime.Arena, src *kvrpcpbproto.ResourceControlContext) *ResourceControlContext {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ResourceControlContext)(arena.AllocZero(uintptr(C.sizeof_kvrpcpb_ResourceControlContext)))
	if name, length := arena.AllocString(src.GetResourceGroupName()); length > 0 {
		ptr.resource_group_name.data = (*C.char)(name)
		ptr.resource_group_name.len = C.size_t(length)
	}
	if penalty := src.GetPenalty(); penalty != nil {
		ptr.penalty = intoReprConsumption(arena, penalty)
	}
	ptr.override_priority = C.uint64_t(src.GetOverridePriority())
	return ptr
}

func fromReprResourceControlContext(src *ResourceControlContext) *kvrpcpbproto.ResourceControlContext {
	if src == nil {
		return nil
	}
	out := &kvrpcpbproto.ResourceControlContext{}
	out.ResourceGroupName = runtime.StringFrom(
		unsafe.Pointer(src.resource_group_name.data),
		int(src.resource_group_name.len),
	)
	if src.penalty != nil {
		out.Penalty = fromReprConsumption(src.penalty)
	}
	out.OverridePriority = uint64(src.override_priority)
	return out
}

func intoReprConsumption(arena *runtime.Arena, src *resourcemanagerproto.Consumption) *C.resource_manager_Consumption {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*C.resource_manager_Consumption)(arena.AllocZero(uintptr(C.sizeof_resource_manager_Consumption)))
	ptr.r_r_u = C.double(src.GetRRU())
	ptr.w_r_u = C.double(src.GetWRU())
	ptr.read_bytes = C.double(src.GetReadBytes())
	ptr.write_bytes = C.double(src.GetWriteBytes())
	ptr.total_cpu_time_ms = C.double(src.GetTotalCpuTimeMs())
	ptr.sql_layer_cpu_time_ms = C.double(src.GetSqlLayerCpuTimeMs())
	ptr.kv_read_rpc_count = C.double(src.GetKvReadRpcCount())
	ptr.kv_write_rpc_count = C.double(src.GetKvWriteRpcCount())
	ptr.read_cross_az_traffic_bytes = C.uint64_t(src.GetReadCrossAzTrafficBytes())
	ptr.write_cross_az_traffic_bytes = C.uint64_t(src.GetWriteCrossAzTrafficBytes())
	return ptr
}

func fromReprConsumption(src *C.resource_manager_Consumption) *resourcemanagerproto.Consumption {
	if src == nil {
		return nil
	}
	out := &resourcemanagerproto.Consumption{}
	out.RRU = float64(src.r_r_u)
	out.WRU = float64(src.w_r_u)
	out.ReadBytes = float64(src.read_bytes)
	out.WriteBytes = float64(src.write_bytes)
	out.TotalCpuTimeMs = float64(src.total_cpu_time_ms)
	out.SqlLayerCpuTimeMs = float64(src.sql_layer_cpu_time_ms)
	out.KvReadRpcCount = float64(src.kv_read_rpc_count)
	out.KvWriteRpcCount = float64(src.kv_write_rpc_count)
	out.ReadCrossAzTrafficBytes = uint64(src.read_cross_az_traffic_bytes)
	out.WriteCrossAzTrafficBytes = uint64(src.write_cross_az_traffic_bytes)
	return out
}

func intoReprSourceStmt(arena *runtime.Arena, src *kvrpcpbproto.SourceStmt) *SourceStmt {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SourceStmt)(arena.AllocZero(uintptr(C.sizeof_kvrpcpb_SourceStmt)))
	ptr.start_ts = C.uint64_t(src.GetStartTs())
	ptr.connection_id = C.uint64_t(src.GetConnectionId())
	ptr.stmt_id = C.uint64_t(src.GetStmtId())
	if alias, length := arena.AllocString(src.GetSessionAlias()); length > 0 {
		ptr.session_alias.data = (*C.char)(alias)
		ptr.session_alias.len = C.size_t(length)
	}
	return ptr
}

func fromReprSourceStmt(src *SourceStmt) *kvrpcpbproto.SourceStmt {
	if src == nil {
		return nil
	}
	out := &kvrpcpbproto.SourceStmt{}
	out.StartTs = uint64(src.start_ts)
	out.ConnectionId = uint64(src.connection_id)
	out.StmtId = uint64(src.stmt_id)
	out.SessionAlias = runtime.StringFrom(
		unsafe.Pointer(src.session_alias.data),
		int(src.session_alias.len),
	)
	return out
}

func intoReprExecDetailsV2(arena *runtime.Arena, src *kvrpcpbproto.ExecDetailsV2) *ExecDetailsV2 {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ExecDetailsV2)(arena.AllocZero(uintptr(C.sizeof_kvrpcpb_ExecDetailsV2)))
	if td := src.GetTimeDetail(); td != nil {
		ptr.time_detail = intoReprTimeDetail(arena, td)
	}
	if sd := src.GetScanDetailV2(); sd != nil {
		ptr.scan_detail_v2 = intoReprScanDetailV2(arena, sd)
	}
	if wd := src.GetWriteDetail(); wd != nil {
		ptr.write_detail = intoReprWriteDetail(arena, wd)
	}
	if td2 := src.GetTimeDetailV2(); td2 != nil {
		ptr.time_detail_v2 = intoReprTimeDetailV2(arena, td2)
	}
	return ptr
}

func fromReprExecDetailsV2(src *ExecDetailsV2) *kvrpcpbproto.ExecDetailsV2 {
	if src == nil {
		return nil
	}
	out := &kvrpcpbproto.ExecDetailsV2{}
	if src.time_detail != nil {
		out.TimeDetail = fromReprTimeDetail(src.time_detail)
	}
	if src.scan_detail_v2 != nil {
		out.ScanDetailV2 = fromReprScanDetailV2(src.scan_detail_v2)
	}
	if src.write_detail != nil {
		out.WriteDetail = fromReprWriteDetail(src.write_detail)
	}
	if src.time_detail_v2 != nil {
		out.TimeDetailV2 = fromReprTimeDetailV2(src.time_detail_v2)
	}
	return out
}

func intoReprTimeDetail(arena *runtime.Arena, src *kvrpcpbproto.TimeDetail) *TimeDetail {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TimeDetail)(arena.AllocZero(uintptr(C.sizeof_kvrpcpb_TimeDetail)))
	ptr.wait_wall_time_ms = C.uint64_t(src.GetWaitWallTimeMs())
	ptr.process_wall_time_ms = C.uint64_t(src.GetProcessWallTimeMs())
	ptr.kv_read_wall_time_ms = C.uint64_t(src.GetKvReadWallTimeMs())
	ptr.total_rpc_wall_time_ns = C.uint64_t(src.GetTotalRpcWallTimeNs())
	return ptr
}

func fromReprTimeDetail(src *TimeDetail) *kvrpcpbproto.TimeDetail {
	if src == nil {
		return nil
	}
	out := &kvrpcpbproto.TimeDetail{}
	out.WaitWallTimeMs = uint64(src.wait_wall_time_ms)
	out.ProcessWallTimeMs = uint64(src.process_wall_time_ms)
	out.KvReadWallTimeMs = uint64(src.kv_read_wall_time_ms)
	out.TotalRpcWallTimeNs = uint64(src.total_rpc_wall_time_ns)
	return out
}

func intoReprTimeDetailV2(arena *runtime.Arena, src *kvrpcpbproto.TimeDetailV2) *TimeDetailV2 {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TimeDetailV2)(arena.AllocZero(uintptr(C.sizeof_kvrpcpb_TimeDetailV2)))
	ptr.wait_wall_time_ns = C.uint64_t(src.GetWaitWallTimeNs())
	ptr.process_wall_time_ns = C.uint64_t(src.GetProcessWallTimeNs())
	ptr.process_suspend_wall_time_ns = C.uint64_t(src.GetProcessSuspendWallTimeNs())
	ptr.kv_read_wall_time_ns = C.uint64_t(src.GetKvReadWallTimeNs())
	ptr.total_rpc_wall_time_ns = C.uint64_t(src.GetTotalRpcWallTimeNs())
	ptr.kv_grpc_process_time_ns = C.uint64_t(src.GetKvGrpcProcessTimeNs())
	ptr.kv_grpc_wait_time_ns = C.uint64_t(src.GetKvGrpcWaitTimeNs())
	return ptr
}

func fromReprTimeDetailV2(src *TimeDetailV2) *kvrpcpbproto.TimeDetailV2 {
	if src == nil {
		return nil
	}
	out := &kvrpcpbproto.TimeDetailV2{}
	out.WaitWallTimeNs = uint64(src.wait_wall_time_ns)
	out.ProcessWallTimeNs = uint64(src.process_wall_time_ns)
	out.ProcessSuspendWallTimeNs = uint64(src.process_suspend_wall_time_ns)
	out.KvReadWallTimeNs = uint64(src.kv_read_wall_time_ns)
	out.TotalRpcWallTimeNs = uint64(src.total_rpc_wall_time_ns)
	out.KvGrpcProcessTimeNs = uint64(src.kv_grpc_process_time_ns)
	out.KvGrpcWaitTimeNs = uint64(src.kv_grpc_wait_time_ns)
	return out
}

func intoReprScanDetailV2(arena *runtime.Arena, src *kvrpcpbproto.ScanDetailV2) *ScanDetailV2 {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ScanDetailV2)(arena.AllocZero(uintptr(C.sizeof_kvrpcpb_ScanDetailV2)))
	ptr.processed_versions = C.uint64_t(src.GetProcessedVersions())
	ptr.total_versions = C.uint64_t(src.GetTotalVersions())
	ptr.rocksdb_delete_skipped_count = C.uint64_t(src.GetRocksdbDeleteSkippedCount())
	ptr.rocksdb_key_skipped_count = C.uint64_t(src.GetRocksdbKeySkippedCount())
	ptr.rocksdb_block_cache_hit_count = C.uint64_t(src.GetRocksdbBlockCacheHitCount())
	ptr.rocksdb_block_read_count = C.uint64_t(src.GetRocksdbBlockReadCount())
	ptr.rocksdb_block_read_byte = C.uint64_t(src.GetRocksdbBlockReadByte())
	ptr.processed_versions_size = C.uint64_t(src.GetProcessedVersionsSize())
	ptr.rocksdb_block_read_nanos = C.uint64_t(src.GetRocksdbBlockReadNanos())
	ptr.get_snapshot_nanos = C.uint64_t(src.GetGetSnapshotNanos())
	ptr.read_index_propose_wait_nanos = C.uint64_t(src.GetReadIndexProposeWaitNanos())
	ptr.read_index_confirm_wait_nanos = C.uint64_t(src.GetReadIndexConfirmWaitNanos())
	ptr.read_pool_schedule_wait_nanos = C.uint64_t(src.GetReadPoolScheduleWaitNanos())
	return ptr
}

func fromReprScanDetailV2(src *ScanDetailV2) *kvrpcpbproto.ScanDetailV2 {
	if src == nil {
		return nil
	}
	out := &kvrpcpbproto.ScanDetailV2{}
	out.ProcessedVersions = uint64(src.processed_versions)
	out.TotalVersions = uint64(src.total_versions)
	out.RocksdbDeleteSkippedCount = uint64(src.rocksdb_delete_skipped_count)
	out.RocksdbKeySkippedCount = uint64(src.rocksdb_key_skipped_count)
	out.RocksdbBlockCacheHitCount = uint64(src.rocksdb_block_cache_hit_count)
	out.RocksdbBlockReadCount = uint64(src.rocksdb_block_read_count)
	out.RocksdbBlockReadByte = uint64(src.rocksdb_block_read_byte)
	out.ProcessedVersionsSize = uint64(src.processed_versions_size)
	out.RocksdbBlockReadNanos = uint64(src.rocksdb_block_read_nanos)
	out.GetSnapshotNanos = uint64(src.get_snapshot_nanos)
	out.ReadIndexProposeWaitNanos = uint64(src.read_index_propose_wait_nanos)
	out.ReadIndexConfirmWaitNanos = uint64(src.read_index_confirm_wait_nanos)
	out.ReadPoolScheduleWaitNanos = uint64(src.read_pool_schedule_wait_nanos)
	return out
}

func intoReprWriteDetail(arena *runtime.Arena, src *kvrpcpbproto.WriteDetail) *WriteDetail {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*WriteDetail)(arena.AllocZero(uintptr(C.sizeof_kvrpcpb_WriteDetail)))
	ptr.store_batch_wait_nanos = C.uint64_t(src.GetStoreBatchWaitNanos())
	ptr.propose_send_wait_nanos = C.uint64_t(src.GetProposeSendWaitNanos())
	ptr.persist_log_nanos = C.uint64_t(src.GetPersistLogNanos())
	ptr.raft_db_write_leader_wait_nanos = C.uint64_t(src.GetRaftDbWriteLeaderWaitNanos())
	ptr.raft_db_sync_log_nanos = C.uint64_t(src.GetRaftDbSyncLogNanos())
	ptr.raft_db_write_memtable_nanos = C.uint64_t(src.GetRaftDbWriteMemtableNanos())
	ptr.commit_log_nanos = C.uint64_t(src.GetCommitLogNanos())
	ptr.apply_batch_wait_nanos = C.uint64_t(src.GetApplyBatchWaitNanos())
	ptr.apply_log_nanos = C.uint64_t(src.GetApplyLogNanos())
	ptr.apply_mutex_lock_nanos = C.uint64_t(src.GetApplyMutexLockNanos())
	ptr.apply_write_leader_wait_nanos = C.uint64_t(src.GetApplyWriteLeaderWaitNanos())
	ptr.apply_write_wal_nanos = C.uint64_t(src.GetApplyWriteWalNanos())
	ptr.apply_write_memtable_nanos = C.uint64_t(src.GetApplyWriteMemtableNanos())
	ptr.latch_wait_nanos = C.uint64_t(src.GetLatchWaitNanos())
	ptr.process_nanos = C.uint64_t(src.GetProcessNanos())
	ptr.throttle_nanos = C.uint64_t(src.GetThrottleNanos())
	ptr.pessimistic_lock_wait_nanos = C.uint64_t(src.GetPessimisticLockWaitNanos())
	return ptr
}

func fromReprWriteDetail(src *WriteDetail) *kvrpcpbproto.WriteDetail {
	if src == nil {
		return nil
	}
	out := &kvrpcpbproto.WriteDetail{}
	out.StoreBatchWaitNanos = uint64(src.store_batch_wait_nanos)
	out.ProposeSendWaitNanos = uint64(src.propose_send_wait_nanos)
	out.PersistLogNanos = uint64(src.persist_log_nanos)
	out.RaftDbWriteLeaderWaitNanos = uint64(src.raft_db_write_leader_wait_nanos)
	out.RaftDbSyncLogNanos = uint64(src.raft_db_sync_log_nanos)
	out.RaftDbWriteMemtableNanos = uint64(src.raft_db_write_memtable_nanos)
	out.CommitLogNanos = uint64(src.commit_log_nanos)
	out.ApplyBatchWaitNanos = uint64(src.apply_batch_wait_nanos)
	out.ApplyLogNanos = uint64(src.apply_log_nanos)
	out.ApplyMutexLockNanos = uint64(src.apply_mutex_lock_nanos)
	out.ApplyWriteLeaderWaitNanos = uint64(src.apply_write_leader_wait_nanos)
	out.ApplyWriteWalNanos = uint64(src.apply_write_wal_nanos)
	out.ApplyWriteMemtableNanos = uint64(src.apply_write_memtable_nanos)
	out.LatchWaitNanos = uint64(src.latch_wait_nanos)
	out.ProcessNanos = uint64(src.process_nanos)
	out.ThrottleNanos = uint64(src.throttle_nanos)
	out.PessimisticLockWaitNanos = uint64(src.pessimistic_lock_wait_nanos)
	return out
}

func intoReprKeyError(arena *runtime.Arena, src *kvrpcpbproto.KeyError) *KeyError {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*KeyError)(arena.AllocZero(uintptr(C.sizeof_kvrpcpb_KeyError)))
	if locked := src.GetLocked(); locked != nil {
		ptr.locked = intoReprLockInfo(arena, locked)
	}
	if retryable, length := arena.AllocString(src.GetRetryable()); length > 0 {
		ptr.retryable.data = (*C.char)(retryable)
		ptr.retryable.len = C.size_t(length)
	}
	if abortMsg, length := arena.AllocString(src.GetAbort()); length > 0 {
		ptr.abort.data = (*C.char)(abortMsg)
		ptr.abort.len = C.size_t(length)
	}
	if conflict := src.GetConflict(); conflict != nil {
		ptr.conflict = intoReprWriteConflict(arena, conflict)
	}
	if exist := src.GetAlreadyExist(); exist != nil {
		ptr.already_exist = intoReprAlreadyExist(arena, exist)
	}
	if expired := src.GetCommitTsExpired(); expired != nil {
		ptr.commit_ts_expired = intoReprCommitTsExpired(arena, expired)
	}
	if txnNotFound := src.GetTxnNotFound(); txnNotFound != nil {
		ptr.txn_not_found = intoReprTxnNotFound(arena, txnNotFound)
	}
	if tooLarge := src.GetCommitTsTooLarge(); tooLarge != nil {
		ptr.commit_ts_too_large = intoReprCommitTsTooLarge(arena, tooLarge)
	}
	if assertion := src.GetAssertionFailed(); assertion != nil {
		ptr.assertion_failed = intoReprAssertionFailed(arena, assertion)
	}
	if primaryMismatch := src.GetPrimaryMismatch(); primaryMismatch != nil {
		ptr.primary_mismatch = intoReprPrimaryMismatch(arena, primaryMismatch)
	}
	if txnLockNotFound := src.GetTxnLockNotFound(); txnLockNotFound != nil {
		ptr.txn_lock_not_found = intoReprTxnLockNotFound(arena, txnLockNotFound)
	}
	return ptr
}

func fromReprKeyError(src *KeyError) *kvrpcpbproto.KeyError {
	if src == nil {
		return nil
	}
	out := &kvrpcpbproto.KeyError{}
	if src.locked != nil {
		out.Locked = fromReprLockInfo(src.locked)
	}
	out.Retryable = runtime.StringFrom(
		unsafe.Pointer(src.retryable.data),
		int(src.retryable.len),
	)
	out.Abort = runtime.StringFrom(
		unsafe.Pointer(src.abort.data),
		int(src.abort.len),
	)
	if src.conflict != nil {
		out.Conflict = fromReprWriteConflict(src.conflict)
	}
	if src.already_exist != nil {
		out.AlreadyExist = fromReprAlreadyExist(src.already_exist)
	}
	if src.commit_ts_expired != nil {
		out.CommitTsExpired = fromReprCommitTsExpired(src.commit_ts_expired)
	}
	if src.txn_not_found != nil {
		out.TxnNotFound = fromReprTxnNotFound(src.txn_not_found)
	}
	if src.commit_ts_too_large != nil {
		out.CommitTsTooLarge = fromReprCommitTsTooLarge(src.commit_ts_too_large)
	}
	if src.assertion_failed != nil {
		out.AssertionFailed = fromReprAssertionFailed(src.assertion_failed)
	}
	if src.primary_mismatch != nil {
		out.PrimaryMismatch = fromReprPrimaryMismatch(src.primary_mismatch)
	}
	if src.txn_lock_not_found != nil {
		out.TxnLockNotFound = fromReprTxnLockNotFound(src.txn_lock_not_found)
	}
	return out
}

func intoReprLockInfo(arena *runtime.Arena, src *kvrpcpbproto.LockInfo) *LockInfo {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*LockInfo)(arena.AllocZero(uintptr(C.sizeof_kvrpcpb_LockInfo)))
	if primary, length := arena.AllocBytes(src.GetPrimaryLock()); length > 0 {
		ptr.primary_lock.data = (*C.uint8_t)(primary)
		ptr.primary_lock.len = C.size_t(length)
	}
	ptr.lock_version = C.uint64_t(src.GetLockVersion())
	if key, length := arena.AllocBytes(src.GetKey()); length > 0 {
		ptr.key.data = (*C.uint8_t)(key)
		ptr.key.len = C.size_t(length)
	}
	ptr.lock_ttl = C.uint64_t(src.GetLockTtl())
	ptr.txn_size = C.uint64_t(src.GetTxnSize())
	ptr.lock_type = C.int32_t(src.GetLockType())
	ptr.lock_for_update_ts = C.uint64_t(src.GetLockForUpdateTs())
	ptr.use_async_commit = C.bool(src.GetUseAsyncCommit())
	ptr.min_commit_ts = C.uint64_t(src.GetMinCommitTs())
	if secs := src.GetSecondaries(); len(secs) > 0 {
		setBytesViewSlice(arena, &ptr.secondaries, secs)
	}
	ptr.duration_to_last_update_ms = C.uint64_t(src.GetDurationToLastUpdateMs())
	ptr.is_txn_file = C.bool(src.GetIsTxnFile())
	return ptr
}

func fromReprLockInfo(src *LockInfo) *kvrpcpbproto.LockInfo {
	if src == nil {
		return nil
	}
	out := &kvrpcpbproto.LockInfo{}
	out.PrimaryLock = runtime.BytesFrom(
		unsafe.Pointer(src.primary_lock.data),
		int(src.primary_lock.len),
	)
	out.LockVersion = uint64(src.lock_version)
	out.Key = runtime.BytesFrom(
		unsafe.Pointer(src.key.data),
		int(src.key.len),
	)
	out.LockTtl = uint64(src.lock_ttl)
	out.TxnSize = uint64(src.txn_size)
	out.LockType = kvrpcpbproto.Op(src.lock_type)
	out.LockForUpdateTs = uint64(src.lock_for_update_ts)
	out.UseAsyncCommit = bool(src.use_async_commit)
	out.MinCommitTs = uint64(src.min_commit_ts)
	if src.secondaries.data != nil && src.secondaries.len > 0 {
		length := int(src.secondaries.len)
		array := unsafe.Slice(
			(*C.kvproto_bytes_view)(unsafe.Pointer(src.secondaries.data)),
			length,
		)
		for _, view := range array {
			out.Secondaries = append(out.Secondaries, runtime.BytesFrom(
				unsafe.Pointer(view.data),
				int(view.len),
			))
		}
	}
	out.DurationToLastUpdateMs = uint64(src.duration_to_last_update_ms)
	out.IsTxnFile = bool(src.is_txn_file)
	return out
}

func setBytesViewSlice(arena *runtime.Arena, dst *C.kvproto_slice_kvproto_bytes_view, values [][]byte) {
	if arena == nil || dst == nil {
		return
	}
	if len(values) == 0 {
		dst.data = nil
		dst.len = 0
		dst.cap = 0
		return
	}
	elemSize := unsafe.Sizeof(C.kvproto_bytes_view{})
	ptr := arena.AllocZero(uintptr(len(values)) * elemSize)
	array := unsafe.Slice((*C.kvproto_bytes_view)(ptr), len(values))
	for i, v := range values {
		if data, length := arena.AllocBytes(v); length > 0 {
			array[i].data = (*C.uint8_t)(data)
			array[i].len = C.size_t(length)
		}
	}
	dst.data = (*C.kvproto_bytes_view)(ptr)
	dst.len = C.size_t(len(values))
	dst.cap = C.size_t(len(values))
}

func intoReprWriteConflict(arena *runtime.Arena, src *kvrpcpbproto.WriteConflict) *WriteConflict {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*WriteConflict)(arena.AllocZero(uintptr(C.sizeof_kvrpcpb_WriteConflict)))
	ptr.start_ts = C.uint64_t(src.GetStartTs())
	ptr.conflict_ts = C.uint64_t(src.GetConflictTs())
	if key, length := arena.AllocBytes(src.GetKey()); length > 0 {
		ptr.key.data = (*C.uint8_t)(key)
		ptr.key.len = C.size_t(length)
	}
	if primary, length := arena.AllocBytes(src.GetPrimary()); length > 0 {
		ptr.primary.data = (*C.uint8_t)(primary)
		ptr.primary.len = C.size_t(length)
	}
	ptr.conflict_commit_ts = C.uint64_t(src.GetConflictCommitTs())
	ptr.reason = C.int32_t(src.GetReason())
	return ptr
}

func fromReprWriteConflict(src *WriteConflict) *kvrpcpbproto.WriteConflict {
	if src == nil {
		return nil
	}
	out := &kvrpcpbproto.WriteConflict{}
	out.StartTs = uint64(src.start_ts)
	out.ConflictTs = uint64(src.conflict_ts)
	out.Key = runtime.BytesFrom(
		unsafe.Pointer(src.key.data),
		int(src.key.len),
	)
	out.Primary = runtime.BytesFrom(
		unsafe.Pointer(src.primary.data),
		int(src.primary.len),
	)
	out.ConflictCommitTs = uint64(src.conflict_commit_ts)
	out.Reason = kvrpcpbproto.WriteConflict_Reason(src.reason)
	return out
}

func intoReprAlreadyExist(arena *runtime.Arena, src *kvrpcpbproto.AlreadyExist) *AlreadyExist {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*AlreadyExist)(arena.AllocZero(uintptr(C.sizeof_kvrpcpb_AlreadyExist)))
	if key, length := arena.AllocBytes(src.GetKey()); length > 0 {
		ptr.key.data = (*C.uint8_t)(key)
		ptr.key.len = C.size_t(length)
	}
	return ptr
}

func fromReprAlreadyExist(src *AlreadyExist) *kvrpcpbproto.AlreadyExist {
	if src == nil {
		return nil
	}
	out := &kvrpcpbproto.AlreadyExist{}
	out.Key = runtime.BytesFrom(
		unsafe.Pointer(src.key.data),
		int(src.key.len),
	)
	return out
}

func intoReprCommitTsExpired(arena *runtime.Arena, src *kvrpcpbproto.CommitTsExpired) *CommitTsExpired {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CommitTsExpired)(arena.AllocZero(uintptr(C.sizeof_kvrpcpb_CommitTsExpired)))
	ptr.start_ts = C.uint64_t(src.GetStartTs())
	ptr.attempted_commit_ts = C.uint64_t(src.GetAttemptedCommitTs())
	if key, length := arena.AllocBytes(src.GetKey()); length > 0 {
		ptr.key.data = (*C.uint8_t)(key)
		ptr.key.len = C.size_t(length)
	}
	ptr.min_commit_ts = C.uint64_t(src.GetMinCommitTs())
	return ptr
}

func fromReprCommitTsExpired(src *CommitTsExpired) *kvrpcpbproto.CommitTsExpired {
	if src == nil {
		return nil
	}
	out := &kvrpcpbproto.CommitTsExpired{}
	out.StartTs = uint64(src.start_ts)
	out.AttemptedCommitTs = uint64(src.attempted_commit_ts)
	out.Key = runtime.BytesFrom(
		unsafe.Pointer(src.key.data),
		int(src.key.len),
	)
	out.MinCommitTs = uint64(src.min_commit_ts)
	return out
}

func intoReprTxnNotFound(arena *runtime.Arena, src *kvrpcpbproto.TxnNotFound) *TxnNotFound {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TxnNotFound)(arena.AllocZero(uintptr(C.sizeof_kvrpcpb_TxnNotFound)))
	ptr.start_ts = C.uint64_t(src.GetStartTs())
	if key, length := arena.AllocBytes(src.GetPrimaryKey()); length > 0 {
		ptr.primary_key.data = (*C.uint8_t)(key)
		ptr.primary_key.len = C.size_t(length)
	}
	return ptr
}

func fromReprTxnNotFound(src *TxnNotFound) *kvrpcpbproto.TxnNotFound {
	if src == nil {
		return nil
	}
	out := &kvrpcpbproto.TxnNotFound{}
	out.StartTs = uint64(src.start_ts)
	out.PrimaryKey = runtime.BytesFrom(
		unsafe.Pointer(src.primary_key.data),
		int(src.primary_key.len),
	)
	return out
}

func intoReprCommitTsTooLarge(arena *runtime.Arena, src *kvrpcpbproto.CommitTsTooLarge) *CommitTsTooLarge {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CommitTsTooLarge)(arena.AllocZero(uintptr(C.sizeof_kvrpcpb_CommitTsTooLarge)))
	ptr.commit_ts = C.uint64_t(src.GetCommitTs())
	return ptr
}

func fromReprCommitTsTooLarge(src *CommitTsTooLarge) *kvrpcpbproto.CommitTsTooLarge {
	if src == nil {
		return nil
	}
	out := &kvrpcpbproto.CommitTsTooLarge{}
	out.CommitTs = uint64(src.commit_ts)
	return out
}

func intoReprAssertionFailed(arena *runtime.Arena, src *kvrpcpbproto.AssertionFailed) *AssertionFailed {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*AssertionFailed)(arena.AllocZero(uintptr(C.sizeof_kvrpcpb_AssertionFailed)))
	ptr.start_ts = C.uint64_t(src.GetStartTs())
	if key, length := arena.AllocBytes(src.GetKey()); length > 0 {
		ptr.key.data = (*C.uint8_t)(key)
		ptr.key.len = C.size_t(length)
	}
	ptr.assertion = C.int32_t(src.GetAssertion())
	ptr.existing_start_ts = C.uint64_t(src.GetExistingStartTs())
	ptr.existing_commit_ts = C.uint64_t(src.GetExistingCommitTs())
	return ptr
}

func fromReprAssertionFailed(src *AssertionFailed) *kvrpcpbproto.AssertionFailed {
	if src == nil {
		return nil
	}
	out := &kvrpcpbproto.AssertionFailed{}
	out.StartTs = uint64(src.start_ts)
	out.Key = runtime.BytesFrom(
		unsafe.Pointer(src.key.data),
		int(src.key.len),
	)
	out.Assertion = kvrpcpbproto.Assertion(src.assertion)
	out.ExistingStartTs = uint64(src.existing_start_ts)
	out.ExistingCommitTs = uint64(src.existing_commit_ts)
	return out
}

func intoReprPrimaryMismatch(arena *runtime.Arena, src *kvrpcpbproto.PrimaryMismatch) *PrimaryMismatch {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*PrimaryMismatch)(arena.AllocZero(uintptr(C.sizeof_kvrpcpb_PrimaryMismatch)))
	if lock := src.GetLockInfo(); lock != nil {
		ptr.lock_info = intoReprLockInfo(arena, lock)
	}
	return ptr
}

func fromReprPrimaryMismatch(src *PrimaryMismatch) *kvrpcpbproto.PrimaryMismatch {
	if src == nil {
		return nil
	}
	out := &kvrpcpbproto.PrimaryMismatch{}
	if src.lock_info != nil {
		out.LockInfo = fromReprLockInfo(src.lock_info)
	}
	return out
}

func intoReprTxnLockNotFound(arena *runtime.Arena, src *kvrpcpbproto.TxnLockNotFound) *TxnLockNotFound {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TxnLockNotFound)(arena.AllocZero(uintptr(C.sizeof_kvrpcpb_TxnLockNotFound)))
	if key, length := arena.AllocBytes(src.GetKey()); length > 0 {
		ptr.key.data = (*C.uint8_t)(key)
		ptr.key.len = C.size_t(length)
	}
	return ptr
}

func fromReprTxnLockNotFound(src *TxnLockNotFound) *kvrpcpbproto.TxnLockNotFound {
	if src == nil {
		return nil
	}
	out := &kvrpcpbproto.TxnLockNotFound{}
	out.Key = runtime.BytesFrom(
		unsafe.Pointer(src.key.data),
		int(src.key.len),
	)
	return out
}
