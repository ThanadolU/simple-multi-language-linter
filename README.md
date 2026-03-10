# Simple Multi-Language Linter

A full-stack application that analyzes source code and detects potential logic errors using an LLM.

The backend is built with Gin and integrates with Groq to analyze code.
The frontend is built with React + Ant Design for a clean developer interface.

The application supports multiple programming languages and returns structured lint results including error explanations and suggested fixes.

## Architecture
```
Frontend (React + Ant Design)
        │
        │ HTTP
        ▼
Backend API (Go + Gin)
        │
        │ Groq API
        ▼
LLM Code Analysis
```
The backend processes requests, checks cache, calls Groq if needed, and returns structured lint results.

## Features

### Code Analysis

- Analyze code for logic errors
- Language-agnostic prompt
- Structured JSON output

### LLM Integration

- Uses Groq Chat Completions API
- Model configurable via environment variables

### Frontend UI

- Code editor
- Language selector
- Issue list with explanations and fixes
- Loading indicator during analysis

### Caching (Bonus Feature)

- In-memory cache
- TTL-based expiration
- Prevents unnecessary API calls

### Thread-Safe Cache

- Uses sync.RWMutex
- Expiration validation on read

## Tech Stack

### Backend

- Go
- Gin
- Groq Chat Completion API
- In-memory TTL cache

### Frontend

- React
- TypeScript
- Ant Design
- Axios
- Zustand

## Project Structure
```
simple-multi-language-linter
│
├─ backend
│   ├─ handlers
│   │   └─ lint_handler.go
│   │
│   ├─ services
│   │   └─ groq_service.go
│   │
│   ├─ cache
│   │   └─ cache.go
│   │
│   ├─ models
│   │   ├─ lint.go
│   │   └─ groq.go
│   │
│   ├─ routes
│   │   └─ lint_route.go
│   │
│   ├─ utils
│   │   └─ clean_json.go
│   │
│   └─ main.go
│
├─ frontend
│   ├─ public
│   │   └─ vite.svg
│   │
│   ├─ src
│   │   ├─ api
│   │   │   └─ lintApi.ts
│   │   │
│   │   ├─ assets
│   │   │   └─ react.svg
│   │   │
│   │   ├─ components
│   │   │   ├─ CodeEditor.tsx
│   │   │   ├─ LanguageSelector.tsx
│   │   │   ├─ LintResult.tsx
│   │   │   └─ LintResult.css
│   │   │
│   │   ├─ store
│   │   │   └─ lintStore.ts
│   │   │
│   │   ├─ types
│   │   │   └─ lint.ts
│   │   │
│   │   ├─ App.tsx
│   │   ├─ App.css
│   │   ├─ index.css
│   │   └─ main.tsx
│   │
│   ├─ index.html
│   ├─ eslint.config.js
│   ├─ package.json
│   ├─ tsconfig.json
│   ├─ tsconfig.app.json
│   ├─ tsconfig.node.json
│   └─ vite.config.ts
│
└─ README.md
```
## API Endpoint

### Lint Code

**POST** `/api/lint`

#### Request

```json
{
  "language": "python",
  "code": "def add(a, b):\n    return a - b"
}
```

#### Response

```json
{
  "issues": [
    {
      "line": 2,
      "error": "Incorrect operator",
      "explanation": "The function is named add but uses subtraction.",
      "fix": "def add(a, b):\n    return a + b"
    }
  ]
}
```

## Environment Variables

Create a `.env` file in the `backend` directory:

```bash
GROQ_API_KEY=your_api_key
GROQ_API_URL=https://api.groq.com/openai/v1/chat/completions
GROQ_MODEL=llama-3.3-70b-versatile
```

## Running the Project

### Backend

```bash
cd backend
go mod tidy
go run main.go
```

Server runs at `http://localhost:8080`.

### Frontend

```bash
cd frontend
npm install
npm run dev
```

Frontend runs at `http://localhost:5173`.

## Cache Design

The backend uses an in-memory cache with TTL.

**Cache key**: `language + ":" + code`

**Behavior**:
```
request  
   │  
   ├─ cache hit → return result  
   │  
   └─ cache miss → call Groq API  
                     │  
                     ▼  
                 store in cache
```
Expiration is checked during `Get()`.

## Future Improvements

Possible production improvements include:

- Redis caching
- Rate limiting
- Authentication middleware
- Request deduplication
- Streaming responses
- Syntax highlighting in editor

## Example Workflow
```
User writes code  
        │  
Click "Lint Code"  
        │  
Frontend calls API  
        │  
Backend checks cache  
        │  
Cache miss → call Groq  
        │  
Groq analyzes code  
        │  
Backend returns structured issues  
        │  
Frontend displays lint results
```
## License

This project is created for educational and technical assessment purposes.
