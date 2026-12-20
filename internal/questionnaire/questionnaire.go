// Package questionnaire holds the parts of the current questionnaire that are not stored as
// questions: its edition, the titles of its blocks and the profile questions.
package questionnaire

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Edition is the questionnaire in use. Questions and responses of other editions stay in the
// database but are no longer active.
const Edition = 2026

// OtherState is the P1 value of people who live outside Rio de Janeiro.
const OtherState = "other_state"

// NeighborhoodMaxLength is the longest neighbourhood accepted, in characters.
const NeighborhoodMaxLength = 100

var ErrInvalidProfile = errors.New("invalid profile")

type Block struct {
	Code  string `json:"code"`
	Title string `json:"title"`
	Note  string `json:"note"`
}

var Blocks = []Block{
	{Code: "A", Title: "Sua casa"},
	{Code: "B", Title: "Sua rua e seu bairro"},
	{Code: "C", Title: "Natureza e clima"},
	{Code: "D", Title: "Serviços, trabalho e participação"},
	{
		Code:  "E",
		Title: "Renda, convivência e direitos",
		Note:  "As próximas perguntas tratam de temas pessoais. Responda apenas se estiver à vontade: a opção “Não sei ou prefiro não responder” vale para todas.",
	},
}

type FieldKind string

const (
	KindSelect FieldKind = "select"
	KindText   FieldKind = "text"
	KindChoice FieldKind = "choice"
)

type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type ProfileField struct {
	Code      string    `json:"code"`
	Label     string    `json:"label"`
	Text      string    `json:"text"`
	Hint      string    `json:"hint"`
	Kind      FieldKind `json:"kind"`
	MaxLength int       `json:"max_length"`
	Options   []Option  `json:"options"`
}

// Profile is what a person chose to say about themselves. A nil field was not answered.
type Profile struct {
	Municipality  *string `json:"municipality,omitempty"`
	Neighborhood  *string `json:"neighborhood,omitempty"`
	Area          *string `json:"area,omitempty"`
	AgeBand       *string `json:"age_band,omitempty"`
	Education     *string `json:"education,omitempty"`
	HouseholdSize *string `json:"household_size,omitempty"`
	Gender        *string `json:"gender,omitempty"`
	Race          *string `json:"race,omitempty"`
}

var ProfileFields = []ProfileField{
	{
		Code:    "municipality",
		Label:   "P1",
		Text:    "Em qual município você mora?",
		Hint:    "Lista dos municípios do Estado do Rio de Janeiro.",
		Kind:    KindSelect,
		Options: municipalityOptions(),
	},
	{
		Code:      "neighborhood",
		Label:     "P2",
		Text:      "Em qual bairro ou localidade você mora?",
		Kind:      KindText,
		MaxLength: NeighborhoodMaxLength,
		Options:   []Option{},
	},
	{
		Code:  "area",
		Label: "P3",
		Text:  "O lugar onde você mora fica em área:",
		Kind:  KindChoice,
		Options: []Option{
			{Value: "urban", Label: "Urbana (cidade, centro, bairro)"},
			{Value: "rural", Label: "Rural (roça, sítio, distrito agrícola)"},
			{Value: "unknown", Label: "Não sei"},
		},
	},
	{
		Code:  "age_band",
		Label: "P4",
		Text:  "Qual é a sua idade?",
		Kind:  KindChoice,
		Options: []Option{
			{Value: "up_to_14", Label: "Até 14 anos"},
			{Value: "15_to_17", Label: "De 15 a 17 anos"},
			{Value: "18_to_29", Label: "De 18 a 29 anos"},
			{Value: "30_to_44", Label: "De 30 a 44 anos"},
			{Value: "45_to_59", Label: "De 45 a 59 anos"},
			{Value: "60_plus", Label: "60 anos ou mais"},
		},
	},
	{
		Code:  "education",
		Label: "P5",
		Text:  "Até que etapa você estudou ou está estudando?",
		Kind:  KindChoice,
		Options: []Option{
			{Value: "elementary_incomplete", Label: "Ensino fundamental (em curso ou incompleto)"},
			{Value: "elementary_complete", Label: "Ensino fundamental completo"},
			{Value: "high_school_incomplete", Label: "Ensino médio (em curso ou incompleto)"},
			{Value: "high_school_complete", Label: "Ensino médio completo"},
			{Value: "higher_incomplete", Label: "Ensino superior (em curso ou incompleto)"},
			{Value: "higher_complete", Label: "Ensino superior completo ou pós-graduação"},
			{Value: "undisclosed", Label: "Prefiro não responder"},
		},
	},
	{
		Code:  "household_size",
		Label: "P6",
		Text:  "Quantas pessoas moram na sua casa, contando com você?",
		Kind:  KindChoice,
		Options: []Option{
			{Value: "1", Label: "1"},
			{Value: "2", Label: "2"},
			{Value: "3", Label: "3"},
			{Value: "4", Label: "4"},
			{Value: "5_plus", Label: "5 ou mais"},
		},
	},
	{
		Code:  "gender",
		Label: "P7",
		Text:  "Como você se identifica? (opcional)",
		Hint:  "Usada apenas para comparar respostas entre grupos.",
		Kind:  KindChoice,
		Options: []Option{
			{Value: "woman", Label: "Mulher"},
			{Value: "man", Label: "Homem"},
			{Value: "non_binary", Label: "Pessoa não binária"},
			{Value: "other", Label: "Outra forma"},
			{Value: "undisclosed", Label: "Prefiro não responder"},
		},
	},
	{
		Code:  "race",
		Label: "P8",
		Text:  "Qual é a sua cor ou raça? (opcional)",
		Hint:  "Categorias do IBGE. Usada apenas para comparar respostas entre grupos.",
		Kind:  KindChoice,
		Options: []Option{
			{Value: "white", Label: "Branca"},
			{Value: "black", Label: "Preta"},
			{Value: "brown", Label: "Parda"},
			{Value: "yellow", Label: "Amarela"},
			{Value: "indigenous", Label: "Indígena"},
			{Value: "undisclosed", Label: "Prefiro não responder"},
		},
	},
}

