package seed

import "testing"

// In these questions the best situation is the first option; in the others it is the fourth.
var bestFirst = map[int]bool{16: true, 18: true, 21: true, 22: true}

func TestMorePointsMeanABetterSituation(t *testing.T) {
	for _, question := range individualQuizQuestions {
		if len(question.Options) != 5 {
			t.Errorf("question %d has %d options, want 5", question.Number, len(question.Options))
			continue
		}

		for _, option := range question.Options {
			want := option.OptionValue * 100
			if bestFirst[question.Number] {
				want = 500 - want
			}
			if option.OptionValue == 5 {
				want = 0
			}

			if option.Score != want {
				t.Errorf("question %d option %d scores %d, want %d", question.Number, option.OptionValue, option.Score, want)
			}
		}
	}
}
