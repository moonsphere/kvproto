//go:build kvffi_gen
// +build kvffi_gen

package import_sstpb

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"
	backupffi "github.com/pingcap/kvproto/ffi_out/go/backup"
	encryptionpbffi "github.com/pingcap/kvproto/ffi_out/go/encryptionpb"
	errorpbffi "github.com/pingcap/kvproto/ffi_out/go/errorpb"
	kvrpcpbffi "github.com/pingcap/kvproto/ffi_out/go/kvrpcpb"
	metapbffi "github.com/pingcap/kvproto/ffi_out/go/metapb"
	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
	brpbproto "github.com/pingcap/kvproto/pkg/brpb"
	encryptionpbproto "github.com/pingcap/kvproto/pkg/encryptionpb"
	import_sstpbproto "github.com/pingcap/kvproto/pkg/import_sstpb"
	kvrpcpbproto "github.com/pingcap/kvproto/pkg/kvrpcpb"
)

func NewReprAddPartitionRangeRequestGenerated(arena *runtime.Arena, src *import_sstpbproto.AddPartitionRangeRequest) *AddPartitionRangeRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*AddPartitionRangeRequest)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_AddPartitionRangeRequest)))
	IntoReprAddPartitionRangeRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprAddPartitionRangeRequestGenerated(arena *runtime.Arena, dst *AddPartitionRangeRequest, src *import_sstpbproto.AddPartitionRangeRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetRange(); value != nil {
		dst.range_field = NewReprRangeGenerated(arena, value)
	} else {
		dst.range_field = nil
	}
	dst.ttl_seconds = C.uint64_t(src.GetTtlSeconds())
}

func FromReprAddPartitionRangeRequestGenerated(src *AddPartitionRangeRequest) *import_sstpbproto.AddPartitionRangeRequest {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.AddPartitionRangeRequest{}
	if src.range_field != nil {
		out.Range = FromReprRangeGenerated(src.range_field)
	}
	out.TtlSeconds = uint64(src.ttl_seconds)
	return out
}

func NewReprAddPartitionRangeResponseGenerated(arena *runtime.Arena, src *import_sstpbproto.AddPartitionRangeResponse) *AddPartitionRangeResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*AddPartitionRangeResponse)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_AddPartitionRangeResponse)))
	IntoReprAddPartitionRangeResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprAddPartitionRangeResponseGenerated(arena *runtime.Arena, dst *AddPartitionRangeResponse, src *import_sstpbproto.AddPartitionRangeResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprAddPartitionRangeResponseGenerated(src *AddPartitionRangeResponse) *import_sstpbproto.AddPartitionRangeResponse {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.AddPartitionRangeResponse{}
	return out
}

func NewReprApplyRequestGenerated(arena *runtime.Arena, src *import_sstpbproto.ApplyRequest) *ApplyRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ApplyRequest)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_ApplyRequest)))
	IntoReprApplyRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprApplyRequestGenerated(arena *runtime.Arena, dst *ApplyRequest, src *import_sstpbproto.ApplyRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetMeta(); value != nil {
		dst.meta = NewReprKVMetaGenerated(arena, value)
	} else {
		dst.meta = nil
	}
	{
		value := src.GetRewriteRule()
		dst.rewrite_rule = NewReprRewriteRuleGenerated(arena, &value)
	}
	if value := src.GetStorageBackend(); value != nil {
		dst.storage_backend = (*C.backup_StorageBackend)(unsafe.Pointer(backupffi.NewReprStorageBackendGenerated(arena, value)))
	} else {
		dst.storage_backend = nil
	}
	if value := src.GetContext(); value != nil {
		dst.context = (*C.kvrpcpb_Context)(unsafe.Pointer(kvrpcpbffi.NewReprContextGenerated(arena, value)))
	} else {
		dst.context = nil
	}
	if data, length := arena.AllocString(src.GetStorageCacheId()); length > 0 {
		dst.storage_cache_id.data = (*C.char)(data)
		dst.storage_cache_id.len = C.size_t(length)
	}
	if value := src.GetCipherInfo(); value != nil {
		dst.cipher_info = (*C.backup_CipherInfo)(unsafe.Pointer(backupffi.NewReprCipherInfoGenerated(arena, value)))
	} else {
		dst.cipher_info = nil
	}
	if values := src.GetMetas(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*KVMeta)(nil)))
		array := unsafe.Slice((**KVMeta)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprKVMetaGenerated(arena, value)
		}
		dst.metas.data = (**KVMeta)(ptr)
		dst.metas.len = C.size_t(len(values))
		dst.metas.cap = C.size_t(len(values))
	}
	if values := src.GetRewriteRules(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*RewriteRule)(nil)))
		array := unsafe.Slice((**RewriteRule)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprRewriteRuleGenerated(arena, value)
		}
		dst.rewrite_rules.data = (**RewriteRule)(ptr)
		dst.rewrite_rules.len = C.size_t(len(values))
		dst.rewrite_rules.cap = C.size_t(len(values))
	}
	if values := src.GetMasterKeys(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.encryptionpb_MasterKey)(nil)))
		array := unsafe.Slice((**C.encryptionpb_MasterKey)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.encryptionpb_MasterKey)(unsafe.Pointer(encryptionpbffi.NewReprMasterKeyGenerated(arena, value)))
		}
		dst.master_keys.data = (**C.encryptionpb_MasterKey)(ptr)
		dst.master_keys.len = C.size_t(len(values))
		dst.master_keys.cap = C.size_t(len(values))
	}
}

func FromReprApplyRequestGenerated(src *ApplyRequest) *import_sstpbproto.ApplyRequest {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.ApplyRequest{}
	if src.meta != nil {
		out.Meta = FromReprKVMetaGenerated(src.meta)
	}
	if src.rewrite_rule != nil {
		if result := FromReprRewriteRuleGenerated(src.rewrite_rule); result != nil {
			out.RewriteRule = *result
		}
	}
	if src.storage_backend != nil {
		out.StorageBackend = backupffi.FromReprStorageBackendGenerated((*backupffi.StorageBackend)(unsafe.Pointer(src.storage_backend)))
	}
	if src.context != nil {
		out.Context = kvrpcpbffi.FromReprContextGenerated((*kvrpcpbffi.Context)(unsafe.Pointer(src.context)))
	}
	out.StorageCacheId = runtime.StringFrom(unsafe.Pointer(src.storage_cache_id.data), int(src.storage_cache_id.len))
	if src.cipher_info != nil {
		out.CipherInfo = backupffi.FromReprCipherInfoGenerated((*backupffi.CipherInfo)(unsafe.Pointer(src.cipher_info)))
	}
	if src.metas.data != nil && src.metas.len > 0 {
		length := int(src.metas.len)
		ptrs := unsafe.Slice((**KVMeta)(unsafe.Pointer(src.metas.data)), length)
		out.Metas = make([]*import_sstpbproto.KVMeta, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Metas = append(out.Metas, FromReprKVMetaGenerated(ptr))
		}
	}
	if src.rewrite_rules.data != nil && src.rewrite_rules.len > 0 {
		length := int(src.rewrite_rules.len)
		ptrs := unsafe.Slice((**RewriteRule)(unsafe.Pointer(src.rewrite_rules.data)), length)
		out.RewriteRules = make([]*import_sstpbproto.RewriteRule, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.RewriteRules = append(out.RewriteRules, FromReprRewriteRuleGenerated(ptr))
		}
	}
	if src.master_keys.data != nil && src.master_keys.len > 0 {
		length := int(src.master_keys.len)
		ptrs := unsafe.Slice((**C.encryptionpb_MasterKey)(unsafe.Pointer(src.master_keys.data)), length)
		out.MasterKeys = make([]*encryptionpbproto.MasterKey, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.MasterKeys = append(out.MasterKeys, encryptionpbffi.FromReprMasterKeyGenerated((*encryptionpbffi.MasterKey)(unsafe.Pointer(ptr))))
		}
	}
	return out
}

