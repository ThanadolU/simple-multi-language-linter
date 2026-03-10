export interface Issue {
  line: number
  error: string
  explanation: string
  fix: string
}

export interface LintResponse {
  issues: Issue[]
}