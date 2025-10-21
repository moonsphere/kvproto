//go:build kvffi_gen
// +build kvffi_gen

package tsopb

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"
	pdpbffi "github.com/pingcap/kvproto/ffi_out/go/pdpb"
	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
	tsopbproto "github.com/pingcap/kvproto/pkg/tsopb"
)

func NewReprErrorGenerated(arena *runtime.Arena, src *tsopbproto.Error) *Error {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Error)(arena.AllocZero(uintptr(C.sizeof_tsopb_Error)))
	IntoReprErrorGenerated(arena, ptr, src)
	return ptr
}

func IntoReprErrorGenerated(arena *runtime.Arena, dst *Error, src *tsopbproto.Error) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.type_field = C.int32_t(int32(src.GetType()))
	if data, length := arena.AllocString(src.GetMessage()); length > 0 {
		dst.message.data = (*C.char)(data)
		dst.message.len = C.size_t(length)
	}
}

func FromReprErrorGenerated(src *Error) *tsopbproto.Error {
	if src == nil {
		return nil
	}
	out := &tsopbproto.Error{}
	out.Type = tsopbproto.ErrorType(int32(src.type_field))
	out.Message = runtime.StringFrom(unsafe.Pointer(src.message.data), int(src.message.len))
	return out
}

func NewReprFindGroupByKeyspaceIDRequestGenerated(arena *runtime.Arena, src *tsopbproto.FindGroupByKeyspaceIDRequest) *FindGroupByKeyspaceIDRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*FindGroupByKeyspaceIDRequest)(arena.AllocZero(uintptr(C.sizeof_tsopb_FindGroupByKeyspaceIDRequest)))
	IntoReprFindGroupByKeyspaceIDRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprFindGroupByKeyspaceIDRequestGenerated(arena *runtime.Arena, dst *FindGroupByKeyspaceIDRequest, src *tsopbproto.FindGroupByKeyspaceIDRequest) {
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

func FromReprFindGroupByKeyspaceIDRequestGenerated(src *FindGroupByKeyspaceIDRequest) *tsopbproto.FindGroupByKeyspaceIDRequest {
	if src == nil {
		return nil
	}
	out := &tsopbproto.FindGroupByKeyspaceIDRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.KeyspaceId = uint32(src.keyspace_id)
	return out
}

func NewReprFindGroupByKeyspaceIDResponseGenerated(arena *runtime.Arena, src *tsopbproto.FindGroupByKeyspaceIDResponse) *FindGroupByKeyspaceIDResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*FindGroupByKeyspaceIDResponse)(arena.AllocZero(uintptr(C.sizeof_tsopb_FindGroupByKeyspaceIDResponse)))
	IntoReprFindGroupByKeyspaceIDResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprFindGroupByKeyspaceIDResponseGenerated(arena *runtime.Arena, dst *FindGroupByKeyspaceIDResponse, src *tsopbproto.FindGroupByKeyspaceIDResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetKeyspaceGroup(); value != nil {
		dst.keyspace_group = NewReprKeyspaceGroupGenerated(arena, value)
	} else {
		dst.keyspace_group = nil
	}
}

func FromReprFindGroupByKeyspaceIDResponseGenerated(src *FindGroupByKeyspaceIDResponse) *tsopbproto.FindGroupByKeyspaceIDResponse {
	if src == nil {
		return nil
	}
	out := &tsopbproto.FindGroupByKeyspaceIDResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.keyspace_group != nil {
		out.KeyspaceGroup = FromReprKeyspaceGroupGenerated(src.keyspace_group)
	}
	return out
}

