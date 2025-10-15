use std::ptr;

use crate::ffi_runtime::abi::{
    KvprotoSlicePtrRemoteParentSpan, TracepbRemoteparentspan, TracepbTracecontext,
};
use crate::ffi_runtime::arena::Arena;
use crate::tracepb;

pub fn remote_parent_span_to_repr<'a>(
    arena: &'a mut Arena,
    src: &tracepb::RemoteParentSpan,
) -> &'a mut TracepbRemoteparentspan {
    arena.alloc_struct(TracepbRemoteparentspan {
        trace_id: src.get_trace_id(),
        span_id: src.get_span_id(),
    })
}

pub fn remote_parent_span_from_repr(
    src: *const TracepbRemoteparentspan,
) -> Option<tracepb::RemoteParentSpan> {
    if src.is_null() {
        return None;
    }
    let repr = unsafe { &*src };
    let mut out = tracepb::RemoteParentSpan::new();
    out.set_trace_id(repr.trace_id);
    out.set_span_id(repr.span_id);
    Some(out)
}

pub fn trace_context_to_repr<'a>(
    arena: &'a mut Arena,
    src: &tracepb::TraceContext,
) -> &'a mut TracepbTracecontext {
    let mut trace = TracepbTracecontext {
        remote_parent_spans: KvprotoSlicePtrRemoteParentSpan {
            data: ptr::null_mut(),
            len: 0,
            cap: 0,
        },
        duration_threshold_ms: src.get_duration_threshold_ms(),
    };

    if !src.get_remote_parent_spans().is_empty() {
        let mut ptrs = Vec::with_capacity(src.get_remote_parent_spans().len());
        for span in src.get_remote_parent_spans() {
            let repr_span = remote_parent_span_to_repr(arena, span);
            ptrs.push(repr_span as *mut TracepbRemoteparentspan);
        }
        let (data, len) = arena.alloc_ptr_array(ptrs);
        trace.remote_parent_spans.data = data;
        trace.remote_parent_spans.len = len;
        trace.remote_parent_spans.cap = len;
    }

    arena.alloc_struct(trace)
}

pub fn trace_context_from_repr(src: *const TracepbTracecontext) -> Option<tracepb::TraceContext> {
    if src.is_null() {
        return None;
    }
    let repr = unsafe { &*src };
    let mut out = tracepb::TraceContext::new();
    out.set_duration_threshold_ms(repr.duration_threshold_ms);

    if !repr.remote_parent_spans.data.is_null() && repr.remote_parent_spans.len > 0 {
        let slice = unsafe {
            std::slice::from_raw_parts(
                repr.remote_parent_spans.data as *const *mut TracepbRemoteparentspan,
                repr.remote_parent_spans.len,
            )
        };
        for &ptr in slice {
            if let Some(span) = remote_parent_span_from_repr(ptr) {
                out.mut_remote_parent_spans().push(span);
            }
        }
    }

    Some(out)
}
