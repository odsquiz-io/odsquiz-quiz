package services

import (
	"testing"
	"time"

	"github.com/kauanpecanha/odsquiz-quiz/internal/apperrors"
	"github.com/kauanpecanha/odsquiz-quiz/internal/models"
	"github.com/kauanpecanha/odsquiz-quiz/internal/repositories"
)

type fakeRepository struct {
	repositories.Repository
	questions  []models.QuizQuestion
	respondent *models.Respondent
	users      map[string]int64
	saved      []models.QuizPendingResponse
	batchSize  int
}

func (f *fakeRepository) CountActiveQuestions() (int64, error) {
	return int64(len(f.questions)), nil
}

func (f *fakeRepository) FindOptionsByIDs(values map[string]string) (map[string]models.QuizAnswerOption, map[string]models.QuizQuestion, error) {
	options := map[string]models.QuizAnswerOption{}
	questions := map[string]models.QuizQuestion{}
	for _, question := range f.questions {
		questions[question.ID] = question
		for _, option := range question.Options {
			if values[question.ID] == option.ID {
				options[question.ID] = option
			}
		}
	}
	return options, questions, nil
}

func (f *fakeRepository) FindRespondent(string) (models.Respondent, error) {
	if f.respondent == nil {
		return models.Respondent{}, repositories.ErrRespondentNotFound
	}
	return *f.respondent, nil
}

func (f *fakeRepository) CountActiveUsers(state, city string) (int64, error) {
	return f.users[state+"/"+city], nil
}

func (f *fakeRepository) SavePendingResponse(response models.QuizPendingResponse, batchSize int) error {
	f.saved = append(f.saved, response)
	f.batchSize = batchSize
	return nil
}

func quizFixture() []models.QuizQuestion {
	return []models.QuizQuestion{
		{ID: "q1", Number: 1, ODSNumber: 1, Options: []models.QuizAnswerOption{
			{ID: "q1o1", OptionValue: 1, Score: 100},
			{ID: "q1o5", OptionValue: 5, Score: 0},
		}},
		{ID: "q2", Number: 2, ODSNumber: 16, Options: []models.QuizAnswerOption{
			{ID: "q2o3", OptionValue: 3, Score: 300},
		}},
		{ID: "q3", Number: 3, ODSNumber: 1, Options: []models.QuizAnswerOption{
			{ID: "q3o2", OptionValue: 2, Score: 200},
		}},
	}
}

func fullRequest() models.SubmitQuizRequest {
	return models.SubmitQuizRequest{Answers: []models.SubmittedAnswer{
		{QuestionID: "q2", AnswerOptionID: "q2o3"},
		{QuestionID: "q1", AnswerOptionID: "q1o1"},
		{QuestionID: "q3", AnswerOptionID: "q3o2"},
	}}
}

func TestSubmitQueuesAnAnonymousResponse(t *testing.T) {
	repo := &fakeRepository{
		questions:  quizFixture(),
		respondent: &models.Respondent{State: "RJ", City: "Niterói"},
		users:      map[string]int64{"RJ/Niterói": 5, "RJ/": 40},
	}
	// 02:00 UTC on December 1st is still November 30th in Brazil.
	now := time.Date(2026, 12, 1, 2, 0, 0, 0, time.UTC)
	service := &Service{Repo: repo, Now: func() time.Time { return now }}

	result, err := service.Submit("user-1", fullRequest())
	if err != nil {
		t.Fatal(err)
	}

	if result.TotalPoints != 600 {
		t.Errorf("total = %d, want 600", result.TotalPoints)
	}
	wantScores := []models.ODSScore{{ODSNumber: 1, Points: 300}, {ODSNumber: 16, Points: 300}}
	if len(result.ODSScores) != len(wantScores) {
		t.Fatalf("ods scores = %v, want %v", result.ODSScores, wantScores)
	}
	for index, score := range wantScores {
		if result.ODSScores[index] != score {
			t.Errorf("ods score %d = %v, want %v", index, result.ODSScores[index], score)
		}
	}

	if len(repo.saved) != 1 {
		t.Fatalf("saved %d responses, want 1", len(repo.saved))
	}
	saved := repo.saved[0]
	if repo.batchSize != AnonymityThreshold {
		t.Errorf("batch size = %d, want %d", repo.batchSize, AnonymityThreshold)
	}
	if want := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC); !saved.Month.Equal(want) {
		t.Errorf("month = %v, want %v", saved.Month, want)
	}
	if saved.State != "RJ" || saved.City != "Niterói" {
		t.Errorf("place = %q/%q, want RJ/Niterói", saved.State, saved.City)
	}
	if saved.TotalPoints != 600 || len(saved.Answers) != 3 {
		t.Errorf("saved total %d with %d answers, want 600 with 3", saved.TotalPoints, len(saved.Answers))
	}
	for index, answer := range saved.Answers {
		if answer.QuestionNumber != index+1 {
			t.Errorf("answer %d is question %d, want ordered by number", index, answer.QuestionNumber)
		}
	}
}

