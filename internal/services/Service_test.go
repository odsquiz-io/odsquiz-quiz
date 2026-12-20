package services

import (
	"testing"
	"time"

	"github.com/kauanpecanha/odsquiz-quiz/internal/apperrors"
	"github.com/kauanpecanha/odsquiz-quiz/internal/models"
	"github.com/kauanpecanha/odsquiz-quiz/internal/questionnaire"
	"github.com/kauanpecanha/odsquiz-quiz/internal/repositories"
)

type fakeRepository struct {
	repositories.Repository
	questions  []models.QuizQuestion
	respondent *models.Respondent
	saved      []models.QuizResponse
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

func (f *fakeRepository) ListQuestions() ([]models.QuizQuestion, error) {
	return f.questions, nil
}

func (f *fakeRepository) FindRespondent(string) (models.Respondent, error) {
	if f.respondent == nil {
		return models.Respondent{}, repositories.ErrRespondentNotFound
	}
	return *f.respondent, nil
}

func (f *fakeRepository) SaveResponse(response models.QuizResponse) error {
	f.saved = append(f.saved, response)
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

func TestSubmitSavesAnAnonymousResponse(t *testing.T) {
	repo := &fakeRepository{
		questions:  quizFixture(),
		respondent: &models.Respondent{State: "RJ", City: "Niterói"},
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
		if answer.Points != []int{100, 300, 200}[index] {
			t.Errorf("answer %d has %d points, want %d", index, answer.Points, []int{100, 300, 200}[index])
		}
	}
}

func TestSubmitKeepsTheAccountPlace(t *testing.T) {
	tests := []struct {
		name       string
		respondent models.Respondent
	}{
		{name: "city and state", respondent: models.Respondent{State: "SP", City: "Borá"}},
		{name: "state only", respondent: models.Respondent{State: "RR"}},
		{name: "account without place", respondent: models.Respondent{}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			respondent := test.respondent
			repo := &fakeRepository{questions: quizFixture(), respondent: &respondent}
			service := &Service{Repo: repo}

			if _, err := service.Submit("user-1", fullRequest()); err != nil {
				t.Fatal(err)
			}

			saved := repo.saved[0]
			if saved.State != respondent.State || saved.City != respondent.City {
				t.Errorf("place = %q/%q, want %q/%q", saved.State, saved.City, respondent.State, respondent.City)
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

func TestSubmitAcceptsUnansweredQuestions(t *testing.T) {
	repo := &fakeRepository{questions: quizFixture(), respondent: &models.Respondent{}}
	service := &Service{Repo: repo}

	request := fullRequest()
	request.Answers = request.Answers[:1]
	result, err := service.Submit("user-1", request)
	if err != nil {
		t.Fatal(err)
	}

	if result.TotalPoints != 300 || len(result.ODSScores) != 1 || result.ODSScores[0].ODSNumber != 16 {
		t.Errorf("result = %+v, want 300 points in goal 16 only", result)
	}
	if len(repo.saved) != 1 || len(repo.saved[0].Answers) != 1 {
		t.Fatalf("saved %+v, want one response with one answer", repo.saved)
	}
}

func TestSubmitRejectsEmptyQuiz(t *testing.T) {
	repo := &fakeRepository{questions: quizFixture(), respondent: &models.Respondent{}}
	service := &Service{Repo: repo}

	_, err := service.Submit("user-1", models.SubmitQuizRequest{Answers: []models.SubmittedAnswer{}})

	appErr, ok := apperrors.From(err)
	if !ok || appErr.Code != apperrors.CodeIncompleteQuiz {
		t.Fatalf("error = %v, want %s", err, apperrors.CodeIncompleteQuiz)
	}
	if len(repo.saved) != 0 {
		t.Errorf("saved %d responses, want none", len(repo.saved))
	}
}

func TestSubmitStoresTheEditionAndTheProfile(t *testing.T) {
	repo := &fakeRepository{questions: quizFixture(), respondent: &models.Respondent{}}
	service := &Service{Repo: repo}

	request := fullRequest()
	request.Profile = questionnaire.Profile{
		Municipality: text("Niterói"),
		Neighborhood: text("  Morro   do  Estado "),
		AgeBand:      text("18_to_29"),
		Gender:       text(""),
		Race:         text("brown"),
	}
	if _, err := service.Submit("user-1", request); err != nil {
		t.Fatal(err)
	}

	saved := repo.saved[0]
	if saved.Edition != questionnaire.Edition {
		t.Errorf("edition = %d, want %d", saved.Edition, questionnaire.Edition)
	}
	profile := saved.Profile
	if value(profile.Municipality) != "Niterói" || value(profile.Neighborhood) != "Morro do Estado" ||
		value(profile.AgeBand) != "18_to_29" || value(profile.Race) != "brown" {
		t.Errorf("profile = %+v", profile)
	}
	if profile.Gender != nil || profile.Area != nil || profile.Education != nil || profile.HouseholdSize != nil {
		t.Errorf("unanswered fields were stored: %+v", profile)
	}
}

func TestSubmitRejectsAnInvalidProfile(t *testing.T) {
	repo := &fakeRepository{questions: quizFixture(), respondent: &models.Respondent{}}
	service := &Service{Repo: repo}

	request := fullRequest()
	request.Profile = questionnaire.Profile{Area: text("suburban")}
	_, err := service.Submit("user-1", request)

	appErr, ok := apperrors.From(err)
	if !ok || appErr.Code != apperrors.CodeInvalidProfile {
		t.Fatalf("error = %v, want %s", err, apperrors.CodeInvalidProfile)
	}
	if len(repo.saved) != 0 {
		t.Errorf("saved %d responses, want none", len(repo.saved))
	}
}

func TestFormGroupsTheQuestionsByBlock(t *testing.T) {
	repo := &fakeRepository{questions: []models.QuizQuestion{
		{ID: "q1", Number: 1, Block: "A"},
		{ID: "q2", Number: 2, Block: "E"},
		{ID: "q3", Number: 3, Block: "A"},
	}}
	service := &Service{Repo: repo}

	form, err := service.Form()
	if err != nil {
		t.Fatal(err)
	}

	if form.Edition != questionnaire.Edition || len(form.Profile) != 8 || len(form.Blocks) != 5 {
		t.Fatalf("form has edition %d, %d profile fields and %d blocks", form.Edition, len(form.Profile), len(form.Blocks))
	}
	if got := form.Blocks[0].Questions; len(got) != 2 || got[0].ID != "q1" || got[1].ID != "q3" {
		t.Errorf("block A = %+v, want q1 and q3", got)
	}
	if form.Blocks[1].Questions == nil || len(form.Blocks[1].Questions) != 0 {
		t.Errorf("block B = %#v, want an empty list", form.Blocks[1].Questions)
	}
	if got := form.Blocks[4].Questions; len(got) != 1 || got[0].ID != "q2" {
		t.Errorf("block E = %+v, want q2", got)
	}
}

func text(value string) *string { return &value }

func value(pointer *string) string {
	if pointer == nil {
		return "<nil>"
	}
	return *pointer
}
