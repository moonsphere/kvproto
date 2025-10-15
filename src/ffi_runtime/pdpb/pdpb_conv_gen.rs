//! Auto-generated conversions (feature `kvffi_gen`).
#![cfg(feature = "kvffi_gen")]

use std::collections::HashMap;
use std::os::raw::c_char;
use std::ptr;

use crate::ffi_runtime::abi::{
    KvprotoSliceKvprotoStringView, KvprotoSlicePtrMember, KvprotoSlicePdpbGetMembersResponseTsoAllocatorLeadersEntryPtr,
    KvprotoStringView, PdpbGetMembersResponse, PdpbGetMembersResponseTsoAllocatorLeadersEntry, PdpbMember,
};
use super::arena::{self, Arena};
use crate::pdpb;

use super::{response_header_from_repr, response_header_to_repr, string_slice_to_view};

pub fn member_to_repr_generated(arena: &mut Arena, src: &pdpb::Member) -> *mut PdpbMember {
    let name_view = if src.get_name().is_empty() {
        KvprotoStringView { data: ptr::null(), len: 0 }
    } else {
        let (ptr, len) = arena.alloc_string(src.get_name());
        KvprotoStringView { data: ptr as *const c_char, len }
    };
    let peer_urls_view = if src.get_peer_urls().is_empty() {
        KvprotoSliceKvprotoStringView { data: ptr::null_mut(), len: 0, cap: 0 }
    } else {
        string_slice_to_view(arena, src.get_peer_urls())
    };
    let client_urls_view = if src.get_client_urls().is_empty() {
        KvprotoSliceKvprotoStringView { data: ptr::null_mut(), len: 0, cap: 0 }
    } else {
        string_slice_to_view(arena, src.get_client_urls())
    };
    let deploy_path_view = if src.get_deploy_path().is_empty() {
        KvprotoStringView { data: ptr::null(), len: 0 }
    } else {
        let (ptr, len) = arena.alloc_string(src.get_deploy_path());
        KvprotoStringView { data: ptr as *const c_char, len }
    };
    let binary_version_view = if src.get_binary_version().is_empty() {
        KvprotoStringView { data: ptr::null(), len: 0 }
    } else {
        let (ptr, len) = arena.alloc_string(src.get_binary_version());
        KvprotoStringView { data: ptr as *const c_char, len }
    };
    let git_hash_view = if src.get_git_hash().is_empty() {
        KvprotoStringView { data: ptr::null(), len: 0 }
    } else {
        let (ptr, len) = arena.alloc_string(src.get_git_hash());
        KvprotoStringView { data: ptr as *const c_char, len }
    };
    let dc_location_view = if src.get_dc_location().is_empty() {
        KvprotoStringView { data: ptr::null(), len: 0 }
    } else {
        let (ptr, len) = arena.alloc_string(src.get_dc_location());
        KvprotoStringView { data: ptr as *const c_char, len }
    };
    let repr = arena.alloc_struct(PdpbMember {
        name: name_view,
        member_id: src.get_member_id(),
        peer_urls: peer_urls_view,
        client_urls: client_urls_view,
        leader_priority: src.get_leader_priority(),
        deploy_path: deploy_path_view,
        binary_version: binary_version_view,
        git_hash: git_hash_view,
        dc_location: dc_location_view,
    });
    repr as *mut _
}

pub fn member_from_repr_generated(ptr: *const PdpbMember) -> Option<pdpb::Member> {
    if ptr.is_null() {
        return None;
    }
    let repr = unsafe { &*ptr };
    let mut out = pdpb::Member::new();
    out.set_name(arena::string_from(repr.name.data as *const u8, repr.name.len));
    out.set_member_id(repr.member_id);
    out.set_leader_priority(repr.leader_priority);
    out.set_peer_urls(::protobuf::RepeatedField::from_vec(arena::string_slice_from_view(&repr.peer_urls)));
    out.set_client_urls(::protobuf::RepeatedField::from_vec(arena::string_slice_from_view(&repr.client_urls)));
    out.set_deploy_path(arena::string_from(repr.deploy_path.data as *const u8, repr.deploy_path.len));
    out.set_binary_version(arena::string_from(repr.binary_version.data as *const u8, repr.binary_version.len));
    out.set_git_hash(arena::string_from(repr.git_hash.data as *const u8, repr.git_hash.len));
    out.set_dc_location(arena::string_from(repr.dc_location.data as *const u8, repr.dc_location.len));
    Some(out)
}

