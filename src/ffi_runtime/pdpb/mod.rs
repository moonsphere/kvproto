use std::collections::HashMap;
use std::os::raw::c_char;
use std::ptr;

use protobuf::ProtobufEnum;

#[cfg(feature = "kvffi_gen")]
mod pdpb_conv_gen;
#[cfg(feature = "kvffi_gen")]
pub use pdpb_conv_gen::*;

use super::abi::{
    KvprotoSliceKvprotoStringView, KvprotoSlicePdpbGetMembersResponseTsoAllocatorLeadersEntryPtr,
    KvprotoSlicePtrMember, KvprotoStringView, PdpbError, PdpbGetMembersResponse,
    PdpbGetMembersResponseTsoAllocatorLeadersEntry, PdpbMember, PdpbResponseheader,
};
use super::arena::{self, Arena};
use crate::pdpb;

pub fn get_members_response_to_repr<'a>(
    arena: &'a mut Arena,
    src: &pdpb::GetMembersResponse,
) -> &'a mut PdpbGetMembersResponse {
    let header_ptr = if src.has_header() {
        response_header_to_repr(arena, src.get_header())
    } else {
        ptr::null_mut()
    };

    let members = if src.get_members().is_empty() {
        KvprotoSlicePtrMember {
            data: ptr::null_mut(),
            len: 0,
            cap: 0,
        }
    } else {
        let mut member_ptrs = Vec::with_capacity(src.get_members().len());
        for member in src.get_members() {
            member_ptrs.push(member_to_repr(arena, member));
        }
        let (ptr, len) = arena.alloc_ptr_array(member_ptrs);
        KvprotoSlicePtrMember {
            data: ptr,
            len,
            cap: len,
        }
    };

    let leader_ptr = if src.has_leader() {
        member_to_repr(arena, src.get_leader())
    } else {
        ptr::null_mut()
    };
    let etcd_leader_ptr = if src.has_etcd_leader() {
        member_to_repr(arena, src.get_etcd_leader())
    } else {
        ptr::null_mut()
    };

    let tso_allocator_leaders = if src.get_tso_allocator_leaders().is_empty() {
        KvprotoSlicePdpbGetMembersResponseTsoAllocatorLeadersEntryPtr {
            data: ptr::null_mut(),
            len: 0,
            cap: 0,
        }
    } else {
        let mut entries = Vec::with_capacity(src.get_tso_allocator_leaders().len());
        for (key, value) in src.get_tso_allocator_leaders() {
            let key_view = if key.is_empty() {
                KvprotoStringView {
                    data: ptr::null(),
                    len: 0,
                }
            } else {
                let (ptr, len) = arena.alloc_string(key);
                KvprotoStringView {
                    data: ptr as *const c_char,
                    len,
                }
            };
            let value_ptr = member_to_repr(arena, value);
            let entry_ptr = arena.alloc_struct(PdpbGetMembersResponseTsoAllocatorLeadersEntry {
                key: key_view,
                value: value_ptr,
            }) as *mut _;
            entries.push(entry_ptr);
        }
        let (ptr, len) = arena.alloc_ptr_array(entries);
        KvprotoSlicePdpbGetMembersResponseTsoAllocatorLeadersEntryPtr {
            data: ptr,
            len,
            cap: len,
        }
    };

    arena.alloc_struct(PdpbGetMembersResponse {
        header: header_ptr,
        members,
        leader: leader_ptr,
        etcd_leader: etcd_leader_ptr,
        tso_allocator_leaders,
    })
}

