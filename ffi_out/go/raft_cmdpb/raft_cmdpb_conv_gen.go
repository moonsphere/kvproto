//go:build kvffi_gen
// +build kvffi_gen

package raft_cmdpb

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"
	eraftpbffi "github.com/pingcap/kvproto/ffi_out/go/eraftpb"
	errorpbffi "github.com/pingcap/kvproto/ffi_out/go/errorpb"
	import_sstpbffi "github.com/pingcap/kvproto/ffi_out/go/import_sstpb"
	kvrpcpbffi "github.com/pingcap/kvproto/ffi_out/go/kvrpcpb"
	metapbffi "github.com/pingcap/kvproto/ffi_out/go/metapb"
	raft_serverpbffi "github.com/pingcap/kvproto/ffi_out/go/raft_serverpb"
	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
	eraftpbproto "github.com/pingcap/kvproto/pkg/eraftpb"
	kvrpcpbproto "github.com/pingcap/kvproto/pkg/kvrpcpb"
	metapbproto "github.com/pingcap/kvproto/pkg/metapb"
	raft_cmdpbproto "github.com/pingcap/kvproto/pkg/raft_cmdpb"
)

func NewReprAdminRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.AdminRequest) *AdminRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*AdminRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_AdminRequest)))
	IntoReprAdminRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprAdminRequestGenerated(arena *runtime.Arena, dst *AdminRequest, src *raft_cmdpbproto.AdminRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.cmd_type = C.int32_t(int32(src.GetCmdType()))
	if value := src.GetChangePeer(); value != nil {
		dst.change_peer = NewReprChangePeerRequestGenerated(arena, value)
	} else {
		dst.change_peer = nil
	}
	if value := src.GetSplit(); value != nil {
		dst.split = NewReprSplitRequestGenerated(arena, value)
	} else {
		dst.split = nil
	}
	if value := src.GetCompactLog(); value != nil {
		dst.compact_log = NewReprCompactLogRequestGenerated(arena, value)
	} else {
		dst.compact_log = nil
	}
	if value := src.GetTransferLeader(); value != nil {
		dst.transfer_leader = NewReprTransferLeaderRequestGenerated(arena, value)
	} else {
		dst.transfer_leader = nil
	}
	if value := src.GetVerifyHash(); value != nil {
		dst.verify_hash = NewReprVerifyHashRequestGenerated(arena, value)
	} else {
		dst.verify_hash = nil
	}
	if value := src.GetPrepareMerge(); value != nil {
		dst.prepare_merge = NewReprPrepareMergeRequestGenerated(arena, value)
	} else {
		dst.prepare_merge = nil
	}
	if value := src.GetCommitMerge(); value != nil {
		dst.commit_merge = NewReprCommitMergeRequestGenerated(arena, value)
	} else {
		dst.commit_merge = nil
	}
	if value := src.GetRollbackMerge(); value != nil {
		dst.rollback_merge = NewReprRollbackMergeRequestGenerated(arena, value)
	} else {
		dst.rollback_merge = nil
	}
	if value := src.GetSplits(); value != nil {
		dst.splits = NewReprBatchSplitRequestGenerated(arena, value)
	} else {
		dst.splits = nil
	}
	if value := src.GetChangePeerV2(); value != nil {
		dst.change_peer_v2 = NewReprChangePeerV2RequestGenerated(arena, value)
	} else {
		dst.change_peer_v2 = nil
	}
	if value := src.GetComputeHash(); value != nil {
		dst.compute_hash = NewReprComputeHashRequestGenerated(arena, value)
	} else {
		dst.compute_hash = nil
	}
	if value := src.GetPrepareFlashback(); value != nil {
		dst.prepare_flashback = NewReprPrepareFlashbackRequestGenerated(arena, value)
	} else {
		dst.prepare_flashback = nil
	}
	if value := src.GetFinishFlashback(); value != nil {
		dst.finish_flashback = NewReprFinishFlashbackRequestGenerated(arena, value)
	} else {
		dst.finish_flashback = nil
	}
	if value := src.GetSwitchWitnesses(); value != nil {
		dst.switch_witnesses = NewReprBatchSwitchWitnessRequestGenerated(arena, value)
	} else {
		dst.switch_witnesses = nil
	}
	if value := src.GetUpdateGcPeers(); value != nil {
		dst.update_gc_peers = NewReprUpdateGcPeerRequestGenerated(arena, value)
	} else {
		dst.update_gc_peers = nil
	}
}

func FromReprAdminRequestGenerated(src *AdminRequest) *raft_cmdpbproto.AdminRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.AdminRequest{}
	out.CmdType = raft_cmdpbproto.AdminCmdType(int32(src.cmd_type))
	if src.change_peer != nil {
		out.ChangePeer = FromReprChangePeerRequestGenerated(src.change_peer)
	}
	if src.split != nil {
		out.Split = FromReprSplitRequestGenerated(src.split)
	}
	if src.compact_log != nil {
		out.CompactLog = FromReprCompactLogRequestGenerated(src.compact_log)
	}
	if src.transfer_leader != nil {
		out.TransferLeader = FromReprTransferLeaderRequestGenerated(src.transfer_leader)
	}
	if src.verify_hash != nil {
		out.VerifyHash = FromReprVerifyHashRequestGenerated(src.verify_hash)
	}
	if src.prepare_merge != nil {
		out.PrepareMerge = FromReprPrepareMergeRequestGenerated(src.prepare_merge)
	}
	if src.commit_merge != nil {
		out.CommitMerge = FromReprCommitMergeRequestGenerated(src.commit_merge)
	}
	if src.rollback_merge != nil {
		out.RollbackMerge = FromReprRollbackMergeRequestGenerated(src.rollback_merge)
	}
	if src.splits != nil {
		out.Splits = FromReprBatchSplitRequestGenerated(src.splits)
	}
	if src.change_peer_v2 != nil {
		out.ChangePeerV2 = FromReprChangePeerV2RequestGenerated(src.change_peer_v2)
	}
	if src.compute_hash != nil {
		out.ComputeHash = FromReprComputeHashRequestGenerated(src.compute_hash)
	}
	if src.prepare_flashback != nil {
		out.PrepareFlashback = FromReprPrepareFlashbackRequestGenerated(src.prepare_flashback)
	}
	if src.finish_flashback != nil {
		out.FinishFlashback = FromReprFinishFlashbackRequestGenerated(src.finish_flashback)
	}
	if src.switch_witnesses != nil {
		out.SwitchWitnesses = FromReprBatchSwitchWitnessRequestGenerated(src.switch_witnesses)
	}
	if src.update_gc_peers != nil {
		out.UpdateGcPeers = FromReprUpdateGcPeerRequestGenerated(src.update_gc_peers)
	}
	return out
}

func NewReprAdminResponseGenerated(arena *runtime.Arena, src *raft_cmdpbproto.AdminResponse) *AdminResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*AdminResponse)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_AdminResponse)))
	IntoReprAdminResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprAdminResponseGenerated(arena *runtime.Arena, dst *AdminResponse, src *raft_cmdpbproto.AdminResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.cmd_type = C.int32_t(int32(src.GetCmdType()))
	if value := src.GetChangePeer(); value != nil {
		dst.change_peer = NewReprChangePeerResponseGenerated(arena, value)
	} else {
		dst.change_peer = nil
	}
	if value := src.GetSplit(); value != nil {
		dst.split = NewReprSplitResponseGenerated(arena, value)
	} else {
		dst.split = nil
	}
	if value := src.GetCompactLog(); value != nil {
		dst.compact_log = NewReprCompactLogResponseGenerated(arena, value)
	} else {
		dst.compact_log = nil
	}
	if value := src.GetTransferLeader(); value != nil {
		dst.transfer_leader = NewReprTransferLeaderResponseGenerated(arena, value)
	} else {
		dst.transfer_leader = nil
	}
	if value := src.GetVerifyHash(); value != nil {
		dst.verify_hash = NewReprVerifyHashResponseGenerated(arena, value)
	} else {
		dst.verify_hash = nil
	}
	if value := src.GetPrepareMerge(); value != nil {
		dst.prepare_merge = NewReprPrepareMergeResponseGenerated(arena, value)
	} else {
		dst.prepare_merge = nil
	}
	if value := src.GetCommitMerge(); value != nil {
		dst.commit_merge = NewReprCommitMergeResponseGenerated(arena, value)
	} else {
		dst.commit_merge = nil
	}
	if value := src.GetRollbackMerge(); value != nil {
		dst.rollback_merge = NewReprRollbackMergeResponseGenerated(arena, value)
	} else {
		dst.rollback_merge = nil
	}
	if value := src.GetSplits(); value != nil {
		dst.splits = NewReprBatchSplitResponseGenerated(arena, value)
	} else {
		dst.splits = nil
	}
	if value := src.GetChangePeerV2(); value != nil {
		dst.change_peer_v2 = NewReprChangePeerV2ResponseGenerated(arena, value)
	} else {
		dst.change_peer_v2 = nil
	}
	if value := src.GetPrepareFlashback(); value != nil {
		dst.prepare_flashback = NewReprPrepareFlashbackResponseGenerated(arena, value)
	} else {
		dst.prepare_flashback = nil
	}
	if value := src.GetFinishFlashback(); value != nil {
		dst.finish_flashback = NewReprFinishFlashbackResponseGenerated(arena, value)
	} else {
		dst.finish_flashback = nil
	}
	if value := src.GetSwitchWitnesses(); value != nil {
		dst.switch_witnesses = NewReprBatchSwitchWitnessResponseGenerated(arena, value)
	} else {
		dst.switch_witnesses = nil
	}
}

