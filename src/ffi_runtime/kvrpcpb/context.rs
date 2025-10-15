use std::os::raw::c_char;
use std::ptr;

use crate::ffi_runtime::abi::{
    KvprotoBytesView, KvprotoSliceUint64T, KvprotoStringView, KvrpcpbContext,
    KvrpcpbResourcecontrolcontext, KvrpcpbSourcestmt,
};
use crate::ffi_runtime::arena::{bytes_from, string_from, u64_slice_from, Arena};
use crate::ffi_runtime::{metapb, resource_manager, tracepb};
use crate::kvrpcpb;
use protobuf::ProtobufEnum;

pub fn context_to_repr<'a>(arena: &'a mut Arena, src: &kvrpcpb::Context) -> &'a mut KvrpcpbContext {
    let mut repr = KvrpcpbContext {
        region_id: src.get_region_id(),
        region_epoch: ptr::null_mut(),
        peer: ptr::null_mut(),
        term: src.get_term(),
        priority: src.get_priority() as i32,
        isolation_level: src.get_isolation_level() as i32,
        not_fill_cache: src.get_not_fill_cache(),
        sync_log: src.get_sync_log(),
        record_time_stat: src.get_record_time_stat(),
        record_scan_stat: src.get_record_scan_stat(),
        replica_read: src.get_replica_read(),
        resolved_locks: KvprotoSliceUint64T {
            data: ptr::null_mut(),
            len: 0,
            cap: 0,
        },
        max_execution_duration_ms: src.get_max_execution_duration_ms(),
        applied_index: src.get_applied_index(),
        task_id: src.get_task_id(),
        stale_read: src.get_stale_read(),
        resource_group_tag: KvprotoBytesView {
            data: ptr::null_mut(),
            len: 0,
        },
        disk_full_opt: src.get_disk_full_opt() as i32,
        is_retry_request: src.get_is_retry_request(),
        api_version: src.get_api_version() as i32,
        committed_locks: KvprotoSliceUint64T {
            data: ptr::null_mut(),
            len: 0,
            cap: 0,
        },
        trace_context: ptr::null_mut(),
        request_source: KvprotoStringView {
            data: ptr::null(),
            len: 0,
        },
        txn_source: src.get_txn_source(),
        busy_threshold_ms: src.get_busy_threshold_ms(),
        resource_control_context: ptr::null_mut(),
        keyspace_name: KvprotoStringView {
            data: ptr::null(),
            len: 0,
        },
        keyspace_id: src.get_keyspace_id(),
        buckets_version: src.get_buckets_version(),
        source_stmt: ptr::null_mut(),
        cluster_id: src.get_cluster_id(),
    };

    if src.has_region_epoch() {
        let epoch = metapb::region_epoch_to_repr(arena, src.get_region_epoch());
        repr.region_epoch = epoch as *mut _;
    }
    if src.has_peer() {
        let peer = metapb::peer_to_repr(arena, src.get_peer());
        repr.peer = peer as *mut _;
    }
    let (resolved_ptr, resolved_len) = arena.alloc_u64_slice(src.get_resolved_locks());
    repr.resolved_locks.data = resolved_ptr;
    repr.resolved_locks.len = resolved_len;
    repr.resolved_locks.cap = resolved_len;
    let (tag_ptr, tag_len) = arena.alloc_bytes(src.get_resource_group_tag());
    repr.resource_group_tag.data = tag_ptr;
    repr.resource_group_tag.len = tag_len;
    let (committed_ptr, committed_len) = arena.alloc_u64_slice(src.get_committed_locks());
    repr.committed_locks.data = committed_ptr;
    repr.committed_locks.len = committed_len;
    repr.committed_locks.cap = committed_len;
    if src.has_trace_context() {
        let trace = tracepb::trace_context_to_repr(arena, src.get_trace_context());
        repr.trace_context = trace as *mut _;
    }
    let (source_ptr, source_len) = arena.alloc_string(src.get_request_source());
    repr.request_source.data = source_ptr as *const c_char;
    repr.request_source.len = source_len;
    if src.has_resource_control_context() {
        let rcc = resource_control_context_to_repr(arena, src.get_resource_control_context());
        repr.resource_control_context = rcc as *mut _;
    }
    let (ks_ptr, ks_len) = arena.alloc_string(src.get_keyspace_name());
    repr.keyspace_name.data = ks_ptr as *const c_char;
    repr.keyspace_name.len = ks_len;
    if src.has_source_stmt() {
        let stmt = source_stmt_to_repr(arena, src.get_source_stmt());
        repr.source_stmt = stmt as *mut _;
    }

    arena.alloc_struct(repr)
}

