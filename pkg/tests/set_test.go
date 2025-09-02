package tests

import (
	"strings"
	"testing"

	"github.com/latoucr/tcgdex-go-sdk/pkg/request"
	"github.com/latoucr/tcgdex-go-sdk/pkg/service"
)

func TestGetSets(t *testing.T) {
	tests := []struct {
		name   string
		o      []request.Option
		wantID []string
	}{
		{
			name: "Base Set 1",
			o: []request.Option{
				request.Sort("name", "DESC"),
				request.Paginate(1, 5),
			},
			wantID: []string{"sma", "xya", "tk-xy-w", "tk-xy-sy", "tk-xy-su"},
		},
		{
			name:   "SM Series",
			o:      []request.Option{request.Filter("name", "Ultra Prism")},
			wantID: []string{"sm5"},
		},
		{
			name:   "SV Series - White Flare",
			o:      []request.Option{request.Filter("name", "White Flare")},
			wantID: []string{"sv10.5w"},
		},
	}

	c := service.NewClient()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sets, err := c.GetSets(tt.o...)
			if err != nil {
				t.Error(err)
			}

			// Preprocess want IDs to a set
			wantIDS := make(map[string]struct{})
			for _, id := range tt.wantID {
				wantIDS[strings.ToLower(id)] = struct{}{}
			}
			for _, set := range sets {
				delete(wantIDS, set.ID)
			}
			if len(wantIDS) > 0 {
				var leftovers []string
				for id := range wantIDS {
					leftovers = append(leftovers, id)
				}
				t.Errorf("did not find expected set IDs: %v", strings.Join(leftovers, ", "))
			}
		})
	}
}

func TestGetSet(t *testing.T) {
	const want = "swsh3"
	c := service.NewClient()
	set, err := c.GetSet(want)
	if err != nil {
		t.Error(err)
	}
	if set == nil {
		t.Errorf("GetSet() = %v, want %v", set, want)
	}
}
