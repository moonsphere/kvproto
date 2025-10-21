//go:build kvffi_gen
// +build kvffi_gen

package resource_usage_agent

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"
	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
	resource_usage_agentproto "github.com/pingcap/kvproto/pkg/resource_usage_agent"
)

func NewReprEmptyResponseGenerated(arena *runtime.Arena, src *resource_usage_agentproto.EmptyResponse) *EmptyResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*EmptyResponse)(arena.AllocZero(uintptr(C.sizeof_resource_usage_agent_EmptyResponse)))
	IntoReprEmptyResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprEmptyResponseGenerated(arena *runtime.Arena, dst *EmptyResponse, src *resource_usage_agentproto.EmptyResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprEmptyResponseGenerated(src *EmptyResponse) *resource_usage_agentproto.EmptyResponse {
	if src == nil {
		return nil
	}
	out := &resource_usage_agentproto.EmptyResponse{}
	return out
}

func NewReprGroupTagRecordGenerated(arena *runtime.Arena, src *resource_usage_agentproto.GroupTagRecord) *GroupTagRecord {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GroupTagRecord)(arena.AllocZero(uintptr(C.sizeof_resource_usage_agent_GroupTagRecord)))
	IntoReprGroupTagRecordGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGroupTagRecordGenerated(arena *runtime.Arena, dst *GroupTagRecord, src *resource_usage_agentproto.GroupTagRecord) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetResourceGroupTag()); length > 0 {
		dst.resource_group_tag.data = (*C.uint8_t)(data)
		dst.resource_group_tag.len = C.size_t(length)
	}
	if values := src.GetItems(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*GroupTagRecordItem)(nil)))
		array := unsafe.Slice((**GroupTagRecordItem)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprGroupTagRecordItemGenerated(arena, value)
		}
		dst.items.data = (**GroupTagRecordItem)(ptr)
		dst.items.len = C.size_t(len(values))
		dst.items.cap = C.size_t(len(values))
	}
}

func FromReprGroupTagRecordGenerated(src *GroupTagRecord) *resource_usage_agentproto.GroupTagRecord {
	if src == nil {
		return nil
	}
	out := &resource_usage_agentproto.GroupTagRecord{}
	out.ResourceGroupTag = runtime.BytesFrom(unsafe.Pointer(src.resource_group_tag.data), int(src.resource_group_tag.len))
	if src.items.data != nil && src.items.len > 0 {
		length := int(src.items.len)
		ptrs := unsafe.Slice((**GroupTagRecordItem)(unsafe.Pointer(src.items.data)), length)
		out.Items = make([]*resource_usage_agentproto.GroupTagRecordItem, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Items = append(out.Items, FromReprGroupTagRecordItemGenerated(ptr))
		}
	}
	return out
}

func NewReprGroupTagRecordItemGenerated(arena *runtime.Arena, src *resource_usage_agentproto.GroupTagRecordItem) *GroupTagRecordItem {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GroupTagRecordItem)(arena.AllocZero(uintptr(C.sizeof_resource_usage_agent_GroupTagRecordItem)))
	IntoReprGroupTagRecordItemGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGroupTagRecordItemGenerated(arena *runtime.Arena, dst *GroupTagRecordItem, src *resource_usage_agentproto.GroupTagRecordItem) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.timestamp_sec = C.uint64_t(src.GetTimestampSec())
	dst.cpu_time_ms = C.uint32_t(src.GetCpuTimeMs())
	dst.read_keys = C.uint32_t(src.GetReadKeys())
	dst.write_keys = C.uint32_t(src.GetWriteKeys())
	dst.network_in_bytes = C.uint64_t(src.GetNetworkInBytes())
	dst.network_out_bytes = C.uint64_t(src.GetNetworkOutBytes())
	dst.logical_read_bytes = C.uint64_t(src.GetLogicalReadBytes())
	dst.logical_write_bytes = C.uint64_t(src.GetLogicalWriteBytes())
}

func FromReprGroupTagRecordItemGenerated(src *GroupTagRecordItem) *resource_usage_agentproto.GroupTagRecordItem {
	if src == nil {
		return nil
	}
	out := &resource_usage_agentproto.GroupTagRecordItem{}
	out.TimestampSec = uint64(src.timestamp_sec)
	out.CpuTimeMs = uint32(src.cpu_time_ms)
	out.ReadKeys = uint32(src.read_keys)
	out.WriteKeys = uint32(src.write_keys)
	out.NetworkInBytes = uint64(src.network_in_bytes)
	out.NetworkOutBytes = uint64(src.network_out_bytes)
	out.LogicalReadBytes = uint64(src.logical_read_bytes)
	out.LogicalWriteBytes = uint64(src.logical_write_bytes)
	return out
}