pub fn context_from_repr(repr: *const KvrpcpbContext) -> Option<kvrpcpb::Context> {
    if repr.is_null() {
        return None;
    }
    let repr = unsafe { &*repr };
    let mut ctx = kvrpcpb::Context::new();
    ctx.set_region_id(repr.region_id);
    ctx.set_term(repr.term);
    ctx.set_priority(kvrpcpb::CommandPri::from_i32(repr.priority).unwrap_or_default());
    ctx.set_isolation_level(
        kvrpcpb::IsolationLevel::from_i32(repr.isolation_level).unwrap_or_default(),
    );
    ctx.set_not_fill_cache(repr.not_fill_cache);
    ctx.set_sync_log(repr.sync_log);
    ctx.set_record_time_stat(repr.record_time_stat);
    ctx.set_record_scan_stat(repr.record_scan_stat);
    ctx.set_replica_read(repr.replica_read);
    ctx.set_resolved_locks(u64_slice_from(
        repr.resolved_locks.data as *const u64,
        repr.resolved_locks.len,
    ));
    ctx.set_max_execution_duration_ms(repr.max_execution_duration_ms);
    ctx.set_applied_index(repr.applied_index);
    ctx.set_task_id(repr.task_id);
    ctx.set_stale_read(repr.stale_read);
    ctx.set_resource_group_tag(bytes_from(
        repr.resource_group_tag.data as *const u8,
        repr.resource_group_tag.len,
    ));
    ctx.set_disk_full_opt(kvrpcpb::DiskFullOpt::from_i32(repr.disk_full_opt).unwrap_or_default());
    ctx.set_is_retry_request(repr.is_retry_request);
    ctx.set_api_version(
        kvrpcpb::ApiVersion::from_i32(repr.api_version).unwrap_or(kvrpcpb::ApiVersion::V1),
    );
    ctx.set_committed_locks(u64_slice_from(
        repr.committed_locks.data as *const u64,
        repr.committed_locks.len,
    ));
    ctx.set_request_source(string_from(
        repr.request_source.data as *const u8,
        repr.request_source.len,
    ));
    ctx.set_txn_source(repr.txn_source);
    ctx.set_busy_threshold_ms(repr.busy_threshold_ms);
    ctx.set_keyspace_name(string_from(
        repr.keyspace_name.data as *const u8,
        repr.keyspace_name.len,
    ));
    ctx.set_keyspace_id(repr.keyspace_id);
    ctx.set_buckets_version(repr.buckets_version);
    ctx.set_cluster_id(repr.cluster_id);

    if let Some(epoch) = metapb::region_epoch_from_repr(repr.region_epoch) {
        ctx.set_region_epoch(epoch);
    }
    if let Some(peer) = metapb::peer_from_repr(repr.peer) {
        ctx.set_peer(peer);
    }
    if let Some(trace) = tracepb::trace_context_from_repr(repr.trace_context) {
        ctx.set_trace_context(trace);
    }
    if let Some(rcc) = resource_control_context_from_repr(repr.resource_control_context) {
        ctx.set_resource_control_context(rcc);
    }
    if let Some(stmt) = source_stmt_from_repr(repr.source_stmt) {
        ctx.set_source_stmt(stmt);
    }

    Some(ctx)
}

fn resource_control_context_to_repr<'a>(
    arena: &'a mut Arena,
    src: &kvrpcpb::ResourceControlContext,
) -> &'a mut KvrpcpbResourcecontrolcontext {
    let mut repr = KvrpcpbResourcecontrolcontext {
        resource_group_name: KvprotoStringView {
            data: ptr::null(),
            len: 0,
        },
        penalty: ptr::null_mut(),
        override_priority: src.get_override_priority(),
    };
    let (ptr, len) = arena.alloc_string(src.get_resource_group_name());
    repr.resource_group_name.data = ptr as *const c_char;
    repr.resource_group_name.len = len;
    if src.has_penalty() {
        let penalty = resource_manager::consumption_to_repr(arena, src.get_penalty());
        repr.penalty = penalty as *mut _;
    }
    arena.alloc_struct(repr)
}

