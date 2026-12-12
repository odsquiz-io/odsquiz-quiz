package services

import (
	"errors"
	"sort"
	"time"
	_ "time/tzdata" // the runtime image ships no zoneinfo

	"github.com/kauanpecanha/odsquiz-quiz/internal/apperrors"
	"github.com/kauanpecanha/odsquiz-quiz/internal/models"
	"github.com/kauanpecanha/odsquiz-quiz/internal/repositories"
)

// AnonymityThreshold is the number of active accounts a place needs to be stored with the answers.
const AnonymityThreshold = 5

var quizLocation = mustLoadLocation()

func mustLoadLocation() *time.Location {
	location, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		panic(err)
	}
	return location
}

type Service struct {
	Repo repositories.Repository
	Now  func() time.Time
}

func (s *Service) ListQuestions() ([]models.QuizQuestion, error) {
	return s.Repo.ListQuestions()
}

func (s *Service) Submit(userID string, request models.SubmitQuizRequest) (*models.SubmitQuizResponse, error) {
	if userID == "" {
		return nil, apperrors.Unauthorized(apperrors.CodeUserIDUnavailable, nil)
	}

	respondent, err := s.Repo.FindRespondent(userID)
	if errors.Is(err, repositories.ErrRespondentNotFound) {
		return nil, apperrors.Unauthorized(apperrors.CodeUserIDUnavailable, err)
	}
	if err != nil {
		return nil, err
	}
	if respondent.Suspended {
		return nil, apperrors.Forbidden(apperrors.CodeAccountSuspended, nil)
	}

	if len(request.Answers) == 0 {
		return nil, apperrors.BadRequest(apperrors.CodeIncompleteQuiz, errors.New("answers are required"))
	}

	activeQuestions, err := s.Repo.CountActiveQuestions()
	if err != nil {
		return nil, err
	}
	if int64(len(request.Answers)) != activeQuestions {
		return nil, apperrors.BadRequest(apperrors.CodeIncompleteQuiz, errors.New("all active questions must be answered"))
	}

	answers, err := s.resolveAnswers(request.Answers)
	if err != nil {
		return nil, err
	}

	odsPoints := make(map[int]int, 17)
	totalPoints := 0
	for _, answer := range answers {
		odsPoints[answer.ODSNumber] += answer.Points
		totalPoints += answer.Points
	}

	odsScores := make([]models.ODSScore, 0, len(odsPoints))
	for odsNumber, points := range odsPoints {
		odsScores = append(odsScores, models.ODSScore{ODSNumber: odsNumber, Points: points})
	}
	sort.Slice(odsScores, func(i, j int) bool {
		return odsScores[i].ODSNumber < odsScores[j].ODSNumber
	})

	state, city, err := s.place(respondent)
	if err != nil {
		return nil, err
	}

	// Nothing here identifies the account: the response keeps only the month and a shared place.
	response := models.QuizResponse{
		Month:       monthOf(s.now()),
		State:       state,
		City:        city,
		TotalPoints: totalPoints,
		Answers:     responseAnswers(answers),
	}
	if err := s.Repo.SaveResponse(response); err != nil {
		return nil, err
	}

	return &models.SubmitQuizResponse{
		TotalPoints: totalPoints,
		ODSScores:   odsScores,
	}, nil
}

func responseAnswers(answers []models.ResolvedAnswer) []models.QuizResponseAnswer {
	stored := make([]models.QuizResponseAnswer, 0, len(answers))
	for _, answer := range answers {
		stored = append(stored, models.QuizResponseAnswer{
			QuestionID:     answer.QuestionID,
			AnswerOptionID: answer.AnswerOptionID,
			QuestionNumber: answer.QuestionNumber,
			ODSNumber:      answer.ODSNumber,
			OptionValue:    answer.OptionValue,
			Points:         answer.Points,
		})
	}
	return stored
}

// place returns the respondent's city and state only when enough active accounts share them, then
// the state alone, and otherwise no place at all.
func (s *Service) place(respondent models.Respondent) (string, string, error) {
	if respondent.State == "" {
		return "", "", nil
	}

	if respondent.City != "" {
		users, err := s.Repo.CountActiveUsers(respondent.State, respondent.City)
		if err != nil {
			return "", "", err
		}
		if users >= AnonymityThreshold {
			return respondent.State, respondent.City, nil
		}
	}

	users, err := s.Repo.CountActiveUsers(respondent.State, "")
	if err != nil {
		return "", "", err
	}
	if users >= AnonymityThreshold {
		return respondent.State, "", nil
	}

	return "", "", nil
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// monthOf returns the first day of the month in Brazil, as a date.
func monthOf(t time.Time) time.Time {
	local := t.In(quizLocation)
	return time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, time.UTC)
}

