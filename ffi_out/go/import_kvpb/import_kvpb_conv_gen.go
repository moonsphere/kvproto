//go:build kvffi_gen
// +build kvffi_gen

package import_kvpb

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"
	import_sstpbffi "github.com/pingcap/kvproto/ffi_out/go/import_sstpb"
	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
	import_kvpbproto "github.com/pingcap/kvproto/pkg/import_kvpb"
)

func NewReprCleanupEngineRequestGenerated(arena *runtime.Arena, src *import_kvpbproto.CleanupEngineRequest) *CleanupEngineRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CleanupEngineRequest)(arena.AllocZero(uintptr(C.sizeof_import_kvpb_CleanupEngineRequest)))
	IntoReprCleanupEngineRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCleanupEngineRequestGenerated(arena *runtime.Arena, dst *CleanupEngineRequest, src *import_kvpbproto.CleanupEngineRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetUuid()); length > 0 {
		dst.uuid.data = (*C.uint8_t)(data)
		dst.uuid.len = C.size_t(length)
	}
}

func FromReprCleanupEngineRequestGenerated(src *CleanupEngineRequest) *import_kvpbproto.CleanupEngineRequest {
	if src == nil {
		return nil
	}
	out := &import_kvpbproto.CleanupEngineRequest{}
	out.Uuid = runtime.BytesFrom(unsafe.Pointer(src.uuid.data), int(src.uuid.len))
	return out
}

func NewReprCleanupEngineResponseGenerated(arena *runtime.Arena, src *import_kvpbproto.CleanupEngineResponse) *CleanupEngineResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CleanupEngineResponse)(arena.AllocZero(uintptr(C.sizeof_import_kvpb_CleanupEngineResponse)))
	IntoReprCleanupEngineResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCleanupEngineResponseGenerated(arena *runtime.Arena, dst *CleanupEngineResponse, src *import_kvpbproto.CleanupEngineResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprCleanupEngineResponseGenerated(src *CleanupEngineResponse) *import_kvpbproto.CleanupEngineResponse {
	if src == nil {
		return nil
	}
	out := &import_kvpbproto.CleanupEngineResponse{}
	return out
}

func NewReprCloseEngineRequestGenerated(arena *runtime.Arena, src *import_kvpbproto.CloseEngineRequest) *CloseEngineRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CloseEngineRequest)(arena.AllocZero(uintptr(C.sizeof_import_kvpb_CloseEngineRequest)))
	IntoReprCloseEngineRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCloseEngineRequestGenerated(arena *runtime.Arena, dst *CloseEngineRequest, src *import_kvpbproto.CloseEngineRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetUuid()); length > 0 {
		dst.uuid.data = (*C.uint8_t)(data)
		dst.uuid.len = C.size_t(length)
	}
}

func FromReprCloseEngineRequestGenerated(src *CloseEngineRequest) *import_kvpbproto.CloseEngineRequest {
	if src == nil {
		return nil
	}
	out := &import_kvpbproto.CloseEngineRequest{}
	out.Uuid = runtime.BytesFrom(unsafe.Pointer(src.uuid.data), int(src.uuid.len))
	return out
}

func NewReprCloseEngineResponseGenerated(arena *runtime.Arena, src *import_kvpbproto.CloseEngineResponse) *CloseEngineResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CloseEngineResponse)(arena.AllocZero(uintptr(C.sizeof_import_kvpb_CloseEngineResponse)))
	IntoReprCloseEngineResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCloseEngineResponseGenerated(arena *runtime.Arena, dst *CloseEngineResponse, src *import_kvpbproto.CloseEngineResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetError(); value != nil {
		dst.error = NewReprErrorGenerated(arena, value)
	} else {
		dst.error = nil
	}
}

func FromReprCloseEngineResponseGenerated(src *CloseEngineResponse) *import_kvpbproto.CloseEngineResponse {
	if src == nil {
		return nil
	}
	out := &import_kvpbproto.CloseEngineResponse{}
	if src.error != nil {
		out.Error = FromReprErrorGenerated(src.error)
	}
	return out
}