fn resource_control_context_from_repr(
    src: *const KvrpcpbResourcecontrolcontext,
) -> Option<kvrpcpb::ResourceControlContext> {
    if src.is_null() {
        return None;
    }
    let repr = unsafe { &*src };
    let mut out = kvrpcpb::ResourceControlContext::new();
    out.set_resource_group_name(string_from(
        repr.resource_group_name.data as *const u8,
        repr.resource_group_name.len,
    ));
    out.set_override_priority(repr.override_priority);
    if let Some(penalty) = resource_manager::consumption_from_repr(repr.penalty) {
        out.set_penalty(penalty);
    }
    Some(out)
}

fn source_stmt_to_repr<'a>(
    arena: &'a mut Arena,
    src: &kvrpcpb::SourceStmt,
) -> &'a mut KvrpcpbSourcestmt {
    let mut repr = KvrpcpbSourcestmt {
        start_ts: src.get_start_ts(),
        connection_id: src.get_connection_id(),
        stmt_id: src.get_stmt_id(),
        session_alias: KvprotoStringView {
            data: ptr::null(),
            len: 0,
        },
    };
    let (ptr, len) = arena.alloc_string(src.get_session_alias());
    repr.session_alias.data = ptr as *const c_char;
    repr.session_alias.len = len;
    arena.alloc_struct(repr)
}