pub fn get_members_response_from_repr(
    repr: *const PdpbGetMembersResponse,
) -> Option<pdpb::GetMembersResponse> {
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
            if let Some(member) = member_from_repr(ptr) {
                out.mut_members().push(member);
            }
        }
    }

    if let Some(leader) = member_from_repr(repr.leader) {
        out.set_leader(leader);
    }
    if let Some(leader) = member_from_repr(repr.etcd_leader) {
        out.set_etcd_leader(leader);
    }

    if !repr.tso_allocator_leaders.data.is_null() && repr.tso_allocator_leaders.len > 0 {
        let slice = unsafe {
            std::slice::from_raw_parts(
                repr.tso_allocator_leaders.data,
                repr.tso_allocator_leaders.len,
            )
        };
        let mut map = HashMap::with_capacity(slice.len());
        for &entry_ptr in slice {
            if entry_ptr.is_null() {
                continue;
            }
            let entry = unsafe { &*entry_ptr };
            let key = arena::string_from(entry.key.data as *const u8, entry.key.len);
            let value = member_from_repr(entry.value).unwrap_or_default();
            map.insert(key, value);
        }
        out.tso_allocator_leaders = map;
    }

    Some(out)
}

fn response_header_to_repr(
    arena: &mut Arena,
    src: &pdpb::ResponseHeader,
) -> *mut PdpbResponseheader {
    let error_ptr = if src.has_error() {
        error_to_repr(arena, src.get_error())
    } else {
        ptr::null_mut()
    };
    arena.alloc_struct(PdpbResponseheader {
        cluster_id: src.get_cluster_id(),
        error: error_ptr,
    }) as *mut _
}

fn response_header_from_repr(ptr: *const PdpbResponseheader) -> Option<pdpb::ResponseHeader> {
    if ptr.is_null() {
        return None;
    }
    let repr = unsafe { &*ptr };
    let mut out = pdpb::ResponseHeader::new();
    out.set_cluster_id(repr.cluster_id);
    if let Some(error) = error_from_repr(repr.error) {
        out.set_error(error);
    }
    Some(out)
}

fn member_to_repr(arena: &mut Arena, src: &pdpb::Member) -> *mut PdpbMember {
    let name = if src.get_name().is_empty() {
        KvprotoStringView {
            data: ptr::null(),
            len: 0,
        }
    } else {
        let (ptr, len) = arena.alloc_string(src.get_name());
        KvprotoStringView {
            data: ptr as *const c_char,
            len,
        }
    };

    let peer_urls = if src.get_peer_urls().is_empty() {
        KvprotoSliceKvprotoStringView {
            data: ptr::null_mut(),
            len: 0,
            cap: 0,
        }
    } else {
        string_slice_to_view(arena, src.get_peer_urls())
    };

    let client_urls = if src.get_client_urls().is_empty() {
        KvprotoSliceKvprotoStringView {
            data: ptr::null_mut(),
            len: 0,
            cap: 0,
        }
    } else {
        string_slice_to_view(arena, src.get_client_urls())
    };

    let deploy_path = if src.get_deploy_path().is_empty() {
        KvprotoStringView {
            data: ptr::null(),
            len: 0,
        }
    } else {
        let (ptr, len) = arena.alloc_string(src.get_deploy_path());
        KvprotoStringView {
            data: ptr as *const c_char,
            len,
        }
    };

    let binary_version = if src.get_binary_version().is_empty() {
        KvprotoStringView {
            data: ptr::null(),
            len: 0,
        }
    } else {
        let (ptr, len) = arena.alloc_string(src.get_binary_version());
        KvprotoStringView {
            data: ptr as *const c_char,
            len,
        }
    };

    let git_hash = if src.get_git_hash().is_empty() {
        KvprotoStringView {
            data: ptr::null(),
            len: 0,
        }
    } else {
        let (ptr, len) = arena.alloc_string(src.get_git_hash());
        KvprotoStringView {
            data: ptr as *const c_char,
            len,
        }
    };

    let dc_location = if src.get_dc_location().is_empty() {
        KvprotoStringView {
            data: ptr::null(),
            len: 0,
        }
    } else {
        let (ptr, len) = arena.alloc_string(src.get_dc_location());
        KvprotoStringView {
            data: ptr as *const c_char,
            len,
        }
    };

    arena.alloc_struct(PdpbMember {
        name,
        member_id: src.get_member_id(),
        peer_urls,
        client_urls,
        leader_priority: src.get_leader_priority(),
        deploy_path,
        binary_version,
        git_hash,
        dc_location,
    }) as *mut _
}

