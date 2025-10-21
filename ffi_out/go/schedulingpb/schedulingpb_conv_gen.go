//go:build kvffi_gen
// +build kvffi_gen

package schedulingpb

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"
	metapbffi "github.com/pingcap/kvproto/ffi_out/go/metapb"
	pdpbffi "github.com/pingcap/kvproto/ffi_out/go/pdpb"
	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
	metapbproto "github.com/pingcap/kvproto/pkg/metapb"
	pdpbproto "github.com/pingcap/kvproto/pkg/pdpb"
	schedulingpbproto "github.com/pingcap/kvproto/pkg/schedulingpb"
)

func NewReprAskBatchSplitRequestGenerated(arena *runtime.Arena, src *schedulingpbproto.AskBatchSplitRequest) *AskBatchSplitRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*AskBatchSplitRequest)(arena.AllocZero(uintptr(C.sizeof_schedulingpb_AskBatchSplitRequest)))
	IntoReprAskBatchSplitRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprAskBatchSplitRequestGenerated(arena *runtime.Arena, dst *AskBatchSplitRequest, src *schedulingpbproto.AskBatchSplitRequest) {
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

func FromReprAskBatchSplitRequestGenerated(src *AskBatchSplitRequest) *schedulingpbproto.AskBatchSplitRequest {
	if src == nil {
		return nil
	}
	out := &schedulingpbproto.AskBatchSplitRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	if src.region != nil {
		out.Region = metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(src.region)))
	}
	out.SplitCount = uint32(src.split_count)
	return out
}

func NewReprAskBatchSplitResponseGenerated(arena *runtime.Arena, src *schedulingpbproto.AskBatchSplitResponse) *AskBatchSplitResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*AskBatchSplitResponse)(arena.AllocZero(uintptr(C.sizeof_schedulingpb_AskBatchSplitResponse)))
	IntoReprAskBatchSplitResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprAskBatchSplitResponseGenerated(arena *runtime.Arena, dst *AskBatchSplitResponse, src *schedulingpbproto.AskBatchSplitResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if values := src.GetIds(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.pdpb_SplitID)(nil)))
		array := unsafe.Slice((**C.pdpb_SplitID)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.pdpb_SplitID)(unsafe.Pointer(pdpbffi.NewReprSplitIDGenerated(arena, value)))
		}
		dst.ids.data = (**C.pdpb_SplitID)(ptr)
		dst.ids.len = C.size_t(len(values))
		dst.ids.cap = C.size_t(len(values))
	}
}

func FromReprAskBatchSplitResponseGenerated(src *AskBatchSplitResponse) *schedulingpbproto.AskBatchSplitResponse {
	if src == nil {
		return nil
	}
	out := &schedulingpbproto.AskBatchSplitResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.ids.data != nil && src.ids.len > 0 {
		length := int(src.ids.len)
		ptrs := unsafe.Slice((**C.pdpb_SplitID)(unsafe.Pointer(src.ids.data)), length)
		out.Ids = make([]*pdpbproto.SplitID, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Ids = append(out.Ids, pdpbffi.FromReprSplitIDGenerated((*pdpbffi.SplitID)(unsafe.Pointer(ptr))))
		}
	}
	return out
}

func NewReprErrorGenerated(arena *runtime.Arena, src *schedulingpbproto.Error) *Error {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Error)(arena.AllocZero(uintptr(C.sizeof_schedulingpb_Error)))
	IntoReprErrorGenerated(arena, ptr, src)
	return ptr
}

func IntoReprErrorGenerated(arena *runtime.Arena, dst *Error, src *schedulingpbproto.Error) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.type_field = C.int32_t(int32(src.GetType()))
	if data, length := arena.AllocString(src.GetMessage()); length > 0 {
		dst.message.data = (*C.char)(data)
		dst.message.len = C.size_t(length)
	}
}

func FromReprErrorGenerated(src *Error) *schedulingpbproto.Error {
	if src == nil {
		return nil
	}
	out := &schedulingpbproto.Error{}
	out.Type = schedulingpbproto.ErrorType(int32(src.type_field))
	out.Message = runtime.StringFrom(unsafe.Pointer(src.message.data), int(src.message.len))
	return out
}

