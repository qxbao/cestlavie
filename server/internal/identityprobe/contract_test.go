// Loại đầu vào: LifeView khi tạo Life, tên do người chơi nhập khi tạo Soul

package identityprobe_test

import (
	"strings"
	"testing"

	pb "cestlavie/server/gen/cestlavie/v1"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func fieldByMeaning(m protoreflect.MessageDescriptor, names ...string) protoreflect.FieldDescriptor {
	for _, f := range fieldsOf(m) {
		for _, name := range names {
			if strings.EqualFold(strings.ReplaceAll(string(f.Name()), "_", ""), name) {
				return f
			}
		}
	}
	return nil
}

func fieldsOf(m protoreflect.MessageDescriptor) []protoreflect.FieldDescriptor {
	if m == nil {
		return nil
	}
	f := m.Fields()
	out := make([]protoreflect.FieldDescriptor, 0, f.Len())
	for i := range f.Len() {
		out = append(out, f.Get(i))
	}
	return out
}

func TestBirthIdentityAPIContract(t *testing.T) {
	svc := pb.File_cestlavie_v1_life_proto.Services().ByName("LifeService")
	start := svc.Methods().ByName("StartLife")
	guest := svc.Methods().ByName("CreateGuestSoul")

	t.Run("LifeView from StartLife", func(t *testing.T) {
		view := start.Output().Fields().ByName("life").Message()
		records := []protoreflect.MessageDescriptor{view}
		for _, label := range []string{"identity", "origin", "birth", "birthIdentity"} {
			if f := fieldByMeaning(view, label); f != nil && f.Message() != nil {
				records = append(records, f.Message())
			}
		}
		for _, attribute := range []string{"name", "sex", "temperament", "gifts"} {
			found := false
			for _, record := range records {
				names := []string{attribute}
				if attribute == "name" {
					names = append(names, "birthName", "fullName", "displayName", "protagonistName")
				}
				if fieldByMeaning(record, names...) != nil {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("StartLife's public LifeView carries no %s", attribute)
			}
		}
	})

	t.Run("Soul creation with a supplied Unicode name", func(t *testing.T) {
		const chosenName = "Nguyễn An Nhiên"
		for _, method := range []protoreflect.MethodDescriptor{start, guest} {
			if f := fieldByMeaning(method.Input(), "name", "displayName", "chosenName", "customName", "nameOverride", "protagonistName", "birthName", "playerName", "lifeName"); f != nil && f.Kind() == protoreflect.StringKind {
				return
			}
		}
		t.Errorf("Soul creation requests have no text input for a name such as %q", chosenName)
	})
}
