// Loại đầu vào: tài sản ròng, thu nhập hằng năm, hạng thu nhập theo Territory, thay đổi so với năm trước, tiền tiết kiệm, chi tiết ngân sách, số tiền danh nghĩa theo nội tệ, số tiền thực bằng đô la quốc tế

package lifeprobe_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"

	pb "cestlavie/server/gen/cestlavie/v1"
)

func TestMoneyLifeAPIProbe(t *testing.T) {
	service := pb.File_cestlavie_v1_life_proto.Services().ByName("LifeService")
	var paths []string
	for _, name := range []protoreflect.Name{"StartLife", "GetLife", "Advance", "Choose"} {
		method := service.Methods().ByName(name)
		if method == nil {
			t.Fatalf("LifeService is missing %s", name)
		}
		paths = append(paths, moneyResponseFields(method.Output(), "", nil)...)
	}
	for _, tc := range []struct{ name, terms string }{
		{"net worth", `networth|netassets|(?:money|economy)\.balance`},
		{"yearly income", `(?:annual|yearly|lastyear)income|incomeforyear|(?:money|economy|budget)\.income\b`},
		{"Territory income rank", `income[^.]*?(?:rank|percentile|quintile|decile)|income\.(?:rank|percentile|quintile|decile)|(?:rank|percentile)[^.]*income`},
		{"last-year change", `(?:yearly|annual|lastyear|networth)[^.]*(?:delta|change)|(?:delta|change)[^.]*(?:year|networth)|(?:money|economy|networth)\.(?:lastchange|lastdelta|change|delta)\b`},
		{"savings", `\b(?:savings|savingsbalance|savingsdeposit|savedamount)\b`},
		{"budget breakdown", `budget(?:breakdown|items|lines|categories)|budget\.[^.]+`},
		{"nominal local currency", `nominal|local(?:amount|value|money)|(?:networth|money|amount|income)\.local\b`},
		{"real dollars", `realdollar|realusd|real(?:value|amount|money|income|networth)|internationaldollar|constant(?:dollar|usd)|(?:networth|money|amount|income)\.(?:real|ppp)\b`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			match := regexp.MustCompile(tc.terms)
			if !slices.ContainsFunc(paths, match.MatchString) {
				t.Errorf("no field carrying %s is reachable from a LifeService response", tc.name)
			}
		})
	}
}

// Inspect only the public response graph while allowing flat and nested money fields.
func moneyResponseFields(msg protoreflect.MessageDescriptor, parent string, stack []protoreflect.FullName) []string {
	if slices.Contains(stack, msg.FullName()) {
		return nil
	}
	stack = append(stack, msg.FullName())
	var paths []string
	for i := 0; i < msg.Fields().Len(); i++ {
		field := msg.Fields().Get(i)
		name := strings.ReplaceAll(strings.ToLower(string(field.Name())), "_", "")
		path := parent + name
		paths = append(paths, path)
		if child := field.Message(); child != nil && !field.IsMap() {
			paths = append(paths, moneyResponseFields(child, path+".", stack)...)
		}
	}
	return paths
}