func NewReprGetOperatorRequestGenerated(arena *runtime.Arena, src *schedulingpbproto.GetOperatorRequest) *GetOperatorRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetOperatorRequest)(arena.AllocZero(uintptr(C.sizeof_schedulingpb_GetOperatorRequest)))
	IntoReprGetOperatorRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetOperatorRequestGenerated(arena *runtime.Arena, dst *GetOperatorRequest, src *schedulingpbproto.GetOperatorRequest) {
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

func FromReprGetOperatorRequestGenerated(src *GetOperatorRequest) *schedulingpbproto.GetOperatorRequest {
	if src == nil {
		return nil
	}
	out := &schedulingpbproto.GetOperatorRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.RegionId = uint64(src.region_id)
	return out
}

func NewReprGetOperatorResponseGenerated(arena *runtime.Arena, src *schedulingpbproto.GetOperatorResponse) *GetOperatorResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetOperatorResponse)(arena.AllocZero(uintptr(C.sizeof_schedulingpb_GetOperatorResponse)))
	IntoReprGetOperatorResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetOperatorResponseGenerated(arena *runtime.Arena, dst *GetOperatorResponse, src *schedulingpbproto.GetOperatorResponse) {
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

func FromReprGetOperatorResponseGenerated(src *GetOperatorResponse) *schedulingpbproto.GetOperatorResponse {
	if src == nil {
		return nil
	}
	out := &schedulingpbproto.GetOperatorResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	out.RegionId = uint64(src.region_id)
	out.Desc = runtime.BytesFrom(unsafe.Pointer(src.desc.data), int(src.desc.len))
	out.Status = pdpbproto.OperatorStatus(int32(src.status))
	out.Kind = runtime.BytesFrom(unsafe.Pointer(src.kind.data), int(src.kind.len))
	return out
}

func NewReprParticipantGenerated(arena *runtime.Arena, src *schedulingpbproto.Participant) *Participant {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Participant)(arena.AllocZero(uintptr(C.sizeof_schedulingpb_Participant)))
	IntoReprParticipantGenerated(arena, ptr, src)
	return ptr
}

func IntoReprParticipantGenerated(arena *runtime.Arena, dst *Participant, src *schedulingpbproto.Participant) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetName()); length > 0 {
		dst.name.data = (*C.char)(data)
		dst.name.len = C.size_t(length)
	}
	dst.id = C.uint64_t(src.GetId())
	runtime.SetStringSlice(arena, unsafe.Pointer(&dst.listen_urls), src.GetListenUrls())
}

func FromReprParticipantGenerated(src *Participant) *schedulingpbproto.Participant {
	if src == nil {
		return nil
	}
	out := &schedulingpbproto.Participant{}
	out.Name = runtime.StringFrom(unsafe.Pointer(src.name.data), int(src.name.len))
	out.Id = uint64(src.id)
	out.ListenUrls = runtime.CopyStringSlice(unsafe.Pointer(&src.listen_urls))
	return out
}

func NewReprRegionBucketsRequestGenerated(arena *runtime.Arena, src *schedulingpbproto.RegionBucketsRequest) *RegionBucketsRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RegionBucketsRequest)(arena.AllocZero(uintptr(C.sizeof_schedulingpb_RegionBucketsRequest)))
	IntoReprRegionBucketsRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionBucketsRequestGenerated(arena *runtime.Arena, dst *RegionBucketsRequest, src *schedulingpbproto.RegionBucketsRequest) {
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

func FromReprRegionBucketsRequestGenerated(src *RegionBucketsRequest) *schedulingpbproto.RegionBucketsRequest {
	if src == nil {
		return nil
	}
	out := &schedulingpbproto.RegionBucketsRequest{}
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

func NewReprRegionBucketsResponseGenerated(arena *runtime.Arena, src *schedulingpbproto.RegionBucketsResponse) *RegionBucketsResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RegionBucketsResponse)(arena.AllocZero(uintptr(C.sizeof_schedulingpb_RegionBucketsResponse)))
	IntoReprRegionBucketsResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionBucketsResponseGenerated(arena *runtime.Arena, dst *RegionBucketsResponse, src *schedulingpbproto.RegionBucketsResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
}

func FromReprRegionBucketsResponseGenerated(src *RegionBucketsResponse) *schedulingpbproto.RegionBucketsResponse {
	if src == nil {
		return nil
	}
	out := &schedulingpbproto.RegionBucketsResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	return out
}

func NewReprRegionHeartbeatRequestGenerated(arena *runtime.Arena, src *schedulingpbproto.RegionHeartbeatRequest) *RegionHeartbeatRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RegionHeartbeatRequest)(arena.AllocZero(uintptr(C.sizeof_schedulingpb_RegionHeartbeatRequest)))
	IntoReprRegionHeartbeatRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionHeartbeatRequestGenerated(arena *runtime.Arena, dst *RegionHeartbeatRequest, src *schedulingpbproto.RegionHeartbeatRequest) {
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
	dst.term = C.uint64_t(src.GetTerm())
	if values := src.GetDownPeers(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.pdpb_PeerStats)(nil)))
		array := unsafe.Slice((**C.pdpb_PeerStats)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.pdpb_PeerStats)(unsafe.Pointer(pdpbffi.NewReprPeerStatsGenerated(arena, value)))
		}
		dst.down_peers.data = (**C.pdpb_PeerStats)(ptr)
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
	dst.approximate_keys = C.uint64_t(src.GetApproximateKeys())
	if value := src.GetQueryStats(); value != nil {
		dst.query_stats = (*C.pdpb_QueryStats)(unsafe.Pointer(pdpbffi.NewReprQueryStatsGenerated(arena, value)))
	} else {
		dst.query_stats = nil
	}
	if value := src.GetInterval(); value != nil {
		dst.interval = (*C.pdpb_TimeInterval)(unsafe.Pointer(pdpbffi.NewReprTimeIntervalGenerated(arena, value)))
	} else {
		dst.interval = nil
	}
}