func NewReprCompactClusterRequestGenerated(arena *runtime.Arena, src *import_kvpbproto.CompactClusterRequest) *CompactClusterRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CompactClusterRequest)(arena.AllocZero(uintptr(C.sizeof_import_kvpb_CompactClusterRequest)))
	IntoReprCompactClusterRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCompactClusterRequestGenerated(arena *runtime.Arena, dst *CompactClusterRequest, src *import_kvpbproto.CompactClusterRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetPdAddr()); length > 0 {
		dst.pd_addr.data = (*C.char)(data)
		dst.pd_addr.len = C.size_t(length)
	}
	if value := src.GetRequest(); value != nil {
		dst.request = (*C.import_sstpb_CompactRequest)(unsafe.Pointer(import_sstpbffi.NewReprCompactRequestGenerated(arena, value)))
	} else {
		dst.request = nil
	}
}

func FromReprCompactClusterRequestGenerated(src *CompactClusterRequest) *import_kvpbproto.CompactClusterRequest {
	if src == nil {
		return nil
	}
	out := &import_kvpbproto.CompactClusterRequest{}
	out.PdAddr = runtime.StringFrom(unsafe.Pointer(src.pd_addr.data), int(src.pd_addr.len))
	if src.request != nil {
		out.Request = import_sstpbffi.FromReprCompactRequestGenerated((*import_sstpbffi.CompactRequest)(unsafe.Pointer(src.request)))
	}
	return out
}

func NewReprCompactClusterResponseGenerated(arena *runtime.Arena, src *import_kvpbproto.CompactClusterResponse) *CompactClusterResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CompactClusterResponse)(arena.AllocZero(uintptr(C.sizeof_import_kvpb_CompactClusterResponse)))
	IntoReprCompactClusterResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCompactClusterResponseGenerated(arena *runtime.Arena, dst *CompactClusterResponse, src *import_kvpbproto.CompactClusterResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprCompactClusterResponseGenerated(src *CompactClusterResponse) *import_kvpbproto.CompactClusterResponse {
	if src == nil {
		return nil
	}
	out := &import_kvpbproto.CompactClusterResponse{}
	return out
}

func NewReprErrorGenerated(arena *runtime.Arena, src *import_kvpbproto.Error) *Error {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Error)(arena.AllocZero(uintptr(C.sizeof_import_kvpb_Error)))
	IntoReprErrorGenerated(arena, ptr, src)
	return ptr
}

func IntoReprErrorGenerated(arena *runtime.Arena, dst *Error, src *import_kvpbproto.Error) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetEngineNotFound(); value != nil {
		dst.engine_not_found = NewReprError_EngineNotFoundGenerated(arena, value)
	} else {
		dst.engine_not_found = nil
	}
}

func FromReprErrorGenerated(src *Error) *import_kvpbproto.Error {
	if src == nil {
		return nil
	}
	out := &import_kvpbproto.Error{}
	if src.engine_not_found != nil {
		out.EngineNotFound = FromReprError_EngineNotFoundGenerated(src.engine_not_found)
	}
	return out
}

func NewReprError_EngineNotFoundGenerated(arena *runtime.Arena, src *import_kvpbproto.Error_EngineNotFound) *Error_EngineNotFound {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Error_EngineNotFound)(arena.AllocZero(uintptr(C.sizeof_import_kvpb_Error_EngineNotFound)))
	IntoReprError_EngineNotFoundGenerated(arena, ptr, src)
	return ptr
}

func IntoReprError_EngineNotFoundGenerated(arena *runtime.Arena, dst *Error_EngineNotFound, src *import_kvpbproto.Error_EngineNotFound) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetUuid()); length > 0 {
		dst.uuid.data = (*C.uint8_t)(data)
		dst.uuid.len = C.size_t(length)
	}
}

func FromReprError_EngineNotFoundGenerated(src *Error_EngineNotFound) *import_kvpbproto.Error_EngineNotFound {
	if src == nil {
		return nil
	}
	out := &import_kvpbproto.Error_EngineNotFound{}
	out.Uuid = runtime.BytesFrom(unsafe.Pointer(src.uuid.data), int(src.uuid.len))
	return out
}

func NewReprGetMetricsRequestGenerated(arena *runtime.Arena, src *import_kvpbproto.GetMetricsRequest) *GetMetricsRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetMetricsRequest)(arena.AllocZero(uintptr(C.sizeof_import_kvpb_GetMetricsRequest)))
	IntoReprGetMetricsRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetMetricsRequestGenerated(arena *runtime.Arena, dst *GetMetricsRequest, src *import_kvpbproto.GetMetricsRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprGetMetricsRequestGenerated(src *GetMetricsRequest) *import_kvpbproto.GetMetricsRequest {
	if src == nil {
		return nil
	}
	out := &import_kvpbproto.GetMetricsRequest{}
	return out
}

func NewReprGetMetricsResponseGenerated(arena *runtime.Arena, src *import_kvpbproto.GetMetricsResponse) *GetMetricsResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetMetricsResponse)(arena.AllocZero(uintptr(C.sizeof_import_kvpb_GetMetricsResponse)))
	IntoReprGetMetricsResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetMetricsResponseGenerated(arena *runtime.Arena, dst *GetMetricsResponse, src *import_kvpbproto.GetMetricsResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetPrometheus()); length > 0 {
		dst.prometheus.data = (*C.char)(data)
		dst.prometheus.len = C.size_t(length)
	}
}

