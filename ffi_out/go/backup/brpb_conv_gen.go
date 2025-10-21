//go:build kvffi_gen
// +build kvffi_gen

package backup

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"
	encryptionpbffi "github.com/pingcap/kvproto/ffi_out/go/encryptionpb"
	errorpbffi "github.com/pingcap/kvproto/ffi_out/go/errorpb"
	kvrpcpbffi "github.com/pingcap/kvproto/ffi_out/go/kvrpcpb"
	metapbffi "github.com/pingcap/kvproto/ffi_out/go/metapb"
	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
	brpbproto "github.com/pingcap/kvproto/pkg/brpb"
	encryptionpbproto "github.com/pingcap/kvproto/pkg/encryptionpb"
	kvrpcpbproto "github.com/pingcap/kvproto/pkg/kvrpcpb"
	metapbproto "github.com/pingcap/kvproto/pkg/metapb"
)

func NewReprAzureBlobStorageGenerated(arena *runtime.Arena, src *brpbproto.AzureBlobStorage) *AzureBlobStorage {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*AzureBlobStorage)(arena.AllocZero(uintptr(C.sizeof_backup_AzureBlobStorage)))
	IntoReprAzureBlobStorageGenerated(arena, ptr, src)
	return ptr
}

func IntoReprAzureBlobStorageGenerated(arena *runtime.Arena, dst *AzureBlobStorage, src *brpbproto.AzureBlobStorage) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetEndpoint()); length > 0 {
		dst.endpoint.data = (*C.char)(data)
		dst.endpoint.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetBucket()); length > 0 {
		dst.bucket.data = (*C.char)(data)
		dst.bucket.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetPrefix()); length > 0 {
		dst.prefix.data = (*C.char)(data)
		dst.prefix.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetStorageClass()); length > 0 {
		dst.storage_class.data = (*C.char)(data)
		dst.storage_class.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetAccountName()); length > 0 {
		dst.account_name.data = (*C.char)(data)
		dst.account_name.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetSharedKey()); length > 0 {
		dst.shared_key.data = (*C.char)(data)
		dst.shared_key.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetAccessSig()); length > 0 {
		dst.access_sig.data = (*C.char)(data)
		dst.access_sig.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetEncryptionScope()); length > 0 {
		dst.encryption_scope.data = (*C.char)(data)
		dst.encryption_scope.len = C.size_t(length)
	}
	if value := src.GetEncryptionKey(); value != nil {
		dst.encryption_key = NewReprAzureCustomerKeyGenerated(arena, value)
	} else {
		dst.encryption_key = nil
	}
}

func FromReprAzureBlobStorageGenerated(src *AzureBlobStorage) *brpbproto.AzureBlobStorage {
	if src == nil {
		return nil
	}
	out := &brpbproto.AzureBlobStorage{}
	out.Endpoint = runtime.StringFrom(unsafe.Pointer(src.endpoint.data), int(src.endpoint.len))
	out.Bucket = runtime.StringFrom(unsafe.Pointer(src.bucket.data), int(src.bucket.len))
	out.Prefix = runtime.StringFrom(unsafe.Pointer(src.prefix.data), int(src.prefix.len))
	out.StorageClass = runtime.StringFrom(unsafe.Pointer(src.storage_class.data), int(src.storage_class.len))
	out.AccountName = runtime.StringFrom(unsafe.Pointer(src.account_name.data), int(src.account_name.len))
	out.SharedKey = runtime.StringFrom(unsafe.Pointer(src.shared_key.data), int(src.shared_key.len))
	out.AccessSig = runtime.StringFrom(unsafe.Pointer(src.access_sig.data), int(src.access_sig.len))
	out.EncryptionScope = runtime.StringFrom(unsafe.Pointer(src.encryption_scope.data), int(src.encryption_scope.len))
	if src.encryption_key != nil {
		out.EncryptionKey = FromReprAzureCustomerKeyGenerated(src.encryption_key)
	}
	return out
}

func NewReprAzureCustomerKeyGenerated(arena *runtime.Arena, src *brpbproto.AzureCustomerKey) *AzureCustomerKey {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*AzureCustomerKey)(arena.AllocZero(uintptr(C.sizeof_backup_AzureCustomerKey)))
	IntoReprAzureCustomerKeyGenerated(arena, ptr, src)
	return ptr
}

func IntoReprAzureCustomerKeyGenerated(arena *runtime.Arena, dst *AzureCustomerKey, src *brpbproto.AzureCustomerKey) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetEncryptionKey()); length > 0 {
		dst.encryption_key.data = (*C.char)(data)
		dst.encryption_key.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetEncryptionKeySha256()); length > 0 {
		dst.encryption_key_sha256.data = (*C.char)(data)
		dst.encryption_key_sha256.len = C.size_t(length)
	}
}

func FromReprAzureCustomerKeyGenerated(src *AzureCustomerKey) *brpbproto.AzureCustomerKey {
	if src == nil {
		return nil
	}
	out := &brpbproto.AzureCustomerKey{}
	out.EncryptionKey = runtime.StringFrom(unsafe.Pointer(src.encryption_key.data), int(src.encryption_key.len))
	out.EncryptionKeySha256 = runtime.StringFrom(unsafe.Pointer(src.encryption_key_sha256.data), int(src.encryption_key_sha256.len))
	return out
}

func NewReprBackupMetaGenerated(arena *runtime.Arena, src *brpbproto.BackupMeta) *BackupMeta {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*BackupMeta)(arena.AllocZero(uintptr(C.sizeof_backup_BackupMeta)))
	IntoReprBackupMetaGenerated(arena, ptr, src)
	return ptr
}

func IntoReprBackupMetaGenerated(arena *runtime.Arena, dst *BackupMeta, src *brpbproto.BackupMeta) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.cluster_id = C.uint64_t(src.GetClusterId())
	if data, length := arena.AllocString(src.GetClusterVersion()); length > 0 {
		dst.cluster_version.data = (*C.char)(data)
		dst.cluster_version.len = C.size_t(length)
	}
	if values := src.GetFiles(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*File)(nil)))
		array := unsafe.Slice((**File)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprFileGenerated(arena, value)
		}
		dst.files.data = (**File)(ptr)
		dst.files.len = C.size_t(len(values))
		dst.files.cap = C.size_t(len(values))
	}
	dst.start_version = C.uint64_t(src.GetStartVersion())
	dst.end_version = C.uint64_t(src.GetEndVersion())
	if values := src.GetSchemas(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*Schema)(nil)))
		array := unsafe.Slice((**Schema)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprSchemaGenerated(arena, value)
		}
		dst.schemas.data = (**Schema)(ptr)
		dst.schemas.len = C.size_t(len(values))
		dst.schemas.cap = C.size_t(len(values))
	}
	dst.is_raw_kv = C.bool(src.GetIsRawKv())
	if values := src.GetRawRanges(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*RawRange)(nil)))
		array := unsafe.Slice((**RawRange)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprRawRangeGenerated(arena, value)
		}
		dst.raw_ranges.data = (**RawRange)(ptr)
		dst.raw_ranges.len = C.size_t(len(values))
		dst.raw_ranges.cap = C.size_t(len(values))
	}
	if data, length := arena.AllocBytes(src.GetDdls()); length > 0 {
		dst.ddls.data = (*C.uint8_t)(data)
		dst.ddls.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetBrVersion()); length > 0 {
		dst.br_version.data = (*C.char)(data)
		dst.br_version.len = C.size_t(length)
	}
	dst.version = C.int32_t(src.GetVersion())
	if value := src.GetFileIndex(); value != nil {
		dst.file_index = NewReprMetaFileGenerated(arena, value)
	} else {
		dst.file_index = nil
	}
	if value := src.GetSchemaIndex(); value != nil {
		dst.schema_index = NewReprMetaFileGenerated(arena, value)
	} else {
		dst.schema_index = nil
	}
	if value := src.GetRawRangeIndex(); value != nil {
		dst.raw_range_index = NewReprMetaFileGenerated(arena, value)
	} else {
		dst.raw_range_index = nil
	}
	if value := src.GetDdlIndexes(); value != nil {
		dst.ddl_indexes = NewReprMetaFileGenerated(arena, value)
	} else {
		dst.ddl_indexes = nil
	}
	if data, length := arena.AllocString(src.GetBackupResult()); length > 0 {
		dst.backup_result.data = (*C.char)(data)
		dst.backup_result.len = C.size_t(length)
	}
	dst.api_version = C.int32_t(int32(src.GetApiVersion()))
	if values := src.GetPolicies(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*PlacementPolicy)(nil)))
		array := unsafe.Slice((**PlacementPolicy)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprPlacementPolicyGenerated(arena, value)
		}
		dst.policies.data = (**PlacementPolicy)(ptr)
		dst.policies.len = C.size_t(len(values))
		dst.policies.cap = C.size_t(len(values))
	}
	if data, length := arena.AllocString(src.GetNewCollationsEnabled()); length > 0 {
		dst.new_collations_enabled.data = (*C.char)(data)
		dst.new_collations_enabled.len = C.size_t(length)
	}
	dst.is_txn_kv = C.bool(src.GetIsTxnKv())
	if values := src.GetDbMaps(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*PitrDBMap)(nil)))
		array := unsafe.Slice((**PitrDBMap)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprPitrDBMapGenerated(arena, value)
		}
		dst.db_maps.data = (**PitrDBMap)(ptr)
		dst.db_maps.len = C.size_t(len(values))
		dst.db_maps.cap = C.size_t(len(values))
	}
	dst.mode = C.int32_t(int32(src.GetMode()))
	if values := src.GetRanges(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*BackupRange)(nil)))
		array := unsafe.Slice((**BackupRange)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprBackupRangeGenerated(arena, value)
		}
		dst.ranges.data = (**BackupRange)(ptr)
		dst.ranges.len = C.size_t(len(values))
		dst.ranges.cap = C.size_t(len(values))
	}
	dst.backup_size = C.uint64_t(src.GetBackupSize())
}

func FromReprBackupMetaGenerated(src *BackupMeta) *brpbproto.BackupMeta {
	if src == nil {
		return nil
	}
	out := &brpbproto.BackupMeta{}
	out.ClusterId = uint64(src.cluster_id)
	out.ClusterVersion = runtime.StringFrom(unsafe.Pointer(src.cluster_version.data), int(src.cluster_version.len))
	if src.files.data != nil && src.files.len > 0 {
		length := int(src.files.len)
		ptrs := unsafe.Slice((**File)(unsafe.Pointer(src.files.data)), length)
		out.Files = make([]*brpbproto.File, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Files = append(out.Files, FromReprFileGenerated(ptr))
		}
	}
	out.StartVersion = uint64(src.start_version)
	out.EndVersion = uint64(src.end_version)
	if src.schemas.data != nil && src.schemas.len > 0 {
		length := int(src.schemas.len)
		ptrs := unsafe.Slice((**Schema)(unsafe.Pointer(src.schemas.data)), length)
		out.Schemas = make([]*brpbproto.Schema, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Schemas = append(out.Schemas, FromReprSchemaGenerated(ptr))
		}
	}
	out.IsRawKv = bool(src.is_raw_kv)
	if src.raw_ranges.data != nil && src.raw_ranges.len > 0 {
		length := int(src.raw_ranges.len)
		ptrs := unsafe.Slice((**RawRange)(unsafe.Pointer(src.raw_ranges.data)), length)
		out.RawRanges = make([]*brpbproto.RawRange, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.RawRanges = append(out.RawRanges, FromReprRawRangeGenerated(ptr))
		}
	}
	out.Ddls = runtime.BytesFrom(unsafe.Pointer(src.ddls.data), int(src.ddls.len))
	out.BrVersion = runtime.StringFrom(unsafe.Pointer(src.br_version.data), int(src.br_version.len))
	out.Version = int32(src.version)
	if src.file_index != nil {
		out.FileIndex = FromReprMetaFileGenerated(src.file_index)
	}
	if src.schema_index != nil {
		out.SchemaIndex = FromReprMetaFileGenerated(src.schema_index)
	}
	if src.raw_range_index != nil {
		out.RawRangeIndex = FromReprMetaFileGenerated(src.raw_range_index)
	}
	if src.ddl_indexes != nil {
		out.DdlIndexes = FromReprMetaFileGenerated(src.ddl_indexes)
	}
	out.BackupResult = runtime.StringFrom(unsafe.Pointer(src.backup_result.data), int(src.backup_result.len))
	out.ApiVersion = kvrpcpbproto.APIVersion(int32(src.api_version))
	if src.policies.data != nil && src.policies.len > 0 {
		length := int(src.policies.len)
		ptrs := unsafe.Slice((**PlacementPolicy)(unsafe.Pointer(src.policies.data)), length)
		out.Policies = make([]*brpbproto.PlacementPolicy, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Policies = append(out.Policies, FromReprPlacementPolicyGenerated(ptr))
		}
	}
	out.NewCollationsEnabled = runtime.StringFrom(unsafe.Pointer(src.new_collations_enabled.data), int(src.new_collations_enabled.len))
	out.IsTxnKv = bool(src.is_txn_kv)
	if src.db_maps.data != nil && src.db_maps.len > 0 {
		length := int(src.db_maps.len)
		ptrs := unsafe.Slice((**PitrDBMap)(unsafe.Pointer(src.db_maps.data)), length)
		out.DbMaps = make([]*brpbproto.PitrDBMap, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.DbMaps = append(out.DbMaps, FromReprPitrDBMapGenerated(ptr))
		}
	}
	out.Mode = brpbproto.BackupMode(int32(src.mode))
	if src.ranges.data != nil && src.ranges.len > 0 {
		length := int(src.ranges.len)
		ptrs := unsafe.Slice((**BackupRange)(unsafe.Pointer(src.ranges.data)), length)
		out.Ranges = make([]*brpbproto.BackupRange, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Ranges = append(out.Ranges, FromReprBackupRangeGenerated(ptr))
		}
	}
	out.BackupSize = uint64(src.backup_size)
	return out
}

func NewReprBackupRangeGenerated(arena *runtime.Arena, src *brpbproto.BackupRange) *BackupRange {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*BackupRange)(arena.AllocZero(uintptr(C.sizeof_backup_BackupRange)))
	IntoReprBackupRangeGenerated(arena, ptr, src)
	return ptr
}

func IntoReprBackupRangeGenerated(arena *runtime.Arena, dst *BackupRange, src *brpbproto.BackupRange) {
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
	if values := src.GetFiles(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*File)(nil)))
		array := unsafe.Slice((**File)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprFileGenerated(arena, value)
		}
		dst.files.data = (**File)(ptr)
		dst.files.len = C.size_t(len(values))
		dst.files.cap = C.size_t(len(values))
	}
}

func FromReprBackupRangeGenerated(src *BackupRange) *brpbproto.BackupRange {
	if src == nil {
		return nil
	}
	out := &brpbproto.BackupRange{}
	out.StartKey = runtime.BytesFrom(unsafe.Pointer(src.start_key.data), int(src.start_key.len))
	out.EndKey = runtime.BytesFrom(unsafe.Pointer(src.end_key.data), int(src.end_key.len))
	if src.files.data != nil && src.files.len > 0 {
		length := int(src.files.len)
		ptrs := unsafe.Slice((**File)(unsafe.Pointer(src.files.data)), length)
		out.Files = make([]*brpbproto.File, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Files = append(out.Files, FromReprFileGenerated(ptr))
		}
	}
	return out
}

