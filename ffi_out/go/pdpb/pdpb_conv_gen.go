//go:build kvffi_gen
// +build kvffi_gen

package pdpb

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"
	metapbffi "github.com/pingcap/kvproto/ffi_out/go/metapb"
	raft_serverpbffi "github.com/pingcap/kvproto/ffi_out/go/raft_serverpb"
	replication_modepbffi "github.com/pingcap/kvproto/ffi_out/go/replication_modepb"
	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
	eraftpbproto "github.com/pingcap/kvproto/pkg/eraftpb"
	metapbproto "github.com/pingcap/kvproto/pkg/metapb"
	pdpbproto "github.com/pingcap/kvproto/pkg/pdpb"
)

func NewReprAdvanceGCSafePointRequestGenerated(arena *runtime.Arena, src *pdpbproto.AdvanceGCSafePointRequest) *AdvanceGCSafePointRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*AdvanceGCSafePointRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_AdvanceGCSafePointRequest)))
	IntoReprAdvanceGCSafePointRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprAdvanceGCSafePointRequestGenerated(arena *runtime.Arena, dst *AdvanceGCSafePointRequest, src *pdpbproto.AdvanceGCSafePointRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetKeyspaceScope(); value != nil {
		dst.keyspace_scope = NewReprKeyspaceScopeGenerated(arena, value)
	} else {
		dst.keyspace_scope = nil
	}
	dst.target = C.uint64_t(src.GetTarget())
}

func FromReprAdvanceGCSafePointRequestGenerated(src *AdvanceGCSafePointRequest) *pdpbproto.AdvanceGCSafePointRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.AdvanceGCSafePointRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	if src.keyspace_scope != nil {
		out.KeyspaceScope = FromReprKeyspaceScopeGenerated(src.keyspace_scope)
	}
	out.Target = uint64(src.target)
	return out
}

func NewReprAdvanceGCSafePointResponseGenerated(arena *runtime.Arena, src *pdpbproto.AdvanceGCSafePointResponse) *AdvanceGCSafePointResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*AdvanceGCSafePointResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_AdvanceGCSafePointResponse)))
	IntoReprAdvanceGCSafePointResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprAdvanceGCSafePointResponseGenerated(arena *runtime.Arena, dst *AdvanceGCSafePointResponse, src *pdpbproto.AdvanceGCSafePointResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.old_gc_safe_point = C.uint64_t(src.GetOldGcSafePoint())
	dst.new_gc_safe_point = C.uint64_t(src.GetNewGcSafePoint())
}

func FromReprAdvanceGCSafePointResponseGenerated(src *AdvanceGCSafePointResponse) *pdpbproto.AdvanceGCSafePointResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.AdvanceGCSafePointResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	out.OldGcSafePoint = uint64(src.old_gc_safe_point)
	out.NewGcSafePoint = uint64(src.new_gc_safe_point)
	return out
}

func NewReprAdvanceTxnSafePointRequestGenerated(arena *runtime.Arena, src *pdpbproto.AdvanceTxnSafePointRequest) *AdvanceTxnSafePointRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*AdvanceTxnSafePointRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_AdvanceTxnSafePointRequest)))
	IntoReprAdvanceTxnSafePointRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprAdvanceTxnSafePointRequestGenerated(arena *runtime.Arena, dst *AdvanceTxnSafePointRequest, src *pdpbproto.AdvanceTxnSafePointRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetKeyspaceScope(); value != nil {
		dst.keyspace_scope = NewReprKeyspaceScopeGenerated(arena, value)
	} else {
		dst.keyspace_scope = nil
	}
	dst.target = C.uint64_t(src.GetTarget())
}

func FromReprAdvanceTxnSafePointRequestGenerated(src *AdvanceTxnSafePointRequest) *pdpbproto.AdvanceTxnSafePointRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.AdvanceTxnSafePointRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	if src.keyspace_scope != nil {
		out.KeyspaceScope = FromReprKeyspaceScopeGenerated(src.keyspace_scope)
	}
	out.Target = uint64(src.target)
	return out
}

func NewReprAdvanceTxnSafePointResponseGenerated(arena *runtime.Arena, src *pdpbproto.AdvanceTxnSafePointResponse) *AdvanceTxnSafePointResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*AdvanceTxnSafePointResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_AdvanceTxnSafePointResponse)))
	IntoReprAdvanceTxnSafePointResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprAdvanceTxnSafePointResponseGenerated(arena *runtime.Arena, dst *AdvanceTxnSafePointResponse, src *pdpbproto.AdvanceTxnSafePointResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.old_txn_safe_point = C.uint64_t(src.GetOldTxnSafePoint())
	dst.new_txn_safe_point = C.uint64_t(src.GetNewTxnSafePoint())
	if data, length := arena.AllocString(src.GetBlockerDescription()); length > 0 {
		dst.blocker_description.data = (*C.char)(data)
		dst.blocker_description.len = C.size_t(length)
	}
}

func FromReprAdvanceTxnSafePointResponseGenerated(src *AdvanceTxnSafePointResponse) *pdpbproto.AdvanceTxnSafePointResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.AdvanceTxnSafePointResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	out.OldTxnSafePoint = uint64(src.old_txn_safe_point)
	out.NewTxnSafePoint = uint64(src.new_txn_safe_point)
	out.BlockerDescription = runtime.StringFrom(unsafe.Pointer(src.blocker_description.data), int(src.blocker_description.len))
	return out
}

func NewReprAllocIDRequestGenerated(arena *runtime.Arena, src *pdpbproto.AllocIDRequest) *AllocIDRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*AllocIDRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_AllocIDRequest)))
	IntoReprAllocIDRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprAllocIDRequestGenerated(arena *runtime.Arena, dst *AllocIDRequest, src *pdpbproto.AllocIDRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.count = C.uint32_t(src.GetCount())
}

func FromReprAllocIDRequestGenerated(src *AllocIDRequest) *pdpbproto.AllocIDRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.AllocIDRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.Count = uint32(src.count)
	return out
}

func NewReprAllocIDResponseGenerated(arena *runtime.Arena, src *pdpbproto.AllocIDResponse) *AllocIDResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*AllocIDResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_AllocIDResponse)))
	IntoReprAllocIDResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprAllocIDResponseGenerated(arena *runtime.Arena, dst *AllocIDResponse, src *pdpbproto.AllocIDResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.id = C.uint64_t(src.GetId())
	dst.count = C.uint32_t(src.GetCount())
}

func FromReprAllocIDResponseGenerated(src *AllocIDResponse) *pdpbproto.AllocIDResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.AllocIDResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	out.Id = uint64(src.id)
	out.Count = uint32(src.count)
	return out
}

func NewReprAskBatchSplitRequestGenerated(arena *runtime.Arena, src *pdpbproto.AskBatchSplitRequest) *AskBatchSplitRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*AskBatchSplitRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_AskBatchSplitRequest)))
	IntoReprAskBatchSplitRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprAskBatchSplitRequestGenerated(arena *runtime.Arena, dst *AskBatchSplitRequest, src *pdpbproto.AskBatchSplitRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetRegion(); value != nil {
		dst.region = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
	} else {
		dst.region = nil
	}
	dst.split_count = C.uint32_t(src.GetSplitCount())
}

func FromReprAskBatchSplitRequestGenerated(src *AskBatchSplitRequest) *pdpbproto.AskBatchSplitRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.AskBatchSplitRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	if src.region != nil {
		out.Region = metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(src.region)))
	}
	out.SplitCount = uint32(src.split_count)
	return out
}

func NewReprAskBatchSplitResponseGenerated(arena *runtime.Arena, src *pdpbproto.AskBatchSplitResponse) *AskBatchSplitResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*AskBatchSplitResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_AskBatchSplitResponse)))
	IntoReprAskBatchSplitResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprAskBatchSplitResponseGenerated(arena *runtime.Arena, dst *AskBatchSplitResponse, src *pdpbproto.AskBatchSplitResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if values := src.GetIds(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*SplitID)(nil)))
		array := unsafe.Slice((**SplitID)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprSplitIDGenerated(arena, value)
		}
		dst.ids.data = (**SplitID)(ptr)
		dst.ids.len = C.size_t(len(values))
		dst.ids.cap = C.size_t(len(values))
	}
}

func FromReprAskBatchSplitResponseGenerated(src *AskBatchSplitResponse) *pdpbproto.AskBatchSplitResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.AskBatchSplitResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.ids.data != nil && src.ids.len > 0 {
		length := int(src.ids.len)
		ptrs := unsafe.Slice((**SplitID)(unsafe.Pointer(src.ids.data)), length)
		out.Ids = make([]*pdpbproto.SplitID, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Ids = append(out.Ids, FromReprSplitIDGenerated(ptr))
		}
	}
	return out
}

func NewReprAskSplitRequestGenerated(arena *runtime.Arena, src *pdpbproto.AskSplitRequest) *AskSplitRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*AskSplitRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_AskSplitRequest)))
	IntoReprAskSplitRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprAskSplitRequestGenerated(arena *runtime.Arena, dst *AskSplitRequest, src *pdpbproto.AskSplitRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetRegion(); value != nil {
		dst.region = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
	} else {
		dst.region = nil
	}
}

func FromReprAskSplitRequestGenerated(src *AskSplitRequest) *pdpbproto.AskSplitRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.AskSplitRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	if src.region != nil {
		out.Region = metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(src.region)))
	}
	return out
}

func NewReprAskSplitResponseGenerated(arena *runtime.Arena, src *pdpbproto.AskSplitResponse) *AskSplitResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*AskSplitResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_AskSplitResponse)))
	IntoReprAskSplitResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprAskSplitResponseGenerated(arena *runtime.Arena, dst *AskSplitResponse, src *pdpbproto.AskSplitResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.new_region_id = C.uint64_t(src.GetNewRegionId())
	if values := src.GetNewPeerIds(); len(values) > 0 {
		ptr := arena.AllocZero(uintptr(len(values)) * unsafe.Sizeof(C.uint64_t(0)))
		array := unsafe.Slice((*C.uint64_t)(ptr), len(values))
		for i, value := range values {
			array[i] = C.uint64_t(value)
		}
		dst.new_peer_ids.data = (*C.uint64_t)(ptr)
		dst.new_peer_ids.len = C.size_t(len(values))
		dst.new_peer_ids.cap = C.size_t(len(values))
	}
}

func FromReprAskSplitResponseGenerated(src *AskSplitResponse) *pdpbproto.AskSplitResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.AskSplitResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	out.NewRegionId = uint64(src.new_region_id)
	if src.new_peer_ids.data != nil && src.new_peer_ids.len > 0 {
		length := int(src.new_peer_ids.len)
		values := unsafe.Slice((*C.uint64_t)(unsafe.Pointer(src.new_peer_ids.data)), length)
		out.NewPeerIds = make([]uint64, 0, length)
		for _, value := range values {
			out.NewPeerIds = append(out.NewPeerIds, uint64(value))
		}
	}
	return out
}

func NewReprAwakenRegionsGenerated(arena *runtime.Arena, src *pdpbproto.AwakenRegions) *AwakenRegions {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*AwakenRegions)(arena.AllocZero(uintptr(C.sizeof_pdpb_AwakenRegions)))
	IntoReprAwakenRegionsGenerated(arena, ptr, src)
	return ptr
}

func IntoReprAwakenRegionsGenerated(arena *runtime.Arena, dst *AwakenRegions, src *pdpbproto.AwakenRegions) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetAbnormalStores(); len(values) > 0 {
		ptr := arena.AllocZero(uintptr(len(values)) * unsafe.Sizeof(C.uint64_t(0)))
		array := unsafe.Slice((*C.uint64_t)(ptr), len(values))
		for i, value := range values {
			array[i] = C.uint64_t(value)
		}
		dst.abnormal_stores.data = (*C.uint64_t)(ptr)
		dst.abnormal_stores.len = C.size_t(len(values))
		dst.abnormal_stores.cap = C.size_t(len(values))
	}
}

func FromReprAwakenRegionsGenerated(src *AwakenRegions) *pdpbproto.AwakenRegions {
	if src == nil {
		return nil
	}
	out := &pdpbproto.AwakenRegions{}
	if src.abnormal_stores.data != nil && src.abnormal_stores.len > 0 {
		length := int(src.abnormal_stores.len)
		values := unsafe.Slice((*C.uint64_t)(unsafe.Pointer(src.abnormal_stores.data)), length)
		out.AbnormalStores = make([]uint64, 0, length)
		for _, value := range values {
			out.AbnormalStores = append(out.AbnormalStores, uint64(value))
		}
	}
	return out
}

func NewReprBatchScanRegionsRequestGenerated(arena *runtime.Arena, src *pdpbproto.BatchScanRegionsRequest) *BatchScanRegionsRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*BatchScanRegionsRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_BatchScanRegionsRequest)))
	IntoReprBatchScanRegionsRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprBatchScanRegionsRequestGenerated(arena *runtime.Arena, dst *BatchScanRegionsRequest, src *pdpbproto.BatchScanRegionsRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.need_buckets = C.bool(src.GetNeedBuckets())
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
	dst.limit = C.int32_t(src.GetLimit())
	dst.contain_all_key_range = C.bool(src.GetContainAllKeyRange())
}

func FromReprBatchScanRegionsRequestGenerated(src *BatchScanRegionsRequest) *pdpbproto.BatchScanRegionsRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.BatchScanRegionsRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.NeedBuckets = bool(src.need_buckets)
	if src.ranges.data != nil && src.ranges.len > 0 {
		length := int(src.ranges.len)
		ptrs := unsafe.Slice((**KeyRange)(unsafe.Pointer(src.ranges.data)), length)
		out.Ranges = make([]*pdpbproto.KeyRange, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Ranges = append(out.Ranges, FromReprKeyRangeGenerated(ptr))
		}
	}
	out.Limit = int32(src.limit)
	out.ContainAllKeyRange = bool(src.contain_all_key_range)
	return out
}

func NewReprBatchScanRegionsResponseGenerated(arena *runtime.Arena, src *pdpbproto.BatchScanRegionsResponse) *BatchScanRegionsResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*BatchScanRegionsResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_BatchScanRegionsResponse)))
	IntoReprBatchScanRegionsResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprBatchScanRegionsResponseGenerated(arena *runtime.Arena, dst *BatchScanRegionsResponse, src *pdpbproto.BatchScanRegionsResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if values := src.GetRegions(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*Region)(nil)))
		array := unsafe.Slice((**Region)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprRegionGenerated(arena, value)
		}
		dst.regions.data = (**Region)(ptr)
		dst.regions.len = C.size_t(len(values))
		dst.regions.cap = C.size_t(len(values))
	}
}

func FromReprBatchScanRegionsResponseGenerated(src *BatchScanRegionsResponse) *pdpbproto.BatchScanRegionsResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.BatchScanRegionsResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.regions.data != nil && src.regions.len > 0 {
		length := int(src.regions.len)
		ptrs := unsafe.Slice((**Region)(unsafe.Pointer(src.regions.data)), length)
		out.Regions = make([]*pdpbproto.Region, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Regions = append(out.Regions, FromReprRegionGenerated(ptr))
		}
	}
	return out
}

func NewReprBatchSwitchWitnessGenerated(arena *runtime.Arena, src *pdpbproto.BatchSwitchWitness) *BatchSwitchWitness {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*BatchSwitchWitness)(arena.AllocZero(uintptr(C.sizeof_pdpb_BatchSwitchWitness)))
	IntoReprBatchSwitchWitnessGenerated(arena, ptr, src)
	return ptr
}

func IntoReprBatchSwitchWitnessGenerated(arena *runtime.Arena, dst *BatchSwitchWitness, src *pdpbproto.BatchSwitchWitness) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetSwitchWitnesses(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*SwitchWitness)(nil)))
		array := unsafe.Slice((**SwitchWitness)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprSwitchWitnessGenerated(arena, value)
		}
		dst.switch_witnesses.data = (**SwitchWitness)(ptr)
		dst.switch_witnesses.len = C.size_t(len(values))
		dst.switch_witnesses.cap = C.size_t(len(values))
	}
}

func FromReprBatchSwitchWitnessGenerated(src *BatchSwitchWitness) *pdpbproto.BatchSwitchWitness {
	if src == nil {
		return nil
	}
	out := &pdpbproto.BatchSwitchWitness{}
	if src.switch_witnesses.data != nil && src.switch_witnesses.len > 0 {
		length := int(src.switch_witnesses.len)
		ptrs := unsafe.Slice((**SwitchWitness)(unsafe.Pointer(src.switch_witnesses.data)), length)
		out.SwitchWitnesses = make([]*pdpbproto.SwitchWitness, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.SwitchWitnesses = append(out.SwitchWitnesses, FromReprSwitchWitnessGenerated(ptr))
		}
	}
	return out
}

func NewReprBootstrapRequestGenerated(arena *runtime.Arena, src *pdpbproto.BootstrapRequest) *BootstrapRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*BootstrapRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_BootstrapRequest)))
	IntoReprBootstrapRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprBootstrapRequestGenerated(arena *runtime.Arena, dst *BootstrapRequest, src *pdpbproto.BootstrapRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetStore(); value != nil {
		dst.store = (*C.metapb_Store)(unsafe.Pointer(metapbffi.NewReprStoreGenerated(arena, value)))
	} else {
		dst.store = nil
	}
	if value := src.GetRegion(); value != nil {
		dst.region = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
	} else {
		dst.region = nil
	}
}

func FromReprBootstrapRequestGenerated(src *BootstrapRequest) *pdpbproto.BootstrapRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.BootstrapRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	if src.store != nil {
		out.Store = metapbffi.FromReprStoreGenerated((*metapbffi.Store)(unsafe.Pointer(src.store)))
	}
	if src.region != nil {
		out.Region = metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(src.region)))
	}
	return out
}

func NewReprBootstrapResponseGenerated(arena *runtime.Arena, src *pdpbproto.BootstrapResponse) *BootstrapResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*BootstrapResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_BootstrapResponse)))
	IntoReprBootstrapResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprBootstrapResponseGenerated(arena *runtime.Arena, dst *BootstrapResponse, src *pdpbproto.BootstrapResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetReplicationStatus(); value != nil {
		dst.replication_status = (*C.replication_modepb_ReplicationStatus)(unsafe.Pointer(replication_modepbffi.NewReprReplicationStatusGenerated(arena, value)))
	} else {
		dst.replication_status = nil
	}
}

func FromReprBootstrapResponseGenerated(src *BootstrapResponse) *pdpbproto.BootstrapResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.BootstrapResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.replication_status != nil {
		out.ReplicationStatus = replication_modepbffi.FromReprReplicationStatusGenerated((*replication_modepbffi.ReplicationStatus)(unsafe.Pointer(src.replication_status)))
	}
	return out
}

func NewReprChangePeerGenerated(arena *runtime.Arena, src *pdpbproto.ChangePeer) *ChangePeer {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ChangePeer)(arena.AllocZero(uintptr(C.sizeof_pdpb_ChangePeer)))
	IntoReprChangePeerGenerated(arena, ptr, src)
	return ptr
}

func IntoReprChangePeerGenerated(arena *runtime.Arena, dst *ChangePeer, src *pdpbproto.ChangePeer) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetPeer(); value != nil {
		dst.peer = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
	} else {
		dst.peer = nil
	}
	dst.change_type = C.int32_t(int32(src.GetChangeType()))
}

func FromReprChangePeerGenerated(src *ChangePeer) *pdpbproto.ChangePeer {
	if src == nil {
		return nil
	}
	out := &pdpbproto.ChangePeer{}
	if src.peer != nil {
		out.Peer = metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(src.peer)))
	}
	out.ChangeType = eraftpbproto.ConfChangeType(int32(src.change_type))
	return out
}

func NewReprChangePeerV2Generated(arena *runtime.Arena, src *pdpbproto.ChangePeerV2) *ChangePeerV2 {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ChangePeerV2)(arena.AllocZero(uintptr(C.sizeof_pdpb_ChangePeerV2)))
	IntoReprChangePeerV2Generated(arena, ptr, src)
	return ptr
}

func IntoReprChangePeerV2Generated(arena *runtime.Arena, dst *ChangePeerV2, src *pdpbproto.ChangePeerV2) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetChanges(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*ChangePeer)(nil)))
		array := unsafe.Slice((**ChangePeer)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprChangePeerGenerated(arena, value)
		}
		dst.changes.data = (**ChangePeer)(ptr)
		dst.changes.len = C.size_t(len(values))
		dst.changes.cap = C.size_t(len(values))
	}
}

func FromReprChangePeerV2Generated(src *ChangePeerV2) *pdpbproto.ChangePeerV2 {
	if src == nil {
		return nil
	}
	out := &pdpbproto.ChangePeerV2{}
	if src.changes.data != nil && src.changes.len > 0 {
		length := int(src.changes.len)
		ptrs := unsafe.Slice((**ChangePeer)(unsafe.Pointer(src.changes.data)), length)
		out.Changes = make([]*pdpbproto.ChangePeer, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Changes = append(out.Changes, FromReprChangePeerGenerated(ptr))
		}
	}
	return out
}

func NewReprControlGrpcGenerated(arena *runtime.Arena, src *pdpbproto.ControlGrpc) *ControlGrpc {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ControlGrpc)(arena.AllocZero(uintptr(C.sizeof_pdpb_ControlGrpc)))
	IntoReprControlGrpcGenerated(arena, ptr, src)
	return ptr
}

func IntoReprControlGrpcGenerated(arena *runtime.Arena, dst *ControlGrpc, src *pdpbproto.ControlGrpc) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.ctrl_event = C.int32_t(int32(src.GetCtrlEvent()))
}

func FromReprControlGrpcGenerated(src *ControlGrpc) *pdpbproto.ControlGrpc {
	if src == nil {
		return nil
	}
	out := &pdpbproto.ControlGrpc{}
	out.CtrlEvent = pdpbproto.ControlGrpcEvent(int32(src.ctrl_event))
	return out
}

func NewReprDeleteGCBarrierRequestGenerated(arena *runtime.Arena, src *pdpbproto.DeleteGCBarrierRequest) *DeleteGCBarrierRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DeleteGCBarrierRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_DeleteGCBarrierRequest)))
	IntoReprDeleteGCBarrierRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDeleteGCBarrierRequestGenerated(arena *runtime.Arena, dst *DeleteGCBarrierRequest, src *pdpbproto.DeleteGCBarrierRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetKeyspaceScope(); value != nil {
		dst.keyspace_scope = NewReprKeyspaceScopeGenerated(arena, value)
	} else {
		dst.keyspace_scope = nil
	}
	if data, length := arena.AllocString(src.GetBarrierId()); length > 0 {
		dst.barrier_id.data = (*C.char)(data)
		dst.barrier_id.len = C.size_t(length)
	}
}

func FromReprDeleteGCBarrierRequestGenerated(src *DeleteGCBarrierRequest) *pdpbproto.DeleteGCBarrierRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.DeleteGCBarrierRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	if src.keyspace_scope != nil {
		out.KeyspaceScope = FromReprKeyspaceScopeGenerated(src.keyspace_scope)
	}
	out.BarrierId = runtime.StringFrom(unsafe.Pointer(src.barrier_id.data), int(src.barrier_id.len))
	return out
}

func NewReprDeleteGCBarrierResponseGenerated(arena *runtime.Arena, src *pdpbproto.DeleteGCBarrierResponse) *DeleteGCBarrierResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DeleteGCBarrierResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_DeleteGCBarrierResponse)))
	IntoReprDeleteGCBarrierResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDeleteGCBarrierResponseGenerated(arena *runtime.Arena, dst *DeleteGCBarrierResponse, src *pdpbproto.DeleteGCBarrierResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetDeletedBarrierInfo(); value != nil {
		dst.deleted_barrier_info = NewReprGCBarrierInfoGenerated(arena, value)
	} else {
		dst.deleted_barrier_info = nil
	}
}

func FromReprDeleteGCBarrierResponseGenerated(src *DeleteGCBarrierResponse) *pdpbproto.DeleteGCBarrierResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.DeleteGCBarrierResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.deleted_barrier_info != nil {
		out.DeletedBarrierInfo = FromReprGCBarrierInfoGenerated(src.deleted_barrier_info)
	}
	return out
}

func NewReprDeleteGlobalGCBarrierRequestGenerated(arena *runtime.Arena, src *pdpbproto.DeleteGlobalGCBarrierRequest) *DeleteGlobalGCBarrierRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DeleteGlobalGCBarrierRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_DeleteGlobalGCBarrierRequest)))
	IntoReprDeleteGlobalGCBarrierRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDeleteGlobalGCBarrierRequestGenerated(arena *runtime.Arena, dst *DeleteGlobalGCBarrierRequest, src *pdpbproto.DeleteGlobalGCBarrierRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if data, length := arena.AllocString(src.GetBarrierId()); length > 0 {
		dst.barrier_id.data = (*C.char)(data)
		dst.barrier_id.len = C.size_t(length)
	}
}

func FromReprDeleteGlobalGCBarrierRequestGenerated(src *DeleteGlobalGCBarrierRequest) *pdpbproto.DeleteGlobalGCBarrierRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.DeleteGlobalGCBarrierRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.BarrierId = runtime.StringFrom(unsafe.Pointer(src.barrier_id.data), int(src.barrier_id.len))
	return out
}

