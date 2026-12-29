package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"time"
)

type Chat struct {
	Messages []Message `json:"messages"`
}

type Message struct {
	ID           int          `json:"id"`
	Type         string       `json:"type"`
	Date         string       `json:"date"`
	From         string       `json:"from"`
	FromID       string       `json:"from_id"`
	TextEntities []TextEntity `json:"text_entities"`
	Reactions    []Reaction   `json:"reactions"`
}

type TextEntity struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type Reaction struct {
	Emoji  string   `json:"emoji"`
	Recent []Recent `json:"recent"`
}

type Recent struct {
	FromID string `json:"from_id"`
	Date   string `json:"date"`
}

type MonthlyStats struct {
	QuestionsAsked    map[string]int
	QuestionsAnswered map[string]int
	AnswersGiven      map[string]int
	PassesGiven       map[string]int
}

type KV struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type MonthlyStatsOut struct {
	QuestionsAsked    []KV `json:"questions_asked"`
	QuestionsAnswered []KV `json:"questions_answered"`
	AnswersGiven      []KV `json:"answers_given"`
	PassesGiven       []KV `json:"passes_given"`
}

type QuestionState struct {
	AuthorID  string
	Start     time.Time
	MonthYear string
}

type PassWindow struct {
	QuestionAuthorID string
	AnswererID       string
	Start            time.Time
	End              time.Time
}

func sortMap(m map[string]int, nameMap map[string]string) []KV {
	sorted := make([]KV, 0, len(m))
	for id, count := range m {
		name := nameMap[id]
		sorted = append(sorted, KV{Name: name, Count: count})
	}
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Count > sorted[j].Count
	})
	return sorted
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: go run chat_stats.go <chat.json>")
		os.Exit(1)
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var chat Chat
	if err := json.Unmarshal(data, &chat); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	lastName := make(map[string]string)
	times := make([]time.Time, len(chat.Messages))
	for i, m := range chat.Messages {
		t, _ := time.Parse("2006-01-02T15:04:05", m.Date)
		times[i] = t
		if m.FromID != "" && m.From != "" {
			lastName[m.FromID] = m.From
		}
	}
	sortedIdx := make([]int, len(chat.Messages))
	for i := range sortedIdx {
		sortedIdx[i] = i
	}
	sort.Slice(sortedIdx, func(i, j int) bool {
		return times[sortedIdx[i]].Before(times[sortedIdx[j]])
	})
	stats := make(map[string]*MonthlyStats)
	active := make(map[string]*QuestionState)
	var passWindows []PassWindow
	getStats := func(month string) *MonthlyStats {
		if s, ok := stats[month]; ok {
			return s
		}
		s := &MonthlyStats{
			QuestionsAsked:    make(map[string]int),
			QuestionsAnswered: make(map[string]int),
			AnswersGiven:      make(map[string]int),
			PassesGiven:       make(map[string]int),
		}
		stats[month] = s
		return s
	}
	for _, idx := range sortedIdx {
		m := chat.Messages[idx]
		if m.Type == "service" {
			continue
		}
		msgTime, err := time.Parse("2006-01-02T15:04:05", m.Date)
		if err != nil {
			continue
		}
		for author, q := range active {
			if msgTime.After(q.Start.Add(24 * time.Hour)) {
				delete(active, author)
				for i := range passWindows {
					if passWindows[i].QuestionAuthorID == author && passWindows[i].End.After(q.Start.Add(24*time.Hour)) {
						passWindows[i].End = q.Start.Add(24 * time.Hour)
					}
				}
			}
		}
		isQ := false
		for _, e := range m.TextEntities {
			if e.Type == "hashtag" && e.Text == "#Вопрос" {
				isQ = true
			}
		}
		if isQ && m.FromID != "" {
			author := m.FromID
			month := msgTime.Format("2006-01")
			if _, ok := active[author]; ok {
				delete(active, author)
			}
			active[author] = &QuestionState{AuthorID: author, Start: msgTime, MonthYear: month}
			getStats(month).QuestionsAsked[author]++
		}
		for _, r := range m.Reactions {
			if r.Emoji == "👍" {
				for _, rr := range r.Recent {
					author := rr.FromID
					if q, ok := active[author]; ok {
						s := getStats(q.MonthYear)
						s.QuestionsAnswered[author]++
						s.AnswersGiven[m.FromID]++
						passWindows = append(passWindows, PassWindow{QuestionAuthorID: q.AuthorID, AnswererID: m.FromID, Start: q.Start, End: q.Start.Add(24 * time.Hour)})
						delete(active, author)
					}
				}
			}
		}
	}
	// Passes usually precede the answer, so they need the pass windows of all questions.
	for _, m := range chat.Messages {
		for _, r := range m.Reactions {
			if r.Emoji != "🤝" {
				continue
			}
			for _, rr := range r.Recent {
				pTime, err := time.Parse("2006-01-02T15:04:05", rr.Date)
				if err != nil {
					continue
				}
				for _, w := range passWindows {
					if w.AnswererID == rr.FromID && pTime.After(w.Start) && pTime.Before(w.End) {
						getStats(pTime.Format("2006-01")).PassesGiven[m.FromID]++
						break
					}
				}
			}
		}
	}
	out := make(map[string]MonthlyStatsOut)
	for month, s := range stats {
		out[month] = MonthlyStatsOut{
			QuestionsAsked:    sortMap(s.QuestionsAsked, lastName),
			QuestionsAnswered: sortMap(s.QuestionsAnswered, lastName),
			AnswersGiven:      sortMap(s.AnswersGiven, lastName),
			PassesGiven:       sortMap(s.PassesGiven, lastName),
		}
	}
	result, _ := json.MarshalIndent(out, "", "  ")
	fmt.Println(string(result))
}