func NewReprBackupRequestGenerated(arena *runtime.Arena, src *brpbproto.BackupRequest) *BackupRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*BackupRequest)(arena.AllocZero(uintptr(C.sizeof_backup_BackupRequest)))
	IntoReprBackupRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprBackupRequestGenerated(arena *runtime.Arena, dst *BackupRequest, src *brpbproto.BackupRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.cluster_id = C.uint64_t(src.GetClusterId())
	if data, length := arena.AllocBytes(src.GetStartKey()); length > 0 {
		dst.start_key.data = (*C.uint8_t)(data)
		dst.start_key.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetEndKey()); length > 0 {
		dst.end_key.data = (*C.uint8_t)(data)
		dst.end_key.len = C.size_t(length)
	}
	dst.start_version = C.uint64_t(src.GetStartVersion())
	dst.end_version = C.uint64_t(src.GetEndVersion())
	dst.rate_limit = C.uint64_t(src.GetRateLimit())
	dst.concurrency = C.uint32_t(src.GetConcurrency())
	if value := src.GetStorageBackend(); value != nil {
		dst.storage_backend = NewReprStorageBackendGenerated(arena, value)
	} else {
		dst.storage_backend = nil
	}
	dst.is_raw_kv = C.bool(src.GetIsRawKv())
	if data, length := arena.AllocString(src.GetCf()); length > 0 {
		dst.cf.data = (*C.char)(data)
		dst.cf.len = C.size_t(length)
	}
	dst.compression_type = C.int32_t(int32(src.GetCompressionType()))
	dst.compression_level = C.int32_t(src.GetCompressionLevel())
	if value := src.GetCipherInfo(); value != nil {
		dst.cipher_info = NewReprCipherInfoGenerated(arena, value)
	} else {
		dst.cipher_info = nil
	}
	dst.dst_api_version = C.int32_t(int32(src.GetDstApiVersion()))
	if values := src.GetSubRanges(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.kvrpcpb_KeyRange)(nil)))
		array := unsafe.Slice((**C.kvrpcpb_KeyRange)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.kvrpcpb_KeyRange)(unsafe.Pointer(kvrpcpbffi.NewReprKeyRangeGenerated(arena, value)))
		}
		dst.sub_ranges.data = (**C.kvrpcpb_KeyRange)(ptr)
		dst.sub_ranges.len = C.size_t(len(values))
		dst.sub_ranges.cap = C.size_t(len(values))
	}
	dst.replica_read = C.bool(src.GetReplicaRead())
	dst.mode = C.int32_t(int32(src.GetMode()))
	if data, length := arena.AllocString(src.GetUniqueId()); length > 0 {
		dst.unique_id.data = (*C.char)(data)
		dst.unique_id.len = C.size_t(length)
	}
	if value := src.GetContext(); value != nil {
		dst.context = (*C.kvrpcpb_Context)(unsafe.Pointer(kvrpcpbffi.NewReprContextGenerated(arena, value)))
	} else {
		dst.context = nil
	}
	if values := src.GetSortedSubRangesGroups(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*SortedSubRanges)(nil)))
		array := unsafe.Slice((**SortedSubRanges)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprSortedSubRangesGenerated(arena, value)
		}
		dst.sorted_sub_ranges_groups.data = (**SortedSubRanges)(ptr)
		dst.sorted_sub_ranges_groups.len = C.size_t(len(values))
		dst.sorted_sub_ranges_groups.cap = C.size_t(len(values))
	}
}

func FromReprBackupRequestGenerated(src *BackupRequest) *brpbproto.BackupRequest {
	if src == nil {
		return nil
	}
	out := &brpbproto.BackupRequest{}
	out.ClusterId = uint64(src.cluster_id)
	out.StartKey = runtime.BytesFrom(unsafe.Pointer(src.start_key.data), int(src.start_key.len))
	out.EndKey = runtime.BytesFrom(unsafe.Pointer(src.end_key.data), int(src.end_key.len))
	out.StartVersion = uint64(src.start_version)
	out.EndVersion = uint64(src.end_version)
	out.RateLimit = uint64(src.rate_limit)
	out.Concurrency = uint32(src.concurrency)
	if src.storage_backend != nil {
		out.StorageBackend = FromReprStorageBackendGenerated(src.storage_backend)
	}
	out.IsRawKv = bool(src.is_raw_kv)
	out.Cf = runtime.StringFrom(unsafe.Pointer(src.cf.data), int(src.cf.len))
	out.CompressionType = brpbproto.CompressionType(int32(src.compression_type))
	out.CompressionLevel = int32(src.compression_level)
	if src.cipher_info != nil {
		out.CipherInfo = FromReprCipherInfoGenerated(src.cipher_info)
	}
	out.DstApiVersion = kvrpcpbproto.APIVersion(int32(src.dst_api_version))
	if src.sub_ranges.data != nil && src.sub_ranges.len > 0 {
		length := int(src.sub_ranges.len)
		ptrs := unsafe.Slice((**C.kvrpcpb_KeyRange)(unsafe.Pointer(src.sub_ranges.data)), length)
		out.SubRanges = make([]*kvrpcpbproto.KeyRange, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.SubRanges = append(out.SubRanges, kvrpcpbffi.FromReprKeyRangeGenerated((*kvrpcpbffi.KeyRange)(unsafe.Pointer(ptr))))
		}
	}
	out.ReplicaRead = bool(src.replica_read)
	out.Mode = brpbproto.BackupMode(int32(src.mode))
	out.UniqueId = runtime.StringFrom(unsafe.Pointer(src.unique_id.data), int(src.unique_id.len))
	if src.context != nil {
		out.Context = kvrpcpbffi.FromReprContextGenerated((*kvrpcpbffi.Context)(unsafe.Pointer(src.context)))
	}
	if src.sorted_sub_ranges_groups.data != nil && src.sorted_sub_ranges_groups.len > 0 {
		length := int(src.sorted_sub_ranges_groups.len)
		ptrs := unsafe.Slice((**SortedSubRanges)(unsafe.Pointer(src.sorted_sub_ranges_groups.data)), length)
		out.SortedSubRangesGroups = make([]*brpbproto.SortedSubRanges, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.SortedSubRangesGroups = append(out.SortedSubRangesGroups, FromReprSortedSubRangesGenerated(ptr))
		}
	}
	return out
}

func NewReprBackupResponseGenerated(arena *runtime.Arena, src *brpbproto.BackupResponse) *BackupResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*BackupResponse)(arena.AllocZero(uintptr(C.sizeof_backup_BackupResponse)))
	IntoReprBackupResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprBackupResponseGenerated(arena *runtime.Arena, dst *BackupResponse, src *brpbproto.BackupResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetError(); value != nil {
		dst.error = NewReprErrorGenerated(arena, value)
	} else {
		dst.error = nil
	}
	if data, length := arena.AllocBytes(src.GetStartKey()); length > 0 {
		dst.start_key.data = (*C.uint8_t)(data)
		dst.start_key.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetEndKey()); length > 0 {
		dst.end_key.data = (*C.uint8_t)(data)
		dst.end_key.len = C.size_t(length)
	}
	if values := src.GetFiles(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*File)(nil)))
		array := unsafe.Slice((**File)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprFileGenerated(arena, value)
		}
		dst.files.data = (**File)(ptr)
		dst.files.len = C.size_t(len(values))
		dst.files.cap = C.size_t(len(values))
	}
	dst.api_version = C.int32_t(int32(src.GetApiVersion()))
}

func FromReprBackupResponseGenerated(src *BackupResponse) *brpbproto.BackupResponse {
	if src == nil {
		return nil
	}
	out := &brpbproto.BackupResponse{}
	if src.error != nil {
		out.Error = FromReprErrorGenerated(src.error)
	}
	out.StartKey = runtime.BytesFrom(unsafe.Pointer(src.start_key.data), int(src.start_key.len))
	out.EndKey = runtime.BytesFrom(unsafe.Pointer(src.end_key.data), int(src.end_key.len))
	if src.files.data != nil && src.files.len > 0 {
		length := int(src.files.len)
		ptrs := unsafe.Slice((**File)(unsafe.Pointer(src.files.data)), length)
		out.Files = make([]*brpbproto.File, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Files = append(out.Files, FromReprFileGenerated(ptr))
		}
	}
	out.ApiVersion = kvrpcpbproto.APIVersion(int32(src.api_version))
	return out
}

func NewReprBucketGenerated(arena *runtime.Arena, src *brpbproto.Bucket) *Bucket {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Bucket)(arena.AllocZero(uintptr(C.sizeof_backup_Bucket)))
	IntoReprBucketGenerated(arena, ptr, src)
	return ptr
}

func IntoReprBucketGenerated(arena *runtime.Arena, dst *Bucket, src *brpbproto.Bucket) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetEndpoint()); length > 0 {
		dst.endpoint.data = (*C.char)(data)
		dst.endpoint.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetRegion()); length > 0 {
		dst.region.data = (*C.char)(data)
		dst.region.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetBucket()); length > 0 {
		dst.bucket.data = (*C.char)(data)
		dst.bucket.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetPrefix()); length > 0 {
		dst.prefix.data = (*C.char)(data)
		dst.prefix.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetStorageClass()); length > 0 {
		dst.storage_class.data = (*C.char)(data)
		dst.storage_class.len = C.size_t(length)
	}
}

func FromReprBucketGenerated(src *Bucket) *brpbproto.Bucket {
	if src == nil {
		return nil
	}
	out := &brpbproto.Bucket{}
	out.Endpoint = runtime.StringFrom(unsafe.Pointer(src.endpoint.data), int(src.endpoint.len))
	out.Region = runtime.StringFrom(unsafe.Pointer(src.region.data), int(src.region.len))
	out.Bucket = runtime.StringFrom(unsafe.Pointer(src.bucket.data), int(src.bucket.len))
	out.Prefix = runtime.StringFrom(unsafe.Pointer(src.prefix.data), int(src.prefix.len))
	out.StorageClass = runtime.StringFrom(unsafe.Pointer(src.storage_class.data), int(src.storage_class.len))
	return out
}

func NewReprCheckAdminRequestGenerated(arena *runtime.Arena, src *brpbproto.CheckAdminRequest) *CheckAdminRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CheckAdminRequest)(arena.AllocZero(uintptr(C.sizeof_backup_CheckAdminRequest)))
	IntoReprCheckAdminRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCheckAdminRequestGenerated(arena *runtime.Arena, dst *CheckAdminRequest, src *brpbproto.CheckAdminRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprCheckAdminRequestGenerated(src *CheckAdminRequest) *brpbproto.CheckAdminRequest {
	if src == nil {
		return nil
	}
	out := &brpbproto.CheckAdminRequest{}
	return out
}

func NewReprCheckAdminResponseGenerated(arena *runtime.Arena, src *brpbproto.CheckAdminResponse) *CheckAdminResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CheckAdminResponse)(arena.AllocZero(uintptr(C.sizeof_backup_CheckAdminResponse)))
	IntoReprCheckAdminResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCheckAdminResponseGenerated(arena *runtime.Arena, dst *CheckAdminResponse, src *brpbproto.CheckAdminResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetError(); value != nil {
		dst.error = NewReprErrorGenerated(arena, value)
	} else {
		dst.error = nil
	}
	if value := src.GetRegion(); value != nil {
		dst.region = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
	} else {
		dst.region = nil
	}
	dst.has_pending_admin = C.bool(src.GetHasPendingAdmin())
}

func FromReprCheckAdminResponseGenerated(src *CheckAdminResponse) *brpbproto.CheckAdminResponse {
	if src == nil {
		return nil
	}
	out := &brpbproto.CheckAdminResponse{}
	if src.error != nil {
		out.Error = FromReprErrorGenerated(src.error)
	}
	if src.region != nil {
		out.Region = metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(src.region)))
	}
	out.HasPendingAdmin = bool(src.has_pending_admin)
	return out
}

func NewReprCipherInfoGenerated(arena *runtime.Arena, src *brpbproto.CipherInfo) *CipherInfo {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CipherInfo)(arena.AllocZero(uintptr(C.sizeof_backup_CipherInfo)))
	IntoReprCipherInfoGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCipherInfoGenerated(arena *runtime.Arena, dst *CipherInfo, src *brpbproto.CipherInfo) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.cipher_type = C.int32_t(int32(src.GetCipherType()))
	if data, length := arena.AllocBytes(src.GetCipherKey()); length > 0 {
		dst.cipher_key.data = (*C.uint8_t)(data)
		dst.cipher_key.len = C.size_t(length)
	}
}

func FromReprCipherInfoGenerated(src *CipherInfo) *brpbproto.CipherInfo {
	if src == nil {
		return nil
	}
	out := &brpbproto.CipherInfo{}
	out.CipherType = encryptionpbproto.EncryptionMethod(int32(src.cipher_type))
	out.CipherKey = runtime.BytesFrom(unsafe.Pointer(src.cipher_key.data), int(src.cipher_key.len))
	return out
}

func NewReprCleanupRequestGenerated(arena *runtime.Arena, src *brpbproto.CleanupRequest) *CleanupRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CleanupRequest)(arena.AllocZero(uintptr(C.sizeof_backup_CleanupRequest)))
	IntoReprCleanupRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCleanupRequestGenerated(arena *runtime.Arena, dst *CleanupRequest, src *brpbproto.CleanupRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetUniqueId()); length > 0 {
		dst.unique_id.data = (*C.char)(data)
		dst.unique_id.len = C.size_t(length)
	}
}

func FromReprCleanupRequestGenerated(src *CleanupRequest) *brpbproto.CleanupRequest {
	if src == nil {
		return nil
	}
	out := &brpbproto.CleanupRequest{}
	out.UniqueId = runtime.StringFrom(unsafe.Pointer(src.unique_id.data), int(src.unique_id.len))
	return out
}

func NewReprCleanupResponseGenerated(arena *runtime.Arena, src *brpbproto.CleanupResponse) *CleanupResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CleanupResponse)(arena.AllocZero(uintptr(C.sizeof_backup_CleanupResponse)))
	IntoReprCleanupResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCleanupResponseGenerated(arena *runtime.Arena, dst *CleanupResponse, src *brpbproto.CleanupResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetError(); value != nil {
		dst.error = NewReprErrorGenerated(arena, value)
	} else {
		dst.error = nil
	}
	dst.success = C.bool(src.GetSuccess())
}

func FromReprCleanupResponseGenerated(src *CleanupResponse) *brpbproto.CleanupResponse {
	if src == nil {
		return nil
	}
	out := &brpbproto.CleanupResponse{}
	if src.error != nil {
		out.Error = FromReprErrorGenerated(src.error)
	}
	out.Success = bool(src.success)
	return out
}

func NewReprCloudDynamicGenerated(arena *runtime.Arena, src *brpbproto.CloudDynamic) *CloudDynamic {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CloudDynamic)(arena.AllocZero(uintptr(C.sizeof_backup_CloudDynamic)))
	IntoReprCloudDynamicGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCloudDynamicGenerated(arena *runtime.Arena, dst *CloudDynamic, src *brpbproto.CloudDynamic) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetBucket(); value != nil {
		dst.bucket = NewReprBucketGenerated(arena, value)
	} else {
		dst.bucket = nil
	}
	if data, length := arena.AllocString(src.GetProviderName()); length > 0 {
		dst.provider_name.data = (*C.char)(data)
		dst.provider_name.len = C.size_t(length)
	}
	if values := src.GetAttrs(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*CloudDynamic_AttrsEntry)(nil)))
		array := unsafe.Slice((**CloudDynamic_AttrsEntry)(ptr), len(values))
		idx := 0
		for key, value := range values {
			entry := (*CloudDynamic_AttrsEntry)(arena.AllocZero(uintptr(C.sizeof_backup_CloudDynamic_AttrsEntry)))
			if data, length := arena.AllocString(key); length > 0 {
				entry.key.data = (*C.char)(data)
				entry.key.len = C.size_t(length)
			} else {
				entry.key.data = nil
				entry.key.len = 0
			}
			if data, length := arena.AllocString(value); length > 0 {
				entry.value.data = (*C.char)(data)
				entry.value.len = C.size_t(length)
			} else {
				entry.value.data = nil
				entry.value.len = 0
			}
			array[idx] = entry
			idx++
		}
		dst.attrs.data = (**CloudDynamic_AttrsEntry)(ptr)
		dst.attrs.len = C.size_t(len(values))
		dst.attrs.cap = C.size_t(len(values))
	}
}

