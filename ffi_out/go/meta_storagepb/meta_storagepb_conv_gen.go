//go:build kvffi_gen
// +build kvffi_gen

package meta_storagepb

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"
	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
	meta_storagepbproto "github.com/pingcap/kvproto/pkg/meta_storagepb"
)

func NewReprDeleteRequestGenerated(arena *runtime.Arena, src *meta_storagepbproto.DeleteRequest) *DeleteRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DeleteRequest)(arena.AllocZero(uintptr(C.sizeof_meta_storagepb_DeleteRequest)))
	IntoReprDeleteRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDeleteRequestGenerated(arena *runtime.Arena, dst *DeleteRequest, src *meta_storagepbproto.DeleteRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if data, length := arena.AllocBytes(src.GetKey()); length > 0 {
		dst.key.data = (*C.uint8_t)(data)
		dst.key.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetRangeEnd()); length > 0 {
		dst.range_end.data = (*C.uint8_t)(data)
		dst.range_end.len = C.size_t(length)
	}
	dst.prev_kv = C.bool(src.GetPrevKv())
}

func FromReprDeleteRequestGenerated(src *DeleteRequest) *meta_storagepbproto.DeleteRequest {
	if src == nil {
		return nil
	}
	out := &meta_storagepbproto.DeleteRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.Key = runtime.BytesFrom(unsafe.Pointer(src.key.data), int(src.key.len))
	out.RangeEnd = runtime.BytesFrom(unsafe.Pointer(src.range_end.data), int(src.range_end.len))
	out.PrevKv = bool(src.prev_kv)
	return out
}

func NewReprDeleteResponseGenerated(arena *runtime.Arena, src *meta_storagepbproto.DeleteResponse) *DeleteResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DeleteResponse)(arena.AllocZero(uintptr(C.sizeof_meta_storagepb_DeleteResponse)))
	IntoReprDeleteResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDeleteResponseGenerated(arena *runtime.Arena, dst *DeleteResponse, src *meta_storagepbproto.DeleteResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.deleted = C.int64_t(src.GetDeleted())
	if values := src.GetPrevKvs(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*KeyValue)(nil)))
		array := unsafe.Slice((**KeyValue)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprKeyValueGenerated(arena, value)
		}
		dst.prev_kvs.data = (**KeyValue)(ptr)
		dst.prev_kvs.len = C.size_t(len(values))
		dst.prev_kvs.cap = C.size_t(len(values))
	}
}

func FromReprDeleteResponseGenerated(src *DeleteResponse) *meta_storagepbproto.DeleteResponse {
	if src == nil {
		return nil
	}
	out := &meta_storagepbproto.DeleteResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	out.Deleted = int64(src.deleted)
	if src.prev_kvs.data != nil && src.prev_kvs.len > 0 {
		length := int(src.prev_kvs.len)
		ptrs := unsafe.Slice((**KeyValue)(unsafe.Pointer(src.prev_kvs.data)), length)
		out.PrevKvs = make([]*meta_storagepbproto.KeyValue, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.PrevKvs = append(out.PrevKvs, FromReprKeyValueGenerated(ptr))
		}
	}
	return out
}

func NewReprErrorGenerated(arena *runtime.Arena, src *meta_storagepbproto.Error) *Error {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Error)(arena.AllocZero(uintptr(C.sizeof_meta_storagepb_Error)))
	IntoReprErrorGenerated(arena, ptr, src)
	return ptr
}

func IntoReprErrorGenerated(arena *runtime.Arena, dst *Error, src *meta_storagepbproto.Error) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.type_field = C.int32_t(int32(src.GetType()))
	if data, length := arena.AllocString(src.GetMessage()); length > 0 {
		dst.message.data = (*C.char)(data)
		dst.message.len = C.size_t(length)
	}
}

func FromReprErrorGenerated(src *Error) *meta_storagepbproto.Error {
	if src == nil {
		return nil
	}
	out := &meta_storagepbproto.Error{}
	out.Type = meta_storagepbproto.ErrorType(int32(src.type_field))
	out.Message = runtime.StringFrom(unsafe.Pointer(src.message.data), int(src.message.len))
	return out
}