fn member_from_repr(ptr: *const PdpbMember) -> Option<pdpb::Member> {
    if ptr.is_null() {
        return None;
    }
    let repr = unsafe { &*ptr };
    let mut out = pdpb::Member::new();
    out.set_name(arena::string_from(
        repr.name.data as *const u8,
        repr.name.len,
    ));
    out.set_member_id(repr.member_id);
    out.set_leader_priority(repr.leader_priority);
    out.set_deploy_path(arena::string_from(
        repr.deploy_path.data as *const u8,
        repr.deploy_path.len,
    ));
    out.set_binary_version(arena::string_from(
        repr.binary_version.data as *const u8,
        repr.binary_version.len,
    ));
    out.set_git_hash(arena::string_from(
        repr.git_hash.data as *const u8,
        repr.git_hash.len,
    ));
    out.set_dc_location(arena::string_from(
        repr.dc_location.data as *const u8,
        repr.dc_location.len,
    ));
    out.set_peer_urls(::protobuf::RepeatedField::from_vec(
        arena::string_slice_from_view(&repr.peer_urls),
    ));
    out.set_client_urls(::protobuf::RepeatedField::from_vec(
        arena::string_slice_from_view(&repr.client_urls),
    ));
    Some(out)
}

fn error_to_repr(arena: &mut Arena, src: &pdpb::Error) -> *mut PdpbError {
    let message = if src.get_message().is_empty() {
        KvprotoStringView {
            data: ptr::null(),
            len: 0,
        }
    } else {
        let (ptr, len) = arena.alloc_string(src.get_message());
        KvprotoStringView {
            data: ptr as *const c_char,
            len,
        }
    };
    arena.alloc_struct(PdpbError {
        r#type: src.get_type().value(),
        message,
    }) as *mut _
}

