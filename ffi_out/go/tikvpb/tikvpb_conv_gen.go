//go:build kvffi_gen
// +build kvffi_gen

package tikvpb

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"
	coprocessorffi "github.com/pingcap/kvproto/ffi_out/go/coprocessor"
	kvrpcpbffi "github.com/pingcap/kvproto/ffi_out/go/kvrpcpb"
	raft_serverpbffi "github.com/pingcap/kvproto/ffi_out/go/raft_serverpb"
	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
	raft_serverpbproto "github.com/pingcap/kvproto/pkg/raft_serverpb"
	tikvpbproto "github.com/pingcap/kvproto/pkg/tikvpb"
)

func NewReprBatchCommandsEmptyRequestGenerated(arena *runtime.Arena, src *tikvpbproto.BatchCommandsEmptyRequest) *BatchCommandsEmptyRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*BatchCommandsEmptyRequest)(arena.AllocZero(uintptr(C.sizeof_tikvpb_BatchCommandsEmptyRequest)))
	IntoReprBatchCommandsEmptyRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprBatchCommandsEmptyRequestGenerated(arena *runtime.Arena, dst *BatchCommandsEmptyRequest, src *tikvpbproto.BatchCommandsEmptyRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.test_id = C.uint64_t(src.GetTestId())
	dst.delay_time = C.uint64_t(src.GetDelayTime())
}

func FromReprBatchCommandsEmptyRequestGenerated(src *BatchCommandsEmptyRequest) *tikvpbproto.BatchCommandsEmptyRequest {
	if src == nil {
		return nil
	}
	out := &tikvpbproto.BatchCommandsEmptyRequest{}
	out.TestId = uint64(src.test_id)
	out.DelayTime = uint64(src.delay_time)
	return out
}

func NewReprBatchCommandsEmptyResponseGenerated(arena *runtime.Arena, src *tikvpbproto.BatchCommandsEmptyResponse) *BatchCommandsEmptyResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*BatchCommandsEmptyResponse)(arena.AllocZero(uintptr(C.sizeof_tikvpb_BatchCommandsEmptyResponse)))
	IntoReprBatchCommandsEmptyResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprBatchCommandsEmptyResponseGenerated(arena *runtime.Arena, dst *BatchCommandsEmptyResponse, src *tikvpbproto.BatchCommandsEmptyResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.test_id = C.uint64_t(src.GetTestId())
}

func FromReprBatchCommandsEmptyResponseGenerated(src *BatchCommandsEmptyResponse) *tikvpbproto.BatchCommandsEmptyResponse {
	if src == nil {
		return nil
	}
	out := &tikvpbproto.BatchCommandsEmptyResponse{}
	out.TestId = uint64(src.test_id)
	return out
}

func NewReprBatchCommandsRequestGenerated(arena *runtime.Arena, src *tikvpbproto.BatchCommandsRequest) *BatchCommandsRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*BatchCommandsRequest)(arena.AllocZero(uintptr(C.sizeof_tikvpb_BatchCommandsRequest)))
	IntoReprBatchCommandsRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprBatchCommandsRequestGenerated(arena *runtime.Arena, dst *BatchCommandsRequest, src *tikvpbproto.BatchCommandsRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetRequests(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*BatchCommandsRequest_Request)(nil)))
		array := unsafe.Slice((**BatchCommandsRequest_Request)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprBatchCommandsRequest_RequestGenerated(arena, value)
		}
		dst.requests.data = (**BatchCommandsRequest_Request)(ptr)
		dst.requests.len = C.size_t(len(values))
		dst.requests.cap = C.size_t(len(values))
	}
	if values := src.GetRequestIds(); len(values) > 0 {
		ptr := arena.AllocZero(uintptr(len(values)) * unsafe.Sizeof(C.uint64_t(0)))
		array := unsafe.Slice((*C.uint64_t)(ptr), len(values))
		for i, value := range values {
			array[i] = C.uint64_t(value)
		}
		dst.request_ids.data = (*C.uint64_t)(ptr)
		dst.request_ids.len = C.size_t(len(values))
		dst.request_ids.cap = C.size_t(len(values))
	}
}

func FromReprBatchCommandsRequestGenerated(src *BatchCommandsRequest) *tikvpbproto.BatchCommandsRequest {
	if src == nil {
		return nil
	}
	out := &tikvpbproto.BatchCommandsRequest{}
	if src.requests.data != nil && src.requests.len > 0 {
		length := int(src.requests.len)
		ptrs := unsafe.Slice((**BatchCommandsRequest_Request)(unsafe.Pointer(src.requests.data)), length)
		out.Requests = make([]*tikvpbproto.BatchCommandsRequest_Request, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Requests = append(out.Requests, FromReprBatchCommandsRequest_RequestGenerated(ptr))
		}
	}
	if src.request_ids.data != nil && src.request_ids.len > 0 {
		length := int(src.request_ids.len)
		values := unsafe.Slice((*C.uint64_t)(unsafe.Pointer(src.request_ids.data)), length)
		out.RequestIds = make([]uint64, 0, length)
		for _, value := range values {
			out.RequestIds = append(out.RequestIds, uint64(value))
		}
	}
	return out
}