func FromReprRegionHeartbeatRequestGenerated(src *RegionHeartbeatRequest) *schedulingpbproto.RegionHeartbeatRequest {
	if src == nil {
		return nil
	}
	out := &schedulingpbproto.RegionHeartbeatRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	if src.region != nil {
		out.Region = metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(src.region)))
	}
	if src.leader != nil {
		out.Leader = metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(src.leader)))
	}
	out.Term = uint64(src.term)
	if src.down_peers.data != nil && src.down_peers.len > 0 {
		length := int(src.down_peers.len)
		ptrs := unsafe.Slice((**C.pdpb_PeerStats)(unsafe.Pointer(src.down_peers.data)), length)
		out.DownPeers = make([]*pdpbproto.PeerStats, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.DownPeers = append(out.DownPeers, pdpbffi.FromReprPeerStatsGenerated((*pdpbffi.PeerStats)(unsafe.Pointer(ptr))))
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
	out.ApproximateKeys = uint64(src.approximate_keys)
	if src.query_stats != nil {
		out.QueryStats = pdpbffi.FromReprQueryStatsGenerated((*pdpbffi.QueryStats)(unsafe.Pointer(src.query_stats)))
	}
	if src.interval != nil {
		out.Interval = pdpbffi.FromReprTimeIntervalGenerated((*pdpbffi.TimeInterval)(unsafe.Pointer(src.interval)))
	}
	return out
}

func NewReprRegionHeartbeatResponseGenerated(arena *runtime.Arena, src *schedulingpbproto.RegionHeartbeatResponse) *RegionHeartbeatResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RegionHeartbeatResponse)(arena.AllocZero(uintptr(C.sizeof_schedulingpb_RegionHeartbeatResponse)))
	IntoReprRegionHeartbeatResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionHeartbeatResponseGenerated(arena *runtime.Arena, dst *RegionHeartbeatResponse, src *schedulingpbproto.RegionHeartbeatResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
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
	if value := src.GetChangePeer(); value != nil {
		dst.change_peer = (*C.pdpb_ChangePeer)(unsafe.Pointer(pdpbffi.NewReprChangePeerGenerated(arena, value)))
	} else {
		dst.change_peer = nil
	}
	if value := src.GetTransferLeader(); value != nil {
		dst.transfer_leader = (*C.pdpb_TransferLeader)(unsafe.Pointer(pdpbffi.NewReprTransferLeaderGenerated(arena, value)))
	} else {
		dst.transfer_leader = nil
	}
	if value := src.GetMerge(); value != nil {
		dst.merge = (*C.pdpb_Merge)(unsafe.Pointer(pdpbffi.NewReprMergeGenerated(arena, value)))
	} else {
		dst.merge = nil
	}
	if value := src.GetSplitRegion(); value != nil {
		dst.split_region = (*C.pdpb_SplitRegion)(unsafe.Pointer(pdpbffi.NewReprSplitRegionGenerated(arena, value)))
	} else {
		dst.split_region = nil
	}
	if value := src.GetChangePeerV2(); value != nil {
		dst.change_peer_v2 = (*C.pdpb_ChangePeerV2)(unsafe.Pointer(pdpbffi.NewReprChangePeerV2Generated(arena, value)))
	} else {
		dst.change_peer_v2 = nil
	}
	if value := src.GetSwitchWitnesses(); value != nil {
		dst.switch_witnesses = (*C.pdpb_BatchSwitchWitness)(unsafe.Pointer(pdpbffi.NewReprBatchSwitchWitnessGenerated(arena, value)))
	} else {
		dst.switch_witnesses = nil
	}
}