func NewReprDeleteGlobalGCBarrierResponseGenerated(arena *runtime.Arena, src *pdpbproto.DeleteGlobalGCBarrierResponse) *DeleteGlobalGCBarrierResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DeleteGlobalGCBarrierResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_DeleteGlobalGCBarrierResponse)))
	IntoReprDeleteGlobalGCBarrierResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDeleteGlobalGCBarrierResponseGenerated(arena *runtime.Arena, dst *DeleteGlobalGCBarrierResponse, src *pdpbproto.DeleteGlobalGCBarrierResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetDeletedBarrierInfo(); value != nil {
		dst.deleted_barrier_info = NewReprGlobalGCBarrierInfoGenerated(arena, value)
	} else {
		dst.deleted_barrier_info = nil
	}
}

func FromReprDeleteGlobalGCBarrierResponseGenerated(src *DeleteGlobalGCBarrierResponse) *pdpbproto.DeleteGlobalGCBarrierResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.DeleteGlobalGCBarrierResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.deleted_barrier_info != nil {
		out.DeletedBarrierInfo = FromReprGlobalGCBarrierInfoGenerated(src.deleted_barrier_info)
	}
	return out
}

func NewReprDemoteFailedVotersGenerated(arena *runtime.Arena, src *pdpbproto.DemoteFailedVoters) *DemoteFailedVoters {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DemoteFailedVoters)(arena.AllocZero(uintptr(C.sizeof_pdpb_DemoteFailedVoters)))
	IntoReprDemoteFailedVotersGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDemoteFailedVotersGenerated(arena *runtime.Arena, dst *DemoteFailedVoters, src *pdpbproto.DemoteFailedVoters) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
	if values := src.GetFailedVoters(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.metapb_Peer)(nil)))
		array := unsafe.Slice((**C.metapb_Peer)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
		}
		dst.failed_voters.data = (**C.metapb_Peer)(ptr)
		dst.failed_voters.len = C.size_t(len(values))
		dst.failed_voters.cap = C.size_t(len(values))
	}
}

func FromReprDemoteFailedVotersGenerated(src *DemoteFailedVoters) *pdpbproto.DemoteFailedVoters {
	if src == nil {
		return nil
	}
	out := &pdpbproto.DemoteFailedVoters{}
	out.RegionId = uint64(src.region_id)
	if src.failed_voters.data != nil && src.failed_voters.len > 0 {
		length := int(src.failed_voters.len)
		ptrs := unsafe.Slice((**C.metapb_Peer)(unsafe.Pointer(src.failed_voters.data)), length)
		out.FailedVoters = make([]*metapbproto.Peer, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.FailedVoters = append(out.FailedVoters, metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(ptr))))
		}
	}
	return out
}

func NewReprDfsStatItemGenerated(arena *runtime.Arena, src *pdpbproto.DfsStatItem) *DfsStatItem {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DfsStatItem)(arena.AllocZero(uintptr(C.sizeof_pdpb_DfsStatItem)))
	IntoReprDfsStatItemGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDfsStatItemGenerated(arena *runtime.Arena, dst *DfsStatItem, src *pdpbproto.DfsStatItem) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetScope(); value != nil {
		dst.scope = NewReprDfsStatScopeGenerated(arena, value)
	} else {
		dst.scope = nil
	}
	dst.written_bytes = C.uint64_t(src.GetWrittenBytes())
	dst.write_requests = C.uint64_t(src.GetWriteRequests())
}

func FromReprDfsStatItemGenerated(src *DfsStatItem) *pdpbproto.DfsStatItem {
	if src == nil {
		return nil
	}
	out := &pdpbproto.DfsStatItem{}
	if src.scope != nil {
		out.Scope = FromReprDfsStatScopeGenerated(src.scope)
	}
	out.WrittenBytes = uint64(src.written_bytes)
	out.WriteRequests = uint64(src.write_requests)
	return out
}

func NewReprDfsStatScopeGenerated(arena *runtime.Arena, src *pdpbproto.DfsStatScope) *DfsStatScope {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DfsStatScope)(arena.AllocZero(uintptr(C.sizeof_pdpb_DfsStatScope)))
	IntoReprDfsStatScopeGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDfsStatScopeGenerated(arena *runtime.Arena, dst *DfsStatScope, src *pdpbproto.DfsStatScope) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.is_global = C.bool(src.GetIsGlobal())
	dst.keyspace_id = C.uint32_t(src.GetKeyspaceId())
	if data, length := arena.AllocString(src.GetComponent()); length > 0 {
		dst.component.data = (*C.char)(data)
		dst.component.len = C.size_t(length)
	}
}

func FromReprDfsStatScopeGenerated(src *DfsStatScope) *pdpbproto.DfsStatScope {
	if src == nil {
		return nil
	}
	out := &pdpbproto.DfsStatScope{}
	out.IsGlobal = bool(src.is_global)
	out.KeyspaceId = uint32(src.keyspace_id)
	out.Component = runtime.StringFrom(unsafe.Pointer(src.component.data), int(src.component.len))
	return out
}

func NewReprErrorGenerated(arena *runtime.Arena, src *pdpbproto.Error) *Error {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Error)(arena.AllocZero(uintptr(C.sizeof_pdpb_Error)))
	IntoReprErrorGenerated(arena, ptr, src)
	return ptr
}

func IntoReprErrorGenerated(arena *runtime.Arena, dst *Error, src *pdpbproto.Error) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.type_field = C.int32_t(int32(src.GetType()))
	if data, length := arena.AllocString(src.GetMessage()); length > 0 {
		dst.message.data = (*C.char)(data)
		dst.message.len = C.size_t(length)
	}
}

func FromReprErrorGenerated(src *Error) *pdpbproto.Error {
	if src == nil {
		return nil
	}
	out := &pdpbproto.Error{}
	out.Type = pdpbproto.ErrorType(int32(src.type_field))
	out.Message = runtime.StringFrom(unsafe.Pointer(src.message.data), int(src.message.len))
	return out
}

func NewReprForceLeaderGenerated(arena *runtime.Arena, src *pdpbproto.ForceLeader) *ForceLeader {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ForceLeader)(arena.AllocZero(uintptr(C.sizeof_pdpb_ForceLeader)))
	IntoReprForceLeaderGenerated(arena, ptr, src)
	return ptr
}

func IntoReprForceLeaderGenerated(arena *runtime.Arena, dst *ForceLeader, src *pdpbproto.ForceLeader) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetFailedStores(); len(values) > 0 {
		ptr := arena.AllocZero(uintptr(len(values)) * unsafe.Sizeof(C.uint64_t(0)))
		array := unsafe.Slice((*C.uint64_t)(ptr), len(values))
		for i, value := range values {
			array[i] = C.uint64_t(value)
		}
		dst.failed_stores.data = (*C.uint64_t)(ptr)
		dst.failed_stores.len = C.size_t(len(values))
		dst.failed_stores.cap = C.size_t(len(values))
	}
	if values := src.GetEnterForceLeaders(); len(values) > 0 {
		ptr := arena.AllocZero(uintptr(len(values)) * unsafe.Sizeof(C.uint64_t(0)))
		array := unsafe.Slice((*C.uint64_t)(ptr), len(values))
		for i, value := range values {
			array[i] = C.uint64_t(value)
		}
		dst.enter_force_leaders.data = (*C.uint64_t)(ptr)
		dst.enter_force_leaders.len = C.size_t(len(values))
		dst.enter_force_leaders.cap = C.size_t(len(values))
	}
}

func FromReprForceLeaderGenerated(src *ForceLeader) *pdpbproto.ForceLeader {
	if src == nil {
		return nil
	}
	out := &pdpbproto.ForceLeader{}
	if src.failed_stores.data != nil && src.failed_stores.len > 0 {
		length := int(src.failed_stores.len)
		values := unsafe.Slice((*C.uint64_t)(unsafe.Pointer(src.failed_stores.data)), length)
		out.FailedStores = make([]uint64, 0, length)
		for _, value := range values {
			out.FailedStores = append(out.FailedStores, uint64(value))
		}
	}
	if src.enter_force_leaders.data != nil && src.enter_force_leaders.len > 0 {
		length := int(src.enter_force_leaders.len)
		values := unsafe.Slice((*C.uint64_t)(unsafe.Pointer(src.enter_force_leaders.data)), length)
		out.EnterForceLeaders = make([]uint64, 0, length)
		for _, value := range values {
			out.EnterForceLeaders = append(out.EnterForceLeaders, uint64(value))
		}
	}
	return out
}

func NewReprGCBarrierInfoGenerated(arena *runtime.Arena, src *pdpbproto.GCBarrierInfo) *GCBarrierInfo {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GCBarrierInfo)(arena.AllocZero(uintptr(C.sizeof_pdpb_GCBarrierInfo)))
	IntoReprGCBarrierInfoGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGCBarrierInfoGenerated(arena *runtime.Arena, dst *GCBarrierInfo, src *pdpbproto.GCBarrierInfo) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetBarrierId()); length > 0 {
		dst.barrier_id.data = (*C.char)(data)
		dst.barrier_id.len = C.size_t(length)
	}
	dst.barrier_ts = C.uint64_t(src.GetBarrierTs())
	dst.ttl_seconds = C.int64_t(src.GetTtlSeconds())
}

func FromReprGCBarrierInfoGenerated(src *GCBarrierInfo) *pdpbproto.GCBarrierInfo {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GCBarrierInfo{}
	out.BarrierId = runtime.StringFrom(unsafe.Pointer(src.barrier_id.data), int(src.barrier_id.len))
	out.BarrierTs = uint64(src.barrier_ts)
	out.TtlSeconds = int64(src.ttl_seconds)
	return out
}

func NewReprGCSafePointV2Generated(arena *runtime.Arena, src *pdpbproto.GCSafePointV2) *GCSafePointV2 {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GCSafePointV2)(arena.AllocZero(uintptr(C.sizeof_pdpb_GCSafePointV2)))
	IntoReprGCSafePointV2Generated(arena, ptr, src)
	return ptr
}

func IntoReprGCSafePointV2Generated(arena *runtime.Arena, dst *GCSafePointV2, src *pdpbproto.GCSafePointV2) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.keyspace_id = C.uint32_t(src.GetKeyspaceId())
	dst.gc_safe_point = C.uint64_t(src.GetGcSafePoint())
}

func FromReprGCSafePointV2Generated(src *GCSafePointV2) *pdpbproto.GCSafePointV2 {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GCSafePointV2{}
	out.KeyspaceId = uint32(src.keyspace_id)
	out.GcSafePoint = uint64(src.gc_safe_point)
	return out
}

func NewReprGCStateGenerated(arena *runtime.Arena, src *pdpbproto.GCState) *GCState {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GCState)(arena.AllocZero(uintptr(C.sizeof_pdpb_GCState)))
	IntoReprGCStateGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGCStateGenerated(arena *runtime.Arena, dst *GCState, src *pdpbproto.GCState) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetKeyspaceScope(); value != nil {
		dst.keyspace_scope = NewReprKeyspaceScopeGenerated(arena, value)
	} else {
		dst.keyspace_scope = nil
	}
	dst.is_keyspace_level_gc = C.bool(src.GetIsKeyspaceLevelGc())
	dst.txn_safe_point = C.uint64_t(src.GetTxnSafePoint())
	dst.gc_safe_point = C.uint64_t(src.GetGcSafePoint())
	if values := src.GetGcBarriers(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*GCBarrierInfo)(nil)))
		array := unsafe.Slice((**GCBarrierInfo)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprGCBarrierInfoGenerated(arena, value)
		}
		dst.gc_barriers.data = (**GCBarrierInfo)(ptr)
		dst.gc_barriers.len = C.size_t(len(values))
		dst.gc_barriers.cap = C.size_t(len(values))
	}
}

func FromReprGCStateGenerated(src *GCState) *pdpbproto.GCState {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GCState{}
	if src.keyspace_scope != nil {
		out.KeyspaceScope = FromReprKeyspaceScopeGenerated(src.keyspace_scope)
	}
	out.IsKeyspaceLevelGc = bool(src.is_keyspace_level_gc)
	out.TxnSafePoint = uint64(src.txn_safe_point)
	out.GcSafePoint = uint64(src.gc_safe_point)
	if src.gc_barriers.data != nil && src.gc_barriers.len > 0 {
		length := int(src.gc_barriers.len)
		ptrs := unsafe.Slice((**GCBarrierInfo)(unsafe.Pointer(src.gc_barriers.data)), length)
		out.GcBarriers = make([]*pdpbproto.GCBarrierInfo, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.GcBarriers = append(out.GcBarriers, FromReprGCBarrierInfoGenerated(ptr))
		}
	}
	return out
}

func NewReprGetAllGCSafePointV2RequestGenerated(arena *runtime.Arena, src *pdpbproto.GetAllGCSafePointV2Request) *GetAllGCSafePointV2Request {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetAllGCSafePointV2Request)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetAllGCSafePointV2Request)))
	IntoReprGetAllGCSafePointV2RequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetAllGCSafePointV2RequestGenerated(arena *runtime.Arena, dst *GetAllGCSafePointV2Request, src *pdpbproto.GetAllGCSafePointV2Request) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
}

func FromReprGetAllGCSafePointV2RequestGenerated(src *GetAllGCSafePointV2Request) *pdpbproto.GetAllGCSafePointV2Request {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetAllGCSafePointV2Request{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	return out
}

func NewReprGetAllGCSafePointV2ResponseGenerated(arena *runtime.Arena, src *pdpbproto.GetAllGCSafePointV2Response) *GetAllGCSafePointV2Response {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetAllGCSafePointV2Response)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetAllGCSafePointV2Response)))
	IntoReprGetAllGCSafePointV2ResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetAllGCSafePointV2ResponseGenerated(arena *runtime.Arena, dst *GetAllGCSafePointV2Response, src *pdpbproto.GetAllGCSafePointV2Response) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if values := src.GetGcSafePoints(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*GCSafePointV2)(nil)))
		array := unsafe.Slice((**GCSafePointV2)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprGCSafePointV2Generated(arena, value)
		}
		dst.gc_safe_points.data = (**GCSafePointV2)(ptr)
		dst.gc_safe_points.len = C.size_t(len(values))
		dst.gc_safe_points.cap = C.size_t(len(values))
	}
	dst.revision = C.int64_t(src.GetRevision())
}

func FromReprGetAllGCSafePointV2ResponseGenerated(src *GetAllGCSafePointV2Response) *pdpbproto.GetAllGCSafePointV2Response {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetAllGCSafePointV2Response{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.gc_safe_points.data != nil && src.gc_safe_points.len > 0 {
		length := int(src.gc_safe_points.len)
		ptrs := unsafe.Slice((**GCSafePointV2)(unsafe.Pointer(src.gc_safe_points.data)), length)
		out.GcSafePoints = make([]*pdpbproto.GCSafePointV2, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.GcSafePoints = append(out.GcSafePoints, FromReprGCSafePointV2Generated(ptr))
		}
	}
	out.Revision = int64(src.revision)
	return out
}

func NewReprGetAllKeyspacesGCStatesRequestGenerated(arena *runtime.Arena, src *pdpbproto.GetAllKeyspacesGCStatesRequest) *GetAllKeyspacesGCStatesRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetAllKeyspacesGCStatesRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetAllKeyspacesGCStatesRequest)))
	IntoReprGetAllKeyspacesGCStatesRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetAllKeyspacesGCStatesRequestGenerated(arena *runtime.Arena, dst *GetAllKeyspacesGCStatesRequest, src *pdpbproto.GetAllKeyspacesGCStatesRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
}

func FromReprGetAllKeyspacesGCStatesRequestGenerated(src *GetAllKeyspacesGCStatesRequest) *pdpbproto.GetAllKeyspacesGCStatesRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetAllKeyspacesGCStatesRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	return out
}

func NewReprGetAllKeyspacesGCStatesResponseGenerated(arena *runtime.Arena, src *pdpbproto.GetAllKeyspacesGCStatesResponse) *GetAllKeyspacesGCStatesResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetAllKeyspacesGCStatesResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetAllKeyspacesGCStatesResponse)))
	IntoReprGetAllKeyspacesGCStatesResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetAllKeyspacesGCStatesResponseGenerated(arena *runtime.Arena, dst *GetAllKeyspacesGCStatesResponse, src *pdpbproto.GetAllKeyspacesGCStatesResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if values := src.GetGcStates(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*GCState)(nil)))
		array := unsafe.Slice((**GCState)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprGCStateGenerated(arena, value)
		}
		dst.gc_states.data = (**GCState)(ptr)
		dst.gc_states.len = C.size_t(len(values))
		dst.gc_states.cap = C.size_t(len(values))
	}
	if values := src.GetGlobalGcBarriers(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*GlobalGCBarrierInfo)(nil)))
		array := unsafe.Slice((**GlobalGCBarrierInfo)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprGlobalGCBarrierInfoGenerated(arena, value)
		}
		dst.global_gc_barriers.data = (**GlobalGCBarrierInfo)(ptr)
		dst.global_gc_barriers.len = C.size_t(len(values))
		dst.global_gc_barriers.cap = C.size_t(len(values))
	}
}

func FromReprGetAllKeyspacesGCStatesResponseGenerated(src *GetAllKeyspacesGCStatesResponse) *pdpbproto.GetAllKeyspacesGCStatesResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetAllKeyspacesGCStatesResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.gc_states.data != nil && src.gc_states.len > 0 {
		length := int(src.gc_states.len)
		ptrs := unsafe.Slice((**GCState)(unsafe.Pointer(src.gc_states.data)), length)
		out.GcStates = make([]*pdpbproto.GCState, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.GcStates = append(out.GcStates, FromReprGCStateGenerated(ptr))
		}
	}
	if src.global_gc_barriers.data != nil && src.global_gc_barriers.len > 0 {
		length := int(src.global_gc_barriers.len)
		ptrs := unsafe.Slice((**GlobalGCBarrierInfo)(unsafe.Pointer(src.global_gc_barriers.data)), length)
		out.GlobalGcBarriers = make([]*pdpbproto.GlobalGCBarrierInfo, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.GlobalGcBarriers = append(out.GlobalGcBarriers, FromReprGlobalGCBarrierInfoGenerated(ptr))
		}
	}
	return out
}

func NewReprGetAllStoresRequestGenerated(arena *runtime.Arena, src *pdpbproto.GetAllStoresRequest) *GetAllStoresRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetAllStoresRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetAllStoresRequest)))
	IntoReprGetAllStoresRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetAllStoresRequestGenerated(arena *runtime.Arena, dst *GetAllStoresRequest, src *pdpbproto.GetAllStoresRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.exclude_tombstone_stores = C.bool(src.GetExcludeTombstoneStores())
}

func FromReprGetAllStoresRequestGenerated(src *GetAllStoresRequest) *pdpbproto.GetAllStoresRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetAllStoresRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.ExcludeTombstoneStores = bool(src.exclude_tombstone_stores)
	return out
}

func NewReprGetAllStoresResponseGenerated(arena *runtime.Arena, src *pdpbproto.GetAllStoresResponse) *GetAllStoresResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetAllStoresResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetAllStoresResponse)))
	IntoReprGetAllStoresResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetAllStoresResponseGenerated(arena *runtime.Arena, dst *GetAllStoresResponse, src *pdpbproto.GetAllStoresResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if values := src.GetStores(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.metapb_Store)(nil)))
		array := unsafe.Slice((**C.metapb_Store)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.metapb_Store)(unsafe.Pointer(metapbffi.NewReprStoreGenerated(arena, value)))
		}
		dst.stores.data = (**C.metapb_Store)(ptr)
		dst.stores.len = C.size_t(len(values))
		dst.stores.cap = C.size_t(len(values))
	}
}

func FromReprGetAllStoresResponseGenerated(src *GetAllStoresResponse) *pdpbproto.GetAllStoresResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetAllStoresResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.stores.data != nil && src.stores.len > 0 {
		length := int(src.stores.len)
		ptrs := unsafe.Slice((**C.metapb_Store)(unsafe.Pointer(src.stores.data)), length)
		out.Stores = make([]*metapbproto.Store, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Stores = append(out.Stores, metapbffi.FromReprStoreGenerated((*metapbffi.Store)(unsafe.Pointer(ptr))))
		}
	}
	return out
}

func NewReprGetClusterConfigRequestGenerated(arena *runtime.Arena, src *pdpbproto.GetClusterConfigRequest) *GetClusterConfigRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetClusterConfigRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetClusterConfigRequest)))
	IntoReprGetClusterConfigRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetClusterConfigRequestGenerated(arena *runtime.Arena, dst *GetClusterConfigRequest, src *pdpbproto.GetClusterConfigRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
}

func FromReprGetClusterConfigRequestGenerated(src *GetClusterConfigRequest) *pdpbproto.GetClusterConfigRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetClusterConfigRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	return out
}

func NewReprGetClusterConfigResponseGenerated(arena *runtime.Arena, src *pdpbproto.GetClusterConfigResponse) *GetClusterConfigResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetClusterConfigResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetClusterConfigResponse)))
	IntoReprGetClusterConfigResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetClusterConfigResponseGenerated(arena *runtime.Arena, dst *GetClusterConfigResponse, src *pdpbproto.GetClusterConfigResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetCluster(); value != nil {
		dst.cluster = (*C.metapb_Cluster)(unsafe.Pointer(metapbffi.NewReprClusterGenerated(arena, value)))
	} else {
		dst.cluster = nil
	}
}

func FromReprGetClusterConfigResponseGenerated(src *GetClusterConfigResponse) *pdpbproto.GetClusterConfigResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetClusterConfigResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.cluster != nil {
		out.Cluster = metapbffi.FromReprClusterGenerated((*metapbffi.Cluster)(unsafe.Pointer(src.cluster)))
	}
	return out
}

func NewReprGetClusterInfoRequestGenerated(arena *runtime.Arena, src *pdpbproto.GetClusterInfoRequest) *GetClusterInfoRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetClusterInfoRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetClusterInfoRequest)))
	IntoReprGetClusterInfoRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetClusterInfoRequestGenerated(arena *runtime.Arena, dst *GetClusterInfoRequest, src *pdpbproto.GetClusterInfoRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
}

func FromReprGetClusterInfoRequestGenerated(src *GetClusterInfoRequest) *pdpbproto.GetClusterInfoRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetClusterInfoRequest{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	return out
}

func NewReprGetClusterInfoResponseGenerated(arena *runtime.Arena, src *pdpbproto.GetClusterInfoResponse) *GetClusterInfoResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetClusterInfoResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetClusterInfoResponse)))
	IntoReprGetClusterInfoResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetClusterInfoResponseGenerated(arena *runtime.Arena, dst *GetClusterInfoResponse, src *pdpbproto.GetClusterInfoResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if values := src.GetServiceModes(); len(values) > 0 {
		ptr := arena.AllocZero(uintptr(len(values)) * unsafe.Sizeof(C.int32_t(0)))
		array := unsafe.Slice((*C.int32_t)(ptr), len(values))
		for i, value := range values {
			array[i] = C.int32_t(int32(value))
		}
		dst.serviceModes.data = (*C.int32_t)(ptr)
		dst.serviceModes.len = C.size_t(len(values))
		dst.serviceModes.cap = C.size_t(len(values))
	}
	runtime.SetStringSlice(arena, unsafe.Pointer(&dst.tso_urls), src.GetTsoUrls())
}

func FromReprGetClusterInfoResponseGenerated(src *GetClusterInfoResponse) *pdpbproto.GetClusterInfoResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetClusterInfoResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.serviceModes.data != nil && src.serviceModes.len > 0 {
		length := int(src.serviceModes.len)
		values := unsafe.Slice((*C.int32_t)(unsafe.Pointer(src.serviceModes.data)), length)
		out.ServiceModes = make([]pdpbproto.ServiceMode, 0, length)
		for _, value := range values {
			out.ServiceModes = append(out.ServiceModes, pdpbproto.ServiceMode(int32(value)))
		}
	}
	out.TsoUrls = runtime.CopyStringSlice(unsafe.Pointer(&src.tso_urls))
	return out
}

func NewReprGetDCLocationInfoRequestGenerated(arena *runtime.Arena, src *pdpbproto.GetDCLocationInfoRequest) *GetDCLocationInfoRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetDCLocationInfoRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetDCLocationInfoRequest)))
	IntoReprGetDCLocationInfoRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetDCLocationInfoRequestGenerated(arena *runtime.Arena, dst *GetDCLocationInfoRequest, src *pdpbproto.GetDCLocationInfoRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if data, length := arena.AllocString(src.GetDcLocation()); length > 0 {
		dst.dc_location.data = (*C.char)(data)
		dst.dc_location.len = C.size_t(length)
	}
}

func FromReprGetDCLocationInfoRequestGenerated(src *GetDCLocationInfoRequest) *pdpbproto.GetDCLocationInfoRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetDCLocationInfoRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.DcLocation = runtime.StringFrom(unsafe.Pointer(src.dc_location.data), int(src.dc_location.len))
	return out
}

func NewReprGetDCLocationInfoResponseGenerated(arena *runtime.Arena, src *pdpbproto.GetDCLocationInfoResponse) *GetDCLocationInfoResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetDCLocationInfoResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetDCLocationInfoResponse)))
	IntoReprGetDCLocationInfoResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetDCLocationInfoResponseGenerated(arena *runtime.Arena, dst *GetDCLocationInfoResponse, src *pdpbproto.GetDCLocationInfoResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.suffix = C.int32_t(src.GetSuffix())
	if value := src.GetMaxTs(); value != nil {
		dst.max_ts = NewReprTimestampGenerated(arena, value)
	} else {
		dst.max_ts = nil
	}
}