func NewReprApplyResponseGenerated(arena *runtime.Arena, src *import_sstpbproto.ApplyResponse) *ApplyResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ApplyResponse)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_ApplyResponse)))
	IntoReprApplyResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprApplyResponseGenerated(arena *runtime.Arena, dst *ApplyResponse, src *import_sstpbproto.ApplyResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	{
		value := src.GetRange()
		dst.range_field = NewReprRangeGenerated(arena, &value)
	}
	if value := src.GetError(); value != nil {
		dst.error = NewReprErrorGenerated(arena, value)
	} else {
		dst.error = nil
	}
}

func FromReprApplyResponseGenerated(src *ApplyResponse) *import_sstpbproto.ApplyResponse {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.ApplyResponse{}
	if src.range_field != nil {
		if result := FromReprRangeGenerated(src.range_field); result != nil {
			out.Range = *result
		}
	}
	if src.error != nil {
		out.Error = FromReprErrorGenerated(src.error)
	}
	return out
}

func NewReprClearRequestGenerated(arena *runtime.Arena, src *import_sstpbproto.ClearRequest) *ClearRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ClearRequest)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_ClearRequest)))
	IntoReprClearRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprClearRequestGenerated(arena *runtime.Arena, dst *ClearRequest, src *import_sstpbproto.ClearRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetPrefix()); length > 0 {
		dst.prefix.data = (*C.char)(data)
		dst.prefix.len = C.size_t(length)
	}
}

func FromReprClearRequestGenerated(src *ClearRequest) *import_sstpbproto.ClearRequest {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.ClearRequest{}
	out.Prefix = runtime.StringFrom(unsafe.Pointer(src.prefix.data), int(src.prefix.len))
	return out
}

func NewReprClearResponseGenerated(arena *runtime.Arena, src *import_sstpbproto.ClearResponse) *ClearResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ClearResponse)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_ClearResponse)))
	IntoReprClearResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprClearResponseGenerated(arena *runtime.Arena, dst *ClearResponse, src *import_sstpbproto.ClearResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetError(); value != nil {
		dst.error = NewReprErrorGenerated(arena, value)
	} else {
		dst.error = nil
	}
}

func FromReprClearResponseGenerated(src *ClearResponse) *import_sstpbproto.ClearResponse {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.ClearResponse{}
	if src.error != nil {
		out.Error = FromReprErrorGenerated(src.error)
	}
	return out
}

func NewReprCompactRequestGenerated(arena *runtime.Arena, src *import_sstpbproto.CompactRequest) *CompactRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CompactRequest)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_CompactRequest)))
	IntoReprCompactRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCompactRequestGenerated(arena *runtime.Arena, dst *CompactRequest, src *import_sstpbproto.CompactRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetRange(); value != nil {
		dst.range_field = NewReprRangeGenerated(arena, value)
	} else {
		dst.range_field = nil
	}
	dst.output_level = C.int32_t(src.GetOutputLevel())
	if value := src.GetContext(); value != nil {
		dst.context = (*C.kvrpcpb_Context)(unsafe.Pointer(kvrpcpbffi.NewReprContextGenerated(arena, value)))
	} else {
		dst.context = nil
	}
}

func FromReprCompactRequestGenerated(src *CompactRequest) *import_sstpbproto.CompactRequest {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.CompactRequest{}
	if src.range_field != nil {
		out.Range = FromReprRangeGenerated(src.range_field)
	}
	out.OutputLevel = int32(src.output_level)
	if src.context != nil {
		out.Context = kvrpcpbffi.FromReprContextGenerated((*kvrpcpbffi.Context)(unsafe.Pointer(src.context)))
	}
	return out
}

func NewReprCompactResponseGenerated(arena *runtime.Arena, src *import_sstpbproto.CompactResponse) *CompactResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CompactResponse)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_CompactResponse)))
	IntoReprCompactResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCompactResponseGenerated(arena *runtime.Arena, dst *CompactResponse, src *import_sstpbproto.CompactResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprCompactResponseGenerated(src *CompactResponse) *import_sstpbproto.CompactResponse {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.CompactResponse{}
	return out
}

func NewReprDownloadRequestGenerated(arena *runtime.Arena, src *import_sstpbproto.DownloadRequest) *DownloadRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DownloadRequest)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_DownloadRequest)))
	IntoReprDownloadRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDownloadRequestGenerated(arena *runtime.Arena, dst *DownloadRequest, src *import_sstpbproto.DownloadRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetSsts(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*DownloadRequest_SstsEntry)(nil)))
		array := unsafe.Slice((**DownloadRequest_SstsEntry)(ptr), len(values))
		idx := 0
		for key, value := range values {
			entry := (*DownloadRequest_SstsEntry)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_DownloadRequest_SstsEntry)))
			if data, length := arena.AllocString(key); length > 0 {
				entry.key.data = (*C.char)(data)
				entry.key.len = C.size_t(length)
			} else {
				entry.key.data = nil
				entry.key.len = 0
			}
			if value != nil {
				entry.value = NewReprSSTMetaGenerated(arena, value)
			} else {
				entry.value = nil
			}
			array[idx] = entry
			idx++
		}
		dst.ssts.data = (**DownloadRequest_SstsEntry)(ptr)
		dst.ssts.len = C.size_t(len(values))
		dst.ssts.cap = C.size_t(len(values))
	}
	{
		value := src.GetSst()
		dst.sst = NewReprSSTMetaGenerated(arena, &value)
	}
	dst.resolved_ts = C.uint64_t(src.GetResolvedTs())
	if data, length := arena.AllocString(src.GetName()); length > 0 {
		dst.name.data = (*C.char)(data)
		dst.name.len = C.size_t(length)
	}
	{
		value := src.GetRewriteRule()
		dst.rewrite_rule = NewReprRewriteRuleGenerated(arena, &value)
	}
	if value := src.GetStorageBackend(); value != nil {
		dst.storage_backend = (*C.backup_StorageBackend)(unsafe.Pointer(backupffi.NewReprStorageBackendGenerated(arena, value)))
	} else {
		dst.storage_backend = nil
	}
	dst.is_raw_kv = C.bool(src.GetIsRawKv())
	if value := src.GetCipherInfo(); value != nil {
		dst.cipher_info = (*C.backup_CipherInfo)(unsafe.Pointer(backupffi.NewReprCipherInfoGenerated(arena, value)))
	} else {
		dst.cipher_info = nil
	}
	if data, length := arena.AllocString(src.GetStorageCacheId()); length > 0 {
		dst.storage_cache_id.data = (*C.char)(data)
		dst.storage_cache_id.len = C.size_t(length)
	}
	dst.request_type = C.int32_t(int32(src.GetRequestType()))
	if value := src.GetContext(); value != nil {
		dst.context = (*C.kvrpcpb_Context)(unsafe.Pointer(kvrpcpbffi.NewReprContextGenerated(arena, value)))
	} else {
		dst.context = nil
	}
	if values := src.GetSortedRewriteRules(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*RewriteRule)(nil)))
		array := unsafe.Slice((**RewriteRule)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprRewriteRuleGenerated(arena, value)
		}
		dst.sorted_rewrite_rules.data = (**RewriteRule)(ptr)
		dst.sorted_rewrite_rules.len = C.size_t(len(values))
		dst.sorted_rewrite_rules.cap = C.size_t(len(values))
	}
}

