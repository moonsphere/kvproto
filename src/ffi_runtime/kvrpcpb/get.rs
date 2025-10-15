use std::ptr;

use protobuf::ProtobufEnum;

use crate::ffi_runtime::abi::{
    KvprotoBytesView, KvprotoSliceKvprotoBytesView, KvprotoStringView, KvrpcpbAlreadyexist,
    KvrpcpbAssertionfailed, KvrpcpbCommittsexpired, KvrpcpbCommittstoolarge, KvrpcpbExecdetailsv2,
    KvrpcpbGetrequest, KvrpcpbGetresponse, KvrpcpbKeyerror, KvrpcpbLockinfo,
    KvrpcpbPrimarymismatch, KvrpcpbTimedetail, KvrpcpbTimedetailv2, KvrpcpbTxnlocknotfound,
    KvrpcpbTxnnotfound, KvrpcpbWriteconflict,
};
use crate::ffi_runtime::arena::{bytes_from, string_from, Arena};
use crate::ffi_runtime::kvrpcpb::context::{context_from_repr, context_to_repr};
use crate::kvrpcpb;

pub fn get_request_to_repr<'a>(
    arena: &'a mut Arena,
    src: &kvrpcpb::GetRequest,
) -> &'a mut KvrpcpbGetrequest {
    let mut repr = KvrpcpbGetrequest {
        context: ptr::null_mut(),
        key: KvprotoBytesView {
            data: ptr::null_mut(),
            len: 0,
        },
        version: src.get_version(),
    };

    if src.has_context() {
        repr.context = context_to_repr(arena, src.get_context()) as *mut _;
    }
    if !src.get_key().is_empty() {
        let (ptr, len) = arena.alloc_bytes(src.get_key());
        repr.key = KvprotoBytesView { data: ptr, len };
    }

    arena.alloc_struct(repr)
}

pub fn get_request_from_repr(src: *const KvrpcpbGetrequest) -> Option<kvrpcpb::GetRequest> {
    if src.is_null() {
        return None;
    }
    let repr = unsafe { &*src };
    let mut out = kvrpcpb::GetRequest::new();
    if let Some(context) = context_from_repr(repr.context) {
        out.set_context(context);
    }
    out.set_key(bytes_from(repr.key.data, repr.key.len));
    out.set_version(repr.version);
    Some(out)
}

pub fn get_response_to_repr<'a>(
    arena: &'a mut Arena,
    src: &kvrpcpb::GetResponse,
) -> &'a mut KvrpcpbGetresponse {
    let mut repr = KvrpcpbGetresponse {
        region_error: ptr::null_mut(),
        error: ptr::null_mut(),
        value: KvprotoBytesView {
            data: ptr::null_mut(),
            len: 0,
        },
        not_found: src.get_not_found(),
        exec_details_v2: ptr::null_mut(),
    };

    if src.has_error() {
        repr.error = key_error_to_repr(arena, src.get_error()) as *mut _;
    }
    if !src.get_value().is_empty() {
        let (ptr, len) = arena.alloc_bytes(src.get_value());
        repr.value = KvprotoBytesView { data: ptr, len };
    }
    if src.has_exec_details_v2() {
        repr.exec_details_v2 = exec_details_v2_to_repr(arena, src.get_exec_details_v2()) as *mut _;
    }

    arena.alloc_struct(repr)
}

pub fn get_response_from_repr(src: *const KvrpcpbGetresponse) -> Option<kvrpcpb::GetResponse> {
    if src.is_null() {
        return None;
    }
    let repr = unsafe { &*src };
    let mut out = kvrpcpb::GetResponse::new();
    if let Some(error) = key_error_from_repr(repr.error) {
        out.set_error(error);
    }
    out.set_value(bytes_from(repr.value.data, repr.value.len));
    out.set_not_found(repr.not_found);
    if let Some(details) = exec_details_v2_from_repr(repr.exec_details_v2) {
        out.set_exec_details_v2(details);
    }
    Some(out)
}

fn exec_details_v2_to_repr<'a>(
    arena: &'a mut Arena,
    src: &kvrpcpb::ExecDetailsV2,
) -> &'a mut KvrpcpbExecdetailsv2 {
    let mut repr = KvrpcpbExecdetailsv2 {
        time_detail: ptr::null_mut(),
        scan_detail_v2: ptr::null_mut(),
        write_detail: ptr::null_mut(),
        time_detail_v2: ptr::null_mut(),
    };
    if src.has_time_detail() {
        repr.time_detail = time_detail_to_repr(arena, src.get_time_detail()) as *mut _;
    }
    if src.has_scan_detail_v2() {
        repr.scan_detail_v2 = scan_detail_v2_to_repr(arena, src.get_scan_detail_v2()) as *mut _;
    }
    if src.has_write_detail() {
        repr.write_detail = write_detail_to_repr(arena, src.get_write_detail()) as *mut _;
    }
    if src.has_time_detail_v2() {
        repr.time_detail_v2 = time_detail_v2_to_repr(arena, src.get_time_detail_v2()) as *mut _;
    }
    arena.alloc_struct(repr)
}