func FromReprCloudDynamicGenerated(src *CloudDynamic) *brpbproto.CloudDynamic {
	if src == nil {
		return nil
	}
	out := &brpbproto.CloudDynamic{}
	if src.bucket != nil {
		out.Bucket = FromReprBucketGenerated(src.bucket)
	}
	out.ProviderName = runtime.StringFrom(unsafe.Pointer(src.provider_name.data), int(src.provider_name.len))
	if src.attrs.data != nil && src.attrs.len > 0 {
		length := int(src.attrs.len)
		ptrs := unsafe.Slice((**CloudDynamic_AttrsEntry)(unsafe.Pointer(src.attrs.data)), length)
		m := make(map[string]string, length)
		for _, entry := range ptrs {
			if entry == nil {
				continue
			}
			key := runtime.StringFrom(unsafe.Pointer(entry.key.data), int(entry.key.len))
			value := runtime.StringFrom(unsafe.Pointer(entry.value.data), int(entry.value.len))
			m[key] = value
		}
		out.Attrs = m
	}
	return out
}

func NewReprClusterIDErrorGenerated(arena *runtime.Arena, src *brpbproto.ClusterIDError) *ClusterIDError {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ClusterIDError)(arena.AllocZero(uintptr(C.sizeof_backup_ClusterIDError)))
	IntoReprClusterIDErrorGenerated(arena, ptr, src)
	return ptr
}

func IntoReprClusterIDErrorGenerated(arena *runtime.Arena, dst *ClusterIDError, src *brpbproto.ClusterIDError) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.current = C.uint64_t(src.GetCurrent())
	dst.request = C.uint64_t(src.GetRequest())
}

func FromReprClusterIDErrorGenerated(src *ClusterIDError) *brpbproto.ClusterIDError {
	if src == nil {
		return nil
	}
	out := &brpbproto.ClusterIDError{}
	out.Current = uint64(src.current)
	out.Request = uint64(src.request)
	return out
}

func NewReprDataFileGroupGenerated(arena *runtime.Arena, src *brpbproto.DataFileGroup) *DataFileGroup {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DataFileGroup)(arena.AllocZero(uintptr(C.sizeof_backup_DataFileGroup)))
	IntoReprDataFileGroupGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDataFileGroupGenerated(arena *runtime.Arena, dst *DataFileGroup, src *brpbproto.DataFileGroup) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetPath()); length > 0 {
		dst.path.data = (*C.char)(data)
		dst.path.len = C.size_t(length)
	}
	if values := src.GetDataFilesInfo(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*DataFileInfo)(nil)))
		array := unsafe.Slice((**DataFileInfo)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprDataFileInfoGenerated(arena, value)
		}
		dst.data_files_info.data = (**DataFileInfo)(ptr)
		dst.data_files_info.len = C.size_t(len(values))
		dst.data_files_info.cap = C.size_t(len(values))
	}
	dst.min_ts = C.uint64_t(src.GetMinTs())
	dst.max_ts = C.uint64_t(src.GetMaxTs())
	dst.min_resolved_ts = C.uint64_t(src.GetMinResolvedTs())
	dst.length = C.uint64_t(src.GetLength())
}

func FromReprDataFileGroupGenerated(src *DataFileGroup) *brpbproto.DataFileGroup {
	if src == nil {
		return nil
	}
	out := &brpbproto.DataFileGroup{}
	out.Path = runtime.StringFrom(unsafe.Pointer(src.path.data), int(src.path.len))
	if src.data_files_info.data != nil && src.data_files_info.len > 0 {
		length := int(src.data_files_info.len)
		ptrs := unsafe.Slice((**DataFileInfo)(unsafe.Pointer(src.data_files_info.data)), length)
		out.DataFilesInfo = make([]*brpbproto.DataFileInfo, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.DataFilesInfo = append(out.DataFilesInfo, FromReprDataFileInfoGenerated(ptr))
		}
	}
	out.MinTs = uint64(src.min_ts)
	out.MaxTs = uint64(src.max_ts)
	out.MinResolvedTs = uint64(src.min_resolved_ts)
	out.Length = uint64(src.length)
	return out
}

func NewReprDataFileInfoGenerated(arena *runtime.Arena, src *brpbproto.DataFileInfo) *DataFileInfo {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DataFileInfo)(arena.AllocZero(uintptr(C.sizeof_backup_DataFileInfo)))
	IntoReprDataFileInfoGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDataFileInfoGenerated(arena *runtime.Arena, dst *DataFileInfo, src *brpbproto.DataFileInfo) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetSha256()); length > 0 {
		dst.sha256.data = (*C.uint8_t)(data)
		dst.sha256.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetPath()); length > 0 {
		dst.path.data = (*C.char)(data)
		dst.path.len = C.size_t(length)
	}
	dst.number_of_entries = C.int64_t(src.GetNumberOfEntries())
	dst.min_ts = C.uint64_t(src.GetMinTs())
	dst.max_ts = C.uint64_t(src.GetMaxTs())
	dst.resolved_ts = C.uint64_t(src.GetResolvedTs())
	dst.region_id = C.int64_t(src.GetRegionId())
	if data, length := arena.AllocBytes(src.GetStartKey()); length > 0 {
		dst.start_key.data = (*C.uint8_t)(data)
		dst.start_key.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetEndKey()); length > 0 {
		dst.end_key.data = (*C.uint8_t)(data)
		dst.end_key.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetCf()); length > 0 {
		dst.cf.data = (*C.char)(data)
		dst.cf.len = C.size_t(length)
	}
	dst.type_field = C.int32_t(int32(src.GetType()))
	dst.is_meta = C.bool(src.GetIsMeta())
	dst.table_id = C.int64_t(src.GetTableId())
	dst.length = C.uint64_t(src.GetLength())
	dst.min_begin_ts_in_default_cf = C.uint64_t(src.GetMinBeginTsInDefaultCf())
	dst.range_offset = C.uint64_t(src.GetRangeOffset())
	dst.range_length = C.uint64_t(src.GetRangeLength())
	dst.compression_type = C.int32_t(int32(src.GetCompressionType()))
	dst.crc64xor = C.uint64_t(src.GetCrc64Xor())
	if data, length := arena.AllocBytes(src.GetRegionStartKey()); length > 0 {
		dst.region_start_key.data = (*C.uint8_t)(data)
		dst.region_start_key.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetRegionEndKey()); length > 0 {
		dst.region_end_key.data = (*C.uint8_t)(data)
		dst.region_end_key.len = C.size_t(length)
	}
	if values := src.GetRegionEpoch(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.metapb_RegionEpoch)(nil)))
		array := unsafe.Slice((**C.metapb_RegionEpoch)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.metapb_RegionEpoch)(unsafe.Pointer(metapbffi.NewReprRegionEpochGenerated(arena, value)))
		}
		dst.region_epoch.data = (**C.metapb_RegionEpoch)(ptr)
		dst.region_epoch.len = C.size_t(len(values))
		dst.region_epoch.cap = C.size_t(len(values))
	}
	if value := src.GetFileEncryptionInfo(); value != nil {
		dst.file_encryption_info = (*C.encryptionpb_FileEncryptionInfo)(unsafe.Pointer(encryptionpbffi.NewReprFileEncryptionInfoGenerated(arena, value)))
	} else {
		dst.file_encryption_info = nil
	}
}

func FromReprDataFileInfoGenerated(src *DataFileInfo) *brpbproto.DataFileInfo {
	if src == nil {
		return nil
	}
	out := &brpbproto.DataFileInfo{}
	out.Sha256 = runtime.BytesFrom(unsafe.Pointer(src.sha256.data), int(src.sha256.len))
	out.Path = runtime.StringFrom(unsafe.Pointer(src.path.data), int(src.path.len))
	out.NumberOfEntries = int64(src.number_of_entries)
	out.MinTs = uint64(src.min_ts)
	out.MaxTs = uint64(src.max_ts)
	out.ResolvedTs = uint64(src.resolved_ts)
	out.RegionId = int64(src.region_id)
	out.StartKey = runtime.BytesFrom(unsafe.Pointer(src.start_key.data), int(src.start_key.len))
	out.EndKey = runtime.BytesFrom(unsafe.Pointer(src.end_key.data), int(src.end_key.len))
	out.Cf = runtime.StringFrom(unsafe.Pointer(src.cf.data), int(src.cf.len))
	out.Type = brpbproto.FileType(int32(src.type_field))
	out.IsMeta = bool(src.is_meta)
	out.TableId = int64(src.table_id)
	out.Length = uint64(src.length)
	out.MinBeginTsInDefaultCf = uint64(src.min_begin_ts_in_default_cf)
	out.RangeOffset = uint64(src.range_offset)
	out.RangeLength = uint64(src.range_length)
	out.CompressionType = brpbproto.CompressionType(int32(src.compression_type))
	out.Crc64Xor = uint64(src.crc64xor)
	out.RegionStartKey = runtime.BytesFrom(unsafe.Pointer(src.region_start_key.data), int(src.region_start_key.len))
	out.RegionEndKey = runtime.BytesFrom(unsafe.Pointer(src.region_end_key.data), int(src.region_end_key.len))
	if src.region_epoch.data != nil && src.region_epoch.len > 0 {
		length := int(src.region_epoch.len)
		ptrs := unsafe.Slice((**C.metapb_RegionEpoch)(unsafe.Pointer(src.region_epoch.data)), length)
		out.RegionEpoch = make([]*metapbproto.RegionEpoch, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.RegionEpoch = append(out.RegionEpoch, metapbffi.FromReprRegionEpochGenerated((*metapbffi.RegionEpoch)(unsafe.Pointer(ptr))))
		}
	}
	if src.file_encryption_info != nil {
		out.FileEncryptionInfo = encryptionpbffi.FromReprFileEncryptionInfoGenerated((*encryptionpbffi.FileEncryptionInfo)(unsafe.Pointer(src.file_encryption_info)))
	}
	return out
}

func NewReprDeleteSpansOfFileGenerated(arena *runtime.Arena, src *brpbproto.DeleteSpansOfFile) *DeleteSpansOfFile {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DeleteSpansOfFile)(arena.AllocZero(uintptr(C.sizeof_backup_DeleteSpansOfFile)))
	IntoReprDeleteSpansOfFileGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDeleteSpansOfFileGenerated(arena *runtime.Arena, dst *DeleteSpansOfFile, src *brpbproto.DeleteSpansOfFile) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetPath()); length > 0 {
		dst.path.data = (*C.char)(data)
		dst.path.len = C.size_t(length)
	}
	if values := src.GetSpans(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*Span)(nil)))
		array := unsafe.Slice((**Span)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprSpanGenerated(arena, value)
		}
		dst.spans.data = (**Span)(ptr)
		dst.spans.len = C.size_t(len(values))
		dst.spans.cap = C.size_t(len(values))
	}
	dst.whole_file_length = C.uint64_t(src.GetWholeFileLength())
}

func FromReprDeleteSpansOfFileGenerated(src *DeleteSpansOfFile) *brpbproto.DeleteSpansOfFile {
	if src == nil {
		return nil
	}
	out := &brpbproto.DeleteSpansOfFile{}
	out.Path = runtime.StringFrom(unsafe.Pointer(src.path.data), int(src.path.len))
	if src.spans.data != nil && src.spans.len > 0 {
		length := int(src.spans.len)
		ptrs := unsafe.Slice((**Span)(unsafe.Pointer(src.spans.data)), length)
		out.Spans = make([]*brpbproto.Span, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Spans = append(out.Spans, FromReprSpanGenerated(ptr))
		}
	}
	out.WholeFileLength = uint64(src.whole_file_length)
	return out
}

func NewReprErrorGenerated(arena *runtime.Arena, src *brpbproto.Error) *Error {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Error)(arena.AllocZero(uintptr(C.sizeof_backup_Error)))
	IntoReprErrorGenerated(arena, ptr, src)
	return ptr
}

func IntoReprErrorGenerated(arena *runtime.Arena, dst *Error, src *brpbproto.Error) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetMsg()); length > 0 {
		dst.msg.data = (*C.char)(data)
		dst.msg.len = C.size_t(length)
	}
	dst.detail_case = 0
	switch value := src.GetDetail().(type) {
	case *brpbproto.Error_ClusterIdError:
		dst.detail_case = C.int32_t(3)
		if value.ClusterIdError != nil {
			dst.cluster_id_error = NewReprClusterIDErrorGenerated(arena, value.ClusterIdError)
		} else {
			dst.cluster_id_error = nil
		}
	case *brpbproto.Error_KvError:
		dst.detail_case = C.int32_t(4)
		if value.KvError != nil {
			dst.kv_error = (*C.kvrpcpb_KeyError)(unsafe.Pointer(kvrpcpbffi.NewReprKeyErrorGenerated(arena, value.KvError)))
		} else {
			dst.kv_error = nil
		}
	case *brpbproto.Error_RegionError:
		dst.detail_case = C.int32_t(5)
		if value.RegionError != nil {
			dst.region_error = (*C.errorpb_Error)(unsafe.Pointer(errorpbffi.NewReprErrorGenerated(arena, value.RegionError)))
		} else {
			dst.region_error = nil
		}
	default:
		dst.detail_case = 0
	}
}

func FromReprErrorGenerated(src *Error) *brpbproto.Error {
	if src == nil {
		return nil
	}
	out := &brpbproto.Error{}
	out.Msg = runtime.StringFrom(unsafe.Pointer(src.msg.data), int(src.msg.len))
	switch int32(src.detail_case) {
	case 3:
		out.Detail = &brpbproto.Error_ClusterIdError{
			ClusterIdError: FromReprClusterIDErrorGenerated(src.cluster_id_error),
		}
	case 4:
		out.Detail = &brpbproto.Error_KvError{
			KvError: kvrpcpbffi.FromReprKeyErrorGenerated((*kvrpcpbffi.KeyError)(unsafe.Pointer(src.kv_error))),
		}
	case 5:
		out.Detail = &brpbproto.Error_RegionError{
			RegionError: errorpbffi.FromReprErrorGenerated((*errorpbffi.Error)(unsafe.Pointer(src.region_error))),
		}
	}
	return out
}

func NewReprExternalStorageRestoreRequestGenerated(arena *runtime.Arena, src *brpbproto.ExternalStorageRestoreRequest) *ExternalStorageRestoreRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ExternalStorageRestoreRequest)(arena.AllocZero(uintptr(C.sizeof_backup_ExternalStorageRestoreRequest)))
	IntoReprExternalStorageRestoreRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprExternalStorageRestoreRequestGenerated(arena *runtime.Arena, dst *ExternalStorageRestoreRequest, src *brpbproto.ExternalStorageRestoreRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetStorageBackend(); value != nil {
		dst.storage_backend = NewReprStorageBackendGenerated(arena, value)
	} else {
		dst.storage_backend = nil
	}
	if data, length := arena.AllocString(src.GetObjectName()); length > 0 {
		dst.object_name.data = (*C.char)(data)
		dst.object_name.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetRestoreName()); length > 0 {
		dst.restore_name.data = (*C.char)(data)
		dst.restore_name.len = C.size_t(length)
	}
	dst.content_length = C.uint64_t(src.GetContentLength())
}