func NewReprEventGenerated(arena *runtime.Arena, src *meta_storagepbproto.Event) *Event {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Event)(arena.AllocZero(uintptr(C.sizeof_meta_storagepb_Event)))
	IntoReprEventGenerated(arena, ptr, src)
	return ptr
}

func IntoReprEventGenerated(arena *runtime.Arena, dst *Event, src *meta_storagepbproto.Event) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.type_field = C.int32_t(int32(src.GetType()))
	if value := src.GetKv(); value != nil {
		dst.kv = NewReprKeyValueGenerated(arena, value)
	} else {
		dst.kv = nil
	}
	if value := src.GetPrevKv(); value != nil {
		dst.prev_kv = NewReprKeyValueGenerated(arena, value)
	} else {
		dst.prev_kv = nil
	}
}

func FromReprEventGenerated(src *Event) *meta_storagepbproto.Event {
	if src == nil {
		return nil
	}
	out := &meta_storagepbproto.Event{}
	out.Type = meta_storagepbproto.Event_EventType(int32(src.type_field))
	if src.kv != nil {
		out.Kv = FromReprKeyValueGenerated(src.kv)
	}
	if src.prev_kv != nil {
		out.PrevKv = FromReprKeyValueGenerated(src.prev_kv)
	}
	return out
}

func NewReprGetRequestGenerated(arena *runtime.Arena, src *meta_storagepbproto.GetRequest) *GetRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetRequest)(arena.AllocZero(uintptr(C.sizeof_meta_storagepb_GetRequest)))
	IntoReprGetRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetRequestGenerated(arena *runtime.Arena, dst *GetRequest, src *meta_storagepbproto.GetRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if data, length := arena.AllocBytes(src.GetKey()); length > 0 {
		dst.key.data = (*C.uint8_t)(data)
		dst.key.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetRangeEnd()); length > 0 {
		dst.range_end.data = (*C.uint8_t)(data)
		dst.range_end.len = C.size_t(length)
	}
	dst.limit = C.int64_t(src.GetLimit())
	dst.revision = C.int64_t(src.GetRevision())
}

func FromReprGetRequestGenerated(src *GetRequest) *meta_storagepbproto.GetRequest {
	if src == nil {
		return nil
	}
	out := &meta_storagepbproto.GetRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.Key = runtime.BytesFrom(unsafe.Pointer(src.key.data), int(src.key.len))
	out.RangeEnd = runtime.BytesFrom(unsafe.Pointer(src.range_end.data), int(src.range_end.len))
	out.Limit = int64(src.limit)
	out.Revision = int64(src.revision)
	return out
}

func NewReprGetResponseGenerated(arena *runtime.Arena, src *meta_storagepbproto.GetResponse) *GetResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetResponse)(arena.AllocZero(uintptr(C.sizeof_meta_storagepb_GetResponse)))
	IntoReprGetResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetResponseGenerated(arena *runtime.Arena, dst *GetResponse, src *meta_storagepbproto.GetResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if values := src.GetKvs(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*KeyValue)(nil)))
		array := unsafe.Slice((**KeyValue)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprKeyValueGenerated(arena, value)
		}
		dst.kvs.data = (**KeyValue)(ptr)
		dst.kvs.len = C.size_t(len(values))
		dst.kvs.cap = C.size_t(len(values))
	}
	dst.more = C.bool(src.GetMore())
	dst.count = C.int64_t(src.GetCount())
}

func FromReprGetResponseGenerated(src *GetResponse) *meta_storagepbproto.GetResponse {
	if src == nil {
		return nil
	}
	out := &meta_storagepbproto.GetResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.kvs.data != nil && src.kvs.len > 0 {
		length := int(src.kvs.len)
		ptrs := unsafe.Slice((**KeyValue)(unsafe.Pointer(src.kvs.data)), length)
		out.Kvs = make([]*meta_storagepbproto.KeyValue, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Kvs = append(out.Kvs, FromReprKeyValueGenerated(ptr))
		}
	}
	out.More = bool(src.more)
	out.Count = int64(src.count)
	return out
}

func NewReprKeyValueGenerated(arena *runtime.Arena, src *meta_storagepbproto.KeyValue) *KeyValue {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*KeyValue)(arena.AllocZero(uintptr(C.sizeof_meta_storagepb_KeyValue)))
	IntoReprKeyValueGenerated(arena, ptr, src)
	return ptr
}