fn exec_details_v2_from_repr(src: *const KvrpcpbExecdetailsv2) -> Option<kvrpcpb::ExecDetailsV2> {
    if src.is_null() {
        return None;
    }
    let repr = unsafe { &*src };
    let mut out = kvrpcpb::ExecDetailsV2::new();
    if let Some(td) = time_detail_from_repr(repr.time_detail) {
        out.set_time_detail(td);
    }
    if let Some(sd) = scan_detail_v2_from_repr(repr.scan_detail_v2) {
        out.set_scan_detail_v2(sd);
    }
    if let Some(wd) = write_detail_from_repr(repr.write_detail) {
        out.set_write_detail(wd);
    }
    if let Some(td2) = time_detail_v2_from_repr(repr.time_detail_v2) {
        out.set_time_detail_v2(td2);
    }
    Some(out)
}

fn time_detail_to_repr<'a>(
    arena: &'a mut Arena,
    src: &kvrpcpb::TimeDetail,
) -> &'a mut KvrpcpbTimedetail {
    arena.alloc_struct(KvrpcpbTimedetail {
        wait_wall_time_ms: src.get_wait_wall_time_ms(),
        process_wall_time_ms: src.get_process_wall_time_ms(),
        kv_read_wall_time_ms: src.get_kv_read_wall_time_ms(),
        total_rpc_wall_time_ns: src.get_total_rpc_wall_time_ns(),
    })
}

fn time_detail_from_repr(src: *const KvrpcpbTimedetail) -> Option<kvrpcpb::TimeDetail> {
    if src.is_null() {
        return None;
    }
    let repr = unsafe { &*src };
    let mut out = kvrpcpb::TimeDetail::new();
    out.set_wait_wall_time_ms(repr.wait_wall_time_ms);
    out.set_process_wall_time_ms(repr.process_wall_time_ms);
    out.set_kv_read_wall_time_ms(repr.kv_read_wall_time_ms);
    out.set_total_rpc_wall_time_ns(repr.total_rpc_wall_time_ns);
    Some(out)
}

fn time_detail_v2_to_repr<'a>(
    arena: &'a mut Arena,
    src: &kvrpcpb::TimeDetailV2,
) -> &'a mut KvrpcpbTimedetailv2 {
    arena.alloc_struct(KvrpcpbTimedetailv2 {
        wait_wall_time_ns: src.get_wait_wall_time_ns(),
        process_wall_time_ns: src.get_process_wall_time_ns(),
        process_suspend_wall_time_ns: src.get_process_suspend_wall_time_ns(),
        kv_read_wall_time_ns: src.get_kv_read_wall_time_ns(),
        total_rpc_wall_time_ns: src.get_total_rpc_wall_time_ns(),
        kv_grpc_process_time_ns: src.get_kv_grpc_process_time_ns(),
        kv_grpc_wait_time_ns: src.get_kv_grpc_wait_time_ns(),
    })
}

fn time_detail_v2_from_repr(src: *const KvrpcpbTimedetailv2) -> Option<kvrpcpb::TimeDetailV2> {
    if src.is_null() {
        return None;
    }
    let repr = unsafe { &*src };
    let mut out = kvrpcpb::TimeDetailV2::new();
    out.set_wait_wall_time_ns(repr.wait_wall_time_ns);
    out.set_process_wall_time_ns(repr.process_wall_time_ns);
    out.set_process_suspend_wall_time_ns(repr.process_suspend_wall_time_ns);
    out.set_kv_read_wall_time_ns(repr.kv_read_wall_time_ns);
    out.set_total_rpc_wall_time_ns(repr.total_rpc_wall_time_ns);
    out.set_kv_grpc_process_time_ns(repr.kv_grpc_process_time_ns);
    out.set_kv_grpc_wait_time_ns(repr.kv_grpc_wait_time_ns);
    Some(out)
}

fn scan_detail_v2_to_repr<'a>(
    arena: &'a mut Arena,
    src: &kvrpcpb::ScanDetailV2,
) -> &'a mut crate::ffi_runtime::abi::KvrpcpbScandetailv2 {
    arena.alloc_struct(crate::ffi_runtime::abi::KvrpcpbScandetailv2 {
        processed_versions: src.get_processed_versions(),
        total_versions: src.get_total_versions(),
        rocksdb_delete_skipped_count: src.get_rocksdb_delete_skipped_count(),
        rocksdb_key_skipped_count: src.get_rocksdb_key_skipped_count(),
        rocksdb_block_cache_hit_count: src.get_rocksdb_block_cache_hit_count(),
        rocksdb_block_read_count: src.get_rocksdb_block_read_count(),
        rocksdb_block_read_byte: src.get_rocksdb_block_read_byte(),
        processed_versions_size: src.get_processed_versions_size(),
        rocksdb_block_read_nanos: src.get_rocksdb_block_read_nanos(),
        get_snapshot_nanos: src.get_get_snapshot_nanos(),
        read_index_propose_wait_nanos: src.get_read_index_propose_wait_nanos(),
        read_index_confirm_wait_nanos: src.get_read_index_confirm_wait_nanos(),
        read_pool_schedule_wait_nanos: src.get_read_pool_schedule_wait_nanos(),
    })
}

