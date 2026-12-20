package services

import (
	"errors"
	"sort"
	"time"
	_ "time/tzdata" // the runtime image ships no zoneinfo

	"github.com/kauanpecanha/odsquiz-quiz/internal/apperrors"
	"github.com/kauanpecanha/odsquiz-quiz/internal/models"
	"github.com/kauanpecanha/odsquiz-quiz/internal/questionnaire"
	"github.com/kauanpecanha/odsquiz-quiz/internal/repositories"
)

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

// Form is the whole current questionnaire: the profile questions and the questions of each block.
func (s *Service) Form() (*models.QuizForm, error) {
	questions, err := s.Repo.ListQuestions()
	if err != nil {
		return nil, err
	}

	byBlock := make(map[string][]models.QuizQuestion, len(questionnaire.Blocks))
	for _, question := range questions {
		byBlock[question.Block] = append(byBlock[question.Block], question)
	}

	blocks := make([]models.FormBlock, 0, len(questionnaire.Blocks))
	for _, block := range questionnaire.Blocks {
		blockQuestions := byBlock[block.Code]
		if blockQuestions == nil {
			blockQuestions = []models.QuizQuestion{}
		}
		blocks = append(blocks, models.FormBlock{Block: block, Questions: blockQuestions})
	}

	return &models.QuizForm{
		Edition: questionnaire.Edition,
		Profile: questionnaire.ProfileFields,
		Blocks:  blocks,
	}, nil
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

	// Every question is optional, but a submission needs at least one answer.
	if len(request.Answers) == 0 {
		return nil, apperrors.BadRequest(apperrors.CodeIncompleteQuiz, errors.New("at least one answer is required"))
	}

	profile, err := questionnaire.Normalize(request.Profile)
	if err != nil {
		return nil, apperrors.BadRequest(apperrors.CodeInvalidProfile, err)
	}

	answers, err := s.resolveAnswers(request.Answers)
	if err != nil {
		return nil, err
	}

	odsPoints := make(map[int]int, 18)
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

	// Nothing here points to the account: the response keeps the month, the account's place and the
	// profile answers the person chose to give.
	response := models.QuizResponse{
		Edition:     questionnaire.Edition,
		Month:       monthOf(s.now()),
		State:       respondent.State,
		City:        respondent.City,
		TotalPoints: totalPoints,
		Profile: models.ResponseProfile{
			Municipality:  profile.Municipality,
			Neighborhood:  profile.Neighborhood,
			Area:          profile.Area,
			AgeBand:       profile.AgeBand,
			Education:     profile.Education,
			HouseholdSize: profile.HouseholdSize,
			Gender:        profile.Gender,
			Race:          profile.Race,
		},
		Answers: responseAnswers(answers),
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