func NewReprBatchCommandsRequest_RequestGenerated(arena *runtime.Arena, src *tikvpbproto.BatchCommandsRequest_Request) *BatchCommandsRequest_Request {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*BatchCommandsRequest_Request)(arena.AllocZero(uintptr(C.sizeof_tikvpb_BatchCommandsRequest_Request)))
	IntoReprBatchCommandsRequest_RequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprBatchCommandsRequest_RequestGenerated(arena *runtime.Arena, dst *BatchCommandsRequest_Request, src *tikvpbproto.BatchCommandsRequest_Request) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.cmd_case = 0
	switch value := src.GetCmd().(type) {
	case *tikvpbproto.BatchCommandsRequest_Request_Get:
		dst.cmd_case = C.int32_t(1)
		if value.Get != nil {
			dst.Get = (*C.kvrpcpb_GetRequest)(unsafe.Pointer(kvrpcpbffi.NewReprGetRequestGenerated(arena, value.Get)))
		} else {
			dst.Get = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_Scan:
		dst.cmd_case = C.int32_t(2)
		if value.Scan != nil {
			dst.Scan = (*C.kvrpcpb_ScanRequest)(unsafe.Pointer(kvrpcpbffi.NewReprScanRequestGenerated(arena, value.Scan)))
		} else {
			dst.Scan = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_Prewrite:
		dst.cmd_case = C.int32_t(3)
		if value.Prewrite != nil {
			dst.Prewrite = (*C.kvrpcpb_PrewriteRequest)(unsafe.Pointer(kvrpcpbffi.NewReprPrewriteRequestGenerated(arena, value.Prewrite)))
		} else {
			dst.Prewrite = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_Commit:
		dst.cmd_case = C.int32_t(4)
		if value.Commit != nil {
			dst.Commit = (*C.kvrpcpb_CommitRequest)(unsafe.Pointer(kvrpcpbffi.NewReprCommitRequestGenerated(arena, value.Commit)))
		} else {
			dst.Commit = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_Import:
		dst.cmd_case = C.int32_t(5)
		if value.Import != nil {
			dst.Import = (*C.kvrpcpb_ImportRequest)(unsafe.Pointer(kvrpcpbffi.NewReprImportRequestGenerated(arena, value.Import)))
		} else {
			dst.Import = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_Cleanup:
		dst.cmd_case = C.int32_t(6)
		if value.Cleanup != nil {
			dst.Cleanup = (*C.kvrpcpb_CleanupRequest)(unsafe.Pointer(kvrpcpbffi.NewReprCleanupRequestGenerated(arena, value.Cleanup)))
		} else {
			dst.Cleanup = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_BatchGet:
		dst.cmd_case = C.int32_t(7)
		if value.BatchGet != nil {
			dst.BatchGet = (*C.kvrpcpb_BatchGetRequest)(unsafe.Pointer(kvrpcpbffi.NewReprBatchGetRequestGenerated(arena, value.BatchGet)))
		} else {
			dst.BatchGet = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_BatchRollback:
		dst.cmd_case = C.int32_t(8)
		if value.BatchRollback != nil {
			dst.BatchRollback = (*C.kvrpcpb_BatchRollbackRequest)(unsafe.Pointer(kvrpcpbffi.NewReprBatchRollbackRequestGenerated(arena, value.BatchRollback)))
		} else {
			dst.BatchRollback = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_ScanLock:
		dst.cmd_case = C.int32_t(9)
		if value.ScanLock != nil {
			dst.ScanLock = (*C.kvrpcpb_ScanLockRequest)(unsafe.Pointer(kvrpcpbffi.NewReprScanLockRequestGenerated(arena, value.ScanLock)))
		} else {
			dst.ScanLock = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_ResolveLock:
		dst.cmd_case = C.int32_t(10)
		if value.ResolveLock != nil {
			dst.ResolveLock = (*C.kvrpcpb_ResolveLockRequest)(unsafe.Pointer(kvrpcpbffi.NewReprResolveLockRequestGenerated(arena, value.ResolveLock)))
		} else {
			dst.ResolveLock = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_GC:
		dst.cmd_case = C.int32_t(11)
		if value.GC != nil {
			dst.GC = (*C.kvrpcpb_GCRequest)(unsafe.Pointer(kvrpcpbffi.NewReprGCRequestGenerated(arena, value.GC)))
		} else {
			dst.GC = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_DeleteRange:
		dst.cmd_case = C.int32_t(12)
		if value.DeleteRange != nil {
			dst.DeleteRange = (*C.kvrpcpb_DeleteRangeRequest)(unsafe.Pointer(kvrpcpbffi.NewReprDeleteRangeRequestGenerated(arena, value.DeleteRange)))
		} else {
			dst.DeleteRange = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_RawGet:
		dst.cmd_case = C.int32_t(13)
		if value.RawGet != nil {
			dst.RawGet = (*C.kvrpcpb_RawGetRequest)(unsafe.Pointer(kvrpcpbffi.NewReprRawGetRequestGenerated(arena, value.RawGet)))
		} else {
			dst.RawGet = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_RawBatchGet:
		dst.cmd_case = C.int32_t(14)
		if value.RawBatchGet != nil {
			dst.RawBatchGet = (*C.kvrpcpb_RawBatchGetRequest)(unsafe.Pointer(kvrpcpbffi.NewReprRawBatchGetRequestGenerated(arena, value.RawBatchGet)))
		} else {
			dst.RawBatchGet = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_RawPut:
		dst.cmd_case = C.int32_t(15)
		if value.RawPut != nil {
			dst.RawPut = (*C.kvrpcpb_RawPutRequest)(unsafe.Pointer(kvrpcpbffi.NewReprRawPutRequestGenerated(arena, value.RawPut)))
		} else {
			dst.RawPut = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_RawBatchPut:
		dst.cmd_case = C.int32_t(16)
		if value.RawBatchPut != nil {
			dst.RawBatchPut = (*C.kvrpcpb_RawBatchPutRequest)(unsafe.Pointer(kvrpcpbffi.NewReprRawBatchPutRequestGenerated(arena, value.RawBatchPut)))
		} else {
			dst.RawBatchPut = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_RawDelete:
		dst.cmd_case = C.int32_t(17)
		if value.RawDelete != nil {
			dst.RawDelete = (*C.kvrpcpb_RawDeleteRequest)(unsafe.Pointer(kvrpcpbffi.NewReprRawDeleteRequestGenerated(arena, value.RawDelete)))
		} else {
			dst.RawDelete = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_RawBatchDelete:
		dst.cmd_case = C.int32_t(18)
		if value.RawBatchDelete != nil {
			dst.RawBatchDelete = (*C.kvrpcpb_RawBatchDeleteRequest)(unsafe.Pointer(kvrpcpbffi.NewReprRawBatchDeleteRequestGenerated(arena, value.RawBatchDelete)))
		} else {
			dst.RawBatchDelete = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_RawScan:
		dst.cmd_case = C.int32_t(19)
		if value.RawScan != nil {
			dst.RawScan = (*C.kvrpcpb_RawScanRequest)(unsafe.Pointer(kvrpcpbffi.NewReprRawScanRequestGenerated(arena, value.RawScan)))
		} else {
			dst.RawScan = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_RawDeleteRange:
		dst.cmd_case = C.int32_t(20)
		if value.RawDeleteRange != nil {
			dst.RawDeleteRange = (*C.kvrpcpb_RawDeleteRangeRequest)(unsafe.Pointer(kvrpcpbffi.NewReprRawDeleteRangeRequestGenerated(arena, value.RawDeleteRange)))
		} else {
			dst.RawDeleteRange = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_RawBatchScan:
		dst.cmd_case = C.int32_t(21)
		if value.RawBatchScan != nil {
			dst.RawBatchScan = (*C.kvrpcpb_RawBatchScanRequest)(unsafe.Pointer(kvrpcpbffi.NewReprRawBatchScanRequestGenerated(arena, value.RawBatchScan)))
		} else {
			dst.RawBatchScan = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_Coprocessor:
		dst.cmd_case = C.int32_t(22)
		if value.Coprocessor != nil {
			dst.Coprocessor = (*C.coprocessor_Request)(unsafe.Pointer(coprocessorffi.NewReprRequestGenerated(arena, value.Coprocessor)))
		} else {
			dst.Coprocessor = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_PessimisticLock:
		dst.cmd_case = C.int32_t(23)
		if value.PessimisticLock != nil {
			dst.PessimisticLock = (*C.kvrpcpb_PessimisticLockRequest)(unsafe.Pointer(kvrpcpbffi.NewReprPessimisticLockRequestGenerated(arena, value.PessimisticLock)))
		} else {
			dst.PessimisticLock = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_PessimisticRollback:
		dst.cmd_case = C.int32_t(24)
		if value.PessimisticRollback != nil {
			dst.PessimisticRollback = (*C.kvrpcpb_PessimisticRollbackRequest)(unsafe.Pointer(kvrpcpbffi.NewReprPessimisticRollbackRequestGenerated(arena, value.PessimisticRollback)))
		} else {
			dst.PessimisticRollback = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_CheckTxnStatus:
		dst.cmd_case = C.int32_t(25)
		if value.CheckTxnStatus != nil {
			dst.CheckTxnStatus = (*C.kvrpcpb_CheckTxnStatusRequest)(unsafe.Pointer(kvrpcpbffi.NewReprCheckTxnStatusRequestGenerated(arena, value.CheckTxnStatus)))
		} else {
			dst.CheckTxnStatus = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_TxnHeartBeat:
		dst.cmd_case = C.int32_t(26)
		if value.TxnHeartBeat != nil {
			dst.TxnHeartBeat = (*C.kvrpcpb_TxnHeartBeatRequest)(unsafe.Pointer(kvrpcpbffi.NewReprTxnHeartBeatRequestGenerated(arena, value.TxnHeartBeat)))
		} else {
			dst.TxnHeartBeat = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_CheckSecondaryLocks:
		dst.cmd_case = C.int32_t(33)
		if value.CheckSecondaryLocks != nil {
			dst.CheckSecondaryLocks = (*C.kvrpcpb_CheckSecondaryLocksRequest)(unsafe.Pointer(kvrpcpbffi.NewReprCheckSecondaryLocksRequestGenerated(arena, value.CheckSecondaryLocks)))
		} else {
			dst.CheckSecondaryLocks = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_RawCoprocessor:
		dst.cmd_case = C.int32_t(34)
		if value.RawCoprocessor != nil {
			dst.RawCoprocessor = (*C.kvrpcpb_RawCoprocessorRequest)(unsafe.Pointer(kvrpcpbffi.NewReprRawCoprocessorRequestGenerated(arena, value.RawCoprocessor)))
		} else {
			dst.RawCoprocessor = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_FlashbackToVersion:
		dst.cmd_case = C.int32_t(35)
		if value.FlashbackToVersion != nil {
			dst.FlashbackToVersion = (*C.kvrpcpb_FlashbackToVersionRequest)(unsafe.Pointer(kvrpcpbffi.NewReprFlashbackToVersionRequestGenerated(arena, value.FlashbackToVersion)))
		} else {
			dst.FlashbackToVersion = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_PrepareFlashbackToVersion:
		dst.cmd_case = C.int32_t(36)
		if value.PrepareFlashbackToVersion != nil {
			dst.PrepareFlashbackToVersion = (*C.kvrpcpb_PrepareFlashbackToVersionRequest)(unsafe.Pointer(kvrpcpbffi.NewReprPrepareFlashbackToVersionRequestGenerated(arena, value.PrepareFlashbackToVersion)))
		} else {
			dst.PrepareFlashbackToVersion = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_Flush:
		dst.cmd_case = C.int32_t(37)
		if value.Flush != nil {
			dst.Flush = (*C.kvrpcpb_FlushRequest)(unsafe.Pointer(kvrpcpbffi.NewReprFlushRequestGenerated(arena, value.Flush)))
		} else {
			dst.Flush = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_BufferBatchGet:
		dst.cmd_case = C.int32_t(38)
		if value.BufferBatchGet != nil {
			dst.BufferBatchGet = (*C.kvrpcpb_BufferBatchGetRequest)(unsafe.Pointer(kvrpcpbffi.NewReprBufferBatchGetRequestGenerated(arena, value.BufferBatchGet)))
		} else {
			dst.BufferBatchGet = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_GetHealthFeedback:
		dst.cmd_case = C.int32_t(39)
		if value.GetHealthFeedback != nil {
			dst.GetHealthFeedback = (*C.kvrpcpb_GetHealthFeedbackRequest)(unsafe.Pointer(kvrpcpbffi.NewReprGetHealthFeedbackRequestGenerated(arena, value.GetHealthFeedback)))
		} else {
			dst.GetHealthFeedback = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_BroadcastTxnStatus:
		dst.cmd_case = C.int32_t(40)
		if value.BroadcastTxnStatus != nil {
			dst.BroadcastTxnStatus = (*C.kvrpcpb_BroadcastTxnStatusRequest)(unsafe.Pointer(kvrpcpbffi.NewReprBroadcastTxnStatusRequestGenerated(arena, value.BroadcastTxnStatus)))
		} else {
			dst.BroadcastTxnStatus = nil
		}
	case *tikvpbproto.BatchCommandsRequest_Request_Empty:
		dst.cmd_case = C.int32_t(255)
		if value.Empty != nil {
			dst.Empty = NewReprBatchCommandsEmptyRequestGenerated(arena, value.Empty)
		} else {
			dst.Empty = nil
		}
	default:
		dst.cmd_case = 0
	}
}

func FromReprBatchCommandsRequest_RequestGenerated(src *BatchCommandsRequest_Request) *tikvpbproto.BatchCommandsRequest_Request {
	if src == nil {
		return nil
	}
	out := &tikvpbproto.BatchCommandsRequest_Request{}
	switch int32(src.cmd_case) {
	case 1:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_Get{
			Get: kvrpcpbffi.FromReprGetRequestGenerated((*kvrpcpbffi.GetRequest)(unsafe.Pointer(src.Get))),
		}
	case 2:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_Scan{
			Scan: kvrpcpbffi.FromReprScanRequestGenerated((*kvrpcpbffi.ScanRequest)(unsafe.Pointer(src.Scan))),
		}
	case 3:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_Prewrite{
			Prewrite: kvrpcpbffi.FromReprPrewriteRequestGenerated((*kvrpcpbffi.PrewriteRequest)(unsafe.Pointer(src.Prewrite))),
		}
	case 4:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_Commit{
			Commit: kvrpcpbffi.FromReprCommitRequestGenerated((*kvrpcpbffi.CommitRequest)(unsafe.Pointer(src.Commit))),
		}
	case 5:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_Import{
			Import: kvrpcpbffi.FromReprImportRequestGenerated((*kvrpcpbffi.ImportRequest)(unsafe.Pointer(src.Import))),
		}
	case 6:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_Cleanup{
			Cleanup: kvrpcpbffi.FromReprCleanupRequestGenerated((*kvrpcpbffi.CleanupRequest)(unsafe.Pointer(src.Cleanup))),
		}
	case 7:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_BatchGet{
			BatchGet: kvrpcpbffi.FromReprBatchGetRequestGenerated((*kvrpcpbffi.BatchGetRequest)(unsafe.Pointer(src.BatchGet))),
		}
	case 8:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_BatchRollback{
			BatchRollback: kvrpcpbffi.FromReprBatchRollbackRequestGenerated((*kvrpcpbffi.BatchRollbackRequest)(unsafe.Pointer(src.BatchRollback))),
		}
	case 9:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_ScanLock{
			ScanLock: kvrpcpbffi.FromReprScanLockRequestGenerated((*kvrpcpbffi.ScanLockRequest)(unsafe.Pointer(src.ScanLock))),
		}
	case 10:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_ResolveLock{
			ResolveLock: kvrpcpbffi.FromReprResolveLockRequestGenerated((*kvrpcpbffi.ResolveLockRequest)(unsafe.Pointer(src.ResolveLock))),
		}
	case 11:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_GC{
			GC: kvrpcpbffi.FromReprGCRequestGenerated((*kvrpcpbffi.GCRequest)(unsafe.Pointer(src.GC))),
		}
	case 12:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_DeleteRange{
			DeleteRange: kvrpcpbffi.FromReprDeleteRangeRequestGenerated((*kvrpcpbffi.DeleteRangeRequest)(unsafe.Pointer(src.DeleteRange))),
		}
	case 13:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_RawGet{
			RawGet: kvrpcpbffi.FromReprRawGetRequestGenerated((*kvrpcpbffi.RawGetRequest)(unsafe.Pointer(src.RawGet))),
		}
	case 14:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_RawBatchGet{
			RawBatchGet: kvrpcpbffi.FromReprRawBatchGetRequestGenerated((*kvrpcpbffi.RawBatchGetRequest)(unsafe.Pointer(src.RawBatchGet))),
		}
	case 15:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_RawPut{
			RawPut: kvrpcpbffi.FromReprRawPutRequestGenerated((*kvrpcpbffi.RawPutRequest)(unsafe.Pointer(src.RawPut))),
		}
	case 16:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_RawBatchPut{
			RawBatchPut: kvrpcpbffi.FromReprRawBatchPutRequestGenerated((*kvrpcpbffi.RawBatchPutRequest)(unsafe.Pointer(src.RawBatchPut))),
		}
	case 17:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_RawDelete{
			RawDelete: kvrpcpbffi.FromReprRawDeleteRequestGenerated((*kvrpcpbffi.RawDeleteRequest)(unsafe.Pointer(src.RawDelete))),
		}
	case 18:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_RawBatchDelete{
			RawBatchDelete: kvrpcpbffi.FromReprRawBatchDeleteRequestGenerated((*kvrpcpbffi.RawBatchDeleteRequest)(unsafe.Pointer(src.RawBatchDelete))),
		}
	case 19:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_RawScan{
			RawScan: kvrpcpbffi.FromReprRawScanRequestGenerated((*kvrpcpbffi.RawScanRequest)(unsafe.Pointer(src.RawScan))),
		}
	case 20:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_RawDeleteRange{
			RawDeleteRange: kvrpcpbffi.FromReprRawDeleteRangeRequestGenerated((*kvrpcpbffi.RawDeleteRangeRequest)(unsafe.Pointer(src.RawDeleteRange))),
		}
	case 21:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_RawBatchScan{
			RawBatchScan: kvrpcpbffi.FromReprRawBatchScanRequestGenerated((*kvrpcpbffi.RawBatchScanRequest)(unsafe.Pointer(src.RawBatchScan))),
		}
	case 22:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_Coprocessor{
			Coprocessor: coprocessorffi.FromReprRequestGenerated((*coprocessorffi.Request)(unsafe.Pointer(src.Coprocessor))),
		}
	case 23:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_PessimisticLock{
			PessimisticLock: kvrpcpbffi.FromReprPessimisticLockRequestGenerated((*kvrpcpbffi.PessimisticLockRequest)(unsafe.Pointer(src.PessimisticLock))),
		}
	case 24:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_PessimisticRollback{
			PessimisticRollback: kvrpcpbffi.FromReprPessimisticRollbackRequestGenerated((*kvrpcpbffi.PessimisticRollbackRequest)(unsafe.Pointer(src.PessimisticRollback))),
		}
	case 25:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_CheckTxnStatus{
			CheckTxnStatus: kvrpcpbffi.FromReprCheckTxnStatusRequestGenerated((*kvrpcpbffi.CheckTxnStatusRequest)(unsafe.Pointer(src.CheckTxnStatus))),
		}
	case 26:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_TxnHeartBeat{
			TxnHeartBeat: kvrpcpbffi.FromReprTxnHeartBeatRequestGenerated((*kvrpcpbffi.TxnHeartBeatRequest)(unsafe.Pointer(src.TxnHeartBeat))),
		}
	case 33:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_CheckSecondaryLocks{
			CheckSecondaryLocks: kvrpcpbffi.FromReprCheckSecondaryLocksRequestGenerated((*kvrpcpbffi.CheckSecondaryLocksRequest)(unsafe.Pointer(src.CheckSecondaryLocks))),
		}
	case 34:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_RawCoprocessor{
			RawCoprocessor: kvrpcpbffi.FromReprRawCoprocessorRequestGenerated((*kvrpcpbffi.RawCoprocessorRequest)(unsafe.Pointer(src.RawCoprocessor))),
		}
	case 35:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_FlashbackToVersion{
			FlashbackToVersion: kvrpcpbffi.FromReprFlashbackToVersionRequestGenerated((*kvrpcpbffi.FlashbackToVersionRequest)(unsafe.Pointer(src.FlashbackToVersion))),
		}
	case 36:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_PrepareFlashbackToVersion{
			PrepareFlashbackToVersion: kvrpcpbffi.FromReprPrepareFlashbackToVersionRequestGenerated((*kvrpcpbffi.PrepareFlashbackToVersionRequest)(unsafe.Pointer(src.PrepareFlashbackToVersion))),
		}
	case 37:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_Flush{
			Flush: kvrpcpbffi.FromReprFlushRequestGenerated((*kvrpcpbffi.FlushRequest)(unsafe.Pointer(src.Flush))),
		}
	case 38:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_BufferBatchGet{
			BufferBatchGet: kvrpcpbffi.FromReprBufferBatchGetRequestGenerated((*kvrpcpbffi.BufferBatchGetRequest)(unsafe.Pointer(src.BufferBatchGet))),
		}
	case 39:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_GetHealthFeedback{
			GetHealthFeedback: kvrpcpbffi.FromReprGetHealthFeedbackRequestGenerated((*kvrpcpbffi.GetHealthFeedbackRequest)(unsafe.Pointer(src.GetHealthFeedback))),
		}
	case 40:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_BroadcastTxnStatus{
			BroadcastTxnStatus: kvrpcpbffi.FromReprBroadcastTxnStatusRequestGenerated((*kvrpcpbffi.BroadcastTxnStatusRequest)(unsafe.Pointer(src.BroadcastTxnStatus))),
		}
	case 255:
		out.Cmd = &tikvpbproto.BatchCommandsRequest_Request_Empty{
			Empty: FromReprBatchCommandsEmptyRequestGenerated(src.Empty),
		}
	}
	return out
}

func NewReprBatchCommandsResponseGenerated(arena *runtime.Arena, src *tikvpbproto.BatchCommandsResponse) *BatchCommandsResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*BatchCommandsResponse)(arena.AllocZero(uintptr(C.sizeof_tikvpb_BatchCommandsResponse)))
	IntoReprBatchCommandsResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprBatchCommandsResponseGenerated(arena *runtime.Arena, dst *BatchCommandsResponse, src *tikvpbproto.BatchCommandsResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetResponses(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*BatchCommandsResponse_Response)(nil)))
		array := unsafe.Slice((**BatchCommandsResponse_Response)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprBatchCommandsResponse_ResponseGenerated(arena, value)
		}
		dst.responses.data = (**BatchCommandsResponse_Response)(ptr)
		dst.responses.len = C.size_t(len(values))
		dst.responses.cap = C.size_t(len(values))
	}
	if values := src.GetRequestIds(); len(values) > 0 {
		ptr := arena.AllocZero(uintptr(len(values)) * unsafe.Sizeof(C.uint64_t(0)))
		array := unsafe.Slice((*C.uint64_t)(ptr), len(values))
		for i, value := range values {
			array[i] = C.uint64_t(value)
		}
		dst.request_ids.data = (*C.uint64_t)(ptr)
		dst.request_ids.len = C.size_t(len(values))
		dst.request_ids.cap = C.size_t(len(values))
	}
	dst.transport_layer_load = C.uint64_t(src.GetTransportLayerLoad())
	if value := src.GetHealthFeedback(); value != nil {
		dst.health_feedback = (*C.kvrpcpb_HealthFeedback)(unsafe.Pointer(kvrpcpbffi.NewReprHealthFeedbackGenerated(arena, value)))
	} else {
		dst.health_feedback = nil
	}
}

func FromReprBatchCommandsResponseGenerated(src *BatchCommandsResponse) *tikvpbproto.BatchCommandsResponse {
	if src == nil {
		return nil
	}
	out := &tikvpbproto.BatchCommandsResponse{}
	if src.responses.data != nil && src.responses.len > 0 {
		length := int(src.responses.len)
		ptrs := unsafe.Slice((**BatchCommandsResponse_Response)(unsafe.Pointer(src.responses.data)), length)
		out.Responses = make([]*tikvpbproto.BatchCommandsResponse_Response, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Responses = append(out.Responses, FromReprBatchCommandsResponse_ResponseGenerated(ptr))
		}
	}
	if src.request_ids.data != nil && src.request_ids.len > 0 {
		length := int(src.request_ids.len)
		values := unsafe.Slice((*C.uint64_t)(unsafe.Pointer(src.request_ids.data)), length)
		out.RequestIds = make([]uint64, 0, length)
		for _, value := range values {
			out.RequestIds = append(out.RequestIds, uint64(value))
		}
	}
	out.TransportLayerLoad = uint64(src.transport_layer_load)
	if src.health_feedback != nil {
		out.HealthFeedback = kvrpcpbffi.FromReprHealthFeedbackGenerated((*kvrpcpbffi.HealthFeedback)(unsafe.Pointer(src.health_feedback)))
	}
	return out
}

func NewReprBatchCommandsResponse_ResponseGenerated(arena *runtime.Arena, src *tikvpbproto.BatchCommandsResponse_Response) *BatchCommandsResponse_Response {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*BatchCommandsResponse_Response)(arena.AllocZero(uintptr(C.sizeof_tikvpb_BatchCommandsResponse_Response)))
	IntoReprBatchCommandsResponse_ResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprBatchCommandsResponse_ResponseGenerated(arena *runtime.Arena, dst *BatchCommandsResponse_Response, src *tikvpbproto.BatchCommandsResponse_Response) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.cmd_case = 0
	switch value := src.GetCmd().(type) {
	case *tikvpbproto.BatchCommandsResponse_Response_Get:
		dst.cmd_case = C.int32_t(1)
		if value.Get != nil {
			dst.Get = (*C.kvrpcpb_GetResponse)(unsafe.Pointer(kvrpcpbffi.NewReprGetResponseGenerated(arena, value.Get)))
		} else {
			dst.Get = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_Scan:
		dst.cmd_case = C.int32_t(2)
		if value.Scan != nil {
			dst.Scan = (*C.kvrpcpb_ScanResponse)(unsafe.Pointer(kvrpcpbffi.NewReprScanResponseGenerated(arena, value.Scan)))
		} else {
			dst.Scan = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_Prewrite:
		dst.cmd_case = C.int32_t(3)
		if value.Prewrite != nil {
			dst.Prewrite = (*C.kvrpcpb_PrewriteResponse)(unsafe.Pointer(kvrpcpbffi.NewReprPrewriteResponseGenerated(arena, value.Prewrite)))
		} else {
			dst.Prewrite = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_Commit:
		dst.cmd_case = C.int32_t(4)
		if value.Commit != nil {
			dst.Commit = (*C.kvrpcpb_CommitResponse)(unsafe.Pointer(kvrpcpbffi.NewReprCommitResponseGenerated(arena, value.Commit)))
		} else {
			dst.Commit = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_Import:
		dst.cmd_case = C.int32_t(5)
		if value.Import != nil {
			dst.Import = (*C.kvrpcpb_ImportResponse)(unsafe.Pointer(kvrpcpbffi.NewReprImportResponseGenerated(arena, value.Import)))
		} else {
			dst.Import = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_Cleanup:
		dst.cmd_case = C.int32_t(6)
		if value.Cleanup != nil {
			dst.Cleanup = (*C.kvrpcpb_CleanupResponse)(unsafe.Pointer(kvrpcpbffi.NewReprCleanupResponseGenerated(arena, value.Cleanup)))
		} else {
			dst.Cleanup = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_BatchGet:
		dst.cmd_case = C.int32_t(7)
		if value.BatchGet != nil {
			dst.BatchGet = (*C.kvrpcpb_BatchGetResponse)(unsafe.Pointer(kvrpcpbffi.NewReprBatchGetResponseGenerated(arena, value.BatchGet)))
		} else {
			dst.BatchGet = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_BatchRollback:
		dst.cmd_case = C.int32_t(8)
		if value.BatchRollback != nil {
			dst.BatchRollback = (*C.kvrpcpb_BatchRollbackResponse)(unsafe.Pointer(kvrpcpbffi.NewReprBatchRollbackResponseGenerated(arena, value.BatchRollback)))
		} else {
			dst.BatchRollback = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_ScanLock:
		dst.cmd_case = C.int32_t(9)
		if value.ScanLock != nil {
			dst.ScanLock = (*C.kvrpcpb_ScanLockResponse)(unsafe.Pointer(kvrpcpbffi.NewReprScanLockResponseGenerated(arena, value.ScanLock)))
		} else {
			dst.ScanLock = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_ResolveLock:
		dst.cmd_case = C.int32_t(10)
		if value.ResolveLock != nil {
			dst.ResolveLock = (*C.kvrpcpb_ResolveLockResponse)(unsafe.Pointer(kvrpcpbffi.NewReprResolveLockResponseGenerated(arena, value.ResolveLock)))
		} else {
			dst.ResolveLock = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_GC:
		dst.cmd_case = C.int32_t(11)
		if value.GC != nil {
			dst.GC = (*C.kvrpcpb_GCResponse)(unsafe.Pointer(kvrpcpbffi.NewReprGCResponseGenerated(arena, value.GC)))
		} else {
			dst.GC = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_DeleteRange:
		dst.cmd_case = C.int32_t(12)
		if value.DeleteRange != nil {
			dst.DeleteRange = (*C.kvrpcpb_DeleteRangeResponse)(unsafe.Pointer(kvrpcpbffi.NewReprDeleteRangeResponseGenerated(arena, value.DeleteRange)))
		} else {
			dst.DeleteRange = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_RawGet:
		dst.cmd_case = C.int32_t(13)
		if value.RawGet != nil {
			dst.RawGet = (*C.kvrpcpb_RawGetResponse)(unsafe.Pointer(kvrpcpbffi.NewReprRawGetResponseGenerated(arena, value.RawGet)))
		} else {
			dst.RawGet = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_RawBatchGet:
		dst.cmd_case = C.int32_t(14)
		if value.RawBatchGet != nil {
			dst.RawBatchGet = (*C.kvrpcpb_RawBatchGetResponse)(unsafe.Pointer(kvrpcpbffi.NewReprRawBatchGetResponseGenerated(arena, value.RawBatchGet)))
		} else {
			dst.RawBatchGet = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_RawPut:
		dst.cmd_case = C.int32_t(15)
		if value.RawPut != nil {
			dst.RawPut = (*C.kvrpcpb_RawPutResponse)(unsafe.Pointer(kvrpcpbffi.NewReprRawPutResponseGenerated(arena, value.RawPut)))
		} else {
			dst.RawPut = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_RawBatchPut:
		dst.cmd_case = C.int32_t(16)
		if value.RawBatchPut != nil {
			dst.RawBatchPut = (*C.kvrpcpb_RawBatchPutResponse)(unsafe.Pointer(kvrpcpbffi.NewReprRawBatchPutResponseGenerated(arena, value.RawBatchPut)))
		} else {
			dst.RawBatchPut = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_RawDelete:
		dst.cmd_case = C.int32_t(17)
		if value.RawDelete != nil {
			dst.RawDelete = (*C.kvrpcpb_RawDeleteResponse)(unsafe.Pointer(kvrpcpbffi.NewReprRawDeleteResponseGenerated(arena, value.RawDelete)))
		} else {
			dst.RawDelete = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_RawBatchDelete:
		dst.cmd_case = C.int32_t(18)
		if value.RawBatchDelete != nil {
			dst.RawBatchDelete = (*C.kvrpcpb_RawBatchDeleteResponse)(unsafe.Pointer(kvrpcpbffi.NewReprRawBatchDeleteResponseGenerated(arena, value.RawBatchDelete)))
		} else {
			dst.RawBatchDelete = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_RawScan:
		dst.cmd_case = C.int32_t(19)
		if value.RawScan != nil {
			dst.RawScan = (*C.kvrpcpb_RawScanResponse)(unsafe.Pointer(kvrpcpbffi.NewReprRawScanResponseGenerated(arena, value.RawScan)))
		} else {
			dst.RawScan = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_RawDeleteRange:
		dst.cmd_case = C.int32_t(20)
		if value.RawDeleteRange != nil {
			dst.RawDeleteRange = (*C.kvrpcpb_RawDeleteRangeResponse)(unsafe.Pointer(kvrpcpbffi.NewReprRawDeleteRangeResponseGenerated(arena, value.RawDeleteRange)))
		} else {
			dst.RawDeleteRange = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_RawBatchScan:
		dst.cmd_case = C.int32_t(21)
		if value.RawBatchScan != nil {
			dst.RawBatchScan = (*C.kvrpcpb_RawBatchScanResponse)(unsafe.Pointer(kvrpcpbffi.NewReprRawBatchScanResponseGenerated(arena, value.RawBatchScan)))
		} else {
			dst.RawBatchScan = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_Coprocessor:
		dst.cmd_case = C.int32_t(22)
		if value.Coprocessor != nil {
			dst.Coprocessor = (*C.coprocessor_Response)(unsafe.Pointer(coprocessorffi.NewReprResponseGenerated(arena, value.Coprocessor)))
		} else {
			dst.Coprocessor = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_PessimisticLock:
		dst.cmd_case = C.int32_t(23)
		if value.PessimisticLock != nil {
			dst.PessimisticLock = (*C.kvrpcpb_PessimisticLockResponse)(unsafe.Pointer(kvrpcpbffi.NewReprPessimisticLockResponseGenerated(arena, value.PessimisticLock)))
		} else {
			dst.PessimisticLock = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_PessimisticRollback:
		dst.cmd_case = C.int32_t(24)
		if value.PessimisticRollback != nil {
			dst.PessimisticRollback = (*C.kvrpcpb_PessimisticRollbackResponse)(unsafe.Pointer(kvrpcpbffi.NewReprPessimisticRollbackResponseGenerated(arena, value.PessimisticRollback)))
		} else {
			dst.PessimisticRollback = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_CheckTxnStatus:
		dst.cmd_case = C.int32_t(25)
		if value.CheckTxnStatus != nil {
			dst.CheckTxnStatus = (*C.kvrpcpb_CheckTxnStatusResponse)(unsafe.Pointer(kvrpcpbffi.NewReprCheckTxnStatusResponseGenerated(arena, value.CheckTxnStatus)))
		} else {
			dst.CheckTxnStatus = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_TxnHeartBeat:
		dst.cmd_case = C.int32_t(26)
		if value.TxnHeartBeat != nil {
			dst.TxnHeartBeat = (*C.kvrpcpb_TxnHeartBeatResponse)(unsafe.Pointer(kvrpcpbffi.NewReprTxnHeartBeatResponseGenerated(arena, value.TxnHeartBeat)))
		} else {
			dst.TxnHeartBeat = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_CheckSecondaryLocks:
		dst.cmd_case = C.int32_t(33)
		if value.CheckSecondaryLocks != nil {
			dst.CheckSecondaryLocks = (*C.kvrpcpb_CheckSecondaryLocksResponse)(unsafe.Pointer(kvrpcpbffi.NewReprCheckSecondaryLocksResponseGenerated(arena, value.CheckSecondaryLocks)))
		} else {
			dst.CheckSecondaryLocks = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_RawCoprocessor:
		dst.cmd_case = C.int32_t(34)
		if value.RawCoprocessor != nil {
			dst.RawCoprocessor = (*C.kvrpcpb_RawCoprocessorResponse)(unsafe.Pointer(kvrpcpbffi.NewReprRawCoprocessorResponseGenerated(arena, value.RawCoprocessor)))
		} else {
			dst.RawCoprocessor = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_FlashbackToVersion:
		dst.cmd_case = C.int32_t(35)
		if value.FlashbackToVersion != nil {
			dst.FlashbackToVersion = (*C.kvrpcpb_FlashbackToVersionResponse)(unsafe.Pointer(kvrpcpbffi.NewReprFlashbackToVersionResponseGenerated(arena, value.FlashbackToVersion)))
		} else {
			dst.FlashbackToVersion = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_PrepareFlashbackToVersion:
		dst.cmd_case = C.int32_t(36)
		if value.PrepareFlashbackToVersion != nil {
			dst.PrepareFlashbackToVersion = (*C.kvrpcpb_PrepareFlashbackToVersionResponse)(unsafe.Pointer(kvrpcpbffi.NewReprPrepareFlashbackToVersionResponseGenerated(arena, value.PrepareFlashbackToVersion)))
		} else {
			dst.PrepareFlashbackToVersion = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_Flush:
		dst.cmd_case = C.int32_t(37)
		if value.Flush != nil {
			dst.Flush = (*C.kvrpcpb_FlushResponse)(unsafe.Pointer(kvrpcpbffi.NewReprFlushResponseGenerated(arena, value.Flush)))
		} else {
			dst.Flush = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_BufferBatchGet:
		dst.cmd_case = C.int32_t(38)
		if value.BufferBatchGet != nil {
			dst.BufferBatchGet = (*C.kvrpcpb_BufferBatchGetResponse)(unsafe.Pointer(kvrpcpbffi.NewReprBufferBatchGetResponseGenerated(arena, value.BufferBatchGet)))
		} else {
			dst.BufferBatchGet = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_GetHealthFeedback:
		dst.cmd_case = C.int32_t(39)
		if value.GetHealthFeedback != nil {
			dst.GetHealthFeedback = (*C.kvrpcpb_GetHealthFeedbackResponse)(unsafe.Pointer(kvrpcpbffi.NewReprGetHealthFeedbackResponseGenerated(arena, value.GetHealthFeedback)))
		} else {
			dst.GetHealthFeedback = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_BroadcastTxnStatus:
		dst.cmd_case = C.int32_t(40)
		if value.BroadcastTxnStatus != nil {
			dst.BroadcastTxnStatus = (*C.kvrpcpb_BroadcastTxnStatusResponse)(unsafe.Pointer(kvrpcpbffi.NewReprBroadcastTxnStatusResponseGenerated(arena, value.BroadcastTxnStatus)))
		} else {
			dst.BroadcastTxnStatus = nil
		}
	case *tikvpbproto.BatchCommandsResponse_Response_Empty:
		dst.cmd_case = C.int32_t(255)
		if value.Empty != nil {
			dst.Empty = NewReprBatchCommandsEmptyResponseGenerated(arena, value.Empty)
		} else {
			dst.Empty = nil
		}
	default:
		dst.cmd_case = 0
	}
}

func FromReprBatchCommandsResponse_ResponseGenerated(src *BatchCommandsResponse_Response) *tikvpbproto.BatchCommandsResponse_Response {
	if src == nil {
		return nil
	}
	out := &tikvpbproto.BatchCommandsResponse_Response{}
	switch int32(src.cmd_case) {
	case 1:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_Get{
			Get: kvrpcpbffi.FromReprGetResponseGenerated((*kvrpcpbffi.GetResponse)(unsafe.Pointer(src.Get))),
		}
	case 2:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_Scan{
			Scan: kvrpcpbffi.FromReprScanResponseGenerated((*kvrpcpbffi.ScanResponse)(unsafe.Pointer(src.Scan))),
		}
	case 3:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_Prewrite{
			Prewrite: kvrpcpbffi.FromReprPrewriteResponseGenerated((*kvrpcpbffi.PrewriteResponse)(unsafe.Pointer(src.Prewrite))),
		}
	case 4:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_Commit{
			Commit: kvrpcpbffi.FromReprCommitResponseGenerated((*kvrpcpbffi.CommitResponse)(unsafe.Pointer(src.Commit))),
		}
	case 5:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_Import{
			Import: kvrpcpbffi.FromReprImportResponseGenerated((*kvrpcpbffi.ImportResponse)(unsafe.Pointer(src.Import))),
		}
	case 6:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_Cleanup{
			Cleanup: kvrpcpbffi.FromReprCleanupResponseGenerated((*kvrpcpbffi.CleanupResponse)(unsafe.Pointer(src.Cleanup))),
		}
	case 7:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_BatchGet{
			BatchGet: kvrpcpbffi.FromReprBatchGetResponseGenerated((*kvrpcpbffi.BatchGetResponse)(unsafe.Pointer(src.BatchGet))),
		}
	case 8:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_BatchRollback{
			BatchRollback: kvrpcpbffi.FromReprBatchRollbackResponseGenerated((*kvrpcpbffi.BatchRollbackResponse)(unsafe.Pointer(src.BatchRollback))),
		}
	case 9:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_ScanLock{
			ScanLock: kvrpcpbffi.FromReprScanLockResponseGenerated((*kvrpcpbffi.ScanLockResponse)(unsafe.Pointer(src.ScanLock))),
		}
	case 10:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_ResolveLock{
			ResolveLock: kvrpcpbffi.FromReprResolveLockResponseGenerated((*kvrpcpbffi.ResolveLockResponse)(unsafe.Pointer(src.ResolveLock))),
		}
	case 11:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_GC{
			GC: kvrpcpbffi.FromReprGCResponseGenerated((*kvrpcpbffi.GCResponse)(unsafe.Pointer(src.GC))),
		}
	case 12:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_DeleteRange{
			DeleteRange: kvrpcpbffi.FromReprDeleteRangeResponseGenerated((*kvrpcpbffi.DeleteRangeResponse)(unsafe.Pointer(src.DeleteRange))),
		}
	case 13:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_RawGet{
			RawGet: kvrpcpbffi.FromReprRawGetResponseGenerated((*kvrpcpbffi.RawGetResponse)(unsafe.Pointer(src.RawGet))),
		}
	case 14:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_RawBatchGet{
			RawBatchGet: kvrpcpbffi.FromReprRawBatchGetResponseGenerated((*kvrpcpbffi.RawBatchGetResponse)(unsafe.Pointer(src.RawBatchGet))),
		}
	case 15:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_RawPut{
			RawPut: kvrpcpbffi.FromReprRawPutResponseGenerated((*kvrpcpbffi.RawPutResponse)(unsafe.Pointer(src.RawPut))),
		}
	case 16:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_RawBatchPut{
			RawBatchPut: kvrpcpbffi.FromReprRawBatchPutResponseGenerated((*kvrpcpbffi.RawBatchPutResponse)(unsafe.Pointer(src.RawBatchPut))),
		}
	case 17:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_RawDelete{
			RawDelete: kvrpcpbffi.FromReprRawDeleteResponseGenerated((*kvrpcpbffi.RawDeleteResponse)(unsafe.Pointer(src.RawDelete))),
		}
	case 18:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_RawBatchDelete{
			RawBatchDelete: kvrpcpbffi.FromReprRawBatchDeleteResponseGenerated((*kvrpcpbffi.RawBatchDeleteResponse)(unsafe.Pointer(src.RawBatchDelete))),
		}
	case 19:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_RawScan{
			RawScan: kvrpcpbffi.FromReprRawScanResponseGenerated((*kvrpcpbffi.RawScanResponse)(unsafe.Pointer(src.RawScan))),
		}
	case 20:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_RawDeleteRange{
			RawDeleteRange: kvrpcpbffi.FromReprRawDeleteRangeResponseGenerated((*kvrpcpbffi.RawDeleteRangeResponse)(unsafe.Pointer(src.RawDeleteRange))),
		}
	case 21:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_RawBatchScan{
			RawBatchScan: kvrpcpbffi.FromReprRawBatchScanResponseGenerated((*kvrpcpbffi.RawBatchScanResponse)(unsafe.Pointer(src.RawBatchScan))),
		}
	case 22:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_Coprocessor{
			Coprocessor: coprocessorffi.FromReprResponseGenerated((*coprocessorffi.Response)(unsafe.Pointer(src.Coprocessor))),
		}
	case 23:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_PessimisticLock{
			PessimisticLock: kvrpcpbffi.FromReprPessimisticLockResponseGenerated((*kvrpcpbffi.PessimisticLockResponse)(unsafe.Pointer(src.PessimisticLock))),
		}
	case 24:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_PessimisticRollback{
			PessimisticRollback: kvrpcpbffi.FromReprPessimisticRollbackResponseGenerated((*kvrpcpbffi.PessimisticRollbackResponse)(unsafe.Pointer(src.PessimisticRollback))),
		}
	case 25:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_CheckTxnStatus{
			CheckTxnStatus: kvrpcpbffi.FromReprCheckTxnStatusResponseGenerated((*kvrpcpbffi.CheckTxnStatusResponse)(unsafe.Pointer(src.CheckTxnStatus))),
		}
	case 26:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_TxnHeartBeat{
			TxnHeartBeat: kvrpcpbffi.FromReprTxnHeartBeatResponseGenerated((*kvrpcpbffi.TxnHeartBeatResponse)(unsafe.Pointer(src.TxnHeartBeat))),
		}
	case 33:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_CheckSecondaryLocks{
			CheckSecondaryLocks: kvrpcpbffi.FromReprCheckSecondaryLocksResponseGenerated((*kvrpcpbffi.CheckSecondaryLocksResponse)(unsafe.Pointer(src.CheckSecondaryLocks))),
		}
	case 34:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_RawCoprocessor{
			RawCoprocessor: kvrpcpbffi.FromReprRawCoprocessorResponseGenerated((*kvrpcpbffi.RawCoprocessorResponse)(unsafe.Pointer(src.RawCoprocessor))),
		}
	case 35:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_FlashbackToVersion{
			FlashbackToVersion: kvrpcpbffi.FromReprFlashbackToVersionResponseGenerated((*kvrpcpbffi.FlashbackToVersionResponse)(unsafe.Pointer(src.FlashbackToVersion))),
		}
	case 36:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_PrepareFlashbackToVersion{
			PrepareFlashbackToVersion: kvrpcpbffi.FromReprPrepareFlashbackToVersionResponseGenerated((*kvrpcpbffi.PrepareFlashbackToVersionResponse)(unsafe.Pointer(src.PrepareFlashbackToVersion))),
		}
	case 37:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_Flush{
			Flush: kvrpcpbffi.FromReprFlushResponseGenerated((*kvrpcpbffi.FlushResponse)(unsafe.Pointer(src.Flush))),
		}
	case 38:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_BufferBatchGet{
			BufferBatchGet: kvrpcpbffi.FromReprBufferBatchGetResponseGenerated((*kvrpcpbffi.BufferBatchGetResponse)(unsafe.Pointer(src.BufferBatchGet))),
		}
	case 39:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_GetHealthFeedback{
			GetHealthFeedback: kvrpcpbffi.FromReprGetHealthFeedbackResponseGenerated((*kvrpcpbffi.GetHealthFeedbackResponse)(unsafe.Pointer(src.GetHealthFeedback))),
		}
	case 40:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_BroadcastTxnStatus{
			BroadcastTxnStatus: kvrpcpbffi.FromReprBroadcastTxnStatusResponseGenerated((*kvrpcpbffi.BroadcastTxnStatusResponse)(unsafe.Pointer(src.BroadcastTxnStatus))),
		}
	case 255:
		out.Cmd = &tikvpbproto.BatchCommandsResponse_Response_Empty{
			Empty: FromReprBatchCommandsEmptyResponseGenerated(src.Empty),
		}
	}
	return out
}

func NewReprBatchRaftMessageGenerated(arena *runtime.Arena, src *tikvpbproto.BatchRaftMessage) *BatchRaftMessage {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*BatchRaftMessage)(arena.AllocZero(uintptr(C.sizeof_tikvpb_BatchRaftMessage)))
	IntoReprBatchRaftMessageGenerated(arena, ptr, src)
	return ptr
}

func IntoReprBatchRaftMessageGenerated(arena *runtime.Arena, dst *BatchRaftMessage, src *tikvpbproto.BatchRaftMessage) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetMsgs(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*C.raft_serverpb_RaftMessage)(nil)))
		array := unsafe.Slice((**C.raft_serverpb_RaftMessage)(ptr), len(values))
		for i, value := range values {
			array[i] = (*C.raft_serverpb_RaftMessage)(unsafe.Pointer(raft_serverpbffi.NewReprRaftMessageGenerated(arena, value)))
		}
		dst.msgs.data = (**C.raft_serverpb_RaftMessage)(ptr)
		dst.msgs.len = C.size_t(len(values))
		dst.msgs.cap = C.size_t(len(values))
	}
	dst.last_observed_time = C.uint64_t(src.GetLastObservedTime())
}

func FromReprBatchRaftMessageGenerated(src *BatchRaftMessage) *tikvpbproto.BatchRaftMessage {
	if src == nil {
		return nil
	}
	out := &tikvpbproto.BatchRaftMessage{}
	if src.msgs.data != nil && src.msgs.len > 0 {
		length := int(src.msgs.len)
		ptrs := unsafe.Slice((**C.raft_serverpb_RaftMessage)(unsafe.Pointer(src.msgs.data)), length)
		out.Msgs = make([]*raft_serverpbproto.RaftMessage, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Msgs = append(out.Msgs, raft_serverpbffi.FromReprRaftMessageGenerated((*raft_serverpbffi.RaftMessage)(unsafe.Pointer(ptr))))
		}
	}
	out.LastObservedTime = uint64(src.last_observed_time)
	return out
}
