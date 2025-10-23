#[path = "../../ffi_out/rust/kvproto_abi.rs"]
pub mod abi;

pub mod arena;

pub mod autoid;
pub mod backup;
pub mod cdcpb;
pub mod configpb;
pub mod coprocessor;
pub mod deadlock;
pub mod debugpb;
pub mod diagnosticspb;
pub mod disaggregated;
pub mod encryptionpb;
pub mod enginepb;
pub mod eraftpb;
pub mod errorpb;
pub mod gcpb;
pub mod import_kvpb;
pub mod import_sstpb;
pub mod keyspacepb;
pub mod kvrpcpb;
pub mod logbackup;
pub mod meta_storagepb;
pub mod metapb;
pub mod mpp;
pub mod pdpb;
pub mod raft_cmdpb;
pub mod raft_serverpb;
pub mod recover_data;
pub mod replication_modepb;
pub mod resource_manager;
pub mod resource_usage_agent;
pub mod schedulingpb;
pub mod tikvpb;
pub mod tracepb;
pub mod tsopb;

#[cfg(test)]
mod tests;