func FromReprAdminResponseGenerated(src *AdminResponse) *raft_cmdpbproto.AdminResponse {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.AdminResponse{}
	out.CmdType = raft_cmdpbproto.AdminCmdType(int32(src.cmd_type))
	if src.change_peer != nil {
		out.ChangePeer = FromReprChangePeerResponseGenerated(src.change_peer)
	}
	if src.split != nil {
		out.Split = FromReprSplitResponseGenerated(src.split)
	}
	if src.compact_log != nil {
		out.CompactLog = FromReprCompactLogResponseGenerated(src.compact_log)
	}
	if src.transfer_leader != nil {
		out.TransferLeader = FromReprTransferLeaderResponseGenerated(src.transfer_leader)
	}
	if src.verify_hash != nil {
		out.VerifyHash = FromReprVerifyHashResponseGenerated(src.verify_hash)
	}
	if src.prepare_merge != nil {
		out.PrepareMerge = FromReprPrepareMergeResponseGenerated(src.prepare_merge)
	}
	if src.commit_merge != nil {
		out.CommitMerge = FromReprCommitMergeResponseGenerated(src.commit_merge)
	}
	if src.rollback_merge != nil {
		out.RollbackMerge = FromReprRollbackMergeResponseGenerated(src.rollback_merge)
	}
	if src.splits != nil {
		out.Splits = FromReprBatchSplitResponseGenerated(src.splits)
	}
	if src.change_peer_v2 != nil {
		out.ChangePeerV2 = FromReprChangePeerV2ResponseGenerated(src.change_peer_v2)
	}
	if src.prepare_flashback != nil {
		out.PrepareFlashback = FromReprPrepareFlashbackResponseGenerated(src.prepare_flashback)
	}
	if src.finish_flashback != nil {
		out.FinishFlashback = FromReprFinishFlashbackResponseGenerated(src.finish_flashback)
	}
	if src.switch_witnesses != nil {
		out.SwitchWitnesses = FromReprBatchSwitchWitnessResponseGenerated(src.switch_witnesses)
	}
	return out
}

func NewReprBatchSplitRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.BatchSplitRequest) *BatchSplitRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*BatchSplitRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_BatchSplitRequest)))
	IntoReprBatchSplitRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprBatchSplitRequestGenerated(arena *runtime.Arena, dst *BatchSplitRequest, src *raft_cmdpbproto.BatchSplitRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetRequests(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*SplitRequest)(nil)))
		array := unsafe.Slice((**SplitRequest)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprSplitRequestGenerated(arena, value)
		}
		dst.requests.data = (**SplitRequest)(ptr)
		dst.requests.len = C.size_t(len(values))
		dst.requests.cap = C.size_t(len(values))
	}
	dst.right_derive = C.bool(src.GetRightDerive())
	dst.share_source_region_size = C.bool(src.GetShareSourceRegionSize())
}

func FromReprBatchSplitRequestGenerated(src *BatchSplitRequest) *raft_cmdpbproto.BatchSplitRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.BatchSplitRequest{}
	if src.requests.data != nil && src.requests.len > 0 {
		length := int(src.requests.len)
		ptrs := unsafe.Slice((**SplitRequest)(unsafe.Pointer(src.requests.data)), length)
		out.Requests = make([]*raft_cmdpbproto.SplitRequest, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Requests = append(out.Requests, FromReprSplitRequestGenerated(ptr))
		}
	}
	out.RightDerive = bool(src.right_derive)
	out.ShareSourceRegionSize = bool(src.share_source_region_size)
	return out
}

func NewReprBatchSplitResponseGenerated(arena *runtime.Arena, src *raft_cmdpbproto.BatchSplitResponse) *BatchSplitResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*BatchSplitResponse)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_BatchSplitResponse)))
	IntoReprBatchSplitResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprBatchSplitResponseGenerated(arena *runtime.Arena, dst *BatchSplitResponse, src *raft_cmdpbproto.BatchSplitResponse) {
	if arena == nil || dst == nil || src == nil {
		return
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

func FromReprBatchSplitResponseGenerated(src *BatchSplitResponse) *raft_cmdpbproto.BatchSplitResponse {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.BatchSplitResponse{}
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

func NewReprBatchSwitchWitnessRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.BatchSwitchWitnessRequest) *BatchSwitchWitnessRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*BatchSwitchWitnessRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_BatchSwitchWitnessRequest)))
	IntoReprBatchSwitchWitnessRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprBatchSwitchWitnessRequestGenerated(arena *runtime.Arena, dst *BatchSwitchWitnessRequest, src *raft_cmdpbproto.BatchSwitchWitnessRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetSwitchWitnesses(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*SwitchWitnessRequest)(nil)))
		array := unsafe.Slice((**SwitchWitnessRequest)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprSwitchWitnessRequestGenerated(arena, value)
		}
		dst.switch_witnesses.data = (**SwitchWitnessRequest)(ptr)
		dst.switch_witnesses.len = C.size_t(len(values))
		dst.switch_witnesses.cap = C.size_t(len(values))
	}
}

func FromReprBatchSwitchWitnessRequestGenerated(src *BatchSwitchWitnessRequest) *raft_cmdpbproto.BatchSwitchWitnessRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.BatchSwitchWitnessRequest{}
	if src.switch_witnesses.data != nil && src.switch_witnesses.len > 0 {
		length := int(src.switch_witnesses.len)
		ptrs := unsafe.Slice((**SwitchWitnessRequest)(unsafe.Pointer(src.switch_witnesses.data)), length)
		out.SwitchWitnesses = make([]*raft_cmdpbproto.SwitchWitnessRequest, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.SwitchWitnesses = append(out.SwitchWitnesses, FromReprSwitchWitnessRequestGenerated(ptr))
		}
	}
	return out
}

func NewReprBatchSwitchWitnessResponseGenerated(arena *runtime.Arena, src *raft_cmdpbproto.BatchSwitchWitnessResponse) *BatchSwitchWitnessResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*BatchSwitchWitnessResponse)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_BatchSwitchWitnessResponse)))
	IntoReprBatchSwitchWitnessResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprBatchSwitchWitnessResponseGenerated(arena *runtime.Arena, dst *BatchSwitchWitnessResponse, src *raft_cmdpbproto.BatchSwitchWitnessResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprBatchSwitchWitnessResponseGenerated(src *BatchSwitchWitnessResponse) *raft_cmdpbproto.BatchSwitchWitnessResponse {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.BatchSwitchWitnessResponse{}
	return out
}

func NewReprChangePeerRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.ChangePeerRequest) *ChangePeerRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ChangePeerRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_ChangePeerRequest)))
	IntoReprChangePeerRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprChangePeerRequestGenerated(arena *runtime.Arena, dst *ChangePeerRequest, src *raft_cmdpbproto.ChangePeerRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.change_type = C.int32_t(int32(src.GetChangeType()))
	if value := src.GetPeer(); value != nil {
		dst.peer = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
	} else {
		dst.peer = nil
	}
}

func FromReprChangePeerRequestGenerated(src *ChangePeerRequest) *raft_cmdpbproto.ChangePeerRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.ChangePeerRequest{}
	out.ChangeType = eraftpbproto.ConfChangeType(int32(src.change_type))
	if src.peer != nil {
		out.Peer = metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(src.peer)))
	}
	return out
}

func NewReprChangePeerResponseGenerated(arena *runtime.Arena, src *raft_cmdpbproto.ChangePeerResponse) *ChangePeerResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ChangePeerResponse)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_ChangePeerResponse)))
	IntoReprChangePeerResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprChangePeerResponseGenerated(arena *runtime.Arena, dst *ChangePeerResponse, src *raft_cmdpbproto.ChangePeerResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetRegion(); value != nil {
		dst.region = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
	} else {
		dst.region = nil
	}
}

func FromReprChangePeerResponseGenerated(src *ChangePeerResponse) *raft_cmdpbproto.ChangePeerResponse {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.ChangePeerResponse{}
	if src.region != nil {
		out.Region = metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(src.region)))
	}
	return out
}