func FromReprGetDCLocationInfoResponseGenerated(src *GetDCLocationInfoResponse) *pdpbproto.GetDCLocationInfoResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetDCLocationInfoResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	out.Suffix = int32(src.suffix)
	if src.max_ts != nil {
		out.MaxTs = FromReprTimestampGenerated(src.max_ts)
	}
	return out
}

func NewReprGetExternalTimestampRequestGenerated(arena *runtime.Arena, src *pdpbproto.GetExternalTimestampRequest) *GetExternalTimestampRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetExternalTimestampRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetExternalTimestampRequest)))
	IntoReprGetExternalTimestampRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetExternalTimestampRequestGenerated(arena *runtime.Arena, dst *GetExternalTimestampRequest, src *pdpbproto.GetExternalTimestampRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
}

func FromReprGetExternalTimestampRequestGenerated(src *GetExternalTimestampRequest) *pdpbproto.GetExternalTimestampRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetExternalTimestampRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	return out
}

func NewReprGetExternalTimestampResponseGenerated(arena *runtime.Arena, src *pdpbproto.GetExternalTimestampResponse) *GetExternalTimestampResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetExternalTimestampResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetExternalTimestampResponse)))
	IntoReprGetExternalTimestampResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetExternalTimestampResponseGenerated(arena *runtime.Arena, dst *GetExternalTimestampResponse, src *pdpbproto.GetExternalTimestampResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.timestamp = C.uint64_t(src.GetTimestamp())
}

func FromReprGetExternalTimestampResponseGenerated(src *GetExternalTimestampResponse) *pdpbproto.GetExternalTimestampResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetExternalTimestampResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	out.Timestamp = uint64(src.timestamp)
	return out
}

func NewReprGetGCSafePointRequestGenerated(arena *runtime.Arena, src *pdpbproto.GetGCSafePointRequest) *GetGCSafePointRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetGCSafePointRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetGCSafePointRequest)))
	IntoReprGetGCSafePointRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetGCSafePointRequestGenerated(arena *runtime.Arena, dst *GetGCSafePointRequest, src *pdpbproto.GetGCSafePointRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
}

func FromReprGetGCSafePointRequestGenerated(src *GetGCSafePointRequest) *pdpbproto.GetGCSafePointRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetGCSafePointRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	return out
}

func NewReprGetGCSafePointResponseGenerated(arena *runtime.Arena, src *pdpbproto.GetGCSafePointResponse) *GetGCSafePointResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetGCSafePointResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetGCSafePointResponse)))
	IntoReprGetGCSafePointResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetGCSafePointResponseGenerated(arena *runtime.Arena, dst *GetGCSafePointResponse, src *pdpbproto.GetGCSafePointResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.safe_point = C.uint64_t(src.GetSafePoint())
}

func FromReprGetGCSafePointResponseGenerated(src *GetGCSafePointResponse) *pdpbproto.GetGCSafePointResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetGCSafePointResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	out.SafePoint = uint64(src.safe_point)
	return out
}

func NewReprGetGCSafePointV2RequestGenerated(arena *runtime.Arena, src *pdpbproto.GetGCSafePointV2Request) *GetGCSafePointV2Request {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetGCSafePointV2Request)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetGCSafePointV2Request)))
	IntoReprGetGCSafePointV2RequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetGCSafePointV2RequestGenerated(arena *runtime.Arena, dst *GetGCSafePointV2Request, src *pdpbproto.GetGCSafePointV2Request) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.keyspace_id = C.uint32_t(src.GetKeyspaceId())
}

func FromReprGetGCSafePointV2RequestGenerated(src *GetGCSafePointV2Request) *pdpbproto.GetGCSafePointV2Request {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetGCSafePointV2Request{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.KeyspaceId = uint32(src.keyspace_id)
	return out
}

func NewReprGetGCSafePointV2ResponseGenerated(arena *runtime.Arena, src *pdpbproto.GetGCSafePointV2Response) *GetGCSafePointV2Response {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetGCSafePointV2Response)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetGCSafePointV2Response)))
	IntoReprGetGCSafePointV2ResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetGCSafePointV2ResponseGenerated(arena *runtime.Arena, dst *GetGCSafePointV2Response, src *pdpbproto.GetGCSafePointV2Response) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.safe_point = C.uint64_t(src.GetSafePoint())
}

func FromReprGetGCSafePointV2ResponseGenerated(src *GetGCSafePointV2Response) *pdpbproto.GetGCSafePointV2Response {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetGCSafePointV2Response{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	out.SafePoint = uint64(src.safe_point)
	return out
}

func NewReprGetGCStateRequestGenerated(arena *runtime.Arena, src *pdpbproto.GetGCStateRequest) *GetGCStateRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetGCStateRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetGCStateRequest)))
	IntoReprGetGCStateRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetGCStateRequestGenerated(arena *runtime.Arena, dst *GetGCStateRequest, src *pdpbproto.GetGCStateRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetKeyspaceScope(); value != nil {
		dst.keyspace_scope = NewReprKeyspaceScopeGenerated(arena, value)
	} else {
		dst.keyspace_scope = nil
	}
}

func FromReprGetGCStateRequestGenerated(src *GetGCStateRequest) *pdpbproto.GetGCStateRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetGCStateRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	if src.keyspace_scope != nil {
		out.KeyspaceScope = FromReprKeyspaceScopeGenerated(src.keyspace_scope)
	}
	return out
}

func NewReprGetGCStateResponseGenerated(arena *runtime.Arena, src *pdpbproto.GetGCStateResponse) *GetGCStateResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetGCStateResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetGCStateResponse)))
	IntoReprGetGCStateResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetGCStateResponseGenerated(arena *runtime.Arena, dst *GetGCStateResponse, src *pdpbproto.GetGCStateResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetGcState(); value != nil {
		dst.gc_state = NewReprGCStateGenerated(arena, value)
	} else {
		dst.gc_state = nil
	}
}

func FromReprGetGCStateResponseGenerated(src *GetGCStateResponse) *pdpbproto.GetGCStateResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetGCStateResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.gc_state != nil {
		out.GcState = FromReprGCStateGenerated(src.gc_state)
	}
	return out
}

func NewReprGetMembersRequestGenerated(arena *runtime.Arena, src *pdpbproto.GetMembersRequest) *GetMembersRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetMembersRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetMembersRequest)))
	IntoReprGetMembersRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetMembersRequestGenerated(arena *runtime.Arena, dst *GetMembersRequest, src *pdpbproto.GetMembersRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
}

func FromReprGetMembersRequestGenerated(src *GetMembersRequest) *pdpbproto.GetMembersRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetMembersRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	return out
}

func NewReprGetMembersResponseGenerated(arena *runtime.Arena, src *pdpbproto.GetMembersResponse) *GetMembersResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetMembersResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetMembersResponse)))
	IntoReprGetMembersResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetMembersResponseGenerated(arena *runtime.Arena, dst *GetMembersResponse, src *pdpbproto.GetMembersResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if values := src.GetMembers(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*Member)(nil)))
		array := unsafe.Slice((**Member)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprMemberGenerated(arena, value)
		}
		dst.members.data = (**Member)(ptr)
		dst.members.len = C.size_t(len(values))
		dst.members.cap = C.size_t(len(values))
	}
	if value := src.GetLeader(); value != nil {
		dst.leader = NewReprMemberGenerated(arena, value)
	} else {
		dst.leader = nil
	}
	if value := src.GetEtcdLeader(); value != nil {
		dst.etcd_leader = NewReprMemberGenerated(arena, value)
	} else {
		dst.etcd_leader = nil
	}
	if values := src.GetTsoAllocatorLeaders(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*GetMembersResponse_TsoAllocatorLeadersEntry)(nil)))
		array := unsafe.Slice((**GetMembersResponse_TsoAllocatorLeadersEntry)(ptr), len(values))
		idx := 0
		for key, value := range values {
			entry := (*GetMembersResponse_TsoAllocatorLeadersEntry)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetMembersResponse_TsoAllocatorLeadersEntry)))
			if data, length := arena.AllocString(key); length > 0 {
				entry.key.data = (*C.char)(data)
				entry.key.len = C.size_t(length)
			} else {
				entry.key.data = nil
				entry.key.len = 0
			}
			if value != nil {
				entry.value = NewReprMemberGenerated(arena, value)
			} else {
				entry.value = nil
			}
			array[idx] = entry
			idx++
		}
		dst.tso_allocator_leaders.data = (**GetMembersResponse_TsoAllocatorLeadersEntry)(ptr)
		dst.tso_allocator_leaders.len = C.size_t(len(values))
		dst.tso_allocator_leaders.cap = C.size_t(len(values))
	}
}

func FromReprGetMembersResponseGenerated(src *GetMembersResponse) *pdpbproto.GetMembersResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetMembersResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.members.data != nil && src.members.len > 0 {
		length := int(src.members.len)
		ptrs := unsafe.Slice((**Member)(unsafe.Pointer(src.members.data)), length)
		out.Members = make([]*pdpbproto.Member, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Members = append(out.Members, FromReprMemberGenerated(ptr))
		}
	}
	if src.leader != nil {
		out.Leader = FromReprMemberGenerated(src.leader)
	}
	if src.etcd_leader != nil {
		out.EtcdLeader = FromReprMemberGenerated(src.etcd_leader)
	}
	if src.tso_allocator_leaders.data != nil && src.tso_allocator_leaders.len > 0 {
		length := int(src.tso_allocator_leaders.len)
		ptrs := unsafe.Slice((**GetMembersResponse_TsoAllocatorLeadersEntry)(unsafe.Pointer(src.tso_allocator_leaders.data)), length)
		m := make(map[string]*pdpbproto.Member, length)
		for _, entry := range ptrs {
			if entry == nil {
				continue
			}
			key := runtime.StringFrom(unsafe.Pointer(entry.key.data), int(entry.key.len))
			value := FromReprMemberGenerated(entry.value)
			m[key] = value
		}
		out.TsoAllocatorLeaders = m
	}
	return out
}

func NewReprGetMinTSRequestGenerated(arena *runtime.Arena, src *pdpbproto.GetMinTSRequest) *GetMinTSRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetMinTSRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetMinTSRequest)))
	IntoReprGetMinTSRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetMinTSRequestGenerated(arena *runtime.Arena, dst *GetMinTSRequest, src *pdpbproto.GetMinTSRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
}

func FromReprGetMinTSRequestGenerated(src *GetMinTSRequest) *pdpbproto.GetMinTSRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetMinTSRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	return out
}

func NewReprGetMinTSResponseGenerated(arena *runtime.Arena, src *pdpbproto.GetMinTSResponse) *GetMinTSResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetMinTSResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetMinTSResponse)))
	IntoReprGetMinTSResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetMinTSResponseGenerated(arena *runtime.Arena, dst *GetMinTSResponse, src *pdpbproto.GetMinTSResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetTimestamp(); value != nil {
		dst.timestamp = NewReprTimestampGenerated(arena, value)
	} else {
		dst.timestamp = nil
	}
}

func FromReprGetMinTSResponseGenerated(src *GetMinTSResponse) *pdpbproto.GetMinTSResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetMinTSResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.timestamp != nil {
		out.Timestamp = FromReprTimestampGenerated(src.timestamp)
	}
	return out
}

func NewReprGetOperatorRequestGenerated(arena *runtime.Arena, src *pdpbproto.GetOperatorRequest) *GetOperatorRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetOperatorRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetOperatorRequest)))
	IntoReprGetOperatorRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetOperatorRequestGenerated(arena *runtime.Arena, dst *GetOperatorRequest, src *pdpbproto.GetOperatorRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
}

func FromReprGetOperatorRequestGenerated(src *GetOperatorRequest) *pdpbproto.GetOperatorRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetOperatorRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.RegionId = uint64(src.region_id)
	return out
}

func NewReprGetOperatorResponseGenerated(arena *runtime.Arena, src *pdpbproto.GetOperatorResponse) *GetOperatorResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetOperatorResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetOperatorResponse)))
	IntoReprGetOperatorResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetOperatorResponseGenerated(arena *runtime.Arena, dst *GetOperatorResponse, src *pdpbproto.GetOperatorResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
	if data, length := arena.AllocBytes(src.GetDesc()); length > 0 {
		dst.desc.data = (*C.uint8_t)(data)
		dst.desc.len = C.size_t(length)
	}
	dst.status = C.int32_t(int32(src.GetStatus()))
	if data, length := arena.AllocBytes(src.GetKind()); length > 0 {
		dst.kind.data = (*C.uint8_t)(data)
		dst.kind.len = C.size_t(length)
	}
}

func FromReprGetOperatorResponseGenerated(src *GetOperatorResponse) *pdpbproto.GetOperatorResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetOperatorResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	out.RegionId = uint64(src.region_id)
	out.Desc = runtime.BytesFrom(unsafe.Pointer(src.desc.data), int(src.desc.len))
	out.Status = pdpbproto.OperatorStatus(int32(src.status))
	out.Kind = runtime.BytesFrom(unsafe.Pointer(src.kind.data), int(src.kind.len))
	return out
}

func NewReprGetRegionByIDRequestGenerated(arena *runtime.Arena, src *pdpbproto.GetRegionByIDRequest) *GetRegionByIDRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetRegionByIDRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetRegionByIDRequest)))
	IntoReprGetRegionByIDRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetRegionByIDRequestGenerated(arena *runtime.Arena, dst *GetRegionByIDRequest, src *pdpbproto.GetRegionByIDRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
	dst.need_buckets = C.bool(src.GetNeedBuckets())
}

func FromReprGetRegionByIDRequestGenerated(src *GetRegionByIDRequest) *pdpbproto.GetRegionByIDRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetRegionByIDRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.RegionId = uint64(src.region_id)
	out.NeedBuckets = bool(src.need_buckets)
	return out
}

func NewReprGetRegionRequestGenerated(arena *runtime.Arena, src *pdpbproto.GetRegionRequest) *GetRegionRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetRegionRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetRegionRequest)))
	IntoReprGetRegionRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetRegionRequestGenerated(arena *runtime.Arena, dst *GetRegionRequest, src *pdpbproto.GetRegionRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if data, length := arena.AllocBytes(src.GetRegionKey()); length > 0 {
		dst.region_key.data = (*C.uint8_t)(data)
		dst.region_key.len = C.size_t(length)
	}
	dst.need_buckets = C.bool(src.GetNeedBuckets())
}

func FromReprGetRegionRequestGenerated(src *GetRegionRequest) *pdpbproto.GetRegionRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetRegionRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.RegionKey = runtime.BytesFrom(unsafe.Pointer(src.region_key.data), int(src.region_key.len))
	out.NeedBuckets = bool(src.need_buckets)
	return out
}

func NewReprGetRegionResponseGenerated(arena *runtime.Arena, src *pdpbproto.GetRegionResponse) *GetRegionResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetRegionResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetRegionResponse)))
	IntoReprGetRegionResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetRegionResponseGenerated(arena *runtime.Arena, dst *GetRegionResponse, src *pdpbproto.GetRegionResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetRegion(); value != nil {
		dst.region = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
	} else {
		dst.region = nil
	}
	if value := src.GetLeader(); value != nil {
		dst.leader = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
	} else {
		dst.leader = nil
	}
	if values := src.GetDownPeers(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*PeerStats)(nil)))
		array := unsafe.Slice((**PeerStats)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprPeerStatsGenerated(arena, value)
		}
		dst.down_peers.data = (**PeerStats)(ptr)
		dst.down_peers.len = C.size_t(len(values))
		dst.down_peers.cap = C.size_t(len(values))
	}
	if values := src.GetPendingPeers(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.metapb_Peer)(nil)))
		array := unsafe.Slice((**C.metapb_Peer)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
		}
		dst.pending_peers.data = (**C.metapb_Peer)(ptr)
		dst.pending_peers.len = C.size_t(len(values))
		dst.pending_peers.cap = C.size_t(len(values))
	}
	if value := src.GetBuckets(); value != nil {
		dst.buckets = (*C.metapb_Buckets)(unsafe.Pointer(metapbffi.NewReprBucketsGenerated(arena, value)))
	} else {
		dst.buckets = nil
	}
}

func FromReprGetRegionResponseGenerated(src *GetRegionResponse) *pdpbproto.GetRegionResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetRegionResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.region != nil {
		out.Region = metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(src.region)))
	}
	if src.leader != nil {
		out.Leader = metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(src.leader)))
	}
	if src.down_peers.data != nil && src.down_peers.len > 0 {
		length := int(src.down_peers.len)
		ptrs := unsafe.Slice((**PeerStats)(unsafe.Pointer(src.down_peers.data)), length)
		out.DownPeers = make([]*pdpbproto.PeerStats, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.DownPeers = append(out.DownPeers, FromReprPeerStatsGenerated(ptr))
		}
	}
	if src.pending_peers.data != nil && src.pending_peers.len > 0 {
		length := int(src.pending_peers.len)
		ptrs := unsafe.Slice((**C.metapb_Peer)(unsafe.Pointer(src.pending_peers.data)), length)
		out.PendingPeers = make([]*metapbproto.Peer, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.PendingPeers = append(out.PendingPeers, metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(ptr))))
		}
	}
	if src.buckets != nil {
		out.Buckets = metapbffi.FromReprBucketsGenerated((*metapbffi.Buckets)(unsafe.Pointer(src.buckets)))
	}
	return out
}

func NewReprGetStoreRequestGenerated(arena *runtime.Arena, src *pdpbproto.GetStoreRequest) *GetStoreRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetStoreRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetStoreRequest)))
	IntoReprGetStoreRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetStoreRequestGenerated(arena *runtime.Arena, dst *GetStoreRequest, src *pdpbproto.GetStoreRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.store_id = C.uint64_t(src.GetStoreId())
}

func FromReprGetStoreRequestGenerated(src *GetStoreRequest) *pdpbproto.GetStoreRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetStoreRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.StoreId = uint64(src.store_id)
	return out
}

func NewReprGetStoreResponseGenerated(arena *runtime.Arena, src *pdpbproto.GetStoreResponse) *GetStoreResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetStoreResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetStoreResponse)))
	IntoReprGetStoreResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetStoreResponseGenerated(arena *runtime.Arena, dst *GetStoreResponse, src *pdpbproto.GetStoreResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetStore(); value != nil {
		dst.store = (*C.metapb_Store)(unsafe.Pointer(metapbffi.NewReprStoreGenerated(arena, value)))
	} else {
		dst.store = nil
	}
	if value := src.GetStats(); value != nil {
		dst.stats = NewReprStoreStatsGenerated(arena, value)
	} else {
		dst.stats = nil
	}
}

func FromReprGetStoreResponseGenerated(src *GetStoreResponse) *pdpbproto.GetStoreResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetStoreResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.store != nil {
		out.Store = metapbffi.FromReprStoreGenerated((*metapbffi.Store)(unsafe.Pointer(src.store)))
	}
	if src.stats != nil {
		out.Stats = FromReprStoreStatsGenerated(src.stats)
	}
	return out
}

func NewReprGlobalConfigItemGenerated(arena *runtime.Arena, src *pdpbproto.GlobalConfigItem) *GlobalConfigItem {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GlobalConfigItem)(arena.AllocZero(uintptr(C.sizeof_pdpb_GlobalConfigItem)))
	IntoReprGlobalConfigItemGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGlobalConfigItemGenerated(arena *runtime.Arena, dst *GlobalConfigItem, src *pdpbproto.GlobalConfigItem) {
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
	if value := src.GetError(); value != nil {
		dst.error = NewReprErrorGenerated(arena, value)
	} else {
		dst.error = nil
	}
	dst.kind = C.int32_t(int32(src.GetKind()))
	if data, length := arena.AllocBytes(src.GetPayload()); length > 0 {
		dst.payload.data = (*C.uint8_t)(data)
		dst.payload.len = C.size_t(length)
	}
}

func FromReprGlobalConfigItemGenerated(src *GlobalConfigItem) *pdpbproto.GlobalConfigItem {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GlobalConfigItem{}
	out.Name = runtime.StringFrom(unsafe.Pointer(src.name.data), int(src.name.len))
	out.Value = runtime.StringFrom(unsafe.Pointer(src.value.data), int(src.value.len))
	if src.error != nil {
		out.Error = FromReprErrorGenerated(src.error)
	}
	out.Kind = pdpbproto.EventType(int32(src.kind))
	out.Payload = runtime.BytesFrom(unsafe.Pointer(src.payload.data), int(src.payload.len))
	return out
}

func NewReprGlobalGCBarrierInfoGenerated(arena *runtime.Arena, src *pdpbproto.GlobalGCBarrierInfo) *GlobalGCBarrierInfo {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GlobalGCBarrierInfo)(arena.AllocZero(uintptr(C.sizeof_pdpb_GlobalGCBarrierInfo)))
	IntoReprGlobalGCBarrierInfoGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGlobalGCBarrierInfoGenerated(arena *runtime.Arena, dst *GlobalGCBarrierInfo, src *pdpbproto.GlobalGCBarrierInfo) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetBarrierId()); length > 0 {
		dst.barrier_id.data = (*C.char)(data)
		dst.barrier_id.len = C.size_t(length)
	}
	dst.barrier_ts = C.uint64_t(src.GetBarrierTs())
	dst.ttl_seconds = C.int64_t(src.GetTtlSeconds())
}

func FromReprGlobalGCBarrierInfoGenerated(src *GlobalGCBarrierInfo) *pdpbproto.GlobalGCBarrierInfo {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GlobalGCBarrierInfo{}
	out.BarrierId = runtime.StringFrom(unsafe.Pointer(src.barrier_id.data), int(src.barrier_id.len))
	out.BarrierTs = uint64(src.barrier_ts)
	out.TtlSeconds = int64(src.ttl_seconds)
	return out
}

func NewReprIsBootstrappedRequestGenerated(arena *runtime.Arena, src *pdpbproto.IsBootstrappedRequest) *IsBootstrappedRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*IsBootstrappedRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_IsBootstrappedRequest)))
	IntoReprIsBootstrappedRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprIsBootstrappedRequestGenerated(arena *runtime.Arena, dst *IsBootstrappedRequest, src *pdpbproto.IsBootstrappedRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
}

func FromReprIsBootstrappedRequestGenerated(src *IsBootstrappedRequest) *pdpbproto.IsBootstrappedRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.IsBootstrappedRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	return out
}

func NewReprIsBootstrappedResponseGenerated(arena *runtime.Arena, src *pdpbproto.IsBootstrappedResponse) *IsBootstrappedResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*IsBootstrappedResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_IsBootstrappedResponse)))
	IntoReprIsBootstrappedResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprIsBootstrappedResponseGenerated(arena *runtime.Arena, dst *IsBootstrappedResponse, src *pdpbproto.IsBootstrappedResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.bootstrapped = C.bool(src.GetBootstrapped())
}

func FromReprIsBootstrappedResponseGenerated(src *IsBootstrappedResponse) *pdpbproto.IsBootstrappedResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.IsBootstrappedResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	out.Bootstrapped = bool(src.bootstrapped)
	return out
}

func NewReprIsSnapshotRecoveringRequestGenerated(arena *runtime.Arena, src *pdpbproto.IsSnapshotRecoveringRequest) *IsSnapshotRecoveringRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*IsSnapshotRecoveringRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_IsSnapshotRecoveringRequest)))
	IntoReprIsSnapshotRecoveringRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprIsSnapshotRecoveringRequestGenerated(arena *runtime.Arena, dst *IsSnapshotRecoveringRequest, src *pdpbproto.IsSnapshotRecoveringRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
}

func FromReprIsSnapshotRecoveringRequestGenerated(src *IsSnapshotRecoveringRequest) *pdpbproto.IsSnapshotRecoveringRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.IsSnapshotRecoveringRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	return out
}

func NewReprIsSnapshotRecoveringResponseGenerated(arena *runtime.Arena, src *pdpbproto.IsSnapshotRecoveringResponse) *IsSnapshotRecoveringResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*IsSnapshotRecoveringResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_IsSnapshotRecoveringResponse)))
	IntoReprIsSnapshotRecoveringResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprIsSnapshotRecoveringResponseGenerated(arena *runtime.Arena, dst *IsSnapshotRecoveringResponse, src *pdpbproto.IsSnapshotRecoveringResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.marked = C.bool(src.GetMarked())
}

func FromReprIsSnapshotRecoveringResponseGenerated(src *IsSnapshotRecoveringResponse) *pdpbproto.IsSnapshotRecoveringResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.IsSnapshotRecoveringResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	out.Marked = bool(src.marked)
	return out
}

func NewReprKeyRangeGenerated(arena *runtime.Arena, src *pdpbproto.KeyRange) *KeyRange {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*KeyRange)(arena.AllocZero(uintptr(C.sizeof_pdpb_KeyRange)))
	IntoReprKeyRangeGenerated(arena, ptr, src)
	return ptr
}