func FromReprDownloadRequestGenerated(src *DownloadRequest) *import_sstpbproto.DownloadRequest {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.DownloadRequest{}
	if src.ssts.data != nil && src.ssts.len > 0 {
		length := int(src.ssts.len)
		ptrs := unsafe.Slice((**DownloadRequest_SstsEntry)(unsafe.Pointer(src.ssts.data)), length)
		m := make(map[string]*import_sstpbproto.SSTMeta, length)
		for _, entry := range ptrs {
			if entry == nil {
				continue
			}
			key := runtime.StringFrom(unsafe.Pointer(entry.key.data), int(entry.key.len))
			value := FromReprSSTMetaGenerated(entry.value)
			m[key] = value
		}
		out.Ssts = m
	}
	if src.sst != nil {
		if result := FromReprSSTMetaGenerated(src.sst); result != nil {
			out.Sst = *result
		}
	}
	out.ResolvedTs = uint64(src.resolved_ts)
	out.Name = runtime.StringFrom(unsafe.Pointer(src.name.data), int(src.name.len))
	if src.rewrite_rule != nil {
		if result := FromReprRewriteRuleGenerated(src.rewrite_rule); result != nil {
			out.RewriteRule = *result
		}
	}
	if src.storage_backend != nil {
		out.StorageBackend = backupffi.FromReprStorageBackendGenerated((*backupffi.StorageBackend)(unsafe.Pointer(src.storage_backend)))
	}
	out.IsRawKv = bool(src.is_raw_kv)
	if src.cipher_info != nil {
		out.CipherInfo = backupffi.FromReprCipherInfoGenerated((*backupffi.CipherInfo)(unsafe.Pointer(src.cipher_info)))
	}
	out.StorageCacheId = runtime.StringFrom(unsafe.Pointer(src.storage_cache_id.data), int(src.storage_cache_id.len))
	out.RequestType = import_sstpbproto.DownloadRequestType(int32(src.request_type))
	if src.context != nil {
		out.Context = kvrpcpbffi.FromReprContextGenerated((*kvrpcpbffi.Context)(unsafe.Pointer(src.context)))
	}
	if src.sorted_rewrite_rules.data != nil && src.sorted_rewrite_rules.len > 0 {
		length := int(src.sorted_rewrite_rules.len)
		ptrs := unsafe.Slice((**RewriteRule)(unsafe.Pointer(src.sorted_rewrite_rules.data)), length)
		out.SortedRewriteRules = make([]*import_sstpbproto.RewriteRule, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.SortedRewriteRules = append(out.SortedRewriteRules, FromReprRewriteRuleGenerated(ptr))
		}
	}
	return out
}

func NewReprDownloadResponseGenerated(arena *runtime.Arena, src *import_sstpbproto.DownloadResponse) *DownloadResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DownloadResponse)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_DownloadResponse)))
	IntoReprDownloadResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDownloadResponseGenerated(arena *runtime.Arena, dst *DownloadResponse, src *import_sstpbproto.DownloadResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	{
		value := src.GetRange()
		dst.range_field = NewReprRangeGenerated(arena, &value)
	}
	dst.is_empty = C.bool(src.GetIsEmpty())
	if value := src.GetError(); value != nil {
		dst.error = NewReprErrorGenerated(arena, value)
	} else {
		dst.error = nil
	}
	dst.crc32 = C.uint32_t(src.GetCrc32())
	dst.length = C.uint64_t(src.GetLength())
	if values := src.GetSsts(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*SSTMeta)(nil)))
		array := unsafe.Slice((**SSTMeta)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprSSTMetaGenerated(arena, value)
		}
		dst.ssts.data = (**SSTMeta)(ptr)
		dst.ssts.len = C.size_t(len(values))
		dst.ssts.cap = C.size_t(len(values))
	}
}

func FromReprDownloadResponseGenerated(src *DownloadResponse) *import_sstpbproto.DownloadResponse {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.DownloadResponse{}
	if src.range_field != nil {
		if result := FromReprRangeGenerated(src.range_field); result != nil {
			out.Range = *result
		}
	}
	out.IsEmpty = bool(src.is_empty)
	if src.error != nil {
		out.Error = FromReprErrorGenerated(src.error)
	}
	out.Crc32 = uint32(src.crc32)
	out.Length = uint64(src.length)
	if src.ssts.data != nil && src.ssts.len > 0 {
		length := int(src.ssts.len)
		ptrs := unsafe.Slice((**SSTMeta)(unsafe.Pointer(src.ssts.data)), length)
		out.Ssts = make([]*import_sstpbproto.SSTMeta, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Ssts = append(out.Ssts, FromReprSSTMetaGenerated(ptr))
		}
	}
	return out
}

func NewReprDuplicateDetectRequestGenerated(arena *runtime.Arena, src *import_sstpbproto.DuplicateDetectRequest) *DuplicateDetectRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DuplicateDetectRequest)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_DuplicateDetectRequest)))
	IntoReprDuplicateDetectRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDuplicateDetectRequestGenerated(arena *runtime.Arena, dst *DuplicateDetectRequest, src *import_sstpbproto.DuplicateDetectRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetContext(); value != nil {
		dst.context = (*C.kvrpcpb_Context)(unsafe.Pointer(kvrpcpbffi.NewReprContextGenerated(arena, value)))
	} else {
		dst.context = nil
	}
	if data, length := arena.AllocBytes(src.GetStartKey()); length > 0 {
		dst.start_key.data = (*C.uint8_t)(data)
		dst.start_key.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetEndKey()); length > 0 {
		dst.end_key.data = (*C.uint8_t)(data)
		dst.end_key.len = C.size_t(length)
	}
	dst.key_only = C.bool(src.GetKeyOnly())
	dst.min_commit_ts = C.uint64_t(src.GetMinCommitTs())
}

func FromReprDuplicateDetectRequestGenerated(src *DuplicateDetectRequest) *import_sstpbproto.DuplicateDetectRequest {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.DuplicateDetectRequest{}
	if src.context != nil {
		out.Context = kvrpcpbffi.FromReprContextGenerated((*kvrpcpbffi.Context)(unsafe.Pointer(src.context)))
	}
	out.StartKey = runtime.BytesFrom(unsafe.Pointer(src.start_key.data), int(src.start_key.len))
	out.EndKey = runtime.BytesFrom(unsafe.Pointer(src.end_key.data), int(src.end_key.len))
	out.KeyOnly = bool(src.key_only)
	out.MinCommitTs = uint64(src.min_commit_ts)
	return out
}

