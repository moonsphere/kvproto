use crate::ffi_runtime::abi::ResourceManagerConsumption;
use crate::ffi_runtime::arena::Arena;
use crate::resource_manager;

pub fn consumption_to_repr<'a>(
    arena: &'a mut Arena,
    src: &resource_manager::Consumption,
) -> &'a mut ResourceManagerConsumption {
    arena.alloc_struct(ResourceManagerConsumption {
        r_r_u: src.get_r_r_u(),
        w_r_u: src.get_w_r_u(),
        read_bytes: src.get_read_bytes(),
        write_bytes: src.get_write_bytes(),
        total_cpu_time_ms: src.get_total_cpu_time_ms(),
        sql_layer_cpu_time_ms: src.get_sql_layer_cpu_time_ms(),
        kv_read_rpc_count: src.get_kv_read_rpc_count(),
        kv_write_rpc_count: src.get_kv_write_rpc_count(),
        read_cross_az_traffic_bytes: src.get_read_cross_az_traffic_bytes(),
        write_cross_az_traffic_bytes: src.get_write_cross_az_traffic_bytes(),
    })
}

pub fn consumption_from_repr(
    src: *const ResourceManagerConsumption,
) -> Option<resource_manager::Consumption> {
    if src.is_null() {
        return None;
    }
    let repr = unsafe { &*src };
    let mut out = resource_manager::Consumption::new();
    out.set_r_r_u(repr.r_r_u);
    out.set_w_r_u(repr.w_r_u);
    out.set_read_bytes(repr.read_bytes);
    out.set_write_bytes(repr.write_bytes);
    out.set_total_cpu_time_ms(repr.total_cpu_time_ms);
    out.set_sql_layer_cpu_time_ms(repr.sql_layer_cpu_time_ms);
    out.set_kv_read_rpc_count(repr.kv_read_rpc_count);
    out.set_kv_write_rpc_count(repr.kv_write_rpc_count);
    out.set_read_cross_az_traffic_bytes(repr.read_cross_az_traffic_bytes);
    out.set_write_cross_az_traffic_bytes(repr.write_cross_az_traffic_bytes);
    Some(out)
}