func IntoReprKeyRangeGenerated(arena *runtime.Arena, dst *KeyRange, src *pdpbproto.KeyRange) {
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

func FromReprKeyRangeGenerated(src *KeyRange) *pdpbproto.KeyRange {
	if src == nil {
		return nil
	}
	out := &pdpbproto.KeyRange{}
	out.StartKey = runtime.BytesFrom(unsafe.Pointer(src.start_key.data), int(src.start_key.len))
	out.EndKey = runtime.BytesFrom(unsafe.Pointer(src.end_key.data), int(src.end_key.len))
	return out
}

func NewReprKeyspaceScopeGenerated(arena *runtime.Arena, src *pdpbproto.KeyspaceScope) *KeyspaceScope {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*KeyspaceScope)(arena.AllocZero(uintptr(C.sizeof_pdpb_KeyspaceScope)))
	IntoReprKeyspaceScopeGenerated(arena, ptr, src)
	return ptr
}

func IntoReprKeyspaceScopeGenerated(arena *runtime.Arena, dst *KeyspaceScope, src *pdpbproto.KeyspaceScope) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.keyspace_id = C.uint32_t(src.GetKeyspaceId())
}

func FromReprKeyspaceScopeGenerated(src *KeyspaceScope) *pdpbproto.KeyspaceScope {
	if src == nil {
		return nil
	}
	out := &pdpbproto.KeyspaceScope{}
	out.KeyspaceId = uint32(src.keyspace_id)
	return out
}

func NewReprLoadGlobalConfigRequestGenerated(arena *runtime.Arena, src *pdpbproto.LoadGlobalConfigRequest) *LoadGlobalConfigRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*LoadGlobalConfigRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_LoadGlobalConfigRequest)))
	IntoReprLoadGlobalConfigRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprLoadGlobalConfigRequestGenerated(arena *runtime.Arena, dst *LoadGlobalConfigRequest, src *pdpbproto.LoadGlobalConfigRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	runtime.SetStringSlice(arena, unsafe.Pointer(&dst.names), src.GetNames())
	if data, length := arena.AllocString(src.GetConfigPath()); length > 0 {
		dst.config_path.data = (*C.char)(data)
		dst.config_path.len = C.size_t(length)
	}
}

func FromReprLoadGlobalConfigRequestGenerated(src *LoadGlobalConfigRequest) *pdpbproto.LoadGlobalConfigRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.LoadGlobalConfigRequest{}
	out.Names = runtime.CopyStringSlice(unsafe.Pointer(&src.names))
	out.ConfigPath = runtime.StringFrom(unsafe.Pointer(src.config_path.data), int(src.config_path.len))
	return out
}

func NewReprLoadGlobalConfigResponseGenerated(arena *runtime.Arena, src *pdpbproto.LoadGlobalConfigResponse) *LoadGlobalConfigResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*LoadGlobalConfigResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_LoadGlobalConfigResponse)))
	IntoReprLoadGlobalConfigResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprLoadGlobalConfigResponseGenerated(arena *runtime.Arena, dst *LoadGlobalConfigResponse, src *pdpbproto.LoadGlobalConfigResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetItems(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*GlobalConfigItem)(nil)))
		array := unsafe.Slice((**GlobalConfigItem)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprGlobalConfigItemGenerated(arena, value)
		}
		dst.items.data = (**GlobalConfigItem)(ptr)
		dst.items.len = C.size_t(len(values))
		dst.items.cap = C.size_t(len(values))
	}
	dst.revision = C.int64_t(src.GetRevision())
}

func FromReprLoadGlobalConfigResponseGenerated(src *LoadGlobalConfigResponse) *pdpbproto.LoadGlobalConfigResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.LoadGlobalConfigResponse{}
	if src.items.data != nil && src.items.len > 0 {
		length := int(src.items.len)
		ptrs := unsafe.Slice((**GlobalConfigItem)(unsafe.Pointer(src.items.data)), length)
		out.Items = make([]*pdpbproto.GlobalConfigItem, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Items = append(out.Items, FromReprGlobalConfigItemGenerated(ptr))
		}
	}
	out.Revision = int64(src.revision)
	return out
}

func NewReprMemberGenerated(arena *runtime.Arena, src *pdpbproto.Member) *Member {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Member)(arena.AllocZero(uintptr(C.sizeof_pdpb_Member)))
	IntoReprMemberGenerated(arena, ptr, src)
	return ptr
}

func IntoReprMemberGenerated(arena *runtime.Arena, dst *Member, src *pdpbproto.Member) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetName()); length > 0 {
		dst.name.data = (*C.char)(data)
		dst.name.len = C.size_t(length)
	}
	dst.member_id = C.uint64_t(src.GetMemberId())
	runtime.SetStringSlice(arena, unsafe.Pointer(&dst.peer_urls), src.GetPeerUrls())
	runtime.SetStringSlice(arena, unsafe.Pointer(&dst.client_urls), src.GetClientUrls())
	dst.leader_priority = C.int32_t(src.GetLeaderPriority())
	if data, length := arena.AllocString(src.GetDeployPath()); length > 0 {
		dst.deploy_path.data = (*C.char)(data)
		dst.deploy_path.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetBinaryVersion()); length > 0 {
		dst.binary_version.data = (*C.char)(data)
		dst.binary_version.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetGitHash()); length > 0 {
		dst.git_hash.data = (*C.char)(data)
		dst.git_hash.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetDcLocation()); length > 0 {
		dst.dc_location.data = (*C.char)(data)
		dst.dc_location.len = C.size_t(length)
	}
}

func FromReprMemberGenerated(src *Member) *pdpbproto.Member {
	if src == nil {
		return nil
	}
	out := &pdpbproto.Member{}
	out.Name = runtime.StringFrom(unsafe.Pointer(src.name.data), int(src.name.len))
	out.MemberId = uint64(src.member_id)
	out.PeerUrls = runtime.CopyStringSlice(unsafe.Pointer(&src.peer_urls))
	out.ClientUrls = runtime.CopyStringSlice(unsafe.Pointer(&src.client_urls))
	out.LeaderPriority = int32(src.leader_priority)
	out.DeployPath = runtime.StringFrom(unsafe.Pointer(src.deploy_path.data), int(src.deploy_path.len))
	out.BinaryVersion = runtime.StringFrom(unsafe.Pointer(src.binary_version.data), int(src.binary_version.len))
	out.GitHash = runtime.StringFrom(unsafe.Pointer(src.git_hash.data), int(src.git_hash.len))
	out.DcLocation = runtime.StringFrom(unsafe.Pointer(src.dc_location.data), int(src.dc_location.len))
	return out
}

func NewReprMergeGenerated(arena *runtime.Arena, src *pdpbproto.Merge) *Merge {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Merge)(arena.AllocZero(uintptr(C.sizeof_pdpb_Merge)))
	IntoReprMergeGenerated(arena, ptr, src)
	return ptr
}

func IntoReprMergeGenerated(arena *runtime.Arena, dst *Merge, src *pdpbproto.Merge) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetTarget(); value != nil {
		dst.target = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
	} else {
		dst.target = nil
	}
}

func FromReprMergeGenerated(src *Merge) *pdpbproto.Merge {
	if src == nil {
		return nil
	}
	out := &pdpbproto.Merge{}
	if src.target != nil {
		out.Target = metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(src.target)))
	}
	return out
}

func NewReprPeerReportGenerated(arena *runtime.Arena, src *pdpbproto.PeerReport) *PeerReport {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*PeerReport)(arena.AllocZero(uintptr(C.sizeof_pdpb_PeerReport)))
	IntoReprPeerReportGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPeerReportGenerated(arena *runtime.Arena, dst *PeerReport, src *pdpbproto.PeerReport) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetRaftState(); value != nil {
		dst.raft_state = (*C.raft_serverpb_RaftLocalState)(unsafe.Pointer(raft_serverpbffi.NewReprRaftLocalStateGenerated(arena, value)))
	} else {
		dst.raft_state = nil
	}
	if value := src.GetRegionState(); value != nil {
		dst.region_state = (*C.raft_serverpb_RegionLocalState)(unsafe.Pointer(raft_serverpbffi.NewReprRegionLocalStateGenerated(arena, value)))
	} else {
		dst.region_state = nil
	}
	dst.is_force_leader = C.bool(src.GetIsForceLeader())
	dst.has_commit_merge = C.bool(src.GetHasCommitMerge())
	dst.applied_index = C.uint64_t(src.GetAppliedIndex())
}

func FromReprPeerReportGenerated(src *PeerReport) *pdpbproto.PeerReport {
	if src == nil {
		return nil
	}
	out := &pdpbproto.PeerReport{}
	if src.raft_state != nil {
		out.RaftState = raft_serverpbffi.FromReprRaftLocalStateGenerated((*raft_serverpbffi.RaftLocalState)(unsafe.Pointer(src.raft_state)))
	}
	if src.region_state != nil {
		out.RegionState = raft_serverpbffi.FromReprRegionLocalStateGenerated((*raft_serverpbffi.RegionLocalState)(unsafe.Pointer(src.region_state)))
	}
	out.IsForceLeader = bool(src.is_force_leader)
	out.HasCommitMerge = bool(src.has_commit_merge)
	out.AppliedIndex = uint64(src.applied_index)
	return out
}

func NewReprPeerStatGenerated(arena *runtime.Arena, src *pdpbproto.PeerStat) *PeerStat {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*PeerStat)(arena.AllocZero(uintptr(C.sizeof_pdpb_PeerStat)))
	IntoReprPeerStatGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPeerStatGenerated(arena *runtime.Arena, dst *PeerStat, src *pdpbproto.PeerStat) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
	dst.read_keys = C.uint64_t(src.GetReadKeys())
	dst.read_bytes = C.uint64_t(src.GetReadBytes())
	if value := src.GetQueryStats(); value != nil {
		dst.query_stats = NewReprQueryStatsGenerated(arena, value)
	} else {
		dst.query_stats = nil
	}
	dst.written_keys = C.uint64_t(src.GetWrittenKeys())
	dst.written_bytes = C.uint64_t(src.GetWrittenBytes())
}

func FromReprPeerStatGenerated(src *PeerStat) *pdpbproto.PeerStat {
	if src == nil {
		return nil
	}
	out := &pdpbproto.PeerStat{}
	out.RegionId = uint64(src.region_id)
	out.ReadKeys = uint64(src.read_keys)
	out.ReadBytes = uint64(src.read_bytes)
	if src.query_stats != nil {
		out.QueryStats = FromReprQueryStatsGenerated(src.query_stats)
	}
	out.WrittenKeys = uint64(src.written_keys)
	out.WrittenBytes = uint64(src.written_bytes)
	return out
}

func NewReprPeerStatsGenerated(arena *runtime.Arena, src *pdpbproto.PeerStats) *PeerStats {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*PeerStats)(arena.AllocZero(uintptr(C.sizeof_pdpb_PeerStats)))
	IntoReprPeerStatsGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPeerStatsGenerated(arena *runtime.Arena, dst *PeerStats, src *pdpbproto.PeerStats) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetPeer(); value != nil {
		dst.peer = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
	} else {
		dst.peer = nil
	}
	dst.down_seconds = C.uint64_t(src.GetDownSeconds())
}

func FromReprPeerStatsGenerated(src *PeerStats) *pdpbproto.PeerStats {
	if src == nil {
		return nil
	}
	out := &pdpbproto.PeerStats{}
	if src.peer != nil {
		out.Peer = metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(src.peer)))
	}
	out.DownSeconds = uint64(src.down_seconds)
	return out
}

func NewReprPeersGenerated(arena *runtime.Arena, src *pdpbproto.Peers) *Peers {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Peers)(arena.AllocZero(uintptr(C.sizeof_pdpb_Peers)))
	IntoReprPeersGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPeersGenerated(arena *runtime.Arena, dst *Peers, src *pdpbproto.Peers) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetPeers(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.metapb_Peer)(nil)))
		array := unsafe.Slice((**C.metapb_Peer)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
		}
		dst.peers.data = (**C.metapb_Peer)(ptr)
		dst.peers.len = C.size_t(len(values))
		dst.peers.cap = C.size_t(len(values))
	}
}

func FromReprPeersGenerated(src *Peers) *pdpbproto.Peers {
	if src == nil {
		return nil
	}
	out := &pdpbproto.Peers{}
	if src.peers.data != nil && src.peers.len > 0 {
		length := int(src.peers.len)
		ptrs := unsafe.Slice((**C.metapb_Peer)(unsafe.Pointer(src.peers.data)), length)
		out.Peers = make([]*metapbproto.Peer, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Peers = append(out.Peers, metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(ptr))))
		}
	}
	return out
}

func NewReprPeersStatsGenerated(arena *runtime.Arena, src *pdpbproto.PeersStats) *PeersStats {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*PeersStats)(arena.AllocZero(uintptr(C.sizeof_pdpb_PeersStats)))
	IntoReprPeersStatsGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPeersStatsGenerated(arena *runtime.Arena, dst *PeersStats, src *pdpbproto.PeersStats) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetPeers(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*PeerStats)(nil)))
		array := unsafe.Slice((**PeerStats)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprPeerStatsGenerated(arena, value)
		}
		dst.peers.data = (**PeerStats)(ptr)
		dst.peers.len = C.size_t(len(values))
		dst.peers.cap = C.size_t(len(values))
	}
}

func FromReprPeersStatsGenerated(src *PeersStats) *pdpbproto.PeersStats {
	if src == nil {
		return nil
	}
	out := &pdpbproto.PeersStats{}
	if src.peers.data != nil && src.peers.len > 0 {
		length := int(src.peers.len)
		ptrs := unsafe.Slice((**PeerStats)(unsafe.Pointer(src.peers.data)), length)
		out.Peers = make([]*pdpbproto.PeerStats, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Peers = append(out.Peers, FromReprPeerStatsGenerated(ptr))
		}
	}
	return out
}

func NewReprPutClusterConfigRequestGenerated(arena *runtime.Arena, src *pdpbproto.PutClusterConfigRequest) *PutClusterConfigRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*PutClusterConfigRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_PutClusterConfigRequest)))
	IntoReprPutClusterConfigRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPutClusterConfigRequestGenerated(arena *runtime.Arena, dst *PutClusterConfigRequest, src *pdpbproto.PutClusterConfigRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetCluster(); value != nil {
		dst.cluster = (*C.metapb_Cluster)(unsafe.Pointer(metapbffi.NewReprClusterGenerated(arena, value)))
	} else {
		dst.cluster = nil
	}
}

func FromReprPutClusterConfigRequestGenerated(src *PutClusterConfigRequest) *pdpbproto.PutClusterConfigRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.PutClusterConfigRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	if src.cluster != nil {
		out.Cluster = metapbffi.FromReprClusterGenerated((*metapbffi.Cluster)(unsafe.Pointer(src.cluster)))
	}
	return out
}

func NewReprPutClusterConfigResponseGenerated(arena *runtime.Arena, src *pdpbproto.PutClusterConfigResponse) *PutClusterConfigResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*PutClusterConfigResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_PutClusterConfigResponse)))
	IntoReprPutClusterConfigResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPutClusterConfigResponseGenerated(arena *runtime.Arena, dst *PutClusterConfigResponse, src *pdpbproto.PutClusterConfigResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
}

func FromReprPutClusterConfigResponseGenerated(src *PutClusterConfigResponse) *pdpbproto.PutClusterConfigResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.PutClusterConfigResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	return out
}

func NewReprPutStoreRequestGenerated(arena *runtime.Arena, src *pdpbproto.PutStoreRequest) *PutStoreRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*PutStoreRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_PutStoreRequest)))
	IntoReprPutStoreRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPutStoreRequestGenerated(arena *runtime.Arena, dst *PutStoreRequest, src *pdpbproto.PutStoreRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetStore(); value != nil {
		dst.store = (*C.metapb_Store)(unsafe.Pointer(metapbffi.NewReprStoreGenerated(arena, value)))
	} else {
		dst.store = nil
	}
}

func FromReprPutStoreRequestGenerated(src *PutStoreRequest) *pdpbproto.PutStoreRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.PutStoreRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	if src.store != nil {
		out.Store = metapbffi.FromReprStoreGenerated((*metapbffi.Store)(unsafe.Pointer(src.store)))
	}
	return out
}

func NewReprPutStoreResponseGenerated(arena *runtime.Arena, src *pdpbproto.PutStoreResponse) *PutStoreResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*PutStoreResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_PutStoreResponse)))
	IntoReprPutStoreResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPutStoreResponseGenerated(arena *runtime.Arena, dst *PutStoreResponse, src *pdpbproto.PutStoreResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetReplicationStatus(); value != nil {
		dst.replication_status = (*C.replication_modepb_ReplicationStatus)(unsafe.Pointer(replication_modepbffi.NewReprReplicationStatusGenerated(arena, value)))
	} else {
		dst.replication_status = nil
	}
}

func FromReprPutStoreResponseGenerated(src *PutStoreResponse) *pdpbproto.PutStoreResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.PutStoreResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.replication_status != nil {
		out.ReplicationStatus = replication_modepbffi.FromReprReplicationStatusGenerated((*replication_modepbffi.ReplicationStatus)(unsafe.Pointer(src.replication_status)))
	}
	return out
}

func NewReprQueryRegionRequestGenerated(arena *runtime.Arena, src *pdpbproto.QueryRegionRequest) *QueryRegionRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*QueryRegionRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_QueryRegionRequest)))
	IntoReprQueryRegionRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprQueryRegionRequestGenerated(arena *runtime.Arena, dst *QueryRegionRequest, src *pdpbproto.QueryRegionRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.need_buckets = C.bool(src.GetNeedBuckets())
	if values := src.GetIds(); len(values) > 0 {
		ptr := arena.AllocZero(uintptr(len(values)) * unsafe.Sizeof(C.uint64_t(0)))
		array := unsafe.Slice((*C.uint64_t)(ptr), len(values))
		for i, value := range values {
			array[i] = C.uint64_t(value)
		}
		dst.ids.data = (*C.uint64_t)(ptr)
		dst.ids.len = C.size_t(len(values))
		dst.ids.cap = C.size_t(len(values))
	}
	runtime.SetBytesSlice(arena, unsafe.Pointer(&dst.keys), src.GetKeys())
	runtime.SetBytesSlice(arena, unsafe.Pointer(&dst.prev_keys), src.GetPrevKeys())
}

func FromReprQueryRegionRequestGenerated(src *QueryRegionRequest) *pdpbproto.QueryRegionRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.QueryRegionRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.NeedBuckets = bool(src.need_buckets)
	if src.ids.data != nil && src.ids.len > 0 {
		length := int(src.ids.len)
		values := unsafe.Slice((*C.uint64_t)(unsafe.Pointer(src.ids.data)), length)
		out.Ids = make([]uint64, 0, length)
		for _, value := range values {
			out.Ids = append(out.Ids, uint64(value))
		}
	}
	out.Keys = runtime.CopyBytesSlice(unsafe.Pointer(&src.keys))
	out.PrevKeys = runtime.CopyBytesSlice(unsafe.Pointer(&src.prev_keys))
	return out
}

func NewReprQueryRegionResponseGenerated(arena *runtime.Arena, src *pdpbproto.QueryRegionResponse) *QueryRegionResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*QueryRegionResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_QueryRegionResponse)))
	IntoReprQueryRegionResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprQueryRegionResponseGenerated(arena *runtime.Arena, dst *QueryRegionResponse, src *pdpbproto.QueryRegionResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if values := src.GetKeyIdMap(); len(values) > 0 {
		ptr := arena.AllocZero(uintptr(len(values)) * unsafe.Sizeof(C.uint64_t(0)))
		array := unsafe.Slice((*C.uint64_t)(ptr), len(values))
		for i, value := range values {
			array[i] = C.uint64_t(value)
		}
		dst.key_id_map.data = (*C.uint64_t)(ptr)
		dst.key_id_map.len = C.size_t(len(values))
		dst.key_id_map.cap = C.size_t(len(values))
	}
	if values := src.GetPrevKeyIdMap(); len(values) > 0 {
		ptr := arena.AllocZero(uintptr(len(values)) * unsafe.Sizeof(C.uint64_t(0)))
		array := unsafe.Slice((*C.uint64_t)(ptr), len(values))
		for i, value := range values {
			array[i] = C.uint64_t(value)
		}
		dst.prev_key_id_map.data = (*C.uint64_t)(ptr)
		dst.prev_key_id_map.len = C.size_t(len(values))
		dst.prev_key_id_map.cap = C.size_t(len(values))
	}
	if values := src.GetRegionsById(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*QueryRegionResponse_RegionsByIdEntry)(nil)))
		array := unsafe.Slice((**QueryRegionResponse_RegionsByIdEntry)(ptr), len(values))
		idx := 0
		for key, value := range values {
			entry := (*QueryRegionResponse_RegionsByIdEntry)(arena.AllocZero(uintptr(C.sizeof_pdpb_QueryRegionResponse_RegionsByIdEntry)))
			entry.key = C.uint64_t(key)
			if value != nil {
				entry.value = NewReprRegionResponseGenerated(arena, value)
			} else {
				entry.value = nil
			}
			array[idx] = entry
			idx++
		}
		dst.regions_by_id.data = (**QueryRegionResponse_RegionsByIdEntry)(ptr)
		dst.regions_by_id.len = C.size_t(len(values))
		dst.regions_by_id.cap = C.size_t(len(values))
	}
}

func FromReprQueryRegionResponseGenerated(src *QueryRegionResponse) *pdpbproto.QueryRegionResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.QueryRegionResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.key_id_map.data != nil && src.key_id_map.len > 0 {
		length := int(src.key_id_map.len)
		values := unsafe.Slice((*C.uint64_t)(unsafe.Pointer(src.key_id_map.data)), length)
		out.KeyIdMap = make([]uint64, 0, length)
		for _, value := range values {
			out.KeyIdMap = append(out.KeyIdMap, uint64(value))
		}
	}
	if src.prev_key_id_map.data != nil && src.prev_key_id_map.len > 0 {
		length := int(src.prev_key_id_map.len)
		values := unsafe.Slice((*C.uint64_t)(unsafe.Pointer(src.prev_key_id_map.data)), length)
		out.PrevKeyIdMap = make([]uint64, 0, length)
		for _, value := range values {
			out.PrevKeyIdMap = append(out.PrevKeyIdMap, uint64(value))
		}
	}
	if src.regions_by_id.data != nil && src.regions_by_id.len > 0 {
		length := int(src.regions_by_id.len)
		ptrs := unsafe.Slice((**QueryRegionResponse_RegionsByIdEntry)(unsafe.Pointer(src.regions_by_id.data)), length)
		m := make(map[uint64]*pdpbproto.RegionResponse, length)
		for _, entry := range ptrs {
			if entry == nil {
				continue
			}
			key := uint64(entry.key)
			value := FromReprRegionResponseGenerated(entry.value)
			m[key] = value
		}
		out.RegionsById = m
	}
	return out
}

func NewReprQueryStatsGenerated(arena *runtime.Arena, src *pdpbproto.QueryStats) *QueryStats {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*QueryStats)(arena.AllocZero(uintptr(C.sizeof_pdpb_QueryStats)))
	IntoReprQueryStatsGenerated(arena, ptr, src)
	return ptr
}

func IntoReprQueryStatsGenerated(arena *runtime.Arena, dst *QueryStats, src *pdpbproto.QueryStats) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.GC = C.uint64_t(src.GetGC())
	dst.Get = C.uint64_t(src.GetGet())
	dst.Scan = C.uint64_t(src.GetScan())
	dst.Coprocessor = C.uint64_t(src.GetCoprocessor())
	dst.Delete = C.uint64_t(src.GetDelete())
	dst.DeleteRange = C.uint64_t(src.GetDeleteRange())
	dst.Put = C.uint64_t(src.GetPut())
	dst.Prewrite = C.uint64_t(src.GetPrewrite())
	dst.AcquirePessimisticLock = C.uint64_t(src.GetAcquirePessimisticLock())
	dst.Commit = C.uint64_t(src.GetCommit())
	dst.Rollback = C.uint64_t(src.GetRollback())
}

func FromReprQueryStatsGenerated(src *QueryStats) *pdpbproto.QueryStats {
	if src == nil {
		return nil
	}
	out := &pdpbproto.QueryStats{}
	out.GC = uint64(src.GC)
	out.Get = uint64(src.Get)
	out.Scan = uint64(src.Scan)
	out.Coprocessor = uint64(src.Coprocessor)
	out.Delete = uint64(src.Delete)
	out.DeleteRange = uint64(src.DeleteRange)
	out.Put = uint64(src.Put)
	out.Prewrite = uint64(src.Prewrite)
	out.AcquirePessimisticLock = uint64(src.AcquirePessimisticLock)
	out.Commit = uint64(src.Commit)
	out.Rollback = uint64(src.Rollback)
	return out
}

func NewReprRecordPairGenerated(arena *runtime.Arena, src *pdpbproto.RecordPair) *RecordPair {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RecordPair)(arena.AllocZero(uintptr(C.sizeof_pdpb_RecordPair)))
	IntoReprRecordPairGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRecordPairGenerated(arena *runtime.Arena, dst *RecordPair, src *pdpbproto.RecordPair) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetKey()); length > 0 {
		dst.key.data = (*C.char)(data)
		dst.key.len = C.size_t(length)
	}
	dst.value = C.uint64_t(src.GetValue())
}