func NewReprChangePeerV2RequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.ChangePeerV2Request) *ChangePeerV2Request {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ChangePeerV2Request)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_ChangePeerV2Request)))
	IntoReprChangePeerV2RequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprChangePeerV2RequestGenerated(arena *runtime.Arena, dst *ChangePeerV2Request, src *raft_cmdpbproto.ChangePeerV2Request) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetChanges(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*ChangePeerRequest)(nil)))
		array := unsafe.Slice((**ChangePeerRequest)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprChangePeerRequestGenerated(arena, value)
		}
		dst.changes.data = (**ChangePeerRequest)(ptr)
		dst.changes.len = C.size_t(len(values))
		dst.changes.cap = C.size_t(len(values))
	}
}

func FromReprChangePeerV2RequestGenerated(src *ChangePeerV2Request) *raft_cmdpbproto.ChangePeerV2Request {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.ChangePeerV2Request{}
	if src.changes.data != nil && src.changes.len > 0 {
		length := int(src.changes.len)
		ptrs := unsafe.Slice((**ChangePeerRequest)(unsafe.Pointer(src.changes.data)), length)
		out.Changes = make([]*raft_cmdpbproto.ChangePeerRequest, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Changes = append(out.Changes, FromReprChangePeerRequestGenerated(ptr))
		}
	}
	return out
}

func NewReprChangePeerV2ResponseGenerated(arena *runtime.Arena, src *raft_cmdpbproto.ChangePeerV2Response) *ChangePeerV2Response {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ChangePeerV2Response)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_ChangePeerV2Response)))
	IntoReprChangePeerV2ResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprChangePeerV2ResponseGenerated(arena *runtime.Arena, dst *ChangePeerV2Response, src *raft_cmdpbproto.ChangePeerV2Response) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetRegion(); value != nil {
		dst.region = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
	} else {
		dst.region = nil
	}
}

func FromReprChangePeerV2ResponseGenerated(src *ChangePeerV2Response) *raft_cmdpbproto.ChangePeerV2Response {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.ChangePeerV2Response{}
	if src.region != nil {
		out.Region = metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(src.region)))
	}
	return out
}

func NewReprCommitMergeRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.CommitMergeRequest) *CommitMergeRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CommitMergeRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_CommitMergeRequest)))
	IntoReprCommitMergeRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCommitMergeRequestGenerated(arena *runtime.Arena, dst *CommitMergeRequest, src *raft_cmdpbproto.CommitMergeRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetSource(); value != nil {
		dst.source = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
	} else {
		dst.source = nil
	}
	dst.commit = C.uint64_t(src.GetCommit())
	if values := src.GetEntries(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.eraftpb_Entry)(nil)))
		array := unsafe.Slice((**C.eraftpb_Entry)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.eraftpb_Entry)(unsafe.Pointer(eraftpbffi.NewReprEntryGenerated(arena, value)))
		}
		dst.entries.data = (**C.eraftpb_Entry)(ptr)
		dst.entries.len = C.size_t(len(values))
		dst.entries.cap = C.size_t(len(values))
	}
	if value := src.GetSourceState(); value != nil {
		dst.source_state = (*C.raft_serverpb_RegionLocalState)(unsafe.Pointer(raft_serverpbffi.NewReprRegionLocalStateGenerated(arena, value)))
	} else {
		dst.source_state = nil
	}
	if data, length := arena.AllocBytes(src.GetSourceMeta()); length > 0 {
		dst.source_meta.data = (*C.uint8_t)(data)
		dst.source_meta.len = C.size_t(length)
	}
}

func FromReprCommitMergeRequestGenerated(src *CommitMergeRequest) *raft_cmdpbproto.CommitMergeRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.CommitMergeRequest{}
	if src.source != nil {
		out.Source = metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(src.source)))
	}
	out.Commit = uint64(src.commit)
	if src.entries.data != nil && src.entries.len > 0 {
		length := int(src.entries.len)
		ptrs := unsafe.Slice((**C.eraftpb_Entry)(unsafe.Pointer(src.entries.data)), length)
		out.Entries = make([]*eraftpbproto.Entry, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Entries = append(out.Entries, eraftpbffi.FromReprEntryGenerated((*eraftpbffi.Entry)(unsafe.Pointer(ptr))))
		}
	}
	if src.source_state != nil {
		out.SourceState = raft_serverpbffi.FromReprRegionLocalStateGenerated((*raft_serverpbffi.RegionLocalState)(unsafe.Pointer(src.source_state)))
	}
	out.SourceMeta = runtime.BytesFrom(unsafe.Pointer(src.source_meta.data), int(src.source_meta.len))
	return out
}

func NewReprCommitMergeResponseGenerated(arena *runtime.Arena, src *raft_cmdpbproto.CommitMergeResponse) *CommitMergeResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CommitMergeResponse)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_CommitMergeResponse)))
	IntoReprCommitMergeResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCommitMergeResponseGenerated(arena *runtime.Arena, dst *CommitMergeResponse, src *raft_cmdpbproto.CommitMergeResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprCommitMergeResponseGenerated(src *CommitMergeResponse) *raft_cmdpbproto.CommitMergeResponse {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.CommitMergeResponse{}
	return out
}

func NewReprCompactLogRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.CompactLogRequest) *CompactLogRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CompactLogRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_CompactLogRequest)))
	IntoReprCompactLogRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCompactLogRequestGenerated(arena *runtime.Arena, dst *CompactLogRequest, src *raft_cmdpbproto.CompactLogRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.compact_index = C.uint64_t(src.GetCompactIndex())
	dst.compact_term = C.uint64_t(src.GetCompactTerm())
	dst.voter_replicated_index = C.uint64_t(src.GetVoterReplicatedIndex())
}

func FromReprCompactLogRequestGenerated(src *CompactLogRequest) *raft_cmdpbproto.CompactLogRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.CompactLogRequest{}
	out.CompactIndex = uint64(src.compact_index)
	out.CompactTerm = uint64(src.compact_term)
	out.VoterReplicatedIndex = uint64(src.voter_replicated_index)
	return out
}

func NewReprCompactLogResponseGenerated(arena *runtime.Arena, src *raft_cmdpbproto.CompactLogResponse) *CompactLogResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CompactLogResponse)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_CompactLogResponse)))
	IntoReprCompactLogResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCompactLogResponseGenerated(arena *runtime.Arena, dst *CompactLogResponse, src *raft_cmdpbproto.CompactLogResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprCompactLogResponseGenerated(src *CompactLogResponse) *raft_cmdpbproto.CompactLogResponse {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.CompactLogResponse{}
	return out
}

func NewReprComputeHashRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.ComputeHashRequest) *ComputeHashRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ComputeHashRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_ComputeHashRequest)))
	IntoReprComputeHashRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprComputeHashRequestGenerated(arena *runtime.Arena, dst *ComputeHashRequest, src *raft_cmdpbproto.ComputeHashRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetContext()); length > 0 {
		dst.context.data = (*C.uint8_t)(data)
		dst.context.len = C.size_t(length)
	}
}

func FromReprComputeHashRequestGenerated(src *ComputeHashRequest) *raft_cmdpbproto.ComputeHashRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.ComputeHashRequest{}
	out.Context = runtime.BytesFrom(unsafe.Pointer(src.context.data), int(src.context.len))
	return out
}

func NewReprCustomRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.CustomRequest) *CustomRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CustomRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_CustomRequest)))
	IntoReprCustomRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCustomRequestGenerated(arena *runtime.Arena, dst *CustomRequest, src *raft_cmdpbproto.CustomRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetData()); length > 0 {
		dst.data.data = (*C.uint8_t)(data)
		dst.data.len = C.size_t(length)
	}
}

func FromReprCustomRequestGenerated(src *CustomRequest) *raft_cmdpbproto.CustomRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.CustomRequest{}
	out.Data = runtime.BytesFrom(unsafe.Pointer(src.data.data), int(src.data.len))
	return out
}

func NewReprDeleteRangeRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.DeleteRangeRequest) *DeleteRangeRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DeleteRangeRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_DeleteRangeRequest)))
	IntoReprDeleteRangeRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDeleteRangeRequestGenerated(arena *runtime.Arena, dst *DeleteRangeRequest, src *raft_cmdpbproto.DeleteRangeRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetCf()); length > 0 {
		dst.cf.data = (*C.char)(data)
		dst.cf.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetStartKey()); length > 0 {
		dst.start_key.data = (*C.uint8_t)(data)
		dst.start_key.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetEndKey()); length > 0 {
		dst.end_key.data = (*C.uint8_t)(data)
		dst.end_key.len = C.size_t(length)
	}
	dst.notify_only = C.bool(src.GetNotifyOnly())
}

