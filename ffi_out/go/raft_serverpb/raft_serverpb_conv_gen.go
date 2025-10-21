//go:build kvffi_gen
// +build kvffi_gen

package raft_serverpb

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"
	encryptionpbffi "github.com/pingcap/kvproto/ffi_out/go/encryptionpb"
	eraftpbffi "github.com/pingcap/kvproto/ffi_out/go/eraftpb"
	metapbffi "github.com/pingcap/kvproto/ffi_out/go/metapb"
	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
	disk_usageproto "github.com/pingcap/kvproto/pkg/disk_usage"
	kvrpcpbproto "github.com/pingcap/kvproto/pkg/kvrpcpb"
	metapbproto "github.com/pingcap/kvproto/pkg/metapb"
	raft_serverpbproto "github.com/pingcap/kvproto/pkg/raft_serverpb"
)

func NewReprAcceptedSnapshotFilesGenerated(arena *runtime.Arena, src *raft_serverpbproto.AcceptedSnapshotFiles) *AcceptedSnapshotFiles {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*AcceptedSnapshotFiles)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_AcceptedSnapshotFiles)))
	IntoReprAcceptedSnapshotFilesGenerated(arena, ptr, src)
	return ptr
}

func IntoReprAcceptedSnapshotFilesGenerated(arena *runtime.Arena, dst *AcceptedSnapshotFiles, src *raft_serverpbproto.AcceptedSnapshotFiles) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	runtime.SetStringSlice(arena, unsafe.Pointer(&dst.file_name), src.GetFileName())
}

func FromReprAcceptedSnapshotFilesGenerated(src *AcceptedSnapshotFiles) *raft_serverpbproto.AcceptedSnapshotFiles {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.AcceptedSnapshotFiles{}
	out.FileName = runtime.CopyStringSlice(unsafe.Pointer(&src.file_name))
	return out
}

func NewReprAvailabilityContextGenerated(arena *runtime.Arena, src *raft_serverpbproto.AvailabilityContext) *AvailabilityContext {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*AvailabilityContext)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_AvailabilityContext)))
	IntoReprAvailabilityContextGenerated(arena, ptr, src)
	return ptr
}

func IntoReprAvailabilityContextGenerated(arena *runtime.Arena, dst *AvailabilityContext, src *raft_serverpbproto.AvailabilityContext) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.from_region_id = C.uint64_t(src.GetFromRegionId())
	if value := src.GetFromRegionEpoch(); value != nil {
		dst.from_region_epoch = (*C.metapb_RegionEpoch)(unsafe.Pointer(metapbffi.NewReprRegionEpochGenerated(arena, value)))
	} else {
		dst.from_region_epoch = nil
	}
	dst.unavailable = C.bool(src.GetUnavailable())
	dst.trimmed = C.bool(src.GetTrimmed())
}

func FromReprAvailabilityContextGenerated(src *AvailabilityContext) *raft_serverpbproto.AvailabilityContext {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.AvailabilityContext{}
	out.FromRegionId = uint64(src.from_region_id)
	if src.from_region_epoch != nil {
		out.FromRegionEpoch = metapbffi.FromReprRegionEpochGenerated((*metapbffi.RegionEpoch)(unsafe.Pointer(src.from_region_epoch)))
	}
	out.Unavailable = bool(src.unavailable)
	out.Trimmed = bool(src.trimmed)
	return out
}

func NewReprCheckGcPeerGenerated(arena *runtime.Arena, src *raft_serverpbproto.CheckGcPeer) *CheckGcPeer {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CheckGcPeer)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_CheckGcPeer)))
	IntoReprCheckGcPeerGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCheckGcPeerGenerated(arena *runtime.Arena, dst *CheckGcPeer, src *raft_serverpbproto.CheckGcPeer) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.from_region_id = C.uint64_t(src.GetFromRegionId())
	dst.check_region_id = C.uint64_t(src.GetCheckRegionId())
	if value := src.GetCheckRegionEpoch(); value != nil {
		dst.check_region_epoch = (*C.metapb_RegionEpoch)(unsafe.Pointer(metapbffi.NewReprRegionEpochGenerated(arena, value)))
	} else {
		dst.check_region_epoch = nil
	}
	if value := src.GetCheckPeer(); value != nil {
		dst.check_peer = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
	} else {
		dst.check_peer = nil
	}
}

func FromReprCheckGcPeerGenerated(src *CheckGcPeer) *raft_serverpbproto.CheckGcPeer {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.CheckGcPeer{}
	out.FromRegionId = uint64(src.from_region_id)
	out.CheckRegionId = uint64(src.check_region_id)
	if src.check_region_epoch != nil {
		out.CheckRegionEpoch = metapbffi.FromReprRegionEpochGenerated((*metapbffi.RegionEpoch)(unsafe.Pointer(src.check_region_epoch)))
	}
	if src.check_peer != nil {
		out.CheckPeer = metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(src.check_peer)))
	}
	return out
}

func NewReprDoneGenerated(arena *runtime.Arena, src *raft_serverpbproto.Done) *Done {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Done)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_Done)))
	IntoReprDoneGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDoneGenerated(arena *runtime.Arena, dst *Done, src *raft_serverpbproto.Done) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprDoneGenerated(src *Done) *raft_serverpbproto.Done {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.Done{}
	return out
}

func NewReprExtraMessageGenerated(arena *runtime.Arena, src *raft_serverpbproto.ExtraMessage) *ExtraMessage {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ExtraMessage)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_ExtraMessage)))
	IntoReprExtraMessageGenerated(arena, ptr, src)
	return ptr
}

