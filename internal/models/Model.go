package models

import "time"

type QuizQuestion struct {
	ID        string             `gorm:"primaryKey;type:uuid" json:"id"`
	Number    int                `gorm:"uniqueIndex;not null" json:"number"`
	Text      string             `gorm:"type:text;not null" json:"text"`
	ODSNumber int                `gorm:"not null;check:ods_number >= 1 AND ods_number <= 17" json:"ods_number"`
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

// QuizPendingResponse is a submission waiting, without any link to the account, for enough others to
// be moved into quiz_responses together.
type QuizPendingResponse struct {
	ID          string           `gorm:"primaryKey;type:uuid"`
	Month       time.Time        `gorm:"type:date;not null"`
	State       string           `gorm:"type:varchar(2);not null"`
	City        string           `gorm:"type:varchar(255);not null"`
	TotalPoints int              `gorm:"not null"`
	Answers     []ResolvedAnswer `gorm:"type:jsonb;serializer:json;not null"`
}

func (QuizPendingResponse) TableName() string {
	return "quiz_pending_responses"
}

// QuizResponse is an anonymous submission: no account, no exact time, and a place only when it is
// shared by enough accounts.
type QuizResponse struct {
	ID          string               `gorm:"primaryKey;type:uuid"`
	Month       time.Time            `gorm:"type:date;not null;index"`
	State       string               `gorm:"type:varchar(2);not null;index"`
	City        string               `gorm:"type:varchar(255);not null"`
	TotalPoints int                  `gorm:"not null"`
	Answers     []QuizResponseAnswer `gorm:"foreignKey:ResponseID"`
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

// Respondent is the part of the account the quiz reads to place an answer; the quiz never writes to users.
type Respondent struct {
	State     string
	City      string
	Suspended bool
}

type SubmitQuizRequest struct {
	Answers []SubmittedAnswer `json:"answers"`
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
