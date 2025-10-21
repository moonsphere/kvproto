//go:build kvffi_gen
// +build kvffi_gen

package mpp

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"
	coprocessorffi "github.com/pingcap/kvproto/ffi_out/go/coprocessor"
	metapbffi "github.com/pingcap/kvproto/ffi_out/go/metapb"
	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
	coprocessorproto "github.com/pingcap/kvproto/pkg/coprocessor"
	kvrpcpbproto "github.com/pingcap/kvproto/pkg/kvrpcpb"
	metapbproto "github.com/pingcap/kvproto/pkg/metapb"
	mppproto "github.com/pingcap/kvproto/pkg/mpp"
)

func NewReprCancelTaskRequestGenerated(arena *runtime.Arena, src *mppproto.CancelTaskRequest) *CancelTaskRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CancelTaskRequest)(arena.AllocZero(uintptr(C.sizeof_mpp_CancelTaskRequest)))
	IntoReprCancelTaskRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCancelTaskRequestGenerated(arena *runtime.Arena, dst *CancelTaskRequest, src *mppproto.CancelTaskRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetMeta(); value != nil {
		dst.meta = NewReprTaskMetaGenerated(arena, value)
	} else {
		dst.meta = nil
	}
	if value := src.GetError(); value != nil {
		dst.error = NewReprErrorGenerated(arena, value)
	} else {
		dst.error = nil
	}
}

func FromReprCancelTaskRequestGenerated(src *CancelTaskRequest) *mppproto.CancelTaskRequest {
	if src == nil {
		return nil
	}
	out := &mppproto.CancelTaskRequest{}
	if src.meta != nil {
		out.Meta = FromReprTaskMetaGenerated(src.meta)
	}
	if src.error != nil {
		out.Error = FromReprErrorGenerated(src.error)
	}
	return out
}

func NewReprCancelTaskResponseGenerated(arena *runtime.Arena, src *mppproto.CancelTaskResponse) *CancelTaskResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CancelTaskResponse)(arena.AllocZero(uintptr(C.sizeof_mpp_CancelTaskResponse)))
	IntoReprCancelTaskResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCancelTaskResponseGenerated(arena *runtime.Arena, dst *CancelTaskResponse, src *mppproto.CancelTaskResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetError(); value != nil {
		dst.error = NewReprErrorGenerated(arena, value)
	} else {
		dst.error = nil
	}
}

func FromReprCancelTaskResponseGenerated(src *CancelTaskResponse) *mppproto.CancelTaskResponse {
	if src == nil {
		return nil
	}
	out := &mppproto.CancelTaskResponse{}
	if src.error != nil {
		out.Error = FromReprErrorGenerated(src.error)
	}
	return out
}

func NewReprDispatchTaskRequestGenerated(arena *runtime.Arena, src *mppproto.DispatchTaskRequest) *DispatchTaskRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DispatchTaskRequest)(arena.AllocZero(uintptr(C.sizeof_mpp_DispatchTaskRequest)))
	IntoReprDispatchTaskRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDispatchTaskRequestGenerated(arena *runtime.Arena, dst *DispatchTaskRequest, src *mppproto.DispatchTaskRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetMeta(); value != nil {
		dst.meta = NewReprTaskMetaGenerated(arena, value)
	} else {
		dst.meta = nil
	}
	if data, length := arena.AllocBytes(src.GetEncodedPlan()); length > 0 {
		dst.encoded_plan.data = (*C.uint8_t)(data)
		dst.encoded_plan.len = C.size_t(length)
	}
	dst.timeout = C.int64_t(src.GetTimeout())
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
}

func FromReprDispatchTaskRequestGenerated(src *DispatchTaskRequest) *mppproto.DispatchTaskRequest {
	if src == nil {
		return nil
	}
	out := &mppproto.DispatchTaskRequest{}
	if src.meta != nil {
		out.Meta = FromReprTaskMetaGenerated(src.meta)
	}
	out.EncodedPlan = runtime.BytesFrom(unsafe.Pointer(src.encoded_plan.data), int(src.encoded_plan.len))
	out.Timeout = int64(src.timeout)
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
	return out
}

