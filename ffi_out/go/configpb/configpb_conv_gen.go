//go:build kvffi_gen
// +build kvffi_gen

package configpb

/*
#cgo CFLAGS: -I../../c
#include "kvproto_abi.h"
*/
import "C"

import (
	"unsafe"
	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
	configpbproto "github.com/pingcap/kvproto/pkg/configpb"
)

func NewReprConfigEntryGenerated(arena *runtime.Arena, src *configpbproto.ConfigEntry) *ConfigEntry {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ConfigEntry)(arena.AllocZero(uintptr(C.sizeof_configpb_ConfigEntry)))
	IntoReprConfigEntryGenerated(arena, ptr, src)
	return ptr
}

func IntoReprConfigEntryGenerated(arena *runtime.Arena, dst *ConfigEntry, src *configpbproto.ConfigEntry) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetName()); length > 0 {
		dst.name.data = (*C.char)(data)
		dst.name.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetValue()); length > 0 {
		dst.value.data = (*C.char)(data)
		dst.value.len = C.size_t(length)
	}
}

func FromReprConfigEntryGenerated(src *ConfigEntry) *configpbproto.ConfigEntry {
	if src == nil {
		return nil
	}
	out := &configpbproto.ConfigEntry{}
	out.Name = runtime.StringFrom(unsafe.Pointer(src.name.data), int(src.name.len))
	out.Value = runtime.StringFrom(unsafe.Pointer(src.value.data), int(src.value.len))
	return out
}

func NewReprConfigKindGenerated(arena *runtime.Arena, src *configpbproto.ConfigKind) *ConfigKind {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*ConfigKind)(arena.AllocZero(uintptr(C.sizeof_configpb_ConfigKind)))
	IntoReprConfigKindGenerated(arena, ptr, src)
	return ptr
}

func IntoReprConfigKindGenerated(arena *runtime.Arena, dst *ConfigKind, src *configpbproto.ConfigKind) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.kind_case = 0
	switch value := src.GetKind().(type) {
	case *configpbproto.ConfigKind_Local:
		dst.kind_case = C.int32_t(1)
		if value.Local != nil {
			dst.local = NewReprLocalGenerated(arena, value.Local)
		} else {
			dst.local = nil
		}
	case *configpbproto.ConfigKind_Global:
		dst.kind_case = C.int32_t(2)
		if value.Global != nil {
			dst.global = NewReprGlobalGenerated(arena, value.Global)
		} else {
			dst.global = nil
		}
	default:
		dst.kind_case = 0
	}
}

func FromReprConfigKindGenerated(src *ConfigKind) *configpbproto.ConfigKind {
	if src == nil {
		return nil
	}
	out := &configpbproto.ConfigKind{}
	switch int32(src.kind_case) {
	case 1:
		out.Kind = &configpbproto.ConfigKind_Local{
			Local: FromReprLocalGenerated(src.local),
		}
	case 2:
		out.Kind = &configpbproto.ConfigKind_Global{
			Global: FromReprGlobalGenerated(src.global),
		}
	}
	return out
}

func NewReprCreateRequestGenerated(arena *runtime.Arena, src *configpbproto.CreateRequest) *CreateRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CreateRequest)(arena.AllocZero(uintptr(C.sizeof_configpb_CreateRequest)))
	IntoReprCreateRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCreateRequestGenerated(arena *runtime.Arena, dst *CreateRequest, src *configpbproto.CreateRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetVersion(); value != nil {
		dst.version = NewReprVersionGenerated(arena, value)
	} else {
		dst.version = nil
	}
	if data, length := arena.AllocString(src.GetComponent()); length > 0 {
		dst.component.data = (*C.char)(data)
		dst.component.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetComponentId()); length > 0 {
		dst.component_id.data = (*C.char)(data)
		dst.component_id.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetConfig()); length > 0 {
		dst.config.data = (*C.char)(data)
		dst.config.len = C.size_t(length)
	}
}