func IntoReprExtraMessageGenerated(arena *runtime.Arena, dst *ExtraMessage, src *raft_serverpbproto.ExtraMessage) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.type_field = C.int32_t(int32(src.GetType()))
	dst.index = C.uint64_t(src.GetIndex())
	if values := src.GetCheckPeers(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.metapb_Peer)(nil)))
		array := unsafe.Slice((**C.metapb_Peer)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
		}
		dst.check_peers.data = (**C.metapb_Peer)(ptr)
		dst.check_peers.len = C.size_t(len(values))
		dst.check_peers.cap = C.size_t(len(values))
	}
	dst.wait_data = C.bool(src.GetWaitData())
	dst.forcely_awaken = C.bool(src.GetForcelyAwaken())
	if value := src.GetCheckGcPeer(); value != nil {
		dst.check_gc_peer = NewReprCheckGcPeerGenerated(arena, value)
	} else {
		dst.check_gc_peer = nil
	}
	if value := src.GetFlushMemtable(); value != nil {
		dst.flush_memtable = NewReprFlushMemtableGenerated(arena, value)
	} else {
		dst.flush_memtable = nil
	}
	if value := src.GetAvailabilityContext(); value != nil {
		dst.availability_context = NewReprAvailabilityContextGenerated(arena, value)
	} else {
		dst.availability_context = nil
	}
	if value := src.GetRefreshBuckets(); value != nil {
		dst.refresh_buckets = NewReprRefreshBucketsGenerated(arena, value)
	} else {
		dst.refresh_buckets = nil
	}
	dst.snap_gen_precheck_passed = C.bool(src.GetSnapGenPrecheckPassed())
}

func FromReprExtraMessageGenerated(src *ExtraMessage) *raft_serverpbproto.ExtraMessage {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.ExtraMessage{}
	out.Type = raft_serverpbproto.ExtraMessageType(int32(src.type_field))
	out.Index = uint64(src.index)
	if src.check_peers.data != nil && src.check_peers.len > 0 {
		length := int(src.check_peers.len)
		ptrs := unsafe.Slice((**C.metapb_Peer)(unsafe.Pointer(src.check_peers.data)), length)
		out.CheckPeers = make([]*metapbproto.Peer, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.CheckPeers = append(out.CheckPeers, metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(ptr))))
		}
	}
	out.WaitData = bool(src.wait_data)
	out.ForcelyAwaken = bool(src.forcely_awaken)
	if src.check_gc_peer != nil {
		out.CheckGcPeer = FromReprCheckGcPeerGenerated(src.check_gc_peer)
	}
	if src.flush_memtable != nil {
		out.FlushMemtable = FromReprFlushMemtableGenerated(src.flush_memtable)
	}
	if src.availability_context != nil {
		out.AvailabilityContext = FromReprAvailabilityContextGenerated(src.availability_context)
	}
	if src.refresh_buckets != nil {
		out.RefreshBuckets = FromReprRefreshBucketsGenerated(src.refresh_buckets)
	}
	out.SnapGenPrecheckPassed = bool(src.snap_gen_precheck_passed)
	return out
}

func NewReprFlushMemtableGenerated(arena *runtime.Arena, src *raft_serverpbproto.FlushMemtable) *FlushMemtable {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*FlushMemtable)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_FlushMemtable)))
	IntoReprFlushMemtableGenerated(arena, ptr, src)
	return ptr
}

func IntoReprFlushMemtableGenerated(arena *runtime.Arena, dst *FlushMemtable, src *raft_serverpbproto.FlushMemtable) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
}

func FromReprFlushMemtableGenerated(src *FlushMemtable) *raft_serverpbproto.FlushMemtable {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.FlushMemtable{}
	out.RegionId = uint64(src.region_id)
	return out
}

func NewReprKeyValueGenerated(arena *runtime.Arena, src *raft_serverpbproto.KeyValue) *KeyValue {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*KeyValue)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_KeyValue)))
	IntoReprKeyValueGenerated(arena, ptr, src)
	return ptr
}

func IntoReprKeyValueGenerated(arena *runtime.Arena, dst *KeyValue, src *raft_serverpbproto.KeyValue) {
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
}

func FromReprKeyValueGenerated(src *KeyValue) *raft_serverpbproto.KeyValue {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.KeyValue{}
	out.Key = runtime.BytesFrom(unsafe.Pointer(src.key.data), int(src.key.len))
	out.Value = runtime.BytesFrom(unsafe.Pointer(src.value.data), int(src.value.len))
	return out
}

func NewReprMergeStateGenerated(arena *runtime.Arena, src *raft_serverpbproto.MergeState) *MergeState {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*MergeState)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_MergeState)))
	IntoReprMergeStateGenerated(arena, ptr, src)
	return ptr
}

func IntoReprMergeStateGenerated(arena *runtime.Arena, dst *MergeState, src *raft_serverpbproto.MergeState) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.min_index = C.uint64_t(src.GetMinIndex())
	if value := src.GetTarget(); value != nil {
		dst.target = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
	} else {
		dst.target = nil
	}
	dst.commit = C.uint64_t(src.GetCommit())
}

func FromReprMergeStateGenerated(src *MergeState) *raft_serverpbproto.MergeState {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.MergeState{}
	out.MinIndex = uint64(src.min_index)
	if src.target != nil {
		out.Target = metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(src.target)))
	}
	out.Commit = uint64(src.commit)
	return out
}

func NewReprMergedRecordGenerated(arena *runtime.Arena, src *raft_serverpbproto.MergedRecord) *MergedRecord {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*MergedRecord)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_MergedRecord)))
	IntoReprMergedRecordGenerated(arena, ptr, src)
	return ptr
}

func IntoReprMergedRecordGenerated(arena *runtime.Arena, dst *MergedRecord, src *raft_serverpbproto.MergedRecord) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.source_region_id = C.uint64_t(src.GetSourceRegionId())
	if value := src.GetSourceEpoch(); value != nil {
		dst.source_epoch = (*C.metapb_RegionEpoch)(unsafe.Pointer(metapbffi.NewReprRegionEpochGenerated(arena, value)))
	} else {
		dst.source_epoch = nil
	}
	if values := src.GetSourcePeers(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.metapb_Peer)(nil)))
		array := unsafe.Slice((**C.metapb_Peer)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
		}
		dst.source_peers.data = (**C.metapb_Peer)(ptr)
		dst.source_peers.len = C.size_t(len(values))
		dst.source_peers.cap = C.size_t(len(values))
	}
	dst.target_region_id = C.uint64_t(src.GetTargetRegionId())
	if value := src.GetTargetEpoch(); value != nil {
		dst.target_epoch = (*C.metapb_RegionEpoch)(unsafe.Pointer(metapbffi.NewReprRegionEpochGenerated(arena, value)))
	} else {
		dst.target_epoch = nil
	}
	if values := src.GetTargetPeers(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.metapb_Peer)(nil)))
		array := unsafe.Slice((**C.metapb_Peer)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
		}
		dst.target_peers.data = (**C.metapb_Peer)(ptr)
		dst.target_peers.len = C.size_t(len(values))
		dst.target_peers.cap = C.size_t(len(values))
	}
	dst.index = C.uint64_t(src.GetIndex())
	dst.source_index = C.uint64_t(src.GetSourceIndex())
	if values := src.GetSourceRemovedRecords(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.metapb_Peer)(nil)))
		array := unsafe.Slice((**C.metapb_Peer)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
		}
		dst.source_removed_records.data = (**C.metapb_Peer)(ptr)
		dst.source_removed_records.len = C.size_t(len(values))
		dst.source_removed_records.cap = C.size_t(len(values))
	}
}

