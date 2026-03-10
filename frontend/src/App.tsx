import { Button, Space, Spin } from "antd";
import "./App.css";
import CodeEditor from "./components/CodeEditor";
import LanguageSelector from "./components/LanguageSelector";
import { useLintStore } from "./store/lintStore";
import { lintCode } from "./api/lintApi";
import LintResult from "./components/LintResult";

function App() {
  // const [count, setCount] = useState(0)
  const { language, code, loading, setIssues, setLoading } = useLintStore();

  const handleLint = async () => {
    try {
      setLoading(true);
      setIssues([]);

      const data = await lintCode(language, code);

      setIssues(data.issues);
    } catch (error) {
      alert(error || "Failed to analyze code");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div>
      <Space
        orientation="vertical"
        size="middle"
        style={{ display: "flex", justifyItems: "center" }}
      >
        <header className="app-header">
          <div>
            <h1 className="app-title">Simple Multi-Language Linter</h1>
            <p className="app-subtitle">Paste code, run analysis, review fixes.</p>
          </div>
        </header>

        <LanguageSelector />

        <Button type="primary" onClick={handleLint} loading={loading}>
          Lint Code
        </Button>

        <div className="workspace">
          <div className="code-editor-panel">
            <CodeEditor />
          </div>

          <div className="lint-result-panel">
            {loading ? (
              <div className="spin-container">
                <Spin description="Analyzing..." />
              </div>
            ) : (
              <LintResult />
            )}
          </div>
        </div>
      </Space>
    </div>
  );
}

export default App;