func NewReprGetMinTSRequestGenerated(arena *runtime.Arena, src *tsopbproto.GetMinTSRequest) *GetMinTSRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetMinTSRequest)(arena.AllocZero(uintptr(C.sizeof_tsopb_GetMinTSRequest)))
	IntoReprGetMinTSRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetMinTSRequestGenerated(arena *runtime.Arena, dst *GetMinTSRequest, src *tsopbproto.GetMinTSRequest) {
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

func FromReprGetMinTSRequestGenerated(src *GetMinTSRequest) *tsopbproto.GetMinTSRequest {
	if src == nil {
		return nil
	}
	out := &tsopbproto.GetMinTSRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.DcLocation = runtime.StringFrom(unsafe.Pointer(src.dc_location.data), int(src.dc_location.len))
	return out
}

func NewReprGetMinTSResponseGenerated(arena *runtime.Arena, src *tsopbproto.GetMinTSResponse) *GetMinTSResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetMinTSResponse)(arena.AllocZero(uintptr(C.sizeof_tsopb_GetMinTSResponse)))
	IntoReprGetMinTSResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetMinTSResponseGenerated(arena *runtime.Arena, dst *GetMinTSResponse, src *tsopbproto.GetMinTSResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprResponseHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetTimestamp(); value != nil {
		dst.timestamp = (*C.pdpb_Timestamp)(unsafe.Pointer(pdpbffi.NewReprTimestampGenerated(arena, value)))
	} else {
		dst.timestamp = nil
	}
	dst.keyspace_groups_serving = C.uint32_t(src.GetKeyspaceGroupsServing())
	dst.keyspace_groups_total = C.uint32_t(src.GetKeyspaceGroupsTotal())
}

func FromReprGetMinTSResponseGenerated(src *GetMinTSResponse) *tsopbproto.GetMinTSResponse {
	if src == nil {
		return nil
	}
	out := &tsopbproto.GetMinTSResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	if src.timestamp != nil {
		out.Timestamp = pdpbffi.FromReprTimestampGenerated((*pdpbffi.Timestamp)(unsafe.Pointer(src.timestamp)))
	}
	out.KeyspaceGroupsServing = uint32(src.keyspace_groups_serving)
	out.KeyspaceGroupsTotal = uint32(src.keyspace_groups_total)
	return out
}

func NewReprKeyspaceGroupGenerated(arena *runtime.Arena, src *tsopbproto.KeyspaceGroup) *KeyspaceGroup {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*KeyspaceGroup)(arena.AllocZero(uintptr(C.sizeof_tsopb_KeyspaceGroup)))
	IntoReprKeyspaceGroupGenerated(arena, ptr, src)
	return ptr
}

func IntoReprKeyspaceGroupGenerated(arena *runtime.Arena, dst *KeyspaceGroup, src *tsopbproto.KeyspaceGroup) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.id = C.uint32_t(src.GetId())
	if data, length := arena.AllocString(src.GetUserKind()); length > 0 {
		dst.user_kind.data = (*C.char)(data)
		dst.user_kind.len = C.size_t(length)
	}
	if value := src.GetSplitState(); value != nil {
		dst.split_state = NewReprSplitStateGenerated(arena, value)
	} else {
		dst.split_state = nil
	}
	if values := src.GetMembers(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*KeyspaceGroupMember)(nil)))
		array := unsafe.Slice((**KeyspaceGroupMember)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprKeyspaceGroupMemberGenerated(arena, value)
		}
		dst.members.data = (**KeyspaceGroupMember)(ptr)
		dst.members.len = C.size_t(len(values))
		dst.members.cap = C.size_t(len(values))
	}
}

func FromReprKeyspaceGroupGenerated(src *KeyspaceGroup) *tsopbproto.KeyspaceGroup {
	if src == nil {
		return nil
	}
	out := &tsopbproto.KeyspaceGroup{}
	out.Id = uint32(src.id)
	out.UserKind = runtime.StringFrom(unsafe.Pointer(src.user_kind.data), int(src.user_kind.len))
	if src.split_state != nil {
		out.SplitState = FromReprSplitStateGenerated(src.split_state)
	}
	if src.members.data != nil && src.members.len > 0 {
		length := int(src.members.len)
		ptrs := unsafe.Slice((**KeyspaceGroupMember)(unsafe.Pointer(src.members.data)), length)
		out.Members = make([]*tsopbproto.KeyspaceGroupMember, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Members = append(out.Members, FromReprKeyspaceGroupMemberGenerated(ptr))
		}
	}
	return out
}