func NewReprDispatchTaskResponseGenerated(arena *runtime.Arena, src *mppproto.DispatchTaskResponse) *DispatchTaskResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DispatchTaskResponse)(arena.AllocZero(uintptr(C.sizeof_mpp_DispatchTaskResponse)))
	IntoReprDispatchTaskResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDispatchTaskResponseGenerated(arena *runtime.Arena, dst *DispatchTaskResponse, src *mppproto.DispatchTaskResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetError(); value != nil {
		dst.error = NewReprErrorGenerated(arena, value)
	} else {
		dst.error = nil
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
}

func FromReprDispatchTaskResponseGenerated(src *DispatchTaskResponse) *mppproto.DispatchTaskResponse {
	if src == nil {
		return nil
	}
	out := &mppproto.DispatchTaskResponse{}
	if src.error != nil {
		out.Error = FromReprErrorGenerated(src.error)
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
	return out
}

func NewReprErrorGenerated(arena *runtime.Arena, src *mppproto.Error) *Error {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Error)(arena.AllocZero(uintptr(C.sizeof_mpp_Error)))
	IntoReprErrorGenerated(arena, ptr, src)
	return ptr
}

func IntoReprErrorGenerated(arena *runtime.Arena, dst *Error, src *mppproto.Error) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.code = C.int32_t(src.GetCode())
	if data, length := arena.AllocString(src.GetMsg()); length > 0 {
		dst.msg.data = (*C.char)(data)
		dst.msg.len = C.size_t(length)
	}
	dst.mpp_version = C.int64_t(src.GetMppVersion())
}

func FromReprErrorGenerated(src *Error) *mppproto.Error {
	if src == nil {
		return nil
	}
	out := &mppproto.Error{}
	out.Code = int32(src.code)
	out.Msg = runtime.StringFrom(unsafe.Pointer(src.msg.data), int(src.msg.len))
	out.MppVersion = int64(src.mpp_version)
	return out
}

func NewReprEstablishMPPConnectionRequestGenerated(arena *runtime.Arena, src *mppproto.EstablishMPPConnectionRequest) *EstablishMPPConnectionRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*EstablishMPPConnectionRequest)(arena.AllocZero(uintptr(C.sizeof_mpp_EstablishMPPConnectionRequest)))
	IntoReprEstablishMPPConnectionRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprEstablishMPPConnectionRequestGenerated(arena *runtime.Arena, dst *EstablishMPPConnectionRequest, src *mppproto.EstablishMPPConnectionRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetSenderMeta(); value != nil {
		dst.sender_meta = NewReprTaskMetaGenerated(arena, value)
	} else {
		dst.sender_meta = nil
	}
	if value := src.GetReceiverMeta(); value != nil {
		dst.receiver_meta = NewReprTaskMetaGenerated(arena, value)
	} else {
		dst.receiver_meta = nil
	}
}

func FromReprEstablishMPPConnectionRequestGenerated(src *EstablishMPPConnectionRequest) *mppproto.EstablishMPPConnectionRequest {
	if src == nil {
		return nil
	}
	out := &mppproto.EstablishMPPConnectionRequest{}
	if src.sender_meta != nil {
		out.SenderMeta = FromReprTaskMetaGenerated(src.sender_meta)
	}
	if src.receiver_meta != nil {
		out.ReceiverMeta = FromReprTaskMetaGenerated(src.receiver_meta)
	}
	return out
}

func NewReprIsAliveRequestGenerated(arena *runtime.Arena, src *mppproto.IsAliveRequest) *IsAliveRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*IsAliveRequest)(arena.AllocZero(uintptr(C.sizeof_mpp_IsAliveRequest)))
	IntoReprIsAliveRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprIsAliveRequestGenerated(arena *runtime.Arena, dst *IsAliveRequest, src *mppproto.IsAliveRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprIsAliveRequestGenerated(src *IsAliveRequest) *mppproto.IsAliveRequest {
	if src == nil {
		return nil
	}
	out := &mppproto.IsAliveRequest{}
	return out
}

func NewReprIsAliveResponseGenerated(arena *runtime.Arena, src *mppproto.IsAliveResponse) *IsAliveResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*IsAliveResponse)(arena.AllocZero(uintptr(C.sizeof_mpp_IsAliveResponse)))
	IntoReprIsAliveResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprIsAliveResponseGenerated(arena *runtime.Arena, dst *IsAliveResponse, src *mppproto.IsAliveResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.available = C.bool(src.GetAvailable())
	dst.mpp_version = C.int64_t(src.GetMppVersion())
}