func NewReprDuplicateDetectResponseGenerated(arena *runtime.Arena, src *import_sstpbproto.DuplicateDetectResponse) *DuplicateDetectResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DuplicateDetectResponse)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_DuplicateDetectResponse)))
	IntoReprDuplicateDetectResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDuplicateDetectResponseGenerated(arena *runtime.Arena, dst *DuplicateDetectResponse, src *import_sstpbproto.DuplicateDetectResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetRegionError(); value != nil {
		dst.region_error = (*C.errorpb_Error)(unsafe.Pointer(errorpbffi.NewReprErrorGenerated(arena, value)))
	} else {
		dst.region_error = nil
	}
	if value := src.GetKeyError(); value != nil {
		dst.key_error = NewReprErrorGenerated(arena, value)
	} else {
		dst.key_error = nil
	}
	if values := src.GetPairs(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*KvPair)(nil)))
		array := unsafe.Slice((**KvPair)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprKvPairGenerated(arena, value)
		}
		dst.pairs.data = (**KvPair)(ptr)
		dst.pairs.len = C.size_t(len(values))
		dst.pairs.cap = C.size_t(len(values))
	}
}

func FromReprDuplicateDetectResponseGenerated(src *DuplicateDetectResponse) *import_sstpbproto.DuplicateDetectResponse {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.DuplicateDetectResponse{}
	if src.region_error != nil {
		out.RegionError = errorpbffi.FromReprErrorGenerated((*errorpbffi.Error)(unsafe.Pointer(src.region_error)))
	}
	if src.key_error != nil {
		out.KeyError = FromReprErrorGenerated(src.key_error)
	}
	if src.pairs.data != nil && src.pairs.len > 0 {
		length := int(src.pairs.len)
		ptrs := unsafe.Slice((**KvPair)(unsafe.Pointer(src.pairs.data)), length)
		out.Pairs = make([]*import_sstpbproto.KvPair, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Pairs = append(out.Pairs, FromReprKvPairGenerated(ptr))
		}
	}
	return out
}

func NewReprErrorGenerated(arena *runtime.Arena, src *import_sstpbproto.Error) *Error {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Error)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_Error)))
	IntoReprErrorGenerated(arena, ptr, src)
	return ptr
}

func IntoReprErrorGenerated(arena *runtime.Arena, dst *Error, src *import_sstpbproto.Error) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetMessage()); length > 0 {
		dst.message.data = (*C.char)(data)
		dst.message.len = C.size_t(length)
	}
	if value := src.GetStoreError(); value != nil {
		dst.store_error = (*C.errorpb_Error)(unsafe.Pointer(errorpbffi.NewReprErrorGenerated(arena, value)))
	} else {
		dst.store_error = nil
	}
}

func FromReprErrorGenerated(src *Error) *import_sstpbproto.Error {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.Error{}
	out.Message = runtime.StringFrom(unsafe.Pointer(src.message.data), int(src.message.len))
	if src.store_error != nil {
		out.StoreError = errorpbffi.FromReprErrorGenerated((*errorpbffi.Error)(unsafe.Pointer(src.store_error)))
	}
	return out
}

func NewReprGetModeRequestGenerated(arena *runtime.Arena, src *import_sstpbproto.GetModeRequest) *GetModeRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetModeRequest)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_GetModeRequest)))
	IntoReprGetModeRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetModeRequestGenerated(arena *runtime.Arena, dst *GetModeRequest, src *import_sstpbproto.GetModeRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprGetModeRequestGenerated(src *GetModeRequest) *import_sstpbproto.GetModeRequest {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.GetModeRequest{}
	return out
}

func NewReprGetModeResponseGenerated(arena *runtime.Arena, src *import_sstpbproto.GetModeResponse) *GetModeResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetModeResponse)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_GetModeResponse)))
	IntoReprGetModeResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetModeResponseGenerated(arena *runtime.Arena, dst *GetModeResponse, src *import_sstpbproto.GetModeResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.mode = C.int32_t(int32(src.GetMode()))
}

func FromReprGetModeResponseGenerated(src *GetModeResponse) *import_sstpbproto.GetModeResponse {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.GetModeResponse{}
	out.Mode = import_sstpbproto.SwitchMode(int32(src.mode))
	return out
}

func NewReprIngestRequestGenerated(arena *runtime.Arena, src *import_sstpbproto.IngestRequest) *IngestRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*IngestRequest)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_IngestRequest)))
	IntoReprIngestRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprIngestRequestGenerated(arena *runtime.Arena, dst *IngestRequest, src *import_sstpbproto.IngestRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetContext(); value != nil {
		dst.context = (*C.kvrpcpb_Context)(unsafe.Pointer(kvrpcpbffi.NewReprContextGenerated(arena, value)))
	} else {
		dst.context = nil
	}
	if value := src.GetSst(); value != nil {
		dst.sst = NewReprSSTMetaGenerated(arena, value)
	} else {
		dst.sst = nil
	}
}

func FromReprIngestRequestGenerated(src *IngestRequest) *import_sstpbproto.IngestRequest {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.IngestRequest{}
	if src.context != nil {
		out.Context = kvrpcpbffi.FromReprContextGenerated((*kvrpcpbffi.Context)(unsafe.Pointer(src.context)))
	}
	if src.sst != nil {
		out.Sst = FromReprSSTMetaGenerated(src.sst)
	}
	return out
}

func NewReprIngestResponseGenerated(arena *runtime.Arena, src *import_sstpbproto.IngestResponse) *IngestResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*IngestResponse)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_IngestResponse)))
	IntoReprIngestResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprIngestResponseGenerated(arena *runtime.Arena, dst *IngestResponse, src *import_sstpbproto.IngestResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetError(); value != nil {
		dst.error = (*C.errorpb_Error)(unsafe.Pointer(errorpbffi.NewReprErrorGenerated(arena, value)))
	} else {
		dst.error = nil
	}
}

func FromReprIngestResponseGenerated(src *IngestResponse) *import_sstpbproto.IngestResponse {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.IngestResponse{}
	if src.error != nil {
		out.Error = errorpbffi.FromReprErrorGenerated((*errorpbffi.Error)(unsafe.Pointer(src.error)))
	}
	return out
}

func NewReprKVMetaGenerated(arena *runtime.Arena, src *import_sstpbproto.KVMeta) *KVMeta {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*KVMeta)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_KVMeta)))
	IntoReprKVMetaGenerated(arena, ptr, src)
	return ptr
}

func IntoReprKVMetaGenerated(arena *runtime.Arena, dst *KVMeta, src *import_sstpbproto.KVMeta) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetName()); length > 0 {
		dst.name.data = (*C.char)(data)
		dst.name.len = C.size_t(length)
	}
	dst.length = C.uint64_t(src.GetLength())
	if data, length := arena.AllocString(src.GetCf()); length > 0 {
		dst.cf.data = (*C.char)(data)
		dst.cf.len = C.size_t(length)
	}
	dst.is_delete = C.bool(src.GetIsDelete())
	dst.restore_ts = C.uint64_t(src.GetRestoreTs())
	if data, length := arena.AllocBytes(src.GetStartKey()); length > 0 {
		dst.start_key.data = (*C.uint8_t)(data)
		dst.start_key.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetEndKey()); length > 0 {
		dst.end_key.data = (*C.uint8_t)(data)
		dst.end_key.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetSha256()); length > 0 {
		dst.sha256.data = (*C.uint8_t)(data)
		dst.sha256.len = C.size_t(length)
	}
	dst.start_snapshot_ts = C.uint64_t(src.GetStartSnapshotTs())
	dst.start_ts = C.uint64_t(src.GetStartTs())
	dst.range_offset = C.uint64_t(src.GetRangeOffset())
	dst.range_length = C.uint64_t(src.GetRangeLength())
	dst.compression_type = C.int32_t(int32(src.GetCompressionType()))
	if value := src.GetFileEncryptionInfo(); value != nil {
		dst.file_encryption_info = (*C.encryptionpb_FileEncryptionInfo)(unsafe.Pointer(encryptionpbffi.NewReprFileEncryptionInfoGenerated(arena, value)))
	} else {
		dst.file_encryption_info = nil
	}
}

