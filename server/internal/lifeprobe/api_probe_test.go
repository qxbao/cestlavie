// Loại đầu vào: hợp đồng API protobuf (LifeService) cho chỉ số mở rộng, Skill, Pursuit, Figure, nhãn rủi ro, dòng giải thích, Legacy; trường xác suất/phần trăm bị cấm gửi tới client
//
// Black-box probe of the public API contract: it reads the descriptors of the generated
// protobuf package (the same contract the web client is generated from) and checks that the
// Life systems are exposed, without assuming message or field numbering.
package lifeprobe_test

import (
	"regexp"
	"strings"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"

	pb "cestlavie/server/gen/cestlavie/v1"
)

func allMessages(fd protoreflect.FileDescriptor) []protoreflect.MessageDescriptor {
	var out []protoreflect.MessageDescriptor
	var walk func(ms protoreflect.MessageDescriptors)
	walk = func(ms protoreflect.MessageDescriptors) {
		for i := 0; i < ms.Len(); i++ {
			out = append(out, ms.Get(i))
			walk(ms.Get(i).Messages())
		}
	}
	walk(fd.Messages())
	return out
}

func fieldNames(m protoreflect.MessageDescriptor) map[string]protoreflect.FieldDescriptor {
	out := map[string]protoreflect.FieldDescriptor{}
	for i := 0; i < m.Fields().Len(); i++ {
		f := m.Fields().Get(i)
		out[strings.ReplaceAll(string(f.Name()), "_", "")] = f
	}
	return out
}

func TestLifeAPIContractProbe(t *testing.T) {
	fd := pb.File_cestlavie_v1_life_proto
	msgs := allMessages(fd)
	anyField := func(re *regexp.Regexp) (protoreflect.MessageDescriptor, protoreflect.FieldDescriptor) {
		for _, m := range msgs {
			for n, f := range fieldNames(m) {
				if re.MatchString(n) {
					return m, f
				}
			}
		}
		return nil, nil
	}
	msgNamed := func(re *regexp.Regexp) protoreflect.MessageDescriptor {
		for _, m := range msgs {
			if re.MatchString(string(m.Name())) {
				return m
			}
		}
		return nil
	}

	t.Run("chỉ số mở rộng", func(t *testing.T) {
		for _, s := range []string{"wealth", "power", "renown", "heat"} {
			if m, _ := anyField(regexp.MustCompile(`^` + s + `$`)); m == nil {
				t.Errorf("the API exposes no %s stat", s)
			}
		}
		if m, _ := anyField(regexp.MustCompile(`underworld`)); m == nil {
			t.Errorf("the API exposes no Underworld ties stat")
		}
		if _, f := anyField(regexp.MustCompile(`^renown$`)); f != nil && f.Kind() != protoreflect.Int32Kind && f.Kind() != protoreflect.Sint32Kind &&
			f.Kind() != protoreflect.Int64Kind && f.Kind() != protoreflect.Sint64Kind && f.Kind() != protoreflect.FloatKind && f.Kind() != protoreflect.DoubleKind {
			t.Errorf("Renown can be negative: it needs a signed type, got %s", f.Kind())
		}
	})

	t.Run("Skill", func(t *testing.T) {
		if m, _ := anyField(regexp.MustCompile(`skill`)); m == nil && msgNamed(regexp.MustCompile(`Skill`)) == nil {
			t.Errorf("the API exposes no Skills")
		}
	})

	t.Run("Pursuit", func(t *testing.T) {
		if m, _ := anyField(regexp.MustCompile(`pursuit`)); m == nil {
			t.Errorf("the API exposes no Pursuit (current or available)")
		}
		svc := fd.Services().ByName("LifeService")
		found := false
		for i := 0; i < svc.Methods().Len(); i++ {
			if strings.Contains(string(svc.Methods().Get(i).Name()), "Pursuit") {
				found = true
			}
		}
		if !found {
			t.Errorf("LifeService has no RPC to change the Pursuit (the picker must work while the clock runs)")
		}
	})

	t.Run("Figure", func(t *testing.T) {
		fig := msgNamed(regexp.MustCompile(`Figure`))
		if fig == nil {
			t.Fatalf("the API has no Figure message")
		}
		f := fieldNames(fig)
		for _, want := range []string{"age", "loyalty", "attachment"} {
			if f[want] == nil {
				t.Errorf("Figure lacks %s", want)
			}
		}
		if f["alive"] == nil && f["dead"] == nil && f["died"] == nil {
			t.Errorf("Figure lacks alive/dead")
		}
		listed := false
		for _, m := range msgs {
			for _, fl := range fieldNames(m) {
				if fl.IsList() && fl.Message() != nil && fl.Message().FullName() == fig.FullName() {
					listed = true
				}
			}
		}
		if !listed {
			t.Errorf("no message carries a list of Figures")
		}
	})

	t.Run("nhãn rủi ro", func(t *testing.T) {
		m, f := anyField(regexp.MustCompile(`risk`))
		if m == nil {
			t.Fatalf("no choice carries a risk label")
		}
		if e := f.Enum(); e != nil {
			var vals []string
			for i := 0; i < e.Values().Len(); i++ {
				vals = append(vals, strings.ToLower(string(e.Values().Get(i).Name())))
			}
			joined := strings.Join(vals, " ")
			for _, want := range []string{"low", "medium", "high", "reckless"} {
				if !strings.Contains(joined, want) {
					t.Errorf("risk enum lacks %s: %v", want, vals)
				}
			}
		} else if f.Kind() != protoreflect.StringKind {
			t.Errorf("the risk label must be qualitative (enum or string), got %s", f.Kind())
		}
	})

	t.Run("không gửi phần trăm chính xác", func(t *testing.T) {
		re := regexp.MustCompile(`percent|probab|odds|chance|pct`)
		for _, m := range msgs {
			for n, f := range fieldNames(m) {
				if re.MatchString(n) {
					t.Errorf("%s.%s would send exact odds to the client", m.Name(), f.Name())
				}
			}
		}
		if m, _ := anyField(regexp.MustCompile(`risk`)); m != nil {
			for _, f := range fieldNames(m) {
				if f.Kind() == protoreflect.FloatKind || f.Kind() == protoreflect.DoubleKind {
					t.Errorf("%s.%s is a number next to the risk label; exact odds must not reach the client", m.Name(), f.Name())
				}
			}
		}
	})

	t.Run("dòng giải thích", func(t *testing.T) {
		if m, f := anyField(regexp.MustCompile(`explan`)); m == nil || f.Kind() != protoreflect.StringKind {
			t.Errorf("no outcome carries a one-line explanation string")
		}
	})

	t.Run("Legacy", func(t *testing.T) {
		lg := msgNamed(regexp.MustCompile(`Legacy`))
		if lg == nil {
			t.Fatalf("the API has no Legacy message")
		}
		f := fieldNames(lg)
		for _, axis := range []string{"wealth", "power", "longevity", "happiness", "lineage"} {
			if f[axis] == nil {
				t.Errorf("Legacy lacks the %s axis", axis)
			}
		}
		mark := false
		for n := range f {
			if strings.Contains(n, "mark") || strings.Contains(n, "histor") {
				mark = true
			}
			if n == "score" || n == "total" {
				t.Errorf("Legacy must not carry a single %s", n)
			}
		}
		if !mark {
			t.Errorf("Legacy lacks the historical mark axis")
		}
	})
}
