package domain

import (
	"testing"
)

func TestPendingTodos(t *testing.T) {
	tests := []struct {
		name      string
		todos     []Todo
		wantCount int
		wantFirst string
	}{
		{
			name:      "mixed completed and pending",
			todos:     []Todo{{Title: "A", Completed: false}, {Title: "B", Completed: true}, {Title: "C", Completed: false}},
			wantCount: 2,
			wantFirst: "A",
		},
		{
			name:      "all pending",
			todos:     []Todo{{Title: "X", Completed: false}, {Title: "Y", Completed: false}},
			wantCount: 2,
			wantFirst: "X",
		},
		{
			name:      "all completed",
			todos:     []Todo{{Title: "A", Completed: true}, {Title: "B", Completed: true}},
			wantCount: 0,
		},
		{
			name:      "empty slice",
			todos:     []Todo{},
			wantCount: 0,
		},
		{
			name:      "nil slice",
			todos:     nil,
			wantCount: 0,
		},
		{
			name:      "single pending",
			todos:     []Todo{{Title: "Only one", Completed: false}},
			wantCount: 1,
			wantFirst: "Only one",
		},
		{
			name:      "single completed",
			todos:     []Todo{{Title: "Done", Completed: true}},
			wantCount: 0,
		},
		{
			name: "preserves order",
			todos: []Todo{
				{ID: 5, Title: "Fifth", Completed: false},
				{ID: 1, Title: "First", Completed: true},
				{ID: 3, Title: "Third", Completed: false},
			},
			wantCount: 2,
			wantFirst: "Fifth",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := PendingTodos(tc.todos)
			if len(got) != tc.wantCount {
				t.Fatalf("PendingTodos() returned %d items, want %d", len(got), tc.wantCount)
			}
			if tc.wantCount > 0 && got[0].Title != tc.wantFirst {
				t.Errorf("first pending title = %q, want %q", got[0].Title, tc.wantFirst)
			}
		})
	}
}

func TestPendingTodos_DoesNotMutateOriginal(t *testing.T) {
	original := []Todo{
		{Title: "A", Completed: false},
		{Title: "B", Completed: true},
	}

	_ = PendingTodos(original)

	if len(original) != 2 {
		t.Errorf("original slice was mutated: len = %d, want 2", len(original))
	}
	if original[1].Completed != true {
		t.Error("original slice element was mutated")
	}
}