func FromReprMergedRecordGenerated(src *MergedRecord) *raft_serverpbproto.MergedRecord {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.MergedRecord{}
	out.SourceRegionId = uint64(src.source_region_id)
	if src.source_epoch != nil {
		out.SourceEpoch = metapbffi.FromReprRegionEpochGenerated((*metapbffi.RegionEpoch)(unsafe.Pointer(src.source_epoch)))
	}
	if src.source_peers.data != nil && src.source_peers.len > 0 {
		length := int(src.source_peers.len)
		ptrs := unsafe.Slice((**C.metapb_Peer)(unsafe.Pointer(src.source_peers.data)), length)
		out.SourcePeers = make([]*metapbproto.Peer, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.SourcePeers = append(out.SourcePeers, metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(ptr))))
		}
	}
	out.TargetRegionId = uint64(src.target_region_id)
	if src.target_epoch != nil {
		out.TargetEpoch = metapbffi.FromReprRegionEpochGenerated((*metapbffi.RegionEpoch)(unsafe.Pointer(src.target_epoch)))
	}
	if src.target_peers.data != nil && src.target_peers.len > 0 {
		length := int(src.target_peers.len)
		ptrs := unsafe.Slice((**C.metapb_Peer)(unsafe.Pointer(src.target_peers.data)), length)
		out.TargetPeers = make([]*metapbproto.Peer, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.TargetPeers = append(out.TargetPeers, metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(ptr))))
		}
	}
	out.Index = uint64(src.index)
	out.SourceIndex = uint64(src.source_index)
	if src.source_removed_records.data != nil && src.source_removed_records.len > 0 {
		length := int(src.source_removed_records.len)
		ptrs := unsafe.Slice((**C.metapb_Peer)(unsafe.Pointer(src.source_removed_records.data)), length)
		out.SourceRemovedRecords = make([]*metapbproto.Peer, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.SourceRemovedRecords = append(out.SourceRemovedRecords, metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(ptr))))
		}
	}
	return out
}

func NewReprRaftApplyStateGenerated(arena *runtime.Arena, src *raft_serverpbproto.RaftApplyState) *RaftApplyState {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RaftApplyState)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_RaftApplyState)))
	IntoReprRaftApplyStateGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRaftApplyStateGenerated(arena *runtime.Arena, dst *RaftApplyState, src *raft_serverpbproto.RaftApplyState) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.applied_index = C.uint64_t(src.GetAppliedIndex())
	if value := src.GetTruncatedState(); value != nil {
		dst.truncated_state = NewReprRaftTruncatedStateGenerated(arena, value)
	} else {
		dst.truncated_state = nil
	}
	dst.last_commit_index = C.uint64_t(src.GetLastCommitIndex())
	dst.commit_index = C.uint64_t(src.GetCommitIndex())
	dst.commit_term = C.uint64_t(src.GetCommitTerm())
}

func FromReprRaftApplyStateGenerated(src *RaftApplyState) *raft_serverpbproto.RaftApplyState {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.RaftApplyState{}
	out.AppliedIndex = uint64(src.applied_index)
	if src.truncated_state != nil {
		out.TruncatedState = FromReprRaftTruncatedStateGenerated(src.truncated_state)
	}
	out.LastCommitIndex = uint64(src.last_commit_index)
	out.CommitIndex = uint64(src.commit_index)
	out.CommitTerm = uint64(src.commit_term)
	return out
}

func NewReprRaftLocalStateGenerated(arena *runtime.Arena, src *raft_serverpbproto.RaftLocalState) *RaftLocalState {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RaftLocalState)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_RaftLocalState)))
	IntoReprRaftLocalStateGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRaftLocalStateGenerated(arena *runtime.Arena, dst *RaftLocalState, src *raft_serverpbproto.RaftLocalState) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHardState(); value != nil {
		dst.hard_state = (*C.eraftpb_HardState)(unsafe.Pointer(eraftpbffi.NewReprHardStateGenerated(arena, value)))
	} else {
		dst.hard_state = nil
	}
	dst.last_index = C.uint64_t(src.GetLastIndex())
}

func FromReprRaftLocalStateGenerated(src *RaftLocalState) *raft_serverpbproto.RaftLocalState {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.RaftLocalState{}
	if src.hard_state != nil {
		out.HardState = eraftpbffi.FromReprHardStateGenerated((*eraftpbffi.HardState)(unsafe.Pointer(src.hard_state)))
	}
	out.LastIndex = uint64(src.last_index)
	return out
}