func FromReprDeleteRangeRequestGenerated(src *DeleteRangeRequest) *raft_cmdpbproto.DeleteRangeRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.DeleteRangeRequest{}
	out.Cf = runtime.StringFrom(unsafe.Pointer(src.cf.data), int(src.cf.len))
	out.StartKey = runtime.BytesFrom(unsafe.Pointer(src.start_key.data), int(src.start_key.len))
	out.EndKey = runtime.BytesFrom(unsafe.Pointer(src.end_key.data), int(src.end_key.len))
	out.NotifyOnly = bool(src.notify_only)
	return out
}

func NewReprDeleteRangeResponseGenerated(arena *runtime.Arena, src *raft_cmdpbproto.DeleteRangeResponse) *DeleteRangeResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DeleteRangeResponse)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_DeleteRangeResponse)))
	IntoReprDeleteRangeResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDeleteRangeResponseGenerated(arena *runtime.Arena, dst *DeleteRangeResponse, src *raft_cmdpbproto.DeleteRangeResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprDeleteRangeResponseGenerated(src *DeleteRangeResponse) *raft_cmdpbproto.DeleteRangeResponse {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.DeleteRangeResponse{}
	return out
}

func NewReprDeleteRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.DeleteRequest) *DeleteRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DeleteRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_DeleteRequest)))
	IntoReprDeleteRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDeleteRequestGenerated(arena *runtime.Arena, dst *DeleteRequest, src *raft_cmdpbproto.DeleteRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetCf()); length > 0 {
		dst.cf.data = (*C.char)(data)
		dst.cf.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetKey()); length > 0 {
		dst.key.data = (*C.uint8_t)(data)
		dst.key.len = C.size_t(length)
	}
}

func FromReprDeleteRequestGenerated(src *DeleteRequest) *raft_cmdpbproto.DeleteRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.DeleteRequest{}
	out.Cf = runtime.StringFrom(unsafe.Pointer(src.cf.data), int(src.cf.len))
	out.Key = runtime.BytesFrom(unsafe.Pointer(src.key.data), int(src.key.len))
	return out
}

func NewReprDeleteResponseGenerated(arena *runtime.Arena, src *raft_cmdpbproto.DeleteResponse) *DeleteResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DeleteResponse)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_DeleteResponse)))
	IntoReprDeleteResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDeleteResponseGenerated(arena *runtime.Arena, dst *DeleteResponse, src *raft_cmdpbproto.DeleteResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprDeleteResponseGenerated(src *DeleteResponse) *raft_cmdpbproto.DeleteResponse {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.DeleteResponse{}
	return out
}

func NewReprFinishFlashbackRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.FinishFlashbackRequest) *FinishFlashbackRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*FinishFlashbackRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_FinishFlashbackRequest)))
	IntoReprFinishFlashbackRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprFinishFlashbackRequestGenerated(arena *runtime.Arena, dst *FinishFlashbackRequest, src *raft_cmdpbproto.FinishFlashbackRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprFinishFlashbackRequestGenerated(src *FinishFlashbackRequest) *raft_cmdpbproto.FinishFlashbackRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.FinishFlashbackRequest{}
	return out
}

func NewReprFinishFlashbackResponseGenerated(arena *runtime.Arena, src *raft_cmdpbproto.FinishFlashbackResponse) *FinishFlashbackResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*FinishFlashbackResponse)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_FinishFlashbackResponse)))
	IntoReprFinishFlashbackResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprFinishFlashbackResponseGenerated(arena *runtime.Arena, dst *FinishFlashbackResponse, src *raft_cmdpbproto.FinishFlashbackResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprFinishFlashbackResponseGenerated(src *FinishFlashbackResponse) *raft_cmdpbproto.FinishFlashbackResponse {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.FinishFlashbackResponse{}
	return out
}

func NewReprGetRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.GetRequest) *GetRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_GetRequest)))
	IntoReprGetRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetRequestGenerated(arena *runtime.Arena, dst *GetRequest, src *raft_cmdpbproto.GetRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetCf()); length > 0 {
		dst.cf.data = (*C.char)(data)
		dst.cf.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetKey()); length > 0 {
		dst.key.data = (*C.uint8_t)(data)
		dst.key.len = C.size_t(length)
	}
}

func FromReprGetRequestGenerated(src *GetRequest) *raft_cmdpbproto.GetRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.GetRequest{}
	out.Cf = runtime.StringFrom(unsafe.Pointer(src.cf.data), int(src.cf.len))
	out.Key = runtime.BytesFrom(unsafe.Pointer(src.key.data), int(src.key.len))
	return out
}

func NewReprGetResponseGenerated(arena *runtime.Arena, src *raft_cmdpbproto.GetResponse) *GetResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetResponse)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_GetResponse)))
	IntoReprGetResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetResponseGenerated(arena *runtime.Arena, dst *GetResponse, src *raft_cmdpbproto.GetResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetValue()); length > 0 {
		dst.value.data = (*C.uint8_t)(data)
		dst.value.len = C.size_t(length)
	}
}

func FromReprGetResponseGenerated(src *GetResponse) *raft_cmdpbproto.GetResponse {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.GetResponse{}
	out.Value = runtime.BytesFrom(unsafe.Pointer(src.value.data), int(src.value.len))
	return out
}

func NewReprIngestSSTRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.IngestSSTRequest) *IngestSSTRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*IngestSSTRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_IngestSSTRequest)))
	IntoReprIngestSSTRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprIngestSSTRequestGenerated(arena *runtime.Arena, dst *IngestSSTRequest, src *raft_cmdpbproto.IngestSSTRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetSst(); value != nil {
		dst.sst = (*C.import_sstpb_SSTMeta)(unsafe.Pointer(import_sstpbffi.NewReprSSTMetaGenerated(arena, value)))
	} else {
		dst.sst = nil
	}
}

func FromReprIngestSSTRequestGenerated(src *IngestSSTRequest) *raft_cmdpbproto.IngestSSTRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.IngestSSTRequest{}
	if src.sst != nil {
		out.Sst = import_sstpbffi.FromReprSSTMetaGenerated((*import_sstpbffi.SSTMeta)(unsafe.Pointer(src.sst)))
	}
	return out
}

func NewReprIngestSSTResponseGenerated(arena *runtime.Arena, src *raft_cmdpbproto.IngestSSTResponse) *IngestSSTResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*IngestSSTResponse)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_IngestSSTResponse)))
	IntoReprIngestSSTResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprIngestSSTResponseGenerated(arena *runtime.Arena, dst *IngestSSTResponse, src *raft_cmdpbproto.IngestSSTResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprIngestSSTResponseGenerated(src *IngestSSTResponse) *raft_cmdpbproto.IngestSSTResponse {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.IngestSSTResponse{}
	return out
}

func NewReprPrepareFlashbackRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.PrepareFlashbackRequest) *PrepareFlashbackRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*PrepareFlashbackRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_PrepareFlashbackRequest)))
	IntoReprPrepareFlashbackRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPrepareFlashbackRequestGenerated(arena *runtime.Arena, dst *PrepareFlashbackRequest, src *raft_cmdpbproto.PrepareFlashbackRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.start_ts = C.uint64_t(src.GetStartTs())
}

func FromReprPrepareFlashbackRequestGenerated(src *PrepareFlashbackRequest) *raft_cmdpbproto.PrepareFlashbackRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.PrepareFlashbackRequest{}
	out.StartTs = uint64(src.start_ts)
	return out
}

func NewReprPrepareFlashbackResponseGenerated(arena *runtime.Arena, src *raft_cmdpbproto.PrepareFlashbackResponse) *PrepareFlashbackResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*PrepareFlashbackResponse)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_PrepareFlashbackResponse)))
	IntoReprPrepareFlashbackResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPrepareFlashbackResponseGenerated(arena *runtime.Arena, dst *PrepareFlashbackResponse, src *raft_cmdpbproto.PrepareFlashbackResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprPrepareFlashbackResponseGenerated(src *PrepareFlashbackResponse) *raft_cmdpbproto.PrepareFlashbackResponse {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.PrepareFlashbackResponse{}
	return out
}

func NewReprPrepareMergeRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.PrepareMergeRequest) *PrepareMergeRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*PrepareMergeRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_PrepareMergeRequest)))
	IntoReprPrepareMergeRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPrepareMergeRequestGenerated(arena *runtime.Arena, dst *PrepareMergeRequest, src *raft_cmdpbproto.PrepareMergeRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.min_index = C.uint64_t(src.GetMinIndex())
	if value := src.GetTarget(); value != nil {
		dst.target = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
	} else {
		dst.target = nil
	}
}

func FromReprPrepareMergeRequestGenerated(src *PrepareMergeRequest) *raft_cmdpbproto.PrepareMergeRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.PrepareMergeRequest{}
	out.MinIndex = uint64(src.min_index)
	if src.target != nil {
		out.Target = metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(src.target)))
	}
	return out
}