func FromReprExternalStorageRestoreRequestGenerated(src *ExternalStorageRestoreRequest) *brpbproto.ExternalStorageRestoreRequest {
	if src == nil {
		return nil
	}
	out := &brpbproto.ExternalStorageRestoreRequest{}
	if src.storage_backend != nil {
		out.StorageBackend = FromReprStorageBackendGenerated(src.storage_backend)
	}
	out.ObjectName = runtime.StringFrom(unsafe.Pointer(src.object_name.data), int(src.object_name.len))
	out.RestoreName = runtime.StringFrom(unsafe.Pointer(src.restore_name.data), int(src.restore_name.len))
	out.ContentLength = uint64(src.content_length)
	return out
}

func NewReprExternalStorageRestoreResponseGenerated(arena *runtime.Arena, src *brpbproto.ExternalStorageRestoreResponse) *ExternalStorageRestoreResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ExternalStorageRestoreResponse)(arena.AllocZero(uintptr(C.sizeof_backup_ExternalStorageRestoreResponse)))
	IntoReprExternalStorageRestoreResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprExternalStorageRestoreResponseGenerated(arena *runtime.Arena, dst *ExternalStorageRestoreResponse, src *brpbproto.ExternalStorageRestoreResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprExternalStorageRestoreResponseGenerated(src *ExternalStorageRestoreResponse) *brpbproto.ExternalStorageRestoreResponse {
	if src == nil {
		return nil
	}
	out := &brpbproto.ExternalStorageRestoreResponse{}
	return out
}

func NewReprExternalStorageSaveRequestGenerated(arena *runtime.Arena, src *brpbproto.ExternalStorageSaveRequest) *ExternalStorageSaveRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ExternalStorageSaveRequest)(arena.AllocZero(uintptr(C.sizeof_backup_ExternalStorageSaveRequest)))
	IntoReprExternalStorageSaveRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprExternalStorageSaveRequestGenerated(arena *runtime.Arena, dst *ExternalStorageSaveRequest, src *brpbproto.ExternalStorageSaveRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetStorageBackend(); value != nil {
		dst.storage_backend = NewReprStorageBackendGenerated(arena, value)
	} else {
		dst.storage_backend = nil
	}
	if data, length := arena.AllocString(src.GetObjectName()); length > 0 {
		dst.object_name.data = (*C.char)(data)
		dst.object_name.len = C.size_t(length)
	}
	dst.content_length = C.uint64_t(src.GetContentLength())
}

func FromReprExternalStorageSaveRequestGenerated(src *ExternalStorageSaveRequest) *brpbproto.ExternalStorageSaveRequest {
	if src == nil {
		return nil
	}
	out := &brpbproto.ExternalStorageSaveRequest{}
	if src.storage_backend != nil {
		out.StorageBackend = FromReprStorageBackendGenerated(src.storage_backend)
	}
	out.ObjectName = runtime.StringFrom(unsafe.Pointer(src.object_name.data), int(src.object_name.len))
	out.ContentLength = uint64(src.content_length)
	return out
}

func NewReprExternalStorageSaveResponseGenerated(arena *runtime.Arena, src *brpbproto.ExternalStorageSaveResponse) *ExternalStorageSaveResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ExternalStorageSaveResponse)(arena.AllocZero(uintptr(C.sizeof_backup_ExternalStorageSaveResponse)))
	IntoReprExternalStorageSaveResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprExternalStorageSaveResponseGenerated(arena *runtime.Arena, dst *ExternalStorageSaveResponse, src *brpbproto.ExternalStorageSaveResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprExternalStorageSaveResponseGenerated(src *ExternalStorageSaveResponse) *brpbproto.ExternalStorageSaveResponse {
	if src == nil {
		return nil
	}
	out := &brpbproto.ExternalStorageSaveResponse{}
	return out
}

func NewReprFileGenerated(arena *runtime.Arena, src *brpbproto.File) *File {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*File)(arena.AllocZero(uintptr(C.sizeof_backup_File)))
	IntoReprFileGenerated(arena, ptr, src)
	return ptr
}

func IntoReprFileGenerated(arena *runtime.Arena, dst *File, src *brpbproto.File) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetName()); length > 0 {
		dst.name.data = (*C.char)(data)
		dst.name.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetSha256()); length > 0 {
		dst.sha256.data = (*C.uint8_t)(data)
		dst.sha256.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetStartKey()); length > 0 {
		dst.start_key.data = (*C.uint8_t)(data)
		dst.start_key.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetEndKey()); length > 0 {
		dst.end_key.data = (*C.uint8_t)(data)
		dst.end_key.len = C.size_t(length)
	}
	dst.start_version = C.uint64_t(src.GetStartVersion())
	dst.end_version = C.uint64_t(src.GetEndVersion())
	dst.crc64xor = C.uint64_t(src.GetCrc64Xor())
	dst.total_kvs = C.uint64_t(src.GetTotalKvs())
	dst.total_bytes = C.uint64_t(src.GetTotalBytes())
	if data, length := arena.AllocString(src.GetCf()); length > 0 {
		dst.cf.data = (*C.char)(data)
		dst.cf.len = C.size_t(length)
	}
	dst.size = C.uint64_t(src.GetSize_())
	if data, length := arena.AllocBytes(src.GetCipherIv()); length > 0 {
		dst.cipher_iv.data = (*C.uint8_t)(data)
		dst.cipher_iv.len = C.size_t(length)
	}
	if values := src.GetTableMetas(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*TableMeta)(nil)))
		array := unsafe.Slice((**TableMeta)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprTableMetaGenerated(arena, value)
		}
		dst.table_metas.data = (**TableMeta)(ptr)
		dst.table_metas.len = C.size_t(len(values))
		dst.table_metas.cap = C.size_t(len(values))
	}
}

func FromReprFileGenerated(src *File) *brpbproto.File {
	if src == nil {
		return nil
	}
	out := &brpbproto.File{}
	out.Name = runtime.StringFrom(unsafe.Pointer(src.name.data), int(src.name.len))
	out.Sha256 = runtime.BytesFrom(unsafe.Pointer(src.sha256.data), int(src.sha256.len))
	out.StartKey = runtime.BytesFrom(unsafe.Pointer(src.start_key.data), int(src.start_key.len))
	out.EndKey = runtime.BytesFrom(unsafe.Pointer(src.end_key.data), int(src.end_key.len))
	out.StartVersion = uint64(src.start_version)
	out.EndVersion = uint64(src.end_version)
	out.Crc64Xor = uint64(src.crc64xor)
	out.TotalKvs = uint64(src.total_kvs)
	out.TotalBytes = uint64(src.total_bytes)
	out.Cf = runtime.StringFrom(unsafe.Pointer(src.cf.data), int(src.cf.len))
	out.Size_ = uint64(src.size)
	out.CipherIv = runtime.BytesFrom(unsafe.Pointer(src.cipher_iv.data), int(src.cipher_iv.len))
	if src.table_metas.data != nil && src.table_metas.len > 0 {
		length := int(src.table_metas.len)
		ptrs := unsafe.Slice((**TableMeta)(unsafe.Pointer(src.table_metas.data)), length)
		out.TableMetas = make([]*brpbproto.TableMeta, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.TableMetas = append(out.TableMetas, FromReprTableMetaGenerated(ptr))
		}
	}
	return out
}

func NewReprGCSGenerated(arena *runtime.Arena, src *brpbproto.GCS) *GCS {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GCS)(arena.AllocZero(uintptr(C.sizeof_backup_GCS)))
	IntoReprGCSGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGCSGenerated(arena *runtime.Arena, dst *GCS, src *brpbproto.GCS) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetEndpoint()); length > 0 {
		dst.endpoint.data = (*C.char)(data)
		dst.endpoint.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetBucket()); length > 0 {
		dst.bucket.data = (*C.char)(data)
		dst.bucket.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetPrefix()); length > 0 {
		dst.prefix.data = (*C.char)(data)
		dst.prefix.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetStorageClass()); length > 0 {
		dst.storage_class.data = (*C.char)(data)
		dst.storage_class.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetPredefinedAcl()); length > 0 {
		dst.predefined_acl.data = (*C.char)(data)
		dst.predefined_acl.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetCredentialsBlob()); length > 0 {
		dst.credentials_blob.data = (*C.char)(data)
		dst.credentials_blob.len = C.size_t(length)
	}
}

func FromReprGCSGenerated(src *GCS) *brpbproto.GCS {
	if src == nil {
		return nil
	}
	out := &brpbproto.GCS{}
	out.Endpoint = runtime.StringFrom(unsafe.Pointer(src.endpoint.data), int(src.endpoint.len))
	out.Bucket = runtime.StringFrom(unsafe.Pointer(src.bucket.data), int(src.bucket.len))
	out.Prefix = runtime.StringFrom(unsafe.Pointer(src.prefix.data), int(src.prefix.len))
	out.StorageClass = runtime.StringFrom(unsafe.Pointer(src.storage_class.data), int(src.storage_class.len))
	out.PredefinedAcl = runtime.StringFrom(unsafe.Pointer(src.predefined_acl.data), int(src.predefined_acl.len))
	out.CredentialsBlob = runtime.StringFrom(unsafe.Pointer(src.credentials_blob.data), int(src.credentials_blob.len))
	return out
}

func NewReprHDFSGenerated(arena *runtime.Arena, src *brpbproto.HDFS) *HDFS {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*HDFS)(arena.AllocZero(uintptr(C.sizeof_backup_HDFS)))
	IntoReprHDFSGenerated(arena, ptr, src)
	return ptr
}

func IntoReprHDFSGenerated(arena *runtime.Arena, dst *HDFS, src *brpbproto.HDFS) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetRemote()); length > 0 {
		dst.remote.data = (*C.char)(data)
		dst.remote.len = C.size_t(length)
	}
}

func FromReprHDFSGenerated(src *HDFS) *brpbproto.HDFS {
	if src == nil {
		return nil
	}
	out := &brpbproto.HDFS{}
	out.Remote = runtime.StringFrom(unsafe.Pointer(src.remote.data), int(src.remote.len))
	return out
}

func NewReprIDMapGenerated(arena *runtime.Arena, src *brpbproto.IDMap) *IDMap {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*IDMap)(arena.AllocZero(uintptr(C.sizeof_backup_IDMap)))
	IntoReprIDMapGenerated(arena, ptr, src)
	return ptr
}

func IntoReprIDMapGenerated(arena *runtime.Arena, dst *IDMap, src *brpbproto.IDMap) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.upstream_id = C.int64_t(src.GetUpstreamId())
	dst.downstream_id = C.int64_t(src.GetDownstreamId())
}

func FromReprIDMapGenerated(src *IDMap) *brpbproto.IDMap {
	if src == nil {
		return nil
	}
	out := &brpbproto.IDMap{}
	out.UpstreamId = int64(src.upstream_id)
	out.DownstreamId = int64(src.downstream_id)
	return out
}

func NewReprIngestedSSTsGenerated(arena *runtime.Arena, src *brpbproto.IngestedSSTs) *IngestedSSTs {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*IngestedSSTs)(arena.AllocZero(uintptr(C.sizeof_backup_IngestedSSTs)))
	IntoReprIngestedSSTsGenerated(arena, ptr, src)
	return ptr
}

func IntoReprIngestedSSTsGenerated(arena *runtime.Arena, dst *IngestedSSTs, src *brpbproto.IngestedSSTs) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetRewrittenTables(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*RewrittenTableID)(nil)))
		array := unsafe.Slice((**RewrittenTableID)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprRewrittenTableIDGenerated(arena, value)
		}
		dst.rewritten_tables.data = (**RewrittenTableID)(ptr)
		dst.rewritten_tables.len = C.size_t(len(values))
		dst.rewritten_tables.cap = C.size_t(len(values))
	}
	if values := src.GetFiles(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*File)(nil)))
		array := unsafe.Slice((**File)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprFileGenerated(arena, value)
		}
		dst.files.data = (**File)(ptr)
		dst.files.len = C.size_t(len(values))
		dst.files.cap = C.size_t(len(values))
	}
	dst.as_if_ts = C.uint64_t(src.GetAsIfTs())
	if data, length := arena.AllocString(src.GetFilesPrefixHint()); length > 0 {
		dst.files_prefix_hint.data = (*C.char)(data)
		dst.files_prefix_hint.len = C.size_t(length)
	}
	dst.finished = C.bool(src.GetFinished())
	if data, length := arena.AllocBytes(src.GetBackupUuid()); length > 0 {
		dst.backup_uuid.data = (*C.uint8_t)(data)
		dst.backup_uuid.len = C.size_t(length)
	}
}

func FromReprIngestedSSTsGenerated(src *IngestedSSTs) *brpbproto.IngestedSSTs {
	if src == nil {
		return nil
	}
	out := &brpbproto.IngestedSSTs{}
	if src.rewritten_tables.data != nil && src.rewritten_tables.len > 0 {
		length := int(src.rewritten_tables.len)
		ptrs := unsafe.Slice((**RewrittenTableID)(unsafe.Pointer(src.rewritten_tables.data)), length)
		out.RewrittenTables = make([]*brpbproto.RewrittenTableID, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.RewrittenTables = append(out.RewrittenTables, FromReprRewrittenTableIDGenerated(ptr))
		}
	}
	if src.files.data != nil && src.files.len > 0 {
		length := int(src.files.len)
		ptrs := unsafe.Slice((**File)(unsafe.Pointer(src.files.data)), length)
		out.Files = make([]*brpbproto.File, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Files = append(out.Files, FromReprFileGenerated(ptr))
		}
	}
	out.AsIfTs = uint64(src.as_if_ts)
	out.FilesPrefixHint = runtime.StringFrom(unsafe.Pointer(src.files_prefix_hint.data), int(src.files_prefix_hint.len))
	out.Finished = bool(src.finished)
	out.BackupUuid = runtime.BytesFrom(unsafe.Pointer(src.backup_uuid.data), int(src.backup_uuid.len))
	return out
}

func NewReprLocalGenerated(arena *runtime.Arena, src *brpbproto.Local) *Local {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Local)(arena.AllocZero(uintptr(C.sizeof_backup_Local)))
	IntoReprLocalGenerated(arena, ptr, src)
	return ptr
}

func IntoReprLocalGenerated(arena *runtime.Arena, dst *Local, src *brpbproto.Local) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetPath()); length > 0 {
		dst.path.data = (*C.char)(data)
		dst.path.len = C.size_t(length)
	}
}

func FromReprLocalGenerated(src *Local) *brpbproto.Local {
	if src == nil {
		return nil
	}
	out := &brpbproto.Local{}
	out.Path = runtime.StringFrom(unsafe.Pointer(src.path.data), int(src.path.len))
	return out
}

func NewReprLogFileCompactionGenerated(arena *runtime.Arena, src *brpbproto.LogFileCompaction) *LogFileCompaction {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*LogFileCompaction)(arena.AllocZero(uintptr(C.sizeof_backup_LogFileCompaction)))
	IntoReprLogFileCompactionGenerated(arena, ptr, src)
	return ptr
}

