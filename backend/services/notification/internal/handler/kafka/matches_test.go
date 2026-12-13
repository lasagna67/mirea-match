package kafka

import (
	"fmt"
	"testing"

	"github.com/twmb/franz-go/pkg/kgo"
)

const (
	matchID  = "692eb923-518b-4b6a-9c44-71ac6727497e"
	firstID  = "d48b72dd-f191-4d2a-abb8-13213955e996"
	secondID = "78823658-a9dd-4f75-b38a-a4309ec0116a"
)

func matchRecord(id, first, second string) *kgo.Record {
	return &kgo.Record{Topic: "matches", Value: []byte(fmt.Sprintf(`{"match_id":"%s","first_user_id":"%s","second_user_id":"%s"}`, id, first, second))}
}

func TestInvalidMatch(t *testing.T) {
	for _, record := range []*kgo.Record{matchRecord("", firstID, secondID), matchRecord(matchID, firstID, firstID), matchRecord(matchID, firstID, "invalid")} {
		if _, ok := decodeMatch(record); ok {
			t.Fatal("accepted invalid match")
		}
	}
}
