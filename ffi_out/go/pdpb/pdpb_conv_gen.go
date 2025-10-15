//go:build kvffi_gen
// +build kvffi_gen

package pdpb

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"

	pdpbproto "github.com/pingcap/kvproto/pkg/pdpb"
	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
)

func NewReprMemberGenerated(arena *runtime.Arena, src *pdpbproto.Member) *Member {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Member)(arena.AllocZero(uintptr(C.sizeof_pdpb_Member)))
	IntoReprMemberGenerated(arena, ptr, src)
	return ptr
}

func IntoReprMemberGenerated(arena *runtime.Arena, dst *Member, src *pdpbproto.Member) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetName()); length > 0 {
		dst.name.data = (*C.char)(data)
		dst.name.len = C.size_t(length)
	}
	dst.member_id = C.uint64_t(src.GetMemberId())
	runtime.SetStringSlice(arena, unsafe.Pointer(&dst.peer_urls), src.GetPeerUrls())
	runtime.SetStringSlice(arena, unsafe.Pointer(&dst.client_urls), src.GetClientUrls())
	dst.leader_priority = C.int32_t(src.GetLeaderPriority())
	if data, length := arena.AllocString(src.GetDeployPath()); length > 0 {
		dst.deploy_path.data = (*C.char)(data)
		dst.deploy_path.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetBinaryVersion()); length > 0 {
		dst.binary_version.data = (*C.char)(data)
		dst.binary_version.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetGitHash()); length > 0 {
		dst.git_hash.data = (*C.char)(data)
		dst.git_hash.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetDcLocation()); length > 0 {
		dst.dc_location.data = (*C.char)(data)
		dst.dc_location.len = C.size_t(length)
	}
}

func FromReprMemberGenerated(src *Member) *pdpbproto.Member {
	if src == nil {
		return nil
	}
	out := &pdpbproto.Member{}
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

func NewReprGetMembersResponseGenerated(arena *runtime.Arena, src *pdpbproto.GetMembersResponse) *GetMembersResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetMembersResponse)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetMembersResponse)))
	IntoReprGetMembersResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetMembersResponseGenerated(arena *runtime.Arena, dst *GetMembersResponse, src *pdpbproto.GetMembersResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.header = intoReprResponseHeader(arena, src.GetHeader())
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
		ptr := arena.AllocZero(uintptr(len(allocators)) * unsafe.Sizeof((*GetMembersResponseTsoAllocatorLeadersEntry)(nil)))
		array := unsafe.Slice((**GetMembersResponseTsoAllocatorLeadersEntry)(ptr), len(allocators))
		idx := 0
		for key, value := range allocators {
			entry := (*GetMembersResponseTsoAllocatorLeadersEntry)(arena.AllocZero(uintptr(C.sizeof_pdpb_GetMembersResponse_TsoAllocatorLeadersEntry)))
			if data, length := arena.AllocString(key); length > 0 {
				entry.key.data = (*C.char)(data)
				entry.key.len = C.size_t(length)
			}
			entry.value = intoReprMember(arena, value)
			array[idx] = entry
			idx++
		}
		dst.tso_allocator_leaders.data = (**GetMembersResponseTsoAllocatorLeadersEntry)(ptr)
		dst.tso_allocator_leaders.len = C.size_t(len(allocators))
		dst.tso_allocator_leaders.cap = C.size_t(len(allocators))
	}
}

func FromReprGetMembersResponseGenerated(src *GetMembersResponse) *pdpbproto.GetMembersResponse {
	if src == nil {
		return nil
	}
	out := &pdpbproto.GetMembersResponse{}
	if src.header != nil {
		out.Header = fromReprResponseHeader(src.header)
	}
	if src.members.data != nil && src.members.len > 0 {
		length := int(src.members.len)
		ptrs := unsafe.Slice((**Member)(unsafe.Pointer(src.members.data)), length)
		out.Members = make([]*pdpbproto.Member, 0, length)
		for _, ptr := range ptrs {
			out.Members = append(out.Members, fromReprMember(ptr))
		}
	}
	out.Leader = fromReprMember(src.leader)
	out.EtcdLeader = fromReprMember(src.etcd_leader)
	if src.tso_allocator_leaders.data != nil && src.tso_allocator_leaders.len > 0 {
		length := int(src.tso_allocator_leaders.len)
		ptrs := unsafe.Slice((**GetMembersResponseTsoAllocatorLeadersEntry)(unsafe.Pointer(src.tso_allocator_leaders.data)), length)
		m := make(map[string]*pdpbproto.Member, length)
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

