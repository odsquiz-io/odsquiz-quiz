package seed

import (
	"testing"

	"github.com/kauanpecanha/odsquiz-quiz/internal/questionnaire"
)

func TestQuestionsCoverEveryGoalInOrderedBlocks(t *testing.T) {
	if len(questions) != 34 {
		t.Fatalf("%d questions, want 34", len(questions))
	}

	blockOrder := map[string]int{}
	for index, block := range questionnaire.Blocks {
		blockOrder[block.Code] = index
	}

	goals := map[int]bool{}
	lastBlock := 0
	for index, question := range questions {
		if question.Number != index+1 {
			t.Errorf("question %d is numbered %d", index+1, question.Number)
		}
		order, ok := blockOrder[question.Block]
		if !ok {
			t.Errorf("question %d is in unknown block %q", question.Number, question.Block)
		}
		if order < lastBlock {
			t.Errorf("question %d goes back to block %q", question.Number, question.Block)
		}
		lastBlock = order
		if question.ODSNumber < 1 || question.ODSNumber > 18 {
			t.Errorf("question %d is linked to goal %d", question.Number, question.ODSNumber)
		}
		goals[question.ODSNumber] = true
		for value, label := range question.Options {
			if label == "" {
				t.Errorf("question %d option %d has no label", question.Number, value+1)
			}
		}
	}

	for goal := 1; goal <= 18; goal++ {
		if !goals[goal] {
			t.Errorf("goal %d has no question", goal)
		}
	}
}

func TestIDsAreStableAndUnique(t *testing.T) {
	if got := questionID(1); got != "00000000-0000-4000-8026-000000000001" {
		t.Errorf("questionID(1) = %s", got)
	}
	if got := optionID(34, 5); got != "10000000-0000-4000-8026-000000000345" {
		t.Errorf("optionID(34, 5) = %s", got)
	}

	seen := map[string]bool{}
	for _, question := range questions {
		ids := []string{questionID(question.Number)}
		for value := 1; value <= len(question.Options); value++ {
			ids = append(ids, optionID(question.Number, value))
		}
		for _, id := range ids {
			if seen[id] {
				t.Errorf("id %s is repeated", id)
			}
			seen[id] = true
		}
	}
}

func TestOnlyTheLastOptionScoresNothing(t *testing.T) {
	want := [5]int{100, 200, 300, 400, 0}
	if optionScores != want {
		t.Errorf("scores = %v, want %v", optionScores, want)
	}
}
