package repositories

import (
	"fmt"
	"testing"
	"time"

	"github.com/kauanpecanha/odsquiz-quiz/internal/models"
)

func TestAnonymizeKeepsAnswersAndDropsThePendingIDs(t *testing.T) {
	month := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	pending := make([]models.QuizPendingResponse, 0, 5)
	pendingIDs := map[string]bool{}
	for index := range 5 {
		id := fmt.Sprintf("pending-%d", index)
		pendingIDs[id] = true
		pending = append(pending, models.QuizPendingResponse{
			ID:          id,
			Month:       month,
			State:       "SP",
			TotalPoints: index * 100,
			Answers: []models.ResolvedAnswer{
				{QuestionID: "q1", AnswerOptionID: fmt.Sprintf("q1o%d", index), QuestionNumber: 1, ODSNumber: 1, OptionValue: index, Points: index * 100},
				{QuestionID: "q2", AnswerOptionID: "q2o1", QuestionNumber: 2, ODSNumber: 3, OptionValue: 1, Points: 0},
			},
		})
	}

	responses, answers := anonymize(pending)

	if len(responses) != 5 || len(answers) != 10 {
		t.Fatalf("got %d responses and %d answers, want 5 and 10", len(responses), len(answers))
	}

	byID := map[string]models.QuizResponse{}
	for _, response := range responses {
		if pendingIDs[response.ID] {
			t.Errorf("response reuses the pending id %s", response.ID)
		}
		if !response.Month.Equal(month) || response.State != "SP" || response.City != "" {
			t.Errorf("response place or month changed: %+v", response)
		}
		byID[response.ID] = response
	}

	for _, answer := range answers {
		response, ok := byID[answer.ResponseID]
		if !ok {
			t.Fatalf("answer points to unknown response %s", answer.ResponseID)
		}
		if answer.QuestionNumber == 1 && answer.Points != response.TotalPoints {
			t.Errorf("answer %s moved to another response", answer.AnswerOptionID)
		}
	}
}

func TestAnonymizeShufflesTheOrder(t *testing.T) {
	pending := make([]models.QuizPendingResponse, 0, 8)
	for index := range 8 {
		pending = append(pending, models.QuizPendingResponse{ID: fmt.Sprint(index), TotalPoints: index})
	}

	for range 20 {
		responses, _ := anonymize(pending)
		for index, response := range responses {
			if response.TotalPoints != index {
				return
			}
		}
	}
	t.Error("the order never changed in 20 runs")
}
