//go:build kvffi_gen
// +build kvffi_gen

package tests

import (
	"reflect"
	"testing"

	pdpbffi "github.com/pingcap/kvproto/ffi_out/go/pdpb"
	runtime "github.com/pingcap/kvproto/ffi_out/go/runtime"
	pdpb "github.com/pingcap/kvproto/pkg/pdpb"
)

func TestGeneratedMemberRoundTrip(t *testing.T) {
	member := &pdpb.Member{
		Name:           "m1",
		MemberId:       42,
		PeerUrls:       []string{"http://peer-1", "http://peer-2"},
		ClientUrls:     []string{"http://client-1"},
		LeaderPriority: 7,
		DeployPath:     "/path",
		BinaryVersion:  "v1.2.3",
		GitHash:        "cafebabe",
		DcLocation:     "dc1",
	}

	arena := runtime.NewArena()
	defer arena.Free()

	// Generated conversion path.
	genRepr := pdpbffi.NewReprMemberGenerated(arena, member)
	genRound := pdpbffi.FromReprMemberGenerated(genRepr)
	if !reflect.DeepEqual(member, genRound) {
		t.Fatalf("round trip mismatch: expected %#v, got %#v", member, genRound)
	}
}

func TestGeneratedGetMembersResponseRoundTrip(t *testing.T) {
	resp := &pdpb.GetMembersResponse{
		Header: &pdpb.ResponseHeader{
			ClusterId: 123,
			Error:     &pdpb.Error{Type: pdpb.ErrorType_REGION_NOT_FOUND, Message: "oops"},
		},
		Members: []*pdpb.Member{
			{
				Name:           "m1",
				MemberId:       1,
				PeerUrls:       []string{"http://peer-1"},
				ClientUrls:     []string{"http://client-1"},
				LeaderPriority: 5,
				DeployPath:     "/path",
				BinaryVersion:  "v1",
				GitHash:        "deadbeef",
				DcLocation:     "dc1",
			},
			{
				Name:           "m2",
				MemberId:       2,
				PeerUrls:       []string{"http://peer-2"},
				ClientUrls:     []string{"http://client-2"},
				LeaderPriority: -1,
				DeployPath:     "/path2",
				BinaryVersion:  "v2",
				GitHash:        "cafebabe",
				DcLocation:     "dc2",
			},
		},
		Leader:     &pdpb.Member{Name: "leader", MemberId: 9},
		EtcdLeader: &pdpb.Member{Name: "etcd", MemberId: 10},
		TsoAllocatorLeaders: map[string]*pdpb.Member{
			"dc1": {Name: "m1", MemberId: 1},
			"dc2": {Name: "m2", MemberId: 2},
		},
	}

	arena := runtime.NewArena()
	defer arena.Free()

	genRepr := pdpbffi.NewReprGetMembersResponseGenerated(arena, resp)
	genRound := pdpbffi.FromReprGetMembersResponseGenerated(genRepr)

	if !reflect.DeepEqual(resp, genRound) {
		t.Fatalf("round trip mismatch: expected %#v, got %#v", resp, genRound)
	}
}