func NewReprKeyspaceGroupMemberGenerated(arena *runtime.Arena, src *tsopbproto.KeyspaceGroupMember) *KeyspaceGroupMember {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*KeyspaceGroupMember)(arena.AllocZero(uintptr(C.sizeof_tsopb_KeyspaceGroupMember)))
	IntoReprKeyspaceGroupMemberGenerated(arena, ptr, src)
	return ptr
}

func IntoReprKeyspaceGroupMemberGenerated(arena *runtime.Arena, dst *KeyspaceGroupMember, src *tsopbproto.KeyspaceGroupMember) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetAddress()); length > 0 {
		dst.address.data = (*C.char)(data)
		dst.address.len = C.size_t(length)
	}
	dst.is_primary = C.bool(src.GetIsPrimary())
}

func FromReprKeyspaceGroupMemberGenerated(src *KeyspaceGroupMember) *tsopbproto.KeyspaceGroupMember {
	if src == nil {
		return nil
	}
	out := &tsopbproto.KeyspaceGroupMember{}
	out.Address = runtime.StringFrom(unsafe.Pointer(src.address.data), int(src.address.len))
	out.IsPrimary = bool(src.is_primary)
	return out
}

func NewReprParticipantGenerated(arena *runtime.Arena, src *tsopbproto.Participant) *Participant {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Participant)(arena.AllocZero(uintptr(C.sizeof_tsopb_Participant)))
	IntoReprParticipantGenerated(arena, ptr, src)
	return ptr
}

func IntoReprParticipantGenerated(arena *runtime.Arena, dst *Participant, src *tsopbproto.Participant) {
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

func FromReprParticipantGenerated(src *Participant) *tsopbproto.Participant {
	if src == nil {
		return nil
	}
	out := &tsopbproto.Participant{}
	out.Name = runtime.StringFrom(unsafe.Pointer(src.name.data), int(src.name.len))
	out.Id = uint64(src.id)
	out.ListenUrls = runtime.CopyStringSlice(unsafe.Pointer(&src.listen_urls))
	return out
}

func NewReprRequestHeaderGenerated(arena *runtime.Arena, src *tsopbproto.RequestHeader) *RequestHeader {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RequestHeader)(arena.AllocZero(uintptr(C.sizeof_tsopb_RequestHeader)))
	IntoReprRequestHeaderGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRequestHeaderGenerated(arena *runtime.Arena, dst *RequestHeader, src *tsopbproto.RequestHeader) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.cluster_id = C.uint64_t(src.GetClusterId())
	dst.sender_id = C.uint64_t(src.GetSenderId())
	dst.keyspace_id = C.uint32_t(src.GetKeyspaceId())
	dst.keyspace_group_id = C.uint32_t(src.GetKeyspaceGroupId())
}

func FromReprRequestHeaderGenerated(src *RequestHeader) *tsopbproto.RequestHeader {
	if src == nil {
		return nil
	}
	out := &tsopbproto.RequestHeader{}
	out.ClusterId = uint64(src.cluster_id)
	out.SenderId = uint64(src.sender_id)
	out.KeyspaceId = uint32(src.keyspace_id)
	out.KeyspaceGroupId = uint32(src.keyspace_group_id)
	return out
}

func NewReprResponseHeaderGenerated(arena *runtime.Arena, src *tsopbproto.ResponseHeader) *ResponseHeader {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ResponseHeader)(arena.AllocZero(uintptr(C.sizeof_tsopb_ResponseHeader)))
	IntoReprResponseHeaderGenerated(arena, ptr, src)
	return ptr
}