func NewReprPrepareMergeResponseGenerated(arena *runtime.Arena, src *raft_cmdpbproto.PrepareMergeResponse) *PrepareMergeResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*PrepareMergeResponse)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_PrepareMergeResponse)))
	IntoReprPrepareMergeResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPrepareMergeResponseGenerated(arena *runtime.Arena, dst *PrepareMergeResponse, src *raft_cmdpbproto.PrepareMergeResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprPrepareMergeResponseGenerated(src *PrepareMergeResponse) *raft_cmdpbproto.PrepareMergeResponse {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.PrepareMergeResponse{}
	return out
}

func NewReprPrewriteRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.PrewriteRequest) *PrewriteRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*PrewriteRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_PrewriteRequest)))
	IntoReprPrewriteRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPrewriteRequestGenerated(arena *runtime.Arena, dst *PrewriteRequest, src *raft_cmdpbproto.PrewriteRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetKey()); length > 0 {
		dst.key.data = (*C.uint8_t)(data)
		dst.key.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetValue()); length > 0 {
		dst.value.data = (*C.uint8_t)(data)
		dst.value.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetLock()); length > 0 {
		dst.lock.data = (*C.uint8_t)(data)
		dst.lock.len = C.size_t(length)
	}
}

func FromReprPrewriteRequestGenerated(src *PrewriteRequest) *raft_cmdpbproto.PrewriteRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.PrewriteRequest{}
	out.Key = runtime.BytesFrom(unsafe.Pointer(src.key.data), int(src.key.len))
	out.Value = runtime.BytesFrom(unsafe.Pointer(src.value.data), int(src.value.len))
	out.Lock = runtime.BytesFrom(unsafe.Pointer(src.lock.data), int(src.lock.len))
	return out
}

func NewReprPrewriteResponseGenerated(arena *runtime.Arena, src *raft_cmdpbproto.PrewriteResponse) *PrewriteResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*PrewriteResponse)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_PrewriteResponse)))
	IntoReprPrewriteResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPrewriteResponseGenerated(arena *runtime.Arena, dst *PrewriteResponse, src *raft_cmdpbproto.PrewriteResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprPrewriteResponseGenerated(src *PrewriteResponse) *raft_cmdpbproto.PrewriteResponse {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.PrewriteResponse{}
	return out
}

func NewReprPutRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.PutRequest) *PutRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*PutRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_PutRequest)))
	IntoReprPutRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPutRequestGenerated(arena *runtime.Arena, dst *PutRequest, src *raft_cmdpbproto.PutRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetCf()); length > 0 {
		dst.cf.data = (*C.char)(data)
		dst.cf.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetKey()); length > 0 {
		dst.key.data = (*C.uint8_t)(data)
		dst.key.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetValue()); length > 0 {
		dst.value.data = (*C.uint8_t)(data)
		dst.value.len = C.size_t(length)
	}
}

func FromReprPutRequestGenerated(src *PutRequest) *raft_cmdpbproto.PutRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.PutRequest{}
	out.Cf = runtime.StringFrom(unsafe.Pointer(src.cf.data), int(src.cf.len))
	out.Key = runtime.BytesFrom(unsafe.Pointer(src.key.data), int(src.key.len))
	out.Value = runtime.BytesFrom(unsafe.Pointer(src.value.data), int(src.value.len))
	return out
}

func NewReprPutResponseGenerated(arena *runtime.Arena, src *raft_cmdpbproto.PutResponse) *PutResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*PutResponse)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_PutResponse)))
	IntoReprPutResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPutResponseGenerated(arena *runtime.Arena, dst *PutResponse, src *raft_cmdpbproto.PutResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprPutResponseGenerated(src *PutResponse) *raft_cmdpbproto.PutResponse {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.PutResponse{}
	return out
}

func NewReprRaftCmdRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.RaftCmdRequest) *RaftCmdRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RaftCmdRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_RaftCmdRequest)))
	IntoReprRaftCmdRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRaftCmdRequestGenerated(arena *runtime.Arena, dst *RaftCmdRequest, src *raft_cmdpbproto.RaftCmdRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRaftRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if values := src.GetRequests(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*Request)(nil)))
		array := unsafe.Slice((**Request)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprRequestGenerated(arena, value)
		}
		dst.requests.data = (**Request)(ptr)
		dst.requests.len = C.size_t(len(values))
		dst.requests.cap = C.size_t(len(values))
	}
	if value := src.GetAdminRequest(); value != nil {
		dst.admin_request = NewReprAdminRequestGenerated(arena, value)
	} else {
		dst.admin_request = nil
	}
	if value := src.GetStatusRequest(); value != nil {
		dst.status_request = NewReprStatusRequestGenerated(arena, value)
	} else {
		dst.status_request = nil
	}
	if value := src.GetCustomRequest(); value != nil {
		dst.custom_request = NewReprCustomRequestGenerated(arena, value)
	} else {
		dst.custom_request = nil
	}
}

func FromReprRaftCmdRequestGenerated(src *RaftCmdRequest) *raft_cmdpbproto.RaftCmdRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.RaftCmdRequest{}
	if src.header != nil {
		out.Header = FromReprRaftRequestHeaderGenerated(src.header)
	}
	if src.requests.data != nil && src.requests.len > 0 {
		length := int(src.requests.len)
		ptrs := unsafe.Slice((**Request)(unsafe.Pointer(src.requests.data)), length)
		out.Requests = make([]*raft_cmdpbproto.Request, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Requests = append(out.Requests, FromReprRequestGenerated(ptr))
		}
	}
	if src.admin_request != nil {
		out.AdminRequest = FromReprAdminRequestGenerated(src.admin_request)
	}
	if src.status_request != nil {
		out.StatusRequest = FromReprStatusRequestGenerated(src.status_request)
	}
	if src.custom_request != nil {
		out.CustomRequest = FromReprCustomRequestGenerated(src.custom_request)
	}
	return out
}

func NewReprRaftCmdResponseGenerated(arena *runtime.Arena, src *raft_cmdpbproto.RaftCmdResponse) *RaftCmdResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RaftCmdResponse)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_RaftCmdResponse)))
	IntoReprRaftCmdResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRaftCmdResponseGenerated(arena *runtime.Arena, dst *RaftCmdResponse, src *raft_cmdpbproto.RaftCmdResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRaftResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if values := src.GetResponses(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*Response)(nil)))
		array := unsafe.Slice((**Response)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprResponseGenerated(arena, value)
		}
		dst.responses.data = (**Response)(ptr)
		dst.responses.len = C.size_t(len(values))
		dst.responses.cap = C.size_t(len(values))
	}
	if value := src.GetAdminResponse(); value != nil {
		dst.admin_response = NewReprAdminResponseGenerated(arena, value)
	} else {
		dst.admin_response = nil
	}
	if value := src.GetStatusResponse(); value != nil {
		dst.status_response = NewReprStatusResponseGenerated(arena, value)
	} else {
		dst.status_response = nil
	}
}

func FromReprRaftCmdResponseGenerated(src *RaftCmdResponse) *raft_cmdpbproto.RaftCmdResponse {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.RaftCmdResponse{}
	if src.header != nil {
		out.Header = FromReprRaftResponseHeaderGenerated(src.header)
	}
	if src.responses.data != nil && src.responses.len > 0 {
		length := int(src.responses.len)
		ptrs := unsafe.Slice((**Response)(unsafe.Pointer(src.responses.data)), length)
		out.Responses = make([]*raft_cmdpbproto.Response, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Responses = append(out.Responses, FromReprResponseGenerated(ptr))
		}
	}
	if src.admin_response != nil {
		out.AdminResponse = FromReprAdminResponseGenerated(src.admin_response)
	}
	if src.status_response != nil {
		out.StatusResponse = FromReprStatusResponseGenerated(src.status_response)
	}
	return out
}

func NewReprRaftRequestHeaderGenerated(arena *runtime.Arena, src *raft_cmdpbproto.RaftRequestHeader) *RaftRequestHeader {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RaftRequestHeader)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_RaftRequestHeader)))
	IntoReprRaftRequestHeaderGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRaftRequestHeaderGenerated(arena *runtime.Arena, dst *RaftRequestHeader, src *raft_cmdpbproto.RaftRequestHeader) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
	if value := src.GetPeer(); value != nil {
		dst.peer = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
	} else {
		dst.peer = nil
	}
	dst.read_quorum = C.bool(src.GetReadQuorum())
	if data, length := arena.AllocBytes(src.GetUuid()); length > 0 {
		dst.uuid.data = (*C.uint8_t)(data)
		dst.uuid.len = C.size_t(length)
	}
	if value := src.GetRegionEpoch(); value != nil {
		dst.region_epoch = (*C.metapb_RegionEpoch)(unsafe.Pointer(metapbffi.NewReprRegionEpochGenerated(arena, value)))
	} else {
		dst.region_epoch = nil
	}
	dst.term = C.uint64_t(src.GetTerm())
	dst.sync_log = C.bool(src.GetSyncLog())
	dst.replica_read = C.bool(src.GetReplicaRead())
	dst.applied_index = C.uint64_t(src.GetAppliedIndex())
	dst.flags = C.uint64_t(src.GetFlags())
	if data, length := arena.AllocBytes(src.GetFlagData()); length > 0 {
		dst.flag_data.data = (*C.uint8_t)(data)
		dst.flag_data.len = C.size_t(length)
	}
	dst.priority = C.int32_t(int32(src.GetPriority()))
	if data, length := arena.AllocString(src.GetResourceGroupName()); length > 0 {
		dst.resource_group_name.data = (*C.char)(data)
		dst.resource_group_name.len = C.size_t(length)
	}
}