func IntoReprLogFileCompactionGenerated(arena *runtime.Arena, dst *LogFileCompaction, src *brpbproto.LogFileCompaction) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.compaction_from_ts = C.uint64_t(src.GetCompactionFromTs())
	dst.compaction_until_ts = C.uint64_t(src.GetCompactionUntilTs())
	if data, length := arena.AllocString(src.GetName()); length > 0 {
		dst.name.data = (*C.char)(data)
		dst.name.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetComments()); length > 0 {
		dst.comments.data = (*C.char)(data)
		dst.comments.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetArtifacts()); length > 0 {
		dst.artifacts.data = (*C.char)(data)
		dst.artifacts.len = C.size_t(length)
	}
	dst.artifacts_hash = C.uint64_t(src.GetArtifactsHash())
	if data, length := arena.AllocString(src.GetGeneratedFiles()); length > 0 {
		dst.generated_files.data = (*C.char)(data)
		dst.generated_files.len = C.size_t(length)
	}
	dst.input_min_ts = C.uint64_t(src.GetInputMinTs())
	dst.input_max_ts = C.uint64_t(src.GetInputMaxTs())
}

func FromReprLogFileCompactionGenerated(src *LogFileCompaction) *brpbproto.LogFileCompaction {
	if src == nil {
		return nil
	}
	out := &brpbproto.LogFileCompaction{}
	out.CompactionFromTs = uint64(src.compaction_from_ts)
	out.CompactionUntilTs = uint64(src.compaction_until_ts)
	out.Name = runtime.StringFrom(unsafe.Pointer(src.name.data), int(src.name.len))
	out.Comments = runtime.StringFrom(unsafe.Pointer(src.comments.data), int(src.comments.len))
	out.Artifacts = runtime.StringFrom(unsafe.Pointer(src.artifacts.data), int(src.artifacts.len))
	out.ArtifactsHash = uint64(src.artifacts_hash)
	out.GeneratedFiles = runtime.StringFrom(unsafe.Pointer(src.generated_files.data), int(src.generated_files.len))
	out.InputMinTs = uint64(src.input_min_ts)
	out.InputMaxTs = uint64(src.input_max_ts)
	return out
}

func NewReprLogFileSubcompactionGenerated(arena *runtime.Arena, src *brpbproto.LogFileSubcompaction) *LogFileSubcompaction {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*LogFileSubcompaction)(arena.AllocZero(uintptr(C.sizeof_backup_LogFileSubcompaction)))
	IntoReprLogFileSubcompactionGenerated(arena, ptr, src)
	return ptr
}

func IntoReprLogFileSubcompactionGenerated(arena *runtime.Arena, dst *LogFileSubcompaction, src *brpbproto.LogFileSubcompaction) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetMeta(); value != nil {
		dst.meta = NewReprLogFileSubcompactionMetaGenerated(arena, value)
	} else {
		dst.meta = nil
	}
	if values := src.GetSstOutputs(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*File)(nil)))
		array := unsafe.Slice((**File)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprFileGenerated(arena, value)
		}
		dst.sst_outputs.data = (**File)(ptr)
		dst.sst_outputs.len = C.size_t(len(values))
		dst.sst_outputs.cap = C.size_t(len(values))
	}
	if values := src.GetRegionMetaHints(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*RegionMetaHint)(nil)))
		array := unsafe.Slice((**RegionMetaHint)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprRegionMetaHintGenerated(arena, value)
		}
		dst.region_meta_hints.data = (**RegionMetaHint)(ptr)
		dst.region_meta_hints.len = C.size_t(len(values))
		dst.region_meta_hints.cap = C.size_t(len(values))
	}
}

func FromReprLogFileSubcompactionGenerated(src *LogFileSubcompaction) *brpbproto.LogFileSubcompaction {
	if src == nil {
		return nil
	}
	out := &brpbproto.LogFileSubcompaction{}
	if src.meta != nil {
		out.Meta = FromReprLogFileSubcompactionMetaGenerated(src.meta)
	}
	if src.sst_outputs.data != nil && src.sst_outputs.len > 0 {
		length := int(src.sst_outputs.len)
		ptrs := unsafe.Slice((**File)(unsafe.Pointer(src.sst_outputs.data)), length)
		out.SstOutputs = make([]*brpbproto.File, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.SstOutputs = append(out.SstOutputs, FromReprFileGenerated(ptr))
		}
	}
	if src.region_meta_hints.data != nil && src.region_meta_hints.len > 0 {
		length := int(src.region_meta_hints.len)
		ptrs := unsafe.Slice((**RegionMetaHint)(unsafe.Pointer(src.region_meta_hints.data)), length)
		out.RegionMetaHints = make([]*brpbproto.RegionMetaHint, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.RegionMetaHints = append(out.RegionMetaHints, FromReprRegionMetaHintGenerated(ptr))
		}
	}
	return out
}

func NewReprLogFileSubcompactionMetaGenerated(arena *runtime.Arena, src *brpbproto.LogFileSubcompactionMeta) *LogFileSubcompactionMeta {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*LogFileSubcompactionMeta)(arena.AllocZero(uintptr(C.sizeof_backup_LogFileSubcompactionMeta)))
	IntoReprLogFileSubcompactionMetaGenerated(arena, ptr, src)
	return ptr
}

func IntoReprLogFileSubcompactionMetaGenerated(arena *runtime.Arena, dst *LogFileSubcompactionMeta, src *brpbproto.LogFileSubcompactionMeta) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.size = C.uint64_t(src.GetSize_())
	dst.region_id = C.uint64_t(src.GetRegionId())
	if data, length := arena.AllocString(src.GetCf()); length > 0 {
		dst.cf.data = (*C.char)(data)
		dst.cf.len = C.size_t(length)
	}
	dst.input_max_ts = C.uint64_t(src.GetInputMaxTs())
	dst.input_min_ts = C.uint64_t(src.GetInputMinTs())
	dst.compact_from_ts = C.uint64_t(src.GetCompactFromTs())
	dst.compact_until_ts = C.uint64_t(src.GetCompactUntilTs())
	if data, length := arena.AllocBytes(src.GetMinKey()); length > 0 {
		dst.min_key.data = (*C.uint8_t)(data)
		dst.min_key.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetMaxKey()); length > 0 {
		dst.max_key.data = (*C.uint8_t)(data)
		dst.max_key.len = C.size_t(length)
	}
	dst.ty = C.int32_t(int32(src.GetTy()))
	dst.table_id = C.int64_t(src.GetTableId())
	if values := src.GetSources(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*SpansOfFile)(nil)))
		array := unsafe.Slice((**SpansOfFile)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprSpansOfFileGenerated(arena, value)
		}
		dst.sources.data = (**SpansOfFile)(ptr)
		dst.sources.len = C.size_t(len(values))
		dst.sources.cap = C.size_t(len(values))
	}
}

func FromReprLogFileSubcompactionMetaGenerated(src *LogFileSubcompactionMeta) *brpbproto.LogFileSubcompactionMeta {
	if src == nil {
		return nil
	}
	out := &brpbproto.LogFileSubcompactionMeta{}
	out.Size_ = uint64(src.size)
	out.RegionId = uint64(src.region_id)
	out.Cf = runtime.StringFrom(unsafe.Pointer(src.cf.data), int(src.cf.len))
	out.InputMaxTs = uint64(src.input_max_ts)
	out.InputMinTs = uint64(src.input_min_ts)
	out.CompactFromTs = uint64(src.compact_from_ts)
	out.CompactUntilTs = uint64(src.compact_until_ts)
	out.MinKey = runtime.BytesFrom(unsafe.Pointer(src.min_key.data), int(src.min_key.len))
	out.MaxKey = runtime.BytesFrom(unsafe.Pointer(src.max_key.data), int(src.max_key.len))
	out.Ty = brpbproto.FileType(int32(src.ty))
	out.TableId = int64(src.table_id)
	if src.sources.data != nil && src.sources.len > 0 {
		length := int(src.sources.len)
		ptrs := unsafe.Slice((**SpansOfFile)(unsafe.Pointer(src.sources.data)), length)
		out.Sources = make([]*brpbproto.SpansOfFile, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Sources = append(out.Sources, FromReprSpansOfFileGenerated(ptr))
		}
	}
	return out
}

func NewReprLogFileSubcompactionsGenerated(arena *runtime.Arena, src *brpbproto.LogFileSubcompactions) *LogFileSubcompactions {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*LogFileSubcompactions)(arena.AllocZero(uintptr(C.sizeof_backup_LogFileSubcompactions)))
	IntoReprLogFileSubcompactionsGenerated(arena, ptr, src)
	return ptr
}

func IntoReprLogFileSubcompactionsGenerated(arena *runtime.Arena, dst *LogFileSubcompactions, src *brpbproto.LogFileSubcompactions) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetSubcompactions(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*LogFileSubcompaction)(nil)))
		array := unsafe.Slice((**LogFileSubcompaction)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprLogFileSubcompactionGenerated(arena, value)
		}
		dst.subcompactions.data = (**LogFileSubcompaction)(ptr)
		dst.subcompactions.len = C.size_t(len(values))
		dst.subcompactions.cap = C.size_t(len(values))
	}
}

func FromReprLogFileSubcompactionsGenerated(src *LogFileSubcompactions) *brpbproto.LogFileSubcompactions {
	if src == nil {
		return nil
	}
	out := &brpbproto.LogFileSubcompactions{}
	if src.subcompactions.data != nil && src.subcompactions.len > 0 {
		length := int(src.subcompactions.len)
		ptrs := unsafe.Slice((**LogFileSubcompaction)(unsafe.Pointer(src.subcompactions.data)), length)
		out.Subcompactions = make([]*brpbproto.LogFileSubcompaction, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Subcompactions = append(out.Subcompactions, FromReprLogFileSubcompactionGenerated(ptr))
		}
	}
	return out
}

func NewReprMasterKeyConfigGenerated(arena *runtime.Arena, src *brpbproto.MasterKeyConfig) *MasterKeyConfig {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*MasterKeyConfig)(arena.AllocZero(uintptr(C.sizeof_backup_MasterKeyConfig)))
	IntoReprMasterKeyConfigGenerated(arena, ptr, src)
	return ptr
}

func IntoReprMasterKeyConfigGenerated(arena *runtime.Arena, dst *MasterKeyConfig, src *brpbproto.MasterKeyConfig) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.encryption_type = C.int32_t(int32(src.GetEncryptionType()))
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

func FromReprMasterKeyConfigGenerated(src *MasterKeyConfig) *brpbproto.MasterKeyConfig {
	if src == nil {
		return nil
	}
	out := &brpbproto.MasterKeyConfig{}
	out.EncryptionType = encryptionpbproto.EncryptionMethod(int32(src.encryption_type))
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

func NewReprMetaEditGenerated(arena *runtime.Arena, src *brpbproto.MetaEdit) *MetaEdit {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*MetaEdit)(arena.AllocZero(uintptr(C.sizeof_backup_MetaEdit)))
	IntoReprMetaEditGenerated(arena, ptr, src)
	return ptr
}

func IntoReprMetaEditGenerated(arena *runtime.Arena, dst *MetaEdit, src *brpbproto.MetaEdit) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetPath()); length > 0 {
		dst.path.data = (*C.char)(data)
		dst.path.len = C.size_t(length)
	}
	runtime.SetStringSlice(arena, unsafe.Pointer(&dst.delete_physical_files), src.GetDeletePhysicalFiles())
	if values := src.GetDeleteLogicalFiles(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*DeleteSpansOfFile)(nil)))
		array := unsafe.Slice((**DeleteSpansOfFile)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprDeleteSpansOfFileGenerated(arena, value)
		}
		dst.delete_logical_files.data = (**DeleteSpansOfFile)(ptr)
		dst.delete_logical_files.len = C.size_t(len(values))
		dst.delete_logical_files.cap = C.size_t(len(values))
	}
	dst.destruct_self = C.bool(src.GetDestructSelf())
	dst.all_data_files_compacted = C.bool(src.GetAllDataFilesCompacted())
}

func FromReprMetaEditGenerated(src *MetaEdit) *brpbproto.MetaEdit {
	if src == nil {
		return nil
	}
	out := &brpbproto.MetaEdit{}
	out.Path = runtime.StringFrom(unsafe.Pointer(src.path.data), int(src.path.len))
	out.DeletePhysicalFiles = runtime.CopyStringSlice(unsafe.Pointer(&src.delete_physical_files))
	if src.delete_logical_files.data != nil && src.delete_logical_files.len > 0 {
		length := int(src.delete_logical_files.len)
		ptrs := unsafe.Slice((**DeleteSpansOfFile)(unsafe.Pointer(src.delete_logical_files.data)), length)
		out.DeleteLogicalFiles = make([]*brpbproto.DeleteSpansOfFile, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.DeleteLogicalFiles = append(out.DeleteLogicalFiles, FromReprDeleteSpansOfFileGenerated(ptr))
		}
	}
	out.DestructSelf = bool(src.destruct_self)
	out.AllDataFilesCompacted = bool(src.all_data_files_compacted)
	return out
}

func NewReprMetaFileGenerated(arena *runtime.Arena, src *brpbproto.MetaFile) *MetaFile {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*MetaFile)(arena.AllocZero(uintptr(C.sizeof_backup_MetaFile)))
	IntoReprMetaFileGenerated(arena, ptr, src)
	return ptr
}

func IntoReprMetaFileGenerated(arena *runtime.Arena, dst *MetaFile, src *brpbproto.MetaFile) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetMetaFiles(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*File)(nil)))
		array := unsafe.Slice((**File)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprFileGenerated(arena, value)
		}
		dst.meta_files.data = (**File)(ptr)
		dst.meta_files.len = C.size_t(len(values))
		dst.meta_files.cap = C.size_t(len(values))
	}
	if values := src.GetDataFiles(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*File)(nil)))
		array := unsafe.Slice((**File)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprFileGenerated(arena, value)
		}
		dst.data_files.data = (**File)(ptr)
		dst.data_files.len = C.size_t(len(values))
		dst.data_files.cap = C.size_t(len(values))
	}
	if values := src.GetSchemas(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*Schema)(nil)))
		array := unsafe.Slice((**Schema)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprSchemaGenerated(arena, value)
		}
		dst.schemas.data = (**Schema)(ptr)
		dst.schemas.len = C.size_t(len(values))
		dst.schemas.cap = C.size_t(len(values))
	}
	if values := src.GetRawRanges(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*RawRange)(nil)))
		array := unsafe.Slice((**RawRange)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprRawRangeGenerated(arena, value)
		}
		dst.raw_ranges.data = (**RawRange)(ptr)
		dst.raw_ranges.len = C.size_t(len(values))
		dst.raw_ranges.cap = C.size_t(len(values))
	}
	runtime.SetBytesSlice(arena, unsafe.Pointer(&dst.ddls), src.GetDdls())
	if values := src.GetBackupRanges(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*BackupRange)(nil)))
		array := unsafe.Slice((**BackupRange)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprBackupRangeGenerated(arena, value)
		}
		dst.backup_ranges.data = (**BackupRange)(ptr)
		dst.backup_ranges.len = C.size_t(len(values))
		dst.backup_ranges.cap = C.size_t(len(values))
	}
}