func NewReprRaftMessageGenerated(arena *runtime.Arena, src *raft_serverpbproto.RaftMessage) *RaftMessage {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RaftMessage)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_RaftMessage)))
	IntoReprRaftMessageGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRaftMessageGenerated(arena *runtime.Arena, dst *RaftMessage, src *raft_serverpbproto.RaftMessage) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
	if value := src.GetFromPeer(); value != nil {
		dst.from_peer = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
	} else {
		dst.from_peer = nil
	}
	if value := src.GetToPeer(); value != nil {
		dst.to_peer = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
	} else {
		dst.to_peer = nil
	}
	if value := src.GetMessage(); value != nil {
		dst.message = (*C.eraftpb_Message)(unsafe.Pointer(eraftpbffi.NewReprMessageGenerated(arena, value)))
	} else {
		dst.message = nil
	}
	if value := src.GetRegionEpoch(); value != nil {
		dst.region_epoch = (*C.metapb_RegionEpoch)(unsafe.Pointer(metapbffi.NewReprRegionEpochGenerated(arena, value)))
	} else {
		dst.region_epoch = nil
	}
	dst.is_tombstone = C.bool(src.GetIsTombstone())
	if data, length := arena.AllocBytes(src.GetStartKey()); length > 0 {
		dst.start_key.data = (*C.uint8_t)(data)
		dst.start_key.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetEndKey()); length > 0 {
		dst.end_key.data = (*C.uint8_t)(data)
		dst.end_key.len = C.size_t(length)
	}
	if value := src.GetMergeTarget(); value != nil {
		dst.merge_target = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
	} else {
		dst.merge_target = nil
	}
	if value := src.GetExtraMsg(); value != nil {
		dst.extra_msg = NewReprExtraMessageGenerated(arena, value)
	} else {
		dst.extra_msg = nil
	}
	if data, length := arena.AllocBytes(src.GetExtraCtx()); length > 0 {
		dst.extra_ctx.data = (*C.uint8_t)(data)
		dst.extra_ctx.len = C.size_t(length)
	}
	dst.disk_usage = C.int32_t(int32(src.GetDiskUsage()))
}

func FromReprRaftMessageGenerated(src *RaftMessage) *raft_serverpbproto.RaftMessage {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.RaftMessage{}
	out.RegionId = uint64(src.region_id)
	if src.from_peer != nil {
		out.FromPeer = metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(src.from_peer)))
	}
	if src.to_peer != nil {
		out.ToPeer = metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(src.to_peer)))
	}
	if src.message != nil {
		out.Message = eraftpbffi.FromReprMessageGenerated((*eraftpbffi.Message)(unsafe.Pointer(src.message)))
	}
	if src.region_epoch != nil {
		out.RegionEpoch = metapbffi.FromReprRegionEpochGenerated((*metapbffi.RegionEpoch)(unsafe.Pointer(src.region_epoch)))
	}
	out.IsTombstone = bool(src.is_tombstone)
	out.StartKey = runtime.BytesFrom(unsafe.Pointer(src.start_key.data), int(src.start_key.len))
	out.EndKey = runtime.BytesFrom(unsafe.Pointer(src.end_key.data), int(src.end_key.len))
	if src.merge_target != nil {
		out.MergeTarget = metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(src.merge_target)))
	}
	if src.extra_msg != nil {
		out.ExtraMsg = FromReprExtraMessageGenerated(src.extra_msg)
	}
	out.ExtraCtx = runtime.BytesFrom(unsafe.Pointer(src.extra_ctx.data), int(src.extra_ctx.len))
	out.DiskUsage = disk_usageproto.DiskUsage(int32(src.disk_usage))
	return out
}

func NewReprRaftSnapshotDataGenerated(arena *runtime.Arena, src *raft_serverpbproto.RaftSnapshotData) *RaftSnapshotData {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RaftSnapshotData)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_RaftSnapshotData)))
	IntoReprRaftSnapshotDataGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRaftSnapshotDataGenerated(arena *runtime.Arena, dst *RaftSnapshotData, src *raft_serverpbproto.RaftSnapshotData) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetRegion(); value != nil {
		dst.region = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
	} else {
		dst.region = nil
	}
	dst.file_size = C.uint64_t(src.GetFileSize())
	if values := src.GetData(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*KeyValue)(nil)))
		array := unsafe.Slice((**KeyValue)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprKeyValueGenerated(arena, value)
		}
		dst.data.data = (**KeyValue)(ptr)
		dst.data.len = C.size_t(len(values))
		dst.data.cap = C.size_t(len(values))
	}
	dst.version = C.uint64_t(src.GetVersion())
	if value := src.GetMeta(); value != nil {
		dst.meta = NewReprSnapshotMetaGenerated(arena, value)
	} else {
		dst.meta = nil
	}
	if values := src.GetRemovedRecords(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.metapb_Peer)(nil)))
		array := unsafe.Slice((**C.metapb_Peer)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
		}
		dst.removed_records.data = (**C.metapb_Peer)(ptr)
		dst.removed_records.len = C.size_t(len(values))
		dst.removed_records.cap = C.size_t(len(values))
	}
	if values := src.GetMergedRecords(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*MergedRecord)(nil)))
		array := unsafe.Slice((**MergedRecord)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprMergedRecordGenerated(arena, value)
		}
		dst.merged_records.data = (**MergedRecord)(ptr)
		dst.merged_records.len = C.size_t(len(values))
		dst.merged_records.cap = C.size_t(len(values))
	}
}

func FromReprRaftSnapshotDataGenerated(src *RaftSnapshotData) *raft_serverpbproto.RaftSnapshotData {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.RaftSnapshotData{}
	if src.region != nil {
		out.Region = metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(src.region)))
	}
	out.FileSize = uint64(src.file_size)
	if src.data.data != nil && src.data.len > 0 {
		length := int(src.data.len)
		ptrs := unsafe.Slice((**KeyValue)(unsafe.Pointer(src.data.data)), length)
		out.Data = make([]*raft_serverpbproto.KeyValue, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Data = append(out.Data, FromReprKeyValueGenerated(ptr))
		}
	}
	out.Version = uint64(src.version)
	if src.meta != nil {
		out.Meta = FromReprSnapshotMetaGenerated(src.meta)
	}
	if src.removed_records.data != nil && src.removed_records.len > 0 {
		length := int(src.removed_records.len)
		ptrs := unsafe.Slice((**C.metapb_Peer)(unsafe.Pointer(src.removed_records.data)), length)
		out.RemovedRecords = make([]*metapbproto.Peer, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.RemovedRecords = append(out.RemovedRecords, metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(ptr))))
		}
	}
	if src.merged_records.data != nil && src.merged_records.len > 0 {
		length := int(src.merged_records.len)
		ptrs := unsafe.Slice((**MergedRecord)(unsafe.Pointer(src.merged_records.data)), length)
		out.MergedRecords = make([]*raft_serverpbproto.MergedRecord, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.MergedRecords = append(out.MergedRecords, FromReprMergedRecordGenerated(ptr))
		}
	}
	return out
}