func FromReprKVMetaGenerated(src *KVMeta) *import_sstpbproto.KVMeta {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.KVMeta{}
	out.Name = runtime.StringFrom(unsafe.Pointer(src.name.data), int(src.name.len))
	out.Length = uint64(src.length)
	out.Cf = runtime.StringFrom(unsafe.Pointer(src.cf.data), int(src.cf.len))
	out.IsDelete = bool(src.is_delete)
	out.RestoreTs = uint64(src.restore_ts)
	out.StartKey = runtime.BytesFrom(unsafe.Pointer(src.start_key.data), int(src.start_key.len))
	out.EndKey = runtime.BytesFrom(unsafe.Pointer(src.end_key.data), int(src.end_key.len))
	out.Sha256 = runtime.BytesFrom(unsafe.Pointer(src.sha256.data), int(src.sha256.len))
	out.StartSnapshotTs = uint64(src.start_snapshot_ts)
	out.StartTs = uint64(src.start_ts)
	out.RangeOffset = uint64(src.range_offset)
	out.RangeLength = uint64(src.range_length)
	out.CompressionType = brpbproto.CompressionType(int32(src.compression_type))
	if src.file_encryption_info != nil {
		out.FileEncryptionInfo = encryptionpbffi.FromReprFileEncryptionInfoGenerated((*encryptionpbffi.FileEncryptionInfo)(unsafe.Pointer(src.file_encryption_info)))
	}
	return out
}

func NewReprKvPairGenerated(arena *runtime.Arena, src *import_sstpbproto.KvPair) *KvPair {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*KvPair)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_KvPair)))
	IntoReprKvPairGenerated(arena, ptr, src)
	return ptr
}

func IntoReprKvPairGenerated(arena *runtime.Arena, dst *KvPair, src *import_sstpbproto.KvPair) {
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
	dst.commit_ts = C.uint64_t(src.GetCommitTs())
}

func FromReprKvPairGenerated(src *KvPair) *import_sstpbproto.KvPair {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.KvPair{}
	out.Key = runtime.BytesFrom(unsafe.Pointer(src.key.data), int(src.key.len))
	out.Value = runtime.BytesFrom(unsafe.Pointer(src.value.data), int(src.value.len))
	out.CommitTs = uint64(src.commit_ts)
	return out
}

func NewReprMultiIngestRequestGenerated(arena *runtime.Arena, src *import_sstpbproto.MultiIngestRequest) *MultiIngestRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*MultiIngestRequest)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_MultiIngestRequest)))
	IntoReprMultiIngestRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprMultiIngestRequestGenerated(arena *runtime.Arena, dst *MultiIngestRequest, src *import_sstpbproto.MultiIngestRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetContext(); value != nil {
		dst.context = (*C.kvrpcpb_Context)(unsafe.Pointer(kvrpcpbffi.NewReprContextGenerated(arena, value)))
	} else {
		dst.context = nil
	}
	if values := src.GetSsts(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*SSTMeta)(nil)))
		array := unsafe.Slice((**SSTMeta)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprSSTMetaGenerated(arena, value)
		}
		dst.ssts.data = (**SSTMeta)(ptr)
		dst.ssts.len = C.size_t(len(values))
		dst.ssts.cap = C.size_t(len(values))
	}
}

func FromReprMultiIngestRequestGenerated(src *MultiIngestRequest) *import_sstpbproto.MultiIngestRequest {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.MultiIngestRequest{}
	if src.context != nil {
		out.Context = kvrpcpbffi.FromReprContextGenerated((*kvrpcpbffi.Context)(unsafe.Pointer(src.context)))
	}
	if src.ssts.data != nil && src.ssts.len > 0 {
		length := int(src.ssts.len)
		ptrs := unsafe.Slice((**SSTMeta)(unsafe.Pointer(src.ssts.data)), length)
		out.Ssts = make([]*import_sstpbproto.SSTMeta, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Ssts = append(out.Ssts, FromReprSSTMetaGenerated(ptr))
		}
	}
	return out
}

func NewReprPairGenerated(arena *runtime.Arena, src *import_sstpbproto.Pair) *Pair {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Pair)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_Pair)))
	IntoReprPairGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPairGenerated(arena *runtime.Arena, dst *Pair, src *import_sstpbproto.Pair) {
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
	dst.op = C.int32_t(int32(src.GetOp()))
}

func FromReprPairGenerated(src *Pair) *import_sstpbproto.Pair {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.Pair{}
	out.Key = runtime.BytesFrom(unsafe.Pointer(src.key.data), int(src.key.len))
	out.Value = runtime.BytesFrom(unsafe.Pointer(src.value.data), int(src.value.len))
	out.Op = import_sstpbproto.Pair_OP(int32(src.op))
	return out
}

func NewReprRangeGenerated(arena *runtime.Arena, src *import_sstpbproto.Range) *Range {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Range)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_Range)))
	IntoReprRangeGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRangeGenerated(arena *runtime.Arena, dst *Range, src *import_sstpbproto.Range) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetStart()); length > 0 {
		dst.start.data = (*C.uint8_t)(data)
		dst.start.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetEnd()); length > 0 {
		dst.end.data = (*C.uint8_t)(data)
		dst.end.len = C.size_t(length)
	}
}

func FromReprRangeGenerated(src *Range) *import_sstpbproto.Range {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.Range{}
	out.Start = runtime.BytesFrom(unsafe.Pointer(src.start.data), int(src.start.len))
	out.End = runtime.BytesFrom(unsafe.Pointer(src.end.data), int(src.end.len))
	return out
}

func NewReprRawWriteBatchGenerated(arena *runtime.Arena, src *import_sstpbproto.RawWriteBatch) *RawWriteBatch {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RawWriteBatch)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_RawWriteBatch)))
	IntoReprRawWriteBatchGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRawWriteBatchGenerated(arena *runtime.Arena, dst *RawWriteBatch, src *import_sstpbproto.RawWriteBatch) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.ttl = C.uint64_t(src.GetTtl())
	if values := src.GetPairs(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*Pair)(nil)))
		array := unsafe.Slice((**Pair)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprPairGenerated(arena, value)
		}
		dst.pairs.data = (**Pair)(ptr)
		dst.pairs.len = C.size_t(len(values))
		dst.pairs.cap = C.size_t(len(values))
	}
	dst.ts = C.uint64_t(src.GetTs())
}

func FromReprRawWriteBatchGenerated(src *RawWriteBatch) *import_sstpbproto.RawWriteBatch {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.RawWriteBatch{}
	out.Ttl = uint64(src.ttl)
	if src.pairs.data != nil && src.pairs.len > 0 {
		length := int(src.pairs.len)
		ptrs := unsafe.Slice((**Pair)(unsafe.Pointer(src.pairs.data)), length)
		out.Pairs = make([]*import_sstpbproto.Pair, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Pairs = append(out.Pairs, FromReprPairGenerated(ptr))
		}
	}
	out.Ts = uint64(src.ts)
	return out
}