func FromReprRecordPairGenerated(src *RecordPair) *pdpbproto.RecordPair {
	if src == nil {
		return nil
	}
	out := &pdpbproto.RecordPair{}
	out.Key = runtime.StringFrom(unsafe.Pointer(src.key.data), int(src.key.len))
	out.Value = uint64(src.value)
	return out
}

func NewReprRecoveryPlanGenerated(arena *runtime.Arena, src *pdpbproto.RecoveryPlan) *RecoveryPlan {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RecoveryPlan)(arena.AllocZero(uintptr(C.sizeof_pdpb_RecoveryPlan)))
	IntoReprRecoveryPlanGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRecoveryPlanGenerated(arena *runtime.Arena, dst *RecoveryPlan, src *pdpbproto.RecoveryPlan) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetCreates(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.metapb_Region)(nil)))
		array := unsafe.Slice((**C.metapb_Region)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
		}
		dst.creates.data = (**C.metapb_Region)(ptr)
		dst.creates.len = C.size_t(len(values))
		dst.creates.cap = C.size_t(len(values))
	}
	if values := src.GetUpdates(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.metapb_Region)(nil)))
		array := unsafe.Slice((**C.metapb_Region)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
		}
		dst.updates.data = (**C.metapb_Region)(ptr)
		dst.updates.len = C.size_t(len(values))
		dst.updates.cap = C.size_t(len(values))
	}
	if values := src.GetTombstones(); len(values) > 0 {
		ptr := arena.AllocZero(uintptr(len(values)) * unsafe.Sizeof(C.uint64_t(0)))
		array := unsafe.Slice((*C.uint64_t)(ptr), len(values))
		for i, value := range values {
			array[i] = C.uint64_t(value)
		}
		dst.tombstones.data = (*C.uint64_t)(ptr)
		dst.tombstones.len = C.size_t(len(values))
		dst.tombstones.cap = C.size_t(len(values))
	}
	if values := src.GetDemotes(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*DemoteFailedVoters)(nil)))
		array := unsafe.Slice((**DemoteFailedVoters)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprDemoteFailedVotersGenerated(arena, value)
		}
		dst.demotes.data = (**DemoteFailedVoters)(ptr)
		dst.demotes.len = C.size_t(len(values))
		dst.demotes.cap = C.size_t(len(values))
	}
	if value := src.GetForceLeader(); value != nil {
		dst.force_leader = NewReprForceLeaderGenerated(arena, value)
	} else {
		dst.force_leader = nil
	}
	dst.step = C.uint64_t(src.GetStep())
}

func FromReprRecoveryPlanGenerated(src *RecoveryPlan) *pdpbproto.RecoveryPlan {
	if src == nil {
		return nil
	}
	out := &pdpbproto.RecoveryPlan{}
	if src.creates.data != nil && src.creates.len > 0 {
		length := int(src.creates.len)
		ptrs := unsafe.Slice((**C.metapb_Region)(unsafe.Pointer(src.creates.data)), length)
		out.Creates = make([]*metapbproto.Region, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Creates = append(out.Creates, metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(ptr))))
		}
	}
	if src.updates.data != nil && src.updates.len > 0 {
		length := int(src.updates.len)
		ptrs := unsafe.Slice((**C.metapb_Region)(unsafe.Pointer(src.updates.data)), length)
		out.Updates = make([]*metapbproto.Region, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Updates = append(out.Updates, metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(ptr))))
		}
	}
	if src.tombstones.data != nil && src.tombstones.len > 0 {
		length := int(src.tombstones.len)
		values := unsafe.Slice((*C.uint64_t)(unsafe.Pointer(src.tombstones.data)), length)
		out.Tombstones = make([]uint64, 0, length)
		for _, value := range values {
			out.Tombstones = append(out.Tombstones, uint64(value))
		}
	}
	if src.demotes.data != nil && src.demotes.len > 0 {
		length := int(src.demotes.len)
		ptrs := unsafe.Slice((**DemoteFailedVoters)(unsafe.Pointer(src.demotes.data)), length)
		out.Demotes = make([]*pdpbproto.DemoteFailedVoters, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Demotes = append(out.Demotes, FromReprDemoteFailedVotersGenerated(ptr))
		}
	}
	if src.force_leader != nil {
		out.ForceLeader = FromReprForceLeaderGenerated(src.force_leader)
	}
	out.Step = uint64(src.step)
	return out
}

func NewReprRegionGenerated(arena *runtime.Arena, src *pdpbproto.Region) *Region {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Region)(arena.AllocZero(uintptr(C.sizeof_pdpb_Region)))
	IntoReprRegionGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionGenerated(arena *runtime.Arena, dst *Region, src *pdpbproto.Region) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetRegion(); value != nil {
		dst.region = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
	} else {
		dst.region = nil
	}
	if value := src.GetLeader(); value != nil {
		dst.leader = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
	} else {
		dst.leader = nil
	}
	if values := src.GetDownPeers(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*PeerStats)(nil)))
		array := unsafe.Slice((**PeerStats)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprPeerStatsGenerated(arena, value)
		}
		dst.down_peers.data = (**PeerStats)(ptr)
		dst.down_peers.len = C.size_t(len(values))
		dst.down_peers.cap = C.size_t(len(values))
	}
	if values := src.GetPendingPeers(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.metapb_Peer)(nil)))
		array := unsafe.Slice((**C.metapb_Peer)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
		}
		dst.pending_peers.data = (**C.metapb_Peer)(ptr)
		dst.pending_peers.len = C.size_t(len(values))
		dst.pending_peers.cap = C.size_t(len(values))
	}
	if value := src.GetBuckets(); value != nil {
		dst.buckets = (*C.metapb_Buckets)(unsafe.Pointer(metapbffi.NewReprBucketsGenerated(arena, value)))
	} else {
		dst.buckets = nil
	}
}

func FromReprRegionGenerated(src *Region) *pdpbproto.Region {
	if src == nil {
		return nil
	}
	out := &pdpbproto.Region{}
	if src.region != nil {
		out.Region = metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(src.region)))
	}
	if src.leader != nil {
		out.Leader = metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(src.leader)))
	}
	if src.down_peers.data != nil && src.down_peers.len > 0 {
		length := int(src.down_peers.len)
		ptrs := unsafe.Slice((**PeerStats)(unsafe.Pointer(src.down_peers.data)), length)
		out.DownPeers = make([]*pdpbproto.PeerStats, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.DownPeers = append(out.DownPeers, FromReprPeerStatsGenerated(ptr))
		}
	}
	if src.pending_peers.data != nil && src.pending_peers.len > 0 {
		length := int(src.pending_peers.len)
		ptrs := unsafe.Slice((**C.metapb_Peer)(unsafe.Pointer(src.pending_peers.data)), length)
		out.PendingPeers = make([]*metapbproto.Peer, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.PendingPeers = append(out.PendingPeers, metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(ptr))))
		}
	}
	if src.buckets != nil {
		out.Buckets = metapbffi.FromReprBucketsGenerated((*metapbffi.Buckets)(unsafe.Pointer(src.buckets)))
	}
	return out
}

func NewReprRegionHeartbeatRequestGenerated(arena *runtime.Arena, src *pdpbproto.RegionHeartbeatRequest) *RegionHeartbeatRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RegionHeartbeatRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_RegionHeartbeatRequest)))
	IntoReprRegionHeartbeatRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionHeartbeatRequestGenerated(arena *runtime.Arena, dst *RegionHeartbeatRequest, src *pdpbproto.RegionHeartbeatRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetRegion(); value != nil {
		dst.region = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
	} else {
		dst.region = nil
	}
	if value := src.GetLeader(); value != nil {
		dst.leader = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
	} else {
		dst.leader = nil
	}
	if values := src.GetDownPeers(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*PeerStats)(nil)))
		array := unsafe.Slice((**PeerStats)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprPeerStatsGenerated(arena, value)
		}
		dst.down_peers.data = (**PeerStats)(ptr)
		dst.down_peers.len = C.size_t(len(values))
		dst.down_peers.cap = C.size_t(len(values))
	}
	if values := src.GetPendingPeers(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.metapb_Peer)(nil)))
		array := unsafe.Slice((**C.metapb_Peer)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
		}
		dst.pending_peers.data = (**C.metapb_Peer)(ptr)
		dst.pending_peers.len = C.size_t(len(values))
		dst.pending_peers.cap = C.size_t(len(values))
	}
	dst.bytes_written = C.uint64_t(src.GetBytesWritten())
	dst.bytes_read = C.uint64_t(src.GetBytesRead())
	dst.keys_written = C.uint64_t(src.GetKeysWritten())
	dst.keys_read = C.uint64_t(src.GetKeysRead())
	dst.approximate_size = C.uint64_t(src.GetApproximateSize())
	if value := src.GetInterval(); value != nil {
		dst.interval = NewReprTimeIntervalGenerated(arena, value)
	} else {
		dst.interval = nil
	}
	dst.approximate_keys = C.uint64_t(src.GetApproximateKeys())
	dst.term = C.uint64_t(src.GetTerm())
	if value := src.GetReplicationStatus(); value != nil {
		dst.replication_status = (*C.replication_modepb_RegionReplicationStatus)(unsafe.Pointer(replication_modepbffi.NewReprRegionReplicationStatusGenerated(arena, value)))
	} else {
		dst.replication_status = nil
	}
	if value := src.GetQueryStats(); value != nil {
		dst.query_stats = NewReprQueryStatsGenerated(arena, value)
	} else {
		dst.query_stats = nil
	}
	dst.cpu_usage = C.uint64_t(src.GetCpuUsage())
	dst.approximate_kv_size = C.uint64_t(src.GetApproximateKvSize())
	dst.approximate_columnar_kv_size = C.uint64_t(src.GetApproximateColumnarKvSize())
}

func FromReprRegionHeartbeatRequestGenerated(src *RegionHeartbeatRequest) *pdpbproto.RegionHeartbeatRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.RegionHeartbeatRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	if src.region != nil {
		out.Region = metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(src.region)))
	}
	if src.leader != nil {
		out.Leader = metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(src.leader)))
	}
	if src.down_peers.data != nil && src.down_peers.len > 0 {
		length := int(src.down_peers.len)
		ptrs := unsafe.Slice((**PeerStats)(unsafe.Pointer(src.down_peers.data)), length)
		out.DownPeers = make([]*pdpbproto.PeerStats, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.DownPeers = append(out.DownPeers, FromReprPeerStatsGenerated(ptr))
		}
	}
	if src.pending_peers.data != nil && src.pending_peers.len > 0 {
		length := int(src.pending_peers.len)
		ptrs := unsafe.Slice((**C.metapb_Peer)(unsafe.Pointer(src.pending_peers.data)), length)
		out.PendingPeers = make([]*metapbproto.Peer, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.PendingPeers = append(out.PendingPeers, metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(ptr))))
		}
	}
	out.BytesWritten = uint64(src.bytes_written)
	out.BytesRead = uint64(src.bytes_read)
	out.KeysWritten = uint64(src.keys_written)
	out.KeysRead = uint64(src.keys_read)
	out.ApproximateSize = uint64(src.approximate_size)
	if src.interval != nil {
		out.Interval = FromReprTimeIntervalGenerated(src.interval)
	}
	out.ApproximateKeys = uint64(src.approximate_keys)
	out.Term = uint64(src.term)
	if src.replication_status != nil {
		out.ReplicationStatus = replication_modepbffi.FromReprRegionReplicationStatusGenerated((*replication_modepbffi.RegionReplicationStatus)(unsafe.Pointer(src.replication_status)))
	}
	if src.query_stats != nil {
		out.QueryStats = FromReprQueryStatsGenerated(src.query_stats)
	}
	out.CpuUsage = uint64(src.cpu_usage)
	out.ApproximateKvSize = uint64(src.approximate_kv_size)
	out.ApproximateColumnarKvSize = uint64(src.approximate_columnar_kv_size)
	return out
}

func NewReprRegionHeartbeatResponseGenerated(arena *runtime.Arena, src *pdpbproto.RegionHeartbeatResponse) *RegionHeartbeatResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RegionHeartbeatResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_RegionHeartbeatResponse)))
	IntoReprRegionHeartbeatResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionHeartbeatResponseGenerated(arena *runtime.Arena, dst *RegionHeartbeatResponse, src *pdpbproto.RegionHeartbeatResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetChangePeer(); value != nil {
		dst.change_peer = NewReprChangePeerGenerated(arena, value)
	} else {
		dst.change_peer = nil
	}
	if value := src.GetTransferLeader(); value != nil {
		dst.transfer_leader = NewReprTransferLeaderGenerated(arena, value)
	} else {
		dst.transfer_leader = nil
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
	if value := src.GetRegionEpoch(); value != nil {
		dst.region_epoch = (*C.metapb_RegionEpoch)(unsafe.Pointer(metapbffi.NewReprRegionEpochGenerated(arena, value)))
	} else {
		dst.region_epoch = nil
	}
	if value := src.GetTargetPeer(); value != nil {
		dst.target_peer = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
	} else {
		dst.target_peer = nil
	}
	if value := src.GetMerge(); value != nil {
		dst.merge = NewReprMergeGenerated(arena, value)
	} else {
		dst.merge = nil
	}
	if value := src.GetSplitRegion(); value != nil {
		dst.split_region = NewReprSplitRegionGenerated(arena, value)
	} else {
		dst.split_region = nil
	}
	if value := src.GetChangePeerV2(); value != nil {
		dst.change_peer_v2 = NewReprChangePeerV2Generated(arena, value)
	} else {
		dst.change_peer_v2 = nil
	}
	if value := src.GetSwitchWitnesses(); value != nil {
		dst.switch_witnesses = NewReprBatchSwitchWitnessGenerated(arena, value)
	} else {
		dst.switch_witnesses = nil
	}
}

func FromReprRegionHeartbeatResponseGenerated(src *RegionHeartbeatResponse) *pdpbproto.RegionHeartbeatResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.RegionHeartbeatResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.change_peer != nil {
		out.ChangePeer = FromReprChangePeerGenerated(src.change_peer)
	}
	if src.transfer_leader != nil {
		out.TransferLeader = FromReprTransferLeaderGenerated(src.transfer_leader)
	}
	out.RegionId = uint64(src.region_id)
	if src.region_epoch != nil {
		out.RegionEpoch = metapbffi.FromReprRegionEpochGenerated((*metapbffi.RegionEpoch)(unsafe.Pointer(src.region_epoch)))
	}
	if src.target_peer != nil {
		out.TargetPeer = metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(src.target_peer)))
	}
	if src.merge != nil {
		out.Merge = FromReprMergeGenerated(src.merge)
	}
	if src.split_region != nil {
		out.SplitRegion = FromReprSplitRegionGenerated(src.split_region)
	}
	if src.change_peer_v2 != nil {
		out.ChangePeerV2 = FromReprChangePeerV2Generated(src.change_peer_v2)
	}
	if src.switch_witnesses != nil {
		out.SwitchWitnesses = FromReprBatchSwitchWitnessGenerated(src.switch_witnesses)
	}
	return out
}

func NewReprRegionResponseGenerated(arena *runtime.Arena, src *pdpbproto.RegionResponse) *RegionResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RegionResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_RegionResponse)))
	IntoReprRegionResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionResponseGenerated(arena *runtime.Arena, dst *RegionResponse, src *pdpbproto.RegionResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetRegion(); value != nil {
		dst.region = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
	} else {
		dst.region = nil
	}
	if value := src.GetLeader(); value != nil {
		dst.leader = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
	} else {
		dst.leader = nil
	}
	if values := src.GetDownPeers(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*PeerStats)(nil)))
		array := unsafe.Slice((**PeerStats)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprPeerStatsGenerated(arena, value)
		}
		dst.down_peers.data = (**PeerStats)(ptr)
		dst.down_peers.len = C.size_t(len(values))
		dst.down_peers.cap = C.size_t(len(values))
	}
	if values := src.GetPendingPeers(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.metapb_Peer)(nil)))
		array := unsafe.Slice((**C.metapb_Peer)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
		}
		dst.pending_peers.data = (**C.metapb_Peer)(ptr)
		dst.pending_peers.len = C.size_t(len(values))
		dst.pending_peers.cap = C.size_t(len(values))
	}
	if value := src.GetBuckets(); value != nil {
		dst.buckets = (*C.metapb_Buckets)(unsafe.Pointer(metapbffi.NewReprBucketsGenerated(arena, value)))
	} else {
		dst.buckets = nil
	}
}

func FromReprRegionResponseGenerated(src *RegionResponse) *pdpbproto.RegionResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.RegionResponse{}
	if src.region != nil {
		out.Region = metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(src.region)))
	}
	if src.leader != nil {
		out.Leader = metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(src.leader)))
	}
	if src.down_peers.data != nil && src.down_peers.len > 0 {
		length := int(src.down_peers.len)
		ptrs := unsafe.Slice((**PeerStats)(unsafe.Pointer(src.down_peers.data)), length)
		out.DownPeers = make([]*pdpbproto.PeerStats, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.DownPeers = append(out.DownPeers, FromReprPeerStatsGenerated(ptr))
		}
	}
	if src.pending_peers.data != nil && src.pending_peers.len > 0 {
		length := int(src.pending_peers.len)
		ptrs := unsafe.Slice((**C.metapb_Peer)(unsafe.Pointer(src.pending_peers.data)), length)
		out.PendingPeers = make([]*metapbproto.Peer, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.PendingPeers = append(out.PendingPeers, metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(ptr))))
		}
	}
	if src.buckets != nil {
		out.Buckets = metapbffi.FromReprBucketsGenerated((*metapbffi.Buckets)(unsafe.Pointer(src.buckets)))
	}
	return out
}

func NewReprRegionStatGenerated(arena *runtime.Arena, src *pdpbproto.RegionStat) *RegionStat {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RegionStat)(arena.AllocZero(uintptr(C.sizeof_pdpb_RegionStat)))
	IntoReprRegionStatGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionStatGenerated(arena *runtime.Arena, dst *RegionStat, src *pdpbproto.RegionStat) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.bytes_written = C.uint64_t(src.GetBytesWritten())
	dst.bytes_read = C.uint64_t(src.GetBytesRead())
	dst.keys_written = C.uint64_t(src.GetKeysWritten())
	dst.keys_read = C.uint64_t(src.GetKeysRead())
}

func FromReprRegionStatGenerated(src *RegionStat) *pdpbproto.RegionStat {
	if src == nil {
		return nil
	}
	out := &pdpbproto.RegionStat{}
	out.BytesWritten = uint64(src.bytes_written)
	out.BytesRead = uint64(src.bytes_read)
	out.KeysWritten = uint64(src.keys_written)
	out.KeysRead = uint64(src.keys_read)
	return out
}

func NewReprReportBatchSplitRequestGenerated(arena *runtime.Arena, src *pdpbproto.ReportBatchSplitRequest) *ReportBatchSplitRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ReportBatchSplitRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_ReportBatchSplitRequest)))
	IntoReprReportBatchSplitRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprReportBatchSplitRequestGenerated(arena *runtime.Arena, dst *ReportBatchSplitRequest, src *pdpbproto.ReportBatchSplitRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if values := src.GetRegions(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.metapb_Region)(nil)))
		array := unsafe.Slice((**C.metapb_Region)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
		}
		dst.regions.data = (**C.metapb_Region)(ptr)
		dst.regions.len = C.size_t(len(values))
		dst.regions.cap = C.size_t(len(values))
	}
}

func FromReprReportBatchSplitRequestGenerated(src *ReportBatchSplitRequest) *pdpbproto.ReportBatchSplitRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.ReportBatchSplitRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	if src.regions.data != nil && src.regions.len > 0 {
		length := int(src.regions.len)
		ptrs := unsafe.Slice((**C.metapb_Region)(unsafe.Pointer(src.regions.data)), length)
		out.Regions = make([]*metapbproto.Region, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Regions = append(out.Regions, metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(ptr))))
		}
	}
	return out
}

func NewReprReportBatchSplitResponseGenerated(arena *runtime.Arena, src *pdpbproto.ReportBatchSplitResponse) *ReportBatchSplitResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ReportBatchSplitResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_ReportBatchSplitResponse)))
	IntoReprReportBatchSplitResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprReportBatchSplitResponseGenerated(arena *runtime.Arena, dst *ReportBatchSplitResponse, src *pdpbproto.ReportBatchSplitResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
}

func FromReprReportBatchSplitResponseGenerated(src *ReportBatchSplitResponse) *pdpbproto.ReportBatchSplitResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.ReportBatchSplitResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	return out
}

func NewReprReportBucketsRequestGenerated(arena *runtime.Arena, src *pdpbproto.ReportBucketsRequest) *ReportBucketsRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ReportBucketsRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_ReportBucketsRequest)))
	IntoReprReportBucketsRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprReportBucketsRequestGenerated(arena *runtime.Arena, dst *ReportBucketsRequest, src *pdpbproto.ReportBucketsRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetRegionEpoch(); value != nil {
		dst.region_epoch = (*C.metapb_RegionEpoch)(unsafe.Pointer(metapbffi.NewReprRegionEpochGenerated(arena, value)))
	} else {
		dst.region_epoch = nil
	}
	if value := src.GetBuckets(); value != nil {
		dst.buckets = (*C.metapb_Buckets)(unsafe.Pointer(metapbffi.NewReprBucketsGenerated(arena, value)))
	} else {
		dst.buckets = nil
	}
}

func FromReprReportBucketsRequestGenerated(src *ReportBucketsRequest) *pdpbproto.ReportBucketsRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.ReportBucketsRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	if src.region_epoch != nil {
		out.RegionEpoch = metapbffi.FromReprRegionEpochGenerated((*metapbffi.RegionEpoch)(unsafe.Pointer(src.region_epoch)))
	}
	if src.buckets != nil {
		out.Buckets = metapbffi.FromReprBucketsGenerated((*metapbffi.Buckets)(unsafe.Pointer(src.buckets)))
	}
	return out
}

func NewReprReportBucketsResponseGenerated(arena *runtime.Arena, src *pdpbproto.ReportBucketsResponse) *ReportBucketsResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ReportBucketsResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_ReportBucketsResponse)))
	IntoReprReportBucketsResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprReportBucketsResponseGenerated(arena *runtime.Arena, dst *ReportBucketsResponse, src *pdpbproto.ReportBucketsResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
}

func FromReprReportBucketsResponseGenerated(src *ReportBucketsResponse) *pdpbproto.ReportBucketsResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.ReportBucketsResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	return out
}

func NewReprReportMinResolvedTsRequestGenerated(arena *runtime.Arena, src *pdpbproto.ReportMinResolvedTsRequest) *ReportMinResolvedTsRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ReportMinResolvedTsRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_ReportMinResolvedTsRequest)))
	IntoReprReportMinResolvedTsRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprReportMinResolvedTsRequestGenerated(arena *runtime.Arena, dst *ReportMinResolvedTsRequest, src *pdpbproto.ReportMinResolvedTsRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.store_id = C.uint64_t(src.GetStoreId())
	dst.min_resolved_ts = C.uint64_t(src.GetMinResolvedTs())
}

func FromReprReportMinResolvedTsRequestGenerated(src *ReportMinResolvedTsRequest) *pdpbproto.ReportMinResolvedTsRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.ReportMinResolvedTsRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.StoreId = uint64(src.store_id)
	out.MinResolvedTs = uint64(src.min_resolved_ts)
	return out
}

func NewReprReportMinResolvedTsResponseGenerated(arena *runtime.Arena, src *pdpbproto.ReportMinResolvedTsResponse) *ReportMinResolvedTsResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ReportMinResolvedTsResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_ReportMinResolvedTsResponse)))
	IntoReprReportMinResolvedTsResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprReportMinResolvedTsResponseGenerated(arena *runtime.Arena, dst *ReportMinResolvedTsResponse, src *pdpbproto.ReportMinResolvedTsResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
}

func FromReprReportMinResolvedTsResponseGenerated(src *ReportMinResolvedTsResponse) *pdpbproto.ReportMinResolvedTsResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.ReportMinResolvedTsResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	return out
}

func NewReprReportSplitRequestGenerated(arena *runtime.Arena, src *pdpbproto.ReportSplitRequest) *ReportSplitRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ReportSplitRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_ReportSplitRequest)))
	IntoReprReportSplitRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprReportSplitRequestGenerated(arena *runtime.Arena, dst *ReportSplitRequest, src *pdpbproto.ReportSplitRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetLeft(); value != nil {
		dst.left = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
	} else {
		dst.left = nil
	}
	if value := src.GetRight(); value != nil {
		dst.right = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
	} else {
		dst.right = nil
	}
}

func FromReprReportSplitRequestGenerated(src *ReportSplitRequest) *pdpbproto.ReportSplitRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.ReportSplitRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	if src.left != nil {
		out.Left = metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(src.left)))
	}
	if src.right != nil {
		out.Right = metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(src.right)))
	}
	return out
}

func NewReprReportSplitResponseGenerated(arena *runtime.Arena, src *pdpbproto.ReportSplitResponse) *ReportSplitResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ReportSplitResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_ReportSplitResponse)))
	IntoReprReportSplitResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprReportSplitResponseGenerated(arena *runtime.Arena, dst *ReportSplitResponse, src *pdpbproto.ReportSplitResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
}

func FromReprReportSplitResponseGenerated(src *ReportSplitResponse) *pdpbproto.ReportSplitResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.ReportSplitResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	return out
}