func NewReprRaftTruncatedStateGenerated(arena *runtime.Arena, src *raft_serverpbproto.RaftTruncatedState) *RaftTruncatedState {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RaftTruncatedState)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_RaftTruncatedState)))
	IntoReprRaftTruncatedStateGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRaftTruncatedStateGenerated(arena *runtime.Arena, dst *RaftTruncatedState, src *raft_serverpbproto.RaftTruncatedState) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.index = C.uint64_t(src.GetIndex())
	dst.term = C.uint64_t(src.GetTerm())
}

func FromReprRaftTruncatedStateGenerated(src *RaftTruncatedState) *raft_serverpbproto.RaftTruncatedState {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.RaftTruncatedState{}
	out.Index = uint64(src.index)
	out.Term = uint64(src.term)
	return out
}

func NewReprRefreshBucketsGenerated(arena *runtime.Arena, src *raft_serverpbproto.RefreshBuckets) *RefreshBuckets {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RefreshBuckets)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_RefreshBuckets)))
	IntoReprRefreshBucketsGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRefreshBucketsGenerated(arena *runtime.Arena, dst *RefreshBuckets, src *raft_serverpbproto.RefreshBuckets) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.version = C.uint64_t(src.GetVersion())
	runtime.SetBytesSlice(arena, unsafe.Pointer(&dst.keys), src.GetKeys())
	if values := src.GetSizes(); len(values) > 0 {
		ptr := arena.AllocZero(uintptr(len(values)) * unsafe.Sizeof(C.uint64_t(0)))
		array := unsafe.Slice((*C.uint64_t)(ptr), len(values))
		for i, value := range values {
			array[i] = C.uint64_t(value)
		}
		dst.sizes.data = (*C.uint64_t)(ptr)
		dst.sizes.len = C.size_t(len(values))
		dst.sizes.cap = C.size_t(len(values))
	}
}

func FromReprRefreshBucketsGenerated(src *RefreshBuckets) *raft_serverpbproto.RefreshBuckets {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.RefreshBuckets{}
	out.Version = uint64(src.version)
	out.Keys = runtime.CopyBytesSlice(unsafe.Pointer(&src.keys))
	if src.sizes.data != nil && src.sizes.len > 0 {
		length := int(src.sizes.len)
		values := unsafe.Slice((*C.uint64_t)(unsafe.Pointer(src.sizes.data)), length)
		out.Sizes = make([]uint64, 0, length)
		for _, value := range values {
			out.Sizes = append(out.Sizes, uint64(value))
		}
	}
	return out
}

func NewReprRegionLocalStateGenerated(arena *runtime.Arena, src *raft_serverpbproto.RegionLocalState) *RegionLocalState {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RegionLocalState)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_RegionLocalState)))
	IntoReprRegionLocalStateGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionLocalStateGenerated(arena *runtime.Arena, dst *RegionLocalState, src *raft_serverpbproto.RegionLocalState) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.state = C.int32_t(int32(src.GetState()))
	if value := src.GetRegion(); value != nil {
		dst.region = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
	} else {
		dst.region = nil
	}
	if value := src.GetMergeState(); value != nil {
		dst.merge_state = NewReprMergeStateGenerated(arena, value)
	} else {
		dst.merge_state = nil
	}
	dst.tablet_index = C.uint64_t(src.GetTabletIndex())
	if values := src.GetRemovedRecords(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.metapb_Peer)(nil)))
		array := unsafe.Slice((**C.metapb_Peer)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.metapb_Peer)(unsafe.Pointer(metapbffi.NewReprPeerGenerated(arena, value)))
		}
		dst.removed_records.data = (**C.metapb_Peer)(ptr)
		dst.removed_records.len = C.size_t(len(values))
		dst.removed_records.cap = C.size_t(len(values))
	}
	if values := src.GetMergedRecords(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*MergedRecord)(nil)))
		array := unsafe.Slice((**MergedRecord)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprMergedRecordGenerated(arena, value)
		}
		dst.merged_records.data = (**MergedRecord)(ptr)
		dst.merged_records.len = C.size_t(len(values))
		dst.merged_records.cap = C.size_t(len(values))
	}
}

func FromReprRegionLocalStateGenerated(src *RegionLocalState) *raft_serverpbproto.RegionLocalState {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.RegionLocalState{}
	out.State = raft_serverpbproto.PeerState(int32(src.state))
	if src.region != nil {
		out.Region = metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(src.region)))
	}
	if src.merge_state != nil {
		out.MergeState = FromReprMergeStateGenerated(src.merge_state)
	}
	out.TabletIndex = uint64(src.tablet_index)
	if src.removed_records.data != nil && src.removed_records.len > 0 {
		length := int(src.removed_records.len)
		ptrs := unsafe.Slice((**C.metapb_Peer)(unsafe.Pointer(src.removed_records.data)), length)
		out.RemovedRecords = make([]*metapbproto.Peer, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.RemovedRecords = append(out.RemovedRecords, metapbffi.FromReprPeerGenerated((*metapbffi.Peer)(unsafe.Pointer(ptr))))
		}
	}
	if src.merged_records.data != nil && src.merged_records.len > 0 {
		length := int(src.merged_records.len)
		ptrs := unsafe.Slice((**MergedRecord)(unsafe.Pointer(src.merged_records.data)), length)
		out.MergedRecords = make([]*raft_serverpbproto.MergedRecord, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.MergedRecords = append(out.MergedRecords, FromReprMergedRecordGenerated(ptr))
		}
	}
	return out
}

