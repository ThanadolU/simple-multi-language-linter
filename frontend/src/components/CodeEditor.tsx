import { Input } from "antd";
import { useLintStore } from "../store/lintStore";

const { TextArea } = Input;

function CodeEditor() {
  const { code, setCode } = useLintStore();

  return (
    <TextArea
      value={code}
      onChange={(e) => setCode(e.target.value)}
      placeholder="Type your code here."
      // autoSize={{ minRows: 10, maxRows: 5}}
      style={{ height: 530, resize: "none", fontSize: 18 }}
      className="code-editor"
    />
  );
}

export default CodeEditor;