func NewReprRawWriteRequestGenerated(arena *runtime.Arena, src *import_sstpbproto.RawWriteRequest) *RawWriteRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RawWriteRequest)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_RawWriteRequest)))
	IntoReprRawWriteRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRawWriteRequestGenerated(arena *runtime.Arena, dst *RawWriteRequest, src *import_sstpbproto.RawWriteRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetContext(); value != nil {
		dst.context = (*C.kvrpcpb_Context)(unsafe.Pointer(kvrpcpbffi.NewReprContextGenerated(arena, value)))
	} else {
		dst.context = nil
	}
	dst.chunk_case = 0
	switch value := src.GetChunk().(type) {
	case *import_sstpbproto.RawWriteRequest_Meta:
		dst.chunk_case = C.int32_t(1)
		if value.Meta != nil {
			dst.meta = NewReprSSTMetaGenerated(arena, value.Meta)
		} else {
			dst.meta = nil
		}
	case *import_sstpbproto.RawWriteRequest_Batch:
		dst.chunk_case = C.int32_t(2)
		if value.Batch != nil {
			dst.batch = NewReprRawWriteBatchGenerated(arena, value.Batch)
		} else {
			dst.batch = nil
		}
	default:
		dst.chunk_case = 0
	}
}

func FromReprRawWriteRequestGenerated(src *RawWriteRequest) *import_sstpbproto.RawWriteRequest {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.RawWriteRequest{}
	if src.context != nil {
		out.Context = kvrpcpbffi.FromReprContextGenerated((*kvrpcpbffi.Context)(unsafe.Pointer(src.context)))
	}
	switch int32(src.chunk_case) {
	case 1:
		out.Chunk = &import_sstpbproto.RawWriteRequest_Meta{
			Meta: FromReprSSTMetaGenerated(src.meta),
		}
	case 2:
		out.Chunk = &import_sstpbproto.RawWriteRequest_Batch{
			Batch: FromReprRawWriteBatchGenerated(src.batch),
		}
	}
	return out
}

func NewReprRawWriteResponseGenerated(arena *runtime.Arena, src *import_sstpbproto.RawWriteResponse) *RawWriteResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RawWriteResponse)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_RawWriteResponse)))
	IntoReprRawWriteResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRawWriteResponseGenerated(arena *runtime.Arena, dst *RawWriteResponse, src *import_sstpbproto.RawWriteResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetError(); value != nil {
		dst.error = NewReprErrorGenerated(arena, value)
	} else {
		dst.error = nil
	}
	if values := src.GetMetas(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*SSTMeta)(nil)))
		array := unsafe.Slice((**SSTMeta)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprSSTMetaGenerated(arena, value)
		}
		dst.metas.data = (**SSTMeta)(ptr)
		dst.metas.len = C.size_t(len(values))
		dst.metas.cap = C.size_t(len(values))
	}
}

func FromReprRawWriteResponseGenerated(src *RawWriteResponse) *import_sstpbproto.RawWriteResponse {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.RawWriteResponse{}
	if src.error != nil {
		out.Error = FromReprErrorGenerated(src.error)
	}
	if src.metas.data != nil && src.metas.len > 0 {
		length := int(src.metas.len)
		ptrs := unsafe.Slice((**SSTMeta)(unsafe.Pointer(src.metas.data)), length)
		out.Metas = make([]*import_sstpbproto.SSTMeta, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Metas = append(out.Metas, FromReprSSTMetaGenerated(ptr))
		}
	}
	return out
}

func NewReprRemovePartitionRangeRequestGenerated(arena *runtime.Arena, src *import_sstpbproto.RemovePartitionRangeRequest) *RemovePartitionRangeRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RemovePartitionRangeRequest)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_RemovePartitionRangeRequest)))
	IntoReprRemovePartitionRangeRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRemovePartitionRangeRequestGenerated(arena *runtime.Arena, dst *RemovePartitionRangeRequest, src *import_sstpbproto.RemovePartitionRangeRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetRange(); value != nil {
		dst.range_field = NewReprRangeGenerated(arena, value)
	} else {
		dst.range_field = nil
	}
}

func FromReprRemovePartitionRangeRequestGenerated(src *RemovePartitionRangeRequest) *import_sstpbproto.RemovePartitionRangeRequest {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.RemovePartitionRangeRequest{}
	if src.range_field != nil {
		out.Range = FromReprRangeGenerated(src.range_field)
	}
	return out
}

func NewReprRemovePartitionRangeResponseGenerated(arena *runtime.Arena, src *import_sstpbproto.RemovePartitionRangeResponse) *RemovePartitionRangeResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RemovePartitionRangeResponse)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_RemovePartitionRangeResponse)))
	IntoReprRemovePartitionRangeResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRemovePartitionRangeResponseGenerated(arena *runtime.Arena, dst *RemovePartitionRangeResponse, src *import_sstpbproto.RemovePartitionRangeResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprRemovePartitionRangeResponseGenerated(src *RemovePartitionRangeResponse) *import_sstpbproto.RemovePartitionRangeResponse {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.RemovePartitionRangeResponse{}
	return out
}

func NewReprRewriteRuleGenerated(arena *runtime.Arena, src *import_sstpbproto.RewriteRule) *RewriteRule {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RewriteRule)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_RewriteRule)))
	IntoReprRewriteRuleGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRewriteRuleGenerated(arena *runtime.Arena, dst *RewriteRule, src *import_sstpbproto.RewriteRule) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetOldKeyPrefix()); length > 0 {
		dst.old_key_prefix.data = (*C.uint8_t)(data)
		dst.old_key_prefix.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetNewKeyPrefix()); length > 0 {
		dst.new_key_prefix.data = (*C.uint8_t)(data)
		dst.new_key_prefix.len = C.size_t(length)
	}
	dst.new_timestamp = C.uint64_t(src.GetNewTimestamp())
	dst.ignore_after_timestamp = C.uint64_t(src.GetIgnoreAfterTimestamp())
	dst.ignore_before_timestamp = C.uint64_t(src.GetIgnoreBeforeTimestamp())
}

func FromReprRewriteRuleGenerated(src *RewriteRule) *import_sstpbproto.RewriteRule {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.RewriteRule{}
	out.OldKeyPrefix = runtime.BytesFrom(unsafe.Pointer(src.old_key_prefix.data), int(src.old_key_prefix.len))
	out.NewKeyPrefix = runtime.BytesFrom(unsafe.Pointer(src.new_key_prefix.data), int(src.new_key_prefix.len))
	out.NewTimestamp = uint64(src.new_timestamp)
	out.IgnoreAfterTimestamp = uint64(src.ignore_after_timestamp)
	out.IgnoreBeforeTimestamp = uint64(src.ignore_before_timestamp)
	return out
}

