package mqtt

import "testing"

func TestParseTopicIndex(t *testing.T) {
	index, err := parseTopicIndex([]string{"profiluxmqtt", "device", "Maintenance", "3", "command"}, 3)
	if err != nil {
		t.Fatalf("parseTopicIndex returned error: %v", err)
	}
	if index != 3 {
		t.Fatalf("index = %d, want 3", index)
	}
}

func TestParseTopicIndexRejectsMissingSegment(t *testing.T) {
	if _, err := parseTopicIndex([]string{"profiluxmqtt", "device"}, 3); err == nil {
		t.Fatal("parseTopicIndex returned nil error for missing segment")
	}
}

func TestParseTopicIndexRejectsNonNumericSegment(t *testing.T) {
	if _, err := parseTopicIndex([]string{"profiluxmqtt", "device", "Maintenance", "bad", "command"}, 3); err == nil {
		t.Fatal("parseTopicIndex returned nil error for non-numeric segment")
	}
}
