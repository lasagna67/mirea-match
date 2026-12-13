package kafka

import "testing"

func TestDecodeEvent(t *testing.T) {
	r := creationRecord("692eb923-518b-4b6a-9c44-71ac6727497e")
	if _, ok := decodeEvent(r); !ok {
		t.Fatal("valid event rejected")
	}
	r.Key = []byte("wrong")
	if _, ok := decodeEvent(r); ok {
		t.Fatal("wrong key accepted")
	}
}