func FromReprCreateRequestGenerated(src *CreateRequest) *configpbproto.CreateRequest {
	if src == nil {
		return nil
	}
	out := &configpbproto.CreateRequest{}
	if src.header != nil {
		out.Header = FromReprHeaderGenerated(src.header)
	}
	if src.version != nil {
		out.Version = FromReprVersionGenerated(src.version)
	}
	out.Component = runtime.StringFrom(unsafe.Pointer(src.component.data), int(src.component.len))
	out.ComponentId = runtime.StringFrom(unsafe.Pointer(src.component_id.data), int(src.component_id.len))
	out.Config = runtime.StringFrom(unsafe.Pointer(src.config.data), int(src.config.len))
	return out
}

func NewReprCreateResponseGenerated(arena *runtime.Arena, src *configpbproto.CreateResponse) *CreateResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*CreateResponse)(arena.AllocZero(uintptr(C.sizeof_configpb_CreateResponse)))
	IntoReprCreateResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprCreateResponseGenerated(arena *runtime.Arena, dst *CreateResponse, src *configpbproto.CreateResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetStatus(); value != nil {
		dst.status = NewReprStatusGenerated(arena, value)
	} else {
		dst.status = nil
	}
	if value := src.GetVersion(); value != nil {
		dst.version = NewReprVersionGenerated(arena, value)
	} else {
		dst.version = nil
	}
	if data, length := arena.AllocString(src.GetConfig()); length > 0 {
		dst.config.data = (*C.char)(data)
		dst.config.len = C.size_t(length)
	}
}

func FromReprCreateResponseGenerated(src *CreateResponse) *configpbproto.CreateResponse {
	if src == nil {
		return nil
	}
	out := &configpbproto.CreateResponse{}
	if src.header != nil {
		out.Header = FromReprHeaderGenerated(src.header)
	}
	if src.status != nil {
		out.Status = FromReprStatusGenerated(src.status)
	}
	if src.version != nil {
		out.Version = FromReprVersionGenerated(src.version)
	}
	out.Config = runtime.StringFrom(unsafe.Pointer(src.config.data), int(src.config.len))
	return out
}

func NewReprDeleteRequestGenerated(arena *runtime.Arena, src *configpbproto.DeleteRequest) *DeleteRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DeleteRequest)(arena.AllocZero(uintptr(C.sizeof_configpb_DeleteRequest)))
	IntoReprDeleteRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDeleteRequestGenerated(arena *runtime.Arena, dst *DeleteRequest, src *configpbproto.DeleteRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetVersion(); value != nil {
		dst.version = NewReprVersionGenerated(arena, value)
	} else {
		dst.version = nil
	}
	if value := src.GetKind(); value != nil {
		dst.kind = NewReprConfigKindGenerated(arena, value)
	} else {
		dst.kind = nil
	}
}

func FromReprDeleteRequestGenerated(src *DeleteRequest) *configpbproto.DeleteRequest {
	if src == nil {
		return nil
	}
	out := &configpbproto.DeleteRequest{}
	if src.header != nil {
		out.Header = FromReprHeaderGenerated(src.header)
	}
	if src.version != nil {
		out.Version = FromReprVersionGenerated(src.version)
	}
	if src.kind != nil {
		out.Kind = FromReprConfigKindGenerated(src.kind)
	}
	return out
}

func NewReprDeleteResponseGenerated(arena *runtime.Arena, src *configpbproto.DeleteResponse) *DeleteResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*DeleteResponse)(arena.AllocZero(uintptr(C.sizeof_configpb_DeleteResponse)))
	IntoReprDeleteResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprDeleteResponseGenerated(arena *runtime.Arena, dst *DeleteResponse, src *configpbproto.DeleteResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetStatus(); value != nil {
		dst.status = NewReprStatusGenerated(arena, value)
	} else {
		dst.status = nil
	}
	if value := src.GetVersion(); value != nil {
		dst.version = NewReprVersionGenerated(arena, value)
	} else {
		dst.version = nil
	}
}