func NewReprRegionSequenceNumberRelationGenerated(arena *runtime.Arena, src *raft_serverpbproto.RegionSequenceNumberRelation) *RegionSequenceNumberRelation {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RegionSequenceNumberRelation)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_RegionSequenceNumberRelation)))
	IntoReprRegionSequenceNumberRelationGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionSequenceNumberRelationGenerated(arena *runtime.Arena, dst *RegionSequenceNumberRelation, src *raft_serverpbproto.RegionSequenceNumberRelation) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
	dst.sequence_number = C.uint64_t(src.GetSequenceNumber())
	if value := src.GetApplyState(); value != nil {
		dst.apply_state = NewReprRaftApplyStateGenerated(arena, value)
	} else {
		dst.apply_state = nil
	}
	if value := src.GetRegionState(); value != nil {
		dst.region_state = NewReprRegionLocalStateGenerated(arena, value)
	} else {
		dst.region_state = nil
	}
}

func FromReprRegionSequenceNumberRelationGenerated(src *RegionSequenceNumberRelation) *raft_serverpbproto.RegionSequenceNumberRelation {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.RegionSequenceNumberRelation{}
	out.RegionId = uint64(src.region_id)
	out.SequenceNumber = uint64(src.sequence_number)
	if src.apply_state != nil {
		out.ApplyState = FromReprRaftApplyStateGenerated(src.apply_state)
	}
	if src.region_state != nil {
		out.RegionState = FromReprRegionLocalStateGenerated(src.region_state)
	}
	return out
}

func NewReprSnapshotCFFileGenerated(arena *runtime.Arena, src *raft_serverpbproto.SnapshotCFFile) *SnapshotCFFile {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SnapshotCFFile)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_SnapshotCFFile)))
	IntoReprSnapshotCFFileGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSnapshotCFFileGenerated(arena *runtime.Arena, dst *SnapshotCFFile, src *raft_serverpbproto.SnapshotCFFile) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetCf()); length > 0 {
		dst.cf.data = (*C.char)(data)
		dst.cf.len = C.size_t(length)
	}
	dst.size = C.uint64_t(src.GetSize_())
	dst.checksum = C.uint32_t(src.GetChecksum())
}

func FromReprSnapshotCFFileGenerated(src *SnapshotCFFile) *raft_serverpbproto.SnapshotCFFile {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.SnapshotCFFile{}
	out.Cf = runtime.StringFrom(unsafe.Pointer(src.cf.data), int(src.cf.len))
	out.Size_ = uint64(src.size)
	out.Checksum = uint32(src.checksum)
	return out
}

func NewReprSnapshotChunkGenerated(arena *runtime.Arena, src *raft_serverpbproto.SnapshotChunk) *SnapshotChunk {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SnapshotChunk)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_SnapshotChunk)))
	IntoReprSnapshotChunkGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSnapshotChunkGenerated(arena *runtime.Arena, dst *SnapshotChunk, src *raft_serverpbproto.SnapshotChunk) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetMessage(); value != nil {
		dst.message = NewReprRaftMessageGenerated(arena, value)
	} else {
		dst.message = nil
	}
	if data, length := arena.AllocBytes(src.GetData()); length > 0 {
		dst.data.data = (*C.uint8_t)(data)
		dst.data.len = C.size_t(length)
	}
}

func FromReprSnapshotChunkGenerated(src *SnapshotChunk) *raft_serverpbproto.SnapshotChunk {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.SnapshotChunk{}
	if src.message != nil {
		out.Message = FromReprRaftMessageGenerated(src.message)
	}
	out.Data = runtime.BytesFrom(unsafe.Pointer(src.data.data), int(src.data.len))
	return out
}

func NewReprSnapshotMetaGenerated(arena *runtime.Arena, src *raft_serverpbproto.SnapshotMeta) *SnapshotMeta {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SnapshotMeta)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_SnapshotMeta)))
	IntoReprSnapshotMetaGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSnapshotMetaGenerated(arena *runtime.Arena, dst *SnapshotMeta, src *raft_serverpbproto.SnapshotMeta) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetCfFiles(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*SnapshotCFFile)(nil)))
		array := unsafe.Slice((**SnapshotCFFile)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprSnapshotCFFileGenerated(arena, value)
		}
		dst.cf_files.data = (**SnapshotCFFile)(ptr)
		dst.cf_files.len = C.size_t(len(values))
		dst.cf_files.cap = C.size_t(len(values))
	}
	dst.for_balance = C.bool(src.GetForBalance())
	dst.for_witness = C.bool(src.GetForWitness())
	dst.start = C.uint64_t(src.GetStart())
	dst.generate_duration_sec = C.uint64_t(src.GetGenerateDurationSec())
	if data, length := arena.AllocString(src.GetTabletSnapPath()); length > 0 {
		dst.tablet_snap_path.data = (*C.char)(data)
		dst.tablet_snap_path.len = C.size_t(length)
	}
	dst.commit_index_hint = C.uint64_t(src.GetCommitIndexHint())
}

func FromReprSnapshotMetaGenerated(src *SnapshotMeta) *raft_serverpbproto.SnapshotMeta {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.SnapshotMeta{}
	if src.cf_files.data != nil && src.cf_files.len > 0 {
		length := int(src.cf_files.len)
		ptrs := unsafe.Slice((**SnapshotCFFile)(unsafe.Pointer(src.cf_files.data)), length)
		out.CfFiles = make([]*raft_serverpbproto.SnapshotCFFile, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.CfFiles = append(out.CfFiles, FromReprSnapshotCFFileGenerated(ptr))
		}
	}
	out.ForBalance = bool(src.for_balance)
	out.ForWitness = bool(src.for_witness)
	out.Start = uint64(src.start)
	out.GenerateDurationSec = uint64(src.generate_duration_sec)
	out.TabletSnapPath = runtime.StringFrom(unsafe.Pointer(src.tablet_snap_path.data), int(src.tablet_snap_path.len))
	out.CommitIndexHint = uint64(src.commit_index_hint)
	return out
}

func NewReprStoreIdentGenerated(arena *runtime.Arena, src *raft_serverpbproto.StoreIdent) *StoreIdent {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*StoreIdent)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_StoreIdent)))
	IntoReprStoreIdentGenerated(arena, ptr, src)
	return ptr
}

func IntoReprStoreIdentGenerated(arena *runtime.Arena, dst *StoreIdent, src *raft_serverpbproto.StoreIdent) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.cluster_id = C.uint64_t(src.GetClusterId())
	dst.store_id = C.uint64_t(src.GetStoreId())
	dst.api_version = C.int32_t(int32(src.GetApiVersion()))
}