func FromReprRegionHeartbeatResponseGenerated(src *RegionHeartbeatResponse) *schedulingpbproto.RegionHeartbeatResponse {
	if src == nil {
		return nil
	}
	out := &schedulingpbproto.RegionHeartbeatResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	out.RegionId = uint64(src.region_id)
	if src.region_epoch != nil {
		out.RegionEpoch = metapbffi.FromReprRegionEpochGenerated((*metapbffi.RegionEpoch)(unsafe.Pointer(src.region_epoch)))
	}
	if src.target_peer != nil {
		out.TargetPeer = metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(src.target_peer)))
	}
	if src.change_peer != nil {
		out.ChangePeer = pdpbffi.FromReprChangePeerGenerated((*pdpbffi.ChangePeer)(unsafe.Pointer(src.change_peer)))
	}
	if src.transfer_leader != nil {
		out.TransferLeader = pdpbffi.FromReprTransferLeaderGenerated((*pdpbffi.TransferLeader)(unsafe.Pointer(src.transfer_leader)))
	}
	if src.merge != nil {
		out.Merge = pdpbffi.FromReprMergeGenerated((*pdpbffi.Merge)(unsafe.Pointer(src.merge)))
	}
	if src.split_region != nil {
		out.SplitRegion = pdpbffi.FromReprSplitRegionGenerated((*pdpbffi.SplitRegion)(unsafe.Pointer(src.split_region)))
	}
	if src.change_peer_v2 != nil {
		out.ChangePeerV2 = pdpbffi.FromReprChangePeerV2Generated((*pdpbffi.ChangePeerV2)(unsafe.Pointer(src.change_peer_v2)))
	}
	if src.switch_witnesses != nil {
		out.SwitchWitnesses = pdpbffi.FromReprBatchSwitchWitnessGenerated((*pdpbffi.BatchSwitchWitness)(unsafe.Pointer(src.switch_witnesses)))
	}
	return out
}

func NewReprRequestHeaderGenerated(arena *runtime.Arena, src *schedulingpbproto.RequestHeader) *RequestHeader {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RequestHeader)(arena.AllocZero(uintptr(C.sizeof_schedulingpb_RequestHeader)))
	IntoReprRequestHeaderGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRequestHeaderGenerated(arena *runtime.Arena, dst *RequestHeader, src *schedulingpbproto.RequestHeader) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.cluster_id = C.uint64_t(src.GetClusterId())
	dst.sender_id = C.uint64_t(src.GetSenderId())
}

func FromReprRequestHeaderGenerated(src *RequestHeader) *schedulingpbproto.RequestHeader {
	if src == nil {
		return nil
	}
	out := &schedulingpbproto.RequestHeader{}
	out.ClusterId = uint64(src.cluster_id)
	out.SenderId = uint64(src.sender_id)
	return out
}

func NewReprResponseHeaderGenerated(arena *runtime.Arena, src *schedulingpbproto.ResponseHeader) *ResponseHeader {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ResponseHeader)(arena.AllocZero(uintptr(C.sizeof_schedulingpb_ResponseHeader)))
	IntoReprResponseHeaderGenerated(arena, ptr, src)
	return ptr
}

