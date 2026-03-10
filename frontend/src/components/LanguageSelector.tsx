import { Select } from "antd";
import { useLintStore } from "../store/lintStore";

function LanguageSelector() {
  const { language, setLanguage } = useLintStore();
  //   console.log(language);

  return (
    <Select
      defaultValue={language}
      style={{ width: 120 }}
      onChange={(value) => setLanguage(value)}
      options={[
        { value: "python", label: "Python" },
        { value: "golang", label: "Go" },
      ]}
    />
  );
}

export default LanguageSelector;
