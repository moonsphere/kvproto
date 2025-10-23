use crate::ffi_runtime::arena::Arena;
use crate::ffi_runtime::pdpb::{
    get_members_response_from_repr_generated,
    get_members_response_to_repr_generated,
    member_from_repr_generated,
    member_to_repr_generated,
};
use crate::pdpb;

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
    let ptr = member_to_repr_generated(&mut arena, &member);
    let decoded = member_from_repr_generated(ptr).expect("member");
    assert_eq!(member, decoded);
}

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
    let repr = get_members_response_to_repr_generated(&mut arena, &resp);
    let decoded =
        get_members_response_from_repr_generated(repr as *const _).expect("response");
    assert_eq!(resp, decoded);
}
