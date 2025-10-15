use crate::ffi_runtime::abi::{MetapbPeer, MetapbRegionepoch};
use crate::ffi_runtime::arena::Arena;
use crate::metapb;
use protobuf::ProtobufEnum;

pub fn region_epoch_to_repr<'a>(
    arena: &'a mut Arena,
    src: &metapb::RegionEpoch,
) -> &'a mut MetapbRegionepoch {
    arena.alloc_struct(MetapbRegionepoch {
        conf_ver: src.get_conf_ver(),
        version: src.get_version(),
    })
}

pub fn region_epoch_from_repr(src: *const MetapbRegionepoch) -> Option<metapb::RegionEpoch> {
    if src.is_null() {
        return None;
    }
    let repr = unsafe { &*src };
    let mut out = metapb::RegionEpoch::new();
    out.set_conf_ver(repr.conf_ver);
    out.set_version(repr.version);
    Some(out)
}

pub fn peer_to_repr<'a>(arena: &'a mut Arena, src: &metapb::Peer) -> &'a mut MetapbPeer {
    arena.alloc_struct(MetapbPeer {
        id: src.get_id(),
        store_id: src.get_store_id(),
        role: src.get_role() as i32,
        is_witness: src.get_is_witness(),
    })
}

pub fn peer_from_repr(src: *const MetapbPeer) -> Option<metapb::Peer> {
    if src.is_null() {
        return None;
    }
    let repr = unsafe { &*src };
    let mut out = metapb::Peer::new();
    out.set_id(repr.id);
    out.set_store_id(repr.store_id);
    out.set_role(metapb::PeerRole::from_i32(repr.role).unwrap_or(metapb::PeerRole::Voter));
    out.set_is_witness(repr.is_witness);
    Some(out)
}