func NewReprSSTMetaGenerated(arena *runtime.Arena, src *import_sstpbproto.SSTMeta) *SSTMeta {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SSTMeta)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_SSTMeta)))
	IntoReprSSTMetaGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSSTMetaGenerated(arena *runtime.Arena, dst *SSTMeta, src *import_sstpbproto.SSTMeta) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetUuid()); length > 0 {
		dst.uuid.data = (*C.uint8_t)(data)
		dst.uuid.len = C.size_t(length)
	}
	if value := src.GetRange(); value != nil {
		dst.range_field = NewReprRangeGenerated(arena, value)
	} else {
		dst.range_field = nil
	}
	dst.crc32 = C.uint32_t(src.GetCrc32())
	dst.length = C.uint64_t(src.GetLength())
	if data, length := arena.AllocString(src.GetCfName()); length > 0 {
		dst.cf_name.data = (*C.char)(data)
		dst.cf_name.len = C.size_t(length)
	}
	dst.region_id = C.uint64_t(src.GetRegionId())
	if value := src.GetRegionEpoch(); value != nil {
		dst.region_epoch = (*C.metapb_RegionEpoch)(unsafe.Pointer(metapbffi.NewReprRegionEpochGenerated(arena, value)))
	} else {
		dst.region_epoch = nil
	}
	dst.end_key_exclusive = C.bool(src.GetEndKeyExclusive())
	dst.total_kvs = C.uint64_t(src.GetTotalKvs())
	dst.total_bytes = C.uint64_t(src.GetTotalBytes())
	dst.api_version = C.int32_t(int32(src.GetApiVersion()))
	if data, length := arena.AllocBytes(src.GetCipherIv()); length > 0 {
		dst.cipher_iv.data = (*C.uint8_t)(data)
		dst.cipher_iv.len = C.size_t(length)
	}
}

func FromReprSSTMetaGenerated(src *SSTMeta) *import_sstpbproto.SSTMeta {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.SSTMeta{}
	out.Uuid = runtime.BytesFrom(unsafe.Pointer(src.uuid.data), int(src.uuid.len))
	if src.range_field != nil {
		out.Range = FromReprRangeGenerated(src.range_field)
	}
	out.Crc32 = uint32(src.crc32)
	out.Length = uint64(src.length)
	out.CfName = runtime.StringFrom(unsafe.Pointer(src.cf_name.data), int(src.cf_name.len))
	out.RegionId = uint64(src.region_id)
	if src.region_epoch != nil {
		out.RegionEpoch = metapbffi.FromReprRegionEpochGenerated((*metapbffi.RegionEpoch)(unsafe.Pointer(src.region_epoch)))
	}
	out.EndKeyExclusive = bool(src.end_key_exclusive)
	out.TotalKvs = uint64(src.total_kvs)
	out.TotalBytes = uint64(src.total_bytes)
	out.ApiVersion = kvrpcpbproto.APIVersion(int32(src.api_version))
	out.CipherIv = runtime.BytesFrom(unsafe.Pointer(src.cipher_iv.data), int(src.cipher_iv.len))
	return out
}

func NewReprSetDownloadSpeedLimitRequestGenerated(arena *runtime.Arena, src *import_sstpbproto.SetDownloadSpeedLimitRequest) *SetDownloadSpeedLimitRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SetDownloadSpeedLimitRequest)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_SetDownloadSpeedLimitRequest)))
	IntoReprSetDownloadSpeedLimitRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSetDownloadSpeedLimitRequestGenerated(arena *runtime.Arena, dst *SetDownloadSpeedLimitRequest, src *import_sstpbproto.SetDownloadSpeedLimitRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.speed_limit = C.uint64_t(src.GetSpeedLimit())
}

func FromReprSetDownloadSpeedLimitRequestGenerated(src *SetDownloadSpeedLimitRequest) *import_sstpbproto.SetDownloadSpeedLimitRequest {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.SetDownloadSpeedLimitRequest{}
	out.SpeedLimit = uint64(src.speed_limit)
	return out
}

func NewReprSetDownloadSpeedLimitResponseGenerated(arena *runtime.Arena, src *import_sstpbproto.SetDownloadSpeedLimitResponse) *SetDownloadSpeedLimitResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SetDownloadSpeedLimitResponse)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_SetDownloadSpeedLimitResponse)))
	IntoReprSetDownloadSpeedLimitResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSetDownloadSpeedLimitResponseGenerated(arena *runtime.Arena, dst *SetDownloadSpeedLimitResponse, src *import_sstpbproto.SetDownloadSpeedLimitResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprSetDownloadSpeedLimitResponseGenerated(src *SetDownloadSpeedLimitResponse) *import_sstpbproto.SetDownloadSpeedLimitResponse {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.SetDownloadSpeedLimitResponse{}
	return out
}

func NewReprSuspendImportRPCRequestGenerated(arena *runtime.Arena, src *import_sstpbproto.SuspendImportRPCRequest) *SuspendImportRPCRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SuspendImportRPCRequest)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_SuspendImportRPCRequest)))
	IntoReprSuspendImportRPCRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSuspendImportRPCRequestGenerated(arena *runtime.Arena, dst *SuspendImportRPCRequest, src *import_sstpbproto.SuspendImportRPCRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.should_suspend_imports = C.bool(src.GetShouldSuspendImports())
	dst.duration_in_secs = C.uint64_t(src.GetDurationInSecs())
	if data, length := arena.AllocString(src.GetCaller()); length > 0 {
		dst.caller.data = (*C.char)(data)
		dst.caller.len = C.size_t(length)
	}
}

func FromReprSuspendImportRPCRequestGenerated(src *SuspendImportRPCRequest) *import_sstpbproto.SuspendImportRPCRequest {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.SuspendImportRPCRequest{}
	out.ShouldSuspendImports = bool(src.should_suspend_imports)
	out.DurationInSecs = uint64(src.duration_in_secs)
	out.Caller = runtime.StringFrom(unsafe.Pointer(src.caller.data), int(src.caller.len))
	return out
}

func NewReprSuspendImportRPCResponseGenerated(arena *runtime.Arena, src *import_sstpbproto.SuspendImportRPCResponse) *SuspendImportRPCResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SuspendImportRPCResponse)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_SuspendImportRPCResponse)))
	IntoReprSuspendImportRPCResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSuspendImportRPCResponseGenerated(arena *runtime.Arena, dst *SuspendImportRPCResponse, src *import_sstpbproto.SuspendImportRPCResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.already_suspended = C.bool(src.GetAlreadySuspended())
}

func FromReprSuspendImportRPCResponseGenerated(src *SuspendImportRPCResponse) *import_sstpbproto.SuspendImportRPCResponse {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.SuspendImportRPCResponse{}
	out.AlreadySuspended = bool(src.already_suspended)
	return out
}

func NewReprSwitchModeRequestGenerated(arena *runtime.Arena, src *import_sstpbproto.SwitchModeRequest) *SwitchModeRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SwitchModeRequest)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_SwitchModeRequest)))
	IntoReprSwitchModeRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSwitchModeRequestGenerated(arena *runtime.Arena, dst *SwitchModeRequest, src *import_sstpbproto.SwitchModeRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.mode = C.int32_t(int32(src.GetMode()))
	if values := src.GetRanges(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*Range)(nil)))
		array := unsafe.Slice((**Range)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprRangeGenerated(arena, value)
		}
		dst.ranges.data = (**Range)(ptr)
		dst.ranges.len = C.size_t(len(values))
		dst.ranges.cap = C.size_t(len(values))
	}
}

func FromReprSwitchModeRequestGenerated(src *SwitchModeRequest) *import_sstpbproto.SwitchModeRequest {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.SwitchModeRequest{}
	out.Mode = import_sstpbproto.SwitchMode(int32(src.mode))
	if src.ranges.data != nil && src.ranges.len > 0 {
		length := int(src.ranges.len)
		ptrs := unsafe.Slice((**Range)(unsafe.Pointer(src.ranges.data)), length)
		out.Ranges = make([]*import_sstpbproto.Range, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Ranges = append(out.Ranges, FromReprRangeGenerated(ptr))
		}
	}
	return out
}