fn source_stmt_from_repr(src: *const KvrpcpbSourcestmt) -> Option<kvrpcpb::SourceStmt> {
    if src.is_null() {
        return None;
    }
    let repr = unsafe { &*src };
    let mut out = kvrpcpb::SourceStmt::new();
    out.set_start_ts(repr.start_ts);
    out.set_connection_id(repr.connection_id);
    out.set_stmt_id(repr.stmt_id);
    out.set_session_alias(string_from(
        repr.session_alias.data as *const u8,
        repr.session_alias.len,
    ));
    Some(out)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::ffi_runtime::arena::Arena;
    use crate::metapb;
    use crate::resource_manager;
    use crate::tracepb;

    fn build_context() -> kvrpcpb::Context {
        let mut ctx = kvrpcpb::Context::new();
        ctx.set_region_id(42);
        let mut epoch = metapb::RegionEpoch::new();
        epoch.set_conf_ver(7);
        epoch.set_version(8);
        ctx.set_region_epoch(epoch);

        let mut peer = metapb::Peer::new();
        peer.set_id(9);
        peer.set_store_id(10);
        peer.set_role(metapb::PeerRole::Voter);
        peer.set_is_witness(true);
        ctx.set_peer(peer);

        ctx.set_term(11);
        ctx.set_priority(kvrpcpb::CommandPri::High);
        ctx.set_isolation_level(kvrpcpb::IsolationLevel::Si);
        ctx.set_not_fill_cache(true);
        ctx.set_sync_log(true);
        ctx.set_record_time_stat(true);
        ctx.set_record_scan_stat(true);
        ctx.set_replica_read(true);
        ctx.set_resolved_locks(vec![1, 2, 3]);
        ctx.set_max_execution_duration_ms(12);
        ctx.set_applied_index(13);
        ctx.set_task_id(14);
        ctx.set_stale_read(true);
        ctx.set_resource_group_tag(b"tag".to_vec());
        ctx.set_disk_full_opt(kvrpcpb::DiskFullOpt::AllowedOnAlmostFull);
        ctx.set_is_retry_request(true);
        ctx.set_api_version(kvrpcpb::ApiVersion::V2);
        ctx.set_committed_locks(vec![4, 5]);

        let mut trace = tracepb::TraceContext::new();
        let mut span = tracepb::RemoteParentSpan::new();
        span.set_trace_id(101);
        span.set_span_id(202);
        trace.mut_remote_parent_spans().push(span);
        trace.set_duration_threshold_ms(303);
        ctx.set_trace_context(trace);

        ctx.set_request_source("tidb".to_string());
        ctx.set_txn_source(15);
        ctx.set_busy_threshold_ms(16);

        let mut rcc = kvrpcpb::ResourceControlContext::new();
        rcc.set_resource_group_name("rg1".to_string());
        let mut penalty = resource_manager::Consumption::new();
        penalty.set_r_r_u(1.5);
        penalty.set_w_r_u(2.5);
        penalty.set_read_bytes(3.5);
        penalty.set_write_bytes(4.5);
        penalty.set_total_cpu_time_ms(5.5);
        penalty.set_sql_layer_cpu_time_ms(6.5);
        penalty.set_kv_read_rpc_count(7.5);
        penalty.set_kv_write_rpc_count(8.5);
        rcc.set_penalty(penalty);
        rcc.set_override_priority(321);
        ctx.set_resource_control_context(rcc);

        ctx.set_keyspace_name("ks".to_string());
        ctx.set_keyspace_id(17);
        ctx.set_buckets_version(18);

        let mut stmt = kvrpcpb::SourceStmt::new();
        stmt.set_start_ts(19);
        stmt.set_connection_id(20);
        stmt.set_stmt_id(21);
        stmt.set_session_alias("alias".to_string());
        ctx.set_source_stmt(stmt);

        ctx.set_cluster_id(22);
        ctx
    }

    #[test]
    fn round_trip_context() {
        let ctx = build_context();
        let mut arena = Arena::new();
        let repr = context_to_repr(&mut arena, &ctx);
        let decoded = context_from_repr(repr as *const _).expect("decoded context");

        assert_eq!(ctx.get_region_id(), decoded.get_region_id());
        assert_eq!(ctx.get_region_epoch(), decoded.get_region_epoch());
        assert_eq!(ctx.get_peer(), decoded.get_peer());
        assert_eq!(ctx.get_term(), decoded.get_term());
        assert_eq!(ctx.get_priority(), decoded.get_priority());
        assert_eq!(ctx.get_isolation_level(), decoded.get_isolation_level());
        assert_eq!(ctx.get_not_fill_cache(), decoded.get_not_fill_cache());
        assert_eq!(ctx.get_sync_log(), decoded.get_sync_log());
        assert_eq!(ctx.get_record_time_stat(), decoded.get_record_time_stat());
        assert_eq!(ctx.get_record_scan_stat(), decoded.get_record_scan_stat());
        assert_eq!(ctx.get_replica_read(), decoded.get_replica_read());
        assert_eq!(ctx.get_resolved_locks(), decoded.get_resolved_locks());
        assert_eq!(
            ctx.get_max_execution_duration_ms(),
            decoded.get_max_execution_duration_ms()
        );
        assert_eq!(ctx.get_applied_index(), decoded.get_applied_index());
        assert_eq!(ctx.get_task_id(), decoded.get_task_id());
        assert_eq!(ctx.get_stale_read(), decoded.get_stale_read());
        assert_eq!(
            ctx.get_resource_group_tag(),
            decoded.get_resource_group_tag()
        );
        assert_eq!(ctx.get_disk_full_opt(), decoded.get_disk_full_opt());
        assert_eq!(ctx.get_is_retry_request(), decoded.get_is_retry_request());
        assert_eq!(ctx.get_api_version(), decoded.get_api_version());
        assert_eq!(ctx.get_committed_locks(), decoded.get_committed_locks());
        assert_eq!(ctx.get_trace_context(), decoded.get_trace_context());
        assert_eq!(ctx.get_request_source(), decoded.get_request_source());
        assert_eq!(ctx.get_txn_source(), decoded.get_txn_source());
        assert_eq!(ctx.get_busy_threshold_ms(), decoded.get_busy_threshold_ms());
        assert_eq!(
            ctx.get_resource_control_context(),
            decoded.get_resource_control_context()
        );
        assert_eq!(ctx.get_keyspace_name(), decoded.get_keyspace_name());
        assert_eq!(ctx.get_keyspace_id(), decoded.get_keyspace_id());
        assert_eq!(ctx.get_buckets_version(), decoded.get_buckets_version());
        assert_eq!(ctx.get_source_stmt(), decoded.get_source_stmt());
        assert_eq!(ctx.get_cluster_id(), decoded.get_cluster_id());
    }
}
