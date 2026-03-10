import { create } from "zustand";
import type { Issue } from "../types/lint";

interface LintState {
  language: string;
  code: string;
  issues: Issue[];
  loading: boolean;

  setLanguage: (language: string) => void;
  setCode: (code: string) => void;
  setIssues: (issues: Issue[]) => void;
  setLoading: (loading: boolean) => void;
}

export const useLintStore = create<LintState>((set) => ({
  language: "python",
  code: "",
  issues: [],
  loading: false,

  setLanguage: (language) => set({ language }),
  setCode: (code) => set({ code }),
  setIssues: (issues) => set({ issues }),
  setLoading: (loading) => set({ loading }),
}));
