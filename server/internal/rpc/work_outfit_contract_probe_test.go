// Loại đầu vào: hợp đồng protobuf WorkView của bản lưu Kiếp và Năm phát lại

package rpc_test

import (
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"

	pb "cestlavie/server/gen/cestlavie/v1"
)

func TestWorkOutfitContractProbe(t *testing.T) {
	for _, tc := range []struct {
		name    string
		message protoreflect.ProtoMessage
	}{
		{"LifeSnapshot", &pb.LifeView{}},
		{"PlaybackYear", &pb.Year{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			work := tc.message.ProtoReflect().Descriptor().Fields().ByName("work")
			if work == nil || work.Message() == nil || work.Message().Name() != "WorkView" {
				t.Fatal("the client response must carry WorkView")
			}
			outfit := work.Message().Fields().ByName("outfit")
			if outfit == nil || outfit.Kind() != protoreflect.StringKind || outfit.IsList() {
				t.Error("WorkView.outfit must carry one outfit name")
			}
		})
	}
}