func NewReprRegionRecordGenerated(arena *runtime.Arena, src *resource_usage_agentproto.RegionRecord) *RegionRecord {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RegionRecord)(arena.AllocZero(uintptr(C.sizeof_resource_usage_agent_RegionRecord)))
	IntoReprRegionRecordGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionRecordGenerated(arena *runtime.Arena, dst *RegionRecord, src *resource_usage_agentproto.RegionRecord) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
	if values := src.GetItems(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*GroupTagRecordItem)(nil)))
		array := unsafe.Slice((**GroupTagRecordItem)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprGroupTagRecordItemGenerated(arena, value)
		}
		dst.items.data = (**GroupTagRecordItem)(ptr)
		dst.items.len = C.size_t(len(values))
		dst.items.cap = C.size_t(len(values))
	}
}

func FromReprRegionRecordGenerated(src *RegionRecord) *resource_usage_agentproto.RegionRecord {
	if src == nil {
		return nil
	}
	out := &resource_usage_agentproto.RegionRecord{}
	out.RegionId = uint64(src.region_id)
	if src.items.data != nil && src.items.len > 0 {
		length := int(src.items.len)
		ptrs := unsafe.Slice((**GroupTagRecordItem)(unsafe.Pointer(src.items.data)), length)
		out.Items = make([]*resource_usage_agentproto.GroupTagRecordItem, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Items = append(out.Items, FromReprGroupTagRecordItemGenerated(ptr))
		}
	}
	return out
}

func NewReprResourceMeteringRequestGenerated(arena *runtime.Arena, src *resource_usage_agentproto.ResourceMeteringRequest) *ResourceMeteringRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ResourceMeteringRequest)(arena.AllocZero(uintptr(C.sizeof_resource_usage_agent_ResourceMeteringRequest)))
	IntoReprResourceMeteringRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprResourceMeteringRequestGenerated(arena *runtime.Arena, dst *ResourceMeteringRequest, src *resource_usage_agentproto.ResourceMeteringRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprResourceMeteringRequestGenerated(src *ResourceMeteringRequest) *resource_usage_agentproto.ResourceMeteringRequest {
	if src == nil {
		return nil
	}
	out := &resource_usage_agentproto.ResourceMeteringRequest{}
	return out
}

func NewReprResourceUsageRecordGenerated(arena *runtime.Arena, src *resource_usage_agentproto.ResourceUsageRecord) *ResourceUsageRecord {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ResourceUsageRecord)(arena.AllocZero(uintptr(C.sizeof_resource_usage_agent_ResourceUsageRecord)))
	IntoReprResourceUsageRecordGenerated(arena, ptr, src)
	return ptr
}

func IntoReprResourceUsageRecordGenerated(arena *runtime.Arena, dst *ResourceUsageRecord, src *resource_usage_agentproto.ResourceUsageRecord) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.record_oneof_case = 0
	switch value := src.GetRecordOneof().(type) {
	case *resource_usage_agentproto.ResourceUsageRecord_Record:
		dst.record_oneof_case = C.int32_t(1)
		if value.Record != nil {
			dst.record = NewReprGroupTagRecordGenerated(arena, value.Record)
		} else {
			dst.record = nil
		}
	case *resource_usage_agentproto.ResourceUsageRecord_RegionRecord:
		dst.record_oneof_case = C.int32_t(2)
		if value.RegionRecord != nil {
			dst.region_record = NewReprRegionRecordGenerated(arena, value.RegionRecord)
		} else {
			dst.region_record = nil
		}
	default:
		dst.record_oneof_case = 0
	}
}

func FromReprResourceUsageRecordGenerated(src *ResourceUsageRecord) *resource_usage_agentproto.ResourceUsageRecord {
	if src == nil {
		return nil
	}
	out := &resource_usage_agentproto.ResourceUsageRecord{}
	switch int32(src.record_oneof_case) {
	case 1:
		out.RecordOneof = &resource_usage_agentproto.ResourceUsageRecord_Record{
			Record: FromReprGroupTagRecordGenerated(src.record),
		}
	case 2:
		out.RecordOneof = &resource_usage_agentproto.ResourceUsageRecord_RegionRecord{
			RegionRecord: FromReprRegionRecordGenerated(src.region_record),
		}
	}
	return out
}
