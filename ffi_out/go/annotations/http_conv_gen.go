//go:build kvffi_gen
// +build kvffi_gen

package annotations

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"
	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
	annotationsproto "google.golang.org/genproto/googleapis/api/annotations"
)

func NewReprCustomHttpPatternGenerated(arena *runtime.Arena, src *annotationsproto.CustomHttpPattern) *CustomHttpPattern {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CustomHttpPattern)(arena.AllocZero(uintptr(C.sizeof_google_api_CustomHttpPattern)))
	IntoReprCustomHttpPatternGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCustomHttpPatternGenerated(arena *runtime.Arena, dst *CustomHttpPattern, src *annotationsproto.CustomHttpPattern) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetKind()); length > 0 {
		dst.kind.data = (*C.char)(data)
		dst.kind.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetPath()); length > 0 {
		dst.path.data = (*C.char)(data)
		dst.path.len = C.size_t(length)
	}
}

func FromReprCustomHttpPatternGenerated(src *CustomHttpPattern) *annotationsproto.CustomHttpPattern {
	if src == nil {
		return nil
	}
	out := &annotationsproto.CustomHttpPattern{}
	out.Kind = runtime.StringFrom(unsafe.Pointer(src.kind.data), int(src.kind.len))
	out.Path = runtime.StringFrom(unsafe.Pointer(src.path.data), int(src.path.len))
	return out
}

func NewReprHttpGenerated(arena *runtime.Arena, src *annotationsproto.Http) *Http {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Http)(arena.AllocZero(uintptr(C.sizeof_google_api_Http)))
	IntoReprHttpGenerated(arena, ptr, src)
	return ptr
}

func IntoReprHttpGenerated(arena *runtime.Arena, dst *Http, src *annotationsproto.Http) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if values := src.GetRules(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*HttpRule)(nil)))
		array := unsafe.Slice((**HttpRule)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprHttpRuleGenerated(arena, value)
		}
		dst.rules.data = (**HttpRule)(ptr)
		dst.rules.len = C.size_t(len(values))
		dst.rules.cap = C.size_t(len(values))
	}
	dst.fully_decode_reserved_expansion = C.bool(src.GetFullyDecodeReservedExpansion())
}

func FromReprHttpGenerated(src *Http) *annotationsproto.Http {
	if src == nil {
		return nil
	}
	out := &annotationsproto.Http{}
	if src.rules.data != nil && src.rules.len > 0 {
		length := int(src.rules.len)
		ptrs := unsafe.Slice((**HttpRule)(unsafe.Pointer(src.rules.data)), length)
		out.Rules = make([]*annotationsproto.HttpRule, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Rules = append(out.Rules, FromReprHttpRuleGenerated(ptr))
		}
	}
	out.FullyDecodeReservedExpansion = bool(src.fully_decode_reserved_expansion)
	return out
}

func NewReprHttpRuleGenerated(arena *runtime.Arena, src *annotationsproto.HttpRule) *HttpRule {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*HttpRule)(arena.AllocZero(uintptr(C.sizeof_google_api_HttpRule)))
	IntoReprHttpRuleGenerated(arena, ptr, src)
	return ptr
}

