//go:build kvffi_gen
// +build kvffi_gen

package autoid

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"
	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
	autoidproto "github.com/pingcap/kvproto/pkg/autoid"
)

func NewReprAutoIDRequestGenerated(arena *runtime.Arena, src *autoidproto.AutoIDRequest) *AutoIDRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*AutoIDRequest)(arena.AllocZero(uintptr(C.sizeof_autoid_AutoIDRequest)))
	IntoReprAutoIDRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprAutoIDRequestGenerated(arena *runtime.Arena, dst *AutoIDRequest, src *autoidproto.AutoIDRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.dbID = C.int64_t(src.GetDbID())
	dst.tblID = C.int64_t(src.GetTblID())
	dst.isUnsigned = C.bool(src.GetIsUnsigned())
	dst.n = C.uint64_t(src.GetN())
	dst.increment = C.int64_t(src.GetIncrement())
	dst.offset = C.int64_t(src.GetOffset())
	dst.keyspaceID = C.uint32_t(src.GetKeyspaceID())
}

func FromReprAutoIDRequestGenerated(src *AutoIDRequest) *autoidproto.AutoIDRequest {
	if src == nil {
		return nil
	}
	out := &autoidproto.AutoIDRequest{}
	out.DbID = int64(src.dbID)
	out.TblID = int64(src.tblID)
	out.IsUnsigned = bool(src.isUnsigned)
	out.N = uint64(src.n)
	out.Increment = int64(src.increment)
	out.Offset = int64(src.offset)
	out.KeyspaceID = uint32(src.keyspaceID)
	return out
}

func NewReprAutoIDResponseGenerated(arena *runtime.Arena, src *autoidproto.AutoIDResponse) *AutoIDResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*AutoIDResponse)(arena.AllocZero(uintptr(C.sizeof_autoid_AutoIDResponse)))
	IntoReprAutoIDResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprAutoIDResponseGenerated(arena *runtime.Arena, dst *AutoIDResponse, src *autoidproto.AutoIDResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.min = C.int64_t(src.GetMin())
	dst.max = C.int64_t(src.GetMax())
	if data, length := arena.AllocBytes(src.GetErrmsg()); length > 0 {
		dst.errmsg.data = (*C.uint8_t)(data)
		dst.errmsg.len = C.size_t(length)
	}
}

func FromReprAutoIDResponseGenerated(src *AutoIDResponse) *autoidproto.AutoIDResponse {
	if src == nil {
		return nil
	}
	out := &autoidproto.AutoIDResponse{}
	out.Min = int64(src.min)
	out.Max = int64(src.max)
	out.Errmsg = runtime.BytesFrom(unsafe.Pointer(src.errmsg.data), int(src.errmsg.len))
	return out
}

func NewReprRebaseRequestGenerated(arena *runtime.Arena, src *autoidproto.RebaseRequest) *RebaseRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RebaseRequest)(arena.AllocZero(uintptr(C.sizeof_autoid_RebaseRequest)))
	IntoReprRebaseRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRebaseRequestGenerated(arena *runtime.Arena, dst *RebaseRequest, src *autoidproto.RebaseRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.dbID = C.int64_t(src.GetDbID())
	dst.tblID = C.int64_t(src.GetTblID())
	dst.isUnsigned = C.bool(src.GetIsUnsigned())
	dst.base = C.int64_t(src.GetBase())
	dst.force = C.bool(src.GetForce())
}

func FromReprRebaseRequestGenerated(src *RebaseRequest) *autoidproto.RebaseRequest {
	if src == nil {
		return nil
	}
	out := &autoidproto.RebaseRequest{}
	out.DbID = int64(src.dbID)
	out.TblID = int64(src.tblID)
	out.IsUnsigned = bool(src.isUnsigned)
	out.Base = int64(src.base)
	out.Force = bool(src.force)
	return out
}

func NewReprRebaseResponseGenerated(arena *runtime.Arena, src *autoidproto.RebaseResponse) *RebaseResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*RebaseResponse)(arena.AllocZero(uintptr(C.sizeof_autoid_RebaseResponse)))
	IntoReprRebaseResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprRebaseResponseGenerated(arena *runtime.Arena, dst *RebaseResponse, src *autoidproto.RebaseResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocBytes(src.GetErrmsg()); length > 0 {
		dst.errmsg.data = (*C.uint8_t)(data)
		dst.errmsg.len = C.size_t(length)
	}
}

func FromReprRebaseResponseGenerated(src *RebaseResponse) *autoidproto.RebaseResponse {
	if src == nil {
		return nil
	}
	out := &autoidproto.RebaseResponse{}
	out.Errmsg = runtime.BytesFrom(unsafe.Pointer(src.errmsg.data), int(src.errmsg.len))
	return out
}