func FromReprDeleteResponseGenerated(src *DeleteResponse) *configpbproto.DeleteResponse {
	if src == nil {
		return nil
	}
	out := &configpbproto.DeleteResponse{}
	if src.header != nil {
		out.Header = FromReprHeaderGenerated(src.header)
	}
	if src.status != nil {
		out.Status = FromReprStatusGenerated(src.status)
	}
	if src.version != nil {
		out.Version = FromReprVersionGenerated(src.version)
	}
	return out
}

func NewReprGetAllRequestGenerated(arena *runtime.Arena, src *configpbproto.GetAllRequest) *GetAllRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetAllRequest)(arena.AllocZero(uintptr(C.sizeof_configpb_GetAllRequest)))
	IntoReprGetAllRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetAllRequestGenerated(arena *runtime.Arena, dst *GetAllRequest, src *configpbproto.GetAllRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
}

func FromReprGetAllRequestGenerated(src *GetAllRequest) *configpbproto.GetAllRequest {
	if src == nil {
		return nil
	}
	out := &configpbproto.GetAllRequest{}
	if src.header != nil {
		out.Header = FromReprHeaderGenerated(src.header)
	}
	return out
}

func NewReprGetAllResponseGenerated(arena *runtime.Arena, src *configpbproto.GetAllResponse) *GetAllResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetAllResponse)(arena.AllocZero(uintptr(C.sizeof_configpb_GetAllResponse)))
	IntoReprGetAllResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetAllResponseGenerated(arena *runtime.Arena, dst *GetAllResponse, src *configpbproto.GetAllResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetStatus(); value != nil {
		dst.status = NewReprStatusGenerated(arena, value)
	} else {
		dst.status = nil
	}
	if values := src.GetLocalConfigs(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*LocalConfig)(nil)))
		array := unsafe.Slice((**LocalConfig)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprLocalConfigGenerated(arena, value)
		}
		dst.local_configs.data = (**LocalConfig)(ptr)
		dst.local_configs.len = C.size_t(len(values))
		dst.local_configs.cap = C.size_t(len(values))
	}
}

func FromReprGetAllResponseGenerated(src *GetAllResponse) *configpbproto.GetAllResponse {
	if src == nil {
		return nil
	}
	out := &configpbproto.GetAllResponse{}
	if src.header != nil {
		out.Header = FromReprHeaderGenerated(src.header)
	}
	if src.status != nil {
		out.Status = FromReprStatusGenerated(src.status)
	}
	if src.local_configs.data != nil && src.local_configs.len > 0 {
		length := int(src.local_configs.len)
		ptrs := unsafe.Slice((**LocalConfig)(unsafe.Pointer(src.local_configs.data)), length)
		out.LocalConfigs = make([]*configpbproto.LocalConfig, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.LocalConfigs = append(out.LocalConfigs, FromReprLocalConfigGenerated(ptr))
		}
	}
	return out
}

func NewReprGetRequestGenerated(arena *runtime.Arena, src *configpbproto.GetRequest) *GetRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetRequest)(arena.AllocZero(uintptr(C.sizeof_configpb_GetRequest)))
	IntoReprGetRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetRequestGenerated(arena *runtime.Arena, dst *GetRequest, src *configpbproto.GetRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetVersion(); value != nil {
		dst.version = NewReprVersionGenerated(arena, value)
	} else {
		dst.version = nil
	}
	if data, length := arena.AllocString(src.GetComponent()); length > 0 {
		dst.component.data = (*C.char)(data)
		dst.component.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetComponentId()); length > 0 {
		dst.component_id.data = (*C.char)(data)
		dst.component_id.len = C.size_t(length)
	}
}

