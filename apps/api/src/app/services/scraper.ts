import type {
  ScrapeRequest,
  DashboardData,
} from "../types/scraper.types.js";
import { isDashboardData } from "../utils/checkDashboardData.js";

async function scrapeStudent(
  usn: string,
  dob: string,
  token: string,
  GO_URL: string = "http://127.0.0.1:8080/scrape",
): Promise<DashboardData> {
  const payload: ScrapeRequest = {
    usn,
    dob,
    token,
  };

  const goOptions: RequestInit = {
    method: "POST",
    body: JSON.stringify(payload),
    headers: {
      "Content-Type": "application/json",
    },
    signal: AbortSignal.timeout(180_000),
  };

  try {
    const go_response: globalThis.Response = await fetch(GO_URL, goOptions);
    if (!go_response.ok) {
      throw new Error(`Go scraper returned HTTP ${go_response.status}`);
    }

    const data: unknown = await go_response.json();
    if (isDashboardData(data)) {
      if (data.usn !== usn) {
        throw new Error("Student USN mismatch");
      }
      return data;
    } else {
      throw new Error("Invalid dashboard response from Go");
    }
  } catch (e: unknown) {
    console.log(e);
    throw e;
  }
}

export { scrapeStudent };
