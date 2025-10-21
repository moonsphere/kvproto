//go:build kvffi_gen
// +build kvffi_gen

package replication_modepb

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"
	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
	replication_modepbproto "github.com/pingcap/kvproto/pkg/replication_modepb"
)

func NewReprDRAutoSyncGenerated(arena *runtime.Arena, src *replication_modepbproto.DRAutoSync) *DRAutoSync {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DRAutoSync)(arena.AllocZero(uintptr(C.sizeof_replication_modepb_DRAutoSync)))
	IntoReprDRAutoSyncGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDRAutoSyncGenerated(arena *runtime.Arena, dst *DRAutoSync, src *replication_modepbproto.DRAutoSync) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetLabelKey()); length > 0 {
		dst.label_key.data = (*C.char)(data)
		dst.label_key.len = C.size_t(length)
	}
	dst.state = C.int32_t(int32(src.GetState()))
	dst.state_id = C.uint64_t(src.GetStateId())
	dst.wait_sync_timeout_hint = C.int32_t(src.GetWaitSyncTimeoutHint())
	if values := src.GetAvailableStores(); len(values) > 0 {
		ptr := arena.AllocZero(uintptr(len(values)) * unsafe.Sizeof(C.uint64_t(0)))
		array := unsafe.Slice((*C.uint64_t)(ptr), len(values))
		for i, value := range values {
			array[i] = C.uint64_t(value)
		}
		dst.available_stores.data = (*C.uint64_t)(ptr)
		dst.available_stores.len = C.size_t(len(values))
		dst.available_stores.cap = C.size_t(len(values))
	}
	dst.pause_region_split = C.bool(src.GetPauseRegionSplit())
}

func FromReprDRAutoSyncGenerated(src *DRAutoSync) *replication_modepbproto.DRAutoSync {
	if src == nil {
		return nil
	}
	out := &replication_modepbproto.DRAutoSync{}
	out.LabelKey = runtime.StringFrom(unsafe.Pointer(src.label_key.data), int(src.label_key.len))
	out.State = replication_modepbproto.DRAutoSyncState(int32(src.state))
	out.StateId = uint64(src.state_id)
	out.WaitSyncTimeoutHint = int32(src.wait_sync_timeout_hint)
	if src.available_stores.data != nil && src.available_stores.len > 0 {
		length := int(src.available_stores.len)
		values := unsafe.Slice((*C.uint64_t)(unsafe.Pointer(src.available_stores.data)), length)
		out.AvailableStores = make([]uint64, 0, length)
		for _, value := range values {
			out.AvailableStores = append(out.AvailableStores, uint64(value))
		}
	}
	out.PauseRegionSplit = bool(src.pause_region_split)
	return out
}

func NewReprRegionReplicationStatusGenerated(arena *runtime.Arena, src *replication_modepbproto.RegionReplicationStatus) *RegionReplicationStatus {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RegionReplicationStatus)(arena.AllocZero(uintptr(C.sizeof_replication_modepb_RegionReplicationStatus)))
	IntoReprRegionReplicationStatusGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionReplicationStatusGenerated(arena *runtime.Arena, dst *RegionReplicationStatus, src *replication_modepbproto.RegionReplicationStatus) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.state = C.int32_t(int32(src.GetState()))
	dst.state_id = C.uint64_t(src.GetStateId())
}

func FromReprRegionReplicationStatusGenerated(src *RegionReplicationStatus) *replication_modepbproto.RegionReplicationStatus {
	if src == nil {
		return nil
	}
	out := &replication_modepbproto.RegionReplicationStatus{}
	out.State = replication_modepbproto.RegionReplicationState(int32(src.state))
	out.StateId = uint64(src.state_id)
	return out
}

func NewReprReplicationStatusGenerated(arena *runtime.Arena, src *replication_modepbproto.ReplicationStatus) *ReplicationStatus {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ReplicationStatus)(arena.AllocZero(uintptr(C.sizeof_replication_modepb_ReplicationStatus)))
	IntoReprReplicationStatusGenerated(arena, ptr, src)
	return ptr
}

func IntoReprReplicationStatusGenerated(arena *runtime.Arena, dst *ReplicationStatus, src *replication_modepbproto.ReplicationStatus) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.mode = C.int32_t(int32(src.GetMode()))
	if value := src.GetDrAutoSync(); value != nil {
		dst.dr_auto_sync = NewReprDRAutoSyncGenerated(arena, value)
	} else {
		dst.dr_auto_sync = nil
	}
}

func FromReprReplicationStatusGenerated(src *ReplicationStatus) *replication_modepbproto.ReplicationStatus {
	if src == nil {
		return nil
	}
	out := &replication_modepbproto.ReplicationStatus{}
	out.Mode = replication_modepbproto.ReplicationMode(int32(src.mode))
	if src.dr_auto_sync != nil {
		out.DrAutoSync = FromReprDRAutoSyncGenerated(src.dr_auto_sync)
	}
	return out
}

func NewReprStoreDRAutoSyncStatusGenerated(arena *runtime.Arena, src *replication_modepbproto.StoreDRAutoSyncStatus) *StoreDRAutoSyncStatus {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*StoreDRAutoSyncStatus)(arena.AllocZero(uintptr(C.sizeof_replication_modepb_StoreDRAutoSyncStatus)))
	IntoReprStoreDRAutoSyncStatusGenerated(arena, ptr, src)
	return ptr
}

func IntoReprStoreDRAutoSyncStatusGenerated(arena *runtime.Arena, dst *StoreDRAutoSyncStatus, src *replication_modepbproto.StoreDRAutoSyncStatus) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.state = C.int32_t(int32(src.GetState()))
	dst.state_id = C.uint64_t(src.GetStateId())
}

func FromReprStoreDRAutoSyncStatusGenerated(src *StoreDRAutoSyncStatus) *replication_modepbproto.StoreDRAutoSyncStatus {
	if src == nil {
		return nil
	}
	out := &replication_modepbproto.StoreDRAutoSyncStatus{}
	out.State = replication_modepbproto.DRAutoSyncState(int32(src.state))
	out.StateId = uint64(src.state_id)
	return out
}
