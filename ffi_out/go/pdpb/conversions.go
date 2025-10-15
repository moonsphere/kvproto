package pdpb

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"

	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
	pdpb "github.com/pingcap/kvproto/pkg/pdpb"
)

func IntoReprGetMembersResponse(arena *runtime.Arena, dst *GetMembersResponse, src *pdpb.GetMembersResponse) {
	if src == nil || dst == nil {
		return
	}
	if header := src.GetHeader(); header != nil {
		dst.header = intoReprResponseHeader(arena, header)
	}
	if members := src.GetMembers(); len(members) > 0 {
		ptr := arena.AllocZero(uintptr(len(members)) * unsafe.Sizeof((*Member)(nil)))
		array := unsafe.Slice((**Member)(ptr), len(members))
		for i, member := range members {
			array[i] = intoReprMember(arena, member)
		}
		dst.members.data = (**Member)(ptr)
		dst.members.len = C.size_t(len(members))
		dst.members.cap = C.size_t(len(members))
	}
	dst.leader = intoReprMember(arena, src.GetLeader())
	dst.etcd_leader = intoReprMember(arena, src.GetEtcdLeader())
	if allocators := src.GetTsoAllocatorLeaders(); len(allocators) > 0 {
		ptr := arena.AllocZero(uintptr(len(allocators)) * unsafe.Sizeof((*GetMembersResponse_TsoAllocatorLeadersEntry)(nil)))
		array := unsafe.Slice((**GetMembersResponse_TsoAllocatorLeadersEntry)(ptr), len(allocators))
		idx := 0
		for k, v := range allocators {
			entry := (*GetMembersResponse_TsoAllocatorLeadersEntry)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetMembersResponse_TsoAllocatorLeadersEntry)))
			if data, length := arena.AllocString(k); length > 0 {
				entry.key.data = (*C.char)(data)
				entry.key.len = C.size_t(length)
			}
			entry.value = intoReprMember(arena, v)
			array[idx] = entry
			idx++
		}
		dst.tso_allocator_leaders.data = (**GetMembersResponse_TsoAllocatorLeadersEntry)(ptr)
		dst.tso_allocator_leaders.len = C.size_t(len(allocators))
		dst.tso_allocator_leaders.cap = C.size_t(len(allocators))
	}
}

func NewReprGetMembersResponse(arena *runtime.Arena, src *pdpb.GetMembersResponse) *GetMembersResponse {
	ptr := (*GetMembersResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetMembersResponse)))
	IntoReprGetMembersResponse(arena, ptr, src)
	return ptr
}

func FromReprGetMembersResponse(src *GetMembersResponse) *pdpb.GetMembersResponse {
	if src == nil {
		return nil
	}
	out := &pdpb.GetMembersResponse{}
	if src.header != nil {
		out.Header = fromReprResponseHeader(src.header)
	}
	if src.members.data != nil && src.members.len > 0 {
		length := int(src.members.len)
		ptrs := unsafe.Slice((**Member)(unsafe.Pointer(src.members.data)), length)
		out.Members = make([]*pdpb.Member, 0, length)
		for _, m := range ptrs {
			out.Members = append(out.Members, fromReprMember(m))
		}
	}
	out.Leader = fromReprMember(src.leader)
	out.EtcdLeader = fromReprMember(src.etcd_leader)
	if src.tso_allocator_leaders.data != nil && src.tso_allocator_leaders.len > 0 {
		length := int(src.tso_allocator_leaders.len)
		ptrs := unsafe.Slice((**GetMembersResponse_TsoAllocatorLeadersEntry)(unsafe.Pointer(src.tso_allocator_leaders.data)), length)
		m := make(map[string]*pdpb.Member, length)
		for _, entry := range ptrs {
			if entry == nil {
				continue
			}
			key := runtime.StringFrom(unsafe.Pointer(entry.key.data), int(entry.key.len))
			m[key] = fromReprMember(entry.value)
		}
		out.TsoAllocatorLeaders = m
	}
	return out
}

func intoReprResponseHeader(arena *runtime.Arena, src *pdpb.ResponseHeader) *ResponseHeader {
	if src == nil {
		return nil
	}
	ptr := (*ResponseHeader)(arena.AllocZero(uintptr(C.sizeof_pdpb_ResponseHeader)))
	ptr.cluster_id = C.uint64_t(src.GetClusterId())
	if src.GetError() != nil {
		ptr.error = intoReprError(arena, src.GetError())
	}
	return ptr
}

func fromReprResponseHeader(src *ResponseHeader) *pdpb.ResponseHeader {
	if src == nil {
		return nil
	}
	out := &pdpb.ResponseHeader{}
	out.ClusterId = uint64(src.cluster_id)
	out.Error = fromReprError(src.error)
	return out
}

func intoReprMember(arena *runtime.Arena, src *pdpb.Member) *Member {
	if src == nil {
		return nil
	}
	ptr := (*Member)(arena.AllocZero(uintptr(C.sizeof_pdpb_Member)))
	if data, length := arena.AllocString(src.GetName()); length > 0 {
		ptr.name.data = (*C.char)(data)
		ptr.name.len = C.size_t(length)
	}
	ptr.member_id = C.uint64_t(src.GetMemberId())
	runtime.SetStringSlice(arena, unsafe.Pointer(&ptr.peer_urls), src.GetPeerUrls())
	runtime.SetStringSlice(arena, unsafe.Pointer(&ptr.client_urls), src.GetClientUrls())
	ptr.leader_priority = C.int32_t(src.GetLeaderPriority())
	if data, length := arena.AllocString(src.GetDeployPath()); length > 0 {
		ptr.deploy_path.data = (*C.char)(data)
		ptr.deploy_path.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetBinaryVersion()); length > 0 {
		ptr.binary_version.data = (*C.char)(data)
		ptr.binary_version.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetGitHash()); length > 0 {
		ptr.git_hash.data = (*C.char)(data)
		ptr.git_hash.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetDcLocation()); length > 0 {
		ptr.dc_location.data = (*C.char)(data)
		ptr.dc_location.len = C.size_t(length)
	}
	return ptr
}

func fromReprMember(src *Member) *pdpb.Member {
	if src == nil {
		return nil
	}
	out := &pdpb.Member{}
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

func intoReprError(arena *runtime.Arena, src *pdpb.Error) *Error {
	if src == nil {
		return nil
	}
	ptr := (*Error)(arena.AllocZero(uintptr(C.sizeof_pdpb_Error)))
	ptr._type = C.int32_t(src.GetType())
	if data, length := arena.AllocString(src.GetMessage()); length > 0 {
		ptr.message.data = (*C.char)(data)
		ptr.message.len = C.size_t(length)
	}
	return ptr
}

func fromReprError(src *Error) *pdpb.Error {
	if src == nil {
		return nil
	}
	out := &pdpb.Error{}
	out.Type = pdpb.ErrorType(src._type)
	out.Message = runtime.StringFrom(unsafe.Pointer(src.message.data), int(src.message.len))
	return out
}