func NewReprRequestHeaderGenerated(arena *runtime.Arena, src *pdpbproto.RequestHeader) *RequestHeader {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RequestHeader)(arena.AllocZero(uintptr(C.sizeof_pdpb_RequestHeader)))
	IntoReprRequestHeaderGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRequestHeaderGenerated(arena *runtime.Arena, dst *RequestHeader, src *pdpbproto.RequestHeader) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.cluster_id = C.uint64_t(src.GetClusterId())
	dst.sender_id = C.uint64_t(src.GetSenderId())
	if data, length := arena.AllocString(src.GetCallerId()); length > 0 {
		dst.caller_id.data = (*C.char)(data)
		dst.caller_id.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetCallerComponent()); length > 0 {
		dst.caller_component.data = (*C.char)(data)
		dst.caller_component.len = C.size_t(length)
	}
}

func FromReprRequestHeaderGenerated(src *RequestHeader) *pdpbproto.RequestHeader {
	if src == nil {
		return nil
	}
	out := &pdpbproto.RequestHeader{}
	out.ClusterId = uint64(src.cluster_id)
	out.SenderId = uint64(src.sender_id)
	out.CallerId = runtime.StringFrom(unsafe.Pointer(src.caller_id.data), int(src.caller_id.len))
	out.CallerComponent = runtime.StringFrom(unsafe.Pointer(src.caller_component.data), int(src.caller_component.len))
	return out
}

func NewReprResponseHeaderGenerated(arena *runtime.Arena, src *pdpbproto.ResponseHeader) *ResponseHeader {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ResponseHeader)(arena.AllocZero(uintptr(C.sizeof_pdpb_ResponseHeader)))
	IntoReprResponseHeaderGenerated(arena, ptr, src)
	return ptr
}

func IntoReprResponseHeaderGenerated(arena *runtime.Arena, dst *ResponseHeader, src *pdpbproto.ResponseHeader) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.cluster_id = C.uint64_t(src.GetClusterId())
	if value := src.GetError(); value != nil {
		dst.error = NewReprErrorGenerated(arena, value)
	} else {
		dst.error = nil
	}
}

func FromReprResponseHeaderGenerated(src *ResponseHeader) *pdpbproto.ResponseHeader {
	if src == nil {
		return nil
	}
	out := &pdpbproto.ResponseHeader{}
	out.ClusterId = uint64(src.cluster_id)
	if src.error != nil {
		out.Error = FromReprErrorGenerated(src.error)
	}
	return out
}

func NewReprSafePointEventGenerated(arena *runtime.Arena, src *pdpbproto.SafePointEvent) *SafePointEvent {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SafePointEvent)(arena.AllocZero(uintptr(C.sizeof_pdpb_SafePointEvent)))
	IntoReprSafePointEventGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSafePointEventGenerated(arena *runtime.Arena, dst *SafePointEvent, src *pdpbproto.SafePointEvent) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.keyspace_id = C.uint32_t(src.GetKeyspaceId())
	dst.safe_point = C.uint64_t(src.GetSafePoint())
	dst.type_field = C.int32_t(int32(src.GetType()))
}

func FromReprSafePointEventGenerated(src *SafePointEvent) *pdpbproto.SafePointEvent {
	if src == nil {
		return nil
	}
	out := &pdpbproto.SafePointEvent{}
	out.KeyspaceId = uint32(src.keyspace_id)
	out.SafePoint = uint64(src.safe_point)
	out.Type = pdpbproto.EventType(int32(src.type_field))
	return out
}

func NewReprScanRegionsRequestGenerated(arena *runtime.Arena, src *pdpbproto.ScanRegionsRequest) *ScanRegionsRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ScanRegionsRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_ScanRegionsRequest)))
	IntoReprScanRegionsRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprScanRegionsRequestGenerated(arena *runtime.Arena, dst *ScanRegionsRequest, src *pdpbproto.ScanRegionsRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if data, length := arena.AllocBytes(src.GetStartKey()); length > 0 {
		dst.start_key.data = (*C.uint8_t)(data)
		dst.start_key.len = C.size_t(length)
	}
	dst.limit = C.int32_t(src.GetLimit())
	if data, length := arena.AllocBytes(src.GetEndKey()); length > 0 {
		dst.end_key.data = (*C.uint8_t)(data)
		dst.end_key.len = C.size_t(length)
	}
}

func FromReprScanRegionsRequestGenerated(src *ScanRegionsRequest) *pdpbproto.ScanRegionsRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.ScanRegionsRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.StartKey = runtime.BytesFrom(unsafe.Pointer(src.start_key.data), int(src.start_key.len))
	out.Limit = int32(src.limit)
	out.EndKey = runtime.BytesFrom(unsafe.Pointer(src.end_key.data), int(src.end_key.len))
	return out
}

func NewReprScanRegionsResponseGenerated(arena *runtime.Arena, src *pdpbproto.ScanRegionsResponse) *ScanRegionsResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ScanRegionsResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_ScanRegionsResponse)))
	IntoReprScanRegionsResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprScanRegionsResponseGenerated(arena *runtime.Arena, dst *ScanRegionsResponse, src *pdpbproto.ScanRegionsResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if values := src.GetRegionMetas(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.metapb_Region)(nil)))
		array := unsafe.Slice((**C.metapb_Region)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
		}
		dst.region_metas.data = (**C.metapb_Region)(ptr)
		dst.region_metas.len = C.size_t(len(values))
		dst.region_metas.cap = C.size_t(len(values))
	}
	if values := src.GetLeaders(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.metapb_Peer)(nil)))
		array := unsafe.Slice((**C.metapb_Peer)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
		}
		dst.leaders.data = (**C.metapb_Peer)(ptr)
		dst.leaders.len = C.size_t(len(values))
		dst.leaders.cap = C.size_t(len(values))
	}
	if values := src.GetRegions(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*Region)(nil)))
		array := unsafe.Slice((**Region)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprRegionGenerated(arena, value)
		}
		dst.regions.data = (**Region)(ptr)
		dst.regions.len = C.size_t(len(values))
		dst.regions.cap = C.size_t(len(values))
	}
}

func FromReprScanRegionsResponseGenerated(src *ScanRegionsResponse) *pdpbproto.ScanRegionsResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.ScanRegionsResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.region_metas.data != nil && src.region_metas.len > 0 {
		length := int(src.region_metas.len)
		ptrs := unsafe.Slice((**C.metapb_Region)(unsafe.Pointer(src.region_metas.data)), length)
		out.RegionMetas = make([]*metapbproto.Region, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.RegionMetas = append(out.RegionMetas, metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(ptr))))
		}
	}
	if src.leaders.data != nil && src.leaders.len > 0 {
		length := int(src.leaders.len)
		ptrs := unsafe.Slice((**C.metapb_Peer)(unsafe.Pointer(src.leaders.data)), length)
		out.Leaders = make([]*metapbproto.Peer, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Leaders = append(out.Leaders, metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(ptr))))
		}
	}
	if src.regions.data != nil && src.regions.len > 0 {
		length := int(src.regions.len)
		ptrs := unsafe.Slice((**Region)(unsafe.Pointer(src.regions.data)), length)
		out.Regions = make([]*pdpbproto.Region, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Regions = append(out.Regions, FromReprRegionGenerated(ptr))
		}
	}
	return out
}

func NewReprScatterRegionRequestGenerated(arena *runtime.Arena, src *pdpbproto.ScatterRegionRequest) *ScatterRegionRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ScatterRegionRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_ScatterRegionRequest)))
	IntoReprScatterRegionRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprScatterRegionRequestGenerated(arena *runtime.Arena, dst *ScatterRegionRequest, src *pdpbproto.ScatterRegionRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
	if value := src.GetRegion(); value != nil {
		dst.region = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
	} else {
		dst.region = nil
	}
	if value := src.GetLeader(); value != nil {
		dst.leader = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
	} else {
		dst.leader = nil
	}
	if data, length := arena.AllocString(src.GetGroup()); length > 0 {
		dst.group.data = (*C.char)(data)
		dst.group.len = C.size_t(length)
	}
	if values := src.GetRegionsId(); len(values) > 0 {
		ptr := arena.AllocZero(uintptr(len(values)) * unsafe.Sizeof(C.uint64_t(0)))
		array := unsafe.Slice((*C.uint64_t)(ptr), len(values))
		for i, value := range values {
			array[i] = C.uint64_t(value)
		}
		dst.regions_id.data = (*C.uint64_t)(ptr)
		dst.regions_id.len = C.size_t(len(values))
		dst.regions_id.cap = C.size_t(len(values))
	}
	dst.retry_limit = C.uint64_t(src.GetRetryLimit())
	dst.skip_store_limit = C.bool(src.GetSkipStoreLimit())
}

func FromReprScatterRegionRequestGenerated(src *ScatterRegionRequest) *pdpbproto.ScatterRegionRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.ScatterRegionRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.RegionId = uint64(src.region_id)
	if src.region != nil {
		out.Region = metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(src.region)))
	}
	if src.leader != nil {
		out.Leader = metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(src.leader)))
	}
	out.Group = runtime.StringFrom(unsafe.Pointer(src.group.data), int(src.group.len))
	if src.regions_id.data != nil && src.regions_id.len > 0 {
		length := int(src.regions_id.len)
		values := unsafe.Slice((*C.uint64_t)(unsafe.Pointer(src.regions_id.data)), length)
		out.RegionsId = make([]uint64, 0, length)
		for _, value := range values {
			out.RegionsId = append(out.RegionsId, uint64(value))
		}
	}
	out.RetryLimit = uint64(src.retry_limit)
	out.SkipStoreLimit = bool(src.skip_store_limit)
	return out
}

func NewReprScatterRegionResponseGenerated(arena *runtime.Arena, src *pdpbproto.ScatterRegionResponse) *ScatterRegionResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ScatterRegionResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_ScatterRegionResponse)))
	IntoReprScatterRegionResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprScatterRegionResponseGenerated(arena *runtime.Arena, dst *ScatterRegionResponse, src *pdpbproto.ScatterRegionResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.finished_percentage = C.uint64_t(src.GetFinishedPercentage())
	if values := src.GetFailedRegionsId(); len(values) > 0 {
		ptr := arena.AllocZero(uintptr(len(values)) * unsafe.Sizeof(C.uint64_t(0)))
		array := unsafe.Slice((*C.uint64_t)(ptr), len(values))
		for i, value := range values {
			array[i] = C.uint64_t(value)
		}
		dst.failed_regions_id.data = (*C.uint64_t)(ptr)
		dst.failed_regions_id.len = C.size_t(len(values))
		dst.failed_regions_id.cap = C.size_t(len(values))
	}
}

func FromReprScatterRegionResponseGenerated(src *ScatterRegionResponse) *pdpbproto.ScatterRegionResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.ScatterRegionResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	out.FinishedPercentage = uint64(src.finished_percentage)
	if src.failed_regions_id.data != nil && src.failed_regions_id.len > 0 {
		length := int(src.failed_regions_id.len)
		values := unsafe.Slice((*C.uint64_t)(unsafe.Pointer(src.failed_regions_id.data)), length)
		out.FailedRegionsId = make([]uint64, 0, length)
		for _, value := range values {
			out.FailedRegionsId = append(out.FailedRegionsId, uint64(value))
		}
	}
	return out
}

func NewReprSetExternalTimestampRequestGenerated(arena *runtime.Arena, src *pdpbproto.SetExternalTimestampRequest) *SetExternalTimestampRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SetExternalTimestampRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_SetExternalTimestampRequest)))
	IntoReprSetExternalTimestampRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSetExternalTimestampRequestGenerated(arena *runtime.Arena, dst *SetExternalTimestampRequest, src *pdpbproto.SetExternalTimestampRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.timestamp = C.uint64_t(src.GetTimestamp())
}

func FromReprSetExternalTimestampRequestGenerated(src *SetExternalTimestampRequest) *pdpbproto.SetExternalTimestampRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.SetExternalTimestampRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.Timestamp = uint64(src.timestamp)
	return out
}

func NewReprSetExternalTimestampResponseGenerated(arena *runtime.Arena, src *pdpbproto.SetExternalTimestampResponse) *SetExternalTimestampResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SetExternalTimestampResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_SetExternalTimestampResponse)))
	IntoReprSetExternalTimestampResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSetExternalTimestampResponseGenerated(arena *runtime.Arena, dst *SetExternalTimestampResponse, src *pdpbproto.SetExternalTimestampResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
}

func FromReprSetExternalTimestampResponseGenerated(src *SetExternalTimestampResponse) *pdpbproto.SetExternalTimestampResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.SetExternalTimestampResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	return out
}

func NewReprSetGCBarrierRequestGenerated(arena *runtime.Arena, src *pdpbproto.SetGCBarrierRequest) *SetGCBarrierRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SetGCBarrierRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_SetGCBarrierRequest)))
	IntoReprSetGCBarrierRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSetGCBarrierRequestGenerated(arena *runtime.Arena, dst *SetGCBarrierRequest, src *pdpbproto.SetGCBarrierRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetKeyspaceScope(); value != nil {
		dst.keyspace_scope = NewReprKeyspaceScopeGenerated(arena, value)
	} else {
		dst.keyspace_scope = nil
	}
	if data, length := arena.AllocString(src.GetBarrierId()); length > 0 {
		dst.barrier_id.data = (*C.char)(data)
		dst.barrier_id.len = C.size_t(length)
	}
	dst.barrier_ts = C.uint64_t(src.GetBarrierTs())
	dst.ttl_seconds = C.int64_t(src.GetTtlSeconds())
}

func FromReprSetGCBarrierRequestGenerated(src *SetGCBarrierRequest) *pdpbproto.SetGCBarrierRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.SetGCBarrierRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	if src.keyspace_scope != nil {
		out.KeyspaceScope = FromReprKeyspaceScopeGenerated(src.keyspace_scope)
	}
	out.BarrierId = runtime.StringFrom(unsafe.Pointer(src.barrier_id.data), int(src.barrier_id.len))
	out.BarrierTs = uint64(src.barrier_ts)
	out.TtlSeconds = int64(src.ttl_seconds)
	return out
}

func NewReprSetGCBarrierResponseGenerated(arena *runtime.Arena, src *pdpbproto.SetGCBarrierResponse) *SetGCBarrierResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SetGCBarrierResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_SetGCBarrierResponse)))
	IntoReprSetGCBarrierResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSetGCBarrierResponseGenerated(arena *runtime.Arena, dst *SetGCBarrierResponse, src *pdpbproto.SetGCBarrierResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetNewBarrierInfo(); value != nil {
		dst.new_barrier_info = NewReprGCBarrierInfoGenerated(arena, value)
	} else {
		dst.new_barrier_info = nil
	}
}

func FromReprSetGCBarrierResponseGenerated(src *SetGCBarrierResponse) *pdpbproto.SetGCBarrierResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.SetGCBarrierResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.new_barrier_info != nil {
		out.NewBarrierInfo = FromReprGCBarrierInfoGenerated(src.new_barrier_info)
	}
	return out
}

func NewReprSetGlobalGCBarrierRequestGenerated(arena *runtime.Arena, src *pdpbproto.SetGlobalGCBarrierRequest) *SetGlobalGCBarrierRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SetGlobalGCBarrierRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_SetGlobalGCBarrierRequest)))
	IntoReprSetGlobalGCBarrierRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSetGlobalGCBarrierRequestGenerated(arena *runtime.Arena, dst *SetGlobalGCBarrierRequest, src *pdpbproto.SetGlobalGCBarrierRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if data, length := arena.AllocString(src.GetBarrierId()); length > 0 {
		dst.barrier_id.data = (*C.char)(data)
		dst.barrier_id.len = C.size_t(length)
	}
	dst.barrier_ts = C.uint64_t(src.GetBarrierTs())
	dst.ttl_seconds = C.int64_t(src.GetTtlSeconds())
}

func FromReprSetGlobalGCBarrierRequestGenerated(src *SetGlobalGCBarrierRequest) *pdpbproto.SetGlobalGCBarrierRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.SetGlobalGCBarrierRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.BarrierId = runtime.StringFrom(unsafe.Pointer(src.barrier_id.data), int(src.barrier_id.len))
	out.BarrierTs = uint64(src.barrier_ts)
	out.TtlSeconds = int64(src.ttl_seconds)
	return out
}

func NewReprSetGlobalGCBarrierResponseGenerated(arena *runtime.Arena, src *pdpbproto.SetGlobalGCBarrierResponse) *SetGlobalGCBarrierResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SetGlobalGCBarrierResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_SetGlobalGCBarrierResponse)))
	IntoReprSetGlobalGCBarrierResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSetGlobalGCBarrierResponseGenerated(arena *runtime.Arena, dst *SetGlobalGCBarrierResponse, src *pdpbproto.SetGlobalGCBarrierResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetNewBarrierInfo(); value != nil {
		dst.new_barrier_info = NewReprGlobalGCBarrierInfoGenerated(arena, value)
	} else {
		dst.new_barrier_info = nil
	}
}

func FromReprSetGlobalGCBarrierResponseGenerated(src *SetGlobalGCBarrierResponse) *pdpbproto.SetGlobalGCBarrierResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.SetGlobalGCBarrierResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.new_barrier_info != nil {
		out.NewBarrierInfo = FromReprGlobalGCBarrierInfoGenerated(src.new_barrier_info)
	}
	return out
}

func NewReprSlowTrendGenerated(arena *runtime.Arena, src *pdpbproto.SlowTrend) *SlowTrend {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SlowTrend)(arena.AllocZero(uintptr(C.sizeof_pdpb_SlowTrend)))
	IntoReprSlowTrendGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSlowTrendGenerated(arena *runtime.Arena, dst *SlowTrend, src *pdpbproto.SlowTrend) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.cause_value = C.double(src.GetCauseValue())
	dst.cause_rate = C.double(src.GetCauseRate())
	dst.result_value = C.double(src.GetResultValue())
	dst.result_rate = C.double(src.GetResultRate())
}

func FromReprSlowTrendGenerated(src *SlowTrend) *pdpbproto.SlowTrend {
	if src == nil {
		return nil
	}
	out := &pdpbproto.SlowTrend{}
	out.CauseValue = float64(src.cause_value)
	out.CauseRate = float64(src.cause_rate)
	out.ResultValue = float64(src.result_value)
	out.ResultRate = float64(src.result_rate)
	return out
}

func NewReprSnapshotStatGenerated(arena *runtime.Arena, src *pdpbproto.SnapshotStat) *SnapshotStat {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SnapshotStat)(arena.AllocZero(uintptr(C.sizeof_pdpb_SnapshotStat)))
	IntoReprSnapshotStatGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSnapshotStatGenerated(arena *runtime.Arena, dst *SnapshotStat, src *pdpbproto.SnapshotStat) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
	dst.generate_duration_sec = C.uint64_t(src.GetGenerateDurationSec())
	dst.send_duration_sec = C.uint64_t(src.GetSendDurationSec())
	dst.total_duration_sec = C.uint64_t(src.GetTotalDurationSec())
	dst.transport_size = C.uint64_t(src.GetTransportSize())
}

func FromReprSnapshotStatGenerated(src *SnapshotStat) *pdpbproto.SnapshotStat {
	if src == nil {
		return nil
	}
	out := &pdpbproto.SnapshotStat{}
	out.RegionId = uint64(src.region_id)
	out.GenerateDurationSec = uint64(src.generate_duration_sec)
	out.SendDurationSec = uint64(src.send_duration_sec)
	out.TotalDurationSec = uint64(src.total_duration_sec)
	out.TransportSize = uint64(src.transport_size)
	return out
}

func NewReprSplitAndScatterRegionsRequestGenerated(arena *runtime.Arena, src *pdpbproto.SplitAndScatterRegionsRequest) *SplitAndScatterRegionsRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SplitAndScatterRegionsRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_SplitAndScatterRegionsRequest)))
	IntoReprSplitAndScatterRegionsRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSplitAndScatterRegionsRequestGenerated(arena *runtime.Arena, dst *SplitAndScatterRegionsRequest, src *pdpbproto.SplitAndScatterRegionsRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	runtime.SetBytesSlice(arena, unsafe.Pointer(&dst.split_keys), src.GetSplitKeys())
	if data, length := arena.AllocString(src.GetGroup()); length > 0 {
		dst.group.data = (*C.char)(data)
		dst.group.len = C.size_t(length)
	}
	dst.retry_limit = C.uint64_t(src.GetRetryLimit())
}

func FromReprSplitAndScatterRegionsRequestGenerated(src *SplitAndScatterRegionsRequest) *pdpbproto.SplitAndScatterRegionsRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.SplitAndScatterRegionsRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.SplitKeys = runtime.CopyBytesSlice(unsafe.Pointer(&src.split_keys))
	out.Group = runtime.StringFrom(unsafe.Pointer(src.group.data), int(src.group.len))
	out.RetryLimit = uint64(src.retry_limit)
	return out
}

func NewReprSplitAndScatterRegionsResponseGenerated(arena *runtime.Arena, src *pdpbproto.SplitAndScatterRegionsResponse) *SplitAndScatterRegionsResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SplitAndScatterRegionsResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_SplitAndScatterRegionsResponse)))
	IntoReprSplitAndScatterRegionsResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSplitAndScatterRegionsResponseGenerated(arena *runtime.Arena, dst *SplitAndScatterRegionsResponse, src *pdpbproto.SplitAndScatterRegionsResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.split_finished_percentage = C.uint64_t(src.GetSplitFinishedPercentage())
	dst.scatter_finished_percentage = C.uint64_t(src.GetScatterFinishedPercentage())
	if values := src.GetRegionsId(); len(values) > 0 {
		ptr := arena.AllocZero(uintptr(len(values)) * unsafe.Sizeof(C.uint64_t(0)))
		array := unsafe.Slice((*C.uint64_t)(ptr), len(values))
		for i, value := range values {
			array[i] = C.uint64_t(value)
		}
		dst.regions_id.data = (*C.uint64_t)(ptr)
		dst.regions_id.len = C.size_t(len(values))
		dst.regions_id.cap = C.size_t(len(values))
	}
}

func FromReprSplitAndScatterRegionsResponseGenerated(src *SplitAndScatterRegionsResponse) *pdpbproto.SplitAndScatterRegionsResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.SplitAndScatterRegionsResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	out.SplitFinishedPercentage = uint64(src.split_finished_percentage)
	out.ScatterFinishedPercentage = uint64(src.scatter_finished_percentage)
	if src.regions_id.data != nil && src.regions_id.len > 0 {
		length := int(src.regions_id.len)
		values := unsafe.Slice((*C.uint64_t)(unsafe.Pointer(src.regions_id.data)), length)
		out.RegionsId = make([]uint64, 0, length)
		for _, value := range values {
			out.RegionsId = append(out.RegionsId, uint64(value))
		}
	}
	return out
}

func NewReprSplitIDGenerated(arena *runtime.Arena, src *pdpbproto.SplitID) *SplitID {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SplitID)(arena.AllocZero(uintptr(C.sizeof_pdpb_SplitID)))
	IntoReprSplitIDGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSplitIDGenerated(arena *runtime.Arena, dst *SplitID, src *pdpbproto.SplitID) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.new_region_id = C.uint64_t(src.GetNewRegionId())
	if values := src.GetNewPeerIds(); len(values) > 0 {
		ptr := arena.AllocZero(uintptr(len(values)) * unsafe.Sizeof(C.uint64_t(0)))
		array := unsafe.Slice((*C.uint64_t)(ptr), len(values))
		for i, value := range values {
			array[i] = C.uint64_t(value)
		}
		dst.new_peer_ids.data = (*C.uint64_t)(ptr)
		dst.new_peer_ids.len = C.size_t(len(values))
		dst.new_peer_ids.cap = C.size_t(len(values))
	}
}

func FromReprSplitIDGenerated(src *SplitID) *pdpbproto.SplitID {
	if src == nil {
		return nil
	}
	out := &pdpbproto.SplitID{}
	out.NewRegionId = uint64(src.new_region_id)
	if src.new_peer_ids.data != nil && src.new_peer_ids.len > 0 {
		length := int(src.new_peer_ids.len)
		values := unsafe.Slice((*C.uint64_t)(unsafe.Pointer(src.new_peer_ids.data)), length)
		out.NewPeerIds = make([]uint64, 0, length)
		for _, value := range values {
			out.NewPeerIds = append(out.NewPeerIds, uint64(value))
		}
	}
	return out
}

func NewReprSplitRegionGenerated(arena *runtime.Arena, src *pdpbproto.SplitRegion) *SplitRegion {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SplitRegion)(arena.AllocZero(uintptr(C.sizeof_pdpb_SplitRegion)))
	IntoReprSplitRegionGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSplitRegionGenerated(arena *runtime.Arena, dst *SplitRegion, src *pdpbproto.SplitRegion) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.policy = C.int32_t(int32(src.GetPolicy()))
	runtime.SetBytesSlice(arena, unsafe.Pointer(&dst.keys), src.GetKeys())
}

func FromReprSplitRegionGenerated(src *SplitRegion) *pdpbproto.SplitRegion {
	if src == nil {
		return nil
	}
	out := &pdpbproto.SplitRegion{}
	out.Policy = pdpbproto.CheckPolicy(int32(src.policy))
	out.Keys = runtime.CopyBytesSlice(unsafe.Pointer(&src.keys))
	return out
}