func FromReprRaftRequestHeaderGenerated(src *RaftRequestHeader) *raft_cmdpbproto.RaftRequestHeader {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.RaftRequestHeader{}
	out.RegionId = uint64(src.region_id)
	if src.peer != nil {
		out.Peer = metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(src.peer)))
	}
	out.ReadQuorum = bool(src.read_quorum)
	out.Uuid = runtime.BytesFrom(unsafe.Pointer(src.uuid.data), int(src.uuid.len))
	if src.region_epoch != nil {
		out.RegionEpoch = metapbffi.FromReprRegionEpochGenerated((*metapbffi.RegionEpoch)(unsafe.Pointer(src.region_epoch)))
	}
	out.Term = uint64(src.term)
	out.SyncLog = bool(src.sync_log)
	out.ReplicaRead = bool(src.replica_read)
	out.AppliedIndex = uint64(src.applied_index)
	out.Flags = uint64(src.flags)
	out.FlagData = runtime.BytesFrom(unsafe.Pointer(src.flag_data.data), int(src.flag_data.len))
	out.Priority = kvrpcpbproto.CommandPri(int32(src.priority))
	out.ResourceGroupName = runtime.StringFrom(unsafe.Pointer(src.resource_group_name.data), int(src.resource_group_name.len))
	return out
}

func NewReprRaftResponseHeaderGenerated(arena *runtime.Arena, src *raft_cmdpbproto.RaftResponseHeader) *RaftResponseHeader {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RaftResponseHeader)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_RaftResponseHeader)))
	IntoReprRaftResponseHeaderGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRaftResponseHeaderGenerated(arena *runtime.Arena, dst *RaftResponseHeader, src *raft_cmdpbproto.RaftResponseHeader) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetError(); value != nil {
		dst.error = (*C.errorpb_Error)(unsafe.Pointer(errorpbffi.NewReprErrorGenerated(arena, value)))
	} else {
		dst.error = nil
	}
	if data, length := arena.AllocBytes(src.GetUuid()); length > 0 {
		dst.uuid.data = (*C.uint8_t)(data)
		dst.uuid.len = C.size_t(length)
	}
	dst.current_term = C.uint64_t(src.GetCurrentTerm())
}

func FromReprRaftResponseHeaderGenerated(src *RaftResponseHeader) *raft_cmdpbproto.RaftResponseHeader {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.RaftResponseHeader{}
	if src.error != nil {
		out.Error = errorpbffi.FromReprErrorGenerated((*errorpbffi.Error)(unsafe.Pointer(src.error)))
	}
	out.Uuid = runtime.BytesFrom(unsafe.Pointer(src.uuid.data), int(src.uuid.len))
	out.CurrentTerm = uint64(src.current_term)
	return out
}

func NewReprReadIndexRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.ReadIndexRequest) *ReadIndexRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ReadIndexRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_ReadIndexRequest)))
	IntoReprReadIndexRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprReadIndexRequestGenerated(arena *runtime.Arena, dst *ReadIndexRequest, src *raft_cmdpbproto.ReadIndexRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.start_ts = C.uint64_t(src.GetStartTs())
	if values := src.GetKeyRanges(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.kvrpcpb_KeyRange)(nil)))
		array := unsafe.Slice((**C.kvrpcpb_KeyRange)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.kvrpcpb_KeyRange)(unsafe.Pointer(kvrpcpbffi.NewReprKeyRangeGenerated(arena, value)))
		}
		dst.key_ranges.data = (**C.kvrpcpb_KeyRange)(ptr)
		dst.key_ranges.len = C.size_t(len(values))
		dst.key_ranges.cap = C.size_t(len(values))
	}
}

func FromReprReadIndexRequestGenerated(src *ReadIndexRequest) *raft_cmdpbproto.ReadIndexRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.ReadIndexRequest{}
	out.StartTs = uint64(src.start_ts)
	if src.key_ranges.data != nil && src.key_ranges.len > 0 {
		length := int(src.key_ranges.len)
		ptrs := unsafe.Slice((**C.kvrpcpb_KeyRange)(unsafe.Pointer(src.key_ranges.data)), length)
		out.KeyRanges = make([]*kvrpcpbproto.KeyRange, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.KeyRanges = append(out.KeyRanges, kvrpcpbffi.FromReprKeyRangeGenerated((*kvrpcpbffi.KeyRange)(unsafe.Pointer(ptr))))
		}
	}
	return out
}

func NewReprReadIndexResponseGenerated(arena *runtime.Arena, src *raft_cmdpbproto.ReadIndexResponse) *ReadIndexResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ReadIndexResponse)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_ReadIndexResponse)))
	IntoReprReadIndexResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprReadIndexResponseGenerated(arena *runtime.Arena, dst *ReadIndexResponse, src *raft_cmdpbproto.ReadIndexResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.read_index = C.uint64_t(src.GetReadIndex())
	if value := src.GetLocked(); value != nil {
		dst.locked = (*C.kvrpcpb_LockInfo)(unsafe.Pointer(kvrpcpbffi.NewReprLockInfoGenerated(arena, value)))
	} else {
		dst.locked = nil
	}
}

func FromReprReadIndexResponseGenerated(src *ReadIndexResponse) *raft_cmdpbproto.ReadIndexResponse {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.ReadIndexResponse{}
	out.ReadIndex = uint64(src.read_index)
	if src.locked != nil {
		out.Locked = kvrpcpbffi.FromReprLockInfoGenerated((*kvrpcpbffi.LockInfo)(unsafe.Pointer(src.locked)))
	}
	return out
}

func NewReprRegionDetailRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.RegionDetailRequest) *RegionDetailRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RegionDetailRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_RegionDetailRequest)))
	IntoReprRegionDetailRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionDetailRequestGenerated(arena *runtime.Arena, dst *RegionDetailRequest, src *raft_cmdpbproto.RegionDetailRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprRegionDetailRequestGenerated(src *RegionDetailRequest) *raft_cmdpbproto.RegionDetailRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.RegionDetailRequest{}
	return out
}

func NewReprRegionDetailResponseGenerated(arena *runtime.Arena, src *raft_cmdpbproto.RegionDetailResponse) *RegionDetailResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RegionDetailResponse)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_RegionDetailResponse)))
	IntoReprRegionDetailResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionDetailResponseGenerated(arena *runtime.Arena, dst *RegionDetailResponse, src *raft_cmdpbproto.RegionDetailResponse) {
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
}

func FromReprRegionDetailResponseGenerated(src *RegionDetailResponse) *raft_cmdpbproto.RegionDetailResponse {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.RegionDetailResponse{}
	if src.region != nil {
		out.Region = metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(src.region)))
	}
	if src.leader != nil {
		out.Leader = metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(src.leader)))
	}
	return out
}

func NewReprRegionLeaderRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.RegionLeaderRequest) *RegionLeaderRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RegionLeaderRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_RegionLeaderRequest)))
	IntoReprRegionLeaderRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionLeaderRequestGenerated(arena *runtime.Arena, dst *RegionLeaderRequest, src *raft_cmdpbproto.RegionLeaderRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprRegionLeaderRequestGenerated(src *RegionLeaderRequest) *raft_cmdpbproto.RegionLeaderRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.RegionLeaderRequest{}
	return out
}

func NewReprRegionLeaderResponseGenerated(arena *runtime.Arena, src *raft_cmdpbproto.RegionLeaderResponse) *RegionLeaderResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RegionLeaderResponse)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_RegionLeaderResponse)))
	IntoReprRegionLeaderResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionLeaderResponseGenerated(arena *runtime.Arena, dst *RegionLeaderResponse, src *raft_cmdpbproto.RegionLeaderResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetLeader(); value != nil {
		dst.leader = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
	} else {
		dst.leader = nil
	}
}

func FromReprRegionLeaderResponseGenerated(src *RegionLeaderResponse) *raft_cmdpbproto.RegionLeaderResponse {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.RegionLeaderResponse{}
	if src.leader != nil {
		out.Leader = metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(src.leader)))
	}
	return out
}

func NewReprRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.Request) *Request {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Request)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_Request)))
	IntoReprRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRequestGenerated(arena *runtime.Arena, dst *Request, src *raft_cmdpbproto.Request) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.cmd_type = C.int32_t(int32(src.GetCmdType()))
	if value := src.GetGet(); value != nil {
		dst.get = NewReprGetRequestGenerated(arena, value)
	} else {
		dst.get = nil
	}
	if value := src.GetPut(); value != nil {
		dst.put = NewReprPutRequestGenerated(arena, value)
	} else {
		dst.put = nil
	}
	if value := src.GetDelete(); value != nil {
		dst.delete = NewReprDeleteRequestGenerated(arena, value)
	} else {
		dst.delete = nil
	}
	if value := src.GetSnap(); value != nil {
		dst.snap = NewReprSnapRequestGenerated(arena, value)
	} else {
		dst.snap = nil
	}
	if value := src.GetPrewrite(); value != nil {
		dst.prewrite = NewReprPrewriteRequestGenerated(arena, value)
	} else {
		dst.prewrite = nil
	}
	if value := src.GetDeleteRange(); value != nil {
		dst.delete_range = NewReprDeleteRangeRequestGenerated(arena, value)
	} else {
		dst.delete_range = nil
	}
	if value := src.GetIngestSst(); value != nil {
		dst.ingest_sst = NewReprIngestSSTRequestGenerated(arena, value)
	} else {
		dst.ingest_sst = nil
	}
	if value := src.GetReadIndex(); value != nil {
		dst.read_index = NewReprReadIndexRequestGenerated(arena, value)
	} else {
		dst.read_index = nil
	}
}

func FromReprRequestGenerated(src *Request) *raft_cmdpbproto.Request {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.Request{}
	out.CmdType = raft_cmdpbproto.CmdType(int32(src.cmd_type))
	if src.get != nil {
		out.Get = FromReprGetRequestGenerated(src.get)
	}
	if src.put != nil {
		out.Put = FromReprPutRequestGenerated(src.put)
	}
	if src.delete != nil {
		out.Delete = FromReprDeleteRequestGenerated(src.delete)
	}
	if src.snap != nil {
		out.Snap = FromReprSnapRequestGenerated(src.snap)
	}
	if src.prewrite != nil {
		out.Prewrite = FromReprPrewriteRequestGenerated(src.prewrite)
	}
	if src.delete_range != nil {
		out.DeleteRange = FromReprDeleteRangeRequestGenerated(src.delete_range)
	}
	if src.ingest_sst != nil {
		out.IngestSst = FromReprIngestSSTRequestGenerated(src.ingest_sst)
	}
	if src.read_index != nil {
		out.ReadIndex = FromReprReadIndexRequestGenerated(src.read_index)
	}
	return out
}

func NewReprResponseGenerated(arena *runtime.Arena, src *raft_cmdpbproto.Response) *Response {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Response)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_Response)))
	IntoReprResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprResponseGenerated(arena *runtime.Arena, dst *Response, src *raft_cmdpbproto.Response) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.cmd_type = C.int32_t(int32(src.GetCmdType()))
	if value := src.GetGet(); value != nil {
		dst.get = NewReprGetResponseGenerated(arena, value)
	} else {
		dst.get = nil
	}
	if value := src.GetPut(); value != nil {
		dst.put = NewReprPutResponseGenerated(arena, value)
	} else {
		dst.put = nil
	}
	if value := src.GetDelete(); value != nil {
		dst.delete = NewReprDeleteResponseGenerated(arena, value)
	} else {
		dst.delete = nil
	}
	if value := src.GetSnap(); value != nil {
		dst.snap = NewReprSnapResponseGenerated(arena, value)
	} else {
		dst.snap = nil
	}
	if value := src.GetPrewrite(); value != nil {
		dst.prewrite = NewReprPrewriteResponseGenerated(arena, value)
	} else {
		dst.prewrite = nil
	}
	if value := src.GetDelteRange(); value != nil {
		dst.delte_range = NewReprDeleteRangeResponseGenerated(arena, value)
	} else {
		dst.delte_range = nil
	}
	if value := src.GetIngestSst(); value != nil {
		dst.ingest_sst = NewReprIngestSSTResponseGenerated(arena, value)
	} else {
		dst.ingest_sst = nil
	}
	if value := src.GetReadIndex(); value != nil {
		dst.read_index = NewReprReadIndexResponseGenerated(arena, value)
	} else {
		dst.read_index = nil
	}
}

func FromReprResponseGenerated(src *Response) *raft_cmdpbproto.Response {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.Response{}
	out.CmdType = raft_cmdpbproto.CmdType(int32(src.cmd_type))
	if src.get != nil {
		out.Get = FromReprGetResponseGenerated(src.get)
	}
	if src.put != nil {
		out.Put = FromReprPutResponseGenerated(src.put)
	}
	if src.delete != nil {
		out.Delete = FromReprDeleteResponseGenerated(src.delete)
	}
	if src.snap != nil {
		out.Snap = FromReprSnapResponseGenerated(src.snap)
	}
	if src.prewrite != nil {
		out.Prewrite = FromReprPrewriteResponseGenerated(src.prewrite)
	}
	if src.delte_range != nil {
		out.DelteRange = FromReprDeleteRangeResponseGenerated(src.delte_range)
	}
	if src.ingest_sst != nil {
		out.IngestSst = FromReprIngestSSTResponseGenerated(src.ingest_sst)
	}
	if src.read_index != nil {
		out.ReadIndex = FromReprReadIndexResponseGenerated(src.read_index)
	}
	return out
}

func NewReprRollbackMergeRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.RollbackMergeRequest) *RollbackMergeRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RollbackMergeRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_RollbackMergeRequest)))
	IntoReprRollbackMergeRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRollbackMergeRequestGenerated(arena *runtime.Arena, dst *RollbackMergeRequest, src *raft_cmdpbproto.RollbackMergeRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.commit = C.uint64_t(src.GetCommit())
}

func FromReprRollbackMergeRequestGenerated(src *RollbackMergeRequest) *raft_cmdpbproto.RollbackMergeRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.RollbackMergeRequest{}
	out.Commit = uint64(src.commit)
	return out
}

func NewReprRollbackMergeResponseGenerated(arena *runtime.Arena, src *raft_cmdpbproto.RollbackMergeResponse) *RollbackMergeResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RollbackMergeResponse)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_RollbackMergeResponse)))
	IntoReprRollbackMergeResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRollbackMergeResponseGenerated(arena *runtime.Arena, dst *RollbackMergeResponse, src *raft_cmdpbproto.RollbackMergeResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprRollbackMergeResponseGenerated(src *RollbackMergeResponse) *raft_cmdpbproto.RollbackMergeResponse {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.RollbackMergeResponse{}
	return out
}

func NewReprSnapRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.SnapRequest) *SnapRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SnapRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_SnapRequest)))
	IntoReprSnapRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSnapRequestGenerated(arena *runtime.Arena, dst *SnapRequest, src *raft_cmdpbproto.SnapRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprSnapRequestGenerated(src *SnapRequest) *raft_cmdpbproto.SnapRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.SnapRequest{}
	return out
}

func NewReprSnapResponseGenerated(arena *runtime.Arena, src *raft_cmdpbproto.SnapResponse) *SnapResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SnapResponse)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_SnapResponse)))
	IntoReprSnapResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSnapResponseGenerated(arena *runtime.Arena, dst *SnapResponse, src *raft_cmdpbproto.SnapResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetRegion(); value != nil {
		dst.region = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
	} else {
		dst.region = nil
	}
}

func FromReprSnapResponseGenerated(src *SnapResponse) *raft_cmdpbproto.SnapResponse {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.SnapResponse{}
	if src.region != nil {
		out.Region = metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(src.region)))
	}
	return out
}

func NewReprSplitRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.SplitRequest) *SplitRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SplitRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_SplitRequest)))
	IntoReprSplitRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSplitRequestGenerated(arena *runtime.Arena, dst *SplitRequest, src *raft_cmdpbproto.SplitRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetSplitKey()); length > 0 {
		dst.split_key.data = (*C.uint8_t)(data)
		dst.split_key.len = C.size_t(length)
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
	dst.right_derive = C.bool(src.GetRightDerive())
	dst.share_source_region_size = C.bool(src.GetShareSourceRegionSize())
}

func FromReprSplitRequestGenerated(src *SplitRequest) *raft_cmdpbproto.SplitRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.SplitRequest{}
	out.SplitKey = runtime.BytesFrom(unsafe.Pointer(src.split_key.data), int(src.split_key.len))
	out.NewRegionId = uint64(src.new_region_id)
	if src.new_peer_ids.data != nil && src.new_peer_ids.len > 0 {
		length := int(src.new_peer_ids.len)
		values := unsafe.Slice((*C.uint64_t)(unsafe.Pointer(src.new_peer_ids.data)), length)
		out.NewPeerIds = make([]uint64, 0, length)
		for _, value := range values {
			out.NewPeerIds = append(out.NewPeerIds, uint64(value))
		}
	}
	out.RightDerive = bool(src.right_derive)
	out.ShareSourceRegionSize = bool(src.share_source_region_size)
	return out
}