func IntoReprKeyValueGenerated(arena *runtime.Arena, dst *KeyValue, src *meta_storagepbproto.KeyValue) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetKey()); length > 0 {
		dst.key.data = (*C.uint8_t)(data)
		dst.key.len = C.size_t(length)
	}
	dst.create_revision = C.int64_t(src.GetCreateRevision())
	dst.mod_revision = C.int64_t(src.GetModRevision())
	dst.version = C.int64_t(src.GetVersion())
	if data, length := arena.AllocBytes(src.GetValue()); length > 0 {
		dst.value.data = (*C.uint8_t)(data)
		dst.value.len = C.size_t(length)
	}
	dst.lease = C.int64_t(src.GetLease())
}

func FromReprKeyValueGenerated(src *KeyValue) *meta_storagepbproto.KeyValue {
	if src == nil {
		return nil
	}
	out := &meta_storagepbproto.KeyValue{}
	out.Key = runtime.BytesFrom(unsafe.Pointer(src.key.data), int(src.key.len))
	out.CreateRevision = int64(src.create_revision)
	out.ModRevision = int64(src.mod_revision)
	out.Version = int64(src.version)
	out.Value = runtime.BytesFrom(unsafe.Pointer(src.value.data), int(src.value.len))
	out.Lease = int64(src.lease)
	return out
}

func NewReprPutRequestGenerated(arena *runtime.Arena, src *meta_storagepbproto.PutRequest) *PutRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*PutRequest)(arena.AllocZero(uintptr(C.sizeof_meta_storagepb_PutRequest)))
	IntoReprPutRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPutRequestGenerated(arena *runtime.Arena, dst *PutRequest, src *meta_storagepbproto.PutRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if data, length := arena.AllocBytes(src.GetKey()); length > 0 {
		dst.key.data = (*C.uint8_t)(data)
		dst.key.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetValue()); length > 0 {
		dst.value.data = (*C.uint8_t)(data)
		dst.value.len = C.size_t(length)
	}
	dst.lease = C.int64_t(src.GetLease())
	dst.prev_kv = C.bool(src.GetPrevKv())
}

func FromReprPutRequestGenerated(src *PutRequest) *meta_storagepbproto.PutRequest {
	if src == nil {
		return nil
	}
	out := &meta_storagepbproto.PutRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.Key = runtime.BytesFrom(unsafe.Pointer(src.key.data), int(src.key.len))
	out.Value = runtime.BytesFrom(unsafe.Pointer(src.value.data), int(src.value.len))
	out.Lease = int64(src.lease)
	out.PrevKv = bool(src.prev_kv)
	return out
}

func NewReprPutResponseGenerated(arena *runtime.Arena, src *meta_storagepbproto.PutResponse) *PutResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*PutResponse)(arena.AllocZero(uintptr(C.sizeof_meta_storagepb_PutResponse)))
	IntoReprPutResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprPutResponseGenerated(arena *runtime.Arena, dst *PutResponse, src *meta_storagepbproto.PutResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetPrevKv(); value != nil {
		dst.prev_kv = NewReprKeyValueGenerated(arena, value)
	} else {
		dst.prev_kv = nil
	}
}

func FromReprPutResponseGenerated(src *PutResponse) *meta_storagepbproto.PutResponse {
	if src == nil {
		return nil
	}
	out := &meta_storagepbproto.PutResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.prev_kv != nil {
		out.PrevKv = FromReprKeyValueGenerated(src.prev_kv)
	}
	return out
}

func NewReprRequestHeaderGenerated(arena *runtime.Arena, src *meta_storagepbproto.RequestHeader) *RequestHeader {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RequestHeader)(arena.AllocZero(uintptr(C.sizeof_meta_storagepb_RequestHeader)))
	IntoReprRequestHeaderGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRequestHeaderGenerated(arena *runtime.Arena, dst *RequestHeader, src *meta_storagepbproto.RequestHeader) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.cluster_id = C.uint64_t(src.GetClusterId())
	if data, length := arena.AllocString(src.GetSource()); length > 0 {
		dst.source.data = (*C.char)(data)
		dst.source.len = C.size_t(length)
	}
}