func IntoReprResponseHeaderGenerated(arena *runtime.Arena, dst *ResponseHeader, src *schedulingpbproto.ResponseHeader) {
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

func FromReprResponseHeaderGenerated(src *ResponseHeader) *schedulingpbproto.ResponseHeader {
	if src == nil {
		return nil
	}
	out := &schedulingpbproto.ResponseHeader{}
	out.ClusterId = uint64(src.cluster_id)
	if src.error != nil {
		out.Error = FromReprErrorGenerated(src.error)
	}
	return out
}

func NewReprScatterRegionsRequestGenerated(arena *runtime.Arena, src *schedulingpbproto.ScatterRegionsRequest) *ScatterRegionsRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ScatterRegionsRequest)(arena.AllocZero(uintptr(C.sizeof_schedulingpb_ScatterRegionsRequest)))
	IntoReprScatterRegionsRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprScatterRegionsRequestGenerated(arena *runtime.Arena, dst *ScatterRegionsRequest, src *schedulingpbproto.ScatterRegionsRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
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

func FromReprScatterRegionsRequestGenerated(src *ScatterRegionsRequest) *schedulingpbproto.ScatterRegionsRequest {
	if src == nil {
		return nil
	}
	out := &schedulingpbproto.ScatterRegionsRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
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

func NewReprScatterRegionsResponseGenerated(arena *runtime.Arena, src *schedulingpbproto.ScatterRegionsResponse) *ScatterRegionsResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ScatterRegionsResponse)(arena.AllocZero(uintptr(C.sizeof_schedulingpb_ScatterRegionsResponse)))
	IntoReprScatterRegionsResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprScatterRegionsResponseGenerated(arena *runtime.Arena, dst *ScatterRegionsResponse, src *schedulingpbproto.ScatterRegionsResponse) {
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

func FromReprScatterRegionsResponseGenerated(src *ScatterRegionsResponse) *schedulingpbproto.ScatterRegionsResponse {
	if src == nil {
		return nil
	}
	out := &schedulingpbproto.ScatterRegionsResponse{}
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

func NewReprSplitRegionsRequestGenerated(arena *runtime.Arena, src *schedulingpbproto.SplitRegionsRequest) *SplitRegionsRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SplitRegionsRequest)(arena.AllocZero(uintptr(C.sizeof_schedulingpb_SplitRegionsRequest)))
	IntoReprSplitRegionsRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSplitRegionsRequestGenerated(arena *runtime.Arena, dst *SplitRegionsRequest, src *schedulingpbproto.SplitRegionsRequest) {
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

func FromReprSplitRegionsRequestGenerated(src *SplitRegionsRequest) *schedulingpbproto.SplitRegionsRequest {
	if src == nil {
		return nil
	}
	out := &schedulingpbproto.SplitRegionsRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.SplitKeys = runtime.CopyBytesSlice(unsafe.Pointer(&src.split_keys))
	out.RetryLimit = uint64(src.retry_limit)
	return out
}

func NewReprSplitRegionsResponseGenerated(arena *runtime.Arena, src *schedulingpbproto.SplitRegionsResponse) *SplitRegionsResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SplitRegionsResponse)(arena.AllocZero(uintptr(C.sizeof_schedulingpb_SplitRegionsResponse)))
	IntoReprSplitRegionsResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSplitRegionsResponseGenerated(arena *runtime.Arena, dst *SplitRegionsResponse, src *schedulingpbproto.SplitRegionsResponse) {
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

func FromReprSplitRegionsResponseGenerated(src *SplitRegionsResponse) *schedulingpbproto.SplitRegionsResponse {
	if src == nil {
		return nil
	}
	out := &schedulingpbproto.SplitRegionsResponse{}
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

func NewReprStoreHeartbeatRequestGenerated(arena *runtime.Arena, src *schedulingpbproto.StoreHeartbeatRequest) *StoreHeartbeatRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*StoreHeartbeatRequest)(arena.AllocZero(uintptr(C.sizeof_schedulingpb_StoreHeartbeatRequest)))
	IntoReprStoreHeartbeatRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprStoreHeartbeatRequestGenerated(arena *runtime.Arena, dst *StoreHeartbeatRequest, src *schedulingpbproto.StoreHeartbeatRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetStats(); value != nil {
		dst.stats = (*C.pdpb_StoreStats)(unsafe.Pointer(pdpbffi.NewReprStoreStatsGenerated(arena, value)))
	} else {
		dst.stats = nil
	}
}

func FromReprStoreHeartbeatRequestGenerated(src *StoreHeartbeatRequest) *schedulingpbproto.StoreHeartbeatRequest {
	if src == nil {
		return nil
	}
	out := &schedulingpbproto.StoreHeartbeatRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	if src.stats != nil {
		out.Stats = pdpbffi.FromReprStoreStatsGenerated((*pdpbffi.StoreStats)(unsafe.Pointer(src.stats)))
	}
	return out
}

func NewReprStoreHeartbeatResponseGenerated(arena *runtime.Arena, src *schedulingpbproto.StoreHeartbeatResponse) *StoreHeartbeatResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*StoreHeartbeatResponse)(arena.AllocZero(uintptr(C.sizeof_schedulingpb_StoreHeartbeatResponse)))
	IntoReprStoreHeartbeatResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprStoreHeartbeatResponseGenerated(arena *runtime.Arena, dst *StoreHeartbeatResponse, src *schedulingpbproto.StoreHeartbeatResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if data, length := arena.AllocString(src.GetClusterVersion()); length > 0 {
		dst.cluster_version.data = (*C.char)(data)
		dst.cluster_version.len = C.size_t(length)
	}
}

func FromReprStoreHeartbeatResponseGenerated(src *StoreHeartbeatResponse) *schedulingpbproto.StoreHeartbeatResponse {
	if src == nil {
		return nil
	}
	out := &schedulingpbproto.StoreHeartbeatResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	out.ClusterVersion = runtime.StringFrom(unsafe.Pointer(src.cluster_version.data), int(src.cluster_version.len))
	return out
}