func IntoReprResponseHeaderGenerated(arena *runtime.Arena, dst *ResponseHeader, src *tsopbproto.ResponseHeader) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.cluster_id = C.uint64_t(src.GetClusterId())
	if value := src.GetError(); value != nil {
		dst.error = NewReprErrorGenerated(arena, value)
	} else {
		dst.error = nil
	}
	dst.keyspace_id = C.uint32_t(src.GetKeyspaceId())
	dst.keyspace_group_id = C.uint32_t(src.GetKeyspaceGroupId())
}

func FromReprResponseHeaderGenerated(src *ResponseHeader) *tsopbproto.ResponseHeader {
	if src == nil {
		return nil
	}
	out := &tsopbproto.ResponseHeader{}
	out.ClusterId = uint64(src.cluster_id)
	if src.error != nil {
		out.Error = FromReprErrorGenerated(src.error)
	}
	out.KeyspaceId = uint32(src.keyspace_id)
	out.KeyspaceGroupId = uint32(src.keyspace_group_id)
	return out
}

func NewReprSplitStateGenerated(arena *runtime.Arena, src *tsopbproto.SplitState) *SplitState {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*SplitState)(arena.AllocZero(uintptr(C.sizeof_tsopb_SplitState)))
	IntoReprSplitStateGenerated(arena, ptr, src)
	return ptr
}

func IntoReprSplitStateGenerated(arena *runtime.Arena, dst *SplitState, src *tsopbproto.SplitState) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.split_source = C.uint32_t(src.GetSplitSource())
}

func FromReprSplitStateGenerated(src *SplitState) *tsopbproto.SplitState {
	if src == nil {
		return nil
	}
	out := &tsopbproto.SplitState{}
	out.SplitSource = uint32(src.split_source)
	return out
}

func NewReprTsoRequestGenerated(arena *runtime.Arena, src *tsopbproto.TsoRequest) *TsoRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TsoRequest)(arena.AllocZero(uintptr(C.sizeof_tsopb_TsoRequest)))
	IntoReprTsoRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprTsoRequestGenerated(arena *runtime.Arena, dst *TsoRequest, src *tsopbproto.TsoRequest) {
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

func FromReprTsoRequestGenerated(src *TsoRequest) *tsopbproto.TsoRequest {
	if src == nil {
		return nil
	}
	out := &tsopbproto.TsoRequest{}
	if src.header != nil {
		out.Header = FromReprRequestHeaderGenerated(src.header)
	}
	out.Count = uint32(src.count)
	out.DcLocation = runtime.StringFrom(unsafe.Pointer(src.dc_location.data), int(src.dc_location.len))
	return out
}

func NewReprTsoResponseGenerated(arena *runtime.Arena, src *tsopbproto.TsoResponse) *TsoResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*TsoResponse)(arena.AllocZero(uintptr(C.sizeof_tsopb_TsoResponse)))
	IntoReprTsoResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprTsoResponseGenerated(arena *runtime.Arena, dst *TsoResponse, src *tsopbproto.TsoResponse) {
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
		dst.timestamp = (*C.pdpb_Timestamp)(unsafe.Pointer(pdpbffi.NewReprTimestampGenerated(arena, value)))
	} else {
		dst.timestamp = nil
	}
}

func FromReprTsoResponseGenerated(src *TsoResponse) *tsopbproto.TsoResponse {
	if src == nil {
		return nil
	}
	out := &tsopbproto.TsoResponse{}
	if src.header != nil {
		out.Header = FromReprResponseHeaderGenerated(src.header)
	}
	out.Count = uint32(src.count)
	if src.timestamp != nil {
		out.Timestamp = pdpbffi.FromReprTimestampGenerated((*pdpbffi.Timestamp)(unsafe.Pointer(src.timestamp)))
	}
	return out
}