func FromReprGetMetricsResponseGenerated(src *GetMetricsResponse) *import_kvpbproto.GetMetricsResponse {
	if src == nil {
		return nil
	}
	out := &import_kvpbproto.GetMetricsResponse{}
	out.Prometheus = runtime.StringFrom(unsafe.Pointer(src.prometheus.data), int(src.prometheus.len))
	return out
}

func NewReprGetVersionRequestGenerated(arena *runtime.Arena, src *import_kvpbproto.GetVersionRequest) *GetVersionRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetVersionRequest)(arena.AllocZero(uintptr(C.sizeof_import_kvpb_GetVersionRequest)))
	IntoReprGetVersionRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetVersionRequestGenerated(arena *runtime.Arena, dst *GetVersionRequest, src *import_kvpbproto.GetVersionRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprGetVersionRequestGenerated(src *GetVersionRequest) *import_kvpbproto.GetVersionRequest {
	if src == nil {
		return nil
	}
	out := &import_kvpbproto.GetVersionRequest{}
	return out
}

func NewReprGetVersionResponseGenerated(arena *runtime.Arena, src *import_kvpbproto.GetVersionResponse) *GetVersionResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetVersionResponse)(arena.AllocZero(uintptr(C.sizeof_import_kvpb_GetVersionResponse)))
	IntoReprGetVersionResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetVersionResponseGenerated(arena *runtime.Arena, dst *GetVersionResponse, src *import_kvpbproto.GetVersionResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetVersion()); length > 0 {
		dst.version.data = (*C.char)(data)
		dst.version.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetCommit()); length > 0 {
		dst.commit.data = (*C.char)(data)
		dst.commit.len = C.size_t(length)
	}
}

func FromReprGetVersionResponseGenerated(src *GetVersionResponse) *import_kvpbproto.GetVersionResponse {
	if src == nil {
		return nil
	}
	out := &import_kvpbproto.GetVersionResponse{}
	out.Version = runtime.StringFrom(unsafe.Pointer(src.version.data), int(src.version.len))
	out.Commit = runtime.StringFrom(unsafe.Pointer(src.commit.data), int(src.commit.len))
	return out
}

func NewReprImportEngineRequestGenerated(arena *runtime.Arena, src *import_kvpbproto.ImportEngineRequest) *ImportEngineRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ImportEngineRequest)(arena.AllocZero(uintptr(C.sizeof_import_kvpb_ImportEngineRequest)))
	IntoReprImportEngineRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprImportEngineRequestGenerated(arena *runtime.Arena, dst *ImportEngineRequest, src *import_kvpbproto.ImportEngineRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetUuid()); length > 0 {
		dst.uuid.data = (*C.uint8_t)(data)
		dst.uuid.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetPdAddr()); length > 0 {
		dst.pd_addr.data = (*C.char)(data)
		dst.pd_addr.len = C.size_t(length)
	}
}

func FromReprImportEngineRequestGenerated(src *ImportEngineRequest) *import_kvpbproto.ImportEngineRequest {
	if src == nil {
		return nil
	}
	out := &import_kvpbproto.ImportEngineRequest{}
	out.Uuid = runtime.BytesFrom(unsafe.Pointer(src.uuid.data), int(src.uuid.len))
	out.PdAddr = runtime.StringFrom(unsafe.Pointer(src.pd_addr.data), int(src.pd_addr.len))
	return out
}

func NewReprImportEngineResponseGenerated(arena *runtime.Arena, src *import_kvpbproto.ImportEngineResponse) *ImportEngineResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ImportEngineResponse)(arena.AllocZero(uintptr(C.sizeof_import_kvpb_ImportEngineResponse)))
	IntoReprImportEngineResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprImportEngineResponseGenerated(arena *runtime.Arena, dst *ImportEngineResponse, src *import_kvpbproto.ImportEngineResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprImportEngineResponseGenerated(src *ImportEngineResponse) *import_kvpbproto.ImportEngineResponse {
	if src == nil {
		return nil
	}
	out := &import_kvpbproto.ImportEngineResponse{}
	return out
}

func NewReprKVPairGenerated(arena *runtime.Arena, src *import_kvpbproto.KVPair) *KVPair {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*KVPair)(arena.AllocZero(uintptr(C.sizeof_import_kvpb_KVPair)))
	IntoReprKVPairGenerated(arena, ptr, src)
	return ptr
}