func IntoReprHttpRuleGenerated(arena *runtime.Arena, dst *HttpRule, src *annotationsproto.HttpRule) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetSelector()); length > 0 {
		dst.selector.data = (*C.char)(data)
		dst.selector.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetBody()); length > 0 {
		dst.body.data = (*C.char)(data)
		dst.body.len = C.size_t(length)
	}
	if values := src.GetAdditionalBindings(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*HttpRule)(nil)))
		array := unsafe.Slice((**HttpRule)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprHttpRuleGenerated(arena, value)
		}
		dst.additional_bindings.data = (**HttpRule)(ptr)
		dst.additional_bindings.len = C.size_t(len(values))
		dst.additional_bindings.cap = C.size_t(len(values))
	}
	if data, length := arena.AllocString(src.GetResponseBody()); length > 0 {
		dst.response_body.data = (*C.char)(data)
		dst.response_body.len = C.size_t(length)
	}
	dst.pattern_case = 0
	switch value := src.GetPattern().(type) {
	case *annotationsproto.HttpRule_Get:
		dst.pattern_case = C.int32_t(2)
		if data, length := arena.AllocString(value.Get); length > 0 {
			dst.get.data = (*C.char)(data)
			dst.get.len = C.size_t(length)
		} else {
			dst.get.data = nil
			dst.get.len = 0
		}
	case *annotationsproto.HttpRule_Put:
		dst.pattern_case = C.int32_t(3)
		if data, length := arena.AllocString(value.Put); length > 0 {
			dst.put.data = (*C.char)(data)
			dst.put.len = C.size_t(length)
		} else {
			dst.put.data = nil
			dst.put.len = 0
		}
	case *annotationsproto.HttpRule_Post:
		dst.pattern_case = C.int32_t(4)
		if data, length := arena.AllocString(value.Post); length > 0 {
			dst.post.data = (*C.char)(data)
			dst.post.len = C.size_t(length)
		} else {
			dst.post.data = nil
			dst.post.len = 0
		}
	case *annotationsproto.HttpRule_Delete:
		dst.pattern_case = C.int32_t(5)
		if data, length := arena.AllocString(value.Delete); length > 0 {
			dst.delete.data = (*C.char)(data)
			dst.delete.len = C.size_t(length)
		} else {
			dst.delete.data = nil
			dst.delete.len = 0
		}
	case *annotationsproto.HttpRule_Patch:
		dst.pattern_case = C.int32_t(6)
		if data, length := arena.AllocString(value.Patch); length > 0 {
			dst.patch.data = (*C.char)(data)
			dst.patch.len = C.size_t(length)
		} else {
			dst.patch.data = nil
			dst.patch.len = 0
		}
	case *annotationsproto.HttpRule_Custom:
		dst.pattern_case = C.int32_t(8)
		if value.Custom != nil {
			dst.custom = NewReprCustomHttpPatternGenerated(arena, value.Custom)
		} else {
			dst.custom = nil
		}
	default:
		dst.pattern_case = 0
	}
}

func FromReprHttpRuleGenerated(src *HttpRule) *annotationsproto.HttpRule {
	if src == nil {
		return nil
	}
	out := &annotationsproto.HttpRule{}
	out.Selector = runtime.StringFrom(unsafe.Pointer(src.selector.data), int(src.selector.len))
	out.Body = runtime.StringFrom(unsafe.Pointer(src.body.data), int(src.body.len))
	if src.additional_bindings.data != nil && src.additional_bindings.len > 0 {
		length := int(src.additional_bindings.len)
		ptrs := unsafe.Slice((**HttpRule)(unsafe.Pointer(src.additional_bindings.data)), length)
		out.AdditionalBindings = make([]*annotationsproto.HttpRule, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.AdditionalBindings = append(out.AdditionalBindings, FromReprHttpRuleGenerated(ptr))
		}
	}
	out.ResponseBody = runtime.StringFrom(unsafe.Pointer(src.response_body.data), int(src.response_body.len))
	switch int32(src.pattern_case) {
	case 2:
		out.Pattern = &annotationsproto.HttpRule_Get{
			Get: runtime.StringFrom(unsafe.Pointer(src.get.data), int(src.get.len)),
		}
	case 3:
		out.Pattern = &annotationsproto.HttpRule_Put{
			Put: runtime.StringFrom(unsafe.Pointer(src.put.data), int(src.put.len)),
		}
	case 4:
		out.Pattern = &annotationsproto.HttpRule_Post{
			Post: runtime.StringFrom(unsafe.Pointer(src.post.data), int(src.post.len)),
		}
	case 5:
		out.Pattern = &annotationsproto.HttpRule_Delete{
			Delete: runtime.StringFrom(unsafe.Pointer(src.delete.data), int(src.delete.len)),
		}
	case 6:
		out.Pattern = &annotationsproto.HttpRule_Patch{
			Patch: runtime.StringFrom(unsafe.Pointer(src.patch.data), int(src.patch.len)),
		}
	case 8:
		out.Pattern = &annotationsproto.HttpRule_Custom{
			Custom: FromReprCustomHttpPatternGenerated(src.custom),
		}
	}
	return out
}