func FromReprRequestHeaderGenerated(src *RequestHeader) *meta_storagepbproto.RequestHeader {
	if src == nil {
		return nil
	}
	out := &meta_storagepbproto.RequestHeader{}
	out.ClusterId = uint64(src.cluster_id)
	out.Source = runtime.StringFrom(unsafe.Pointer(src.source.data), int(src.source.len))
	return out
}

func NewReprResponseHeaderGenerated(arena *runtime.Arena, src *meta_storagepbproto.ResponseHeader) *ResponseHeader {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ResponseHeader)(arena.AllocZero(uintptr(C.sizeof_meta_storagepb_ResponseHeader)))
	IntoReprResponseHeaderGenerated(arena, ptr, src)
	return ptr
}

func IntoReprResponseHeaderGenerated(arena *runtime.Arena, dst *ResponseHeader, src *meta_storagepbproto.ResponseHeader) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.cluster_id = C.uint64_t(src.GetClusterId())
	if value := src.GetError(); value != nil {
		dst.error = NewReprErrorGenerated(arena, value)
	} else {
		dst.error = nil
	}
	dst.revision = C.int64_t(src.GetRevision())
}

func FromReprResponseHeaderGenerated(src *ResponseHeader) *meta_storagepbproto.ResponseHeader {
	if src == nil {
		return nil
	}
	out := &meta_storagepbproto.ResponseHeader{}
	out.ClusterId = uint64(src.cluster_id)
	if src.error != nil {
		out.Error = FromReprErrorGenerated(src.error)
	}
	out.Revision = int64(src.revision)
	return out
}

func NewReprWatchRequestGenerated(arena *runtime.Arena, src *meta_storagepbproto.WatchRequest) *WatchRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*WatchRequest)(arena.AllocZero(uintptr(C.sizeof_meta_storagepb_WatchRequest)))
	IntoReprWatchRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprWatchRequestGenerated(arena *runtime.Arena, dst *WatchRequest, src *meta_storagepbproto.WatchRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprRequestHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if data, length := arena.AllocBytes(src.GetKey()); length > 0 {
		dst.key.data = (*C.uint8_t)(data)
		dst.key.len = C.size_t(length)
	}
	if data, length := arena.AllocBytes(src.GetRangeEnd()); length > 0 {
		dst.range_end.data = (*C.uint8_t)(data)
		dst.range_end.len = C.size_t(length)
	}
	dst.start_revision = C.int64_t(src.GetStartRevision())
	dst.prev_kv = C.bool(src.GetPrevKv())
}

func FromReprWatchRequestGenerated(src *WatchRequest) *meta_storagepbproto.WatchRequest {
	if src == nil {
		return nil
	}
	out := &meta_storagepbproto.WatchRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.Key = runtime.BytesFrom(unsafe.Pointer(src.key.data), int(src.key.len))
	out.RangeEnd = runtime.BytesFrom(unsafe.Pointer(src.range_end.data), int(src.range_end.len))
	out.StartRevision = int64(src.start_revision)
	out.PrevKv = bool(src.prev_kv)
	return out
}

func NewReprWatchResponseGenerated(arena *runtime.Arena, src *meta_storagepbproto.WatchResponse) *WatchResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*WatchResponse)(arena.AllocZero(uintptr(C.sizeof_meta_storagepb_WatchResponse)))
	IntoReprWatchResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprWatchResponseGenerated(arena *runtime.Arena, dst *WatchResponse, src *meta_storagepbproto.WatchResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	dst.compact_revision = C.int64_t(src.GetCompactRevision())
	if values := src.GetEvents(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*Event)(nil)))
		array := unsafe.Slice((**Event)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprEventGenerated(arena, value)
		}
		dst.events.data = (**Event)(ptr)
		dst.events.len = C.size_t(len(values))
		dst.events.cap = C.size_t(len(values))
	}
}

func FromReprWatchResponseGenerated(src *WatchResponse) *meta_storagepbproto.WatchResponse {
	if src == nil {
		return nil
	}
	out := &meta_storagepbproto.WatchResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	out.CompactRevision = int64(src.compact_revision)
	if src.events.data != nil && src.events.len > 0 {
		length := int(src.events.len)
		ptrs := unsafe.Slice((**Event)(unsafe.Pointer(src.events.data)), length)
		out.Events = make([]*meta_storagepbproto.Event, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Events = append(out.Events, FromReprEventGenerated(ptr))
		}
	}
	return out
}