func FromReprIsAliveResponseGenerated(src *IsAliveResponse) *mppproto.IsAliveResponse {
	if src == nil {
		return nil
	}
	out := &mppproto.IsAliveResponse{}
	out.Available = bool(src.available)
	out.MppVersion = int64(src.mpp_version)
	return out
}

func NewReprMPPDataPacketGenerated(arena *runtime.Arena, src *mppproto.MPPDataPacket) *MPPDataPacket {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*MPPDataPacket)(arena.AllocZero(uintptr(C.sizeof_mpp_MPPDataPacket)))
	IntoReprMPPDataPacketGenerated(arena, ptr, src)
	return ptr
}

func IntoReprMPPDataPacketGenerated(arena *runtime.Arena, dst *MPPDataPacket, src *mppproto.MPPDataPacket) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetData()); length > 0 {
		dst.data.data = (*C.uint8_t)(data)
		dst.data.len = C.size_t(length)
	}
	if value := src.GetError(); value != nil {
		dst.error = NewReprErrorGenerated(arena, value)
	} else {
		dst.error = nil
	}
	runtime.SetBytesSlice(arena, unsafe.Pointer(&dst.chunks), src.GetChunks())
	if values := src.GetStreamIds(); len(values) > 0 {
		ptr := arena.AllocZero(uintptr(len(values)) * unsafe.Sizeof(C.uint64_t(0)))
		array := unsafe.Slice((*C.uint64_t)(ptr), len(values))
		for i, value := range values {
			array[i] = C.uint64_t(value)
		}
		dst.stream_ids.data = (*C.uint64_t)(ptr)
		dst.stream_ids.len = C.size_t(len(values))
		dst.stream_ids.cap = C.size_t(len(values))
	}
	dst.version = C.int64_t(src.GetVersion())
}

func FromReprMPPDataPacketGenerated(src *MPPDataPacket) *mppproto.MPPDataPacket {
	if src == nil {
		return nil
	}
	out := &mppproto.MPPDataPacket{}
	out.Data = runtime.BytesFrom(unsafe.Pointer(src.data.data), int(src.data.len))
	if src.error != nil {
		out.Error = FromReprErrorGenerated(src.error)
	}
	out.Chunks = runtime.CopyBytesSlice(unsafe.Pointer(&src.chunks))
	if src.stream_ids.data != nil && src.stream_ids.len > 0 {
		length := int(src.stream_ids.len)
		values := unsafe.Slice((*C.uint64_t)(unsafe.Pointer(src.stream_ids.data)), length)
		out.StreamIds = make([]uint64, 0, length)
		for _, value := range values {
			out.StreamIds = append(out.StreamIds, uint64(value))
		}
	}
	out.Version = int64(src.version)
	return out
}

func NewReprReportTaskStatusRequestGenerated(arena *runtime.Arena, src *mppproto.ReportTaskStatusRequest) *ReportTaskStatusRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ReportTaskStatusRequest)(arena.AllocZero(uintptr(C.sizeof_mpp_ReportTaskStatusRequest)))
	IntoReprReportTaskStatusRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprReportTaskStatusRequestGenerated(arena *runtime.Arena, dst *ReportTaskStatusRequest, src *mppproto.ReportTaskStatusRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetMeta(); value != nil {
		dst.meta = NewReprTaskMetaGenerated(arena, value)
	} else {
		dst.meta = nil
	}
	if data, length := arena.AllocBytes(src.GetData()); length > 0 {
		dst.data.data = (*C.uint8_t)(data)
		dst.data.len = C.size_t(length)
	}
	if value := src.GetError(); value != nil {
		dst.error = NewReprErrorGenerated(arena, value)
	} else {
		dst.error = nil
	}
}

func FromReprReportTaskStatusRequestGenerated(src *ReportTaskStatusRequest) *mppproto.ReportTaskStatusRequest {
	if src == nil {
		return nil
	}
	out := &mppproto.ReportTaskStatusRequest{}
	if src.meta != nil {
		out.Meta = FromReprTaskMetaGenerated(src.meta)
	}
	out.Data = runtime.BytesFrom(unsafe.Pointer(src.data.data), int(src.data.len))
	if src.error != nil {
		out.Error = FromReprErrorGenerated(src.error)
	}
	return out
}

