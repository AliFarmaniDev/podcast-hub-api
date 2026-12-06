package pagination

import (
	"strconv"
	"testing"
)

// TestParse covers defaults, limits, query cleanup, and overflow handling.
func TestParse(t *testing.T) {
	tests := []struct {
		name       string
		page       string
		limit      string
		query      string
		wantPage   int
		wantLimit  int
		wantOffset int
		wantQuery  string
		wantErr    bool
	}{
		{name: "defaults", wantPage: 1, wantLimit: DefaultLimit},
		{name: "custom values", page: "3", limit: "10", query: " tech ", wantPage: 3, wantLimit: 10, wantOffset: 20, wantQuery: "tech"},
		{name: "invalid page", page: "0", wantErr: true},
		{name: "invalid limit", limit: "101", wantErr: true},
		{name: "long query", query: string(make([]rune, MaxQuerySize+1)), wantErr: true},
		{name: "offset overflow", page: strconv.Itoa(int(^uint(0) >> 1)), limit: "100", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params, err := Parse(tt.page, tt.limit, tt.query)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Parse() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if params.Page != tt.wantPage || params.Limit != tt.wantLimit ||
				params.Offset != tt.wantOffset || params.Query != tt.wantQuery {
				t.Fatalf("Parse() = %+v", params)
			}
		})
	}
}

// TestNewMetadata checks total page calculation.
func TestNewMetadata(t *testing.T) {
	params := Params{Page: 2, Limit: 20}
	metadata := NewMetadata(params, 41)
	if metadata.Page != 2 || metadata.Limit != 20 || metadata.Total != 41 || metadata.TotalPages != 3 {
		t.Fatalf("NewMetadata() = %+v", metadata)
	}
}
