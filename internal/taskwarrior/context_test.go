package taskwarrior

import (
	"reflect"
	"testing"
)

func TestParseContexts(t *testing.T) {
	tests := []struct {
		name        string
		lines       []string
		wantList    []Context
		wantCurrent string
	}{
		{
			name: "active context",
			lines: []string{
				"color=on",
				"context=work",
				"context.dus.read=+@dus or +@anywhere",
				"context.dus.write=+@dus",
				"context.work.read=+@work",
				"context.work.write=+@work",
				"report.active.context=1",
			},
			wantList: []Context{
				{Name: "dus", Read: "+@dus or +@anywhere", Write: "+@dus"},
				{Name: "work", Read: "+@work", Write: "+@work"},
			},
			wantCurrent: "work",
		},
		{
			name: "no active context, read filter only",
			lines: []string{
				"context=",
				"context.home.read=+home",
			},
			wantList:    []Context{{Name: "home", Read: "+home"}},
			wantCurrent: "",
		},
		{
			name:        "context none",
			lines:       []string{"context=none"},
			wantList:    []Context{},
			wantCurrent: "",
		},
		{
			name:        "legacy single filter is ignored",
			lines:       []string{"context.old=+old"},
			wantList:    []Context{},
			wantCurrent: "",
		},
		{
			name:        "dotted name",
			lines:       []string{"context.a.b.write=+x"},
			wantList:    []Context{{Name: "a.b", Write: "+x"}},
			wantCurrent: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			list, current := parseContexts(tt.lines)
			if !reflect.DeepEqual(list, tt.wantList) {
				t.Errorf("contexts = %#v, want %#v", list, tt.wantList)
			}
			if current != tt.wantCurrent {
				t.Errorf("current = %q, want %q", current, tt.wantCurrent)
			}
		})
	}
}