func NewReprSplitResponseGenerated(arena *runtime.Arena, src *raft_cmdpbproto.SplitResponse) *SplitResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SplitResponse)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_SplitResponse)))
	IntoReprSplitResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSplitResponseGenerated(arena *runtime.Arena, dst *SplitResponse, src *raft_cmdpbproto.SplitResponse) {
	if arena == nil || dst == nil || src == nil {
		return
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

func FromReprSplitResponseGenerated(src *SplitResponse) *raft_cmdpbproto.SplitResponse {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.SplitResponse{}
	if src.left != nil {
		out.Left = metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(src.left)))
	}
	if src.right != nil {
		out.Right = metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(src.right)))
	}
	return out
}

func NewReprStatusRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.StatusRequest) *StatusRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*StatusRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_StatusRequest)))
	IntoReprStatusRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprStatusRequestGenerated(arena *runtime.Arena, dst *StatusRequest, src *raft_cmdpbproto.StatusRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.cmd_type = C.int32_t(int32(src.GetCmdType()))
	if value := src.GetRegionLeader(); value != nil {
		dst.region_leader = NewReprRegionLeaderRequestGenerated(arena, value)
	} else {
		dst.region_leader = nil
	}
	if value := src.GetRegionDetail(); value != nil {
		dst.region_detail = NewReprRegionDetailRequestGenerated(arena, value)
	} else {
		dst.region_detail = nil
	}
}

func FromReprStatusRequestGenerated(src *StatusRequest) *raft_cmdpbproto.StatusRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.StatusRequest{}
	out.CmdType = raft_cmdpbproto.StatusCmdType(int32(src.cmd_type))
	if src.region_leader != nil {
		out.RegionLeader = FromReprRegionLeaderRequestGenerated(src.region_leader)
	}
	if src.region_detail != nil {
		out.RegionDetail = FromReprRegionDetailRequestGenerated(src.region_detail)
	}
	return out
}

func NewReprStatusResponseGenerated(arena *runtime.Arena, src *raft_cmdpbproto.StatusResponse) *StatusResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*StatusResponse)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_StatusResponse)))
	IntoReprStatusResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprStatusResponseGenerated(arena *runtime.Arena, dst *StatusResponse, src *raft_cmdpbproto.StatusResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.cmd_type = C.int32_t(int32(src.GetCmdType()))
	if value := src.GetRegionLeader(); value != nil {
		dst.region_leader = NewReprRegionLeaderResponseGenerated(arena, value)
	} else {
		dst.region_leader = nil
	}
	if value := src.GetRegionDetail(); value != nil {
		dst.region_detail = NewReprRegionDetailResponseGenerated(arena, value)
	} else {
		dst.region_detail = nil
	}
}

func FromReprStatusResponseGenerated(src *StatusResponse) *raft_cmdpbproto.StatusResponse {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.StatusResponse{}
	out.CmdType = raft_cmdpbproto.StatusCmdType(int32(src.cmd_type))
	if src.region_leader != nil {
		out.RegionLeader = FromReprRegionLeaderResponseGenerated(src.region_leader)
	}
	if src.region_detail != nil {
		out.RegionDetail = FromReprRegionDetailResponseGenerated(src.region_detail)
	}
	return out
}

func NewReprSwitchWitnessRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.SwitchWitnessRequest) *SwitchWitnessRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SwitchWitnessRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_SwitchWitnessRequest)))
	IntoReprSwitchWitnessRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSwitchWitnessRequestGenerated(arena *runtime.Arena, dst *SwitchWitnessRequest, src *raft_cmdpbproto.SwitchWitnessRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.peer_id = C.uint64_t(src.GetPeerId())
	dst.is_witness = C.bool(src.GetIsWitness())
}

func FromReprSwitchWitnessRequestGenerated(src *SwitchWitnessRequest) *raft_cmdpbproto.SwitchWitnessRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.SwitchWitnessRequest{}
	out.PeerId = uint64(src.peer_id)
	out.IsWitness = bool(src.is_witness)
	return out
}

func NewReprTransferLeaderRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.TransferLeaderRequest) *TransferLeaderRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TransferLeaderRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_TransferLeaderRequest)))
	IntoReprTransferLeaderRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprTransferLeaderRequestGenerated(arena *runtime.Arena, dst *TransferLeaderRequest, src *raft_cmdpbproto.TransferLeaderRequest) {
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

func FromReprTransferLeaderRequestGenerated(src *TransferLeaderRequest) *raft_cmdpbproto.TransferLeaderRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.TransferLeaderRequest{}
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

func NewReprTransferLeaderResponseGenerated(arena *runtime.Arena, src *raft_cmdpbproto.TransferLeaderResponse) *TransferLeaderResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TransferLeaderResponse)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_TransferLeaderResponse)))
	IntoReprTransferLeaderResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprTransferLeaderResponseGenerated(arena *runtime.Arena, dst *TransferLeaderResponse, src *raft_cmdpbproto.TransferLeaderResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprTransferLeaderResponseGenerated(src *TransferLeaderResponse) *raft_cmdpbproto.TransferLeaderResponse {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.TransferLeaderResponse{}
	return out
}

func NewReprUpdateGcPeerRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.UpdateGcPeerRequest) *UpdateGcPeerRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*UpdateGcPeerRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_UpdateGcPeerRequest)))
	IntoReprUpdateGcPeerRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprUpdateGcPeerRequestGenerated(arena *runtime.Arena, dst *UpdateGcPeerRequest, src *raft_cmdpbproto.UpdateGcPeerRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetPeerId(); len(values) > 0 {
		ptr := arena.AllocZero(uintptr(len(values)) * unsafe.Sizeof(C.uint64_t(0)))
		array := unsafe.Slice((*C.uint64_t)(ptr), len(values))
		for i, value := range values {
			array[i] = C.uint64_t(value)
		}
		dst.peer_id.data = (*C.uint64_t)(ptr)
		dst.peer_id.len = C.size_t(len(values))
		dst.peer_id.cap = C.size_t(len(values))
	}
}

func FromReprUpdateGcPeerRequestGenerated(src *UpdateGcPeerRequest) *raft_cmdpbproto.UpdateGcPeerRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.UpdateGcPeerRequest{}
	if src.peer_id.data != nil && src.peer_id.len > 0 {
		length := int(src.peer_id.len)
		values := unsafe.Slice((*C.uint64_t)(unsafe.Pointer(src.peer_id.data)), length)
		out.PeerId = make([]uint64, 0, length)
		for _, value := range values {
			out.PeerId = append(out.PeerId, uint64(value))
		}
	}
	return out
}

func NewReprVerifyHashRequestGenerated(arena *runtime.Arena, src *raft_cmdpbproto.VerifyHashRequest) *VerifyHashRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*VerifyHashRequest)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_VerifyHashRequest)))
	IntoReprVerifyHashRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprVerifyHashRequestGenerated(arena *runtime.Arena, dst *VerifyHashRequest, src *raft_cmdpbproto.VerifyHashRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.index = C.uint64_t(src.GetIndex())
	if data, length := arena.AllocBytes(src.GetHash()); length > 0 {
		dst.hash.data = (*C.uint8_t)(data)
		dst.hash.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetContext()); length > 0 {
		dst.context.data = (*C.uint8_t)(data)
		dst.context.len = C.size_t(length)
	}
}

func FromReprVerifyHashRequestGenerated(src *VerifyHashRequest) *raft_cmdpbproto.VerifyHashRequest {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.VerifyHashRequest{}
	out.Index = uint64(src.index)
	out.Hash = runtime.BytesFrom(unsafe.Pointer(src.hash.data), int(src.hash.len))
	out.Context = runtime.BytesFrom(unsafe.Pointer(src.context.data), int(src.context.len))
	return out
}

func NewReprVerifyHashResponseGenerated(arena *runtime.Arena, src *raft_cmdpbproto.VerifyHashResponse) *VerifyHashResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*VerifyHashResponse)(arena.AllocZero(uintptr(C.sizeof_raft_cmdpb_VerifyHashResponse)))
	IntoReprVerifyHashResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprVerifyHashResponseGenerated(arena *runtime.Arena, dst *VerifyHashResponse, src *raft_cmdpbproto.VerifyHashResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprVerifyHashResponseGenerated(src *VerifyHashResponse) *raft_cmdpbproto.VerifyHashResponse {
	if src == nil {
		return nil
	}
	out := &raft_cmdpbproto.VerifyHashResponse{}
	return out
}