fn scan_detail_v2_from_repr(
    src: *const crate::ffi_runtime::abi::KvrpcpbScandetailv2,
) -> Option<kvrpcpb::ScanDetailV2> {
    if src.is_null() {
        return None;
    }
    let repr = unsafe { &*src };
    let mut out = kvrpcpb::ScanDetailV2::new();
    out.set_processed_versions(repr.processed_versions);
    out.set_total_versions(repr.total_versions);
    out.set_rocksdb_delete_skipped_count(repr.rocksdb_delete_skipped_count);
    out.set_rocksdb_key_skipped_count(repr.rocksdb_key_skipped_count);
    out.set_rocksdb_block_cache_hit_count(repr.rocksdb_block_cache_hit_count);
    out.set_rocksdb_block_read_count(repr.rocksdb_block_read_count);
    out.set_rocksdb_block_read_byte(repr.rocksdb_block_read_byte);
    out.set_processed_versions_size(repr.processed_versions_size);
    out.set_rocksdb_block_read_nanos(repr.rocksdb_block_read_nanos);
    out.set_get_snapshot_nanos(repr.get_snapshot_nanos);
    out.set_read_index_propose_wait_nanos(repr.read_index_propose_wait_nanos);
    out.set_read_index_confirm_wait_nanos(repr.read_index_confirm_wait_nanos);
    out.set_read_pool_schedule_wait_nanos(repr.read_pool_schedule_wait_nanos);
    Some(out)
}

fn write_detail_to_repr<'a>(
    arena: &'a mut Arena,
    src: &kvrpcpb::WriteDetail,
) -> &'a mut crate::ffi_runtime::abi::KvrpcpbWritedetail {
    arena.alloc_struct(crate::ffi_runtime::abi::KvrpcpbWritedetail {
        store_batch_wait_nanos: src.get_store_batch_wait_nanos(),
        propose_send_wait_nanos: src.get_propose_send_wait_nanos(),
        persist_log_nanos: src.get_persist_log_nanos(),
        raft_db_write_leader_wait_nanos: src.get_raft_db_write_leader_wait_nanos(),
        raft_db_sync_log_nanos: src.get_raft_db_sync_log_nanos(),
        raft_db_write_memtable_nanos: src.get_raft_db_write_memtable_nanos(),
        commit_log_nanos: src.get_commit_log_nanos(),
        apply_batch_wait_nanos: src.get_apply_batch_wait_nanos(),
        apply_log_nanos: src.get_apply_log_nanos(),
        apply_mutex_lock_nanos: src.get_apply_mutex_lock_nanos(),
        apply_write_leader_wait_nanos: src.get_apply_write_leader_wait_nanos(),
        apply_write_wal_nanos: src.get_apply_write_wal_nanos(),
        apply_write_memtable_nanos: src.get_apply_write_memtable_nanos(),
        latch_wait_nanos: src.get_latch_wait_nanos(),
        process_nanos: src.get_process_nanos(),
        throttle_nanos: src.get_throttle_nanos(),
        pessimistic_lock_wait_nanos: src.get_pessimistic_lock_wait_nanos(),
    })
}

fn write_detail_from_repr(
    src: *const crate::ffi_runtime::abi::KvrpcpbWritedetail,
) -> Option<kvrpcpb::WriteDetail> {
    if src.is_null() {
        return None;
    }
    let repr = unsafe { &*src };
    let mut out = kvrpcpb::WriteDetail::new();
    out.set_store_batch_wait_nanos(repr.store_batch_wait_nanos);
    out.set_propose_send_wait_nanos(repr.propose_send_wait_nanos);
    out.set_persist_log_nanos(repr.persist_log_nanos);
    out.set_raft_db_write_leader_wait_nanos(repr.raft_db_write_leader_wait_nanos);
    out.set_raft_db_sync_log_nanos(repr.raft_db_sync_log_nanos);
    out.set_raft_db_write_memtable_nanos(repr.raft_db_write_memtable_nanos);
    out.set_commit_log_nanos(repr.commit_log_nanos);
    out.set_apply_batch_wait_nanos(repr.apply_batch_wait_nanos);
    out.set_apply_log_nanos(repr.apply_log_nanos);
    out.set_apply_mutex_lock_nanos(repr.apply_mutex_lock_nanos);
    out.set_apply_write_leader_wait_nanos(repr.apply_write_leader_wait_nanos);
    out.set_apply_write_wal_nanos(repr.apply_write_wal_nanos);
    out.set_apply_write_memtable_nanos(repr.apply_write_memtable_nanos);
    out.set_latch_wait_nanos(repr.latch_wait_nanos);
    out.set_process_nanos(repr.process_nanos);
    out.set_throttle_nanos(repr.throttle_nanos);
    out.set_pessimistic_lock_wait_nanos(repr.pessimistic_lock_wait_nanos);
    Some(out)
}