func NewReprSwitchModeResponseGenerated(arena *runtime.Arena, src *import_sstpbproto.SwitchModeResponse) *SwitchModeResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SwitchModeResponse)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_SwitchModeResponse)))
	IntoReprSwitchModeResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSwitchModeResponseGenerated(arena *runtime.Arena, dst *SwitchModeResponse, src *import_sstpbproto.SwitchModeResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprSwitchModeResponseGenerated(src *SwitchModeResponse) *import_sstpbproto.SwitchModeResponse {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.SwitchModeResponse{}
	return out
}

func NewReprUploadRequestGenerated(arena *runtime.Arena, src *import_sstpbproto.UploadRequest) *UploadRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*UploadRequest)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_UploadRequest)))
	IntoReprUploadRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprUploadRequestGenerated(arena *runtime.Arena, dst *UploadRequest, src *import_sstpbproto.UploadRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.chunk_case = 0
	switch value := src.GetChunk().(type) {
	case *import_sstpbproto.UploadRequest_Meta:
		dst.chunk_case = C.int32_t(1)
		if value.Meta != nil {
			dst.meta = NewReprSSTMetaGenerated(arena, value.Meta)
		} else {
			dst.meta = nil
		}
	case *import_sstpbproto.UploadRequest_Data:
		dst.chunk_case = C.int32_t(2)
		if data, length := arena.AllocBytes(value.Data); length > 0 {
			dst.data.data = (*C.uint8_t)(data)
			dst.data.len = C.size_t(length)
		} else {
			dst.data.data = nil
			dst.data.len = 0
		}
	default:
		dst.chunk_case = 0
	}
}

func FromReprUploadRequestGenerated(src *UploadRequest) *import_sstpbproto.UploadRequest {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.UploadRequest{}
	switch int32(src.chunk_case) {
	case 1:
		out.Chunk = &import_sstpbproto.UploadRequest_Meta{
			Meta: FromReprSSTMetaGenerated(src.meta),
		}
	case 2:
		out.Chunk = &import_sstpbproto.UploadRequest_Data{
			Data: runtime.BytesFrom(unsafe.Pointer(src.data.data), int(src.data.len)),
		}
	}
	return out
}

func NewReprUploadResponseGenerated(arena *runtime.Arena, src *import_sstpbproto.UploadResponse) *UploadResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*UploadResponse)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_UploadResponse)))
	IntoReprUploadResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprUploadResponseGenerated(arena *runtime.Arena, dst *UploadResponse, src *import_sstpbproto.UploadResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprUploadResponseGenerated(src *UploadResponse) *import_sstpbproto.UploadResponse {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.UploadResponse{}
	return out
}

func NewReprWriteBatchGenerated(arena *runtime.Arena, src *import_sstpbproto.WriteBatch) *WriteBatch {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*WriteBatch)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_WriteBatch)))
	IntoReprWriteBatchGenerated(arena, ptr, src)
	return ptr
}

func IntoReprWriteBatchGenerated(arena *runtime.Arena, dst *WriteBatch, src *import_sstpbproto.WriteBatch) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.commit_ts = C.uint64_t(src.GetCommitTs())
	if values := src.GetPairs(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*Pair)(nil)))
		array := unsafe.Slice((**Pair)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprPairGenerated(arena, value)
		}
		dst.pairs.data = (**Pair)(ptr)
		dst.pairs.len = C.size_t(len(values))
		dst.pairs.cap = C.size_t(len(values))
	}
}

func FromReprWriteBatchGenerated(src *WriteBatch) *import_sstpbproto.WriteBatch {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.WriteBatch{}
	out.CommitTs = uint64(src.commit_ts)
	if src.pairs.data != nil && src.pairs.len > 0 {
		length := int(src.pairs.len)
		ptrs := unsafe.Slice((**Pair)(unsafe.Pointer(src.pairs.data)), length)
		out.Pairs = make([]*import_sstpbproto.Pair, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Pairs = append(out.Pairs, FromReprPairGenerated(ptr))
		}
	}
	return out
}

func NewReprWriteRequestGenerated(arena *runtime.Arena, src *import_sstpbproto.WriteRequest) *WriteRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*WriteRequest)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_WriteRequest)))
	IntoReprWriteRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprWriteRequestGenerated(arena *runtime.Arena, dst *WriteRequest, src *import_sstpbproto.WriteRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetContext(); value != nil {
		dst.context = (*C.kvrpcpb_Context)(unsafe.Pointer(kvrpcpbffi.NewReprContextGenerated(arena, value)))
	} else {
		dst.context = nil
	}
	dst.chunk_case = 0
	switch value := src.GetChunk().(type) {
	case *import_sstpbproto.WriteRequest_Meta:
		dst.chunk_case = C.int32_t(1)
		if value.Meta != nil {
			dst.meta = NewReprSSTMetaGenerated(arena, value.Meta)
		} else {
			dst.meta = nil
		}
	case *import_sstpbproto.WriteRequest_Batch:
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

func FromReprWriteRequestGenerated(src *WriteRequest) *import_sstpbproto.WriteRequest {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.WriteRequest{}
	if src.context != nil {
		out.Context = kvrpcpbffi.FromReprContextGenerated((*kvrpcpbffi.Context)(unsafe.Pointer(src.context)))
	}
	switch int32(src.chunk_case) {
	case 1:
		out.Chunk = &import_sstpbproto.WriteRequest_Meta{
			Meta: FromReprSSTMetaGenerated(src.meta),
		}
	case 2:
		out.Chunk = &import_sstpbproto.WriteRequest_Batch{
			Batch: FromReprWriteBatchGenerated(src.batch),
		}
	}
	return out
}

func NewReprWriteResponseGenerated(arena *runtime.Arena, src *import_sstpbproto.WriteResponse) *WriteResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*WriteResponse)(arena.AllocZero(uintptr(C.sizeof_import_sstpb_WriteResponse)))
	IntoReprWriteResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprWriteResponseGenerated(arena *runtime.Arena, dst *WriteResponse, src *import_sstpbproto.WriteResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetError(); value != nil {
		dst.error = NewReprErrorGenerated(arena, value)
	} else {
		dst.error = nil
	}
	if values := src.GetMetas(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*SSTMeta)(nil)))
		array := unsafe.Slice((**SSTMeta)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprSSTMetaGenerated(arena, value)
		}
		dst.metas.data = (**SSTMeta)(ptr)
		dst.metas.len = C.size_t(len(values))
		dst.metas.cap = C.size_t(len(values))
	}
}

func FromReprWriteResponseGenerated(src *WriteResponse) *import_sstpbproto.WriteResponse {
	if src == nil {
		return nil
	}
	out := &import_sstpbproto.WriteResponse{}
	if src.error != nil {
		out.Error = FromReprErrorGenerated(src.error)
	}
	if src.metas.data != nil && src.metas.len > 0 {
		length := int(src.metas.len)
		ptrs := unsafe.Slice((**SSTMeta)(unsafe.Pointer(src.metas.data)), length)
		out.Metas = make([]*import_sstpbproto.SSTMeta, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Metas = append(out.Metas, FromReprSSTMetaGenerated(ptr))
		}
	}
	return out
}