func NewReprReportTaskStatusResponseGenerated(arena *runtime.Arena, src *mppproto.ReportTaskStatusResponse) *ReportTaskStatusResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ReportTaskStatusResponse)(arena.AllocZero(uintptr(C.sizeof_mpp_ReportTaskStatusResponse)))
	IntoReprReportTaskStatusResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprReportTaskStatusResponseGenerated(arena *runtime.Arena, dst *ReportTaskStatusResponse, src *mppproto.ReportTaskStatusResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetError(); value != nil {
		dst.error = NewReprErrorGenerated(arena, value)
	} else {
		dst.error = nil
	}
}

func FromReprReportTaskStatusResponseGenerated(src *ReportTaskStatusResponse) *mppproto.ReportTaskStatusResponse {
	if src == nil {
		return nil
	}
	out := &mppproto.ReportTaskStatusResponse{}
	if src.error != nil {
		out.Error = FromReprErrorGenerated(src.error)
	}
	return out
}

func NewReprTaskMetaGenerated(arena *runtime.Arena, src *mppproto.TaskMeta) *TaskMeta {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TaskMeta)(arena.AllocZero(uintptr(C.sizeof_mpp_TaskMeta)))
	IntoReprTaskMetaGenerated(arena, ptr, src)
	return ptr
}

func IntoReprTaskMetaGenerated(arena *runtime.Arena, dst *TaskMeta, src *mppproto.TaskMeta) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.start_ts = C.uint64_t(src.GetStartTs())
	dst.task_id = C.int64_t(src.GetTaskId())
	dst.partition_id = C.int64_t(src.GetPartitionId())
	if data, length := arena.AllocString(src.GetAddress()); length > 0 {
		dst.address.data = (*C.char)(data)
		dst.address.len = C.size_t(length)
	}
	dst.gather_id = C.uint64_t(src.GetGatherId())
	dst.query_ts = C.uint64_t(src.GetQueryTs())
	dst.local_query_id = C.uint64_t(src.GetLocalQueryId())
	dst.server_id = C.uint64_t(src.GetServerId())
	dst.mpp_version = C.int64_t(src.GetMppVersion())
	dst.keyspace_id = C.uint32_t(src.GetKeyspaceId())
	if data, length := arena.AllocString(src.GetCoordinatorAddress()); length > 0 {
		dst.coordinator_address.data = (*C.char)(data)
		dst.coordinator_address.len = C.size_t(length)
	}
	dst.report_execution_summary = C.bool(src.GetReportExecutionSummary())
	dst.api_version = C.int32_t(int32(src.GetApiVersion()))
	if data, length := arena.AllocString(src.GetResourceGroupName()); length > 0 {
		dst.resource_group_name.data = (*C.char)(data)
		dst.resource_group_name.len = C.size_t(length)
	}
	dst.connection_id = C.uint64_t(src.GetConnectionId())
	if data, length := arena.AllocString(src.GetConnectionAlias()); length > 0 {
		dst.connection_alias.data = (*C.char)(data)
		dst.connection_alias.len = C.size_t(length)
	}
}

func FromReprTaskMetaGenerated(src *TaskMeta) *mppproto.TaskMeta {
	if src == nil {
		return nil
	}
	out := &mppproto.TaskMeta{}
	out.StartTs = uint64(src.start_ts)
	out.TaskId = int64(src.task_id)
	out.PartitionId = int64(src.partition_id)
	out.Address = runtime.StringFrom(unsafe.Pointer(src.address.data), int(src.address.len))
	out.GatherId = uint64(src.gather_id)
	out.QueryTs = uint64(src.query_ts)
	out.LocalQueryId = uint64(src.local_query_id)
	out.ServerId = uint64(src.server_id)
	out.MppVersion = int64(src.mpp_version)
	out.KeyspaceId = uint32(src.keyspace_id)
	out.CoordinatorAddress = runtime.StringFrom(unsafe.Pointer(src.coordinator_address.data), int(src.coordinator_address.len))
	out.ReportExecutionSummary = bool(src.report_execution_summary)
	out.ApiVersion = kvrpcpbproto.APIVersion(int32(src.api_version))
	out.ResourceGroupName = runtime.StringFrom(unsafe.Pointer(src.resource_group_name.data), int(src.resource_group_name.len))
	out.ConnectionId = uint64(src.connection_id)
	out.ConnectionAlias = runtime.StringFrom(unsafe.Pointer(src.connection_alias.data), int(src.connection_alias.len))
	return out
}