func TestSubmitGeneralizesSmallPlaces(t *testing.T) {
	tests := []struct {
		name       string
		respondent models.Respondent
		users      map[string]int64
		wantState  string
		wantCity   string
	}{
		{
			name:       "city with enough accounts",
			respondent: models.Respondent{State: "SP", City: "Campinas"},
			users:      map[string]int64{"SP/Campinas": 5, "SP/": 9},
			wantState:  "SP",
			wantCity:   "Campinas",
		},
		{
			name:       "small city keeps only the state",
			respondent: models.Respondent{State: "SP", City: "Borá"},
			users:      map[string]int64{"SP/Borá": 4, "SP/": 9},
			wantState:  "SP",
		},
		{
			name:       "small state keeps no place",
			respondent: models.Respondent{State: "RR", City: "Boa Vista"},
			users:      map[string]int64{"RR/Boa Vista": 4, "RR/": 4},
		},
		{
			name:       "account without place",
			respondent: models.Respondent{},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			respondent := test.respondent
			repo := &fakeRepository{questions: quizFixture(), respondent: &respondent, users: test.users}
			service := &Service{Repo: repo}

			if _, err := service.Submit("user-1", fullRequest()); err != nil {
				t.Fatal(err)
			}

			saved := repo.saved[0]
			if saved.State != test.wantState || saved.City != test.wantCity {
				t.Errorf("place = %q/%q, want %q/%q", saved.State, saved.City, test.wantState, test.wantCity)
			}
		})
	}
}

func TestSubmitRejectsUnknownAndSuspendedAccounts(t *testing.T) {
	tests := []struct {
		name       string
		respondent *models.Respondent
		wantKind   apperrors.Kind
		wantCode   apperrors.Code
	}{
		{name: "unknown", wantKind: apperrors.KindUnauthorized, wantCode: apperrors.CodeUserIDUnavailable},
		{name: "suspended", respondent: &models.Respondent{State: "SP", Suspended: true}, wantKind: apperrors.KindForbidden, wantCode: apperrors.CodeAccountSuspended},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo := &fakeRepository{questions: quizFixture(), respondent: test.respondent}
			service := &Service{Repo: repo}

			_, err := service.Submit("user-1", fullRequest())
			appErr, ok := apperrors.From(err)
			if !ok || appErr.Kind != test.wantKind || appErr.Code != test.wantCode {
				t.Fatalf("error = %v, want %s/%s", err, test.wantKind, test.wantCode)
			}
			if len(repo.saved) != 0 {
				t.Errorf("saved %d responses, want none", len(repo.saved))
			}
		})
	}
}

func TestSubmitRejectsIncompleteQuiz(t *testing.T) {
	repo := &fakeRepository{questions: quizFixture(), respondent: &models.Respondent{}}
	service := &Service{Repo: repo}

	request := fullRequest()
	request.Answers = request.Answers[:2]
	_, err := service.Submit("user-1", request)

	appErr, ok := apperrors.From(err)
	if !ok || appErr.Code != apperrors.CodeIncompleteQuiz {
		t.Fatalf("error = %v, want %s", err, apperrors.CodeIncompleteQuiz)
	}
	if len(repo.saved) != 0 {
		t.Errorf("saved %d responses, want none", len(repo.saved))
	}
}