fn key_error_to_repr<'a>(arena: &'a mut Arena, src: &kvrpcpb::KeyError) -> &'a mut KvrpcpbKeyerror {
    let mut repr = KvrpcpbKeyerror {
        locked: ptr::null_mut(),
        retryable: KvprotoStringView {
            data: ptr::null(),
            len: 0,
        },
        abort: KvprotoStringView {
            data: ptr::null(),
            len: 0,
        },
        conflict: ptr::null_mut(),
        already_exist: ptr::null_mut(),
        deadlock: ptr::null_mut(),
        commit_ts_expired: ptr::null_mut(),
        txn_not_found: ptr::null_mut(),
        commit_ts_too_large: ptr::null_mut(),
        assertion_failed: ptr::null_mut(),
        primary_mismatch: ptr::null_mut(),
        txn_lock_not_found: ptr::null_mut(),
        debug_info: ptr::null_mut(),
    };
    if src.has_locked() {
        repr.locked = lock_info_to_repr(arena, src.get_locked()) as *mut _;
    }
    if !src.get_retryable().is_empty() {
        let (ptr, len) = arena.alloc_string(src.get_retryable());
        repr.retryable = KvprotoStringView {
            data: ptr as *const i8,
            len,
        };
    }
    if !src.get_abort().is_empty() {
        let (ptr, len) = arena.alloc_string(src.get_abort());
        repr.abort = KvprotoStringView {
            data: ptr as *const i8,
            len,
        };
    }
    if src.has_conflict() {
        repr.conflict = write_conflict_to_repr(arena, src.get_conflict()) as *mut _;
    }
    if src.has_already_exist() {
        repr.already_exist = already_exist_to_repr(arena, src.get_already_exist()) as *mut _;
    }
    if src.has_commit_ts_expired() {
        repr.commit_ts_expired =
            commit_ts_expired_to_repr(arena, src.get_commit_ts_expired()) as *mut _;
    }
    if src.has_txn_not_found() {
        repr.txn_not_found = txn_not_found_to_repr(arena, src.get_txn_not_found()) as *mut _;
    }
    if src.has_commit_ts_too_large() {
        repr.commit_ts_too_large =
            commit_ts_too_large_to_repr(arena, src.get_commit_ts_too_large()) as *mut _;
    }
    if src.has_assertion_failed() {
        repr.assertion_failed =
            assertion_failed_to_repr(arena, src.get_assertion_failed()) as *mut _;
    }
    if src.has_primary_mismatch() {
        repr.primary_mismatch =
            primary_mismatch_to_repr(arena, src.get_primary_mismatch()) as *mut _;
    }
    if src.has_txn_lock_not_found() {
        repr.txn_lock_not_found =
            txn_lock_not_found_to_repr(arena, src.get_txn_lock_not_found()) as *mut _;
    }
    arena.alloc_struct(repr)
}

fn key_error_from_repr(src: *const KvrpcpbKeyerror) -> Option<kvrpcpb::KeyError> {
    if src.is_null() {
        return None;
    }
    let repr = unsafe { &*src };
    let mut out = kvrpcpb::KeyError::new();
    if let Some(lock) = lock_info_from_repr(repr.locked) {
        out.set_locked(lock);
    }
    out.set_retryable(string_from(
        repr.retryable.data as *const u8,
        repr.retryable.len,
    ));
    out.set_abort(string_from(repr.abort.data as *const u8, repr.abort.len));
    if let Some(conflict) = write_conflict_from_repr(repr.conflict) {
        out.set_conflict(conflict);
    }
    if let Some(existing) = already_exist_from_repr(repr.already_exist) {
        out.set_already_exist(existing);
    }
    if let Some(expired) = commit_ts_expired_from_repr(repr.commit_ts_expired) {
        out.set_commit_ts_expired(expired);
    }
    if let Some(not_found) = txn_not_found_from_repr(repr.txn_not_found) {
        out.set_txn_not_found(not_found);
    }
    if let Some(too_large) = commit_ts_too_large_from_repr(repr.commit_ts_too_large) {
        out.set_commit_ts_too_large(too_large);
    }
    if let Some(assertion) = assertion_failed_from_repr(repr.assertion_failed) {
        out.set_assertion_failed(assertion);
    }
    if let Some(primary) = primary_mismatch_from_repr(repr.primary_mismatch) {
        out.set_primary_mismatch(primary);
    }
    if let Some(txn_lock) = txn_lock_not_found_from_repr(repr.txn_lock_not_found) {
        out.set_txn_lock_not_found(txn_lock);
    }
    Some(out)
}

fn lock_info_to_repr<'a>(arena: &'a mut Arena, src: &kvrpcpb::LockInfo) -> &'a mut KvrpcpbLockinfo {
    let mut repr = KvrpcpbLockinfo {
        primary_lock: KvprotoBytesView {
            data: ptr::null_mut(),
            len: 0,
        },
        lock_version: src.get_lock_version(),
        key: KvprotoBytesView {
            data: ptr::null_mut(),
            len: 0,
        },
        lock_ttl: src.get_lock_ttl(),
        txn_size: src.get_txn_size(),
        lock_type: src.get_lock_type().value(),
        lock_for_update_ts: src.get_lock_for_update_ts(),
        use_async_commit: src.get_use_async_commit(),
        min_commit_ts: src.get_min_commit_ts(),
        secondaries: KvprotoSliceKvprotoBytesView {
            data: ptr::null_mut(),
            len: 0,
            cap: 0,
        },
        duration_to_last_update_ms: src.get_duration_to_last_update_ms(),
        is_txn_file: src.get_is_txn_file(),
    };
    if !src.get_primary_lock().is_empty() {
        let (ptr, len) = arena.alloc_bytes(src.get_primary_lock());
        repr.primary_lock = KvprotoBytesView { data: ptr, len };
    }
    if !src.get_key().is_empty() {
        let (ptr, len) = arena.alloc_bytes(src.get_key());
        repr.key = KvprotoBytesView { data: ptr, len };
    }
    if !src.get_secondaries().is_empty() {
        let mut views = Vec::with_capacity(src.get_secondaries().len());
        for secondary in src.get_secondaries() {
            if secondary.is_empty() {
                continue;
            }
            let (ptr, len) = arena.alloc_bytes(secondary);
            views.push(KvprotoBytesView { data: ptr, len });
        }
        let (ptr, len) = arena.alloc_vec(views);
        repr.secondaries.data = ptr;
        repr.secondaries.len = len;
        repr.secondaries.cap = len;
    }
    arena.alloc_struct(repr)
}