func NewReprSplitRegionsRequestGenerated(arena *runtime.Arena, src *pdpbproto.SplitRegionsRequest) *SplitRegionsRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SplitRegionsRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_SplitRegionsRequest)))
	IntoReprSplitRegionsRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSplitRegionsRequestGenerated(arena *runtime.Arena, dst *SplitRegionsRequest, src *pdpbproto.SplitRegionsRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	runtime.SetBytesSlice(arena, unsafe.Pointer(&dst.split_keys), src.GetSplitKeys())
	dst.retry_limit = C.uint64_t(src.GetRetryLimit())
}

func FromReprSplitRegionsRequestGenerated(src *SplitRegionsRequest) *pdpbproto.SplitRegionsRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.SplitRegionsRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.SplitKeys = runtime.CopyBytesSlice(unsafe.Pointer(&src.split_keys))
	out.RetryLimit = uint64(src.retry_limit)
	return out
}

func NewReprSplitRegionsResponseGenerated(arena *runtime.Arena, src *pdpbproto.SplitRegionsResponse) *SplitRegionsResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SplitRegionsResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_SplitRegionsResponse)))
	IntoReprSplitRegionsResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSplitRegionsResponseGenerated(arena *runtime.Arena, dst *SplitRegionsResponse, src *pdpbproto.SplitRegionsResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.finished_percentage = C.uint64_t(src.GetFinishedPercentage())
	if values := src.GetRegionsId(); len(values) > 0 {
		ptr := arena.AllocZero(uintptr(len(values)) * unsafe.Sizeof(C.uint64_t(0)))
		array := unsafe.Slice((*C.uint64_t)(ptr), len(values))
		for i, value := range values {
			array[i] = C.uint64_t(value)
		}
		dst.regions_id.data = (*C.uint64_t)(ptr)
		dst.regions_id.len = C.size_t(len(values))
		dst.regions_id.cap = C.size_t(len(values))
	}
}

func FromReprSplitRegionsResponseGenerated(src *SplitRegionsResponse) *pdpbproto.SplitRegionsResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.SplitRegionsResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	out.FinishedPercentage = uint64(src.finished_percentage)
	if src.regions_id.data != nil && src.regions_id.len > 0 {
		length := int(src.regions_id.len)
		values := unsafe.Slice((*C.uint64_t)(unsafe.Pointer(src.regions_id.data)), length)
		out.RegionsId = make([]uint64, 0, length)
		for _, value := range values {
			out.RegionsId = append(out.RegionsId, uint64(value))
		}
	}
	return out
}

func NewReprStoreGlobalConfigRequestGenerated(arena *runtime.Arena, src *pdpbproto.StoreGlobalConfigRequest) *StoreGlobalConfigRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*StoreGlobalConfigRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_StoreGlobalConfigRequest)))
	IntoReprStoreGlobalConfigRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprStoreGlobalConfigRequestGenerated(arena *runtime.Arena, dst *StoreGlobalConfigRequest, src *pdpbproto.StoreGlobalConfigRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetChanges(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*GlobalConfigItem)(nil)))
		array := unsafe.Slice((**GlobalConfigItem)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprGlobalConfigItemGenerated(arena, value)
		}
		dst.changes.data = (**GlobalConfigItem)(ptr)
		dst.changes.len = C.size_t(len(values))
		dst.changes.cap = C.size_t(len(values))
	}
	if data, length := arena.AllocString(src.GetConfigPath()); length > 0 {
		dst.config_path.data = (*C.char)(data)
		dst.config_path.len = C.size_t(length)
	}
}

func FromReprStoreGlobalConfigRequestGenerated(src *StoreGlobalConfigRequest) *pdpbproto.StoreGlobalConfigRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.StoreGlobalConfigRequest{}
	if src.changes.data != nil && src.changes.len > 0 {
		length := int(src.changes.len)
		ptrs := unsafe.Slice((**GlobalConfigItem)(unsafe.Pointer(src.changes.data)), length)
		out.Changes = make([]*pdpbproto.GlobalConfigItem, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Changes = append(out.Changes, FromReprGlobalConfigItemGenerated(ptr))
		}
	}
	out.ConfigPath = runtime.StringFrom(unsafe.Pointer(src.config_path.data), int(src.config_path.len))
	return out
}

func NewReprStoreGlobalConfigResponseGenerated(arena *runtime.Arena, src *pdpbproto.StoreGlobalConfigResponse) *StoreGlobalConfigResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*StoreGlobalConfigResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_StoreGlobalConfigResponse)))
	IntoReprStoreGlobalConfigResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprStoreGlobalConfigResponseGenerated(arena *runtime.Arena, dst *StoreGlobalConfigResponse, src *pdpbproto.StoreGlobalConfigResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetError(); value != nil {
		dst.error = NewReprErrorGenerated(arena, value)
	} else {
		dst.error = nil
	}
}

func FromReprStoreGlobalConfigResponseGenerated(src *StoreGlobalConfigResponse) *pdpbproto.StoreGlobalConfigResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.StoreGlobalConfigResponse{}
	if src.error != nil {
		out.Error = FromReprErrorGenerated(src.error)
	}
	return out
}

func NewReprStoreHeartbeatRequestGenerated(arena *runtime.Arena, src *pdpbproto.StoreHeartbeatRequest) *StoreHeartbeatRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*StoreHeartbeatRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_StoreHeartbeatRequest)))
	IntoReprStoreHeartbeatRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprStoreHeartbeatRequestGenerated(arena *runtime.Arena, dst *StoreHeartbeatRequest, src *pdpbproto.StoreHeartbeatRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetStats(); value != nil {
		dst.stats = NewReprStoreStatsGenerated(arena, value)
	} else {
		dst.stats = nil
	}
	if value := src.GetStoreReport(); value != nil {
		dst.store_report = NewReprStoreReportGenerated(arena, value)
	} else {
		dst.store_report = nil
	}
	if value := src.GetDrAutosyncStatus(); value != nil {
		dst.dr_autosync_status = (*C.replication_modepb_StoreDRAutoSyncStatus)(unsafe.Pointer(replication_modepbffi.NewReprStoreDRAutoSyncStatusGenerated(arena, value)))
	} else {
		dst.dr_autosync_status = nil
	}
}

func FromReprStoreHeartbeatRequestGenerated(src *StoreHeartbeatRequest) *pdpbproto.StoreHeartbeatRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.StoreHeartbeatRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	if src.stats != nil {
		out.Stats = FromReprStoreStatsGenerated(src.stats)
	}
	if src.store_report != nil {
		out.StoreReport = FromReprStoreReportGenerated(src.store_report)
	}
	if src.dr_autosync_status != nil {
		out.DrAutosyncStatus = replication_modepbffi.FromReprStoreDRAutoSyncStatusGenerated((*replication_modepbffi.StoreDRAutoSyncStatus)(unsafe.Pointer(src.dr_autosync_status)))
	}
	return out
}

func NewReprStoreHeartbeatResponseGenerated(arena *runtime.Arena, src *pdpbproto.StoreHeartbeatResponse) *StoreHeartbeatResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*StoreHeartbeatResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_StoreHeartbeatResponse)))
	IntoReprStoreHeartbeatResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprStoreHeartbeatResponseGenerated(arena *runtime.Arena, dst *StoreHeartbeatResponse, src *pdpbproto.StoreHeartbeatResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetReplicationStatus(); value != nil {
		dst.replication_status = (*C.replication_modepb_ReplicationStatus)(unsafe.Pointer(replication_modepbffi.NewReprReplicationStatusGenerated(arena, value)))
	} else {
		dst.replication_status = nil
	}
	if data, length := arena.AllocString(src.GetClusterVersion()); length > 0 {
		dst.cluster_version.data = (*C.char)(data)
		dst.cluster_version.len = C.size_t(length)
	}
	dst.require_detailed_report = C.bool(src.GetRequireDetailedReport())
	if value := src.GetRecoveryPlan(); value != nil {
		dst.recovery_plan = NewReprRecoveryPlanGenerated(arena, value)
	} else {
		dst.recovery_plan = nil
	}
	if value := src.GetAwakenRegions(); value != nil {
		dst.awaken_regions = NewReprAwakenRegionsGenerated(arena, value)
	} else {
		dst.awaken_regions = nil
	}
	if value := src.GetControlGrpc(); value != nil {
		dst.control_grpc = NewReprControlGrpcGenerated(arena, value)
	} else {
		dst.control_grpc = nil
	}
	dst.state = C.int32_t(int32(src.GetState()))
}

func FromReprStoreHeartbeatResponseGenerated(src *StoreHeartbeatResponse) *pdpbproto.StoreHeartbeatResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.StoreHeartbeatResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.replication_status != nil {
		out.ReplicationStatus = replication_modepbffi.FromReprReplicationStatusGenerated((*replication_modepbffi.ReplicationStatus)(unsafe.Pointer(src.replication_status)))
	}
	out.ClusterVersion = runtime.StringFrom(unsafe.Pointer(src.cluster_version.data), int(src.cluster_version.len))
	out.RequireDetailedReport = bool(src.require_detailed_report)
	if src.recovery_plan != nil {
		out.RecoveryPlan = FromReprRecoveryPlanGenerated(src.recovery_plan)
	}
	if src.awaken_regions != nil {
		out.AwakenRegions = FromReprAwakenRegionsGenerated(src.awaken_regions)
	}
	if src.control_grpc != nil {
		out.ControlGrpc = FromReprControlGrpcGenerated(src.control_grpc)
	}
	out.State = metapbproto.NodeState(int32(src.state))
	return out
}

func NewReprStoreReportGenerated(arena *runtime.Arena, src *pdpbproto.StoreReport) *StoreReport {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*StoreReport)(arena.AllocZero(uintptr(C.sizeof_pdpb_StoreReport)))
	IntoReprStoreReportGenerated(arena, ptr, src)
	return ptr
}

func IntoReprStoreReportGenerated(arena *runtime.Arena, dst *StoreReport, src *pdpbproto.StoreReport) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetPeerReports(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*PeerReport)(nil)))
		array := unsafe.Slice((**PeerReport)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprPeerReportGenerated(arena, value)
		}
		dst.peer_reports.data = (**PeerReport)(ptr)
		dst.peer_reports.len = C.size_t(len(values))
		dst.peer_reports.cap = C.size_t(len(values))
	}
	dst.step = C.uint64_t(src.GetStep())
}

func FromReprStoreReportGenerated(src *StoreReport) *pdpbproto.StoreReport {
	if src == nil {
		return nil
	}
	out := &pdpbproto.StoreReport{}
	if src.peer_reports.data != nil && src.peer_reports.len > 0 {
		length := int(src.peer_reports.len)
		ptrs := unsafe.Slice((**PeerReport)(unsafe.Pointer(src.peer_reports.data)), length)
		out.PeerReports = make([]*pdpbproto.PeerReport, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.PeerReports = append(out.PeerReports, FromReprPeerReportGenerated(ptr))
		}
	}
	out.Step = uint64(src.step)
	return out
}

func NewReprStoreStatsGenerated(arena *runtime.Arena, src *pdpbproto.StoreStats) *StoreStats {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*StoreStats)(arena.AllocZero(uintptr(C.sizeof_pdpb_StoreStats)))
	IntoReprStoreStatsGenerated(arena, ptr, src)
	return ptr
}

func IntoReprStoreStatsGenerated(arena *runtime.Arena, dst *StoreStats, src *pdpbproto.StoreStats) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.store_id = C.uint64_t(src.GetStoreId())
	dst.capacity = C.uint64_t(src.GetCapacity())
	dst.available = C.uint64_t(src.GetAvailable())
	dst.region_count = C.uint32_t(src.GetRegionCount())
	dst.sending_snap_count = C.uint32_t(src.GetSendingSnapCount())
	dst.receiving_snap_count = C.uint32_t(src.GetReceivingSnapCount())
	dst.start_time = C.uint32_t(src.GetStartTime())
	dst.applying_snap_count = C.uint32_t(src.GetApplyingSnapCount())
	dst.is_busy = C.bool(src.GetIsBusy())
	dst.used_size = C.uint64_t(src.GetUsedSize())
	dst.bytes_written = C.uint64_t(src.GetBytesWritten())
	dst.keys_written = C.uint64_t(src.GetKeysWritten())
	dst.bytes_read = C.uint64_t(src.GetBytesRead())
	dst.keys_read = C.uint64_t(src.GetKeysRead())
	if value := src.GetInterval(); value != nil {
		dst.interval = NewReprTimeIntervalGenerated(arena, value)
	} else {
		dst.interval = nil
	}
	if values := src.GetCpuUsages(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*RecordPair)(nil)))
		array := unsafe.Slice((**RecordPair)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprRecordPairGenerated(arena, value)
		}
		dst.cpu_usages.data = (**RecordPair)(ptr)
		dst.cpu_usages.len = C.size_t(len(values))
		dst.cpu_usages.cap = C.size_t(len(values))
	}
	if values := src.GetReadIoRates(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*RecordPair)(nil)))
		array := unsafe.Slice((**RecordPair)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprRecordPairGenerated(arena, value)
		}
		dst.read_io_rates.data = (**RecordPair)(ptr)
		dst.read_io_rates.len = C.size_t(len(values))
		dst.read_io_rates.cap = C.size_t(len(values))
	}
	if values := src.GetWriteIoRates(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*RecordPair)(nil)))
		array := unsafe.Slice((**RecordPair)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprRecordPairGenerated(arena, value)
		}
		dst.write_io_rates.data = (**RecordPair)(ptr)
		dst.write_io_rates.len = C.size_t(len(values))
		dst.write_io_rates.cap = C.size_t(len(values))
	}
	if values := src.GetOpLatencies(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*RecordPair)(nil)))
		array := unsafe.Slice((**RecordPair)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprRecordPairGenerated(arena, value)
		}
		dst.op_latencies.data = (**RecordPair)(ptr)
		dst.op_latencies.len = C.size_t(len(values))
		dst.op_latencies.cap = C.size_t(len(values))
	}
	if values := src.GetPeerStats(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*PeerStat)(nil)))
		array := unsafe.Slice((**PeerStat)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprPeerStatGenerated(arena, value)
		}
		dst.peer_stats.data = (**PeerStat)(ptr)
		dst.peer_stats.len = C.size_t(len(values))
		dst.peer_stats.cap = C.size_t(len(values))
	}
	if value := src.GetQueryStats(); value != nil {
		dst.query_stats = NewReprQueryStatsGenerated(arena, value)
	} else {
		dst.query_stats = nil
	}
	dst.slow_score = C.uint64_t(src.GetSlowScore())
	if values := src.GetDamagedRegionsId(); len(values) > 0 {
		ptr := arena.AllocZero(uintptr(len(values)) * unsafe.Sizeof(C.uint64_t(0)))
		array := unsafe.Slice((*C.uint64_t)(ptr), len(values))
		for i, value := range values {
			array[i] = C.uint64_t(value)
		}
		dst.damaged_regions_id.data = (*C.uint64_t)(ptr)
		dst.damaged_regions_id.len = C.size_t(len(values))
		dst.damaged_regions_id.cap = C.size_t(len(values))
	}
	dst.is_apply_busy = C.bool(src.GetIsApplyBusy())
	if values := src.GetSnapshotStats(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*SnapshotStat)(nil)))
		array := unsafe.Slice((**SnapshotStat)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprSnapshotStatGenerated(arena, value)
		}
		dst.snapshot_stats.data = (**SnapshotStat)(ptr)
		dst.snapshot_stats.len = C.size_t(len(values))
		dst.snapshot_stats.cap = C.size_t(len(values))
	}
	if value := src.GetSlowTrend(); value != nil {
		dst.slow_trend = NewReprSlowTrendGenerated(arena, value)
	} else {
		dst.slow_trend = nil
	}
	dst.is_grpc_paused = C.bool(src.GetIsGrpcPaused())
	dst.total_memory = C.uint64_t(src.GetTotalMemory())
	dst.used_memory = C.uint64_t(src.GetUsedMemory())
	if values := src.GetNetworkSlowScores(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*StoreStats_NetworkSlowScoresEntry)(nil)))
		array := unsafe.Slice((**StoreStats_NetworkSlowScoresEntry)(ptr), len(values))
		idx := 0
		for key, value := range values {
			entry := (*StoreStats_NetworkSlowScoresEntry)(arena.AllocZero(uintptr(C.sizeof_pdpb_StoreStats_NetworkSlowScoresEntry)))
			entry.key = C.uint64_t(key)
			entry.value = C.uint64_t(value)
			array[idx] = entry
			idx++
		}
		dst.network_slow_scores.data = (**StoreStats_NetworkSlowScoresEntry)(ptr)
		dst.network_slow_scores.len = C.size_t(len(values))
		dst.network_slow_scores.cap = C.size_t(len(values))
	}
	if values := src.GetDfs(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*DfsStatItem)(nil)))
		array := unsafe.Slice((**DfsStatItem)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprDfsStatItemGenerated(arena, value)
		}
		dst.dfs.data = (**DfsStatItem)(ptr)
		dst.dfs.len = C.size_t(len(values))
		dst.dfs.cap = C.size_t(len(values))
	}
	dst.is_stopping = C.bool(src.GetIsStopping())
}

func FromReprStoreStatsGenerated(src *StoreStats) *pdpbproto.StoreStats {
	if src == nil {
		return nil
	}
	out := &pdpbproto.StoreStats{}
	out.StoreId = uint64(src.store_id)
	out.Capacity = uint64(src.capacity)
	out.Available = uint64(src.available)
	out.RegionCount = uint32(src.region_count)
	out.SendingSnapCount = uint32(src.sending_snap_count)
	out.ReceivingSnapCount = uint32(src.receiving_snap_count)
	out.StartTime = uint32(src.start_time)
	out.ApplyingSnapCount = uint32(src.applying_snap_count)
	out.IsBusy = bool(src.is_busy)
	out.UsedSize = uint64(src.used_size)
	out.BytesWritten = uint64(src.bytes_written)
	out.KeysWritten = uint64(src.keys_written)
	out.BytesRead = uint64(src.bytes_read)
	out.KeysRead = uint64(src.keys_read)
	if src.interval != nil {
		out.Interval = FromReprTimeIntervalGenerated(src.interval)
	}
	if src.cpu_usages.data != nil && src.cpu_usages.len > 0 {
		length := int(src.cpu_usages.len)
		ptrs := unsafe.Slice((**RecordPair)(unsafe.Pointer(src.cpu_usages.data)), length)
		out.CpuUsages = make([]*pdpbproto.RecordPair, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.CpuUsages = append(out.CpuUsages, FromReprRecordPairGenerated(ptr))
		}
	}
	if src.read_io_rates.data != nil && src.read_io_rates.len > 0 {
		length := int(src.read_io_rates.len)
		ptrs := unsafe.Slice((**RecordPair)(unsafe.Pointer(src.read_io_rates.data)), length)
		out.ReadIoRates = make([]*pdpbproto.RecordPair, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.ReadIoRates = append(out.ReadIoRates, FromReprRecordPairGenerated(ptr))
		}
	}
	if src.write_io_rates.data != nil && src.write_io_rates.len > 0 {
		length := int(src.write_io_rates.len)
		ptrs := unsafe.Slice((**RecordPair)(unsafe.Pointer(src.write_io_rates.data)), length)
		out.WriteIoRates = make([]*pdpbproto.RecordPair, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.WriteIoRates = append(out.WriteIoRates, FromReprRecordPairGenerated(ptr))
		}
	}
	if src.op_latencies.data != nil && src.op_latencies.len > 0 {
		length := int(src.op_latencies.len)
		ptrs := unsafe.Slice((**RecordPair)(unsafe.Pointer(src.op_latencies.data)), length)
		out.OpLatencies = make([]*pdpbproto.RecordPair, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.OpLatencies = append(out.OpLatencies, FromReprRecordPairGenerated(ptr))
		}
	}
	if src.peer_stats.data != nil && src.peer_stats.len > 0 {
		length := int(src.peer_stats.len)
		ptrs := unsafe.Slice((**PeerStat)(unsafe.Pointer(src.peer_stats.data)), length)
		out.PeerStats = make([]*pdpbproto.PeerStat, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.PeerStats = append(out.PeerStats, FromReprPeerStatGenerated(ptr))
		}
	}
	if src.query_stats != nil {
		out.QueryStats = FromReprQueryStatsGenerated(src.query_stats)
	}
	out.SlowScore = uint64(src.slow_score)
	if src.damaged_regions_id.data != nil && src.damaged_regions_id.len > 0 {
		length := int(src.damaged_regions_id.len)
		values := unsafe.Slice((*C.uint64_t)(unsafe.Pointer(src.damaged_regions_id.data)), length)
		out.DamagedRegionsId = make([]uint64, 0, length)
		for _, value := range values {
			out.DamagedRegionsId = append(out.DamagedRegionsId, uint64(value))
		}
	}
	out.IsApplyBusy = bool(src.is_apply_busy)
	if src.snapshot_stats.data != nil && src.snapshot_stats.len > 0 {
		length := int(src.snapshot_stats.len)
		ptrs := unsafe.Slice((**SnapshotStat)(unsafe.Pointer(src.snapshot_stats.data)), length)
		out.SnapshotStats = make([]*pdpbproto.SnapshotStat, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.SnapshotStats = append(out.SnapshotStats, FromReprSnapshotStatGenerated(ptr))
		}
	}
	if src.slow_trend != nil {
		out.SlowTrend = FromReprSlowTrendGenerated(src.slow_trend)
	}
	out.IsGrpcPaused = bool(src.is_grpc_paused)
	out.TotalMemory = uint64(src.total_memory)
	out.UsedMemory = uint64(src.used_memory)
	if src.network_slow_scores.data != nil && src.network_slow_scores.len > 0 {
		length := int(src.network_slow_scores.len)
		ptrs := unsafe.Slice((**StoreStats_NetworkSlowScoresEntry)(unsafe.Pointer(src.network_slow_scores.data)), length)
		m := make(map[uint64]uint64, length)
		for _, entry := range ptrs {
			if entry == nil {
				continue
			}
			key := uint64(entry.key)
			value := uint64(entry.value)
			m[key] = value
		}
		out.NetworkSlowScores = m
	}
	if src.dfs.data != nil && src.dfs.len > 0 {
		length := int(src.dfs.len)
		ptrs := unsafe.Slice((**DfsStatItem)(unsafe.Pointer(src.dfs.data)), length)
		out.Dfs = make([]*pdpbproto.DfsStatItem, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Dfs = append(out.Dfs, FromReprDfsStatItemGenerated(ptr))
		}
	}
	out.IsStopping = bool(src.is_stopping)
	return out
}

func NewReprSwitchWitnessGenerated(arena *runtime.Arena, src *pdpbproto.SwitchWitness) *SwitchWitness {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SwitchWitness)(arena.AllocZero(uintptr(C.sizeof_pdpb_SwitchWitness)))
	IntoReprSwitchWitnessGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSwitchWitnessGenerated(arena *runtime.Arena, dst *SwitchWitness, src *pdpbproto.SwitchWitness) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.peer_id = C.uint64_t(src.GetPeerId())
	dst.is_witness = C.bool(src.GetIsWitness())
}

func FromReprSwitchWitnessGenerated(src *SwitchWitness) *pdpbproto.SwitchWitness {
	if src == nil {
		return nil
	}
	out := &pdpbproto.SwitchWitness{}
	out.PeerId = uint64(src.peer_id)
	out.IsWitness = bool(src.is_witness)
	return out
}

func NewReprSyncMaxTSRequestGenerated(arena *runtime.Arena, src *pdpbproto.SyncMaxTSRequest) *SyncMaxTSRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SyncMaxTSRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_SyncMaxTSRequest)))
	IntoReprSyncMaxTSRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSyncMaxTSRequestGenerated(arena *runtime.Arena, dst *SyncMaxTSRequest, src *pdpbproto.SyncMaxTSRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetMaxTs(); value != nil {
		dst.max_ts = NewReprTimestampGenerated(arena, value)
	} else {
		dst.max_ts = nil
	}
	dst.skip_check = C.bool(src.GetSkipCheck())
}

func FromReprSyncMaxTSRequestGenerated(src *SyncMaxTSRequest) *pdpbproto.SyncMaxTSRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.SyncMaxTSRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	if src.max_ts != nil {
		out.MaxTs = FromReprTimestampGenerated(src.max_ts)
	}
	out.SkipCheck = bool(src.skip_check)
	return out
}

func NewReprSyncMaxTSResponseGenerated(arena *runtime.Arena, src *pdpbproto.SyncMaxTSResponse) *SyncMaxTSResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SyncMaxTSResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_SyncMaxTSResponse)))
	IntoReprSyncMaxTSResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSyncMaxTSResponseGenerated(arena *runtime.Arena, dst *SyncMaxTSResponse, src *pdpbproto.SyncMaxTSResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetMaxLocalTs(); value != nil {
		dst.max_local_ts = NewReprTimestampGenerated(arena, value)
	} else {
		dst.max_local_ts = nil
	}
	runtime.SetStringSlice(arena, unsafe.Pointer(&dst.synced_dcs), src.GetSyncedDcs())
}

func FromReprSyncMaxTSResponseGenerated(src *SyncMaxTSResponse) *pdpbproto.SyncMaxTSResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.SyncMaxTSResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.max_local_ts != nil {
		out.MaxLocalTs = FromReprTimestampGenerated(src.max_local_ts)
	}
	out.SyncedDcs = runtime.CopyStringSlice(unsafe.Pointer(&src.synced_dcs))
	return out
}