func FromReprMetaFileGenerated(src *MetaFile) *brpbproto.MetaFile {
	if src == nil {
		return nil
	}
	out := &brpbproto.MetaFile{}
	if src.meta_files.data != nil && src.meta_files.len > 0 {
		length := int(src.meta_files.len)
		ptrs := unsafe.Slice((**File)(unsafe.Pointer(src.meta_files.data)), length)
		out.MetaFiles = make([]*brpbproto.File, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.MetaFiles = append(out.MetaFiles, FromReprFileGenerated(ptr))
		}
	}
	if src.data_files.data != nil && src.data_files.len > 0 {
		length := int(src.data_files.len)
		ptrs := unsafe.Slice((**File)(unsafe.Pointer(src.data_files.data)), length)
		out.DataFiles = make([]*brpbproto.File, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.DataFiles = append(out.DataFiles, FromReprFileGenerated(ptr))
		}
	}
	if src.schemas.data != nil && src.schemas.len > 0 {
		length := int(src.schemas.len)
		ptrs := unsafe.Slice((**Schema)(unsafe.Pointer(src.schemas.data)), length)
		out.Schemas = make([]*brpbproto.Schema, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Schemas = append(out.Schemas, FromReprSchemaGenerated(ptr))
		}
	}
	if src.raw_ranges.data != nil && src.raw_ranges.len > 0 {
		length := int(src.raw_ranges.len)
		ptrs := unsafe.Slice((**RawRange)(unsafe.Pointer(src.raw_ranges.data)), length)
		out.RawRanges = make([]*brpbproto.RawRange, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.RawRanges = append(out.RawRanges, FromReprRawRangeGenerated(ptr))
		}
	}
	out.Ddls = runtime.CopyBytesSlice(unsafe.Pointer(&src.ddls))
	if src.backup_ranges.data != nil && src.backup_ranges.len > 0 {
		length := int(src.backup_ranges.len)
		ptrs := unsafe.Slice((**BackupRange)(unsafe.Pointer(src.backup_ranges.data)), length)
		out.BackupRanges = make([]*brpbproto.BackupRange, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.BackupRanges = append(out.BackupRanges, FromReprBackupRangeGenerated(ptr))
		}
	}
	return out
}

func NewReprMetadataGenerated(arena *runtime.Arena, src *brpbproto.Metadata) *Metadata {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Metadata)(arena.AllocZero(uintptr(C.sizeof_backup_Metadata)))
	IntoReprMetadataGenerated(arena, ptr, src)
	return ptr
}

func IntoReprMetadataGenerated(arena *runtime.Arena, dst *Metadata, src *brpbproto.Metadata) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetFiles(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*DataFileInfo)(nil)))
		array := unsafe.Slice((**DataFileInfo)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprDataFileInfoGenerated(arena, value)
		}
		dst.files.data = (**DataFileInfo)(ptr)
		dst.files.len = C.size_t(len(values))
		dst.files.cap = C.size_t(len(values))
	}
	dst.store_id = C.int64_t(src.GetStoreId())
	dst.resolved_ts = C.uint64_t(src.GetResolvedTs())
	dst.max_ts = C.uint64_t(src.GetMaxTs())
	dst.min_ts = C.uint64_t(src.GetMinTs())
	if values := src.GetFileGroups(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*DataFileGroup)(nil)))
		array := unsafe.Slice((**DataFileGroup)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprDataFileGroupGenerated(arena, value)
		}
		dst.file_groups.data = (**DataFileGroup)(ptr)
		dst.file_groups.len = C.size_t(len(values))
		dst.file_groups.cap = C.size_t(len(values))
	}
	dst.meta_version = C.int32_t(int32(src.GetMetaVersion()))
}

func FromReprMetadataGenerated(src *Metadata) *brpbproto.Metadata {
	if src == nil {
		return nil
	}
	out := &brpbproto.Metadata{}
	if src.files.data != nil && src.files.len > 0 {
		length := int(src.files.len)
		ptrs := unsafe.Slice((**DataFileInfo)(unsafe.Pointer(src.files.data)), length)
		out.Files = make([]*brpbproto.DataFileInfo, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Files = append(out.Files, FromReprDataFileInfoGenerated(ptr))
		}
	}
	out.StoreId = int64(src.store_id)
	out.ResolvedTs = uint64(src.resolved_ts)
	out.MaxTs = uint64(src.max_ts)
	out.MinTs = uint64(src.min_ts)
	if src.file_groups.data != nil && src.file_groups.len > 0 {
		length := int(src.file_groups.len)
		ptrs := unsafe.Slice((**DataFileGroup)(unsafe.Pointer(src.file_groups.data)), length)
		out.FileGroups = make([]*brpbproto.DataFileGroup, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.FileGroups = append(out.FileGroups, FromReprDataFileGroupGenerated(ptr))
		}
	}
	out.MetaVersion = brpbproto.MetaVersion(int32(src.meta_version))
	return out
}

func NewReprMigrationGenerated(arena *runtime.Arena, src *brpbproto.Migration) *Migration {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Migration)(arena.AllocZero(uintptr(C.sizeof_backup_Migration)))
	IntoReprMigrationGenerated(arena, ptr, src)
	return ptr
}

func IntoReprMigrationGenerated(arena *runtime.Arena, dst *Migration, src *brpbproto.Migration) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetEditMeta(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*MetaEdit)(nil)))
		array := unsafe.Slice((**MetaEdit)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprMetaEditGenerated(arena, value)
		}
		dst.edit_meta.data = (**MetaEdit)(ptr)
		dst.edit_meta.len = C.size_t(len(values))
		dst.edit_meta.cap = C.size_t(len(values))
	}
	dst.truncated_to = C.uint64_t(src.GetTruncatedTo())
	if values := src.GetCompactions(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*LogFileCompaction)(nil)))
		array := unsafe.Slice((**LogFileCompaction)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprLogFileCompactionGenerated(arena, value)
		}
		dst.compactions.data = (**LogFileCompaction)(ptr)
		dst.compactions.len = C.size_t(len(values))
		dst.compactions.cap = C.size_t(len(values))
	}
	runtime.SetStringSlice(arena, unsafe.Pointer(&dst.destruct_prefix), src.GetDestructPrefix())
	if data, length := arena.AllocString(src.GetCreator()); length > 0 {
		dst.creator.data = (*C.char)(data)
		dst.creator.len = C.size_t(length)
	}
	dst.version = C.int32_t(int32(src.GetVersion()))
	runtime.SetStringSlice(arena, unsafe.Pointer(&dst.ingested_sst_paths), src.GetIngestedSstPaths())
}

func FromReprMigrationGenerated(src *Migration) *brpbproto.Migration {
	if src == nil {
		return nil
	}
	out := &brpbproto.Migration{}
	if src.edit_meta.data != nil && src.edit_meta.len > 0 {
		length := int(src.edit_meta.len)
		ptrs := unsafe.Slice((**MetaEdit)(unsafe.Pointer(src.edit_meta.data)), length)
		out.EditMeta = make([]*brpbproto.MetaEdit, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.EditMeta = append(out.EditMeta, FromReprMetaEditGenerated(ptr))
		}
	}
	out.TruncatedTo = uint64(src.truncated_to)
	if src.compactions.data != nil && src.compactions.len > 0 {
		length := int(src.compactions.len)
		ptrs := unsafe.Slice((**LogFileCompaction)(unsafe.Pointer(src.compactions.data)), length)
		out.Compactions = make([]*brpbproto.LogFileCompaction, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Compactions = append(out.Compactions, FromReprLogFileCompactionGenerated(ptr))
		}
	}
	out.DestructPrefix = runtime.CopyStringSlice(unsafe.Pointer(&src.destruct_prefix))
	out.Creator = runtime.StringFrom(unsafe.Pointer(src.creator.data), int(src.creator.len))
	out.Version = brpbproto.MigrationVersion(int32(src.version))
	out.IngestedSstPaths = runtime.CopyStringSlice(unsafe.Pointer(&src.ingested_sst_paths))
	return out
}

func NewReprNoopGenerated(arena *runtime.Arena, src *brpbproto.Noop) *Noop {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Noop)(arena.AllocZero(uintptr(C.sizeof_backup_Noop)))
	IntoReprNoopGenerated(arena, ptr, src)
	return ptr
}

func IntoReprNoopGenerated(arena *runtime.Arena, dst *Noop, src *brpbproto.Noop) {
	if arena == nil || dst == nil || src == nil {
		return
	}
}

func FromReprNoopGenerated(src *Noop) *brpbproto.Noop {
	if src == nil {
		return nil
	}
	out := &brpbproto.Noop{}
	return out
}

func NewReprPitrDBMapGenerated(arena *runtime.Arena, src *brpbproto.PitrDBMap) *PitrDBMap {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*PitrDBMap)(arena.AllocZero(uintptr(C.sizeof_backup_PitrDBMap)))
	IntoReprPitrDBMapGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPitrDBMapGenerated(arena *runtime.Arena, dst *PitrDBMap, src *brpbproto.PitrDBMap) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetName()); length > 0 {
		dst.name.data = (*C.char)(data)
		dst.name.len = C.size_t(length)
	}
	if value := src.GetIdMap(); value != nil {
		dst.id_map = NewReprIDMapGenerated(arena, value)
	} else {
		dst.id_map = nil
	}
	if values := src.GetTables(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*PitrTableMap)(nil)))
		array := unsafe.Slice((**PitrTableMap)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprPitrTableMapGenerated(arena, value)
		}
		dst.tables.data = (**PitrTableMap)(ptr)
		dst.tables.len = C.size_t(len(values))
		dst.tables.cap = C.size_t(len(values))
	}
	dst.filtered_out = C.bool(src.GetFilteredOut())
}

func FromReprPitrDBMapGenerated(src *PitrDBMap) *brpbproto.PitrDBMap {
	if src == nil {
		return nil
	}
	out := &brpbproto.PitrDBMap{}
	out.Name = runtime.StringFrom(unsafe.Pointer(src.name.data), int(src.name.len))
	if src.id_map != nil {
		out.IdMap = FromReprIDMapGenerated(src.id_map)
	}
	if src.tables.data != nil && src.tables.len > 0 {
		length := int(src.tables.len)
		ptrs := unsafe.Slice((**PitrTableMap)(unsafe.Pointer(src.tables.data)), length)
		out.Tables = make([]*brpbproto.PitrTableMap, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Tables = append(out.Tables, FromReprPitrTableMapGenerated(ptr))
		}
	}
	out.FilteredOut = bool(src.filtered_out)
	return out
}

func NewReprPitrTableMapGenerated(arena *runtime.Arena, src *brpbproto.PitrTableMap) *PitrTableMap {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*PitrTableMap)(arena.AllocZero(uintptr(C.sizeof_backup_PitrTableMap)))
	IntoReprPitrTableMapGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPitrTableMapGenerated(arena *runtime.Arena, dst *PitrTableMap, src *brpbproto.PitrTableMap) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetName()); length > 0 {
		dst.name.data = (*C.char)(data)
		dst.name.len = C.size_t(length)
	}
	if value := src.GetIdMap(); value != nil {
		dst.id_map = NewReprIDMapGenerated(arena, value)
	} else {
		dst.id_map = nil
	}
	if values := src.GetPartitions(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*IDMap)(nil)))
		array := unsafe.Slice((**IDMap)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprIDMapGenerated(arena, value)
		}
		dst.partitions.data = (**IDMap)(ptr)
		dst.partitions.len = C.size_t(len(values))
		dst.partitions.cap = C.size_t(len(values))
	}
	dst.filtered_out = C.bool(src.GetFilteredOut())
}

func FromReprPitrTableMapGenerated(src *PitrTableMap) *brpbproto.PitrTableMap {
	if src == nil {
		return nil
	}
	out := &brpbproto.PitrTableMap{}
	out.Name = runtime.StringFrom(unsafe.Pointer(src.name.data), int(src.name.len))
	if src.id_map != nil {
		out.IdMap = FromReprIDMapGenerated(src.id_map)
	}
	if src.partitions.data != nil && src.partitions.len > 0 {
		length := int(src.partitions.len)
		ptrs := unsafe.Slice((**IDMap)(unsafe.Pointer(src.partitions.data)), length)
		out.Partitions = make([]*brpbproto.IDMap, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Partitions = append(out.Partitions, FromReprIDMapGenerated(ptr))
		}
	}
	out.FilteredOut = bool(src.filtered_out)
	return out
}

func NewReprPlacementPolicyGenerated(arena *runtime.Arena, src *brpbproto.PlacementPolicy) *PlacementPolicy {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*PlacementPolicy)(arena.AllocZero(uintptr(C.sizeof_backup_PlacementPolicy)))
	IntoReprPlacementPolicyGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPlacementPolicyGenerated(arena *runtime.Arena, dst *PlacementPolicy, src *brpbproto.PlacementPolicy) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetInfo()); length > 0 {
		dst.info.data = (*C.uint8_t)(data)
		dst.info.len = C.size_t(length)
	}
}

func FromReprPlacementPolicyGenerated(src *PlacementPolicy) *brpbproto.PlacementPolicy {
	if src == nil {
		return nil
	}
	out := &brpbproto.PlacementPolicy{}
	out.Info = runtime.BytesFrom(unsafe.Pointer(src.info.data), int(src.info.len))
	return out
}

func NewReprPrepareRequestGenerated(arena *runtime.Arena, src *brpbproto.PrepareRequest) *PrepareRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*PrepareRequest)(arena.AllocZero(uintptr(C.sizeof_backup_PrepareRequest)))
	IntoReprPrepareRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPrepareRequestGenerated(arena *runtime.Arena, dst *PrepareRequest, src *brpbproto.PrepareRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.save_to_storage = C.bool(src.GetSaveToStorage())
}

func FromReprPrepareRequestGenerated(src *PrepareRequest) *brpbproto.PrepareRequest {
	if src == nil {
		return nil
	}
	out := &brpbproto.PrepareRequest{}
	out.SaveToStorage = bool(src.save_to_storage)
	return out
}

func NewReprPrepareResponseGenerated(arena *runtime.Arena, src *brpbproto.PrepareResponse) *PrepareResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*PrepareResponse)(arena.AllocZero(uintptr(C.sizeof_backup_PrepareResponse)))
	IntoReprPrepareResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPrepareResponseGenerated(arena *runtime.Arena, dst *PrepareResponse, src *brpbproto.PrepareResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetError(); value != nil {
		dst.error = NewReprErrorGenerated(arena, value)
	} else {
		dst.error = nil
	}
	if data, length := arena.AllocString(src.GetUniqueId()); length > 0 {
		dst.unique_id.data = (*C.char)(data)
		dst.unique_id.len = C.size_t(length)
	}
	dst.collect_file_count = C.uint64_t(src.GetCollectFileCount())
	dst.collect_file_size = C.uint64_t(src.GetCollectFileSize())
}

func FromReprPrepareResponseGenerated(src *PrepareResponse) *brpbproto.PrepareResponse {
	if src == nil {
		return nil
	}
	out := &brpbproto.PrepareResponse{}
	if src.error != nil {
		out.Error = FromReprErrorGenerated(src.error)
	}
	out.UniqueId = runtime.StringFrom(unsafe.Pointer(src.unique_id.data), int(src.unique_id.len))
	out.CollectFileCount = uint64(src.collect_file_count)
	out.CollectFileSize = uint64(src.collect_file_size)
	return out
}

func NewReprPrepareSnapshotBackupRequestGenerated(arena *runtime.Arena, src *brpbproto.PrepareSnapshotBackupRequest) *PrepareSnapshotBackupRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*PrepareSnapshotBackupRequest)(arena.AllocZero(uintptr(C.sizeof_backup_PrepareSnapshotBackupRequest)))
	IntoReprPrepareSnapshotBackupRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPrepareSnapshotBackupRequestGenerated(arena *runtime.Arena, dst *PrepareSnapshotBackupRequest, src *brpbproto.PrepareSnapshotBackupRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.ty = C.int32_t(int32(src.GetTy()))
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
	dst.lease_in_seconds = C.uint64_t(src.GetLeaseInSeconds())
}

func FromReprPrepareSnapshotBackupRequestGenerated(src *PrepareSnapshotBackupRequest) *brpbproto.PrepareSnapshotBackupRequest {
	if src == nil {
		return nil
	}
	out := &brpbproto.PrepareSnapshotBackupRequest{}
	out.Ty = brpbproto.PrepareSnapshotBackupRequestType(int32(src.ty))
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
	out.LeaseInSeconds = uint64(src.lease_in_seconds)
	return out
}