fn lock_info_from_repr(src: *const KvrpcpbLockinfo) -> Option<kvrpcpb::LockInfo> {
    if src.is_null() {
        return None;
    }
    let repr = unsafe { &*src };
    let mut out = kvrpcpb::LockInfo::new();
    out.set_primary_lock(bytes_from(repr.primary_lock.data, repr.primary_lock.len));
    out.set_lock_version(repr.lock_version);
    out.set_key(bytes_from(repr.key.data, repr.key.len));
    out.set_lock_ttl(repr.lock_ttl);
    out.set_txn_size(repr.txn_size);
    out.set_lock_type(kvrpcpb::Op::from_i32(repr.lock_type).unwrap_or(kvrpcpb::Op::Put));
    out.set_lock_for_update_ts(repr.lock_for_update_ts);
    out.set_use_async_commit(repr.use_async_commit);
    out.set_min_commit_ts(repr.min_commit_ts);
    if !repr.secondaries.data.is_null() && repr.secondaries.len > 0 {
        let slice =
            unsafe { std::slice::from_raw_parts(repr.secondaries.data, repr.secondaries.len) };
        let mut secondaries = Vec::with_capacity(slice.len());
        for view in slice {
            secondaries.push(bytes_from(view.data, view.len));
        }
        out.set_secondaries(secondaries.into());
    }
    out.set_duration_to_last_update_ms(repr.duration_to_last_update_ms);
    out.set_is_txn_file(repr.is_txn_file);
    Some(out)
}

fn write_conflict_to_repr<'a>(
    arena: &'a mut Arena,
    src: &kvrpcpb::WriteConflict,
) -> &'a mut KvrpcpbWriteconflict {
    let mut repr = KvrpcpbWriteconflict {
        start_ts: src.get_start_ts(),
        conflict_ts: src.get_conflict_ts(),
        key: KvprotoBytesView {
            data: ptr::null_mut(),
            len: 0,
        },
        primary: KvprotoBytesView {
            data: ptr::null_mut(),
            len: 0,
        },
        conflict_commit_ts: src.get_conflict_commit_ts(),
        reason: src.get_reason().value(),
    };
    if !src.get_key().is_empty() {
        let (ptr, len) = arena.alloc_bytes(src.get_key());
        repr.key = KvprotoBytesView { data: ptr, len };
    }
    if !src.get_primary().is_empty() {
        let (ptr, len) = arena.alloc_bytes(src.get_primary());
        repr.primary = KvprotoBytesView { data: ptr, len };
    }
    arena.alloc_struct(repr)
}

fn write_conflict_from_repr(src: *const KvrpcpbWriteconflict) -> Option<kvrpcpb::WriteConflict> {
    if src.is_null() {
        return None;
    }
    let repr = unsafe { &*src };
    let mut out = kvrpcpb::WriteConflict::new();
    out.set_start_ts(repr.start_ts);
    out.set_conflict_ts(repr.conflict_ts);
    out.set_key(bytes_from(repr.key.data, repr.key.len));
    out.set_primary(bytes_from(repr.primary.data, repr.primary.len));
    out.set_conflict_commit_ts(repr.conflict_commit_ts);
    out.set_reason(
        kvrpcpb::WriteConflictReason::from_i32(repr.reason)
            .unwrap_or(kvrpcpb::WriteConflictReason::Unknown),
    );
    Some(out)
}

fn already_exist_to_repr<'a>(
    arena: &'a mut Arena,
    src: &kvrpcpb::AlreadyExist,
) -> &'a mut KvrpcpbAlreadyexist {
    let mut repr = KvrpcpbAlreadyexist {
        key: KvprotoBytesView {
            data: ptr::null_mut(),
            len: 0,
        },
    };
    if !src.get_key().is_empty() {
        let (ptr, len) = arena.alloc_bytes(src.get_key());
        repr.key = KvprotoBytesView { data: ptr, len };
    }
    arena.alloc_struct(repr)
}

fn already_exist_from_repr(src: *const KvrpcpbAlreadyexist) -> Option<kvrpcpb::AlreadyExist> {
    if src.is_null() {
        return None;
    }
    let repr = unsafe { &*src };
    let mut out = kvrpcpb::AlreadyExist::new();
    out.set_key(bytes_from(repr.key.data, repr.key.len));
    Some(out)
}