func FromReprGetRequestGenerated(src *GetRequest) *configpbproto.GetRequest {
	if src == nil {
		return nil
	}
	out := &configpbproto.GetRequest{}
	if src.header != nil {
		out.Header = FromReprHeaderGenerated(src.header)
	}
	if src.version != nil {
		out.Version = FromReprVersionGenerated(src.version)
	}
	out.Component = runtime.StringFrom(unsafe.Pointer(src.component.data), int(src.component.len))
	out.ComponentId = runtime.StringFrom(unsafe.Pointer(src.component_id.data), int(src.component_id.len))
	return out
}

func NewReprGetResponseGenerated(arena *runtime.Arena, src *configpbproto.GetResponse) *GetResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*GetResponse)(arena.AllocZero(uintptr(C.sizeof_configpb_GetResponse)))
	IntoReprGetResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGetResponseGenerated(arena *runtime.Arena, dst *GetResponse, src *configpbproto.GetResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetStatus(); value != nil {
		dst.status = NewReprStatusGenerated(arena, value)
	} else {
		dst.status = nil
	}
	if value := src.GetVersion(); value != nil {
		dst.version = NewReprVersionGenerated(arena, value)
	} else {
		dst.version = nil
	}
	if data, length := arena.AllocString(src.GetConfig()); length > 0 {
		dst.config.data = (*C.char)(data)
		dst.config.len = C.size_t(length)
	}
}

func FromReprGetResponseGenerated(src *GetResponse) *configpbproto.GetResponse {
	if src == nil {
		return nil
	}
	out := &configpbproto.GetResponse{}
	if src.header != nil {
		out.Header = FromReprHeaderGenerated(src.header)
	}
	if src.status != nil {
		out.Status = FromReprStatusGenerated(src.status)
	}
	if src.version != nil {
		out.Version = FromReprVersionGenerated(src.version)
	}
	out.Config = runtime.StringFrom(unsafe.Pointer(src.config.data), int(src.config.len))
	return out
}

func NewReprGlobalGenerated(arena *runtime.Arena, src *configpbproto.Global) *Global {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Global)(arena.AllocZero(uintptr(C.sizeof_configpb_Global)))
	IntoReprGlobalGenerated(arena, ptr, src)
	return ptr
}

func IntoReprGlobalGenerated(arena *runtime.Arena, dst *Global, src *configpbproto.Global) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetComponent()); length > 0 {
		dst.component.data = (*C.char)(data)
		dst.component.len = C.size_t(length)
	}
}

func FromReprGlobalGenerated(src *Global) *configpbproto.Global {
	if src == nil {
		return nil
	}
	out := &configpbproto.Global{}
	out.Component = runtime.StringFrom(unsafe.Pointer(src.component.data), int(src.component.len))
	return out
}

func NewReprHeaderGenerated(arena *runtime.Arena, src *configpbproto.Header) *Header {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Header)(arena.AllocZero(uintptr(C.sizeof_configpb_Header)))
	IntoReprHeaderGenerated(arena, ptr, src)
	return ptr
}

func IntoReprHeaderGenerated(arena *runtime.Arena, dst *Header, src *configpbproto.Header) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.cluster_id = C.uint64_t(src.GetClusterId())
}

func FromReprHeaderGenerated(src *Header) *configpbproto.Header {
	if src == nil {
		return nil
	}
	out := &configpbproto.Header{}
	out.ClusterId = uint64(src.cluster_id)
	return out
}

func NewReprLocalGenerated(arena *runtime.Arena, src *configpbproto.Local) *Local {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Local)(arena.AllocZero(uintptr(C.sizeof_configpb_Local)))
	IntoReprLocalGenerated(arena, ptr, src)
	return ptr
}

func IntoReprLocalGenerated(arena *runtime.Arena, dst *Local, src *configpbproto.Local) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if data, length := arena.AllocString(src.GetComponentId()); length > 0 {
		dst.component_id.data = (*C.char)(data)
		dst.component_id.len = C.size_t(length)
	}
}