func (s *Service) resolveAnswers(requestAnswers []models.SubmittedAnswer) ([]models.ResolvedAnswer, error) {
	hasIDs := requestAnswers[0].QuestionID != "" || requestAnswers[0].AnswerOptionID != ""
	if hasIDs {
		return s.resolveAnswersByID(requestAnswers)
	}

	return s.resolveAnswersByQuestionNumber(requestAnswers)
}

func (s *Service) resolveAnswersByID(requestAnswers []models.SubmittedAnswer) ([]models.ResolvedAnswer, error) {
	selectedByQuestionID := make(map[string]string, len(requestAnswers))
	for _, answer := range requestAnswers {
		if answer.QuestionID == "" || answer.AnswerOptionID == "" {
			return nil, apperrors.BadRequest(apperrors.CodeInvalidRequest, errors.New("question_id and answer_option_id are required"))
		}
		if _, exists := selectedByQuestionID[answer.QuestionID]; exists {
			return nil, apperrors.BadRequest(apperrors.CodeDuplicateQuestion, errors.New("duplicate question"))
		}
		selectedByQuestionID[answer.QuestionID] = answer.AnswerOptionID
	}

	optionsByQuestion, questionsByID, err := s.Repo.FindOptionsByIDs(selectedByQuestionID)
	if err != nil {
		return nil, err
	}
	if len(optionsByQuestion) != len(selectedByQuestionID) {
		return nil, apperrors.BadRequest(apperrors.CodeAnswerNotFound, errors.New("invalid answer option"))
	}

	resolved := make([]models.ResolvedAnswer, 0, len(requestAnswers))
	for questionID := range selectedByQuestionID {
		question, ok := questionsByID[questionID]
		if !ok {
			return nil, apperrors.BadRequest(apperrors.CodeQuestionNotFound, errors.New("invalid question"))
		}
		option := optionsByQuestion[questionID]
		resolved = append(resolved, submissionAnswer(question, option))
	}

	sort.Slice(resolved, func(i, j int) bool {
		return resolved[i].QuestionNumber < resolved[j].QuestionNumber
	})
	return resolved, nil
}

func (s *Service) resolveAnswersByQuestionNumber(requestAnswers []models.SubmittedAnswer) ([]models.ResolvedAnswer, error) {
	selectedByQuestionNumber := make(map[int]int, len(requestAnswers))
	for index, answer := range requestAnswers {
		questionNumber := answer.QuestionNumber
		if questionNumber == 0 {
			questionNumber = index + 1
		}
		if answer.OptionValue < 1 || answer.OptionValue > 5 {
			return nil, apperrors.BadRequest(apperrors.CodeInvalidRequest, errors.New("option_value must be between 1 and 5"))
		}
		if _, exists := selectedByQuestionNumber[questionNumber]; exists {
			return nil, apperrors.BadRequest(apperrors.CodeDuplicateQuestion, errors.New("duplicate question"))
		}
		selectedByQuestionNumber[questionNumber] = answer.OptionValue
	}

	optionsByQuestion, questionsByNumber, err := s.Repo.FindOptionsByQuestionNumbers(selectedByQuestionNumber)
	if err != nil {
		return nil, err
	}
	if len(optionsByQuestion) != len(selectedByQuestionNumber) {
		return nil, apperrors.BadRequest(apperrors.CodeAnswerNotFound, errors.New("invalid answer option"))
	}

	resolved := make([]models.ResolvedAnswer, 0, len(requestAnswers))
	for questionNumber := range selectedByQuestionNumber {
		question, ok := questionsByNumber[questionNumber]
		if !ok {
			return nil, apperrors.BadRequest(apperrors.CodeQuestionNotFound, errors.New("invalid question"))
		}
		option := optionsByQuestion[questionNumber]
		resolved = append(resolved, submissionAnswer(question, option))
	}

	sort.Slice(resolved, func(i, j int) bool {
		return resolved[i].QuestionNumber < resolved[j].QuestionNumber
	})
	return resolved, nil
}

func submissionAnswer(question models.QuizQuestion, option models.QuizAnswerOption) models.ResolvedAnswer {
	return models.ResolvedAnswer{
		QuestionID:     question.ID,
		AnswerOptionID: option.ID,
		QuestionNumber: question.Number,
		ODSNumber:      question.ODSNumber,
		OptionValue:    option.OptionValue,
		Points:         option.Score,
	}
}