fn commit_ts_expired_to_repr<'a>(
    arena: &'a mut Arena,
    src: &kvrpcpb::CommitTsExpired,
) -> &'a mut KvrpcpbCommittsexpired {
    let mut repr = KvrpcpbCommittsexpired {
        start_ts: src.get_start_ts(),
        attempted_commit_ts: src.get_attempted_commit_ts(),
        key: KvprotoBytesView {
            data: ptr::null_mut(),
            len: 0,
        },
        min_commit_ts: src.get_min_commit_ts(),
    };
    if !src.get_key().is_empty() {
        let (ptr, len) = arena.alloc_bytes(src.get_key());
        repr.key = KvprotoBytesView { data: ptr, len };
    }
    arena.alloc_struct(repr)
}

fn commit_ts_expired_from_repr(
    src: *const KvrpcpbCommittsexpired,
) -> Option<kvrpcpb::CommitTsExpired> {
    if src.is_null() {
        return None;
    }
    let repr = unsafe { &*src };
    let mut out = kvrpcpb::CommitTsExpired::new();
    out.set_start_ts(repr.start_ts);
    out.set_attempted_commit_ts(repr.attempted_commit_ts);
    out.set_key(bytes_from(repr.key.data, repr.key.len));
    out.set_min_commit_ts(repr.min_commit_ts);
    Some(out)
}

fn txn_not_found_to_repr<'a>(
    arena: &'a mut Arena,
    src: &kvrpcpb::TxnNotFound,
) -> &'a mut KvrpcpbTxnnotfound {
    let mut repr = KvrpcpbTxnnotfound {
        start_ts: src.get_start_ts(),
        primary_key: KvprotoBytesView {
            data: ptr::null_mut(),
            len: 0,
        },
    };
    if !src.get_primary_key().is_empty() {
        let (ptr, len) = arena.alloc_bytes(src.get_primary_key());
        repr.primary_key = KvprotoBytesView { data: ptr, len };
    }
    arena.alloc_struct(repr)
}

fn txn_not_found_from_repr(src: *const KvrpcpbTxnnotfound) -> Option<kvrpcpb::TxnNotFound> {
    if src.is_null() {
        return None;
    }
    let repr = unsafe { &*src };
    let mut out = kvrpcpb::TxnNotFound::new();
    out.set_start_ts(repr.start_ts);
    out.set_primary_key(bytes_from(repr.primary_key.data, repr.primary_key.len));
    Some(out)
}

fn commit_ts_too_large_to_repr<'a>(
    arena: &'a mut Arena,
    src: &kvrpcpb::CommitTsTooLarge,
) -> &'a mut KvrpcpbCommittstoolarge {
    arena.alloc_struct(KvrpcpbCommittstoolarge {
        commit_ts: src.get_commit_ts(),
    })
}

fn commit_ts_too_large_from_repr(
    src: *const KvrpcpbCommittstoolarge,
) -> Option<kvrpcpb::CommitTsTooLarge> {
    if src.is_null() {
        return None;
    }
    let repr = unsafe { &*src };
    let mut out = kvrpcpb::CommitTsTooLarge::new();
    out.set_commit_ts(repr.commit_ts);
    Some(out)
}

fn assertion_failed_to_repr<'a>(
    arena: &'a mut Arena,
    src: &kvrpcpb::AssertionFailed,
) -> &'a mut KvrpcpbAssertionfailed {
    let mut repr = KvrpcpbAssertionfailed {
        start_ts: src.get_start_ts(),
        key: KvprotoBytesView {
            data: ptr::null_mut(),
            len: 0,
        },
        assertion: src.get_assertion().value(),
        existing_start_ts: src.get_existing_start_ts(),
        existing_commit_ts: src.get_existing_commit_ts(),
    };
    if !src.get_key().is_empty() {
        let (ptr, len) = arena.alloc_bytes(src.get_key());
        repr.key = KvprotoBytesView { data: ptr, len };
    }
    arena.alloc_struct(repr)
}

fn assertion_failed_from_repr(
    src: *const KvrpcpbAssertionfailed,
) -> Option<kvrpcpb::AssertionFailed> {
    if src.is_null() {
        return None;
    }
    let repr = unsafe { &*src };
    let mut out = kvrpcpb::AssertionFailed::new();
    out.set_start_ts(repr.start_ts);
    out.set_key(bytes_from(repr.key.data, repr.key.len));
    out.set_assertion(
        kvrpcpb::Assertion::from_i32(repr.assertion).unwrap_or(kvrpcpb::Assertion::None),
    );
    out.set_existing_start_ts(repr.existing_start_ts);
    out.set_existing_commit_ts(repr.existing_commit_ts);
    Some(out)
}

fn primary_mismatch_to_repr<'a>(
    arena: &'a mut Arena,
    src: &kvrpcpb::PrimaryMismatch,
) -> &'a mut KvrpcpbPrimarymismatch {
    let mut repr = KvrpcpbPrimarymismatch {
        lock_info: ptr::null_mut(),
    };
    if src.has_lock_info() {
        repr.lock_info = lock_info_to_repr(arena, src.get_lock_info()) as *mut _;
    }
    arena.alloc_struct(repr)
}

