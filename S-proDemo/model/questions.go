package model

type Question struct {
	Marking  string `json:"marking"`
	Question string `json:"question"`
	Answer   string `json:"answer"`
}