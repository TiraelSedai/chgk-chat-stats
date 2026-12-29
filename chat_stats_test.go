package main

import (
	"encoding/json"
	"os/exec"
	"slices"
	"testing"
)

// The pass is posted before the answer, so it must be counted even though
// the question is not answered yet at that point of the chat.
func TestPassBeforeAnswerIsCounted(t *testing.T) {
	out, err := exec.Command("go", "run", ".", "testdata/pass_before_answer.json").Output()
	if err != nil {
		t.Fatal(err)
	}
	var stats map[string]MonthlyStatsOut
	if err := json.Unmarshal(out, &stats); err != nil {
		t.Fatal(err)
	}
	month := stats["2026-01"]
	for _, c := range []struct {
		name      string
		got, want []KV
	}{
		{"questions asked", month.QuestionsAsked, []KV{{"Asker", 1}}},
		{"answers given", month.AnswersGiven, []KV{{"Answerer", 1}}},
		{"passes given", month.PassesGiven, []KV{{"Passer", 1}}},
	} {
		if !slices.Equal(c.got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, c.got, c.want)
		}
	}
}