func IntoReprKVPairGenerated(arena *runtime.Arena, dst *KVPair, src *import_kvpbproto.KVPair) {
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

func FromReprKVPairGenerated(src *KVPair) *import_kvpbproto.KVPair {
	if src == nil {
		return nil
	}
	out := &import_kvpbproto.KVPair{}
	out.Key = runtime.BytesFrom(unsafe.Pointer(src.key.data), int(src.key.len))
	out.Value = runtime.BytesFrom(unsafe.Pointer(src.value.data), int(src.value.len))
	return out
}

func NewReprMutationGenerated(arena *runtime.Arena, src *import_kvpbproto.Mutation) *Mutation {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Mutation)(arena.AllocZero(uintptr(C.sizeof_import_kvpb_Mutation)))
	IntoReprMutationGenerated(arena, ptr, src)
	return ptr
}

func IntoReprMutationGenerated(arena *runtime.Arena, dst *Mutation, src *import_kvpbproto.Mutation) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.op = C.int32_t(int32(src.GetOp()))
	if data, length := arena.AllocBytes(src.GetKey()); length > 0 {
		dst.key.data = (*C.uint8_t)(data)
		dst.key.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetValue()); length > 0 {
		dst.value.data = (*C.uint8_t)(data)
		dst.value.len = C.size_t(length)
	}
}

func FromReprMutationGenerated(src *Mutation) *import_kvpbproto.Mutation {
	if src == nil {
		return nil
	}
	out := &import_kvpbproto.Mutation{}
	out.Op = import_kvpbproto.Mutation_OP(int32(src.op))
	out.Key = runtime.BytesFrom(unsafe.Pointer(src.key.data), int(src.key.len))
	out.Value = runtime.BytesFrom(unsafe.Pointer(src.value.data), int(src.value.len))
	return out
}

func NewReprOpenEngineRequestGenerated(arena *runtime.Arena, src *import_kvpbproto.OpenEngineRequest) *OpenEngineRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*OpenEngineRequest)(arena.AllocZero(uintptr(C.sizeof_import_kvpb_OpenEngineRequest)))
	IntoReprOpenEngineRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprOpenEngineRequestGenerated(arena *runtime.Arena, dst *OpenEngineRequest, src *import_kvpbproto.OpenEngineRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetUuid()); length > 0 {
		dst.uuid.data = (*C.uint8_t)(data)
		dst.uuid.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetKeyPrefix()); length > 0 {
		dst.key_prefix.data = (*C.uint8_t)(data)
		dst.key_prefix.len = C.size_t(length)
	}
}

func FromReprOpenEngineRequestGenerated(src *OpenEngineRequest) *import_kvpbproto.OpenEngineRequest {
	if src == nil {
		return nil
	}
	out := &import_kvpbproto.OpenEngineRequest{}
	out.Uuid = runtime.BytesFrom(unsafe.Pointer(src.uuid.data), int(src.uuid.len))
	out.KeyPrefix = runtime.BytesFrom(unsafe.Pointer(src.key_prefix.data), int(src.key_prefix.len))
	return out
}

func NewReprOpenEngineResponseGenerated(arena *runtime.Arena, src *import_kvpbproto.OpenEngineResponse) *OpenEngineResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*OpenEngineResponse)(arena.AllocZero(uintptr(C.sizeof_import_kvpb_OpenEngineResponse)))
	IntoReprOpenEngineResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprOpenEngineResponseGenerated(arena *runtime.Arena, dst *OpenEngineResponse, src *import_kvpbproto.OpenEngineResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprOpenEngineResponseGenerated(src *OpenEngineResponse) *import_kvpbproto.OpenEngineResponse {
	if src == nil {
		return nil
	}
	out := &import_kvpbproto.OpenEngineResponse{}
	return out
}

func NewReprSwitchModeRequestGenerated(arena *runtime.Arena, src *import_kvpbproto.SwitchModeRequest) *SwitchModeRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SwitchModeRequest)(arena.AllocZero(uintptr(C.sizeof_import_kvpb_SwitchModeRequest)))
	IntoReprSwitchModeRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSwitchModeRequestGenerated(arena *runtime.Arena, dst *SwitchModeRequest, src *import_kvpbproto.SwitchModeRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetPdAddr()); length > 0 {
		dst.pd_addr.data = (*C.char)(data)
		dst.pd_addr.len = C.size_t(length)
	}
	if value := src.GetRequest(); value != nil {
		dst.request = (*C.import_sstpb_SwitchModeRequest)(unsafe.Pointer(import_sstpbffi.NewReprSwitchModeRequestGenerated(arena, value)))
	} else {
		dst.request = nil
	}
}