pub fn get_members_response_to_repr_generated(arena: &mut Arena, src: &pdpb::GetMembersResponse) -> *mut PdpbGetMembersResponse {
    let header_ptr = if src.has_header() {
        response_header_to_repr(arena, src.get_header())
    } else {
        ptr::null_mut()
    };
    let members_slice = if src.get_members().is_empty() {
        KvprotoSlicePtrMember { data: ptr::null_mut(), len: 0, cap: 0 }
    } else {
        let mut member_ptrs = Vec::with_capacity(src.get_members().len());
        for member in src.get_members() {
            member_ptrs.push(member_to_repr_generated(arena, member));
        }
        let (ptr, len) = arena.alloc_ptr_array(member_ptrs);
        KvprotoSlicePtrMember { data: ptr, len, cap: len }
    };
    let leader_ptr = if src.has_leader() {
        member_to_repr_generated(arena, src.get_leader())
    } else {
        ptr::null_mut()
    };
    let etcd_leader_ptr = if src.has_etcd_leader() {
        member_to_repr_generated(arena, src.get_etcd_leader())
    } else {
        ptr::null_mut()
    };
    let tso_allocator_leaders_slice = if src.get_tso_allocator_leaders().is_empty() {
        KvprotoSlicePdpbGetMembersResponseTsoAllocatorLeadersEntryPtr { data: ptr::null_mut(), len: 0, cap: 0 }
    } else {
        let mut entries = Vec::with_capacity(src.get_tso_allocator_leaders().len());
        for (key, value) in src.get_tso_allocator_leaders() {
            let key_view = if key.is_empty() {
                KvprotoStringView { data: ptr::null(), len: 0 }
            } else {
                let (ptr, len) = arena.alloc_string(key);
                KvprotoStringView { data: ptr as *const c_char, len }
            };
            let value_ptr = member_to_repr_generated(arena, value);
            let entry_ptr = arena.alloc_struct(PdpbGetMembersResponseTsoAllocatorLeadersEntry { key: key_view, value: value_ptr }) as *mut _;
            entries.push(entry_ptr);
        }
        let (ptr, len) = arena.alloc_ptr_array(entries);
        KvprotoSlicePdpbGetMembersResponseTsoAllocatorLeadersEntryPtr { data: ptr, len, cap: len }
    };
    let repr = arena.alloc_struct(PdpbGetMembersResponse {
        header: header_ptr,
        members: members_slice,
        leader: leader_ptr,
        etcd_leader: etcd_leader_ptr,
        tso_allocator_leaders: tso_allocator_leaders_slice,
    });
    repr as *mut _
}

pub fn get_members_response_from_repr_generated(repr: *const PdpbGetMembersResponse) -> Option<pdpb::GetMembersResponse> {
    if repr.is_null() {
        return None;
    }
    let repr = unsafe { &*repr };
    let mut out = pdpb::GetMembersResponse::new();
    if !repr.header.is_null() {
        if let Some(header) = response_header_from_repr(repr.header) {
            out.set_header(header);
        }
    }
    if !repr.members.data.is_null() && repr.members.len > 0 {
        let slice = unsafe { std::slice::from_raw_parts(repr.members.data, repr.members.len) };
        for &ptr in slice {
            if let Some(member) = member_from_repr_generated(ptr) {
                out.mut_members().push(member);
            }
        }
    }
    if let Some(leader) = member_from_repr_generated(repr.leader) {
        out.set_leader(leader);
    }
    if let Some(leader) = member_from_repr_generated(repr.etcd_leader) {
        out.set_etcd_leader(leader);
    }
    if !repr.tso_allocator_leaders.data.is_null() && repr.tso_allocator_leaders.len > 0 {
        let slice = unsafe {
            std::slice::from_raw_parts(repr.tso_allocator_leaders.data, repr.tso_allocator_leaders.len)
        };
        let mut map = HashMap::with_capacity(slice.len());
        for &entry_ptr in slice {
            if entry_ptr.is_null() {
                continue;
            }
            let entry = unsafe { &*entry_ptr };
            let key = arena::string_from(entry.key.data as *const u8, entry.key.len);
            let value = member_from_repr_generated(entry.value).unwrap_or_default();
            map.insert(key, value);
        }
        out.tso_allocator_leaders = map;
    }
    Some(out)
}

