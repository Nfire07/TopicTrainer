package main

type Correction struct {
    ID    int    `json:"id"`
    Text  string `json:"text"`
    Index int    `json:"index"`
}

type Test struct {
    ID         int          `json:"id"`
    Topic      string       `json:"topic"`
    Response   string       `json:"response"`
    Corrections []Correction `json:"corrections"`
    Mark       int          `json:"mark"`
	StartedIn string        `json:"started_in"`
	FinishedIn string        `json:"finished_in"`
}

type OllamaChunk struct {
    Response string `json:"response"`
    Done     bool   `json:"done"`
}

type AddTestRequest struct {
    Topic       string       `json:"topic"`
    Response    string       `json:"response"`
    Mark        int          `json:"mark"`
    FinishedIn  string       `json:"finished_in"`
    Corrections []Correction `json:"corrections"`
}

type SubmitRequest struct {
    Topic    string `json:"topic"`
    Response string `json:"response"`
}

type SubmitResponse struct{
	Corrections []Correction `json:"corrections"`
    Mark        int          `json:"mark"`
}