func municipalityOptions() []Option {
	options := make([]Option, 0, len(rioMunicipalities)+1)
	for _, name := range rioMunicipalities {
		options = append(options, Option{Value: name, Label: name})
	}
	return append(options, Option{Value: OtherState, Label: "Moro em outro estado"})
}

// Normalize trims the answers, drops the empty ones, collapses the spaces of the neighbourhood and
// rejects any value the questionnaire does not offer.
func Normalize(profile Profile) (Profile, error) {
	normalized := Profile{
		Municipality:  trimmed(profile.Municipality),
		Neighborhood:  neighborhood(profile.Neighborhood),
		Area:          trimmed(profile.Area),
		AgeBand:       trimmed(profile.AgeBand),
		Education:     trimmed(profile.Education),
		HouseholdSize: trimmed(profile.HouseholdSize),
		Gender:        trimmed(profile.Gender),
		Race:          trimmed(profile.Race),
	}

	if normalized.Neighborhood != nil {
		value := *normalized.Neighborhood
		if utf8.RuneCountInString(value) > NeighborhoodMaxLength || strings.IndexFunc(value, unicode.IsControl) >= 0 {
			return Profile{}, ErrInvalidProfile
		}
	}

	choices := map[string]*string{
		"municipality":   normalized.Municipality,
		"area":           normalized.Area,
		"age_band":       normalized.AgeBand,
		"education":      normalized.Education,
		"household_size": normalized.HouseholdSize,
		"gender":         normalized.Gender,
		"race":           normalized.Race,
	}
	for _, field := range ProfileFields {
		value, ok := choices[field.Code]
		if !ok || value == nil {
			continue
		}
		if !offers(field, *value) {
			return Profile{}, ErrInvalidProfile
		}
	}

	return normalized, nil
}

func offers(field ProfileField, value string) bool {
	for _, option := range field.Options {
		if option.Value == value {
			return true
		}
	}
	return false
}

func trimmed(value *string) *string {
	if value == nil {
		return nil
	}
	text := strings.TrimSpace(*value)
	if text == "" {
		return nil
	}
	return &text
}

func neighborhood(value *string) *string {
	if value == nil {
		return nil
	}
	text := strings.Join(strings.Fields(*value), " ")
	if text == "" {
		return nil
	}
	return &text
}