func FromReprStoreIdentGenerated(src *StoreIdent) *raft_serverpbproto.StoreIdent {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.StoreIdent{}
	out.ClusterId = uint64(src.cluster_id)
	out.StoreId = uint64(src.store_id)
	out.ApiVersion = kvrpcpbproto.APIVersion(int32(src.api_version))
	return out
}

func NewReprStoreRecoverStateGenerated(arena *runtime.Arena, src *raft_serverpbproto.StoreRecoverState) *StoreRecoverState {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*StoreRecoverState)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_StoreRecoverState)))
	IntoReprStoreRecoverStateGenerated(arena, ptr, src)
	return ptr
}

func IntoReprStoreRecoverStateGenerated(arena *runtime.Arena, dst *StoreRecoverState, src *raft_serverpbproto.StoreRecoverState) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.seqno = C.uint64_t(src.GetSeqno())
}

func FromReprStoreRecoverStateGenerated(src *StoreRecoverState) *raft_serverpbproto.StoreRecoverState {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.StoreRecoverState{}
	out.Seqno = uint64(src.seqno)
	return out
}

func NewReprTabletSnapshotEndGenerated(arena *runtime.Arena, src *raft_serverpbproto.TabletSnapshotEnd) *TabletSnapshotEnd {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TabletSnapshotEnd)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_TabletSnapshotEnd)))
	IntoReprTabletSnapshotEndGenerated(arena, ptr, src)
	return ptr
}

func IntoReprTabletSnapshotEndGenerated(arena *runtime.Arena, dst *TabletSnapshotEnd, src *raft_serverpbproto.TabletSnapshotEnd) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.checksum = C.uint64_t(src.GetChecksum())
}

func FromReprTabletSnapshotEndGenerated(src *TabletSnapshotEnd) *raft_serverpbproto.TabletSnapshotEnd {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.TabletSnapshotEnd{}
	out.Checksum = uint64(src.checksum)
	return out
}

func NewReprTabletSnapshotFileChunkGenerated(arena *runtime.Arena, src *raft_serverpbproto.TabletSnapshotFileChunk) *TabletSnapshotFileChunk {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TabletSnapshotFileChunk)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_TabletSnapshotFileChunk)))
	IntoReprTabletSnapshotFileChunkGenerated(arena, ptr, src)
	return ptr
}

func IntoReprTabletSnapshotFileChunkGenerated(arena *runtime.Arena, dst *TabletSnapshotFileChunk, src *raft_serverpbproto.TabletSnapshotFileChunk) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.file_size = C.uint64_t(src.GetFileSize())
	if data, length := arena.AllocString(src.GetFileName()); length > 0 {
		dst.file_name.data = (*C.char)(data)
		dst.file_name.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetData()); length > 0 {
		dst.data.data = (*C.uint8_t)(data)
		dst.data.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetIv()); length > 0 {
		dst.iv.data = (*C.uint8_t)(data)
		dst.iv.len = C.size_t(length)
	}
	if value := src.GetKey(); value != nil {
		dst.key = (*C.encryptionpb_DataKey)(unsafe.Pointer(encryptionpbffi.NewReprDataKeyGenerated(arena, value)))
	} else {
		dst.key = nil
	}
}

func FromReprTabletSnapshotFileChunkGenerated(src *TabletSnapshotFileChunk) *raft_serverpbproto.TabletSnapshotFileChunk {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.TabletSnapshotFileChunk{}
	out.FileSize = uint64(src.file_size)
	out.FileName = runtime.StringFrom(unsafe.Pointer(src.file_name.data), int(src.file_name.len))
	out.Data = runtime.BytesFrom(unsafe.Pointer(src.data.data), int(src.data.len))
	out.Iv = runtime.BytesFrom(unsafe.Pointer(src.iv.data), int(src.iv.len))
	if src.key != nil {
		out.Key = encryptionpbffi.FromReprDataKeyGenerated((*encryptionpbffi.DataKey)(unsafe.Pointer(src.key)))
	}
	return out
}

func NewReprTabletSnapshotFileMetaGenerated(arena *runtime.Arena, src *raft_serverpbproto.TabletSnapshotFileMeta) *TabletSnapshotFileMeta {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TabletSnapshotFileMeta)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_TabletSnapshotFileMeta)))
	IntoReprTabletSnapshotFileMetaGenerated(arena, ptr, src)
	return ptr
}

func IntoReprTabletSnapshotFileMetaGenerated(arena *runtime.Arena, dst *TabletSnapshotFileMeta, src *raft_serverpbproto.TabletSnapshotFileMeta) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.file_size = C.uint64_t(src.GetFileSize())
	if data, length := arena.AllocString(src.GetFileName()); length > 0 {
		dst.file_name.data = (*C.char)(data)
		dst.file_name.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetHeadChunk()); length > 0 {
		dst.head_chunk.data = (*C.uint8_t)(data)
		dst.head_chunk.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetTrailingChunk()); length > 0 {
		dst.trailing_chunk.data = (*C.uint8_t)(data)
		dst.trailing_chunk.len = C.size_t(length)
	}
}

func FromReprTabletSnapshotFileMetaGenerated(src *TabletSnapshotFileMeta) *raft_serverpbproto.TabletSnapshotFileMeta {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.TabletSnapshotFileMeta{}
	out.FileSize = uint64(src.file_size)
	out.FileName = runtime.StringFrom(unsafe.Pointer(src.file_name.data), int(src.file_name.len))
	out.HeadChunk = runtime.BytesFrom(unsafe.Pointer(src.head_chunk.data), int(src.head_chunk.len))
	out.TrailingChunk = runtime.BytesFrom(unsafe.Pointer(src.trailing_chunk.data), int(src.trailing_chunk.len))
	return out
}

func NewReprTabletSnapshotHeadGenerated(arena *runtime.Arena, src *raft_serverpbproto.TabletSnapshotHead) *TabletSnapshotHead {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TabletSnapshotHead)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_TabletSnapshotHead)))
	IntoReprTabletSnapshotHeadGenerated(arena, ptr, src)
	return ptr
}

