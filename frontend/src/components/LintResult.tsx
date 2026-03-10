import { Space } from "antd";
import { useLintStore } from "../store/lintStore";
import "./LintResult.css";

function LintResult() {
  const { issues } = useLintStore();

  if (!issues.length) {
    return (
      <div className="no-issue-found">
        <p>No issues found 🎉</p>
      </div>
    );
  }

  return (
    <Space orientation="vertical">
      {issues.map((issue, index) => (
        <div key={index} className="issue">
          <div className="issue-meta">
            <strong>Line: {issue.line}</strong>
            <span className="issue-badge">Issue</span>
          </div>
          <p>
            <strong>Error: </strong>
            {issue.error}
          </p>
          <p>
            <strong>Explanation: </strong>
            {issue.explanation}
          </p>
          <p>
            <strong>Fix: </strong>
          </p>
          <pre className="issue-fix">{issue.fix}</pre>
        </div>
      ))}
    </Space>
  );
}

export default LintResult;