func NewReprSyncRegionRequestGenerated(arena *runtime.Arena, src *pdpbproto.SyncRegionRequest) *SyncRegionRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SyncRegionRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_SyncRegionRequest)))
	IntoReprSyncRegionRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSyncRegionRequestGenerated(arena *runtime.Arena, dst *SyncRegionRequest, src *pdpbproto.SyncRegionRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetMember(); value != nil {
		dst.member = NewReprMemberGenerated(arena, value)
	} else {
		dst.member = nil
	}
	dst.start_index = C.uint64_t(src.GetStartIndex())
}

func FromReprSyncRegionRequestGenerated(src *SyncRegionRequest) *pdpbproto.SyncRegionRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.SyncRegionRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	if src.member != nil {
		out.Member = FromReprMemberGenerated(src.member)
	}
	out.StartIndex = uint64(src.start_index)
	return out
}

func NewReprSyncRegionResponseGenerated(arena *runtime.Arena, src *pdpbproto.SyncRegionResponse) *SyncRegionResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SyncRegionResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_SyncRegionResponse)))
	IntoReprSyncRegionResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSyncRegionResponseGenerated(arena *runtime.Arena, dst *SyncRegionResponse, src *pdpbproto.SyncRegionResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if values := src.GetRegions(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.metapb_Region)(nil)))
		array := unsafe.Slice((**C.metapb_Region)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
		}
		dst.regions.data = (**C.metapb_Region)(ptr)
		dst.regions.len = C.size_t(len(values))
		dst.regions.cap = C.size_t(len(values))
	}
	dst.start_index = C.uint64_t(src.GetStartIndex())
	if values := src.GetRegionStats(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*RegionStat)(nil)))
		array := unsafe.Slice((**RegionStat)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprRegionStatGenerated(arena, value)
		}
		dst.region_stats.data = (**RegionStat)(ptr)
		dst.region_stats.len = C.size_t(len(values))
		dst.region_stats.cap = C.size_t(len(values))
	}
	if values := src.GetRegionLeaders(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.metapb_Peer)(nil)))
		array := unsafe.Slice((**C.metapb_Peer)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
		}
		dst.region_leaders.data = (**C.metapb_Peer)(ptr)
		dst.region_leaders.len = C.size_t(len(values))
		dst.region_leaders.cap = C.size_t(len(values))
	}
	if values := src.GetBuckets(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.metapb_Buckets)(nil)))
		array := unsafe.Slice((**C.metapb_Buckets)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.metapb_Buckets)(unsafe.Pointer(metapbffi.NewReprBucketsGenerated(arena, value)))
		}
		dst.buckets.data = (**C.metapb_Buckets)(ptr)
		dst.buckets.len = C.size_t(len(values))
		dst.buckets.cap = C.size_t(len(values))
	}
	if values := src.GetDownPeers(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*PeersStats)(nil)))
		array := unsafe.Slice((**PeersStats)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprPeersStatsGenerated(arena, value)
		}
		dst.down_peers.data = (**PeersStats)(ptr)
		dst.down_peers.len = C.size_t(len(values))
		dst.down_peers.cap = C.size_t(len(values))
	}
	if values := src.GetPendingPeers(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*Peers)(nil)))
		array := unsafe.Slice((**Peers)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprPeersGenerated(arena, value)
		}
		dst.pending_peers.data = (**Peers)(ptr)
		dst.pending_peers.len = C.size_t(len(values))
		dst.pending_peers.cap = C.size_t(len(values))
	}
}

func FromReprSyncRegionResponseGenerated(src *SyncRegionResponse) *pdpbproto.SyncRegionResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.SyncRegionResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.regions.data != nil && src.regions.len > 0 {
		length := int(src.regions.len)
		ptrs := unsafe.Slice((**C.metapb_Region)(unsafe.Pointer(src.regions.data)), length)
		out.Regions = make([]*metapbproto.Region, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Regions = append(out.Regions, metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(ptr))))
		}
	}
	out.StartIndex = uint64(src.start_index)
	if src.region_stats.data != nil && src.region_stats.len > 0 {
		length := int(src.region_stats.len)
		ptrs := unsafe.Slice((**RegionStat)(unsafe.Pointer(src.region_stats.data)), length)
		out.RegionStats = make([]*pdpbproto.RegionStat, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.RegionStats = append(out.RegionStats, FromReprRegionStatGenerated(ptr))
		}
	}
	if src.region_leaders.data != nil && src.region_leaders.len > 0 {
		length := int(src.region_leaders.len)
		ptrs := unsafe.Slice((**C.metapb_Peer)(unsafe.Pointer(src.region_leaders.data)), length)
		out.RegionLeaders = make([]*metapbproto.Peer, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.RegionLeaders = append(out.RegionLeaders, metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(ptr))))
		}
	}
	if src.buckets.data != nil && src.buckets.len > 0 {
		length := int(src.buckets.len)
		ptrs := unsafe.Slice((**C.metapb_Buckets)(unsafe.Pointer(src.buckets.data)), length)
		out.Buckets = make([]*metapbproto.Buckets, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Buckets = append(out.Buckets, metapbffi.FromReprBucketsGenerated((*metapbffi.Buckets)(unsafe.Pointer(ptr))))
		}
	}
	if src.down_peers.data != nil && src.down_peers.len > 0 {
		length := int(src.down_peers.len)
		ptrs := unsafe.Slice((**PeersStats)(unsafe.Pointer(src.down_peers.data)), length)
		out.DownPeers = make([]*pdpbproto.PeersStats, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.DownPeers = append(out.DownPeers, FromReprPeersStatsGenerated(ptr))
		}
	}
	if src.pending_peers.data != nil && src.pending_peers.len > 0 {
		length := int(src.pending_peers.len)
		ptrs := unsafe.Slice((**Peers)(unsafe.Pointer(src.pending_peers.data)), length)
		out.PendingPeers = make([]*pdpbproto.Peers, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.PendingPeers = append(out.PendingPeers, FromReprPeersGenerated(ptr))
		}
	}
	return out
}

func NewReprTimeIntervalGenerated(arena *runtime.Arena, src *pdpbproto.TimeInterval) *TimeInterval {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TimeInterval)(arena.AllocZero(uintptr(C.sizeof_pdpb_TimeInterval)))
	IntoReprTimeIntervalGenerated(arena, ptr, src)
	return ptr
}

func IntoReprTimeIntervalGenerated(arena *runtime.Arena, dst *TimeInterval, src *pdpbproto.TimeInterval) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.start_timestamp = C.uint64_t(src.GetStartTimestamp())
	dst.end_timestamp = C.uint64_t(src.GetEndTimestamp())
}

func FromReprTimeIntervalGenerated(src *TimeInterval) *pdpbproto.TimeInterval {
	if src == nil {
		return nil
	}
	out := &pdpbproto.TimeInterval{}
	out.StartTimestamp = uint64(src.start_timestamp)
	out.EndTimestamp = uint64(src.end_timestamp)
	return out
}

func NewReprTimestampGenerated(arena *runtime.Arena, src *pdpbproto.Timestamp) *Timestamp {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Timestamp)(arena.AllocZero(uintptr(C.sizeof_pdpb_Timestamp)))
	IntoReprTimestampGenerated(arena, ptr, src)
	return ptr
}

func IntoReprTimestampGenerated(arena *runtime.Arena, dst *Timestamp, src *pdpbproto.Timestamp) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.physical = C.int64_t(src.GetPhysical())
	dst.logical = C.int64_t(src.GetLogical())
	dst.suffix_bits = C.uint32_t(src.GetSuffixBits())
}

func FromReprTimestampGenerated(src *Timestamp) *pdpbproto.Timestamp {
	if src == nil {
		return nil
	}
	out := &pdpbproto.Timestamp{}
	out.Physical = int64(src.physical)
	out.Logical = int64(src.logical)
	out.SuffixBits = uint32(src.suffix_bits)
	return out
}

func NewReprTransferLeaderGenerated(arena *runtime.Arena, src *pdpbproto.TransferLeader) *TransferLeader {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TransferLeader)(arena.AllocZero(uintptr(C.sizeof_pdpb_TransferLeader)))
	IntoReprTransferLeaderGenerated(arena, ptr, src)
	return ptr
}

func IntoReprTransferLeaderGenerated(arena *runtime.Arena, dst *TransferLeader, src *pdpbproto.TransferLeader) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetPeer(); value != nil {
		dst.peer = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
	} else {
		dst.peer = nil
	}
	if values := src.GetPeers(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.metapb_Peer)(nil)))
		array := unsafe.Slice((**C.metapb_Peer)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
		}
		dst.peers.data = (**C.metapb_Peer)(ptr)
		dst.peers.len = C.size_t(len(values))
		dst.peers.cap = C.size_t(len(values))
	}
}

func FromReprTransferLeaderGenerated(src *TransferLeader) *pdpbproto.TransferLeader {
	if src == nil {
		return nil
	}
	out := &pdpbproto.TransferLeader{}
	if src.peer != nil {
		out.Peer = metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(src.peer)))
	}
	if src.peers.data != nil && src.peers.len > 0 {
		length := int(src.peers.len)
		ptrs := unsafe.Slice((**C.metapb_Peer)(unsafe.Pointer(src.peers.data)), length)
		out.Peers = make([]*metapbproto.Peer, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Peers = append(out.Peers, metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(ptr))))
		}
	}
	return out
}

func NewReprTsoRequestGenerated(arena *runtime.Arena, src *pdpbproto.TsoRequest) *TsoRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TsoRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_TsoRequest)))
	IntoReprTsoRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprTsoRequestGenerated(arena *runtime.Arena, dst *TsoRequest, src *pdpbproto.TsoRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.count = C.uint32_t(src.GetCount())
	if data, length := arena.AllocString(src.GetDcLocation()); length > 0 {
		dst.dc_location.data = (*C.char)(data)
		dst.dc_location.len = C.size_t(length)
	}
}

func FromReprTsoRequestGenerated(src *TsoRequest) *pdpbproto.TsoRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.TsoRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.Count = uint32(src.count)
	out.DcLocation = runtime.StringFrom(unsafe.Pointer(src.dc_location.data), int(src.dc_location.len))
	return out
}

func NewReprTsoResponseGenerated(arena *runtime.Arena, src *pdpbproto.TsoResponse) *TsoResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TsoResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_TsoResponse)))
	IntoReprTsoResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprTsoResponseGenerated(arena *runtime.Arena, dst *TsoResponse, src *pdpbproto.TsoResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.count = C.uint32_t(src.GetCount())
	if value := src.GetTimestamp(); value != nil {
		dst.timestamp = NewReprTimestampGenerated(arena, value)
	} else {
		dst.timestamp = nil
	}
}

func FromReprTsoResponseGenerated(src *TsoResponse) *pdpbproto.TsoResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.TsoResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	out.Count = uint32(src.count)
	if src.timestamp != nil {
		out.Timestamp = FromReprTimestampGenerated(src.timestamp)
	}
	return out
}

func NewReprUpdateGCSafePointRequestGenerated(arena *runtime.Arena, src *pdpbproto.UpdateGCSafePointRequest) *UpdateGCSafePointRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*UpdateGCSafePointRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_UpdateGCSafePointRequest)))
	IntoReprUpdateGCSafePointRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprUpdateGCSafePointRequestGenerated(arena *runtime.Arena, dst *UpdateGCSafePointRequest, src *pdpbproto.UpdateGCSafePointRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.safe_point = C.uint64_t(src.GetSafePoint())
}

func FromReprUpdateGCSafePointRequestGenerated(src *UpdateGCSafePointRequest) *pdpbproto.UpdateGCSafePointRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.UpdateGCSafePointRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.SafePoint = uint64(src.safe_point)
	return out
}

func NewReprUpdateGCSafePointResponseGenerated(arena *runtime.Arena, src *pdpbproto.UpdateGCSafePointResponse) *UpdateGCSafePointResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*UpdateGCSafePointResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_UpdateGCSafePointResponse)))
	IntoReprUpdateGCSafePointResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprUpdateGCSafePointResponseGenerated(arena *runtime.Arena, dst *UpdateGCSafePointResponse, src *pdpbproto.UpdateGCSafePointResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.new_safe_point = C.uint64_t(src.GetNewSafePoint())
}

func FromReprUpdateGCSafePointResponseGenerated(src *UpdateGCSafePointResponse) *pdpbproto.UpdateGCSafePointResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.UpdateGCSafePointResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	out.NewSafePoint = uint64(src.new_safe_point)
	return out
}

func NewReprUpdateGCSafePointV2RequestGenerated(arena *runtime.Arena, src *pdpbproto.UpdateGCSafePointV2Request) *UpdateGCSafePointV2Request {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*UpdateGCSafePointV2Request)(arena.AllocZero(uintptr(C.sizeof_pdpb_UpdateGCSafePointV2Request)))
	IntoReprUpdateGCSafePointV2RequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprUpdateGCSafePointV2RequestGenerated(arena *runtime.Arena, dst *UpdateGCSafePointV2Request, src *pdpbproto.UpdateGCSafePointV2Request) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.keyspace_id = C.uint32_t(src.GetKeyspaceId())
	dst.safe_point = C.uint64_t(src.GetSafePoint())
}

func FromReprUpdateGCSafePointV2RequestGenerated(src *UpdateGCSafePointV2Request) *pdpbproto.UpdateGCSafePointV2Request {
	if src == nil {
		return nil
	}
	out := &pdpbproto.UpdateGCSafePointV2Request{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.KeyspaceId = uint32(src.keyspace_id)
	out.SafePoint = uint64(src.safe_point)
	return out
}

func NewReprUpdateGCSafePointV2ResponseGenerated(arena *runtime.Arena, src *pdpbproto.UpdateGCSafePointV2Response) *UpdateGCSafePointV2Response {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*UpdateGCSafePointV2Response)(arena.AllocZero(uintptr(C.sizeof_pdpb_UpdateGCSafePointV2Response)))
	IntoReprUpdateGCSafePointV2ResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprUpdateGCSafePointV2ResponseGenerated(arena *runtime.Arena, dst *UpdateGCSafePointV2Response, src *pdpbproto.UpdateGCSafePointV2Response) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.new_safe_point = C.uint64_t(src.GetNewSafePoint())
}

func FromReprUpdateGCSafePointV2ResponseGenerated(src *UpdateGCSafePointV2Response) *pdpbproto.UpdateGCSafePointV2Response {
	if src == nil {
		return nil
	}
	out := &pdpbproto.UpdateGCSafePointV2Response{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	out.NewSafePoint = uint64(src.new_safe_point)
	return out
}

func NewReprUpdateServiceGCSafePointRequestGenerated(arena *runtime.Arena, src *pdpbproto.UpdateServiceGCSafePointRequest) *UpdateServiceGCSafePointRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*UpdateServiceGCSafePointRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_UpdateServiceGCSafePointRequest)))
	IntoReprUpdateServiceGCSafePointRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprUpdateServiceGCSafePointRequestGenerated(arena *runtime.Arena, dst *UpdateServiceGCSafePointRequest, src *pdpbproto.UpdateServiceGCSafePointRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if data, length := arena.AllocBytes(src.GetServiceId()); length > 0 {
		dst.service_id.data = (*C.uint8_t)(data)
		dst.service_id.len = C.size_t(length)
	}
	dst.TTL = C.int64_t(src.GetTTL())
	dst.safe_point = C.uint64_t(src.GetSafePoint())
}

func FromReprUpdateServiceGCSafePointRequestGenerated(src *UpdateServiceGCSafePointRequest) *pdpbproto.UpdateServiceGCSafePointRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.UpdateServiceGCSafePointRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.ServiceId = runtime.BytesFrom(unsafe.Pointer(src.service_id.data), int(src.service_id.len))
	out.TTL = int64(src.TTL)
	out.SafePoint = uint64(src.safe_point)
	return out
}

func NewReprUpdateServiceGCSafePointResponseGenerated(arena *runtime.Arena, src *pdpbproto.UpdateServiceGCSafePointResponse) *UpdateServiceGCSafePointResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*UpdateServiceGCSafePointResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_UpdateServiceGCSafePointResponse)))
	IntoReprUpdateServiceGCSafePointResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprUpdateServiceGCSafePointResponseGenerated(arena *runtime.Arena, dst *UpdateServiceGCSafePointResponse, src *pdpbproto.UpdateServiceGCSafePointResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if data, length := arena.AllocBytes(src.GetServiceId()); length > 0 {
		dst.service_id.data = (*C.uint8_t)(data)
		dst.service_id.len = C.size_t(length)
	}
	dst.TTL = C.int64_t(src.GetTTL())
	dst.min_safe_point = C.uint64_t(src.GetMinSafePoint())
}

func FromReprUpdateServiceGCSafePointResponseGenerated(src *UpdateServiceGCSafePointResponse) *pdpbproto.UpdateServiceGCSafePointResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.UpdateServiceGCSafePointResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	out.ServiceId = runtime.BytesFrom(unsafe.Pointer(src.service_id.data), int(src.service_id.len))
	out.TTL = int64(src.TTL)
	out.MinSafePoint = uint64(src.min_safe_point)
	return out
}

func NewReprUpdateServiceSafePointV2RequestGenerated(arena *runtime.Arena, src *pdpbproto.UpdateServiceSafePointV2Request) *UpdateServiceSafePointV2Request {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*UpdateServiceSafePointV2Request)(arena.AllocZero(uintptr(C.sizeof_pdpb_UpdateServiceSafePointV2Request)))
	IntoReprUpdateServiceSafePointV2RequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprUpdateServiceSafePointV2RequestGenerated(arena *runtime.Arena, dst *UpdateServiceSafePointV2Request, src *pdpbproto.UpdateServiceSafePointV2Request) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.keyspace_id = C.uint32_t(src.GetKeyspaceId())
	if data, length := arena.AllocBytes(src.GetServiceId()); length > 0 {
		dst.service_id.data = (*C.uint8_t)(data)
		dst.service_id.len = C.size_t(length)
	}
	dst.safe_point = C.uint64_t(src.GetSafePoint())
	dst.ttl = C.int64_t(src.GetTtl())
}

func FromReprUpdateServiceSafePointV2RequestGenerated(src *UpdateServiceSafePointV2Request) *pdpbproto.UpdateServiceSafePointV2Request {
	if src == nil {
		return nil
	}
	out := &pdpbproto.UpdateServiceSafePointV2Request{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.KeyspaceId = uint32(src.keyspace_id)
	out.ServiceId = runtime.BytesFrom(unsafe.Pointer(src.service_id.data), int(src.service_id.len))
	out.SafePoint = uint64(src.safe_point)
	out.Ttl = int64(src.ttl)
	return out
}

func NewReprUpdateServiceSafePointV2ResponseGenerated(arena *runtime.Arena, src *pdpbproto.UpdateServiceSafePointV2Response) *UpdateServiceSafePointV2Response {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*UpdateServiceSafePointV2Response)(arena.AllocZero(uintptr(C.sizeof_pdpb_UpdateServiceSafePointV2Response)))
	IntoReprUpdateServiceSafePointV2ResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprUpdateServiceSafePointV2ResponseGenerated(arena *runtime.Arena, dst *UpdateServiceSafePointV2Response, src *pdpbproto.UpdateServiceSafePointV2Response) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if data, length := arena.AllocBytes(src.GetServiceId()); length > 0 {
		dst.service_id.data = (*C.uint8_t)(data)
		dst.service_id.len = C.size_t(length)
	}
	dst.ttl = C.int64_t(src.GetTtl())
	dst.min_safe_point = C.uint64_t(src.GetMinSafePoint())
}

func FromReprUpdateServiceSafePointV2ResponseGenerated(src *UpdateServiceSafePointV2Response) *pdpbproto.UpdateServiceSafePointV2Response {
	if src == nil {
		return nil
	}
	out := &pdpbproto.UpdateServiceSafePointV2Response{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	out.ServiceId = runtime.BytesFrom(unsafe.Pointer(src.service_id.data), int(src.service_id.len))
	out.Ttl = int64(src.ttl)
	out.MinSafePoint = uint64(src.min_safe_point)
	return out
}

func NewReprWatchGCSafePointV2RequestGenerated(arena *runtime.Arena, src *pdpbproto.WatchGCSafePointV2Request) *WatchGCSafePointV2Request {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*WatchGCSafePointV2Request)(arena.AllocZero(uintptr(C.sizeof_pdpb_WatchGCSafePointV2Request)))
	IntoReprWatchGCSafePointV2RequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprWatchGCSafePointV2RequestGenerated(arena *runtime.Arena, dst *WatchGCSafePointV2Request, src *pdpbproto.WatchGCSafePointV2Request) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.revision = C.int64_t(src.GetRevision())
}

func FromReprWatchGCSafePointV2RequestGenerated(src *WatchGCSafePointV2Request) *pdpbproto.WatchGCSafePointV2Request {
	if src == nil {
		return nil
	}
	out := &pdpbproto.WatchGCSafePointV2Request{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.Revision = int64(src.revision)
	return out
}

func NewReprWatchGCSafePointV2ResponseGenerated(arena *runtime.Arena, src *pdpbproto.WatchGCSafePointV2Response) *WatchGCSafePointV2Response {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*WatchGCSafePointV2Response)(arena.AllocZero(uintptr(C.sizeof_pdpb_WatchGCSafePointV2Response)))
	IntoReprWatchGCSafePointV2ResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprWatchGCSafePointV2ResponseGenerated(arena *runtime.Arena, dst *WatchGCSafePointV2Response, src *pdpbproto.WatchGCSafePointV2Response) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if values := src.GetEvents(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*SafePointEvent)(nil)))
		array := unsafe.Slice((**SafePointEvent)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprSafePointEventGenerated(arena, value)
		}
		dst.events.data = (**SafePointEvent)(ptr)
		dst.events.len = C.size_t(len(values))
		dst.events.cap = C.size_t(len(values))
	}
	dst.revision = C.int64_t(src.GetRevision())
}

func FromReprWatchGCSafePointV2ResponseGenerated(src *WatchGCSafePointV2Response) *pdpbproto.WatchGCSafePointV2Response {
	if src == nil {
		return nil
	}
	out := &pdpbproto.WatchGCSafePointV2Response{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.events.data != nil && src.events.len > 0 {
		length := int(src.events.len)
		ptrs := unsafe.Slice((**SafePointEvent)(unsafe.Pointer(src.events.data)), length)
		out.Events = make([]*pdpbproto.SafePointEvent, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Events = append(out.Events, FromReprSafePointEventGenerated(ptr))
		}
	}
	out.Revision = int64(src.revision)
	return out
}

func NewReprWatchGlobalConfigRequestGenerated(arena *runtime.Arena, src *pdpbproto.WatchGlobalConfigRequest) *WatchGlobalConfigRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*WatchGlobalConfigRequest)(arena.AllocZero(uintptr(C.sizeof_pdpb_WatchGlobalConfigRequest)))
	IntoReprWatchGlobalConfigRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprWatchGlobalConfigRequestGenerated(arena *runtime.Arena, dst *WatchGlobalConfigRequest, src *pdpbproto.WatchGlobalConfigRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetConfigPath()); length > 0 {
		dst.config_path.data = (*C.char)(data)
		dst.config_path.len = C.size_t(length)
	}
	dst.revision = C.int64_t(src.GetRevision())
}

func FromReprWatchGlobalConfigRequestGenerated(src *WatchGlobalConfigRequest) *pdpbproto.WatchGlobalConfigRequest {
	if src == nil {
		return nil
	}
	out := &pdpbproto.WatchGlobalConfigRequest{}
	out.ConfigPath = runtime.StringFrom(unsafe.Pointer(src.config_path.data), int(src.config_path.len))
	out.Revision = int64(src.revision)
	return out
}

func NewReprWatchGlobalConfigResponseGenerated(arena *runtime.Arena, src *pdpbproto.WatchGlobalConfigResponse) *WatchGlobalConfigResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*WatchGlobalConfigResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_WatchGlobalConfigResponse)))
	IntoReprWatchGlobalConfigResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprWatchGlobalConfigResponseGenerated(arena *runtime.Arena, dst *WatchGlobalConfigResponse, src *pdpbproto.WatchGlobalConfigResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetChanges(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*GlobalConfigItem)(nil)))
		array := unsafe.Slice((**GlobalConfigItem)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprGlobalConfigItemGenerated(arena, value)
		}
		dst.changes.data = (**GlobalConfigItem)(ptr)
		dst.changes.len = C.size_t(len(values))
		dst.changes.cap = C.size_t(len(values))
	}
	dst.revision = C.int64_t(src.GetRevision())
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
}

func FromReprWatchGlobalConfigResponseGenerated(src *WatchGlobalConfigResponse) *pdpbproto.WatchGlobalConfigResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.WatchGlobalConfigResponse{}
	if src.changes.data != nil && src.changes.len > 0 {
		length := int(src.changes.len)
		ptrs := unsafe.Slice((**GlobalConfigItem)(unsafe.Pointer(src.changes.data)), length)
		out.Changes = make([]*pdpbproto.GlobalConfigItem, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Changes = append(out.Changes, FromReprGlobalConfigItemGenerated(ptr))
		}
	}
	out.Revision = int64(src.revision)
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	return out
}