fn primary_mismatch_from_repr(
    src: *const KvrpcpbPrimarymismatch,
) -> Option<kvrpcpb::PrimaryMismatch> {
    if src.is_null() {
        return None;
    }
    let repr = unsafe { &*src };
    let mut out = kvrpcpb::PrimaryMismatch::new();
    if let Some(lock) = lock_info_from_repr(repr.lock_info) {
        out.set_lock_info(lock);
    }
    Some(out)
}

fn txn_lock_not_found_to_repr<'a>(
    arena: &'a mut Arena,
    src: &kvrpcpb::TxnLockNotFound,
) -> &'a mut KvrpcpbTxnlocknotfound {
    let mut repr = KvrpcpbTxnlocknotfound {
        key: KvprotoBytesView {
            data: ptr::null_mut(),
            len: 0,
        },
    };
    if !src.get_key().is_empty() {
        let (ptr, len) = arena.alloc_bytes(src.get_key());
        repr.key = KvprotoBytesView { data: ptr, len };
    }
    arena.alloc_struct(repr)
}

fn txn_lock_not_found_from_repr(
    src: *const KvrpcpbTxnlocknotfound,
) -> Option<kvrpcpb::TxnLockNotFound> {
    if src.is_null() {
        return None;
    }
    let repr = unsafe { &*src };
    let mut out = kvrpcpb::TxnLockNotFound::new();
    out.set_key(bytes_from(repr.key.data, repr.key.len));
    Some(out)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::ffi_runtime::arena::Arena;
    use crate::resource_manager;
    use crate::tracepb;

    fn build_context() -> kvrpcpb::Context {
        let mut ctx = kvrpcpb::Context::new();
        ctx.set_region_id(42);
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
        let mut span1 = tracepb::RemoteParentSpan::new();
        span1.set_trace_id(1001);
        span1.set_span_id(2002);
        trace.mut_remote_parent_spans().push(span1);
        trace.set_duration_threshold_ms(250);
        ctx.set_trace_context(trace);

        ctx.set_request_source("tidb".to_string());
        ctx.set_txn_source(15);
        ctx.set_busy_threshold_ms(16);

        let mut rcc = kvrpcpb::ResourceControlContext::new();
        rcc.set_resource_group_name("rg".to_string());
        let mut penalty = resource_manager::Consumption::new();
        penalty.set_r_r_u(1.5);
        penalty.set_w_r_u(2.5);
        penalty.set_read_bytes(3.5);
        penalty.set_write_bytes(4.5);
        penalty.set_total_cpu_time_ms(5.5);
        penalty.set_sql_layer_cpu_time_ms(6.5);
        penalty.set_kv_read_rpc_count(7.5);
        penalty.set_kv_write_rpc_count(8.5);
        penalty.set_read_cross_az_traffic_bytes(9);
        penalty.set_write_cross_az_traffic_bytes(10);
        rcc.set_penalty(penalty);
        rcc.set_override_priority(99);
        ctx.set_resource_control_context(rcc);

        ctx.set_keyspace_name("ks".to_string());
        ctx.set_keyspace_id(17);
        ctx.set_buckets_version(18);
        let mut stmt = kvrpcpb::SourceStmt::new();
        stmt.set_start_ts(20);
        stmt.set_connection_id(21);
        stmt.set_stmt_id(22);
        stmt.set_session_alias("alias".to_string());
        ctx.set_source_stmt(stmt);
        ctx.set_cluster_id(19);
        ctx
    }

    fn build_exec_details() -> kvrpcpb::ExecDetailsV2 {
        let mut details = kvrpcpb::ExecDetailsV2::new();
        let mut td = kvrpcpb::TimeDetail::new();
        td.set_wait_wall_time_ms(1);
        td.set_process_wall_time_ms(2);
        td.set_kv_read_wall_time_ms(3);
        td.set_total_rpc_wall_time_ns(4);
        details.set_time_detail(td);

        let mut sd = kvrpcpb::ScanDetailV2::new();
        sd.set_processed_versions(10);
        sd.set_total_versions(11);
        sd.set_rocksdb_delete_skipped_count(12);
        sd.set_rocksdb_key_skipped_count(13);
        sd.set_rocksdb_block_cache_hit_count(14);
        sd.set_rocksdb_block_read_count(15);
        sd.set_rocksdb_block_read_byte(16);
        sd.set_processed_versions_size(17);
        sd.set_rocksdb_block_read_nanos(18);
        sd.set_get_snapshot_nanos(19);
        sd.set_read_index_propose_wait_nanos(20);
        sd.set_read_index_confirm_wait_nanos(21);
        sd.set_read_pool_schedule_wait_nanos(22);
        details.set_scan_detail_v2(sd);

        let mut wd = kvrpcpb::WriteDetail::new();
        wd.set_store_batch_wait_nanos(30);
        wd.set_propose_send_wait_nanos(31);
        wd.set_persist_log_nanos(32);
        wd.set_raft_db_write_leader_wait_nanos(33);
        wd.set_raft_db_sync_log_nanos(34);
        wd.set_raft_db_write_memtable_nanos(35);
        wd.set_commit_log_nanos(36);
        wd.set_apply_batch_wait_nanos(37);
        wd.set_apply_log_nanos(38);
        wd.set_apply_mutex_lock_nanos(39);
        wd.set_apply_write_leader_wait_nanos(40);
        wd.set_apply_write_wal_nanos(41);
        wd.set_apply_write_memtable_nanos(42);
        wd.set_latch_wait_nanos(43);
        wd.set_process_nanos(44);
        wd.set_throttle_nanos(45);
        wd.set_pessimistic_lock_wait_nanos(46);
        details.set_write_detail(wd);

        let mut td2 = kvrpcpb::TimeDetailV2::new();
        td2.set_wait_wall_time_ns(50);
        td2.set_process_wall_time_ns(51);
        td2.set_process_suspend_wall_time_ns(52);
        td2.set_kv_read_wall_time_ns(53);
        td2.set_total_rpc_wall_time_ns(54);
        td2.set_kv_grpc_process_time_ns(55);
        td2.set_kv_grpc_wait_time_ns(56);
        details.set_time_detail_v2(td2);
        details
    }

    fn build_key_error() -> kvrpcpb::KeyError {
        let mut err = kvrpcpb::KeyError::new();
        let mut lock = kvrpcpb::LockInfo::new();
        lock.set_primary_lock(b"primary".to_vec());
        lock.set_lock_version(101);
        lock.set_key(b"key".to_vec());
        lock.set_lock_ttl(102);
        lock.set_txn_size(103);
        lock.set_lock_type(kvrpcpb::Op::Put);
        lock.set_lock_for_update_ts(104);
        lock.set_use_async_commit(true);
        lock.set_min_commit_ts(105);
        lock.set_secondaries(vec![b"s1".to_vec(), b"s2".to_vec()].into());
        lock.set_duration_to_last_update_ms(106);
        lock.set_is_txn_file(true);
        err.set_locked(lock);
        err.set_retryable("retry".to_string());
        err.set_abort("abort".to_string());

        let mut conflict = kvrpcpb::WriteConflict::new();
        conflict.set_start_ts(200);
        conflict.set_conflict_ts(201);
        conflict.set_key(b"ckey".to_vec());
        conflict.set_primary(b"cprimary".to_vec());
        conflict.set_conflict_commit_ts(202);
        conflict.set_reason(kvrpcpb::WriteConflictReason::PessimisticRetry);
        err.set_conflict(conflict);

        let mut exist = kvrpcpb::AlreadyExist::new();
        exist.set_key(b"dup".to_vec());
        err.set_already_exist(exist);

        let mut expired = kvrpcpb::CommitTsExpired::new();
        expired.set_start_ts(300);
        expired.set_attempted_commit_ts(301);
        expired.set_key(b"ekey".to_vec());
        expired.set_min_commit_ts(302);
        err.set_commit_ts_expired(expired);

        let mut txn_not_found = kvrpcpb::TxnNotFound::new();
        txn_not_found.set_start_ts(400);
        txn_not_found.set_primary_key(b"pkey".to_vec());
        err.set_txn_not_found(txn_not_found);

        let mut too_large = kvrpcpb::CommitTsTooLarge::new();
        too_large.set_commit_ts(401);
        err.set_commit_ts_too_large(too_large);

        let mut assertion = kvrpcpb::AssertionFailed::new();
        assertion.set_start_ts(500);
        assertion.set_key(b"akey".to_vec());
        assertion.set_assertion(kvrpcpb::Assertion::NotExist);
        assertion.set_existing_start_ts(501);
        assertion.set_existing_commit_ts(502);
        err.set_assertion_failed(assertion);

        let mut primary_mismatch = kvrpcpb::PrimaryMismatch::new();
        let mut inner_lock = kvrpcpb::LockInfo::new();
        inner_lock.set_primary_lock(b"pm".to_vec());
        inner_lock.set_key(b"pmk".to_vec());
        primary_mismatch.set_lock_info(inner_lock);
        err.set_primary_mismatch(primary_mismatch);

        let mut txn_lock = kvrpcpb::TxnLockNotFound::new();
        txn_lock.set_key(b"missing".to_vec());
        err.set_txn_lock_not_found(txn_lock);

        err
    }

    #[test]
    fn round_trip_get_request_response() {
        let ctx = build_context();
        let mut req = kvrpcpb::GetRequest::new();
        req.set_context(ctx.clone());
        req.set_key(b"hello".to_vec());
        req.set_version(123);

        let mut resp = kvrpcpb::GetResponse::new();
        resp.set_error(build_key_error());
        resp.set_value(b"world".to_vec());
        resp.set_not_found(false);
        resp.set_exec_details_v2(build_exec_details());

        let mut arena = Arena::new();
        let repr_req = super::get_request_to_repr(&mut arena, &req);
        let decoded_req =
            super::get_request_from_repr(repr_req as *const KvrpcpbGetrequest).expect("request");
        assert_eq!(req, decoded_req);

        let repr_resp = super::get_response_to_repr(&mut arena, &resp);
        let decoded_resp =
            super::get_response_from_repr(repr_resp as *const KvrpcpbGetresponse).expect("resp");
        assert_eq!(resp, decoded_resp);
    }
}