func FromReprLocalGenerated(src *Local) *configpbproto.Local {
	if src == nil {
		return nil
	}
	out := &configpbproto.Local{}
	out.ComponentId = runtime.StringFrom(unsafe.Pointer(src.component_id.data), int(src.component_id.len))
	return out
}

func NewReprLocalConfigGenerated(arena *runtime.Arena, src *configpbproto.LocalConfig) *LocalConfig {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*LocalConfig)(arena.AllocZero(uintptr(C.sizeof_configpb_LocalConfig)))
	IntoReprLocalConfigGenerated(arena, ptr, src)
	return ptr
}

func IntoReprLocalConfigGenerated(arena *runtime.Arena, dst *LocalConfig, src *configpbproto.LocalConfig) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetVersion(); value != nil {
		dst.version = NewReprVersionGenerated(arena, value)
	} else {
		dst.version = nil
	}
	if data, length := arena.AllocString(src.GetComponent()); length > 0 {
		dst.component.data = (*C.char)(data)
		dst.component.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetComponentId()); length > 0 {
		dst.component_id.data = (*C.char)(data)
		dst.component_id.len = C.size_t(length)
	}
	if data, length := arena.AllocString(src.GetConfig()); length > 0 {
		dst.config.data = (*C.char)(data)
		dst.config.len = C.size_t(length)
	}
}

func FromReprLocalConfigGenerated(src *LocalConfig) *configpbproto.LocalConfig {
	if src == nil {
		return nil
	}
	out := &configpbproto.LocalConfig{}
	if src.version != nil {
		out.Version = FromReprVersionGenerated(src.version)
	}
	out.Component = runtime.StringFrom(unsafe.Pointer(src.component.data), int(src.component.len))
	out.ComponentId = runtime.StringFrom(unsafe.Pointer(src.component_id.data), int(src.component_id.len))
	out.Config = runtime.StringFrom(unsafe.Pointer(src.config.data), int(src.config.len))
	return out
}

func NewReprStatusGenerated(arena *runtime.Arena, src *configpbproto.Status) *Status {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Status)(arena.AllocZero(uintptr(C.sizeof_configpb_Status)))
	IntoReprStatusGenerated(arena, ptr, src)
	return ptr
}

func IntoReprStatusGenerated(arena *runtime.Arena, dst *Status, src *configpbproto.Status) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.code = C.int32_t(int32(src.GetCode()))
	if data, length := arena.AllocString(src.GetMessage()); length > 0 {
		dst.message.data = (*C.char)(data)
		dst.message.len = C.size_t(length)
	}
}

func FromReprStatusGenerated(src *Status) *configpbproto.Status {
	if src == nil {
		return nil
	}
	out := &configpbproto.Status{}
	out.Code = configpbproto.StatusCode(int32(src.code))
	out.Message = runtime.StringFrom(unsafe.Pointer(src.message.data), int(src.message.len))
	return out
}

func NewReprUpdateRequestGenerated(arena *runtime.Arena, src *configpbproto.UpdateRequest) *UpdateRequest {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*UpdateRequest)(arena.AllocZero(uintptr(C.sizeof_configpb_UpdateRequest)))
	IntoReprUpdateRequestGenerated(arena, ptr, src)
	return ptr
}

func IntoReprUpdateRequestGenerated(arena *runtime.Arena, dst *UpdateRequest, src *configpbproto.UpdateRequest) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetVersion(); value != nil {
		dst.version = NewReprVersionGenerated(arena, value)
	} else {
		dst.version = nil
	}
	if value := src.GetKind(); value != nil {
		dst.kind = NewReprConfigKindGenerated(arena, value)
	} else {
		dst.kind = nil
	}
	if values := src.GetEntries(); len(values) > 0 {
		ptr := arena.AllocPointerArray(len(values), unsafe.Sizeof((*ConfigEntry)(nil)))
		array := unsafe.Slice((**ConfigEntry)(ptr), len(values))
		for i, value := range values {
			array[i] = NewReprConfigEntryGenerated(arena, value)
		}
		dst.entries.data = (**ConfigEntry)(ptr)
		dst.entries.len = C.size_t(len(values))
		dst.entries.cap = C.size_t(len(values))
	}
}

