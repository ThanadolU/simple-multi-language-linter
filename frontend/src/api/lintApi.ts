import axios from "axios";
import type{ LintResponse } from "../types/lint";

const API_BASE_URL = import.meta.env.VITE_API_URL ?? "http://localhost:8080";

export async function lintCode(
    language: string, 
    code: string
): Promise<LintResponse> {
    const res = await axios.post(`${API_BASE_URL}/api/lint`,
        {
            language: language,
            code: code
        },
        {
            headers: {
                "Content-Type": "application/json"
            }
        }
    );

    console.log(res.data);

    return res.data;
}