fn error_from_repr(ptr: *const PdpbError) -> Option<pdpb::Error> {
    if ptr.is_null() {
        return None;
    }
    let repr = unsafe { &*ptr };
    let mut out = pdpb::Error::new();
    out.set_type(pdpb::ErrorType::from_i32(repr.r#type).unwrap_or(pdpb::ErrorType::Ok));
    out.set_message(arena::string_from(
        repr.message.data as *const u8,
        repr.message.len,
    ));
    Some(out)
}

fn string_slice_to_view(arena: &mut Arena, values: &[String]) -> KvprotoSliceKvprotoStringView {
    let mut slice = KvprotoSliceKvprotoStringView {
        data: ptr::null_mut(),
        len: 0,
        cap: 0,
    };
    if values.is_empty() {
        return slice;
    }
    let mut views = Vec::with_capacity(values.len());
    for value in values {
        let (ptr, len) = arena.alloc_string(value);
        views.push(KvprotoStringView {
            data: ptr as *const c_char,
            len,
        });
    }
    let (ptr, len) = arena.alloc_vec(views);
    slice.data = ptr;
    slice.len = len;
    slice.cap = len;
    slice
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::pdpb;

    #[cfg(feature = "kvffi_gen")]
    #[test]
    fn generated_member_round_trip() {
        let mut member = pdpb::Member::new();
        member.set_name("m1".to_string());
        member.set_member_id(42);
        member.mut_peer_urls().push("http://peer-1".to_string());
        member.mut_client_urls().push("http://client-1".to_string());
        member.set_leader_priority(7);
        member.set_deploy_path("/path".to_string());
        member.set_binary_version("v1".to_string());
        member.set_git_hash("cafebabe".to_string());
        member.set_dc_location("dc1".to_string());

        let mut arena = Arena::new();
        let ptr = super::pdpb_conv_gen::member_to_repr_generated(&mut arena, &member);
        let decoded = super::pdpb_conv_gen::member_from_repr_generated(ptr).expect("member");
        assert_eq!(member, decoded);
    }

    #[cfg(feature = "kvffi_gen")]
    #[test]
    fn generated_get_members_response_round_trip() {
        let mut resp = pdpb::GetMembersResponse::new();
        let mut header = pdpb::ResponseHeader::new();
        header.set_cluster_id(123);
        let mut err = pdpb::Error::new();
        err.set_type(pdpb::ErrorType::RegionNotFound);
        err.set_message("oops".to_owned());
        header.set_error(err);
        resp.set_header(header);

        let mut member1 = pdpb::Member::new();
        member1.set_name("m1".to_string());
        member1.set_member_id(1);
        member1.mut_peer_urls().push("http://peer-1".to_string());
        member1
            .mut_client_urls()
            .push("http://client-1".to_string());
        member1.set_leader_priority(5);
        member1.set_deploy_path("/path".to_string());
        member1.set_binary_version("v1".to_string());
        member1.set_git_hash("deadbeef".to_string());
        member1.set_dc_location("dc1".to_string());

        let mut member2 = pdpb::Member::new();
        member2.set_name("m2".to_string());
        member2.set_member_id(2);
        member2.mut_peer_urls().push("http://peer-2".to_string());
        member2
            .mut_client_urls()
            .push("http://client-2".to_string());
        member2.set_leader_priority(-1);
        member2.set_deploy_path("/path2".to_string());
        member2.set_binary_version("v2".to_string());
        member2.set_git_hash("cafebabe".to_string());
        member2.set_dc_location("dc2".to_string());

        resp.mut_members().push(member1.clone());
        resp.mut_members().push(member2.clone());
        resp.set_leader(member1.clone());
        resp.set_etcd_leader(member2.clone());
        {
            let map = resp.mut_tso_allocator_leaders();
            map.insert("dc1".to_string(), member1);
            map.insert("dc2".to_string(), member2);
        }

        let mut arena = Arena::new();
        let repr = super::pdpb_conv_gen::get_members_response_to_repr_generated(&mut arena, &resp);
        let decoded =
            super::pdpb_conv_gen::get_members_response_from_repr_generated(repr as *const _)
                .expect("response");
        assert_eq!(resp, decoded);
    }

    #[test]
    fn round_trip_get_members_response() {
        let mut resp = pdpb::GetMembersResponse::new();
        let mut header = pdpb::ResponseHeader::new();
        header.set_cluster_id(123);
        let mut err = pdpb::Error::new();
        err.set_type(pdpb::ErrorType::RegionNotFound);
        err.set_message("oops".to_owned());
        header.set_error(err);
        resp.set_header(header);

        let mut member1 = pdpb::Member::new();
        member1.set_name("m1".to_string());
        member1.set_member_id(1);
        member1.mut_peer_urls().push("http://peer-1".to_string());
        member1
            .mut_client_urls()
            .push("http://client-1".to_string());
        member1.set_leader_priority(5);
        member1.set_deploy_path("/path".to_string());
        member1.set_binary_version("v1".to_string());
        member1.set_git_hash("deadbeef".to_string());
        member1.set_dc_location("dc1".to_string());

        let mut member2 = pdpb::Member::new();
        member2.set_name("m2".to_string());
        member2.set_member_id(2);
        member2.mut_peer_urls().push("http://peer-2".to_string());
        member2
            .mut_client_urls()
            .push("http://client-2".to_string());
        member2.set_leader_priority(-1);
        member2.set_deploy_path("/path2".to_string());
        member2.set_binary_version("v2".to_string());
        member2.set_git_hash("cafebabe".to_string());
        member2.set_dc_location("dc2".to_string());

        resp.mut_members().push(member1.clone());
        resp.mut_members().push(member2.clone());
        resp.set_leader(member1.clone());
        resp.set_etcd_leader(member2.clone());
        {
            let map = resp.mut_tso_allocator_leaders();
            map.insert("dc1".to_string(), member1.clone());
            map.insert("dc2".to_string(), member2.clone());
        }

        let mut arena = Arena::new();
        let repr = super::get_members_response_to_repr(&mut arena, &resp);
        let decoded = super::get_members_response_from_repr(repr as *const _).expect("decoded");
        assert_eq!(resp, decoded);
    }
}