func FromReprUpdateRequestGenerated(src *UpdateRequest) *configpbproto.UpdateRequest {
	if src == nil {
		return nil
	}
	out := &configpbproto.UpdateRequest{}
	if src.header != nil {
		out.Header = FromReprHeaderGenerated(src.header)
	}
	if src.version != nil {
		out.Version = FromReprVersionGenerated(src.version)
	}
	if src.kind != nil {
		out.Kind = FromReprConfigKindGenerated(src.kind)
	}
	if src.entries.data != nil && src.entries.len > 0 {
		length := int(src.entries.len)
		ptrs := unsafe.Slice((**ConfigEntry)(unsafe.Pointer(src.entries.data)), length)
		out.Entries = make([]*configpbproto.ConfigEntry, 0, length)
		for _, ptr := range ptrs {
			if ptr == nil {
				continue
			}
			out.Entries = append(out.Entries, FromReprConfigEntryGenerated(ptr))
		}
	}
	return out
}

func NewReprUpdateResponseGenerated(arena *runtime.Arena, src *configpbproto.UpdateResponse) *UpdateResponse {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*UpdateResponse)(arena.AllocZero(uintptr(C.sizeof_configpb_UpdateResponse)))
	IntoReprUpdateResponseGenerated(arena, ptr, src)
	return ptr
}

func IntoReprUpdateResponseGenerated(arena *runtime.Arena, dst *UpdateResponse, src *configpbproto.UpdateResponse) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	if value := src.GetHeader(); value != nil {
		dst.header = NewReprHeaderGenerated(arena, value)
	} else {
		dst.header = nil
	}
	if value := src.GetStatus(); value != nil {
		dst.status = NewReprStatusGenerated(arena, value)
	} else {
		dst.status = nil
	}
	if value := src.GetVersion(); value != nil {
		dst.version = NewReprVersionGenerated(arena, value)
	} else {
		dst.version = nil
	}
	if data, length := arena.AllocString(src.GetConfig()); length > 0 {
		dst.config.data = (*C.char)(data)
		dst.config.len = C.size_t(length)
	}
}

func FromReprUpdateResponseGenerated(src *UpdateResponse) *configpbproto.UpdateResponse {
	if src == nil {
		return nil
	}
	out := &configpbproto.UpdateResponse{}
	if src.header != nil {
		out.Header = FromReprHeaderGenerated(src.header)
	}
	if src.status != nil {
		out.Status = FromReprStatusGenerated(src.status)
	}
	if src.version != nil {
		out.Version = FromReprVersionGenerated(src.version)
	}
	out.Config = runtime.StringFrom(unsafe.Pointer(src.config.data), int(src.config.len))
	return out
}

func NewReprVersionGenerated(arena *runtime.Arena, src *configpbproto.Version) *Version {
	if arena == nil || src == nil {
		return nil
	}
	ptr := (*Version)(arena.AllocZero(uintptr(C.sizeof_configpb_Version)))
	IntoReprVersionGenerated(arena, ptr, src)
	return ptr
}

func IntoReprVersionGenerated(arena *runtime.Arena, dst *Version, src *configpbproto.Version) {
	if arena == nil || dst == nil || src == nil {
		return
	}
	dst.local = C.uint64_t(src.GetLocal())
	dst.global = C.uint64_t(src.GetGlobal())
}

func FromReprVersionGenerated(src *Version) *configpbproto.Version {
	if src == nil {
		return nil
	}
	out := &configpbproto.Version{}
	out.Local = uint64(src.local)
	out.Global = uint64(src.global)
	return out
}