func FromReprSwitchModeRequestGenerated(src *SwitchModeRequest) *import_kvpbproto.SwitchModeRequest {
	if src == nil {
		return nil
	}
	out := &import_kvpbproto.SwitchModeRequest{}
	out.PdAddr = runtime.StringFrom(unsafe.Pointer(src.pd_addr.data), int(src.pd_addr.len))
	if src.request != nil {
		out.Request = import_sstpbffi.FromReprSwitchModeRequestGenerated((*import_sstpbffi.SwitchModeRequest)(unsafe.Pointer(src.request)))
	}
	return out
}

func NewReprSwitchModeResponseGenerated(arena *runtime.Arena, src *import_kvpbproto.SwitchModeResponse) *SwitchModeResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SwitchModeResponse)(arena.AllocZero(uintptr(C.sizeof_import_kvpb_SwitchModeResponse)))
	IntoReprSwitchModeResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSwitchModeResponseGenerated(arena *runtime.Arena, dst *SwitchModeResponse, src *import_kvpbproto.SwitchModeResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprSwitchModeResponseGenerated(src *SwitchModeResponse) *import_kvpbproto.SwitchModeResponse {
	if src == nil {
		return nil
	}
	out := &import_kvpbproto.SwitchModeResponse{}
	return out
}

func NewReprWriteBatchGenerated(arena *runtime.Arena, src *import_kvpbproto.WriteBatch) *WriteBatch {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*WriteBatch)(arena.AllocZero(uintptr(C.sizeof_import_kvpb_WriteBatch)))
	IntoReprWriteBatchGenerated(arena, ptr, src)
	return ptr
}

func IntoReprWriteBatchGenerated(arena *runtime.Arena, dst *WriteBatch, src *import_kvpbproto.WriteBatch) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.commit_ts = C.uint64_t(src.GetCommitTs())
	if values := src.GetMutations(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*Mutation)(nil)))
		array := unsafe.Slice((**Mutation)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprMutationGenerated(arena, value)
		}
		dst.mutations.data = (**Mutation)(ptr)
		dst.mutations.len = C.size_t(len(values))
		dst.mutations.cap = C.size_t(len(values))
	}
}

func FromReprWriteBatchGenerated(src *WriteBatch) *import_kvpbproto.WriteBatch {
	if src == nil {
		return nil
	}
	out := &import_kvpbproto.WriteBatch{}
	out.CommitTs = uint64(src.commit_ts)
	if src.mutations.data != nil && src.mutations.len > 0 {
		length := int(src.mutations.len)
		ptrs := unsafe.Slice((**Mutation)(unsafe.Pointer(src.mutations.data)), length)
		out.Mutations = make([]*import_kvpbproto.Mutation, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Mutations = append(out.Mutations, FromReprMutationGenerated(ptr))
		}
	}
	return out
}

func NewReprWriteEngineRequestGenerated(arena *runtime.Arena, src *import_kvpbproto.WriteEngineRequest) *WriteEngineRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*WriteEngineRequest)(arena.AllocZero(uintptr(C.sizeof_import_kvpb_WriteEngineRequest)))
	IntoReprWriteEngineRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprWriteEngineRequestGenerated(arena *runtime.Arena, dst *WriteEngineRequest, src *import_kvpbproto.WriteEngineRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.chunk_case = 0
	switch value := src.GetChunk().(type) {
	case *import_kvpbproto.WriteEngineRequest_Head:
		dst.chunk_case = C.int32_t(1)
		if value.Head != nil {
			dst.head = NewReprWriteHeadGenerated(arena, value.Head)
		} else {
			dst.head = nil
		}
	case *import_kvpbproto.WriteEngineRequest_Batch:
		dst.chunk_case = C.int32_t(2)
		if value.Batch != nil {
			dst.batch = NewReprWriteBatchGenerated(arena, value.Batch)
		} else {
			dst.batch = nil
		}
	default:
		dst.chunk_case = 0
	}
}

