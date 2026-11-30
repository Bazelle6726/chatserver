package chat

// Comments for this file are in CODE_NOTES.md under "internal/chat/history_fuzz_test.go".

import (
	"fmt"
	"slices"
	"testing"
)

func FuzzHistoryKeepsNewest(f *testing.F) {
	f.Add(uint8(3), []byte{0, 0, 0, 0, 1, 3, 5, 0, 7})
	f.Add(uint8(0), []byte{0, 1, 0, 1})
	f.Fuzz(func(t *testing.T, capacity uint8, ops []byte) {
		size := int(capacity)%20 + 1
		r := NewRoom("r-1", "general", size)
		if err := r.Join("u-1"); err != nil {
			t.Fatal(err)
		}
		var all []MessageID
		for i, op := range ops {
			if op%2 == 0 {
				id := MessageID(fmt.Sprint("m-", i))
				if err := r.AddMessage(Message{Meta: Meta{ID: id}, Author: "u-1", Kind: KindText, Text: "x"}); err != nil {
					t.Fatal(err)
				}
				all = append(all, id)
				continue
			}
			n := int(op/2)%(size+3) - 1
			kept := all[max(0, len(all)-size):]
			want := kept[len(kept)-min(max(n, 0), len(kept)):]
			if got := ids(r.LastN(n)); !slices.Equal(got, want) {
				t.Fatalf("history of %d (cap %d), LastN(%d) = %v, want %v", len(all), size, n, got, want)
			}
		}
	})
}