func NewReprPrepareSnapshotBackupResponseGenerated(arena *runtime.Arena, src *brpbproto.PrepareSnapshotBackupResponse) *PrepareSnapshotBackupResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*PrepareSnapshotBackupResponse)(arena.AllocZero(uintptr(C.sizeof_backup_PrepareSnapshotBackupResponse)))
	IntoReprPrepareSnapshotBackupResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPrepareSnapshotBackupResponseGenerated(arena *runtime.Arena, dst *PrepareSnapshotBackupResponse, src *brpbproto.PrepareSnapshotBackupResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.ty = C.int32_t(int32(src.GetTy()))
	if value := src.GetRegion(); value != nil {
		dst.region = (*C.metapb_Region)(unsafe.Pointer(metapbffi.NewReprRegionGenerated(arena, value)))
	} else {
		dst.region = nil
	}
	if value := src.GetError(); value != nil {
		dst.error = (*C.errorpb_Error)(unsafe.Pointer(errorpbffi.NewReprErrorGenerated(arena, value)))
	} else {
		dst.error = nil
	}
	dst.last_lease_is_valid = C.bool(src.GetLastLeaseIsValid())
}

func FromReprPrepareSnapshotBackupResponseGenerated(src *PrepareSnapshotBackupResponse) *brpbproto.PrepareSnapshotBackupResponse {
	if src == nil {
		return nil
	}
	out := &brpbproto.PrepareSnapshotBackupResponse{}
	out.Ty = brpbproto.PrepareSnapshotBackupEventType(int32(src.ty))
	if src.region != nil {
		out.Region = metapbffi.FromReprRegionGenerated((*metapbffi.Region)(unsafe.Pointer(src.region)))
	}
	if src.error != nil {
		out.Error = errorpbffi.FromReprErrorGenerated((*errorpbffi.Error)(unsafe.Pointer(src.error)))
	}
	out.LastLeaseIsValid = bool(src.last_lease_is_valid)
	return out
}

func NewReprRawRangeGenerated(arena *runtime.Arena, src *brpbproto.RawRange) *RawRange {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RawRange)(arena.AllocZero(uintptr(C.sizeof_backup_RawRange)))
	IntoReprRawRangeGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRawRangeGenerated(arena *runtime.Arena, dst *RawRange, src *brpbproto.RawRange) {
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
	if data, length := arena.AllocString(src.GetCf()); length > 0 {
		dst.cf.data = (*C.char)(data)
		dst.cf.len = C.size_t(length)
	}
}

func FromReprRawRangeGenerated(src *RawRange) *brpbproto.RawRange {
	if src == nil {
		return nil
	}
	out := &brpbproto.RawRange{}
	out.StartKey = runtime.BytesFrom(unsafe.Pointer(src.start_key.data), int(src.start_key.len))
	out.EndKey = runtime.BytesFrom(unsafe.Pointer(src.end_key.data), int(src.end_key.len))
	out.Cf = runtime.StringFrom(unsafe.Pointer(src.cf.data), int(src.cf.len))
	return out
}

func NewReprRegionMetaHintGenerated(arena *runtime.Arena, src *brpbproto.RegionMetaHint) *RegionMetaHint {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RegionMetaHint)(arena.AllocZero(uintptr(C.sizeof_backup_RegionMetaHint)))
	IntoReprRegionMetaHintGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRegionMetaHintGenerated(arena *runtime.Arena, dst *RegionMetaHint, src *brpbproto.RegionMetaHint) {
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
	if value := src.GetRegionEpoch(); value != nil {
		dst.region_epoch = (*C.metapb_RegionEpoch)(unsafe.Pointer(metapbffi.NewReprRegionEpochGenerated(arena, value)))
	} else {
		dst.region_epoch = nil
	}
}

func FromReprRegionMetaHintGenerated(src *RegionMetaHint) *brpbproto.RegionMetaHint {
	if src == nil {
		return nil
	}
	out := &brpbproto.RegionMetaHint{}
	out.StartKey = runtime.BytesFrom(unsafe.Pointer(src.start_key.data), int(src.start_key.len))
	out.EndKey = runtime.BytesFrom(unsafe.Pointer(src.end_key.data), int(src.end_key.len))
	if src.region_epoch != nil {
		out.RegionEpoch = metapbffi.FromReprRegionEpochGenerated((*metapbffi.RegionEpoch)(unsafe.Pointer(src.region_epoch)))
	}
	return out
}

func NewReprRewrittenTableIDGenerated(arena *runtime.Arena, src *brpbproto.RewrittenTableID) *RewrittenTableID {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RewrittenTableID)(arena.AllocZero(uintptr(C.sizeof_backup_RewrittenTableID)))
	IntoReprRewrittenTableIDGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRewrittenTableIDGenerated(arena *runtime.Arena, dst *RewrittenTableID, src *brpbproto.RewrittenTableID) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.ancestor_upstream = C.int64_t(src.GetAncestorUpstream())
	dst.upstream = C.int64_t(src.GetUpstream())
}

func FromReprRewrittenTableIDGenerated(src *RewrittenTableID) *brpbproto.RewrittenTableID {
	if src == nil {
		return nil
	}
	out := &brpbproto.RewrittenTableID{}
	out.AncestorUpstream = int64(src.ancestor_upstream)
	out.Upstream = int64(src.upstream)
	return out
}

func NewReprS3Generated(arena *runtime.Arena, src *brpbproto.S3) *S3 {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*S3)(arena.AllocZero(uintptr(C.sizeof_backup_S3)))
	IntoReprS3Generated(arena, ptr, src)
	return ptr
}

func IntoReprS3Generated(arena *runtime.Arena, dst *S3, src *brpbproto.S3) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetEndpoint()); length > 0 {
		dst.endpoint.data = (*C.char)(data)
		dst.endpoint.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetRegion()); length > 0 {
		dst.region.data = (*C.char)(data)
		dst.region.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetBucket()); length > 0 {
		dst.bucket.data = (*C.char)(data)
		dst.bucket.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetPrefix()); length > 0 {
		dst.prefix.data = (*C.char)(data)
		dst.prefix.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetStorageClass()); length > 0 {
		dst.storage_class.data = (*C.char)(data)
		dst.storage_class.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetSse()); length > 0 {
		dst.sse.data = (*C.char)(data)
		dst.sse.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetAcl()); length > 0 {
		dst.acl.data = (*C.char)(data)
		dst.acl.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetAccessKey()); length > 0 {
		dst.access_key.data = (*C.char)(data)
		dst.access_key.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetSecretAccessKey()); length > 0 {
		dst.secret_access_key.data = (*C.char)(data)
		dst.secret_access_key.len = C.size_t(length)
	}
	dst.force_path_style = C.bool(src.GetForcePathStyle())
	if data, length := arena.AllocString(src.GetSseKmsKeyId()); length > 0 {
		dst.sse_kms_key_id.data = (*C.char)(data)
		dst.sse_kms_key_id.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetRoleArn()); length > 0 {
		dst.role_arn.data = (*C.char)(data)
		dst.role_arn.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetExternalId()); length > 0 {
		dst.external_id.data = (*C.char)(data)
		dst.external_id.len = C.size_t(length)
	}
	dst.object_lock_enabled = C.bool(src.GetObjectLockEnabled())
	if data, length := arena.AllocString(src.GetSessionToken()); length > 0 {
		dst.session_token.data = (*C.char)(data)
		dst.session_token.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetProvider()); length > 0 {
		dst.provider.data = (*C.char)(data)
		dst.provider.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetProfile()); length > 0 {
		dst.profile.data = (*C.char)(data)
		dst.profile.len = C.size_t(length)
	}
}

func FromReprS3Generated(src *S3) *brpbproto.S3 {
	if src == nil {
		return nil
	}
	out := &brpbproto.S3{}
	out.Endpoint = runtime.StringFrom(unsafe.Pointer(src.endpoint.data), int(src.endpoint.len))
	out.Region = runtime.StringFrom(unsafe.Pointer(src.region.data), int(src.region.len))
	out.Bucket = runtime.StringFrom(unsafe.Pointer(src.bucket.data), int(src.bucket.len))
	out.Prefix = runtime.StringFrom(unsafe.Pointer(src.prefix.data), int(src.prefix.len))
	out.StorageClass = runtime.StringFrom(unsafe.Pointer(src.storage_class.data), int(src.storage_class.len))
	out.Sse = runtime.StringFrom(unsafe.Pointer(src.sse.data), int(src.sse.len))
	out.Acl = runtime.StringFrom(unsafe.Pointer(src.acl.data), int(src.acl.len))
	out.AccessKey = runtime.StringFrom(unsafe.Pointer(src.access_key.data), int(src.access_key.len))
	out.SecretAccessKey = runtime.StringFrom(unsafe.Pointer(src.secret_access_key.data), int(src.secret_access_key.len))
	out.ForcePathStyle = bool(src.force_path_style)
	out.SseKmsKeyId = runtime.StringFrom(unsafe.Pointer(src.sse_kms_key_id.data), int(src.sse_kms_key_id.len))
	out.RoleArn = runtime.StringFrom(unsafe.Pointer(src.role_arn.data), int(src.role_arn.len))
	out.ExternalId = runtime.StringFrom(unsafe.Pointer(src.external_id.data), int(src.external_id.len))
	out.ObjectLockEnabled = bool(src.object_lock_enabled)
	out.SessionToken = runtime.StringFrom(unsafe.Pointer(src.session_token.data), int(src.session_token.len))
	out.Provider = runtime.StringFrom(unsafe.Pointer(src.provider.data), int(src.provider.len))
	out.Profile = runtime.StringFrom(unsafe.Pointer(src.profile.data), int(src.profile.len))
	return out
}

func NewReprSchemaGenerated(arena *runtime.Arena, src *brpbproto.Schema) *Schema {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Schema)(arena.AllocZero(uintptr(C.sizeof_backup_Schema)))
	IntoReprSchemaGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSchemaGenerated(arena *runtime.Arena, dst *Schema, src *brpbproto.Schema) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetDb()); length > 0 {
		dst.db.data = (*C.uint8_t)(data)
		dst.db.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetTable()); length > 0 {
		dst.table.data = (*C.uint8_t)(data)
		dst.table.len = C.size_t(length)
	}
	dst.crc64xor = C.uint64_t(src.GetCrc64Xor())
	dst.total_kvs = C.uint64_t(src.GetTotalKvs())
	dst.total_bytes = C.uint64_t(src.GetTotalBytes())
	dst.tiflash_replicas = C.uint32_t(src.GetTiflashReplicas())
	if data, length := arena.AllocBytes(src.GetStats()); length > 0 {
		dst.stats.data = (*C.uint8_t)(data)
		dst.stats.len = C.size_t(length)
	}
	if values := src.GetStatsIndex(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*StatsFileIndex)(nil)))
		array := unsafe.Slice((**StatsFileIndex)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprStatsFileIndexGenerated(arena, value)
		}
		dst.stats_index.data = (**StatsFileIndex)(ptr)
		dst.stats_index.len = C.size_t(len(values))
		dst.stats_index.cap = C.size_t(len(values))
	}
}

func FromReprSchemaGenerated(src *Schema) *brpbproto.Schema {
	if src == nil {
		return nil
	}
	out := &brpbproto.Schema{}
	out.Db = runtime.BytesFrom(unsafe.Pointer(src.db.data), int(src.db.len))
	out.Table = runtime.BytesFrom(unsafe.Pointer(src.table.data), int(src.table.len))
	out.Crc64Xor = uint64(src.crc64xor)
	out.TotalKvs = uint64(src.total_kvs)
	out.TotalBytes = uint64(src.total_bytes)
	out.TiflashReplicas = uint32(src.tiflash_replicas)
	out.Stats = runtime.BytesFrom(unsafe.Pointer(src.stats.data), int(src.stats.len))
	if src.stats_index.data != nil && src.stats_index.len > 0 {
		length := int(src.stats_index.len)
		ptrs := unsafe.Slice((**StatsFileIndex)(unsafe.Pointer(src.stats_index.data)), length)
		out.StatsIndex = make([]*brpbproto.StatsFileIndex, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.StatsIndex = append(out.StatsIndex, FromReprStatsFileIndexGenerated(ptr))
		}
	}
	return out
}

func NewReprSortedSubRangesGenerated(arena *runtime.Arena, src *brpbproto.SortedSubRanges) *SortedSubRanges {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SortedSubRanges)(arena.AllocZero(uintptr(C.sizeof_backup_SortedSubRanges)))
	IntoReprSortedSubRangesGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSortedSubRangesGenerated(arena *runtime.Arena, dst *SortedSubRanges, src *brpbproto.SortedSubRanges) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetSubRanges(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.kvrpcpb_KeyRange)(nil)))
		array := unsafe.Slice((**C.kvrpcpb_KeyRange)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.kvrpcpb_KeyRange)(unsafe.Pointer(kvrpcpbffi.NewReprKeyRangeGenerated(arena, value)))
		}
		dst.sub_ranges.data = (**C.kvrpcpb_KeyRange)(ptr)
		dst.sub_ranges.len = C.size_t(len(values))
		dst.sub_ranges.cap = C.size_t(len(values))
	}
}

func FromReprSortedSubRangesGenerated(src *SortedSubRanges) *brpbproto.SortedSubRanges {
	if src == nil {
		return nil
	}
	out := &brpbproto.SortedSubRanges{}
	if src.sub_ranges.data != nil && src.sub_ranges.len > 0 {
		length := int(src.sub_ranges.len)
		ptrs := unsafe.Slice((**C.kvrpcpb_KeyRange)(unsafe.Pointer(src.sub_ranges.data)), length)
		out.SubRanges = make([]*kvrpcpbproto.KeyRange, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.SubRanges = append(out.SubRanges, kvrpcpbffi.FromReprKeyRangeGenerated((*kvrpcpbffi.KeyRange)(unsafe.Pointer(ptr))))
		}
	}
	return out
}

func NewReprSpanGenerated(arena *runtime.Arena, src *brpbproto.Span) *Span {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Span)(arena.AllocZero(uintptr(C.sizeof_backup_Span)))
	IntoReprSpanGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSpanGenerated(arena *runtime.Arena, dst *Span, src *brpbproto.Span) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.offset = C.uint64_t(src.GetOffset())
	dst.length = C.uint64_t(src.GetLength())
}

func FromReprSpanGenerated(src *Span) *brpbproto.Span {
	if src == nil {
		return nil
	}
	out := &brpbproto.Span{}
	out.Offset = uint64(src.offset)
	out.Length = uint64(src.length)
	return out
}

func NewReprSpansOfFileGenerated(arena *runtime.Arena, src *brpbproto.SpansOfFile) *SpansOfFile {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SpansOfFile)(arena.AllocZero(uintptr(C.sizeof_backup_SpansOfFile)))
	IntoReprSpansOfFileGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSpansOfFileGenerated(arena *runtime.Arena, dst *SpansOfFile, src *brpbproto.SpansOfFile) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetPath()); length > 0 {
		dst.path.data = (*C.char)(data)
		dst.path.len = C.size_t(length)
	}
	if values := src.GetSpans(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*Span)(nil)))
		array := unsafe.Slice((**Span)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprSpanGenerated(arena, value)
		}
		dst.spans.data = (**Span)(ptr)
		dst.spans.len = C.size_t(len(values))
		dst.spans.cap = C.size_t(len(values))
	}
}

func FromReprSpansOfFileGenerated(src *SpansOfFile) *brpbproto.SpansOfFile {
	if src == nil {
		return nil
	}
	out := &brpbproto.SpansOfFile{}
	out.Path = runtime.StringFrom(unsafe.Pointer(src.path.data), int(src.path.len))
	if src.spans.data != nil && src.spans.len > 0 {
		length := int(src.spans.len)
		ptrs := unsafe.Slice((**Span)(unsafe.Pointer(src.spans.data)), length)
		out.Spans = make([]*brpbproto.Span, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Spans = append(out.Spans, FromReprSpanGenerated(ptr))
		}
	}
	return out
}

