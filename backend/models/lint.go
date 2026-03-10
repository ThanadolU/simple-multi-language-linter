package models;

type LintRequest struct {
	Language string `json:"language"`
	Code     string `json:"code"`
}

type Issue struct {
	Line        int    `json:"line"`
	Error       string `json:"error"`
	Explanation string `json:"explanation"`
	Fix         string `json:"fix"`
}

type LintResponse struct {
	Issues []Issue `json:"issues"`
}