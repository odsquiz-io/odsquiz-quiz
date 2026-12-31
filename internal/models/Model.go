package models

import (
	"time"

	"github.com/kauanpecanha/odsquiz-quiz/internal/questionnaire"
)

type QuizQuestion struct {
	ID string `gorm:"primaryKey;type:uuid" json:"id"`
	// Rows created before editions existed belong to the 2022 questionnaire.
	Edition   int                `gorm:"not null;default:2022;uniqueIndex:idx_quiz_question_edition_number" json:"edition"`
	Number    int                `gorm:"not null;uniqueIndex:idx_quiz_question_edition_number" json:"number"`
	Block     string             `gorm:"type:varchar(1);not null;default:''" json:"block"`
	Text      string             `gorm:"type:text;not null" json:"text"`
	ODSNumber int                `gorm:"not null;check:chk_quiz_questions_ods_range,ods_number >= 1 AND ods_number <= 18" json:"ods_number"`
	Active    bool               `gorm:"not null;default:true" json:"active"`
	CreatedAt time.Time          `json:"created_at"`
	UpdatedAt time.Time          `json:"updated_at"`
	Options   []QuizAnswerOption `gorm:"foreignKey:QuestionID" json:"options"`
}

func (QuizQuestion) TableName() string {
	return "quiz_questions"
}

type QuizAnswerOption struct {
	ID          string    `gorm:"primaryKey;type:uuid" json:"id"`
	QuestionID  string    `gorm:"type:uuid;not null;uniqueIndex:idx_quiz_option_question_value" json:"question_id"`
	OptionValue int       `gorm:"not null;uniqueIndex:idx_quiz_option_question_value;check:option_value >= 1 AND option_value <= 5" json:"option_value"`
	Label       string    `gorm:"type:text;not null" json:"label"`
	Score       int       `gorm:"not null;default:0" json:"score"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (QuizAnswerOption) TableName() string {
	return "quiz_answer_options"
}

// QuizResponse is a submission kept without the account: no exact time, the account's place and the
// profile answers the person chose to give.
type QuizResponse struct {
	ID string `gorm:"primaryKey;type:uuid"`
	// Rows created before editions existed belong to the 2022 questionnaire.
	Edition     int                  `gorm:"not null;default:2022;index"`
	Month       time.Time            `gorm:"type:date;not null;index"`
	State       string               `gorm:"type:varchar(2);not null;index"`
	City        string               `gorm:"type:varchar(255);not null"`
	TotalPoints int                  `gorm:"not null"`
	Profile     ResponseProfile      `gorm:"embedded"`
	Answers     []QuizResponseAnswer `gorm:"foreignKey:ResponseID"`
}

// ResponseProfile stores the profile answers; a NULL column was not answered.
type ResponseProfile struct {
	Municipality  *string `gorm:"type:varchar(64)"`
	Neighborhood  *string `gorm:"type:varchar(100)"`
	Area          *string `gorm:"type:varchar(16)"`
	AgeBand       *string `gorm:"type:varchar(16)"`
	Education     *string `gorm:"type:varchar(32)"`
	HouseholdSize *string `gorm:"type:varchar(8)"`
	Gender        *string `gorm:"type:varchar(16)"`
	Race          *string `gorm:"type:varchar(16)"`
}

func (QuizResponse) TableName() string {
	return "quiz_responses"
}

type QuizResponseAnswer struct {
	ID             string `gorm:"primaryKey;type:uuid"`
	ResponseID     string `gorm:"type:uuid;not null;index;uniqueIndex:idx_quiz_response_question"`
	QuestionID     string `gorm:"type:uuid;not null;uniqueIndex:idx_quiz_response_question"`
	AnswerOptionID string `gorm:"type:uuid;not null;index"`
	QuestionNumber int    `gorm:"not null"`
	ODSNumber      int    `gorm:"not null;index"`
	OptionValue    int    `gorm:"not null"`
	Points         int    `gorm:"not null"`
}

func (QuizResponseAnswer) TableName() string {
	return "quiz_response_answers"
}

type ResolvedAnswer struct {
	QuestionID     string `json:"question_id"`
	AnswerOptionID string `json:"answer_option_id"`
	QuestionNumber int    `json:"question_number"`
	ODSNumber      int    `json:"ods_number"`
	OptionValue    int    `json:"option_value"`
	Points         int    `json:"points"`
}

// Respondent is the part of the account the auth service gives the quiz to place an answer.
type Respondent struct {
	State     string `json:"state"`
	City      string `json:"city"`
	Suspended bool   `json:"suspended"`
}

type SubmitQuizRequest struct {
	Answers []SubmittedAnswer     `json:"answers"`
	Profile questionnaire.Profile `json:"profile"`
}

type SubmittedAnswer struct {
	QuestionID     string `json:"question_id"`
	AnswerOptionID string `json:"answer_option_id"`
	QuestionNumber int    `json:"question_number"`
	OptionValue    int    `json:"option_value"`
}

type ODSScore struct {
	ODSNumber int `json:"ods_number"`
	Points    int `json:"points"`
}

type SubmitQuizResponse struct {
	TotalPoints int        `json:"total_points"`
	ODSScores   []ODSScore `json:"ods_scores"`
}

type FormBlock struct {
	questionnaire.Block
	Questions []QuizQuestion `json:"questions"`
}

type QuizForm struct {
	Edition int                          `json:"edition"`
	Profile []questionnaire.ProfileField `json:"profile"`
	Blocks  []FormBlock                  `json:"blocks"`
}