func NewReprStatsBlockGenerated(arena *runtime.Arena, src *brpbproto.StatsBlock) *StatsBlock {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*StatsBlock)(arena.AllocZero(uintptr(C.sizeof_backup_StatsBlock)))
	IntoReprStatsBlockGenerated(arena, ptr, src)
	return ptr
}

func IntoReprStatsBlockGenerated(arena *runtime.Arena, dst *StatsBlock, src *brpbproto.StatsBlock) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.physical_id = C.int64_t(src.GetPhysicalId())
	if data, length := arena.AllocBytes(src.GetJsonTable()); length > 0 {
		dst.json_table.data = (*C.uint8_t)(data)
		dst.json_table.len = C.size_t(length)
	}
}

func FromReprStatsBlockGenerated(src *StatsBlock) *brpbproto.StatsBlock {
	if src == nil {
		return nil
	}
	out := &brpbproto.StatsBlock{}
	out.PhysicalId = int64(src.physical_id)
	out.JsonTable = runtime.BytesFrom(unsafe.Pointer(src.json_table.data), int(src.json_table.len))
	return out
}

func NewReprStatsFileGenerated(arena *runtime.Arena, src *brpbproto.StatsFile) *StatsFile {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*StatsFile)(arena.AllocZero(uintptr(C.sizeof_backup_StatsFile)))
	IntoReprStatsFileGenerated(arena, ptr, src)
	return ptr
}

func IntoReprStatsFileGenerated(arena *runtime.Arena, dst *StatsFile, src *brpbproto.StatsFile) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetBlocks(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*StatsBlock)(nil)))
		array := unsafe.Slice((**StatsBlock)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprStatsBlockGenerated(arena, value)
		}
		dst.blocks.data = (**StatsBlock)(ptr)
		dst.blocks.len = C.size_t(len(values))
		dst.blocks.cap = C.size_t(len(values))
	}
}

func FromReprStatsFileGenerated(src *StatsFile) *brpbproto.StatsFile {
	if src == nil {
		return nil
	}
	out := &brpbproto.StatsFile{}
	if src.blocks.data != nil && src.blocks.len > 0 {
		length := int(src.blocks.len)
		ptrs := unsafe.Slice((**StatsBlock)(unsafe.Pointer(src.blocks.data)), length)
		out.Blocks = make([]*brpbproto.StatsBlock, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Blocks = append(out.Blocks, FromReprStatsBlockGenerated(ptr))
		}
	}
	return out
}

func NewReprStatsFileIndexGenerated(arena *runtime.Arena, src *brpbproto.StatsFileIndex) *StatsFileIndex {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*StatsFileIndex)(arena.AllocZero(uintptr(C.sizeof_backup_StatsFileIndex)))
	IntoReprStatsFileIndexGenerated(arena, ptr, src)
	return ptr
}

func IntoReprStatsFileIndexGenerated(arena *runtime.Arena, dst *StatsFileIndex, src *brpbproto.StatsFileIndex) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetName()); length > 0 {
		dst.name.data = (*C.char)(data)
		dst.name.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetSha256()); length > 0 {
		dst.sha256.data = (*C.uint8_t)(data)
		dst.sha256.len = C.size_t(length)
	}
	dst.size_enc = C.uint64_t(src.GetSizeEnc())
	dst.size_ori = C.uint64_t(src.GetSizeOri())
	if data, length := arena.AllocBytes(src.GetCipherIv()); length > 0 {
		dst.cipher_iv.data = (*C.uint8_t)(data)
		dst.cipher_iv.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetInlineData()); length > 0 {
		dst.inline_data.data = (*C.uint8_t)(data)
		dst.inline_data.len = C.size_t(length)
	}
}

func FromReprStatsFileIndexGenerated(src *StatsFileIndex) *brpbproto.StatsFileIndex {
	if src == nil {
		return nil
	}
	out := &brpbproto.StatsFileIndex{}
	out.Name = runtime.StringFrom(unsafe.Pointer(src.name.data), int(src.name.len))
	out.Sha256 = runtime.BytesFrom(unsafe.Pointer(src.sha256.data), int(src.sha256.len))
	out.SizeEnc = uint64(src.size_enc)
	out.SizeOri = uint64(src.size_ori)
	out.CipherIv = runtime.BytesFrom(unsafe.Pointer(src.cipher_iv.data), int(src.cipher_iv.len))
	out.InlineData = runtime.BytesFrom(unsafe.Pointer(src.inline_data.data), int(src.inline_data.len))
	return out
}

func NewReprStorageBackendGenerated(arena *runtime.Arena, src *brpbproto.StorageBackend) *StorageBackend {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*StorageBackend)(arena.AllocZero(uintptr(C.sizeof_backup_StorageBackend)))
	IntoReprStorageBackendGenerated(arena, ptr, src)
	return ptr
}

func IntoReprStorageBackendGenerated(arena *runtime.Arena, dst *StorageBackend, src *brpbproto.StorageBackend) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.backend_case = 0
	switch value := src.GetBackend().(type) {
	case *brpbproto.StorageBackend_Noop:
		dst.backend_case = C.int32_t(1)
		if value.Noop != nil {
			dst.noop = NewReprNoopGenerated(arena, value.Noop)
		} else {
			dst.noop = nil
		}
	case *brpbproto.StorageBackend_Local:
		dst.backend_case = C.int32_t(2)
		if value.Local != nil {
			dst.local = NewReprLocalGenerated(arena, value.Local)
		} else {
			dst.local = nil
		}
	case *brpbproto.StorageBackend_S3:
		dst.backend_case = C.int32_t(3)
		if value.S3 != nil {
			dst.s3 = NewReprS3Generated(arena, value.S3)
		} else {
			dst.s3 = nil
		}
	case *brpbproto.StorageBackend_Gcs:
		dst.backend_case = C.int32_t(4)
		if value.Gcs != nil {
			dst.gcs = NewReprGCSGenerated(arena, value.Gcs)
		} else {
			dst.gcs = nil
		}
	case *brpbproto.StorageBackend_CloudDynamic:
		dst.backend_case = C.int32_t(5)
		if value.CloudDynamic != nil {
			dst.cloud_dynamic = NewReprCloudDynamicGenerated(arena, value.CloudDynamic)
		} else {
			dst.cloud_dynamic = nil
		}
	case *brpbproto.StorageBackend_Hdfs:
		dst.backend_case = C.int32_t(6)
		if value.Hdfs != nil {
			dst.hdfs = NewReprHDFSGenerated(arena, value.Hdfs)
		} else {
			dst.hdfs = nil
		}
	case *brpbproto.StorageBackend_AzureBlobStorage:
		dst.backend_case = C.int32_t(7)
		if value.AzureBlobStorage != nil {
			dst.azure_blob_storage = NewReprAzureBlobStorageGenerated(arena, value.AzureBlobStorage)
		} else {
			dst.azure_blob_storage = nil
		}
	default:
		dst.backend_case = 0
	}
}

func FromReprStorageBackendGenerated(src *StorageBackend) *brpbproto.StorageBackend {
	if src == nil {
		return nil
	}
	out := &brpbproto.StorageBackend{}
	switch int32(src.backend_case) {
	case 1:
		out.Backend = &brpbproto.StorageBackend_Noop{
			Noop: FromReprNoopGenerated(src.noop),
		}
	case 2:
		out.Backend = &brpbproto.StorageBackend_Local{
			Local: FromReprLocalGenerated(src.local),
		}
	case 3:
		out.Backend = &brpbproto.StorageBackend_S3{
			S3: FromReprS3Generated(src.s3),
		}
	case 4:
		out.Backend = &brpbproto.StorageBackend_Gcs{
			Gcs: FromReprGCSGenerated(src.gcs),
		}
	case 5:
		out.Backend = &brpbproto.StorageBackend_CloudDynamic{
			CloudDynamic: FromReprCloudDynamicGenerated(src.cloud_dynamic),
		}
	case 6:
		out.Backend = &brpbproto.StorageBackend_Hdfs{
			Hdfs: FromReprHDFSGenerated(src.hdfs),
		}
	case 7:
		out.Backend = &brpbproto.StorageBackend_AzureBlobStorage{
			AzureBlobStorage: FromReprAzureBlobStorageGenerated(src.azure_blob_storage),
		}
	}
	return out
}

func NewReprStreamBackupErrorGenerated(arena *runtime.Arena, src *brpbproto.StreamBackupError) *StreamBackupError {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*StreamBackupError)(arena.AllocZero(uintptr(C.sizeof_backup_StreamBackupError)))
	IntoReprStreamBackupErrorGenerated(arena, ptr, src)
	return ptr
}

func IntoReprStreamBackupErrorGenerated(arena *runtime.Arena, dst *StreamBackupError, src *brpbproto.StreamBackupError) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.happen_at = C.uint64_t(src.GetHappenAt())
	if data, length := arena.AllocString(src.GetErrorCode()); length > 0 {
		dst.error_code.data = (*C.char)(data)
		dst.error_code.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetErrorMessage()); length > 0 {
		dst.error_message.data = (*C.char)(data)
		dst.error_message.len = C.size_t(length)
	}
	dst.store_id = C.uint64_t(src.GetStoreId())
}

func FromReprStreamBackupErrorGenerated(src *StreamBackupError) *brpbproto.StreamBackupError {
	if src == nil {
		return nil
	}
	out := &brpbproto.StreamBackupError{}
	out.HappenAt = uint64(src.happen_at)
	out.ErrorCode = runtime.StringFrom(unsafe.Pointer(src.error_code.data), int(src.error_code.len))
	out.ErrorMessage = runtime.StringFrom(unsafe.Pointer(src.error_message.data), int(src.error_message.len))
	out.StoreId = uint64(src.store_id)
	return out
}

func NewReprStreamBackupTaskInfoGenerated(arena *runtime.Arena, src *brpbproto.StreamBackupTaskInfo) *StreamBackupTaskInfo {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*StreamBackupTaskInfo)(arena.AllocZero(uintptr(C.sizeof_backup_StreamBackupTaskInfo)))
	IntoReprStreamBackupTaskInfoGenerated(arena, ptr, src)
	return ptr
}

func IntoReprStreamBackupTaskInfoGenerated(arena *runtime.Arena, dst *StreamBackupTaskInfo, src *brpbproto.StreamBackupTaskInfo) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetStorage(); value != nil {
		dst.storage = NewReprStorageBackendGenerated(arena, value)
	} else {
		dst.storage = nil
	}
	dst.start_ts = C.uint64_t(src.GetStartTs())
	dst.end_ts = C.uint64_t(src.GetEndTs())
	if data, length := arena.AllocString(src.GetName()); length > 0 {
		dst.name.data = (*C.char)(data)
		dst.name.len = C.size_t(length)
	}
	runtime.SetStringSlice(arena, unsafe.Pointer(&dst.table_filter), src.GetTableFilter())
	dst.compression_type = C.int32_t(int32(src.GetCompressionType()))
	if value := src.GetSecurityConfig(); value != nil {
		dst.security_config = NewReprStreamBackupTaskSecurityConfigGenerated(arena, value)
	} else {
		dst.security_config = nil
	}
}

func FromReprStreamBackupTaskInfoGenerated(src *StreamBackupTaskInfo) *brpbproto.StreamBackupTaskInfo {
	if src == nil {
		return nil
	}
	out := &brpbproto.StreamBackupTaskInfo{}
	if src.storage != nil {
		out.Storage = FromReprStorageBackendGenerated(src.storage)
	}
	out.StartTs = uint64(src.start_ts)
	out.EndTs = uint64(src.end_ts)
	out.Name = runtime.StringFrom(unsafe.Pointer(src.name.data), int(src.name.len))
	out.TableFilter = runtime.CopyStringSlice(unsafe.Pointer(&src.table_filter))
	out.CompressionType = brpbproto.CompressionType(int32(src.compression_type))
	if src.security_config != nil {
		out.SecurityConfig = FromReprStreamBackupTaskSecurityConfigGenerated(src.security_config)
	}
	return out
}

func NewReprStreamBackupTaskSecurityConfigGenerated(arena *runtime.Arena, src *brpbproto.StreamBackupTaskSecurityConfig) *StreamBackupTaskSecurityConfig {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*StreamBackupTaskSecurityConfig)(arena.AllocZero(uintptr(C.sizeof_backup_StreamBackupTaskSecurityConfig)))
	IntoReprStreamBackupTaskSecurityConfigGenerated(arena, ptr, src)
	return ptr
}

func IntoReprStreamBackupTaskSecurityConfigGenerated(arena *runtime.Arena, dst *StreamBackupTaskSecurityConfig, src *brpbproto.StreamBackupTaskSecurityConfig) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.encryption_case = 0
	switch value := src.GetEncryption().(type) {
	case *brpbproto.StreamBackupTaskSecurityConfig_PlaintextDataKey:
		dst.encryption_case = C.int32_t(1)
		if value.PlaintextDataKey != nil {
			dst.plaintext_data_key = NewReprCipherInfoGenerated(arena, value.PlaintextDataKey)
		} else {
			dst.plaintext_data_key = nil
		}
	case *brpbproto.StreamBackupTaskSecurityConfig_MasterKeyConfig:
		dst.encryption_case = C.int32_t(2)
		if value.MasterKeyConfig != nil {
			dst.master_key_config = NewReprMasterKeyConfigGenerated(arena, value.MasterKeyConfig)
		} else {
			dst.master_key_config = nil
		}
	default:
		dst.encryption_case = 0
	}
}

func FromReprStreamBackupTaskSecurityConfigGenerated(src *StreamBackupTaskSecurityConfig) *brpbproto.StreamBackupTaskSecurityConfig {
	if src == nil {
		return nil
	}
	out := &brpbproto.StreamBackupTaskSecurityConfig{}
	switch int32(src.encryption_case) {
	case 1:
		out.Encryption = &brpbproto.StreamBackupTaskSecurityConfig_PlaintextDataKey{
			PlaintextDataKey: FromReprCipherInfoGenerated(src.plaintext_data_key),
		}
	case 2:
		out.Encryption = &brpbproto.StreamBackupTaskSecurityConfig_MasterKeyConfig{
			MasterKeyConfig: FromReprMasterKeyConfigGenerated(src.master_key_config),
		}
	}
	return out
}

func NewReprTableMetaGenerated(arena *runtime.Arena, src *brpbproto.TableMeta) *TableMeta {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TableMeta)(arena.AllocZero(uintptr(C.sizeof_backup_TableMeta)))
	IntoReprTableMetaGenerated(arena, ptr, src)
	return ptr
}

func IntoReprTableMetaGenerated(arena *runtime.Arena, dst *TableMeta, src *brpbproto.TableMeta) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.physical_id = C.int64_t(src.GetPhysicalId())
	dst.crc64xor = C.uint64_t(src.GetCrc64Xor())
	dst.total_kvs = C.uint64_t(src.GetTotalKvs())
	dst.total_bytes = C.uint64_t(src.GetTotalBytes())
}

func FromReprTableMetaGenerated(src *TableMeta) *brpbproto.TableMeta {
	if src == nil {
		return nil
	}
	out := &brpbproto.TableMeta{}
	out.PhysicalId = int64(src.physical_id)
	out.Crc64Xor = uint64(src.crc64xor)
	out.TotalKvs = uint64(src.total_kvs)
	out.TotalBytes = uint64(src.total_bytes)
	return out
}