func IntoReprTabletSnapshotHeadGenerated(arena *runtime.Arena, dst *TabletSnapshotHead, src *raft_serverpbproto.TabletSnapshotHead) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetMessage(); value != nil {
		dst.message = NewReprRaftMessageGenerated(arena, value)
	} else {
		dst.message = nil
	}
	dst.use_cache = C.bool(src.GetUseCache())
}

func FromReprTabletSnapshotHeadGenerated(src *TabletSnapshotHead) *raft_serverpbproto.TabletSnapshotHead {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.TabletSnapshotHead{}
	if src.message != nil {
		out.Message = FromReprRaftMessageGenerated(src.message)
	}
	out.UseCache = bool(src.use_cache)
	return out
}

func NewReprTabletSnapshotPreviewGenerated(arena *runtime.Arena, src *raft_serverpbproto.TabletSnapshotPreview) *TabletSnapshotPreview {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TabletSnapshotPreview)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_TabletSnapshotPreview)))
	IntoReprTabletSnapshotPreviewGenerated(arena, ptr, src)
	return ptr
}

func IntoReprTabletSnapshotPreviewGenerated(arena *runtime.Arena, dst *TabletSnapshotPreview, src *raft_serverpbproto.TabletSnapshotPreview) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetMetas(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*TabletSnapshotFileMeta)(nil)))
		array := unsafe.Slice((**TabletSnapshotFileMeta)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprTabletSnapshotFileMetaGenerated(arena, value)
		}
		dst.metas.data = (**TabletSnapshotFileMeta)(ptr)
		dst.metas.len = C.size_t(len(values))
		dst.metas.cap = C.size_t(len(values))
	}
	dst.end = C.bool(src.GetEnd())
}

func FromReprTabletSnapshotPreviewGenerated(src *TabletSnapshotPreview) *raft_serverpbproto.TabletSnapshotPreview {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.TabletSnapshotPreview{}
	if src.metas.data != nil && src.metas.len > 0 {
		length := int(src.metas.len)
		ptrs := unsafe.Slice((**TabletSnapshotFileMeta)(unsafe.Pointer(src.metas.data)), length)
		out.Metas = make([]*raft_serverpbproto.TabletSnapshotFileMeta, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Metas = append(out.Metas, FromReprTabletSnapshotFileMetaGenerated(ptr))
		}
	}
	out.End = bool(src.end)
	return out
}

func NewReprTabletSnapshotRequestGenerated(arena *runtime.Arena, src *raft_serverpbproto.TabletSnapshotRequest) *TabletSnapshotRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TabletSnapshotRequest)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_TabletSnapshotRequest)))
	IntoReprTabletSnapshotRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprTabletSnapshotRequestGenerated(arena *runtime.Arena, dst *TabletSnapshotRequest, src *raft_serverpbproto.TabletSnapshotRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.payload_case = 0
	switch value := src.GetPayload().(type) {
	case *raft_serverpbproto.TabletSnapshotRequest_Head:
		dst.payload_case = C.int32_t(1)
		if value.Head != nil {
			dst.head = NewReprTabletSnapshotHeadGenerated(arena, value.Head)
		} else {
			dst.head = nil
		}
	case *raft_serverpbproto.TabletSnapshotRequest_Preview:
		dst.payload_case = C.int32_t(2)
		if value.Preview != nil {
			dst.preview = NewReprTabletSnapshotPreviewGenerated(arena, value.Preview)
		} else {
			dst.preview = nil
		}
	case *raft_serverpbproto.TabletSnapshotRequest_Chunk:
		dst.payload_case = C.int32_t(3)
		if value.Chunk != nil {
			dst.chunk = NewReprTabletSnapshotFileChunkGenerated(arena, value.Chunk)
		} else {
			dst.chunk = nil
		}
	case *raft_serverpbproto.TabletSnapshotRequest_End:
		dst.payload_case = C.int32_t(4)
		if value.End != nil {
			dst.end = NewReprTabletSnapshotEndGenerated(arena, value.End)
		} else {
			dst.end = nil
		}
	default:
		dst.payload_case = 0
	}
}

func FromReprTabletSnapshotRequestGenerated(src *TabletSnapshotRequest) *raft_serverpbproto.TabletSnapshotRequest {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.TabletSnapshotRequest{}
	switch int32(src.payload_case) {
	case 1:
		out.Payload = &raft_serverpbproto.TabletSnapshotRequest_Head{
			Head: FromReprTabletSnapshotHeadGenerated(src.head),
		}
	case 2:
		out.Payload = &raft_serverpbproto.TabletSnapshotRequest_Preview{
			Preview: FromReprTabletSnapshotPreviewGenerated(src.preview),
		}
	case 3:
		out.Payload = &raft_serverpbproto.TabletSnapshotRequest_Chunk{
			Chunk: FromReprTabletSnapshotFileChunkGenerated(src.chunk),
		}
	case 4:
		out.Payload = &raft_serverpbproto.TabletSnapshotRequest_End{
			End: FromReprTabletSnapshotEndGenerated(src.end),
		}
	}
	return out
}

func NewReprTabletSnapshotResponseGenerated(arena *runtime.Arena, src *raft_serverpbproto.TabletSnapshotResponse) *TabletSnapshotResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TabletSnapshotResponse)(arena.AllocZero(uintptr(C.sizeof_raft_serverpb_TabletSnapshotResponse)))
	IntoReprTabletSnapshotResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprTabletSnapshotResponseGenerated(arena *runtime.Arena, dst *TabletSnapshotResponse, src *raft_serverpbproto.TabletSnapshotResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetFiles(); value != nil {
		dst.files = NewReprAcceptedSnapshotFilesGenerated(arena, value)
	} else {
		dst.files = nil
	}
}

func FromReprTabletSnapshotResponseGenerated(src *TabletSnapshotResponse) *raft_serverpbproto.TabletSnapshotResponse {
	if src == nil {
		return nil
	}
	out := &raft_serverpbproto.TabletSnapshotResponse{}
	if src.files != nil {
		out.Files = FromReprAcceptedSnapshotFilesGenerated(src.files)
	}
	return out
}