func FromReprWriteEngineRequestGenerated(src *WriteEngineRequest) *import_kvpbproto.WriteEngineRequest {
	if src == nil {
		return nil
	}
	out := &import_kvpbproto.WriteEngineRequest{}
	switch int32(src.chunk_case) {
	case 1:
		out.Chunk = &import_kvpbproto.WriteEngineRequest_Head{
			Head: FromReprWriteHeadGenerated(src.head),
		}
	case 2:
		out.Chunk = &import_kvpbproto.WriteEngineRequest_Batch{
			Batch: FromReprWriteBatchGenerated(src.batch),
		}
	}
	return out
}

func NewReprWriteEngineResponseGenerated(arena *runtime.Arena, src *import_kvpbproto.WriteEngineResponse) *WriteEngineResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*WriteEngineResponse)(arena.AllocZero(uintptr(C.sizeof_import_kvpb_WriteEngineResponse)))
	IntoReprWriteEngineResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprWriteEngineResponseGenerated(arena *runtime.Arena, dst *WriteEngineResponse, src *import_kvpbproto.WriteEngineResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetError(); value != nil {
		dst.error = NewReprErrorGenerated(arena, value)
	} else {
		dst.error = nil
	}
}

func FromReprWriteEngineResponseGenerated(src *WriteEngineResponse) *import_kvpbproto.WriteEngineResponse {
	if src == nil {
		return nil
	}
	out := &import_kvpbproto.WriteEngineResponse{}
	if src.error != nil {
		out.Error = FromReprErrorGenerated(src.error)
	}
	return out
}

func NewReprWriteEngineV3RequestGenerated(arena *runtime.Arena, src *import_kvpbproto.WriteEngineV3Request) *WriteEngineV3Request {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*WriteEngineV3Request)(arena.AllocZero(uintptr(C.sizeof_import_kvpb_WriteEngineV3Request)))
	IntoReprWriteEngineV3RequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprWriteEngineV3RequestGenerated(arena *runtime.Arena, dst *WriteEngineV3Request, src *import_kvpbproto.WriteEngineV3Request) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetUuid()); length > 0 {
		dst.uuid.data = (*C.uint8_t)(data)
		dst.uuid.len = C.size_t(length)
	}
	dst.commit_ts = C.uint64_t(src.GetCommitTs())
	if values := src.GetPairs(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*KVPair)(nil)))
		array := unsafe.Slice((**KVPair)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprKVPairGenerated(arena, value)
		}
		dst.pairs.data = (**KVPair)(ptr)
		dst.pairs.len = C.size_t(len(values))
		dst.pairs.cap = C.size_t(len(values))
	}
}

func FromReprWriteEngineV3RequestGenerated(src *WriteEngineV3Request) *import_kvpbproto.WriteEngineV3Request {
	if src == nil {
		return nil
	}
	out := &import_kvpbproto.WriteEngineV3Request{}
	out.Uuid = runtime.BytesFrom(unsafe.Pointer(src.uuid.data), int(src.uuid.len))
	out.CommitTs = uint64(src.commit_ts)
	if src.pairs.data != nil && src.pairs.len > 0 {
		length := int(src.pairs.len)
		ptrs := unsafe.Slice((**KVPair)(unsafe.Pointer(src.pairs.data)), length)
		out.Pairs = make([]*import_kvpbproto.KVPair, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Pairs = append(out.Pairs, FromReprKVPairGenerated(ptr))
		}
	}
	return out
}

func NewReprWriteHeadGenerated(arena *runtime.Arena, src *import_kvpbproto.WriteHead) *WriteHead {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*WriteHead)(arena.AllocZero(uintptr(C.sizeof_import_kvpb_WriteHead)))
	IntoReprWriteHeadGenerated(arena, ptr, src)
	return ptr
}

func IntoReprWriteHeadGenerated(arena *runtime.Arena, dst *WriteHead, src *import_kvpbproto.WriteHead) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetUuid()); length > 0 {
		dst.uuid.data = (*C.uint8_t)(data)
		dst.uuid.len = C.size_t(length)
	}
}

func FromReprWriteHeadGenerated(src *WriteHead) *import_kvpbproto.WriteHead {
	if src == nil {
		return nil
	}
	out := &import_kvpbproto.WriteHead{}
	out.Uuid = runtime.BytesFrom(unsafe.Pointer(src.uuid.data), int(src.uuid.len))
	return out
}
